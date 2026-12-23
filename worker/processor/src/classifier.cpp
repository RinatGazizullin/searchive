#include "searchive/classifier.hpp"
#include "searchive/utf8.hpp"

#include <algorithm>
#include <array>
#include <cmath>
#include <cctype>
#include <cstdint>
#include <fstream>
#include <memory>
#include <numeric>
#include <set>
#include <string>
#include <vector>

#ifdef SEARCHIVE_HAVE_ONNXRUNTIME
#include <onnxruntime_cxx_api.h>
#endif

namespace searchive {

namespace {

std::string normalize_label(std::string raw) {
    raw = sanitize_utf8(raw);
    std::size_t start = 0;
    while (start < raw.size() && std::isspace(static_cast<unsigned char>(raw[start])) != 0) {
        ++start;
    }
    std::size_t end = raw.size();
    while (end > start && std::isspace(static_cast<unsigned char>(raw[end - 1])) != 0) {
        --end;
    }
    raw = raw.substr(start, end - start);

    const std::size_t colon = raw.find(':');
    if (colon != std::string::npos && colon < 8) {
        bool all_digits = colon > 0;
        for (std::size_t i = 0; i < colon; ++i) {
            if (!std::isdigit(static_cast<unsigned char>(raw[i]))) {
                all_digits = false;
                break;
            }
        }
        if (all_digits) {
            raw = raw.substr(colon + 1);
            std::size_t s = 0;
            while (s < raw.size() && std::isspace(static_cast<unsigned char>(raw[s])) != 0) {
                ++s;
            }
            raw = raw.substr(s);
        }
    }

    const std::size_t comma = raw.find(',');
    if (comma != std::string::npos) {
        raw = raw.substr(0, comma);
    }

    std::transform(raw.begin(), raw.end(), raw.begin(), [](unsigned char ch) {
        return static_cast<char>(std::tolower(ch));
    });

    end = raw.size();
    while (end > 0 && std::isspace(static_cast<unsigned char>(raw[end - 1])) != 0) {
        --end;
    }
    raw.resize(end);
    return raw;
}

std::vector<std::string> broad_category_tags(std::size_t class_idx, const std::string& label) {
    if ((class_idx >= 281u && class_idx <= 285u) || label.find("cat") != std::string::npos || label == "tabby") {
        return {"кот", "кошка", "cat"};
    }
    if ((class_idx >= 151u && class_idx <= 268u) || label.find("dog") != std::string::npos || label.find("terrier") != std::string::npos || label.find("retriever") != std::string::npos) {
        return {"собака", "dog"};
    }
    if ((class_idx >= 7u && class_idx <= 24u) || (class_idx >= 80u && class_idx <= 100u) || (class_idx >= 127u && class_idx <= 146u)) {
        return {"птица", "bird"};
    }
    if (class_idx >= 286u && class_idx <= 293u) {
        return {"дикая кошка", "животное"};
    }
    if (class_idx >= 294u && class_idx <= 297u) {
        return {"медведь", "bear"};
    }
    if (label.find("car") != std::string::npos || label.find("cab") != std::string::npos || label.find("limousine") != std::string::npos || label.find("jeep") != std::string::npos || label.find("minivan") != std::string::npos || label.find("convertible") != std::string::npos) {
        return {"машина", "автомобиль", "car"};
    }
    if (label.find("laptop") != std::string::npos || label.find("computer") != std::string::npos || label.find("monitor") != std::string::npos || label.find("keyboard") != std::string::npos) {
        return {"компьютер", "техника"};
    }
    if (label.find("phone") != std::string::npos || label.find("ipod") != std::string::npos) {
        return {"телефон", "техника"};
    }
    if (class_idx >= 923u && class_idx <= 969u) {
        return {"еда", "food"};
    }
    if (class_idx >= 970u && class_idx <= 980u) {
        return {"природа", "пейзаж"};
    }
    if (class_idx >= 985u && class_idx <= 986u) {
        return {"цветы", "растение"};
    }
    return {};
}

}

struct ImageClassifier::Impl {
    std::vector<std::string> labels;
    float threshold = 0.15f;
    std::size_t max_tags = 5;
    bool ready = false;
    std::string warning;
#ifdef SEARCHIVE_HAVE_ONNXRUNTIME
    std::unique_ptr<Ort::Env> env;
    std::unique_ptr<Ort::Session> session;
    std::string input_name;
    std::string output_name;
    bool nhwc_layout = false;
    int input_height = 224;
    int input_width = 224;
#endif
};

std::vector<std::string> ImageClassifier::load_labels(const std::string& labels_path) {
    std::vector<std::string> labels;
    if (labels_path.empty()) {
        return labels;
    }
    std::ifstream input(labels_path);
    if (!input.is_open()) {
        return labels;
    }
    std::string line;
    while (std::getline(input, line)) {
        std::string label = normalize_label(line);
        if (!label.empty()) {
            labels.push_back(std::move(label));
        }
    }
    return labels;
}

std::vector<std::string> ImageClassifier::select_top_tags(
    const std::vector<float>& logits,
    const std::vector<std::string>& labels,
    float threshold,
    std::size_t max_tags) {
    if (logits.empty() || labels.empty() || max_tags == 0) {
        return {};
    }

    const std::size_t count = std::min(logits.size(), labels.size());
    float max_logit = logits[0];
    for (std::size_t i = 1; i < count; ++i) {
        if (logits[i] > max_logit) {
            max_logit = logits[i];
        }
    }

    std::vector<double> probs(count, 0.0);
    double sum_exp = 0.0;
    for (std::size_t i = 0; i < count; ++i) {
        const double val = std::exp(static_cast<double>(logits[i] - max_logit));
        probs[i] = val;
        sum_exp += val;
    }
    if (sum_exp <= 0.0 || !std::isfinite(sum_exp)) {
        return {};
    }
    for (double& p : probs) {
        p /= sum_exp;
    }

    std::vector<std::size_t> indices(count);
    std::iota(indices.begin(), indices.end(), 0);
    std::sort(indices.begin(), indices.end(), [&](std::size_t a, std::size_t b) {
        return probs[a] > probs[b];
    });

    std::vector<std::string> tags;
    std::set<std::string> seen;
    std::vector<std::string> extra_broad;
    for (std::size_t idx : indices) {
        if (tags.size() >= max_tags) {
            break;
        }
        if (probs[idx] < static_cast<double>(threshold)) {
            break;
        }
        const std::string& label = labels[idx];
        if (!label.empty() && seen.insert(label).second) {
            tags.push_back(label);
            for (const std::string& broad : broad_category_tags(idx, label)) {
                extra_broad.push_back(broad);
            }
        }
    }
    for (const std::string& broad : extra_broad) {
        if (tags.size() >= max_tags) {
            break;
        }
        if (seen.insert(broad).second) {
            tags.push_back(broad);
        }
    }
    return tags;
}

ImageClassifier::ImageClassifier(
    const std::string& model_path,
    const std::string& labels_path,
    float threshold,
    std::size_t max_tags)
    : impl_(std::make_unique<Impl>()) {
    impl_->threshold = threshold;
    impl_->max_tags = max_tags;
    impl_->labels = load_labels(labels_path);

#ifdef SEARCHIVE_HAVE_ONNXRUNTIME
    if (model_path.empty()) {
        impl_->warning = "classification unavailable: ONNX model path not configured";
        return;
    }
    if (impl_->labels.empty()) {
        impl_->warning = "classification unavailable: label dictionary is empty or missing";
        return;
    }

    try {
        impl_->env = std::make_unique<Ort::Env>(ORT_LOGGING_LEVEL_WARNING, "searchive_classifier");
        Ort::SessionOptions opts;
        opts.SetIntraOpNumThreads(1);
        opts.SetInterOpNumThreads(1);
        opts.SetGraphOptimizationLevel(GraphOptimizationLevel::ORT_ENABLE_ALL);

        impl_->session = std::make_unique<Ort::Session>(*impl_->env, model_path.c_str(), opts);
        Ort::AllocatorWithDefaultOptions allocator;
        auto in_alloc = impl_->session->GetInputNameAllocated(0, allocator);
        auto out_alloc = impl_->session->GetOutputNameAllocated(0, allocator);
        impl_->input_name = in_alloc.get();
        impl_->output_name = out_alloc.get();

        const auto type_info = impl_->session->GetInputTypeInfo(0);
        const auto shape = type_info.GetTensorTypeAndShapeInfo().GetShape();
        if (shape.size() == 4) {
            if (shape[1] == 3) {
                impl_->nhwc_layout = false;
                if (shape[2] > 0 && shape[3] > 0) {
                    impl_->input_height = static_cast<int>(shape[2]);
                    impl_->input_width = static_cast<int>(shape[3]);
                }
            } else if (shape[3] == 3) {
                impl_->nhwc_layout = true;
                if (shape[1] > 0 && shape[2] > 0) {
                    impl_->input_height = static_cast<int>(shape[1]);
                    impl_->input_width = static_cast<int>(shape[2]);
                }
            }
        }
        impl_->ready = true;
    } catch (const std::exception& ex) {
        impl_->ready = false;
        impl_->warning = std::string("classification unavailable: ") + ex.what();
    }
#else
    (void)model_path;
    impl_->warning = "classification unavailable: onnxruntime not linked";
#endif
}

ImageClassifier::~ImageClassifier() = default;

bool ImageClassifier::is_available() const noexcept {
    return impl_ && impl_->ready;
}

const std::string& ImageClassifier::init_warning() const noexcept {
    return impl_->warning;
}

std::vector<std::string> ImageClassifier::classify(const ImageBuffer& image, std::vector<std::string>& warnings) {
    if (!is_available()) {
        if (!impl_->warning.empty()) {
            warnings.push_back(impl_->warning);
        }
        return {};
    }
    if (image.empty()) {
        return {};
    }

#ifdef SEARCHIVE_HAVE_ONNXRUNTIME
    try {
        constexpr std::array<float, 3> kMean = {0.485f, 0.456f, 0.406f};
        constexpr std::array<float, 3> kStd = {0.229f, 0.224f, 0.225f};

        const ImageBuffer resized = image.resize_and_center_crop(impl_->input_width, impl_->input_height, 0.875);
        const std::size_t plane_size = static_cast<std::size_t>(impl_->input_width) * static_cast<std::size_t>(impl_->input_height);
        std::vector<float> input_tensor_values(plane_size * 3u);

        if (impl_->nhwc_layout) {
            for (std::size_t i = 0; i < plane_size; ++i) {
                for (std::size_t c = 0; c < 3u; ++c) {
                    const float norm = (static_cast<float>(resized.rgb[i * 3u + c]) / 255.0f - kMean[c]) / kStd[c];
                    input_tensor_values[i * 3u + c] = norm;
                }
            }
        } else {
            for (std::size_t i = 0; i < plane_size; ++i) {
                for (std::size_t c = 0; c < 3u; ++c) {
                    const float norm = (static_cast<float>(resized.rgb[i * 3u + c]) / 255.0f - kMean[c]) / kStd[c];
                    input_tensor_values[c * plane_size + i] = norm;
                }
            }
        }

        std::array<std::int64_t, 4> shape{};
        if (impl_->nhwc_layout) {
            shape = {1, impl_->input_height, impl_->input_width, 3};
        } else {
            shape = {1, 3, impl_->input_height, impl_->input_width};
        }

        Ort::MemoryInfo mem_info = Ort::MemoryInfo::CreateCpu(OrtArenaAllocator, OrtMemTypeDefault);
        Ort::Value input_tensor = Ort::Value::CreateTensor<float>(
            mem_info,
            input_tensor_values.data(),
            input_tensor_values.size(),
            shape.data(),
            shape.size());

        const char* input_names[] = {impl_->input_name.c_str()};
        const char* output_names[] = {impl_->output_name.c_str()};
        auto output_tensors = impl_->session->Run(
            Ort::RunOptions{nullptr},
            input_names,
            &input_tensor,
            1,
            output_names,
            1);

        if (output_tensors.empty() || !output_tensors[0].IsTensor()) {
            warnings.push_back("classification warning: empty model output");
            return {};
        }

        const std::size_t elem_count = output_tensors[0].GetTensorTypeAndShapeInfo().GetElementCount();
        const float* raw_logits = output_tensors[0].GetTensorData<float>();
        std::vector<float> logits(raw_logits, raw_logits + elem_count);
        return select_top_tags(logits, impl_->labels, impl_->threshold, impl_->max_tags);
    } catch (const std::exception& ex) {
        warnings.push_back(std::string("classification warning: ") + ex.what());
        return {};
    }
#else
    (void)image;
    return {};
#endif
}

}
