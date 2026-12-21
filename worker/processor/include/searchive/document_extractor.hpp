#pragma once

#include <string>
#include <vector>

namespace searchive {

std::string extract_plain_text_file(const std::string& path);
std::string extract_docx_text(const std::string& path, std::vector<std::string>& warnings);
std::string extract_odt_text(const std::string& path, std::vector<std::string>& warnings);

}
