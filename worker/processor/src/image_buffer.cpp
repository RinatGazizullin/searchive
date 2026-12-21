#include "searchive/image_buffer.hpp"

#include <algorithm>
#include <cmath>
#include <cstddef>

namespace searchive {

bool ImageBuffer::empty() const noexcept {
    return width <= 0 || height <= 0 ||
        rgb.size() < static_cast<std::size_t>(width) * static_cast<std::size_t>(height) * 3u;
}

ImageBuffer ImageBuffer::downscale_max_side(int max_side) const {
    if (empty() || max_side <= 0) {
        return *this;
    }
    const int longest = std::max(width, height);
    if (longest <= max_side) {
        return *this;
    }
    const double scale = static_cast<double>(max_side) / static_cast<double>(longest);
    const int target_w = std::max(1, static_cast<int>(std::lround(static_cast<double>(width) * scale)));
    const int target_h = std::max(1, static_cast<int>(std::lround(static_cast<double>(height) * scale)));
    return resize_exact(target_w, target_h);
}

ImageBuffer ImageBuffer::resize_exact(int target_width, int target_height) const {
    if (empty() || target_width <= 0 || target_height <= 0) {
        return {};
    }
    if (target_width == width && target_height == height) {
        return *this;
    }

    ImageBuffer out;
    out.width = target_width;
    out.height = target_height;
    out.rgb.resize(static_cast<std::size_t>(target_width) * static_cast<std::size_t>(target_height) * 3u);

    const double scale_x = static_cast<double>(width) / static_cast<double>(target_width);
    const double scale_y = static_cast<double>(height) / static_cast<double>(target_height);

    for (int y = 0; y < target_height; ++y) {
        const double src_y = (static_cast<double>(y) + 0.5) * scale_y - 0.5;
        const int y0 = std::clamp(static_cast<int>(std::floor(src_y)), 0, height - 1);
        const int y1 = std::clamp(y0 + 1, 0, height - 1);
        const double wy = std::clamp(src_y - static_cast<double>(y0), 0.0, 1.0);

        for (int x = 0; x < target_width; ++x) {
            const double src_x = (static_cast<double>(x) + 0.5) * scale_x - 0.5;
            const int x0 = std::clamp(static_cast<int>(std::floor(src_x)), 0, width - 1);
            const int x1 = std::clamp(x0 + 1, 0, width - 1);
            const double wx = std::clamp(src_x - static_cast<double>(x0), 0.0, 1.0);

            const std::size_t idx00 = (static_cast<std::size_t>(y0) * static_cast<std::size_t>(width) + static_cast<std::size_t>(x0)) * 3u;
            const std::size_t idx10 = (static_cast<std::size_t>(y0) * static_cast<std::size_t>(width) + static_cast<std::size_t>(x1)) * 3u;
            const std::size_t idx01 = (static_cast<std::size_t>(y1) * static_cast<std::size_t>(width) + static_cast<std::size_t>(x0)) * 3u;
            const std::size_t idx11 = (static_cast<std::size_t>(y1) * static_cast<std::size_t>(width) + static_cast<std::size_t>(x1)) * 3u;
            const std::size_t dst_idx = (static_cast<std::size_t>(y) * static_cast<std::size_t>(target_width) + static_cast<std::size_t>(x)) * 3u;

            for (std::size_t c = 0; c < 3u; ++c) {
                const double top = static_cast<double>(rgb[idx00 + c]) * (1.0 - wx) + static_cast<double>(rgb[idx10 + c]) * wx;
                const double bottom = static_cast<double>(rgb[idx01 + c]) * (1.0 - wx) + static_cast<double>(rgb[idx11 + c]) * wx;
                const double value = top * (1.0 - wy) + bottom * wy;
                out.rgb[dst_idx + c] = static_cast<std::uint8_t>(std::clamp(std::lround(value), 0L, 255L));
            }
        }
    }

    return out;
}

}
