#include "searchive/sha256.hpp"

#include <array>
#include <fstream>
#include <iomanip>
#include <memory>
#include <openssl/evp.h>
#include <sstream>
#include <stdexcept>

namespace searchive {

namespace {

struct EvpMdCtxDeleter {
    void operator()(EVP_MD_CTX* ctx) const noexcept {
        EVP_MD_CTX_free(ctx);
    }
};

}

FileHashResult compute_file_sha256(const std::string& path) {
    std::ifstream input(path, std::ios::binary);
    if (!input.is_open()) {
        throw std::runtime_error("failed to open file for hashing: " + path);
    }

    std::unique_ptr<EVP_MD_CTX, EvpMdCtxDeleter> ctx(EVP_MD_CTX_new());
    if (!ctx) {
        throw std::runtime_error("failed to allocate OpenSSL EVP_MD_CTX");
    }

    if (EVP_DigestInit_ex(ctx.get(), EVP_sha256(), nullptr) != 1) {
        throw std::runtime_error("failed to initialize SHA-256 digest");
    }

    std::array<char, 65536> buffer{};
    std::int64_t total_size = 0;

    while (input) {
        input.read(buffer.data(), static_cast<std::streamsize>(buffer.size()));
        const std::streamsize bytes_read = input.gcount();
        if (bytes_read > 0) {
            if (EVP_DigestUpdate(ctx.get(), buffer.data(), static_cast<std::size_t>(bytes_read)) != 1) {
                throw std::runtime_error("failed to update SHA-256 digest");
            }
            total_size += static_cast<std::int64_t>(bytes_read);
        }
    }

    if (input.bad()) {
        throw std::runtime_error("I/O error while reading file for hashing: " + path);
    }

    std::array<unsigned char, EVP_MAX_MD_SIZE> digest{};
    unsigned int digest_len = 0;
    if (EVP_DigestFinal_ex(ctx.get(), digest.data(), &digest_len) != 1) {
        throw std::runtime_error("failed to finalize SHA-256 digest");
    }

    std::ostringstream hex;
    hex << std::hex << std::setfill('0');
    for (unsigned int i = 0; i < digest_len; ++i) {
        hex << std::setw(2) << static_cast<unsigned int>(digest[i]);
    }

    return FileHashResult{hex.str(), total_size};
}

}
