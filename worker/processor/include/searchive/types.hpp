#pragma once

#include <cstdint>
#include <optional>
#include <string>
#include <vector>

namespace searchive {

struct ExifMetadata {
    std::optional<std::string> taken_at;
    std::optional<std::string> camera_model;
    std::optional<double> latitude;
    std::optional<double> longitude;
};

struct ProcessRequest {
    std::string input_path;
    std::string file_kind;
    std::string mime_type;
    std::string file_name;
    std::string preview_out_path;
    std::string full_text_out_path;
};

struct ProcessResponse {
    std::string sha256;
    std::int64_t actual_size = 0;
    bool preview_created = false;
    bool full_text_created = false;
    std::string snippet_text;
    std::vector<std::string> auto_tags;
    ExifMetadata exif;
    std::vector<std::string> warnings;
    std::string error;
};

struct ProcessorConfig {
    std::string tessdata_dir;
    std::string ocr_languages = "rus+eng";
    std::string onnx_model_path;
    std::string imagenet_labels_path;
    float classification_threshold = 0.15f;
    std::size_t max_auto_tags = 5;
    int preview_max_side = 512;
    int preview_jpeg_quality = 82;
    int ocr_max_side = 2000;
    std::size_t max_snippet_bytes = 4096;
    int pdf_max_ocr_pages = 25;
};

}
