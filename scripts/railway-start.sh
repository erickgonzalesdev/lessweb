#!/bin/sh
set -eu

# Railway injects PORT and reaches the container on every interface.
# Local `go run .` keeps Laravel's 127.0.0.1:8000 default.
export SERVER_HOST="${SERVER_HOST:-0.0.0.0}"
if [ -n "${PORT:-}" ]; then
	export SERVER_PORT="$PORT"
fi
export SERVER_PORT="${SERVER_PORT:-8000}"
export PB_DATA="${PB_DATA:-/data}"
mkdir -p "$PB_DATA"

exec /app/lessweb
