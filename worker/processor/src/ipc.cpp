#include "searchive/ipc.hpp"

#include <iostream>
#include <nlohmann/json.hpp>
#include <stdexcept>
#include <string>

namespace searchive {

ProcessRequest parse_request_json(const std::string& line) {
    const nlohmann::json j = nlohmann::json::parse(line);
    if (!j.is_object()) {
        throw std::runtime_error("IPC request must be a JSON object");
    }

    ProcessRequest req;
    req.input_path = j.value("input_path", "");
    req.file_kind = j.value("file_kind", "");
    req.mime_type = j.value("mime_type", "");
    req.file_name = j.value("file_name", "");
    req.preview_out_path = j.value("preview_out_path", "");
    req.full_text_out_path = j.value("full_text_out_path", "");
    return req;
}

std::string serialize_response_json(const ProcessResponse& response) {
    nlohmann::json exif_json = nlohmann::json::object();
    if (response.exif.taken_at.has_value()) {
        exif_json["taken_at"] = *response.exif.taken_at;
    }
    if (response.exif.camera_model.has_value()) {
        exif_json["camera_model"] = *response.exif.camera_model;
    }
    if (response.exif.latitude.has_value()) {
        exif_json["latitude"] = *response.exif.latitude;
    }
    if (response.exif.longitude.has_value()) {
        exif_json["longitude"] = *response.exif.longitude;
    }

    nlohmann::json out = {
        {"sha256", response.sha256},
        {"actual_size", response.actual_size},
        {"preview_created", response.preview_created},
        {"full_text_created", response.full_text_created},
        {"snippet_text", response.snippet_text},
        {"auto_tags", response.auto_tags},
        {"exif", exif_json},
        {"warnings", response.warnings},
        {"error", response.error},
    };
    return out.dump(-1, ' ', false, nlohmann::json::error_handler_t::replace);
}

int run_ipc_loop(ContentProcessor& processor, std::istream& in, std::ostream& out) {
    std::string line;
    while (std::getline(in, line)) {
        if (!line.empty() && line.back() == '\r') {
            line.pop_back();
        }
        if (line.empty()) {
            continue;
        }

        ProcessResponse response;
        try {
            const ProcessRequest req = parse_request_json(line);
            response = processor.process(req);
        } catch (const std::exception& ex) {
            response.error = std::string("processor error: ") + ex.what();
        }

        out << serialize_response_json(response) << '\n';
        out.flush();
        if (!out.good()) {
            std::cerr << "ipc stdout write failed\n";
            return 1;
        }
    }
    return 0;
}

}
