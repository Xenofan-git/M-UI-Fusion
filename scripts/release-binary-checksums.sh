#!/usr/bin/env bash
# Hash the architecture binaries actually included in the audited archives.
set -euo pipefail
export LC_ALL=C
dir="${1:?usage: release-binary-checksums.sh DIRECTORY}"
for arch in 386 amd64 arm64 armv5 armv6 armv7 s390x; do
    binary="m-ui-linux-${arch}"
    file="$dir/$binary.tar.gz"
    [[ "$(tar -tzf "$file")" == "$binary" ]] || { echo "unexpected archive entries: $file" >&2; exit 1; }
    sum="$(tar -xOzf "$file" "$binary" | sha256sum)"
    printf '%s  %s\n' "${sum%% *}" "$binary"
done
