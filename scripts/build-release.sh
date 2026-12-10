#!/bin/sh
# Builds the release binaries and their checksums into ./dist.
#
#   scripts/build-release.sh <version>
#
# The release workflow runs this. Run it yourself to see exactly what a
# release contains.
set -eu

version="${1:?usage: scripts/build-release.sh <version>}"
version="${version#v}"

targets="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64"
out="dist"

rm -rf "$out"
mkdir -p "$out"

for target in $targets; do
    os="${target%/*}"
    arch="${target#*/}"
    name="sygkro_${os}_${arch}"
    if [ "$os" = "windows" ]; then
        name="${name}.exe"
    fi
    echo "Building ${name}"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build \
        -trimpath \
        -ldflags "-s -w -X github.com/faradayfan/sygkro/cmd.version=${version}" \
        -o "${out}/${name}" \
        .
done

cd "$out"
if command -v sha256sum > /dev/null 2>&1; then
    sha256sum sygkro_* > checksums.txt
else
    shasum -a 256 sygkro_* > checksums.txt
fi
cat checksums.txt
