#!/bin/sh
# Rebuild from the vector source. Leave no iconset or intermediate object copies.
set -eu
cd "$(dirname "$0")/.."
work=$(mktemp -d "${TMPDIR:-/tmp}/glidepair-icons.XXXXXX")
trap 'rm -rf "$work"' EXIT
mkdir "$work/Glidepair.iconset"
swift -module-cache-path "$work/modules" packaging/Icon.swift "$work"
python3 packaging/icon_resources.py build "$work"
sips -g pixelWidth -g pixelHeight "$work/Glidepair.icns" | grep -q 'pixelWidth: 1024'
mv "$work/256.png" panel/icon.png
mv "$work/Glidepair.icns" packaging/Glidepair.icns
mv "$work/icon_windows_amd64.syso" icon_windows_amd64.syso
