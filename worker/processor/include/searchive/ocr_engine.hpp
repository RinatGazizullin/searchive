#pragma once

#include "searchive/image_buffer.hpp"

#include <memory>
#include <string>
#include <vector>

namespace searchive {

class OcrEngine {
public:
    OcrEngine(const std::string& tessdata_dir, const std::string& languages);
    ~OcrEngine();

    OcrEngine(const OcrEngine&) = delete;
    OcrEngine& operator=(const OcrEngine&) = delete;

    bool is_available() const noexcept;
    const std::string& init_warning() const noexcept;
    std::string recognize(const ImageBuffer& image, int max_side, std::vector<std::string>& warnings);

private:
    struct Impl;
    std::unique_ptr<Impl> impl_;
};

}
