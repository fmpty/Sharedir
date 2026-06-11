#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.." || exit 1

PORT=8080
BIN="Shardir[${PORT}]"

echo "[F5] Remote run: build and start ${BIN}"
go build -o "$BIN" .
exec "./$BIN"
