#!/usr/bin/env bash
set -euo pipefail

# Keep downloads reproducible. Hashes are from the matching upstream .zip.dgst files.
version=v26.11.9
case "${1:-}:${2:-}" in
  linux:amd64)
    asset=Xray-linux-64.zip
    checksum=b651f7e1d9966ee2c1b1ee1bf8b52c72771824d3065dce96bbc8bcc19ed95f82
    executable=xray
    ;;
  windows:amd64)
    asset=Xray-windows-64.zip
    checksum=1262522266337b824f07beb8e1375786b437683b3890105469088f8e17e0a69d
    executable=xray.exe
    ;;
  *) echo "Usage: $0 {linux|windows} amd64 OUTPUT_DIRECTORY" >&2; exit 2 ;;
esac
dest="${3:?missing output directory}"
temp="$(mktemp -d)"
trap 'rm -rf "$temp"' EXIT
curl --fail --silent --show-error --location --retry 3 \
  "https://github.com/XTLS/Xray-core/releases/download/$version/$asset" -o "$temp/$asset"
printf '%s  %s\n' "$checksum" "$temp/$asset" | sha256sum --check -
unzip -q "$temp/$asset" "$executable" LICENSE -d "$temp"
mkdir -p "$dest"
install -m 0755 "$temp/$executable" "$dest/$executable"
install -m 0644 "$temp/LICENSE" "$dest/LICENSE.xray"
printf 'Xray-core %s source: https://github.com/XTLS/Xray-core/tree/%s\n' "$version" "$version" > "$dest/SOURCE.xray.txt"
