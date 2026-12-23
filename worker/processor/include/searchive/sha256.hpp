#pragma once

#include <cstdint>
#include <string>

namespace searchive {

struct FileHashResult {
    std::string sha256_hex;
    std::int64_t size_bytes = 0;
};

FileHashResult compute_file_sha256(const std::string& path);

}
