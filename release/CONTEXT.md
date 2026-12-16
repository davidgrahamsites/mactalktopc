# Current delivery

## Inputs
../packaging/build.sh

## Process
1. Keep only the verified current builds.
2. Record test limitations separately.
3. Keep app binaries out of Git. Use the verified Windows executable and ../evidence/Glidepair.exe.sha256 as GitHub release assets. Confirm anonymous download matches the local package.

## Outputs
Glidepair.app and Glidepair.exe

## Human check
Launch each package on its own system.
