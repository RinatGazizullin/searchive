#include "searchive/pdf_extractor.hpp"
#include "searchive/image_buffer.hpp"
#include "searchive/image_codec.hpp"
#include "searchive/utf8.hpp"

#include <algorithm>
#include <cstdint>
#include <memory>
#include <poppler/cpp/poppler-document.h>
#include <poppler/cpp/poppler-image.h>
#include <poppler/cpp/poppler-page-renderer.h>
#include <poppler/cpp/poppler-page.h>
#include <stdexcept>
#include <string>

namespace searchive {

namespace {

ImageBuffer poppler_image_to_rgb(const poppler::image& img) {
    if (!img.is_valid() || img.width() <= 0 || img.height() <= 0) {
        return {};
    }

    ImageBuffer out;
    out.width = img.width();
    out.height = img.height();
    out.rgb.resize(static_cast<std::size_t>(out.width) * static_cast<std::size_t>(out.height) * 3u);

    const char* src_base = img.const_data();
    const int stride = img.bytes_per_row();
    const auto fmt = img.format();

    for (int y = 0; y < out.height; ++y) {
        const auto* src_row = reinterpret_cast<const std::uint8_t*>(src_base + static_cast<std::size_t>(y) * static_cast<std::size_t>(stride));
        std::uint8_t* dst_row = out.rgb.data() + static_cast<std::size_t>(y) * static_cast<std::size_t>(out.width) * 3u;

        if (fmt == poppler::image::format_rgb24) {
            std::copy_n(src_row, static_cast<std::size_t>(out.width) * 3u, dst_row);
        } else if (fmt == poppler::image::format_bgr24) {
            for (int x = 0; x < out.width; ++x) {
                dst_row[x * 3 + 0] = src_row[x * 3 + 2];
                dst_row[x * 3 + 1] = src_row[x * 3 + 1];
                dst_row[x * 3 + 2] = src_row[x * 3 + 0];
            }
        } else if (fmt == poppler::image::format_argb32) {
            for (int x = 0; x < out.width; ++x) {
                dst_row[x * 3 + 0] = src_row[x * 4 + 2];
                dst_row[x * 3 + 1] = src_row[x * 4 + 1];
                dst_row[x * 3 + 2] = src_row[x * 4 + 0];
            }
        } else if (fmt == poppler::image::format_gray8) {
            for (int x = 0; x < out.width; ++x) {
                const std::uint8_t g = src_row[x];
                dst_row[x * 3 + 0] = g;
                dst_row[x * 3 + 1] = g;
                dst_row[x * 3 + 2] = g;
            }
        } else {
            return {};
        }
    }
    return out;
}

ImageBuffer render_pdf_page(const poppler::page* page, double dpi) {
    poppler::page_renderer renderer;
    renderer.set_image_format(poppler::image::format_rgb24);
    renderer.set_render_hint(poppler::page_renderer::antialiasing, true);
    renderer.set_render_hint(poppler::page_renderer::text_antialiasing, true);
    const poppler::image rendered = renderer.render_page(page, dpi, dpi);
    return poppler_image_to_rgb(rendered);
}

}

PdfExtractionResult extract_pdf_document(
    const std::string& path,
    const std::string& preview_out_path,
    const ProcessorConfig& config,
    OcrEngine& ocr_engine,
    std::vector<std::string>& warnings) {
    std::unique_ptr<poppler::document> doc(poppler::document::load_from_file(path));
    if (!doc) {
        throw std::runtime_error("failed to load PDF document");
    }
    if (doc->is_locked()) {
        throw std::runtime_error("PDF document is encrypted and locked");
    }

    PdfExtractionResult result;
    const int page_count = doc->pages();
    std::string combined_text;
    int ocr_pages_used = 0;

    for (int i = 0; i < page_count; ++i) {
        std::unique_ptr<poppler::page> page(doc->create_page(i));
        if (!page) {
            warnings.push_back("pdf page load warning at page " + std::to_string(i + 1));
            continue;
        }

        const poppler::byte_array utf8_bytes = page->text().to_utf8();
        std::string page_text = normalize_extracted_text(
            std::string_view(utf8_bytes.data(), utf8_bytes.size()));

        ImageBuffer page_rendered;
        if (i == 0 && !preview_out_path.empty()) {
            try {
                page_rendered = render_pdf_page(page.get(), 150.0);
                if (!page_rendered.empty()) {
                    const ImageBuffer preview = page_rendered.downscale_max_side(config.preview_max_side);
                    encode_jpeg_file(preview, preview_out_path, config.preview_jpeg_quality);
                    result.preview_created = true;
                }
            } catch (const std::exception& ex) {
                warnings.push_back(std::string("pdf preview warning: ") + ex.what());
            }
        }

        if (page_text.empty() && ocr_pages_used < config.pdf_max_ocr_pages) {
            try {
                if (page_rendered.empty()) {
                    page_rendered = render_pdf_page(page.get(), 200.0);
                }
                if (!page_rendered.empty()) {
                    page_text = ocr_engine.recognize(page_rendered, config.ocr_max_side, warnings);
                    ++ocr_pages_used;
                }
            } catch (const std::exception& ex) {
                warnings.push_back("pdf ocr warning at page " + std::to_string(i + 1) + ": " + ex.what());
            }
        }

        if (!page_text.empty()) {
            if (!combined_text.empty()) {
                combined_text.push_back('\n');
            }
            combined_text += page_text;
        }
    }

    result.text = normalize_extracted_text(combined_text);
    return result;
}

}
