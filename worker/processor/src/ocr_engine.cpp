#include "searchive/ocr_engine.hpp"
#include "searchive/utf8.hpp"

#include <memory>
#include <string>
#include <tesseract/baseapi.h>

namespace searchive {

struct OcrEngine::Impl {
    tesseract::TessBaseAPI api;
    bool ready = false;
    std::string warning;
};

OcrEngine::OcrEngine(const std::string& tessdata_dir, const std::string& languages)
    : impl_(std::make_unique<Impl>()) {
    const char* datapath = tessdata_dir.empty() ? nullptr : tessdata_dir.c_str();
    const std::string requested = languages.empty() ? "rus+eng" : languages;

    if (impl_->api.Init(datapath, requested.c_str(), tesseract::OEM_LSTM_ONLY) == 0) {
        impl_->api.SetPageSegMode(tesseract::PSM_AUTO);
        impl_->ready = true;
        return;
    }

    if (requested != "eng" && impl_->api.Init(datapath, "eng", tesseract::OEM_LSTM_ONLY) == 0) {
        impl_->api.SetPageSegMode(tesseract::PSM_AUTO);
        impl_->ready = true;
        impl_->warning = "ocr initialized with fallback language eng instead of " + requested;
        return;
    }

    impl_->ready = false;
    impl_->warning = "ocr unavailable: failed to initialize tesseract for " + requested;
}

OcrEngine::~OcrEngine() {
    if (impl_ && impl_->ready) {
        impl_->api.End();
    }
}

bool OcrEngine::is_available() const noexcept {
    return impl_ && impl_->ready;
}

const std::string& OcrEngine::init_warning() const noexcept {
    return impl_->warning;
}

std::string OcrEngine::recognize(const ImageBuffer& image, int max_side, std::vector<std::string>& warnings) {
    if (!is_available()) {
        if (!impl_->warning.empty()) {
            warnings.push_back(impl_->warning);
        }
        return {};
    }
    if (image.empty()) {
        return {};
    }

    if (!impl_->warning.empty()) {
        warnings.push_back(impl_->warning);
    }

    const ImageBuffer scaled = image.downscale_max_side(max_side);
    impl_->api.Clear();
    impl_->api.SetImage(
        scaled.rgb.data(),
        scaled.width,
        scaled.height,
        3,
        scaled.width * 3);

    char* raw_text = impl_->api.GetUTF8Text();
    if (raw_text == nullptr) {
        warnings.push_back("ocr returned empty result");
        return {};
    }

    std::string text(raw_text);
    delete[] raw_text;
    return normalize_extracted_text(text);
}

}
