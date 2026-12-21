#pragma once

#include "searchive/types.hpp"

#include <string>
#include <vector>

namespace searchive {

ExifMetadata extract_exif_metadata(const std::string& path, std::vector<std::string>& warnings);

}
