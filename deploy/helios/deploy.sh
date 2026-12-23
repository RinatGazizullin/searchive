#!/bin/sh
set -eu

APP_DIR="${SEARCHIVE_DIR:-$HOME/searchive}"
ENV_FILE="${APP_DIR}/.env"
BINARY="${APP_DIR}/searchive-server"
NEW_BINARY="${APP_DIR}/searchive-server.new"
PREV_BINARY="${APP_DIR}/searchive-server.prev"
SERVICE_SCRIPT="${APP_DIR}/service.sh"
CURL_BIN="/usr/local/bin/curl"

if [ ! -x "$CURL_BIN" ]; then
    CURL_BIN=$(command -v curl)
fi

mkdir -p "$APP_DIR"
chmod 700 "$APP_DIR"

if [ ! -f "$ENV_FILE" ]; then
    printf 'missing env file: %s\n' "$ENV_FILE" >&2
    exit 1
fi
chmod 600 "$ENV_FILE"

set -a
. "$ENV_FILE"
set +a

if [ ! -f "$NEW_BINARY" ]; then
    printf 'missing staged binary: %s\n' "$NEW_BINARY" >&2
    exit 1
fi
chmod 700 "$NEW_BINARY"

if [ ! -x "$SERVICE_SCRIPT" ]; then
    printf 'missing executable service script: %s\n' "$SERVICE_SCRIPT" >&2
    exit 1
fi

HTTP_ADDR_VALUE="${HTTP_ADDR:-127.0.0.1:8080}"
HTTP_PORT="${HTTP_PORT:-${HTTP_ADDR_VALUE##*:}}"
HEALTH_URL="http://127.0.0.1:${HTTP_PORT}/healthz"

cd "$APP_DIR"
"$NEW_BINARY" migrate up

HAS_PREV=0
if [ -f "$BINARY" ]; then
    cp -p "$BINARY" "$PREV_BINARY"
    chmod 700 "$PREV_BINARY"
    HAS_PREV=1
fi

mv -f "$NEW_BINARY" "$BINARY"
chmod 700 "$BINARY"

"$SERVICE_SCRIPT" restart

check_health() {
    max_attempts="$1"
    attempt=0
    while [ "$attempt" -lt "$max_attempts" ]; do
        if "$CURL_BIN" -sf "$HEALTH_URL" >/dev/null 2>&1; then
            return 0
        fi
        sleep 1
        attempt=$((attempt + 1))
    done
    return 1
}

if check_health 15; then
    printf 'deployment succeeded: %s is healthy\n' "$HEALTH_URL"
    exit 0
fi

printf 'healthcheck failed for %s; initiating rollback\n' "$HEALTH_URL" >&2

if [ "$HAS_PREV" -eq 1 ] && [ -f "$PREV_BINARY" ]; then
    mv -f "$PREV_BINARY" "$BINARY"
    chmod 700 "$BINARY"
    "$SERVICE_SCRIPT" restart
    if check_health 15; then
        printf 'rollback succeeded: previous binary is healthy\n' >&2
    else
        printf 'rollback failed: previous binary did not pass healthcheck\n' >&2
    fi
else
    "$SERVICE_SCRIPT" stop || true
    printf 'no previous binary available for rollback\n' >&2
fi

exit 1
