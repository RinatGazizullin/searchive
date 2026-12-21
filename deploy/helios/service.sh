#!/bin/sh
set -eu

APP_DIR="${SEARCHIVE_DIR:-$HOME/searchive}"
ENV_FILE="${APP_DIR}/.env"
BINARY="${APP_DIR}/searchive-server"
SUPERVISOR_PID="${APP_DIR}/supervisor.pid"
SERVER_PID="${APP_DIR}/server.pid"
LOG_FILE="${APP_DIR}/server.log"
DAEMON_BIN="/usr/sbin/daemon"

ensure_permissions() {
    mkdir -p "$APP_DIR"
    chmod 700 "$APP_DIR"
    if [ -f "$ENV_FILE" ]; then
        chmod 600 "$ENV_FILE"
    fi
}

load_env() {
    if [ ! -f "$ENV_FILE" ]; then
        printf 'missing env file: %s\n' "$ENV_FILE" >&2
        exit 1
    fi
    chmod 600 "$ENV_FILE"
    set -a
    . "$ENV_FILE"
    set +a
}

read_pid() {
    pid_file="$1"
    if [ ! -f "$pid_file" ]; then
        return 1
    fi
    pid_val=$(tr -d '[:space:]' < "$pid_file")
    case "$pid_val" in
        ''|*[!0-9]*)
            return 1
            ;;
    esac
    printf '%s' "$pid_val"
}

is_running() {
    pid_file="$1"
    pid_val=$(read_pid "$pid_file" 2>/dev/null) || return 1
    kill -0 "$pid_val" 2>/dev/null
}

wait_for_exit() {
    target_pid="$1"
    wait_limit="$2"
    elapsed=0
    while [ "$elapsed" -lt "$wait_limit" ]; do
        if ! kill -0 "$target_pid" 2>/dev/null; then
            return 0
        fi
        sleep 1
        elapsed=$((elapsed + 1))
    done
    return 1
}

start_service() {
    ensure_permissions
    load_env

    if [ ! -x "$BINARY" ]; then
        printf 'binary not found or not executable: %s\n' "$BINARY" >&2
        exit 1
    fi

    if is_running "$SUPERVISOR_PID" || is_running "$SERVER_PID"; then
        printf 'searchive-server is already running\n'
        return 0
    fi

    rm -f "$SUPERVISOR_PID" "$SERVER_PID"
    touch "$LOG_FILE"
    chmod 600 "$LOG_FILE"

    cd "$APP_DIR"
    "$DAEMON_BIN" -f -r -R 3 -P "$SUPERVISOR_PID" -p "$SERVER_PID" -o "$LOG_FILE" "$BINARY" serve

    attempts=0
    while [ "$attempts" -lt 10 ]; do
        if is_running "$SUPERVISOR_PID" && is_running "$SERVER_PID"; then
            printf 'searchive-server started (supervisor=%s, server=%s)\n' "$(read_pid "$SUPERVISOR_PID")" "$(read_pid "$SERVER_PID")"
            return 0
        fi
        sleep 1
        attempts=$((attempts + 1))
    done

    printf 'searchive-server failed to start; inspect %s\n' "$LOG_FILE" >&2
    exit 1
}

stop_service() {
    ensure_permissions

    if sup_pid=$(read_pid "$SUPERVISOR_PID" 2>/dev/null); then
        :
    else
        sup_pid=""
    fi

    if srv_pid=$(read_pid "$SERVER_PID" 2>/dev/null); then
        :
    else
        srv_pid=""
    fi

    if [ -n "$sup_pid" ] && kill -0 "$sup_pid" 2>/dev/null; then
        kill -TERM "$sup_pid" 2>/dev/null || true
    fi

    if [ -n "$srv_pid" ] && kill -0 "$srv_pid" 2>/dev/null; then
        kill -TERM "$srv_pid" 2>/dev/null || true
    fi

    if [ -n "$sup_pid" ] && ! wait_for_exit "$sup_pid" 15; then
        kill -KILL "$sup_pid" 2>/dev/null || true
    fi

    if [ -n "$srv_pid" ] && ! wait_for_exit "$srv_pid" 15; then
        kill -KILL "$srv_pid" 2>/dev/null || true
    fi

    rm -f "$SUPERVISOR_PID" "$SERVER_PID"
    printf 'searchive-server stopped\n'
}

status_service() {
    ensure_permissions
    if is_running "$SUPERVISOR_PID" && is_running "$SERVER_PID"; then
        printf 'searchive-server is running (supervisor=%s, server=%s)\n' "$(read_pid "$SUPERVISOR_PID")" "$(read_pid "$SERVER_PID")"
        return 0
    fi
    if is_running "$SUPERVISOR_PID"; then
        printf 'searchive-server supervisor is running (supervisor=%s), server is restarting\n' "$(read_pid "$SUPERVISOR_PID")"
        return 0
    fi
    if is_running "$SERVER_PID"; then
        printf 'searchive-server is running without supervisor (server=%s)\n' "$(read_pid "$SERVER_PID")"
        return 0
    fi
    printf 'searchive-server is stopped\n'
    return 3
}

logs_service() {
    ensure_permissions
    if [ ! -f "$LOG_FILE" ]; then
        printf 'log file does not exist: %s\n' "$LOG_FILE" >&2
        exit 1
    fi
    if [ "${1:-}" = "-f" ]; then
        exec tail -n 100 -f "$LOG_FILE"
    fi
    lines="${1:-100}"
    tail -n "$lines" "$LOG_FILE"
}

case "${1:-}" in
    start)
        start_service
        ;;
    stop)
        stop_service
        ;;
    restart)
        stop_service
        start_service
        ;;
    status)
        status_service
        ;;
    logs)
        shift
        logs_service "${1:-}"
        ;;
    *)
        printf 'usage: %s {start|stop|restart|status|logs [-f|lines]}\n' "$0" >&2
        exit 2
        ;;
esac
