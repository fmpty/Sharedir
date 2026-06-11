#!/usr/bin/env bash
set -euo pipefail

PORT="${1:-8080}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST="$ROOT/dist"
ICON="$ROOT/assets/favicon.ico"
SYSO="$ROOT/rsrc.syso"
NAME="Shardir[${PORT}]"

platforms=(
  "windows/amd64"
  "windows/386"
  "windows/arm64"
  "linux/amd64"
  "linux/386"
  "linux/arm64"
  "linux/arm"
  "darwin/amd64"
  "darwin/arm64"
)

ensure_rsrc() {
  if ! command -v rsrc >/dev/null 2>&1; then
    echo "Installing rsrc for Windows exe icon..."
    go install github.com/akavel/rsrc@latest
  fi
}

if [[ ! -f "$ICON" ]]; then
  echo "Icon not found: $ICON" >&2
  exit 1
fi

mkdir -p "$DIST"
echo "Building $NAME for all platforms -> dist/"

for platform in "${platforms[@]}"; do
  IFS=/ read -r goos goarch <<< "$platform"
  out_name="${NAME}-${goos}-${goarch}"
  if [[ "$goos" == "windows" ]]; then
    out_name="${out_name}.exe"
  fi
  out_path="$DIST/$out_name"

  rm -f "$SYSO"
  if [[ "$goos" == "windows" ]]; then
    ensure_rsrc
    case "$goarch" in
      386) rsrc_arch="386" ;;
      arm64) rsrc_arch="arm64" ;;
      *) rsrc_arch="amd64" ;;
    esac
    rsrc -arch "$rsrc_arch" -ico "$ICON" -o "$SYSO"
  fi

  echo "  $goos/$goarch -> $out_name"
  GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 \
    go build -trimpath -ldflags "-s -w" -o "$out_path" "$ROOT"

  rm -f "$SYSO"
done

echo "Done. Output: $DIST"
