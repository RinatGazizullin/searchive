#include "searchive/processor.hpp"
#include "searchive/document_extractor.hpp"
#include "searchive/exif_extractor.hpp"
#include "searchive/image_codec.hpp"
#include "searchive/pdf_extractor.hpp"
#include "searchive/sha256.hpp"
#include "searchive/utf8.hpp"

#include <algorithm>
#include <cctype>
#include <fstream>
#include <stdexcept>
#include <string>

namespace searchive {

namespace {

std::string to_lower_copy(std::string value) {
    std::transform(value.begin(), value.end(), value.begin(), [](unsigned char ch) {
        return static_cast<char>(std::tolower(ch));
    });
    return value;
}

std::string lowercase_extension(const std::string& path_or_name) {
    const std::size_t dot = path_or_name.rfind('.');
    if (dot == std::string::npos) {
        return {};
    }
    return to_lower_copy(path_or_name.substr(dot));
}

bool is_pdf_document(const std::string& mime, const std::string& ext) {
    return mime == "application/pdf" || ext == ".pdf";
}

bool is_docx_document(const std::string& mime, const std::string& ext) {
    return mime == "application/vnd.openxmlformats-officedocument.wordprocessingml.document" || ext == ".docx";
}

bool is_odt_document(const std::string& mime, const std::string& ext) {
    return mime == "application/vnd.oasis.opendocument.text" || ext == ".odt";
}

bool is_plain_text_document(const std::string& mime, const std::string& ext) {
    return mime.rfind("text/", 0) == 0 ||
        mime == "application/json" ||
        mime == "application/xml" ||
        ext == ".txt" || ext == ".md" || ext == ".csv" || ext == ".log" || ext == ".json" || ext == ".xml";
}

bool is_supported_image(const std::string& mime, const std::string& ext) {
    return mime.rfind("image/", 0) == 0 ||
        ext == ".jpg" || ext == ".jpeg" || ext == ".jpe" || ext == ".jfif" ||
        ext == ".png" || ext == ".webp" || ext == ".gif" || ext == ".bmp" ||
        ext == ".tif" || ext == ".tiff" || ext == ".jp2";
}

void write_full_text_file(const std::string& out_path, const std::string& text) {
    std::ofstream output(out_path, std::ios::binary | std::ios::trunc);
    if (!output.is_open()) {
        throw std::runtime_error("failed to open full text output file: " + out_path);
    }
    output.write(text.data(), static_cast<std::streamsize>(text.size()));
    if (!output.good()) {
        throw std::runtime_error("failed to write full text output file: " + out_path);
    }
}

void deduplicate_warnings(std::vector<std::string>& warnings) {
    std::vector<std::string> unique;
    unique.reserve(warnings.size());
    for (const std::string& w : warnings) {
        if (!w.empty() && std::find(unique.begin(), unique.end(), w) == unique.end()) {
            unique.push_back(w);
        }
    }
    warnings = std::move(unique);
}

}

ContentProcessor::ContentProcessor(ProcessorConfig config)
    : config_(std::move(config)),
      ocr_engine_(std::make_unique<OcrEngine>(config_.tessdata_dir, config_.ocr_languages)),
      classifier_(std::make_unique<ImageClassifier>(
          config_.onnx_model_path,
          config_.imagenet_labels_path,
          config_.classification_threshold,
          config_.max_auto_tags)) {
}

ProcessResponse ContentProcessor::process(const ProcessRequest& request) {
    ProcessResponse response;

    if (request.input_path.empty()) {
        response.error = "input_path is required";
        return response;
    }

    try {
        const FileHashResult hashed = compute_file_sha256(request.input_path);
        response.sha256 = hashed.sha256_hex;
        response.actual_size = hashed.size_bytes;
    } catch (const std::exception& ex) {
        response.error = ex.what();
        return response;
    }

    const std::string kind = to_lower_copy(request.file_kind);
    const std::string mime = to_lower_copy(request.mime_type);
    const std::string ext = lowercase_extension(request.file_name.empty() ? request.input_path : request.file_name);

    std::string extracted_text;

    if (kind == "document" || (kind.empty() && (is_pdf_document(mime, ext) || is_docx_document(mime, ext) || is_odt_document(mime, ext) || is_plain_text_document(mime, ext)))) {
        try {
            if (is_pdf_document(mime, ext)) {
                const PdfExtractionResult pdf = extract_pdf_document(
                    request.input_path,
                    request.preview_out_path,
                    config_,
                    *ocr_engine_,
                    response.warnings);
                extracted_text = pdf.text;
                response.preview_created = pdf.preview_created;
            } else if (is_docx_document(mime, ext)) {
                extracted_text = extract_docx_text(request.input_path, response.warnings);
            } else if (is_odt_document(mime, ext)) {
                extracted_text = extract_odt_text(request.input_path, response.warnings);
            } else if (is_plain_text_document(mime, ext)) {
                extracted_text = extract_plain_text_file(request.input_path);
            } else {
                response.warnings.push_back("unsupported document format: " + mime);
            }
        } catch (const std::exception& ex) {
            response.error = ex.what();
            deduplicate_warnings(response.warnings);
            return response;
        }
    } else if (kind == "image" || (kind.empty() && is_supported_image(mime, ext))) {
        ImageBuffer image;
        try {
            image = decode_image_file(request.input_path, mime);
        } catch (const std::exception& ex) {
            response.error = ex.what();
            return response;
        }

        if (!request.preview_out_path.empty()) {
            try {
                const ImageBuffer preview = image.downscale_max_side(config_.preview_max_side);
                encode_jpeg_file(preview, request.preview_out_path, config_.preview_jpeg_quality);
                response.preview_created = true;
            } catch (const std::exception& ex) {
                response.warnings.push_back(std::string("image preview warning: ") + ex.what());
            }
        }

        response.exif = extract_exif_metadata(request.input_path, response.warnings);

        try {
            extracted_text = ocr_engine_->recognize(image, config_.ocr_max_side, response.warnings);
        } catch (const std::exception& ex) {
            response.warnings.push_back(std::string("ocr warning: ") + ex.what());
        }

        try {
            response.auto_tags = classifier_->classify(image, response.warnings);
        } catch (const std::exception& ex) {
            response.warnings.push_back(std::string("classification warning: ") + ex.what());
        }
    }

    if (!extracted_text.empty()) {
        response.snippet_text = build_snippet(extracted_text, config_.max_snippet_bytes);
        if (!request.full_text_out_path.empty()) {
            try {
                write_full_text_file(request.full_text_out_path, extracted_text);
                response.full_text_created = true;
            } catch (const std::exception& ex) {
                response.warnings.push_back(std::string("full text write warning: ") + ex.what());
            }
        }
    }

    deduplicate_warnings(response.warnings);
    return response;
}

}
