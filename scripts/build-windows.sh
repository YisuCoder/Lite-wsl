#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags mygo_nowebview -ldflags '-H=windowsgui' -o dist/lite-wsl.exe .
