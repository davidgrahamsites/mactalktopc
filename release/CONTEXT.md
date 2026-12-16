# Current delivery

## Inputs
../packaging/build.sh

## Process
1. Keep only the verified current builds.
2. Record test limitations separately.
3. Keep app binaries out of Git. Use the verified Windows executable, Mac ZIP, signed update index and checksum files as GitHub release assets. Confirm anonymous download matches the local package.

## Outputs
Glidepair.app, the Glidepair.exe link to its Windows download, Glidepair-mac-arm64.zip, Glidepair-update.json and checksums

## Human check
Launch each package on its own system.
