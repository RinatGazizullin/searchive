#pragma once

#include "searchive/image_buffer.hpp"

#include <cstddef>
#include <memory>
#include <string>
#include <vector>

namespace searchive {

class ImageClassifier {
public:
    ImageClassifier(
        const std::string& model_path,
        const std::string& labels_path,
        float threshold,
        std::size_t max_tags);
    ~ImageClassifier();

    ImageClassifier(const ImageClassifier&) = delete;
    ImageClassifier& operator=(const ImageClassifier&) = delete;

    bool is_available() const noexcept;
    const std::string& init_warning() const noexcept;
    std::vector<std::string> classify(const ImageBuffer& image, std::vector<std::string>& warnings);

    static std::vector<std::string> load_labels(const std::string& labels_path);
    static std::vector<std::string> select_top_tags(
        const std::vector<float>& logits,
        const std::vector<std::string>& labels,
        float threshold,
        std::size_t max_tags);

private:
    struct Impl;
    std::unique_ptr<Impl> impl_;
};

}
