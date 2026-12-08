#!/bin/sh
# Laravel Cloud build (application directory: /backend).
# Builds the Vue frontend, embeds it into the Go binary, and writes ./app.
set -eu
cd "$(dirname "$0")/.."

echo "node: $(node -v 2>/dev/null || echo missing)  go: $(go version)"
if [ -d ../frontend ] && command -v npx >/dev/null 2>&1; then
    (
        cd ../frontend
        export COREPACK_ENABLE_DOWNLOAD_PROMPT=0 CI=true
        npx -y pnpm@11.20.0 install --frozen-lockfile
        npx -y pnpm@11.20.0 build
    )
    find web/dist -mindepth 1 ! -name .gitkeep -exec rm -rf {} +
    cp -R ../frontend/dist/. web/dist/
else
    echo "WARNING: no Node.js or ../frontend in the build; only the API will be served" >&2
fi

CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o app .
