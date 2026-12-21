# Progress: agent5-worker-cpp

- **Status:** `done`
- **Branch:** `feature/agent5-worker-cpp` (от `develop`, Git Flow; готово к интеграции координатором)
- **Last commit:** `pending coordinator integration (no git commit run by subagent)`
- **Updated at:** `2026-12-21 17:18`

## Чек-лист
- [x] **5.1. Межпроцессный протокол Go ↔ C++ (`worker/internal/runner/`, `worker/processor/`):**
  - Реализован NDJSON-протокол по `stdin`/`stdout` с логами исключительно в `stderr` (`worker/internal/runner/protocol.go`, `worker/processor/src/ipc.cpp`).
  - Долгоживущий C++-процесс загружает модели Tesseract 5 и ONNX Runtime один раз при старте (`worker/processor/src/main.cpp`, `processor.cpp`).
  - Реализован супервизор пула процессов `runner.Pool` (`worker/internal/runner/pool.go`): `N` воркеров (по умолчанию 2), тайм-аут на задачу, возврат ошибки текущей задаче и немедленный респаун процесса при крэше/OOM/тайм-ауте/невалидном JSON (`CONS-3`).
  - Юнит-тесты (`worker/internal/runner/pool_test.go`) с реальным дочерним helper-процессом (проверка сохранения PID, чистого прикладного отказа без респауна, респауна после крэша, тайм-аута, битого JSON, конкурентной обработки, закрытия пула) + интеграционный тест с реальным бинарником `searchive-processor`.
- [x] **5.2. C++20 модуль обработки (`worker/processor/`, `CMakeLists.txt`):**
  - Потоковый расчёт SHA-256 и фактического размера через OpenSSL EVP с фиксированным буфером 64 KiB (`src/sha256.cpp`).
  - Документы (`CONS-4`): очистка и нормализация UTF-8 для обычного текста (`src/utf8.cpp`, `src/document_extractor.cpp`); DOCX и ODT через `libzip` + `pugixml` (с резервной веткой `libxml2` при локальной сборке без `pugixml`); PDF через `Poppler` (`src/pdf_extractor.cpp`) с извлечением текстового слоя, рендером JPEG-превью первой страницы (`FR-13`) и OCR-fallback для страниц без текстового слоя (`FR-41`).
  - Изображения (`CONS-5`): декодирование JPEG/PNG через `libjpeg-turbo` и `libpng` (`src/image_codec.cpp`), билинейное масштабирование (`src/image_buffer.cpp`), генерация JPEG-превью (`FR-13`), даунскейл до 2000px по длинной стороне перед OCR; EXIF (`Exiv2`: `taken_at`, `camera_model`, `latitude`, `longitude`, `src/exif_extractor.cpp`, `FR-39`); OCR (`Tesseract 5`, `rus+eng` с предупреждением и fallback на `eng` при отсутствии `rus.traineddata`, `src/ocr_engine.cpp`, `FR-37`); классификация (`ONNX Runtime` + MobileNetV3 + локальный словарь 1000 классов ImageNet-1k `data/imagenet_classes.txt`, softmax и отбор до 5 тегов выше порога уверенности `0.15`, `src/classifier.cpp`, `FR-38`, `CONS-8`).
  - Частичный успех (`REL-10`): отсутствие EXIF, пустой OCR или отсутствие тегов выше порога не валят задачу — фиксируются `warnings`, а извлечённые артефакты сохраняются.
  - Автотесты CTest (`worker/processor/tests/processor_test.cpp`) на всех форматах и битом файле.
- [x] **5.3. Go gRPC-оболочка (`worker/cmd/worker/`, `worker/internal/config/`, `worker/internal/client/`, `worker/internal/pipeline/`):**
  - gRPC-клиент к `gen/go/worker/v1` с unary interceptor `authorization: Bearer <WORKER_GRPC_TOKEN>` (`SEC-5`) и ретраем `PublishResultWithRetry` с экспоненциальным backoff для транзиентных ошибок (`REL-5`, `worker/internal/client/grpc.go`).
  - Потоковый HTTP-клиент (`worker/internal/client/http.go`): `DownloadToFile`, `UploadFile` (`PUT`), идемпотентный `DeleteObject` (`DELETE`, трактует 404 как успех).
  - Конвейер (`worker/internal/pipeline/pipeline.go`): пул горутин с экспоненциальным backoff при обрыве связи с сервером (`REL-2`), обработка `PROCESS_SNAPSHOT` (скачивание во временную директорию с гарантированной очисткой `defer os.RemoveAll`, запуск C++-пула, загрузка превью и полного текста, передача ограниченного UTF-8 `full_text` и EXIF в `PublishResult`), обработка `DELETE_BLOB` без вызова C++.
  - Юнит-тесты с `bufconn` mock gRPC-сервером и `httptest` mock object-сервером (`grpc_test.go`, `pipeline_test.go`, `config_test.go`): `PROCESS_SNAPSHOT`, `DELETE_BLOB`, ошибки скачивания/загрузки превью/загрузки текста/крэш процессора, ретраи `PublishResult`, переподключение с backoff.
