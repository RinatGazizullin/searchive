#include "searchive/exif_extractor.hpp"
#include "searchive/utf8.hpp"

#include <cmath>
#include <cstdio>
#include <exiv2/exiv2.hpp>
#include <optional>
#include <string>

namespace searchive {

namespace {

std::string trim_string(const std::string& input) {
    std::size_t start = 0;
    while (start < input.size() && (input[start] == ' ' || input[start] == '\t' || input[start] == '\r' || input[start] == '\n')) {
        ++start;
    }
    std::size_t end = input.size();
    while (end > start && (input[end - 1] == ' ' || input[end - 1] == '\t' || input[end - 1] == '\r' || input[end - 1] == '\n')) {
        --end;
    }
    return input.substr(start, end - start);
}

std::optional<std::string> format_exif_datetime(const std::string& raw, const std::string& offset) {
    int year = 0;
    int month = 0;
    int day = 0;
    int hour = 0;
    int minute = 0;
    int second = 0;
    if (std::sscanf(raw.c_str(), "%d:%d:%d %d:%d:%d", &year, &month, &day, &hour, &minute, &second) != 6) {
        return std::nullopt;
    }
    if (year < 1900 || year > 2100 || month < 1 || month > 12 || day < 1 || day > 31 ||
        hour < 0 || hour > 23 || minute < 0 || minute > 59 || second < 0 || second > 60) {
        return std::nullopt;
    }

    char buf[32];
    std::snprintf(buf, sizeof(buf), "%04d-%02d-%02dT%02d:%02d:%02d", year, month, day, hour, minute, second);
    std::string iso(buf);

    const std::string clean_offset = trim_string(offset);
    if (clean_offset.size() == 6 && (clean_offset[0] == '+' || clean_offset[0] == '-') && clean_offset[3] == ':') {
        iso += clean_offset;
    } else {
        iso += "Z";
    }
    return iso;
}

std::optional<double> parse_gps_coordinate(const Exiv2::ExifData& exif, const char* key, const char* ref_key, double max_abs) {
    const auto coord_it = exif.findKey(Exiv2::ExifKey(key));
    if (coord_it == exif.end() || coord_it->count() < 3) {
        return std::nullopt;
    }

    auto to_double = [](const Exiv2::Rational& r) -> std::optional<double> {
        if (r.second == 0) {
            return std::nullopt;
        }
        return static_cast<double>(r.first) / static_cast<double>(r.second);
    };

    const auto deg = to_double(coord_it->toRational(0));
    const auto min = to_double(coord_it->toRational(1));
    const auto sec = to_double(coord_it->toRational(2));
    if (!deg || !min || !sec) {
        return std::nullopt;
    }

    double decimal = *deg + (*min / 60.0) + (*sec / 3600.0);
    if (!std::isfinite(decimal)) {
        return std::nullopt;
    }

    const auto ref_it = exif.findKey(Exiv2::ExifKey(ref_key));
    if (ref_it != exif.end()) {
        const std::string ref = trim_string(ref_it->toString());
        if (!ref.empty() && (ref[0] == 'S' || ref[0] == 's' || ref[0] == 'W' || ref[0] == 'w')) {
            decimal = -std::abs(decimal);
        }
    }

    if (std::abs(decimal) > max_abs) {
        return std::nullopt;
    }
    return decimal;
}

}

ExifMetadata extract_exif_metadata(const std::string& path, std::vector<std::string>& warnings) {
    ExifMetadata result;
    try {
        auto image = Exiv2::ImageFactory::open(path);
        if (image.get() == nullptr) {
            return result;
        }
        image->readMetadata();
        const Exiv2::ExifData& exif = image->exifData();
        if (exif.empty()) {
            return result;
        }

        std::string offset;
        if (const auto off_it = exif.findKey(Exiv2::ExifKey("Exif.Photo.OffsetTimeOriginal")); off_it != exif.end()) {
            offset = off_it->toString();
        }

        const char* date_keys[] = {
            "Exif.Photo.DateTimeOriginal",
            "Exif.Photo.DateTimeDigitized",
            "Exif.Image.DateTime",
        };
        for (const char* key : date_keys) {
            const auto it = exif.findKey(Exiv2::ExifKey(key));
            if (it != exif.end()) {
                if (auto parsed = format_exif_datetime(it->toString(), offset); parsed.has_value()) {
                    result.taken_at = std::move(parsed);
                    break;
                }
            }
        }

        std::string make;
        std::string model;
        if (const auto make_it = exif.findKey(Exiv2::ExifKey("Exif.Image.Make")); make_it != exif.end()) {
            make = trim_string(sanitize_utf8(make_it->toString()));
        }
        if (const auto model_it = exif.findKey(Exiv2::ExifKey("Exif.Image.Model")); model_it != exif.end()) {
            model = trim_string(sanitize_utf8(model_it->toString()));
        }

        if (!make.empty() && !model.empty()) {
            if (model.rfind(make, 0) == 0) {
                result.camera_model = model;
            } else {
                result.camera_model = make + " " + model;
            }
        } else if (!model.empty()) {
            result.camera_model = model;
        } else if (!make.empty()) {
            result.camera_model = make;
        }

        const auto lat = parse_gps_coordinate(exif, "Exif.GPSInfo.GPSLatitude", "Exif.GPSInfo.GPSLatitudeRef", 90.0);
        const auto lon = parse_gps_coordinate(exif, "Exif.GPSInfo.GPSLongitude", "Exif.GPSInfo.GPSLongitudeRef", 180.0);
        if (lat.has_value() && lon.has_value()) {
            result.latitude = lat;
            result.longitude = lon;
        }
    } catch (const std::exception& ex) {
        warnings.push_back(std::string("exif extraction warning: ") + ex.what());
    }
    return result;
}

}
