#pragma once

#include "searchive/ocr_engine.hpp"
#include "searchive/types.hpp"

#include <string>
#include <vector>

namespace searchive {

struct PdfExtractionResult {
    std::string text;
    bool preview_created = false;
};

PdfExtractionResult extract_pdf_document(
    const std::string& path,
    const std::string& preview_out_path,
    const ProcessorConfig& config,
    OcrEngine& ocr_engine,
    std::vector<std::string>& warnings);

}