- [x] **5.4. Multi-stage `worker/Dockerfile` + фикстуры `worker/testdata/`:**
  - `worker/Dockerfile`: stage `cpp-builder` (Debian Bookworm + все dev-библиотеки включая `libpugixml-dev` + ONNX Runtime 1.20.1 + сборка с `-DSEARCHIVE_REQUIRE_ALL_DEPS=ON` и прогон `ctest`), stage `go-builder` (`golang:1.26-bookworm`, сборка `searchive-worker`), stage `model-fetcher` (скачивание `mobilenetv3.onnx`), финальный slim runtime (`tesseract-ocr-rus`, `tesseract-ocr-eng`, `libonnxruntime.so`, `imagenet_classes.txt`, `mobilenetv3.onnx`, непривилегированный пользователь `worker`).
  - Контекст сборки Docker: корень репозитория (`docker build -f worker/Dockerfile .`), т.к. `worker/go.mod` ссылается на локальный модуль `../gen/go`.
  - Фикстуры (`worker/testdata/`): `sample.txt`, `sample.docx`, `sample.odt`, `sample.pdf`, `sample_scan.pdf`, `sample.jpg` (с реальным EXIF/GPS и текстом), `sample.png`, `corrupt.bin`.

## Принятые решения и важные детали
- Локально в среде разработки установлены `g++ 16.2.1`, `cmake 4.5.2`, `OpenSSL 4.1.1`, `nlohmann_json 3.12.0`, `libzip 1.12.1`, `poppler-cpp 26.12.0`, `libjpeg 3.2.1`, `libpng 1.6.59`, `exiv2 0.28.9`, `tesseract 5.5.6` (`eng.traineddata`), `leptonica 1.87.0`, `libxml2 2.15.4`.
- Локально отсутствуют `pugixml`, `onnxruntime` и `rus.traineddata`, поэтому в `CMakeLists.txt` добавлена опция `SEARCHIVE_REQUIRE_ALL_DEPS` (по умолчанию `OFF` для локальной разработки: XML-ветка использует `libxml2`, классификатор собирается в graceful-режиме с `REL-10` warning при полной проверке `load_labels`/`select_top_tags`; в `worker/Dockerfile` выставлено `-DSEARCHIVE_REQUIRE_ALL_DEPS=ON`, что гарантирует строгую линковку с `libpugixml` и `libonnxruntime` + наличие `tesseract-ocr-rus`).
- Полный извлечённый текст C++-процессор записывает во временный файл `full_text_out_path`, откуда Go-оболочка загружает его в MinIO (`PUT`) и читает UTF-8-валидный срез (до `WORKER_MAX_FULL_TEXT_BYTES`, по умолчанию 1 MiB) для поля `PublishResultRequest.full_text`, избегая переполнения буфера NDJSON IPC.
- Проверка стиля: 0 комментариев во всех файлах `.go`, `.cpp`, `.hpp`, `CMakeLists.txt` и `Dockerfile`.

## Блокеры / запросы на изменение общих контрактов
- Нет.

## Последняя верификация
- C++20 CMake + CTest (локально, с OpenSSL, libzip, Poppler, libjpeg, libpng, Exiv2, Tesseract 5, Leptonica, nlohmann_json, libxml2):
  - Команда: `cmake -S worker/processor -B /tmp/searchive-processor-build -G Ninja -DCMAKE_BUILD_TYPE=Release && cmake --build /tmp/searchive-processor-build && ctest --test-dir /tmp/searchive-processor-build --output-on-failure`
  - Результат: **PASS** (1/1 `processor_tests`, 0.14s, 0 предупреждений компилятора).
- Go tests (`-race`) + `go vet` + `go build` (включая интеграцию с реальным C++20 бинарником `searchive-processor`):
  - Команда: `cd worker && SEARCHIVE_PROCESSOR_BIN=/tmp/searchive-processor-build/searchive-processor go test -race -v ./... && go vet ./... && go build -o /tmp/searchive-worker ./cmd/worker`
  - Результат: **PASS** (`internal/client`, `internal/config`, `internal/pipeline`, `internal/runner` — все тесты зелёные, гонок нет).
- `docker build -f worker/Dockerfile .` не запускался локально (нет сетевого доступа/Docker-демона в sandbox; ветки `SEARCHIVE_HAVE_PUGIXML` и `SEARCHIVE_HAVE_ONNXRUNTIME` проверены по API `pugixml` и `ONNX Runtime 1.20.1`).
