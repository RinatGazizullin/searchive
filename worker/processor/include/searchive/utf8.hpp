#pragma once

#include <cstddef>
#include <string>
#include <string_view>

namespace searchive {

std::string sanitize_utf8(std::string_view input);
std::string normalize_extracted_text(std::string_view input);
std::string build_snippet(std::string_view text, std::size_t max_bytes);

}
