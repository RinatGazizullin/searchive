#pragma once

#include <cstdint>
#include <vector>

namespace searchive {

struct ImageBuffer {
    int width = 0;
    int height = 0;
    std::vector<std::uint8_t> rgb;

    bool empty() const noexcept;
    ImageBuffer downscale_max_side(int max_side) const;
    ImageBuffer resize_exact(int target_width, int target_height) const;
};

}
