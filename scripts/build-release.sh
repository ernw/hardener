#!/usr/bin/env bash
# Build the release binaries reproducibly and write SHA256SUMS.
#
#   scripts/build-release.sh v1.3
#
# Builds the given tag from a clean checkout of it, with a pinned Go
# toolchain, -trimpath and no cgo, so anyone running the same command gets
# byte-identical binaries and can compare them against the published
# SHA256SUMS. Output goes to dist/.
set -euo pipefail

GO_VERSION=go1.27.3
TARGETS="linux/amd64 linux/arm64 darwin/arm64"

tag=${1:?usage: scripts/build-release.sh <tag>}
cd "$(git rev-parse --show-toplevel)"

if [ -n "$(git status --porcelain)" ]; then
	echo "working tree is not clean (changes or untracked files); commit, stash or remove them first" >&2
	exit 1
fi
if [ "$(git rev-parse HEAD)" != "$(git rev-parse "$tag^{commit}")" ]; then
	echo "HEAD is not $tag; run: git checkout $tag" >&2
	exit 1
fi

# GOTOOLCHAIN downloads the pinned Go release if the local one differs; the
# Go version is part of the binary, so it has to match for identical hashes.
export GOTOOLCHAIN=$GO_VERSION CGO_ENABLED=0 GOFLAGS=-trimpath

rm -rf dist
mkdir dist
for target in $TARGETS; do
	os=${target%/*} arch=${target#*/}
	GOOS=$os GOARCH=$arch go build -ldflags='-s -w' -o "dist/hardener-$os-$arch" .
done

cd dist
if command -v sha256sum >/dev/null 2>&1; then
	sha256sum hardener-* > SHA256SUMS
else
	shasum -a 256 hardener-* > SHA256SUMS
fi
cat SHA256SUMS
