#pragma once

#include "searchive/classifier.hpp"
#include "searchive/ocr_engine.hpp"
#include "searchive/types.hpp"

#include <memory>

namespace searchive {

class ContentProcessor {
public:
    explicit ContentProcessor(ProcessorConfig config);
    ~ContentProcessor() = default;

    ProcessResponse process(const ProcessRequest& request);

private:
    ProcessorConfig config_;
    std::unique_ptr<OcrEngine> ocr_engine_;
    std::unique_ptr<ImageClassifier> classifier_;
};

}
