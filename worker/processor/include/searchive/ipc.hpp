#pragma once

#include "searchive/processor.hpp"
#include "searchive/types.hpp"

#include <istream>
#include <ostream>
#include <string>

namespace searchive {

ProcessRequest parse_request_json(const std::string& line);
std::string serialize_response_json(const ProcessResponse& response);
int run_ipc_loop(ContentProcessor& processor, std::istream& in, std::ostream& out);

}
