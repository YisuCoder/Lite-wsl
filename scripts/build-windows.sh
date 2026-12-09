#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

# 默认直接产出到 Windows 的 D:/YiXiMi；可用 LITE_WSL_OUT_DIR 覆盖。
out_dir="${LITE_WSL_OUT_DIR:-/mnt/d/YiXiMi}"
if [ ! -d "$out_dir" ]; then
  if [ "$out_dir" = "/mnt/d/YiXiMi" ]; then
    echo "D:/YiXiMi 不可用，回退到 dist" >&2
    out_dir=dist
  fi
fi
mkdir -p "$out_dir"

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build \
  -tags mygo_nowebview -ldflags '-H=windowsgui' \
  -o "$out_dir/lite-wsl.exe" .
echo "已生成 $out_dir/lite-wsl.exe"
