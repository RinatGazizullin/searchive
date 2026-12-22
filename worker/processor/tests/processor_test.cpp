#include "searchive/classifier.hpp"
#include "searchive/document_extractor.hpp"
#include "searchive/exif_extractor.hpp"
#include "searchive/image_buffer.hpp"
#include "searchive/image_codec.hpp"
#include "searchive/ipc.hpp"
#include "searchive/processor.hpp"
#include "searchive/sha256.hpp"
#include "searchive/utf8.hpp"

#include <cmath>
#include <cstdio>
#include <cstdlib>
#include <exiv2/exiv2.hpp>
#include <filesystem>
#include <fstream>
#include <iostream>
#include <jpeglib.h>
#include <nlohmann/json.hpp>
#include <sstream>
#include <stdexcept>
#include <string>
#include <vector>

namespace {

void require_true(bool condition, const std::string& message) {
    if (!condition) {
        throw std::runtime_error("assertion failed: " + message);
    }
}

std::string read_file_all(const std::filesystem::path& path) {
    std::ifstream in(path, std::ios::binary);
    std::ostringstream ss;
    ss << in.rdbuf();
    return ss.str();
}

void test_utf8_and_snippet() {
    const std::string raw = std::string("\xEF\xBB\xBF") + "Hello\r\n\r\n\r\nWorld   \t\xFF\xFE  Привет";
    const std::string normalized = searchive::normalize_extracted_text(raw);
    require_true(normalized.find("Hello") != std::string::npos, "normalized contains Hello");
    require_true(normalized.find("World") != std::string::npos, "normalized contains World");
    require_true(normalized.find("Привет") != std::string::npos, "normalized preserves Cyrillic UTF-8");
    require_true(normalized.find("\r") == std::string::npos, "normalized strips CR");

    const std::string cyr = "Поиск по документам и изображениям в системе Серчи";
    const std::string snippet = searchive::build_snippet(cyr, 20);
    require_true(!snippet.empty() && snippet.size() <= 20, "snippet respects max byte limit");
    require_true(searchive::sanitize_utf8(snippet) == snippet, "snippet ends on valid UTF-8 boundary");
}

void test_image_buffer_downscale() {
    searchive::ImageBuffer buf;
    buf.width = 4000;
    buf.height = 2000;
    buf.rgb.assign(static_cast<std::size_t>(buf.width) * static_cast<std::size_t>(buf.height) * 3u, 128u);

    const searchive::ImageBuffer scaled = buf.downscale_max_side(2000);
    require_true(scaled.width == 2000, "downscale width is 2000");
    require_true(scaled.height == 1000, "downscale height is 1000");

    const searchive::ImageBuffer resized = scaled.resize_exact(224, 224);
    require_true(resized.width == 224 && resized.height == 224, "exact resize produces 224x224");

    const searchive::ImageBuffer cropped = buf.resize_and_center_crop(224, 224, 0.875);
    require_true(cropped.width == 224 && cropped.height == 224, "resize_and_center_crop produces 224x224");
}

void write_synthetic_jpeg(
    const std::filesystem::path& path,
    int width,
    int height,
    J_COLOR_SPACE color_space,
    int components,
    const std::vector<unsigned char>& pixels,
    bool progressive,
    bool adobe_marker) {
    std::FILE* fp = std::fopen(path.c_str(), "wb");
    require_true(fp != nullptr, "open synthetic jpeg for write: " + path.string());
    jpeg_compress_struct cinfo{};
    jpeg_error_mgr jerr{};
    cinfo.err = jpeg_std_error(&jerr);
    jpeg_create_compress(&cinfo);
    jpeg_stdio_dest(&cinfo, fp);
    cinfo.image_width = static_cast<JDIMENSION>(width);
    cinfo.image_height = static_cast<JDIMENSION>(height);
    cinfo.input_components = components;
    cinfo.in_color_space = (color_space == JCS_YCCK) ? JCS_CMYK : color_space;
    jpeg_set_defaults(&cinfo);
    if (color_space == JCS_YCCK) {
        jpeg_set_colorspace(&cinfo, JCS_YCCK);
        cinfo.write_Adobe_marker = TRUE;
    } else if (color_space == JCS_CMYK) {
        jpeg_set_colorspace(&cinfo, JCS_CMYK);
        cinfo.write_Adobe_marker = adobe_marker ? TRUE : FALSE;
    }
    if (progressive) {
        jpeg_simple_progression(&cinfo);
    }
    jpeg_set_quality(&cinfo, 90, TRUE);
    jpeg_start_compress(&cinfo, TRUE);
    const std::size_t stride = static_cast<std::size_t>(width) * static_cast<std::size_t>(components);
    while (cinfo.next_scanline < cinfo.image_height) {
        JSAMPROW row = const_cast<JSAMPROW>(pixels.data() + static_cast<std::size_t>(cinfo.next_scanline) * stride);
        jpeg_write_scanlines(&cinfo, &row, 1);
    }
    jpeg_finish_compress(&cinfo);
    jpeg_destroy_compress(&cinfo);
    std::fclose(fp);
}

void write_minimal_bmp(const std::filesystem::path& path, int width, int height) {
    const int row_size = ((width * 3 + 3) / 4) * 4;
    const int pixel_bytes = row_size * height;
    const int file_size = 54 + pixel_bytes;
    std::vector<unsigned char> buf(static_cast<std::size_t>(file_size), 0u);
    buf[0] = 'B';
    buf[1] = 'M';
    buf[2] = static_cast<unsigned char>(file_size & 0xFF);
    buf[3] = static_cast<unsigned char>((file_size >> 8) & 0xFF);
    buf[10] = 54;
    buf[14] = 40;
    buf[18] = static_cast<unsigned char>(width & 0xFF);
    buf[22] = static_cast<unsigned char>(height & 0xFF);
    buf[26] = 1;
    buf[28] = 24;
    for (int y = 0; y < height; ++y) {
        for (int x = 0; x < width; ++x) {
            const std::size_t off = static_cast<std::size_t>(54 + y * row_size + x * 3);
            buf[off + 0] = 40u;
            buf[off + 1] = 180u;
            buf[off + 2] = 220u;
        }
    }
    std::ofstream out(path, std::ios::binary | std::ios::trunc);
    out.write(reinterpret_cast<const char*>(buf.data()), static_cast<std::streamsize>(buf.size()));
    require_true(out.good(), "write minimal bmp");
}

void test_jpeg_variants() {
    const std::filesystem::path tmp_dir = std::filesystem::temp_directory_path() / "searchive_jpeg_variants_test";
    std::filesystem::remove_all(tmp_dir);
    std::filesystem::create_directories(tmp_dir);

    {
        const auto p = tmp_dir / "cmyk_adobe.jpg";
        std::vector<unsigned char> cmyk(32u * 24u * 4u);
        for (std::size_t i = 0; i < 32u * 24u; ++i) {
            cmyk[i * 4 + 0] = 255u;
            cmyk[i * 4 + 1] = 0u;
            cmyk[i * 4 + 2] = 0u;
            cmyk[i * 4 + 3] = 255u;
        }
        write_synthetic_jpeg(p, 32, 24, JCS_CMYK, 4, cmyk, false, true);
        const auto img = searchive::decode_image_file(p.string(), "image/jpeg");
        require_true(img.width == 32 && img.height == 24, "adobe CMYK jpeg dimensions");
        require_true(img.rgb[0] > 230u && img.rgb[1] < 25u && img.rgb[2] < 25u, "adobe CMYK jpeg converted to red RGB");
    }

    {
        const auto p = tmp_dir / "ycck.jpg";
        std::vector<unsigned char> cmyk(32u * 24u * 4u);
        for (std::size_t i = 0; i < 32u * 24u; ++i) {
            cmyk[i * 4 + 0] = 0u;
            cmyk[i * 4 + 1] = 255u;
            cmyk[i * 4 + 2] = 0u;
            cmyk[i * 4 + 3] = 255u;
        }
        write_synthetic_jpeg(p, 32, 24, JCS_YCCK, 4, cmyk, true, true);
        const auto img = searchive::decode_image_file(p.string(), "image/jpeg");
        require_true(img.width == 32 && img.height == 24, "progressive YCCK jpeg dimensions");
        require_true(img.rgb[1] > 220u && img.rgb[0] < 35u && img.rgb[2] < 35u, "YCCK jpeg converted to green RGB");
    }

    {
        const auto p = tmp_dir / "gray_prog.jpg";
        std::vector<unsigned char> gray(40u * 30u, 180u);
        write_synthetic_jpeg(p, 40, 30, JCS_GRAYSCALE, 1, gray, true, false);
        const auto img = searchive::decode_image_file(p.string(), "image/pjpeg");
        require_true(img.width == 40 && img.height == 30, "progressive grayscale jpeg dimensions");
        require_true(img.rgb[0] > 165u && img.rgb[0] < 195u && img.rgb[0] == img.rgb[1] && img.rgb[1] == img.rgb[2], "grayscale jpeg expands to RGB");
    }

    {
        const auto raw_path = tmp_dir / "padded_src.jpg";
        const auto padded_path = tmp_dir / "padded.jpg";
        std::vector<unsigned char> rgb(24u * 16u * 3u, 100u);
        write_synthetic_jpeg(raw_path, 24, 16, JCS_RGB, 3, rgb, false, false);
        const std::string data = read_file_all(raw_path);
        std::ofstream out(padded_path, std::ios::binary | std::ios::trunc);
        const char pad[16] = {};
        out.write(pad, sizeof(pad));
        out.write(data.data(), static_cast<std::streamsize>(data.size()));
        out.close();

        const auto img = searchive::decode_image_file(padded_path.string(), "application/octet-stream");
        require_true(img.width == 24 && img.height == 16, "jpeg with leading padding decodes");
    }

    {
        const auto src_path = tmp_dir / "trunc_src.jpg";
        const auto trunc_path = tmp_dir / "truncated.jpg";
        std::vector<unsigned char> rgb(128u * 96u * 3u);
        for (std::size_t i = 0; i < rgb.size(); ++i) {
            rgb[i] = static_cast<unsigned char>((i * 37u) & 0xFFu);
        }
        write_synthetic_jpeg(src_path, 128, 96, JCS_RGB, 3, rgb, false, false);
        const std::string data = read_file_all(src_path);
        const std::size_t cut = data.size() * 3u / 4u;
        std::ofstream out(trunc_path, std::ios::binary | std::ios::trunc);
        out.write(data.data(), static_cast<std::streamsize>(cut));
        out.close();

        const auto img = searchive::decode_image_file(trunc_path.string(), "image/jpeg");
        require_true(img.width == 128 && img.height == 96, "truncated jpeg recovers partial scanlines");
    }

    {
        const auto p = tmp_dir / "rotated.jpg";
        std::vector<unsigned char> rgb(40u * 20u * 3u, 200u);
        write_synthetic_jpeg(p, 40, 20, JCS_RGB, 3, rgb, false, false);
        auto exiv_img = Exiv2::ImageFactory::open(p.string());
        exiv_img->readMetadata();
        Exiv2::ExifData exif;
        exif["Exif.Image.Orientation"] = std::uint16_t{6};
        exiv_img->setExifData(exif);
        exiv_img->writeMetadata();

        const auto img = searchive::decode_image_file(p.string(), "image/jpeg");
        require_true(img.width == 20 && img.height == 40, "EXIF orientation 6 swaps width and height");
    }

    {
        const auto p = tmp_dir / "mislabeled_bmp.jpg";
        write_minimal_bmp(p, 16, 12);
        const auto img = searchive::decode_image_file(p.string(), "image/jpeg");
        require_true(img.width == 16 && img.height == 12, "mislabeled BMP with .jpg extension decodes via leptonica");
        require_true(img.rgb[0] == 220u && img.rgb[1] == 180u && img.rgb[2] == 40u, "BMP RGB channel order matches");
    }

    std::filesystem::remove_all(tmp_dir);
}

void test_classifier_top_tags(const std::filesystem::path& labels_path) {
    const std::vector<std::string> labels = searchive::ImageClassifier::load_labels(labels_path.string());
    require_true(labels.size() >= 1000, "imagenet labels contain at least 1000 classes");

    std::vector<float> logits(labels.size(), -10.0f);
    logits[207] = 5.0f;
    logits[208] = 4.6f;
    logits[281] = 4.2f;
    const std::vector<std::string> tags = searchive::ImageClassifier::select_top_tags(logits, labels, 0.15f, 5);
    require_true(!tags.empty() && tags.size() <= 5, "select_top_tags returns between 1 and 5 tags");
    require_true(tags[0] == labels[207], "highest logit is ranked first");

    std::vector<float> flat_logits(labels.size(), 0.0f);
    const std::vector<std::string> no_tags = searchive::ImageClassifier::select_top_tags(flat_logits, labels, 0.15f, 5);
    require_true(no_tags.empty(), "uniform logits yield zero tags above threshold");
}

void test_processor_fixtures(
    const std::filesystem::path& testdata_dir,
    const std::filesystem::path& labels_path) {
    const std::filesystem::path tmp_dir = std::filesystem::temp_directory_path() / "searchive_processor_test_out";
    std::filesystem::remove_all(tmp_dir);
    std::filesystem::create_directories(tmp_dir);

    searchive::ProcessorConfig cfg;
    cfg.ocr_languages = "rus+eng";
    cfg.imagenet_labels_path = labels_path.string();
    searchive::ContentProcessor processor(cfg);

    {
        const auto txt_path = testdata_dir / "sample.txt";
        const auto hash = searchive::compute_file_sha256(txt_path.string());
        require_true(hash.sha256_hex.size() == 64, "sha256 is 64 hex chars");
        require_true(hash.size_bytes > 0, "txt size > 0");

        searchive::ProcessRequest req;
        req.input_path = txt_path.string();
        req.file_kind = "document";
        req.mime_type = "text/plain";
        req.file_name = "sample.txt";
        req.full_text_out_path = (tmp_dir / "txt_full.txt").string();

        const searchive::ProcessResponse resp = processor.process(req);
        require_true(resp.error.empty(), "txt processing succeeds: " + resp.error);
        require_true(resp.sha256 == hash.sha256_hex, "txt sha256 matches");
        require_true(resp.full_text_created, "txt full text file created");
        require_true(resp.snippet_text.find("Searchive") != std::string::npos, "txt snippet contains Searchive");
        require_true(resp.snippet_text.find("Серчи") != std::string::npos, "txt snippet contains Cyrillic");
    }

    {
        searchive::ProcessRequest req;
        req.input_path = (testdata_dir / "sample.docx").string();
        req.file_kind = "document";
        req.mime_type = "application/vnd.openxmlformats-officedocument.wordprocessingml.document";
        req.file_name = "sample.docx";
        req.full_text_out_path = (tmp_dir / "docx_full.txt").string();

        const searchive::ProcessResponse resp = processor.process(req);
        require_true(resp.error.empty(), "docx processing succeeds: " + resp.error);
        require_true(resp.full_text_created, "docx full text created");
        const std::string full = read_file_all(tmp_dir / "docx_full.txt");
        require_true(full.find("Quarterly") != std::string::npos, "docx extracts English paragraph");
        require_true(full.find("Отчёт") != std::string::npos, "docx extracts Russian paragraph");
    }

    {
        searchive::ProcessRequest req;
        req.input_path = (testdata_dir / "sample.odt").string();
        req.file_kind = "document";
        req.mime_type = "application/vnd.oasis.opendocument.text";
        req.file_name = "sample.odt";
        req.full_text_out_path = (tmp_dir / "odt_full.txt").string();

        const searchive::ProcessResponse resp = processor.process(req);
        require_true(resp.error.empty(), "odt processing succeeds: " + resp.error);
        require_true(resp.full_text_created, "odt full text created");
        const std::string full = read_file_all(tmp_dir / "odt_full.txt");
        require_true(full.find("OpenDocument") != std::string::npos, "odt extracts English text");
        require_true(full.find("Документ") != std::string::npos, "odt extracts Russian text");
    }

    {
        searchive::ProcessRequest req;
        req.input_path = (testdata_dir / "sample.pdf").string();
        req.file_kind = "document";
        req.mime_type = "application/pdf";
        req.file_name = "sample.pdf";
        req.preview_out_path = (tmp_dir / "pdf_preview.jpg").string();
        req.full_text_out_path = (tmp_dir / "pdf_full.txt").string();

        const searchive::ProcessResponse resp = processor.process(req);
        require_true(resp.error.empty(), "pdf processing succeeds: " + resp.error);
        require_true(resp.preview_created, "pdf preview generated");
        require_true(std::filesystem::exists(tmp_dir / "pdf_preview.jpg"), "pdf preview file exists");
        require_true(resp.full_text_created, "pdf full text created");
        const std::string full = read_file_all(tmp_dir / "pdf_full.txt");
        require_true(full.find("Searchive PDF Fixture") != std::string::npos, "pdf text layer extracted");
    }

    {
        searchive::ProcessRequest req;
        req.input_path = (testdata_dir / "sample_scan.pdf").string();
        req.file_kind = "document";
        req.mime_type = "application/pdf";
        req.file_name = "sample_scan.pdf";
        req.preview_out_path = (tmp_dir / "scan_preview.jpg").string();
        req.full_text_out_path = (tmp_dir / "scan_full.txt").string();

        const searchive::ProcessResponse resp = processor.process(req);
        require_true(resp.error.empty(), "scanned pdf processing succeeds: " + resp.error);
        require_true(resp.preview_created, "scanned pdf preview created");
        require_true(resp.full_text_created, "scanned pdf ocr fallback produced text");
        const std::string full = read_file_all(tmp_dir / "scan_full.txt");
        require_true(full.find("SEARCHIVE") != std::string::npos || full.find("SCAN") != std::string::npos,
            "scanned pdf ocr fallback extracted text: " + full);
    }

    {
        searchive::ProcessRequest req;
        req.input_path = (testdata_dir / "sample.jpg").string();
        req.file_kind = "image";
        req.mime_type = "image/jpeg";
        req.file_name = "sample.jpg";
        req.preview_out_path = (tmp_dir / "jpg_preview.jpg").string();
        req.full_text_out_path = (tmp_dir / "jpg_full.txt").string();

        const searchive::ProcessResponse resp = processor.process(req);
        require_true(resp.error.empty(), "jpeg processing succeeds: " + resp.error);
        require_true(resp.preview_created, "jpeg preview created");
        require_true(resp.exif.taken_at.has_value(), "jpeg exif taken_at extracted");
        require_true(resp.exif.taken_at->rfind("2024-05-10T14:30:00", 0) == 0, "jpeg exif taken_at value matches");
        require_true(resp.exif.camera_model.has_value(), "jpeg exif camera_model extracted");
        require_true(resp.exif.camera_model->find("Canon") != std::string::npos, "jpeg exif camera_model contains Canon");
        require_true(resp.exif.latitude.has_value() && resp.exif.longitude.has_value(), "jpeg exif GPS extracted");
        require_true(std::abs(*resp.exif.latitude - 59.93428) < 0.01, "jpeg exif latitude matches");
        require_true(std::abs(*resp.exif.longitude - 30.3351) < 0.01, "jpeg exif longitude matches");
        require_true(resp.full_text_created, "jpeg ocr produced text");
        const std::string full = read_file_all(tmp_dir / "jpg_full.txt");
        require_true(full.find("SEARCHIVE") != std::string::npos || full.find("2026") != std::string::npos,
            "jpeg ocr extracted text: " + full);
    }

    {
        searchive::ProcessRequest req;
        req.input_path = (testdata_dir / "sample.png").string();
        req.file_kind = "image";
        req.mime_type = "image/png";
        req.file_name = "sample.png";
        req.preview_out_path = (tmp_dir / "png_preview.jpg").string();
        req.full_text_out_path = (tmp_dir / "png_full.txt").string();

        const searchive::ProcessResponse resp = processor.process(req);
        require_true(resp.error.empty(), "png processing succeeds without EXIF (REL-10): " + resp.error);
        require_true(resp.preview_created, "png preview created");
        require_true(!resp.exif.taken_at.has_value(), "png has no EXIF taken_at");
    }

    {
        searchive::ProcessRequest req;
        req.input_path = (testdata_dir / "corrupt.bin").string();
        req.file_kind = "image";
        req.mime_type = "image/jpeg";
        req.file_name = "corrupt.jpg";

        const searchive::ProcessResponse resp = processor.process(req);
        require_true(!resp.error.empty(), "corrupt image returns error");
        require_true(resp.sha256.size() == 64, "corrupt image still computes sha256");
    }

    {
        nlohmann::json req1 = {
            {"input_path", (testdata_dir / "sample.txt").string()},
            {"file_kind", "document"},
            {"mime_type", "text/plain"},
            {"file_name", "sample.txt"},
            {"full_text_out_path", (tmp_dir / "ipc_full.txt").string()},
        };
        nlohmann::json req2 = {
            {"input_path", (testdata_dir / "corrupt.bin").string()},
            {"file_kind", "other"},
            {"mime_type", "application/octet-stream"},
            {"file_name", "corrupt.bin"},
        };

        std::istringstream in(req1.dump() + "\n" + req2.dump() + "\n");
        std::ostringstream out;
        const int rc = searchive::run_ipc_loop(processor, in, out);
        require_true(rc == 0, "ipc loop returns 0");

        std::istringstream out_lines(out.str());
        std::string line1;
        std::string line2;
        require_true(static_cast<bool>(std::getline(out_lines, line1)), "ipc produced line 1");
        require_true(static_cast<bool>(std::getline(out_lines, line2)), "ipc produced line 2");

        const auto j1 = nlohmann::json::parse(line1);
        const auto j2 = nlohmann::json::parse(line2);
        require_true(j1.at("error").get<std::string>().empty(), "ipc line 1 has no error");
        require_true(j1.at("sha256").get<std::string>().size() == 64, "ipc line 1 sha256");
        require_true(j2.at("error").get<std::string>().empty(), "ipc line 2 other kind succeeds");
        require_true(j2.at("actual_size").get<std::int64_t>() > 0, "ipc line 2 actual_size > 0");
    }

    std::filesystem::remove_all(tmp_dir);
}

}

int main(int argc, char** argv) {
    try {
        if (argc < 3) {
            std::cerr << "usage: processor_tests <testdata_dir> <imagenet_labels_path>\n";
            return 2;
        }
        const std::filesystem::path testdata_dir(argv[1]);
        const std::filesystem::path labels_path(argv[2]);

        test_utf8_and_snippet();
        test_image_buffer_downscale();
        test_jpeg_variants();
        test_classifier_top_tags(labels_path);
        test_processor_fixtures(testdata_dir, labels_path);
        std::cout << "all C++ processor tests passed\n";
        return 0;
    } catch (const std::exception& ex) {
        std::cerr << "test failure: " << ex.what() << '\n';
        return 1;
    }
}
