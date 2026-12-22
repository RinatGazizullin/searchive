FROM debian:bookworm-slim AS cpp-builder

ARG ONNXRUNTIME_VERSION=1.20.1

RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential \
    ca-certificates \
    cmake \
    curl \
    libexiv2-dev \
    libjpeg62-turbo-dev \
    libleptonica-dev \
    libpng-dev \
    libpoppler-cpp-dev \
    libpugixml-dev \
    libssl-dev \
    libtesseract-dev \
    libzip-dev \
    ninja-build \
    nlohmann-json3-dev \
    pkg-config \
    tesseract-ocr-eng \
    tesseract-ocr-rus \
    && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL "https://github.com/microsoft/onnxruntime/releases/download/v${ONNXRUNTIME_VERSION}/onnxruntime-linux-x64-${ONNXRUNTIME_VERSION}.tgz" \
    | tar -xz -C /opt \
    && mv "/opt/onnxruntime-linux-x64-${ONNXRUNTIME_VERSION}" /opt/onnxruntime

WORKDIR /src/worker/processor
COPY worker/processor/ /src/worker/processor/
COPY worker/testdata/ /src/worker/testdata/

ENV ONNXRUNTIME_ROOT=/opt/onnxruntime

RUN cmake -S /src/worker/processor -B /build -G Ninja \
    -DCMAKE_BUILD_TYPE=Release \
    -DSEARCHIVE_REQUIRE_ALL_DEPS=ON \
    -DSEARCHIVE_BUILD_TESTS=ON \
    && cmake --build /build \
    && LD_LIBRARY_PATH=/opt/onnxruntime/lib ctest --test-dir /build --output-on-failure

FROM golang:1.26-bookworm AS go-builder

WORKDIR /src
COPY gen/go/ /src/gen/go/
COPY worker/go.mod worker/go.sum* /src/worker/
WORKDIR /src/worker
RUN go mod download

COPY worker/cmd/ /src/worker/cmd/
COPY worker/internal/ /src/worker/internal/

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/searchive-worker ./cmd/worker

FROM debian:bookworm-slim AS model-fetcher

ARG CLASSIFIER_ONNX_URL=https://huggingface.co/Xenova/convnextv2-large-22k-224/resolve/main/onnx/model_quantized.onnx

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /models \
    && curl -fsSL "${CLASSIFIER_ONNX_URL}" -o /models/convnextv2_large.onnx

FROM debian:bookworm-slim AS runtime

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    libexiv2-27 \
    libjpeg62-turbo \
    liblept5 \
    libpng16-16 \
    libpoppler-cpp0v5 \
    libpugixml1v5 \
    libssl3 \
    libtesseract5 \
    libzip4 \
    tesseract-ocr-eng \
    tesseract-ocr-rus \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 10001 --create-home worker

COPY --from=cpp-builder /opt/onnxruntime/lib/libonnxruntime.so* /usr/local/lib/
RUN ldconfig

COPY --from=cpp-builder /build/searchive-processor /usr/local/bin/searchive-processor
COPY --from=go-builder /out/searchive-worker /usr/local/bin/searchive-worker
COPY --from=cpp-builder /src/worker/processor/data/imagenet_classes.txt /usr/local/share/searchive/imagenet_classes.txt
COPY --from=model-fetcher /models/convnextv2_large.onnx /usr/local/share/searchive/convnextv2_large.onnx

ENV WORKER_PROCESSOR_BIN=/usr/local/bin/searchive-processor \
    OCR_LANGUAGES=rus+eng \
    ONNX_MODEL_PATH=/usr/local/share/searchive/convnextv2_large.onnx \
    IMAGENET_LABELS_PATH=/usr/local/share/searchive/imagenet_classes.txt \
    CLASSIFICATION_THRESHOLD=0.10 \
    MAX_AUTO_TAGS=6 \
    WORKER_CONCURRENCY=2

USER worker
WORKDIR /home/worker

ENTRYPOINT ["/usr/local/bin/searchive-worker"]
