#!/usr/bin/env bash
# Makes opentodoread_<version>_<arch>.deb and .rpm from the release's own binaries, with the service.
#   scripts/release/linux-packages.sh <version> <folder with the linux binaries>
set -euo pipefail
export VERSION=$1 ARCH
dist=$(cd "$2" && pwd)
root=$(cd "$(dirname "$0")/../.." && pwd)
stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
cp "$root"/deploy/systemd/* "$stage"
for ARCH in amd64 arm64; do
  for cmd in opentodoread otr; do cp "$dist/$cmd-linux-$ARCH" "$stage/$cmd"; done
  for format in deb rpm; do
    (cd "$stage" && go run github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.48.0 package --packager "$format" \
      --target "$dist/opentodoread_${VERSION}_$ARCH.$format")
  done
done
