#!/bin/sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/../.." && pwd)

HELIOS_HOST="${HELIOS_HOST:-se.ifmo.ru}"
HELIOS_PORT="${HELIOS_PORT:-2222}"
HELIOS_USER="${HELIOS_USER:?HELIOS_USER is required}"
HELIOS_REMOTE_DIR="${HELIOS_REMOTE_DIR:-searchive}"
SSH_KEY="${SSH_KEY:-}"
SKIP_FRONTEND="${SKIP_FRONTEND:-0}"

if [ "$SKIP_FRONTEND" != "1" ] && [ -f "$REPO_ROOT/frontend/package.json" ]; then
    (
        cd "$REPO_ROOT/frontend"
        npm ci
        npm run build
    )
    rm -rf "$REPO_ROOT/backend/web/dist"
    mkdir -p "$REPO_ROOT/backend/web/dist"
    cp -R "$REPO_ROOT/frontend/dist/." "$REPO_ROOT/backend/web/dist/"
fi

mkdir -p "$REPO_ROOT/backend/bin"
(
    cd "$REPO_ROOT/backend"
    CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$REPO_ROOT/backend/bin/searchive-server" ./cmd/server
)

if [ -n "$SSH_KEY" ]; then
    SSH_CMD="ssh -p $HELIOS_PORT -i $SSH_KEY"
else
    SSH_CMD="ssh -p $HELIOS_PORT"
fi

REMOTE_TARGET="${HELIOS_USER}@${HELIOS_HOST}"

$SSH_CMD "$REMOTE_TARGET" "mkdir -p \"\$HOME/${HELIOS_REMOTE_DIR}\" && chmod 700 \"\$HOME/${HELIOS_REMOTE_DIR}\""

rsync -avz --chmod=F700 -e "$SSH_CMD" \
    "$REPO_ROOT/backend/bin/searchive-server" \
    "${REMOTE_TARGET}:~/${HELIOS_REMOTE_DIR}/searchive-server.new"

rsync -avz --chmod=F700 -e "$SSH_CMD" \
    "$SCRIPT_DIR/service.sh" \
    "$SCRIPT_DIR/deploy.sh" \
    "${REMOTE_TARGET}:~/${HELIOS_REMOTE_DIR}/"

$SSH_CMD "$REMOTE_TARGET" "SEARCHIVE_DIR=\"\$HOME/${HELIOS_REMOTE_DIR}\" \"\$HOME/${HELIOS_REMOTE_DIR}/deploy.sh\""
