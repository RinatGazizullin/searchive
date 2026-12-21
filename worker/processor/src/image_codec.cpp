#include "searchive/image_codec.hpp"

#include <algorithm>
#include <array>
#include <csetjmp>
#include <cstdio>
#include <fstream>
#include <jpeglib.h>
#include <memory>
#include <png.h>
#include <stdexcept>
#include <string>

namespace searchive {

namespace {

constexpr int kMaxImageDimension = 30000;
constexpr std::size_t kMaxImagePixels = 100000000u;

struct FileCloser {
    void operator()(std::FILE* fp) const noexcept {
        if (fp != nullptr) {
            std::fclose(fp);
        }
    }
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

}

ImageBuffer decode_jpeg_file(const std::string& path) {
    std::unique_ptr<std::FILE, FileCloser> file(std::fopen(path.c_str(), "rb"));
    if (!file) {
        throw std::runtime_error("failed to open JPEG file: " + path);
    }

    jpeg_decompress_struct cinfo{};
    JpegErrorManager jerr{};
    cinfo.err = jpeg_std_error(&jerr.pub);
    jerr.pub.error_exit = jpeg_error_exit_handler;
    jerr.pub.output_message = jpeg_output_message_noop;
    jerr.message[0] = '\0';

    if (setjmp(jerr.setjmp_buffer) != 0) {
        jpeg_destroy_decompress(&cinfo);
        throw std::runtime_error(std::string("JPEG decode failed: ") + jerr.message);
    }

    jpeg_create_decompress(&cinfo);
    jpeg_stdio_src(&cinfo, file.get());
    jpeg_read_header(&cinfo, TRUE);
    cinfo.out_color_space = JCS_RGB;
    jpeg_start_decompress(&cinfo);

    const int width = static_cast<int>(cinfo.output_width);
    const int height = static_cast<int>(cinfo.output_height);
    validate_dimensions(width, height);

    ImageBuffer image;
    image.width = width;
    image.height = height;
    const std::size_t row_stride = static_cast<std::size_t>(width) * 3u;
    image.rgb.resize(row_stride * static_cast<std::size_t>(height));

    while (cinfo.output_scanline < cinfo.output_height) {
        JSAMPROW row_ptr = image.rgb.data() + static_cast<std::size_t>(cinfo.output_scanline) * row_stride;
        jpeg_read_scanlines(&cinfo, &row_ptr, 1);
    }

    jpeg_finish_decompress(&cinfo);
    jpeg_destroy_decompress(&cinfo);
    return image;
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
    std::array<unsigned char, 8> header{};
    std::ifstream probe(path, std::ios::binary);
    if (!probe.is_open()) {
        throw std::runtime_error("failed to open image file: " + path);
    }
    probe.read(reinterpret_cast<char*>(header.data()), static_cast<std::streamsize>(header.size()));
    const std::streamsize n = probe.gcount();

    if (n >= 3 && header[0] == 0xFFu && header[1] == 0xD8u && header[2] == 0xFFu) {
        return decode_jpeg_file(path);
    }
    if (n >= 8 && header[0] == 0x89u && header[1] == 0x50u && header[2] == 0x4Eu && header[3] == 0x47u &&
        header[4] == 0x0Du && header[5] == 0x0Au && header[6] == 0x1Au && header[7] == 0x0Au) {
        return decode_png_file(path);
    }

    if (mime_type == "image/jpeg" || mime_type == "image/jpg") {
        return decode_jpeg_file(path);
    }
    if (mime_type == "image/png") {
        return decode_png_file(path);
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
