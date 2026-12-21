cmake_minimum_required(VERSION 3.20)
project(searchive_processor LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

option(SEARCHIVE_REQUIRE_ALL_DEPS "Require pugixml and onnxruntime" OFF)
option(SEARCHIVE_BUILD_TESTS "Build C++ unit tests" ON)

find_package(PkgConfig REQUIRED)
find_package(OpenSSL REQUIRED)
find_package(nlohmann_json REQUIRED)

pkg_check_modules(LIBZIP REQUIRED IMPORTED_TARGET libzip)
pkg_check_modules(POPPLER_CPP REQUIRED IMPORTED_TARGET poppler-cpp)
pkg_check_modules(LIBJPEG REQUIRED IMPORTED_TARGET libjpeg)
pkg_check_modules(LIBPNG REQUIRED IMPORTED_TARGET libpng)
pkg_check_modules(EXIV2 REQUIRED IMPORTED_TARGET exiv2)
pkg_check_modules(TESSERACT REQUIRED IMPORTED_TARGET tesseract)
pkg_check_modules(LEPT REQUIRED IMPORTED_TARGET lept)

set(XML_LIBS "")
set(XML_DEFS "")
find_package(pugixml QUIET)
if(pugixml_FOUND)
    list(APPEND XML_LIBS pugixml::pugixml)
    list(APPEND XML_DEFS SEARCHIVE_HAVE_PUGIXML=1)
else()
    pkg_check_modules(PUGIXML QUIET IMPORTED_TARGET pugixml)
    if(PUGIXML_FOUND)
        list(APPEND XML_LIBS PkgConfig::PUGIXML)
        list(APPEND XML_DEFS SEARCHIVE_HAVE_PUGIXML=1)
    else()
        find_path(PUGIXML_INCLUDE_DIR pugixml.hpp)
        find_library(PUGIXML_LIBRARY pugixml)
        if(PUGIXML_INCLUDE_DIR AND PUGIXML_LIBRARY)
            list(APPEND XML_LIBS ${PUGIXML_LIBRARY})
            list(APPEND XML_DEFS SEARCHIVE_HAVE_PUGIXML=1)
            include_directories(${PUGIXML_INCLUDE_DIR})
        elseif(SEARCHIVE_REQUIRE_ALL_DEPS)
            message(FATAL_ERROR "pugixml is required when SEARCHIVE_REQUIRE_ALL_DEPS=ON")
        else()
            pkg_check_modules(LIBXML2 REQUIRED IMPORTED_TARGET libxml-2.0)
            list(APPEND XML_LIBS PkgConfig::LIBXML2)
            list(APPEND XML_DEFS SEARCHIVE_HAVE_LIBXML2=1)
        endif()
    endif()
endif()

set(ONNX_LIBS "")
set(ONNX_INCLUDES "")
set(ONNX_DEFS "")
find_path(ONNXRUNTIME_INCLUDE_DIR
    NAMES onnxruntime_cxx_api.h
    HINTS
        $ENV{ONNXRUNTIME_ROOT}/include
        /usr/local/include/onnxruntime
        /usr/local/include/onnxruntime/core/session
        /usr/include/onnxruntime
        /usr/include/onnxruntime/core/session
        /opt/onnxruntime/include
)
find_library(ONNXRUNTIME_LIBRARY
    NAMES onnxruntime
    HINTS
        $ENV{ONNXRUNTIME_ROOT}/lib
        /usr/local/lib
        /usr/lib
        /usr/lib/x86_64-linux-gnu
        /opt/onnxruntime/lib
)
if(ONNXRUNTIME_INCLUDE_DIR AND ONNXRUNTIME_LIBRARY)
    list(APPEND ONNX_INCLUDES ${ONNXRUNTIME_INCLUDE_DIR})
    list(APPEND ONNX_LIBS ${ONNXRUNTIME_LIBRARY})
    list(APPEND ONNX_DEFS SEARCHIVE_HAVE_ONNXRUNTIME=1)
elseif(SEARCHIVE_REQUIRE_ALL_DEPS)
    message(FATAL_ERROR "onnxruntime is required when SEARCHIVE_REQUIRE_ALL_DEPS=ON")
endif()

add_library(searchive_processor_lib STATIC
    src/sha256.cpp
    src/utf8.cpp
    src/image_buffer.cpp
    src/image_codec.cpp
    src/exif_extractor.cpp
    src/ocr_engine.cpp
    src/classifier.cpp
    src/document_extractor.cpp
    src/pdf_extractor.cpp
    src/processor.cpp
    src/ipc.cpp
)

target_include_directories(searchive_processor_lib
    PUBLIC
        ${CMAKE_CURRENT_SOURCE_DIR}/include
        ${ONNX_INCLUDES}
)

target_compile_definitions(searchive_processor_lib
    PUBLIC
        ${XML_DEFS}
        ${ONNX_DEFS}
)

target_compile_options(searchive_processor_lib
    PRIVATE
        -Wall
        -Wextra
        -Wpedantic
)

target_link_libraries(searchive_processor_lib
    PUBLIC
        OpenSSL::Crypto
        nlohmann_json::nlohmann_json
        PkgConfig::LIBZIP
        PkgConfig::POPPLER_CPP
        PkgConfig::LIBJPEG
        PkgConfig::LIBPNG
        PkgConfig::EXIV2
        PkgConfig::TESSERACT
        PkgConfig::LEPT
        ${XML_LIBS}
        ${ONNX_LIBS}
)

add_executable(searchive-processor src/main.cpp)
target_link_libraries(searchive-processor PRIVATE searchive_processor_lib)

if(SEARCHIVE_BUILD_TESTS)
    enable_testing()
    add_executable(processor_tests tests/processor_test.cpp)
    target_link_libraries(processor_tests PRIVATE searchive_processor_lib)
    add_test(
        NAME processor_tests
        COMMAND processor_tests ${CMAKE_CURRENT_SOURCE_DIR}/../testdata ${CMAKE_CURRENT_SOURCE_DIR}/data/imagenet_classes.txt
    )
endif()
