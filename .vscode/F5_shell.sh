#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.." || exit 1
echo "[F5] Remote run: go run ."
go run .
