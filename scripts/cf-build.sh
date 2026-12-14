#!/bin/sh
# Build the Wasm worker for `wrangler deploy`. Installs Go 1.24+ when the
# image only has an older toolchain or none at all.
set -eu
cd "$(dirname "$0")/.."

install_go() {
	curl -fsSL https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o /tmp/lessweb-go.tgz
	rm -rf /tmp/lessweb-go
	mkdir -p /tmp/lessweb-go
	tar -C /tmp/lessweb-go -xzf /tmp/lessweb-go.tgz
	export PATH="/tmp/lessweb-go/go/bin:$PATH"
}

if ! command -v go >/dev/null 2>&1; then
	install_go
else
	ver=$(go version | sed -n 's/.*go\([0-9][0-9]*\)\.\([0-9][0-9]*\).*/\1 \2/p')
	set -- $ver
	if [ "${1:-0}" -lt 1 ] || { [ "$1" -eq 1 ] && [ "${2:-0}" -lt 24 ]; }; then
		install_go
	fi
fi

cd worker
npm ci
npm run build
