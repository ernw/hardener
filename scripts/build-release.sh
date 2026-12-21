#!/usr/bin/env bash
# Build the release binaries of a tag reproducibly and write SHA256SUMS.
#
#   scripts/build-release.sh v1.3
#
# The tag is built from a temporary clean checkout with the official Go
# toolchain pinned below, -trimpath and no cgo, so anyone running the same
# command gets byte-identical binaries and can compare them against the
# release's SHA256SUMS. The local working tree is not touched. Output goes
# to dist/<tag>/.
set -euo pipefail

GO_VERSION=go1.27.3
TARGETS="linux/amd64 linux/arm64 darwin/arm64"

tag=${1:?usage: scripts/build-release.sh <tag>}
root=$(git rev-parse --show-toplevel)
commit=$(git -C "$root" rev-parse --verify --quiet "$tag^{commit}") || {
	echo "unknown tag or commit: $tag" >&2
	exit 1
}

work=$(mktemp -d)
cleanup() {
	git -C "$root" worktree remove --force "$work/src" >/dev/null 2>&1 || true
	chmod -R u+w "$work" 2>/dev/null || true
	rm -rf "$work"
}
trap cleanup EXIT

# Use the official toolchain, never the local Go: distribution builds can
# be patched (nixpkgs' Go embeds /nix/store paths for tzdata and
# /etc/protocols) and then produce different binaries. The toolchain is a
# module download, checked against the Go checksum database.
host="$(GOTOOLCHAIN=local go env GOHOSTOS)-$(GOTOOLCHAIN=local go env GOHOSTARCH)"
toolchain=$(cd "$work" && GOTOOLCHAIN=local GOFLAGS= GO111MODULE=on \
	go mod download -json "golang.org/toolchain@v0.0.1-$GO_VERSION.$host" |
	sed -n 's/^[[:space:]]*"Dir": "\(.*\)",$/\1/p')
[ -d "$toolchain" ] || { echo "could not download $GO_VERSION for $host" >&2; exit 1; }
cp -R "$toolchain" "$work/go"
chmod -R u+w "$work/go"
chmod +x "$work"/go/bin/* "$work"/go/pkg/tool/*/*
gobin=$work/go/bin/go

git -C "$root" worktree add --quiet --detach "$work/src" "$commit"

out=$root/dist/$tag
rm -rf "$out"
mkdir -p "$out"
unset GOROOT GOEXPERIMENT GOAMD64 GOARM64 GOFLAGS
for target in $TARGETS; do
	os=${target%/*} arch=${target#*/}
	(cd "$work/src" && GOTOOLCHAIN=local CGO_ENABLED=0 GOOS=$os GOARCH=$arch \
		"$gobin" build -trimpath -ldflags='-s -w' -o "$out/hardener-$os-$arch" .)
done

cd "$out"
if command -v sha256sum >/dev/null 2>&1; then
	sha256sum hardener-* > SHA256SUMS
else
	shasum -a 256 hardener-* > SHA256SUMS
fi
"$gobin" version
cat SHA256SUMS
