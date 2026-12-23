#include "searchive/image_codec.hpp"

#include <algorithm>
#include <array>
#include <csetjmp>
#include <cstdio>
#include <cstring>
#include <exiv2/exiv2.hpp>
#include <fstream>
#include <jpeglib.h>
#include <leptonica/allheaders.h>
#include <memory>
#include <png.h>
#include <stdexcept>
#include <string>
#include <vector>

namespace searchive {

namespace {

constexpr int kMaxImageDimension = 30000;
constexpr std::size_t kMaxImagePixels = 100000000u;
constexpr std::size_t kSoiProbeBytes = 4096u;

struct FileCloser {
    void operator()(std::FILE* fp) const noexcept {
        if (fp != nullptr) {
            std::fclose(fp);
        }
    }
};

struct PixDeleter {
    void operator()(Pix* pix) const noexcept {
        if (pix != nullptr) {
            pixDestroy(&pix);
        }
    }
};

struct LeptonicaSeverityGuard {
    l_int32 previous;
    LeptonicaSeverityGuard() noexcept : previous(setMsgSeverity(L_SEVERITY_NONE)) {}
    ~LeptonicaSeverityGuard() { setMsgSeverity(previous); }
};

struct JpegErrorManager {
    jpeg_error_mgr pub;
    std::jmp_buf setjmp_buffer;
    char message[JMSG_LENGTH_MAX];
};

void jpeg_error_exit_handler(j_common_ptr cinfo) {
    auto* err = reinterpret_cast<JpegErrorManager*>(cinfo->err);
    (*cinfo->err->format_message)(cinfo, err->message);
    std::longjmp(err->setjmp_buffer, 1);
}

void jpeg_output_message_noop(j_common_ptr) {
}

void validate_dimensions(int width, int height) {
    if (width <= 0 || height <= 0 || width > kMaxImageDimension || height > kMaxImageDimension) {
        throw std::runtime_error("image dimensions out of supported range");
    }
    const std::size_t pixels = static_cast<std::size_t>(width) * static_cast<std::size_t>(height);
    if (pixels > kMaxImagePixels) {
        throw std::runtime_error("image pixel count exceeds safety limit");
    }
}

std::size_t find_jpeg_soi_offset(const unsigned char* data, std::size_t size) {
    if (size < 3u) {
        return size;
    }
    for (std::size_t i = 0; i + 2u < size; ++i) {
        if (data[i] == 0xFFu && data[i + 1u] == 0xD8u && data[i + 2u] == 0xFFu) {
            return i;
        }
    }
    return size;
}

int read_exif_orientation(const std::string& path) noexcept {
    try {
        auto image = Exiv2::ImageFactory::open(path);
        if (image.get() == nullptr) {
            return 1;
        }
        image->readMetadata();
        const Exiv2::ExifData& exif = image->exifData();
        const auto it = exif.findKey(Exiv2::ExifKey("Exif.Image.Orientation"));
        if (it == exif.end() || it->count() == 0) {
            return 1;
        }
        const int orientation = std::stoi(it->toString());
        return (orientation >= 1 && orientation <= 8) ? orientation : 1;
    } catch (...) {
        return 1;
    }
}

ImageBuffer apply_exif_orientation(ImageBuffer image, int orientation) {
    if (image.empty() || orientation <= 1 || orientation > 8) {
        return image;
    }

    const int w = image.width;
    const int h = image.height;
    const bool swap_dims = (orientation >= 5 && orientation <= 8);

    ImageBuffer out;
    out.width = swap_dims ? h : w;
    out.height = swap_dims ? w : h;
    out.rgb.resize(image.rgb.size());

    for (int y = 0; y < h; ++y) {
        for (int x = 0; x < w; ++x) {
            int dx = x;
            int dy = y;
            switch (orientation) {
                case 2:
                    dx = w - 1 - x;
                    dy = y;
                    break;
                case 3:
                    dx = w - 1 - x;
                    dy = h - 1 - y;
                    break;
                case 4:
                    dx = x;
                    dy = h - 1 - y;
                    break;
                case 5:
                    dx = y;
                    dy = x;
                    break;
                case 6:
                    dx = h - 1 - y;
                    dy = x;
                    break;
                case 7:
                    dx = h - 1 - y;
                    dy = w - 1 - x;
                    break;
                case 8:
                    dx = y;
                    dy = w - 1 - x;
                    break;
                default:
                    break;
            }
            const std::size_t src_idx = (static_cast<std::size_t>(y) * static_cast<std::size_t>(w) + static_cast<std::size_t>(x)) * 3u;
            const std::size_t dst_idx = (static_cast<std::size_t>(dy) * static_cast<std::size_t>(out.width) + static_cast<std::size_t>(dx)) * 3u;
            out.rgb[dst_idx + 0u] = image.rgb[src_idx + 0u];
            out.rgb[dst_idx + 1u] = image.rgb[src_idx + 1u];
            out.rgb[dst_idx + 2u] = image.rgb[src_idx + 2u];
        }
    }
    return out;
}

void convert_cmyk_row_to_rgb(const JSAMPLE* src, std::uint8_t* dst, int width, bool adobe_inverted) noexcept {
    for (int x = 0; x < width; ++x) {
        const unsigned int c = src[x * 4 + 0];
        const unsigned int m = src[x * 4 + 1];
        const unsigned int y = src[x * 4 + 2];
        const unsigned int k = src[x * 4 + 3];
        if (adobe_inverted) {
            dst[x * 3 + 0] = static_cast<std::uint8_t>((c * k + 127u) / 255u);
            dst[x * 3 + 1] = static_cast<std::uint8_t>((m * k + 127u) / 255u);
            dst[x * 3 + 2] = static_cast<std::uint8_t>((y * k + 127u) / 255u);
        } else {
            const unsigned int inv_k = 255u - k;
            dst[x * 3 + 0] = static_cast<std::uint8_t>(((255u - c) * inv_k + 127u) / 255u);
            dst[x * 3 + 1] = static_cast<std::uint8_t>(((255u - m) * inv_k + 127u) / 255u);
            dst[x * 3 + 2] = static_cast<std::uint8_t>(((255u - y) * inv_k + 127u) / 255u);
        }
    }
}

void fill_remaining_rows(ImageBuffer& image, JDIMENSION rows_decoded) noexcept {
    const std::size_t row_stride = static_cast<std::size_t>(image.width) * 3u;
    if (rows_decoded == 0u || static_cast<int>(rows_decoded) >= image.height) {
        return;
    }
    const std::uint8_t* last_row = image.rgb.data() + static_cast<std::size_t>(rows_decoded - 1u) * row_stride;
    for (int y = static_cast<int>(rows_decoded); y < image.height; ++y) {
        std::uint8_t* dst_row = image.rgb.data() + static_cast<std::size_t>(y) * row_stride;
        std::copy_n(last_row, row_stride, dst_row);
    }
}

ImageBuffer decode_with_leptonica(const std::string& path) {
    LeptonicaSeverityGuard silence;
    std::unique_ptr<Pix, PixDeleter> raw(pixRead(path.c_str()));
    if (!raw) {
        throw std::runtime_error("unsupported or corrupt image format");
    }

    const int width = static_cast<int>(pixGetWidth(raw.get()));
    const int height = static_cast<int>(pixGetHeight(raw.get()));
    validate_dimensions(width, height);

    std::unique_ptr<Pix, PixDeleter> rgba32(pixConvertTo32(raw.get()));
    if (!rgba32) {
        throw std::runtime_error("failed to convert image to 32-bit RGB");
    }

    if (pixGetSpp(raw.get()) == 4) {
        std::unique_ptr<Pix, PixDeleter> blended(pixAlphaBlendUniform(rgba32.get(), 0xffffff00u));
        if (blended) {
            rgba32 = std::move(blended);
        }
    }

    ImageBuffer image;
    image.width = width;
    image.height = height;
    image.rgb.resize(static_cast<std::size_t>(width) * static_cast<std::size_t>(height) * 3u);

    l_uint32* data = pixGetData(rgba32.get());
    const l_int32 wpl = pixGetWpl(rgba32.get());
    for (int y = 0; y < height; ++y) {
        const l_uint32* line = data + static_cast<std::size_t>(y) * static_cast<std::size_t>(wpl);
        std::uint8_t* dst_row = image.rgb.data() + static_cast<std::size_t>(y) * static_cast<std::size_t>(width) * 3u;
        for (int x = 0; x < width; ++x) {
            const l_uint32 pixel = line[x];
            dst_row[x * 3 + 0] = static_cast<std::uint8_t>(GET_DATA_BYTE(&pixel, COLOR_RED));
            dst_row[x * 3 + 1] = static_cast<std::uint8_t>(GET_DATA_BYTE(&pixel, COLOR_GREEN));
            dst_row[x * 3 + 2] = static_cast<std::uint8_t>(GET_DATA_BYTE(&pixel, COLOR_BLUE));
        }
    }

    return apply_exif_orientation(std::move(image), read_exif_orientation(path));
}

bool has_leptonica_magic(const unsigned char* h, std::size_t n) noexcept {
    if (n >= 12u && std::memcmp(h, "RIFF", 4) == 0 && std::memcmp(h + 8, "WEBP", 4) == 0) {
        return true;
    }
    if (n >= 6u && (std::memcmp(h, "GIF87a", 6) == 0 || std::memcmp(h, "GIF89a", 6) == 0)) {
        return true;
    }
    if (n >= 2u && h[0] == 'B' && h[1] == 'M') {
        return true;
    }
    if (n >= 4u && ((h[0] == 'I' && h[1] == 'I' && h[2] == 0x2Au && h[3] == 0x00u) ||
                    (h[0] == 'M' && h[1] == 'M' && h[2] == 0x00u && h[3] == 0x2Au))) {
        return true;
    }
    if (n >= 6u && h[0] == 0x00u && h[1] == 0x00u && h[2] == 0x00u && h[3] == 0x0Cu && h[4] == 0x6Au && h[5] == 0x50u) {
        return true;
    }
    if (n >= 4u && h[0] == 0xFFu && h[1] == 0x4Fu && h[2] == 0xFFu && h[3] == 0x51u) {
        return true;
    }
    if (n >= 2u && h[0] == 'P' && h[1] >= '1' && h[1] <= '6') {
        return true;
    }
    return false;
}

}

ImageBuffer decode_jpeg_file(const std::string& path) {
    std::unique_ptr<std::FILE, FileCloser> file(std::fopen(path.c_str(), "rb"));
    if (!file) {
        throw std::runtime_error("failed to open JPEG file: " + path);
    }

    std::array<unsigned char, kSoiProbeBytes> probe{};
    const std::size_t probed = std::fread(probe.data(), 1, probe.size(), file.get());
    const std::size_t soi_offset = find_jpeg_soi_offset(probe.data(), probed);
    std::fseek(file.get(), soi_offset < probed ? static_cast<long>(soi_offset) : 0L, SEEK_SET);

    ImageBuffer image;
    std::vector<JSAMPLE> row_buf;
    volatile bool started = false;
    volatile JDIMENSION rows_decoded = 0;

    jpeg_decompress_struct cinfo{};
    JpegErrorManager jerr{};
    cinfo.err = jpeg_std_error(&jerr.pub);
    jerr.pub.error_exit = jpeg_error_exit_handler;
    jerr.pub.output_message = jpeg_output_message_noop;
    jerr.message[0] = '\0';

    if (setjmp(jerr.setjmp_buffer) != 0) {
        jpeg_destroy_decompress(&cinfo);
        if (started && rows_decoded > 0 && !image.empty()) {
            fill_remaining_rows(image, rows_decoded);
            return apply_exif_orientation(std::move(image), read_exif_orientation(path));
        }
        throw std::runtime_error(std::string("JPEG decode failed: ") + jerr.message);
    }

    jpeg_create_decompress(&cinfo);
    jpeg_stdio_src(&cinfo, file.get());
    jpeg_read_header(&cinfo, TRUE);

    const bool is_cmyk_family = (cinfo.jpeg_color_space == JCS_CMYK || cinfo.jpeg_color_space == JCS_YCCK);
    const bool adobe_inverted = (cinfo.saw_Adobe_marker != 0 || cinfo.jpeg_color_space == JCS_YCCK);
    if (is_cmyk_family) {
        cinfo.out_color_space = JCS_CMYK;
    } else if (cinfo.jpeg_color_space == JCS_UNKNOWN) {
        cinfo.out_color_space = JCS_UNKNOWN;
    } else {
        cinfo.out_color_space = JCS_RGB;
    }

    jpeg_calc_output_dimensions(&cinfo);
    for (unsigned int denom : {2u, 4u, 8u}) {
        const std::size_t pixels = static_cast<std::size_t>(cinfo.output_width) * static_cast<std::size_t>(cinfo.output_height);
        if (static_cast<int>(cinfo.output_width) <= kMaxImageDimension &&
            static_cast<int>(cinfo.output_height) <= kMaxImageDimension &&
            pixels <= kMaxImagePixels) {
            break;
        }
        cinfo.scale_num = 1;
        cinfo.scale_denom = denom;
        jpeg_calc_output_dimensions(&cinfo);
    }

    validate_dimensions(static_cast<int>(cinfo.output_width), static_cast<int>(cinfo.output_height));

    jpeg_start_decompress(&cinfo);

    const int width = static_cast<int>(cinfo.output_width);
    const int height = static_cast<int>(cinfo.output_height);
    const int comps = cinfo.output_components;
    validate_dimensions(width, height);

    image.width = width;
    image.height = height;
    const std::size_t rgb_stride = static_cast<std::size_t>(width) * 3u;
    image.rgb.resize(rgb_stride * static_cast<std::size_t>(height));
    started = true;

    if (comps == 3 && !is_cmyk_family) {
        while (cinfo.output_scanline < cinfo.output_height) {
            JSAMPROW row_ptr = image.rgb.data() + static_cast<std::size_t>(cinfo.output_scanline) * rgb_stride;
            const JDIMENSION got = jpeg_read_scanlines(&cinfo, &row_ptr, 1);
            if (got == 0) {
                break;
            }
            rows_decoded = cinfo.output_scanline;
        }
    } else if (comps == 4) {
        row_buf.resize(static_cast<std::size_t>(width) * 4u);
        while (cinfo.output_scanline < cinfo.output_height) {
            const JDIMENSION y = cinfo.output_scanline;
            JSAMPROW row_ptr = row_buf.data();
            const JDIMENSION got = jpeg_read_scanlines(&cinfo, &row_ptr, 1);
            if (got == 0) {
                break;
            }
            std::uint8_t* dst = image.rgb.data() + static_cast<std::size_t>(y) * rgb_stride;
            convert_cmyk_row_to_rgb(row_buf.data(), dst, width, adobe_inverted);
            rows_decoded = cinfo.output_scanline;
        }
    } else if (comps == 1) {
        row_buf.resize(static_cast<std::size_t>(width));
        while (cinfo.output_scanline < cinfo.output_height) {
            const JDIMENSION y = cinfo.output_scanline;
            JSAMPROW row_ptr = row_buf.data();
            const JDIMENSION got = jpeg_read_scanlines(&cinfo, &row_ptr, 1);
            if (got == 0) {
                break;
            }
            std::uint8_t* dst = image.rgb.data() + static_cast<std::size_t>(y) * rgb_stride;
            for (int x = 0; x < width; ++x) {
                const std::uint8_t g = static_cast<std::uint8_t>(row_buf[static_cast<std::size_t>(x)]);
                dst[x * 3 + 0] = g;
                dst[x * 3 + 1] = g;
                dst[x * 3 + 2] = g;
            }
            rows_decoded = cinfo.output_scanline;
        }
    } else {
        jpeg_destroy_decompress(&cinfo);
        throw std::runtime_error("unsupported JPEG component count");
    }

    if (rows_decoded < cinfo.output_height) {
        fill_remaining_rows(image, rows_decoded);
    }

    jpeg_finish_decompress(&cinfo);
    jpeg_destroy_decompress(&cinfo);
    return apply_exif_orientation(std::move(image), read_exif_orientation(path));
}

ImageBuffer decode_png_file(const std::string& path) {
    std::unique_ptr<std::FILE, FileCloser> file(std::fopen(path.c_str(), "rb"));
    if (!file) {
        throw std::runtime_error("failed to open PNG file: " + path);
    }

    std::array<png_byte, 8> sig{};
    if (std::fread(sig.data(), 1, sig.size(), file.get()) != sig.size() || png_sig_cmp(sig.data(), 0, sig.size()) != 0) {
        throw std::runtime_error("invalid PNG signature");
    }

    png_structp png_ptr = png_create_read_struct(PNG_LIBPNG_VER_STRING, nullptr, nullptr, nullptr);
    if (!png_ptr) {
        throw std::runtime_error("failed to create PNG read struct");
    }

    png_infop info_ptr = png_create_info_struct(png_ptr);
    if (!info_ptr) {
        png_destroy_read_struct(&png_ptr, nullptr, nullptr);
        throw std::runtime_error("failed to create PNG info struct");
    }

    if (setjmp(png_jmpbuf(png_ptr)) != 0) {
        png_destroy_read_struct(&png_ptr, &info_ptr, nullptr);
        throw std::runtime_error("PNG decode failed");
    }

    png_init_io(png_ptr, file.get());
    png_set_sig_bytes(png_ptr, static_cast<int>(sig.size()));
    png_read_info(png_ptr, info_ptr);

    const png_uint_32 width = png_get_image_width(png_ptr, info_ptr);
    const png_uint_32 height = png_get_image_height(png_ptr, info_ptr);
    const png_byte color_type = png_get_color_type(png_ptr, info_ptr);
    const png_byte bit_depth = png_get_bit_depth(png_ptr, info_ptr);

    validate_dimensions(static_cast<int>(width), static_cast<int>(height));

    if (bit_depth == 16) {
        png_set_strip_16(png_ptr);
    }
    if (color_type == PNG_COLOR_TYPE_PALETTE) {
        png_set_palette_to_rgb(png_ptr);
    }
    if (color_type == PNG_COLOR_TYPE_GRAY && bit_depth < 8) {
        png_set_expand_gray_1_2_4_to_8(png_ptr);
    }
    if (png_get_valid(png_ptr, info_ptr, PNG_INFO_tRNS)) {
        png_set_tRNS_to_alpha(png_ptr);
    }
    if (color_type == PNG_COLOR_TYPE_GRAY || color_type == PNG_COLOR_TYPE_GRAY_ALPHA) {
        png_set_gray_to_rgb(png_ptr);
    }

    png_color_16 white_bg{};
    white_bg.red = 255;
    white_bg.green = 255;
    white_bg.blue = 255;
    white_bg.gray = 255;
    png_set_background(png_ptr, &white_bg, PNG_BACKGROUND_GAMMA_SCREEN, 0, 1.0);
    png_read_update_info(png_ptr, info_ptr);

    const png_size_t row_bytes = png_get_rowbytes(png_ptr, info_ptr);
    std::vector<png_byte> raw(row_bytes * height);
    std::vector<png_bytep> row_ptrs(height);
    for (png_uint_32 y = 0; y < height; ++y) {
        row_ptrs[y] = raw.data() + static_cast<std::size_t>(y) * row_bytes;
    }

    png_read_image(png_ptr, row_ptrs.data());
    png_read_end(png_ptr, nullptr);

    const int channels = png_get_channels(png_ptr, info_ptr);
    png_destroy_read_struct(&png_ptr, &info_ptr, nullptr);

    ImageBuffer image;
    image.width = static_cast<int>(width);
    image.height = static_cast<int>(height);
    image.rgb.resize(static_cast<std::size_t>(width) * static_cast<std::size_t>(height) * 3u);

    if (channels == 3) {
        for (png_uint_32 y = 0; y < height; ++y) {
            const png_byte* src_row = raw.data() + static_cast<std::size_t>(y) * row_bytes;
            std::uint8_t* dst_row = image.rgb.data() + static_cast<std::size_t>(y) * static_cast<std::size_t>(width) * 3u;
            std::copy_n(src_row, static_cast<std::size_t>(width) * 3u, dst_row);
        }
    } else if (channels == 4) {
        for (png_uint_32 y = 0; y < height; ++y) {
            const png_byte* src_row = raw.data() + static_cast<std::size_t>(y) * row_bytes;
            std::uint8_t* dst_row = image.rgb.data() + static_cast<std::size_t>(y) * static_cast<std::size_t>(width) * 3u;
            for (png_uint_32 x = 0; x < width; ++x) {
                dst_row[x * 3u + 0u] = src_row[x * 4u + 0u];
                dst_row[x * 3u + 1u] = src_row[x * 4u + 1u];
                dst_row[x * 3u + 2u] = src_row[x * 4u + 2u];
            }
        }
    } else {
        throw std::runtime_error("unexpected PNG channel count after conversion");
    }

    return image;
}

ImageBuffer decode_image_file(const std::string& path, const std::string& mime_type) {
    std::array<unsigned char, kSoiProbeBytes> header{};
    std::ifstream probe(path, std::ios::binary);
    if (!probe.is_open()) {
        throw std::runtime_error("failed to open image file: " + path);
    }
    probe.read(reinterpret_cast<char*>(header.data()), static_cast<std::streamsize>(header.size()));
    const std::size_t n = static_cast<std::size_t>(probe.gcount());

    const bool is_png_magic = (n >= 8u && header[0] == 0x89u && header[1] == 0x50u && header[2] == 0x4Eu && header[3] == 0x47u &&
        header[4] == 0x0Du && header[5] == 0x0Au && header[6] == 0x1Au && header[7] == 0x0Au);
    const std::size_t soi_offset = find_jpeg_soi_offset(header.data(), n);
    const bool is_jpeg_magic = (soi_offset == 0u);
    const bool is_jpeg_mime = (mime_type == "image/jpeg" || mime_type == "image/jpg" || mime_type == "image/pjpeg");

    if (is_jpeg_magic) {
        try {
            return decode_jpeg_file(path);
        } catch (...) {
            return decode_with_leptonica(path);
        }
    }
    if (is_png_magic) {
        try {
            return decode_png_file(path);
        } catch (...) {
            return decode_with_leptonica(path);
        }
    }
    if (has_leptonica_magic(header.data(), n)) {
        return decode_with_leptonica(path);
    }
    if (soi_offset < n) {
        try {
            return decode_jpeg_file(path);
        } catch (...) {
            return decode_with_leptonica(path);
        }
    }
    if (is_jpeg_mime) {
        try {
            return decode_jpeg_file(path);
        } catch (...) {
            return decode_with_leptonica(path);
        }
    }
    if (mime_type == "image/png") {
        try {
            return decode_png_file(path);
        } catch (...) {
            return decode_with_leptonica(path);
        }
    }
    if (mime_type.rfind("image/", 0) == 0) {
        return decode_with_leptonica(path);
    }

    throw std::runtime_error("unsupported or corrupt image format");
}

void encode_jpeg_file(const ImageBuffer& image, const std::string& out_path, int quality) {
    if (image.empty()) {
        throw std::runtime_error("cannot encode empty image");
    }

    std::unique_ptr<std::FILE, FileCloser> file(std::fopen(out_path.c_str(), "wb"));
    if (!file) {
        throw std::runtime_error("failed to open JPEG output file: " + out_path);
    }

    jpeg_compress_struct cinfo{};
    JpegErrorManager jerr{};
    cinfo.err = jpeg_std_error(&jerr.pub);
    jerr.pub.error_exit = jpeg_error_exit_handler;
    jerr.pub.output_message = jpeg_output_message_noop;
    jerr.message[0] = '\0';

    if (setjmp(jerr.setjmp_buffer) != 0) {
        jpeg_destroy_compress(&cinfo);
        throw std::runtime_error(std::string("JPEG encode failed: ") + jerr.message);
    }

    jpeg_create_compress(&cinfo);
    jpeg_stdio_dest(&cinfo, file.get());

    cinfo.image_width = static_cast<JDIMENSION>(image.width);
    cinfo.image_height = static_cast<JDIMENSION>(image.height);
    cinfo.input_components = 3;
    cinfo.in_color_space = JCS_RGB;

    jpeg_set_defaults(&cinfo);
    jpeg_set_quality(&cinfo, std::clamp(quality, 10, 100), TRUE);
    jpeg_start_compress(&cinfo, TRUE);

    const std::size_t row_stride = static_cast<std::size_t>(image.width) * 3u;
    while (cinfo.next_scanline < cinfo.image_height) {
        const std::uint8_t* src = image.rgb.data() + static_cast<std::size_t>(cinfo.next_scanline) * row_stride;
        JSAMPROW row_ptr = const_cast<JSAMPROW>(src);
        jpeg_write_scanlines(&cinfo, &row_ptr, 1);
    }

    jpeg_finish_compress(&cinfo);
    jpeg_destroy_compress(&cinfo);
}

}
