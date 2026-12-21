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
#include <cstdlib>
#include <filesystem>
#include <fstream>
#include <iostream>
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
        test_classifier_top_tags(labels_path);
        test_processor_fixtures(testdata_dir, labels_path);
        std::cout << "all C++ processor tests passed\n";
        return 0;
    } catch (const std::exception& ex) {
        std::cerr << "test failure: " << ex.what() << '\n';
        return 1;
    }
}
