#!/usr/bin/env bash

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"

BINARY="$ROOT/bin/healthcheck"
STATE_DIR="$ROOT/.deploy"

PID_FILE="$STATE_DIR/server.pid"
STATE_FILE="$STATE_DIR/active-release"
LOG_FILE="$STATE_DIR/server.log"

PORT="${PORT:-8080}"
HEALTH_URL="http://127.0.0.1:$PORT/health"

CANDIDATE="${1:?Usage: deploy-local.sh true|false}"

if [[ "$CANDIDATE" != "true" && "$CANDIDATE" != "false" ]]; then
    echo "HEALTH_FAIL must be true or false"
    exit 1
fi

mkdir -p "$STATE_DIR"

PREVIOUS=""

if [[ -f "$STATE_FILE" ]]; then
    PREVIOUS="$(cat "$STATE_FILE")"
fi

stop_server() {
    if [[ -f "$PID_FILE" ]]; then
        local pid
        pid="$(cat "$PID_FILE")"

        if kill -0 "$pid" 2>/dev/null; then
            kill "$pid" 2>/dev/null || true

            for _ in {1..20}; do
                if ! kill -0 "$pid" 2>/dev/null; then
                    break
                fi

                sleep 0.1
            done

            # Force termination if graceful shutdown fails.
            if kill -0 "$pid" 2>/dev/null; then
                kill -KILL "$pid" 2>/dev/null || true
            fi

            # Reap the background process.
            wait "$pid" 2>/dev/null || true
        fi

        rm -f "$PID_FILE"
    fi
}

start_server() {
    local health_fail="$1"

    HEALTH_FAIL="$health_fail" \
    PORT="$PORT" \
    "$BINARY" >> "$LOG_FILE" 2>&1 &

    echo $! > "$PID_FILE"
}

check_health() {
    for _ in {1..10}; do
        if curl -fsS --max-time 1 \
            "$HEALTH_URL" >/dev/null 2>&1; then
            return 0
        fi

        sleep 0.5
    done

    return 1
}

echo "Stopping previous process..."
stop_server

echo "Deploying candidate: HEALTH_FAIL=$CANDIDATE"
start_server "$CANDIDATE"

if check_health; then
    echo "$CANDIDATE" > "$STATE_FILE"
    echo "Deployment successful. Health check passed."
    exit 0
fi

echo "Health check failed. Rolling back..."

stop_server

if [[ -z "$PREVIOUS" ]]; then
    echo "No previous release available for rollback."
    rm -f "$STATE_FILE"
    exit 1
fi

echo "Restoring previous release: HEALTH_FAIL=$PREVIOUS"

start_server "$PREVIOUS"

if check_health; then
    echo "$PREVIOUS" > "$STATE_FILE"
    echo "Rollback successful. Previous release is healthy."
else
    echo "CRITICAL: Rollback failed its health check."
    stop_server
    rm -f "$STATE_FILE"
    exit 2
fi

exit 1