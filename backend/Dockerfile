FROM node:22-alpine AS frontend-builder

WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build

FROM golang:1.26-bookworm AS go-builder

WORKDIR /src
COPY gen/go/ /src/gen/go/
COPY migrations/ /src/migrations/
COPY sql/ /src/sql/
COPY backend/go.mod backend/go.sum /src/backend/

WORKDIR /src/backend
RUN go mod download

COPY backend/ /src/backend/
RUN rm -rf /src/backend/web/dist && mkdir -p /src/backend/web/dist
COPY --from=frontend-builder /src/frontend/dist/ /src/backend/web/dist/

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/searchive-server ./cmd/server

FROM alpine:3.21 AS runtime

RUN apk add --no-cache ca-certificates tzdata wget \
    && adduser -D -H -u 10001 searchive

COPY --from=go-builder /out/searchive-server /usr/local/bin/searchive-server

USER searchive
EXPOSE 8080 9090

ENTRYPOINT ["/usr/local/bin/searchive-server"]
CMD ["serve"]
