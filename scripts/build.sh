#!/usr/bin/env bash
# Builds release archives and checksums into dist/.
# Usage: scripts/build.sh v0.1.0
set -euo pipefail

version="${1:?usage: scripts/build.sh <version>}"
cd "$(dirname "$0")/.."
rm -rf dist
mkdir dist

for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os="${target%/*}"
  arch="${target#*/}"
  name="pi_${version}_${os}_${arch}"
  bin=pi
  [ "$os" = windows ] && bin=pi.exe

  mkdir "dist/$name"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath \
    -ldflags "-s -w -X main.version=$version" -o "dist/$name/$bin" ./cmd/pi
  cp LICENSE README.md "dist/$name/"

  if [ "$os" = windows ]; then
    (cd dist && zip -qr "$name.zip" "$name")
  else
    tar -C dist -czf "dist/$name.tar.gz" "$name"
  fi
  rm -r "dist/$name"
done

cd dist
sha256sum pi_* > SHA256SUMS
