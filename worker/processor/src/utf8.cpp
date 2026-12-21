#include "searchive/utf8.hpp"

#include <cstdint>

namespace searchive {

namespace {

bool is_continuation_byte(unsigned char byte) noexcept {
    return (byte & 0xC0u) == 0x80u;
}

std::size_t valid_utf8_sequence_length(std::string_view input, std::size_t index) noexcept {
    const unsigned char b0 = static_cast<unsigned char>(input[index]);
    if (b0 <= 0x7Fu) {
        return 1;
    }
    if (b0 >= 0xC2u && b0 <= 0xDFu) {
        if (index + 1 < input.size() && is_continuation_byte(static_cast<unsigned char>(input[index + 1]))) {
            return 2;
        }
        return 0;
    }
    if (b0 >= 0xE0u && b0 <= 0xEFu) {
        if (index + 2 >= input.size()) {
            return 0;
        }
        const unsigned char b1 = static_cast<unsigned char>(input[index + 1]);
        const unsigned char b2 = static_cast<unsigned char>(input[index + 2]);
        if (!is_continuation_byte(b1) || !is_continuation_byte(b2)) {
            return 0;
        }
        if (b0 == 0xE0u && b1 < 0xA0u) {
            return 0;
        }
        if (b0 == 0xEDu && b1 >= 0xA0u) {
            return 0;
        }
        return 3;
    }
    if (b0 >= 0xF0u && b0 <= 0xF4u) {
        if (index + 3 >= input.size()) {
            return 0;
        }
        const unsigned char b1 = static_cast<unsigned char>(input[index + 1]);
        const unsigned char b2 = static_cast<unsigned char>(input[index + 2]);
        const unsigned char b3 = static_cast<unsigned char>(input[index + 3]);
        if (!is_continuation_byte(b1) || !is_continuation_byte(b2) || !is_continuation_byte(b3)) {
            return 0;
        }
        if (b0 == 0xF0u && b1 < 0x90u) {
            return 0;
        }
        if (b0 == 0xF4u && b1 >= 0x90u) {
            return 0;
        }
        return 4;
    }
    return 0;
}

}

std::string sanitize_utf8(std::string_view input) {
    if (input.size() >= 3 &&
        static_cast<unsigned char>(input[0]) == 0xEFu &&
        static_cast<unsigned char>(input[1]) == 0xBBu &&
        static_cast<unsigned char>(input[2]) == 0xBFu) {
        input.remove_prefix(3);
    }

    std::string out;
    out.reserve(input.size());

    std::size_t i = 0;
    while (i < input.size()) {
        const std::size_t seq_len = valid_utf8_sequence_length(input, i);
        if (seq_len == 1) {
            const unsigned char ch = static_cast<unsigned char>(input[i]);
            if (ch == '\n' || ch == '\r' || ch == '\t' || ch >= 0x20u) {
                if (ch != 0x7Fu) {
                    out.push_back(static_cast<char>(ch));
                }
            } else if (ch != '\0') {
                out.push_back(' ');
            }
            ++i;
        } else if (seq_len > 1) {
            out.append(input.data() + i, seq_len);
            i += seq_len;
        } else {
            out.push_back(' ');
            ++i;
        }
    }

    return out;
}

std::string normalize_extracted_text(std::string_view input) {
    const std::string clean = sanitize_utf8(input);
    std::string out;
    out.reserve(clean.size());

    bool prev_space = false;
    int consecutive_newlines = 0;

    for (std::size_t i = 0; i < clean.size(); ++i) {
        char ch = clean[i];
        if (ch == '\r') {
            if (i + 1 < clean.size() && clean[i + 1] == '\n') {
                ++i;
            }
            ch = '\n';
        }

        if (ch == '\n') {
            while (!out.empty() && out.back() == ' ') {
                out.pop_back();
            }
            if (!out.empty() && consecutive_newlines < 2) {
                out.push_back('\n');
                ++consecutive_newlines;
            }
            prev_space = false;
            continue;
        }

        if (ch == ' ' || ch == '\t') {
            if (!out.empty() && out.back() != '\n' && !prev_space) {
                out.push_back(' ');
                prev_space = true;
            }
            continue;
        }

        out.push_back(ch);
        prev_space = false;
        consecutive_newlines = 0;
    }

    while (!out.empty() && (out.back() == ' ' || out.back() == '\n')) {
        out.pop_back();
    }

    return out;
}

std::string build_snippet(std::string_view text, std::size_t max_bytes) {
    if (text.empty() || max_bytes == 0) {
        return {};
    }
    if (text.size() <= max_bytes) {
        return std::string(text);
    }

    std::size_t cut = max_bytes;
    while (cut > 0 && is_continuation_byte(static_cast<unsigned char>(text[cut]))) {
        --cut;
    }

    std::size_t word_cut = cut;
    while (word_cut > max_bytes / 2 && text[word_cut - 1] != ' ' && text[word_cut - 1] != '\n') {
        --word_cut;
    }
    if (word_cut > max_bytes / 2) {
        cut = word_cut;
    }

    while (cut > 0 && (text[cut - 1] == ' ' || text[cut - 1] == '\n')) {
        --cut;
    }

    return std::string(text.substr(0, cut));
}

}
