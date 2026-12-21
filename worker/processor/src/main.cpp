#include "searchive/ipc.hpp"
#include "searchive/processor.hpp"
#include "searchive/types.hpp"

#include <algorithm>
#include <cstdlib>
#include <iostream>
#include <string>

namespace {

std::string get_env_string(const char* name, const std::string& fallback) {
    const char* value = std::getenv(name);
    if (value == nullptr || value[0] == '\0') {
        return fallback;
    }
    return std::string(value);
}

int get_env_int(const char* name, int fallback) {
    const char* value = std::getenv(name);
    if (value == nullptr || value[0] == '\0') {
        return fallback;
    }
    try {
        return std::stoi(value);
    } catch (...) {
        return fallback;
    }
}

float get_env_float(const char* name, float fallback) {
    const char* value = std::getenv(name);
    if (value == nullptr || value[0] == '\0') {
        return fallback;
    }
    try {
        return std::stof(value);
    } catch (...) {
        return fallback;
    }
}

}

int main() {
    std::ios::sync_with_stdio(false);

    searchive::ProcessorConfig config;
    config.tessdata_dir = get_env_string("TESSDATA_PREFIX", "");
    config.ocr_languages = get_env_string("OCR_LANGUAGES", "rus+eng");
    config.onnx_model_path = get_env_string("ONNX_MODEL_PATH", "");
    config.imagenet_labels_path = get_env_string("IMAGENET_LABELS_PATH", "");
    config.classification_threshold = get_env_float("CLASSIFICATION_THRESHOLD", 0.15f);
    config.max_auto_tags = static_cast<std::size_t>(std::max(1, get_env_int("MAX_AUTO_TAGS", 5)));
    config.preview_max_side = std::max(64, get_env_int("PREVIEW_MAX_SIDE", 512));
    config.preview_jpeg_quality = std::clamp(get_env_int("PREVIEW_JPEG_QUALITY", 82), 10, 100);
    config.ocr_max_side = std::max(256, get_env_int("OCR_MAX_SIDE", 2000));
    config.pdf_max_ocr_pages = std::max(1, get_env_int("PDF_MAX_OCR_PAGES", 25));

    try {
        searchive::ContentProcessor processor(std::move(config));
        return searchive::run_ipc_loop(processor, std::cin, std::cout);
    } catch (const std::exception& ex) {
        std::cerr << "fatal processor initialization error: " << ex.what() << '\n';
        return 1;
    }
}
