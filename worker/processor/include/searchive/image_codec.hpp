#pragma once

#include "searchive/image_buffer.hpp"

#include <string>

namespace searchive {

ImageBuffer decode_jpeg_file(const std::string& path);
ImageBuffer decode_png_file(const std::string& path);
ImageBuffer decode_image_file(const std::string& path, const std::string& mime_type);
void encode_jpeg_file(const ImageBuffer& image, const std::string& out_path, int quality);

}
