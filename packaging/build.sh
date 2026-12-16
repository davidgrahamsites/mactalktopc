#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOCACHE="${GOCACHE:-/private/tmp/glidepair-go-cache}"
export GOTOOLCHAIN=local
if [[ ! -f icon_windows_amd64.syso || ! -f panel/icon.png || ! -f packaging/Glidepair.icns ]]; then
  bash packaging/icons.sh
fi
stage=$(mktemp -d "${TMPDIR:-/tmp}/glidepair.XXXXXX")
trap 'rm -rf "$stage"' EXIT
app="$stage/Glidepair.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources" release
cp packaging/Info.plist "$app/Contents/"
cp packaging/Glidepair.icns "$app/Contents/Resources/"
GOARCH=amd64 GOOS=windows CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H windowsgui" -o "$stage/Glidepair.exe" .
# A trusted provider wrapper owns key access and signs the staged PE in place.
# The Mac must embed the hash of the final, verified Windows file.
if [[ ${GLIDEPAIR_WINDOWS_SIGNER+x} == x ]]; then
  signer=$GLIDEPAIR_WINDOWS_SIGNER
  if [[ "$signer" != /* || ! -f "$signer" || ! -x "$signer" ]]; then
    echo "Set GLIDEPAIR_WINDOWS_SIGNER to the absolute path of a trusted signing executable." >&2
    exit 1
  fi
  ca=/etc/ssl/cert.pem
  if ! verifier=$(type -P osslsigncode) || [[ ! -r "$ca" ]]; then
    echo "Windows signing requires osslsigncode and the system CA bundle at $ca." >&2
    exit 1
  fi
  "$signer" "$stage/Glidepair.exe"
  [[ -f "$stage/Glidepair.exe" && ! -L "$stage/Glidepair.exe" ]]
  "$verifier" verify -CAfile "$ca" -TSA-CAfile "$ca" -in "$stage/Glidepair.exe"
  echo "Windows Authenticode signature verified against $ca."
else
  echo "Windows executable is unsigned. No publisher certificate configured."
fi
digest=$(shasum -a 256 "$stage/Glidepair.exe" | cut -d " " -f 1)
CGO_ENABLED=1 GOARCH=arm64 GOOS=darwin go build -trimpath -ldflags="-s -w -X main.windowsSHA256=$digest" -o "$app/Contents/MacOS/Glidepair" .
plutil -lint "$app/Contents/Info.plist"
codesign --force --sign - --timestamp=none "$app"
codesign --verify --deep --strict "$app"
cmp "$app/Contents/Resources/Glidepair.icns" packaging/Glidepair.icns
file "$app/Contents/MacOS/Glidepair" "$stage/Glidepair.exe"
python3 packaging/icon_resources.py verify "$stage/Glidepair.exe"
if [[ "${1:-}" == "--check" ]]; then exit 0; fi
if [[ -d release/Glidepair.app ]]; then mv release/Glidepair.app "$stage/previous.app"; fi
mv "$app" release/
mv -f "$stage/Glidepair.exe" release/
