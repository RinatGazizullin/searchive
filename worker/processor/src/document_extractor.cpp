#include "searchive/document_extractor.hpp"
#include "searchive/utf8.hpp"

#include <algorithm>
#include <cstdint>
#include <fstream>
#include <memory>
#include <sstream>
#include <stdexcept>
#include <string>
#include <string_view>
#include <vector>
#include <zip.h>

#ifdef SEARCHIVE_HAVE_PUGIXML
#include <pugixml.hpp>
#elif defined(SEARCHIVE_HAVE_LIBXML2)
#include <libxml/parser.h>
#include <libxml/tree.h>
#endif

namespace searchive {

namespace {

constexpr std::size_t kMaxPlainTextBytes = 50u * 1024u * 1024u;
constexpr std::size_t kMaxXmlEntryBytes = 32u * 1024u * 1024u;

struct ZipCloser {
    void operator()(zip_t* archive) const noexcept {
        if (archive != nullptr) {
            zip_close(archive);
        }
    }
};

struct ZipFileCloser {
    void operator()(zip_file_t* file) const noexcept {
        if (file != nullptr) {
            zip_fclose(file);
        }
    }
};

std::string read_zip_entry(zip_t* archive, zip_uint64_t index) {
    zip_stat_t st{};
    zip_stat_init(&st);
    if (zip_stat_index(archive, index, 0, &st) != 0) {
        throw std::runtime_error("failed to stat archive entry");
    }
    if ((st.valid & ZIP_STAT_SIZE) != 0 && st.size > kMaxXmlEntryBytes) {
        throw std::runtime_error("archive XML entry exceeds size limit");
    }

    std::unique_ptr<zip_file_t, ZipFileCloser> zf(zip_fopen_index(archive, index, 0));
    if (!zf) {
        throw std::runtime_error("failed to open archive entry");
    }

    std::string content;
    if ((st.valid & ZIP_STAT_SIZE) != 0) {
        content.reserve(static_cast<std::size_t>(st.size));
    }

    char buf[16384];
    while (true) {
        const zip_int64_t n = zip_fread(zf.get(), buf, sizeof(buf));
        if (n < 0) {
            throw std::runtime_error("failed to read archive entry");
        }
        if (n == 0) {
            break;
        }
        if (content.size() + static_cast<std::size_t>(n) > kMaxXmlEntryBytes) {
            throw std::runtime_error("decompressed XML exceeds safety limit");
        }
        content.append(buf, static_cast<std::size_t>(n));
    }
    return content;
}

std::string local_xml_name(std::string_view name) {
    const std::size_t colon = name.find(':');
    if (colon == std::string_view::npos) {
        return std::string(name);
    }
    return std::string(name.substr(colon + 1));
}

#ifdef SEARCHIVE_HAVE_PUGIXML

void walk_docx_node(const pugi::xml_node& node, std::string& out) {
    if (node.type() == pugi::node_pcdata || node.type() == pugi::node_cdata) {
        return;
    }
    const std::string tag = local_xml_name(node.name());
    if (tag == "t") {
        out += node.text().as_string();
        return;
    }
    if (tag == "tab") {
        out.push_back('\t');
        return;
    }
    if (tag == "br" || tag == "cr") {
        out.push_back('\n');
        return;
    }

    for (const pugi::xml_node& child : node.children()) {
        walk_docx_node(child, out);
    }

    if (tag == "p" || tag == "tr") {
        out.push_back('\n');
    } else if (tag == "tc") {
        out.push_back(' ');
    }
}

void walk_odt_node(const pugi::xml_node& node, std::string& out) {
    if (node.type() == pugi::node_pcdata || node.type() == pugi::node_cdata) {
        out += node.value();
        return;
    }
    const std::string tag = local_xml_name(node.name());
    if (tag == "tab") {
        out.push_back('\t');
        return;
    }
    if (tag == "line-break") {
        out.push_back('\n');
        return;
    }
    if (tag == "s") {
        const int count = std::clamp(node.attribute("text:c").as_int(1), 1, 64);
        out.append(static_cast<std::size_t>(count), ' ');
        return;
    }

    for (const pugi::xml_node& child : node.children()) {
        walk_odt_node(child, out);
    }

    if (tag == "p" || tag == "h" || tag == "table-row") {
        out.push_back('\n');
    } else if (tag == "table-cell") {
        out.push_back(' ');
    }
}

std::string parse_docx_xml(const std::string& xml) {
    pugi::xml_document doc;
    const pugi::xml_parse_result parsed = doc.load_buffer(xml.data(), xml.size());
    if (!parsed) {
        throw std::runtime_error(std::string("DOCX XML parse error: ") + parsed.description());
    }
    std::string out;
    walk_docx_node(doc.document_element(), out);
    return out;
}

std::string parse_odt_xml(const std::string& xml) {
    pugi::xml_document doc;
    const pugi::xml_parse_result parsed = doc.load_buffer(xml.data(), xml.size());
    if (!parsed) {
        throw std::runtime_error(std::string("ODT XML parse error: ") + parsed.description());
    }
    std::string out;
    walk_odt_node(doc.document_element(), out);
    return out;
}

#elif defined(SEARCHIVE_HAVE_LIBXML2)

struct XmlDocDeleter {
    void operator()(xmlDocPtr doc) const noexcept {
        if (doc != nullptr) {
            xmlFreeDoc(doc);
        }
    }
};

void walk_docx_xml2(xmlNodePtr node, std::string& out) {
    for (xmlNodePtr cur = node; cur != nullptr; cur = cur->next) {
        if (cur->type != XML_ELEMENT_NODE) {
            continue;
        }
        const std::string tag = local_xml_name(reinterpret_cast<const char*>(cur->name));
        if (tag == "t") {
            xmlChar* content = xmlNodeGetContent(cur);
            if (content != nullptr) {
                out += reinterpret_cast<const char*>(content);
                xmlFree(content);
            }
            continue;
        }
        if (tag == "tab") {
            out.push_back('\t');
            continue;
        }
        if (tag == "br" || tag == "cr") {
            out.push_back('\n');
            continue;
        }

        walk_docx_xml2(cur->children, out);

        if (tag == "p" || tag == "tr") {
            out.push_back('\n');
        } else if (tag == "tc") {
            out.push_back(' ');
        }
    }
}

void walk_odt_xml2(xmlNodePtr node, std::string& out) {
    for (xmlNodePtr cur = node; cur != nullptr; cur = cur->next) {
        if (cur->type == XML_TEXT_NODE || cur->type == XML_CDATA_SECTION_NODE) {
            if (cur->content != nullptr) {
                out += reinterpret_cast<const char*>(cur->content);
            }
            continue;
        }
        if (cur->type != XML_ELEMENT_NODE) {
            continue;
        }
        const std::string tag = local_xml_name(reinterpret_cast<const char*>(cur->name));
        if (tag == "tab") {
            out.push_back('\t');
            continue;
        }
        if (tag == "line-break") {
            out.push_back('\n');
            continue;
        }
        if (tag == "s") {
            int count = 1;
            xmlChar* attr = xmlGetProp(cur, reinterpret_cast<const xmlChar*>("c"));
            if (attr != nullptr) {
                count = std::clamp(std::atoi(reinterpret_cast<const char*>(attr)), 1, 64);
                xmlFree(attr);
            }
            out.append(static_cast<std::size_t>(count), ' ');
            continue;
        }

        walk_odt_xml2(cur->children, out);

        if (tag == "p" || tag == "h" || tag == "table-row") {
            out.push_back('\n');
        } else if (tag == "table-cell") {
            out.push_back(' ');
        }
    }
}

std::string parse_docx_xml(const std::string& xml) {
    std::unique_ptr<xmlDoc, XmlDocDeleter> doc(
        xmlReadMemory(xml.data(), static_cast<int>(xml.size()), "document.xml", nullptr, XML_PARSE_NOERROR | XML_PARSE_NOWARNING | XML_PARSE_NONET));
    if (!doc) {
        throw std::runtime_error("DOCX XML parse error");
    }
    std::string out;
    walk_docx_xml2(xmlDocGetRootElement(doc.get()), out);
    return out;
}

std::string parse_odt_xml(const std::string& xml) {
    std::unique_ptr<xmlDoc, XmlDocDeleter> doc(
        xmlReadMemory(xml.data(), static_cast<int>(xml.size()), "content.xml", nullptr, XML_PARSE_NOERROR | XML_PARSE_NOWARNING | XML_PARSE_NONET));
    if (!doc) {
        throw std::runtime_error("ODT XML parse error");
    }
    std::string out;
    walk_odt_xml2(xmlDocGetRootElement(doc.get()), out);
    return out;
}

#endif

}

std::string extract_plain_text_file(const std::string& path) {
    std::ifstream input(path, std::ios::binary);
    if (!input.is_open()) {
        throw std::runtime_error("failed to open text file: " + path);
    }

    std::string raw;
    char buf[16384];
    while (input && raw.size() < kMaxPlainTextBytes) {
        const std::size_t remaining = kMaxPlainTextBytes - raw.size();
        const std::size_t to_read = std::min(sizeof(buf), remaining);
        input.read(buf, static_cast<std::streamsize>(to_read));
        const std::streamsize n = input.gcount();
        if (n > 0) {
            raw.append(buf, static_cast<std::size_t>(n));
        }
    }

    return normalize_extracted_text(raw);
}

std::string extract_docx_text(const std::string& path, std::vector<std::string>& warnings) {
    int err = 0;
    std::unique_ptr<zip_t, ZipCloser> archive(zip_open(path.c_str(), ZIP_RDONLY, &err));
    if (!archive) {
        throw std::runtime_error("failed to open DOCX archive");
    }

    const zip_int64_t num_entries = zip_get_num_entries(archive.get(), 0);
    std::vector<std::pair<std::string, zip_uint64_t>> targets;
    for (zip_int64_t i = 0; i < num_entries; ++i) {
        const char* raw_name = zip_get_name(archive.get(), static_cast<zip_uint64_t>(i), 0);
        if (raw_name == nullptr) {
            continue;
        }
        const std::string name(raw_name);
        if (name == "word/document.xml" ||
            (name.rfind("word/header", 0) == 0 && name.ends_with(".xml")) ||
            (name.rfind("word/footer", 0) == 0 && name.ends_with(".xml"))) {
            targets.emplace_back(name, static_cast<zip_uint64_t>(i));
        }
    }

    if (targets.empty()) {
        throw std::runtime_error("DOCX archive missing word/document.xml");
    }

    std::sort(targets.begin(), targets.end(), [](const auto& a, const auto& b) {
        if (a.first == "word/document.xml") {
            return true;
        }
        if (b.first == "word/document.xml") {
            return false;
        }
        return a.first < b.first;
    });

    std::string combined;
    bool extracted_main = false;
    for (const auto& [name, idx] : targets) {
        try {
            const std::string xml = read_zip_entry(archive.get(), idx);
            const std::string part = parse_docx_xml(xml);
            if (!part.empty()) {
                if (!combined.empty()) {
                    combined.push_back('\n');
                }
                combined += part;
            }
            if (name == "word/document.xml") {
                extracted_main = true;
            }
        } catch (const std::exception& ex) {
            if (name == "word/document.xml") {
                throw;
            }
            warnings.push_back("docx part warning (" + name + "): " + ex.what());
        }
    }

    if (!extracted_main) {
        throw std::runtime_error("DOCX archive missing readable word/document.xml");
    }

    return normalize_extracted_text(combined);
}

std::string extract_odt_text(const std::string& path, std::vector<std::string>& warnings) {
    (void)warnings;
    int err = 0;
    std::unique_ptr<zip_t, ZipCloser> archive(zip_open(path.c_str(), ZIP_RDONLY, &err));
    if (!archive) {
        throw std::runtime_error("failed to open ODT archive");
    }

    const zip_int64_t idx = zip_name_locate(archive.get(), "content.xml", 0);
    if (idx < 0) {
        throw std::runtime_error("ODT archive missing content.xml");
    }

    const std::string xml = read_zip_entry(archive.get(), static_cast<zip_uint64_t>(idx));
    return normalize_extracted_text(parse_odt_xml(xml));
}

}
