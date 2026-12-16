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
check=0
mac_only=0
for option in "$@"; do
  case "$option" in
    --check) check=1 ;;
    --mac-only) mac_only=1 ;;
    *) echo "Use --check and/or --mac-only." >&2; exit 2 ;;
  esac
done
if [[ "$mac_only" == 1 ]]; then
  (cd release && shasum -a 256 -c ../evidence/Glidepair.exe.sha256)
  windows=release/Glidepair.exe
else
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
  windows="$stage/Glidepair.exe"
fi
digest=$(shasum -a 256 "$windows" | cut -d " " -f 1)
cp "$windows" "$app/Contents/Resources/Glidepair.exe"
CGO_ENABLED=1 GOARCH=arm64 GOOS=darwin go build -trimpath -ldflags="-s -w -X main.windowsSHA256=$digest" -o "$app/Contents/MacOS/Glidepair" .
plutil -lint "$app/Contents/Info.plist"
# TCC records the designated requirement when the user grants access. An
# ad hoc signature changes that requirement on each rebuild. Preserve a
# previous certificate and verify the requirement before replacing the app.
identity="${GLIDEPAIR_MAC_SIGN_IDENTITY:-}"
previous=release/Glidepair.app
requirement=""
if [[ -z "$identity" && -d "$previous" ]]; then
  codesign --verify --strict "$previous"
  if ! codesign -dv "$previous" 2>&1 | grep -q '^Signature=adhoc$'; then
    codesign -d --extract-certificates="$stage/leaf" "$previous"
    identity=$(shasum -a 1 "$stage/leaf0" | awk '{print toupper($1)}')
    requirement=$(codesign -d -r- "$previous" 2>&1 | sed -n 's/^designated => //p')
    [[ -n "$identity" && -n "$requirement" ]] || exit 1
  fi
fi
if [[ -z "$identity" ]]; then
  echo "Ad hoc Mac build. Set GLIDEPAIR_MAC_SIGN_IDENTITY to keep permissions across future builds." >&2
  identity=-
fi
codesign --force --sign "$identity" --timestamp=none "$app"
if [[ -n "$requirement" ]]; then
  codesign --verify -R "=$requirement" "$app"
fi
codesign --verify --deep --strict "$app"
cmp "$app/Contents/Resources/Glidepair.icns" packaging/Glidepair.icns
file "$app/Contents/MacOS/Glidepair" "$windows"
python3 packaging/icon_resources.py verify "$windows"
if [[ "$check" == 1 ]]; then exit 0; fi
if [[ -d release/Glidepair.app ]]; then mv release/Glidepair.app "$stage/previous.app"; fi
if ! mv "$app" release/; then
  if [[ -d "$stage/previous.app" ]]; then mv "$stage/previous.app" release/Glidepair.app; fi
  exit 1
fi
ln -s "Glidepair.app/Contents/Resources/Glidepair.exe" "$stage/download"
mv -f "$stage/download" release/Glidepair.exe
