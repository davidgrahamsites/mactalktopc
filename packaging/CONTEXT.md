# Native packaging

## Inputs
../go.mod, ../main.go, Info.plist, Glidepair.icns and ../icon_windows_amd64.syso.
Optional GLIDEPAIR_WINDOWS_SIGNER points to a trusted executable on the build Mac.

## Process
1. Generate the icon resources.
2. Build Glidepair.exe first. Match the version in Info.plist with the Details panel.
3. Leave GLIDEPAIR_WINDOWS_SIGNER unset for an unsigned Windows build. For a signed build, set it to an absolute executable path. The signer receives the staged Glidepair.exe path as its only argument. It must sign in place with the publisher certificate and return zero on success. Keep hardware or remote provider credentials outside the project.
4. Verify the Authenticode signature and certificate chain with osslsigncode and /etc/ssl/cert.pem. Use the same CA bundle for any timestamp. If signing is configured, any missing tool, signing error or failed verification stops the build.
5. Embed the final Windows SHA-256 in the Mac executable. Place the same Windows package in Contents/Resources for offline installation.
6. Verify both packages and their icons before replacing the previous release. Use ./packaging/build.sh --check for a disposable build. It also runs the signer if configured.

7. Set GLIDEPAIR_MAC_SIGN_IDENTITY to the approved local Apple Development certificate fingerprint when adopting a signing identity. Keep this value outside Git. A later build reuses the installed certificate and checks its designated requirement before replacing the app. A new checkout without a certificate or an existing signed app uses an ad hoc signature for testing. Its permissions can become stale on the next build.
8. Use ./packaging/build.sh --mac-only --check to test a Mac update while retaining the verified Windows release. Run ./packaging/build.sh --mac-only to install it after quitting Glidepair. The Windows file must match ../evidence/Glidepair.exe.sha256. Preserve the bundle ID, certificate identity and path.

9. On the original release Mac, use Python 3 with cryptography 40 or later. Keep the release.key file private in the Glidepair Release Signing folder in Application Support. The initial setup command `python3 packaging/release.py init-key` creates a private key and writes only its public half to ../updater/release.pub. Never regenerate that key for routine updates. Existing installations require the same public key.
10. Update the version in Info.plist, ../updater/schedule.go and the Desk panel. Run a full signed build. Run `python3 packaging/release.py package`. Check the signed index and both payloads with `GLIDEPAIR_VERIFY_RELEASE=1 go test -count=1 ./updater`.
11. Publish both packages, both SHA-256 files and Glidepair-update.json together under the matching vX.Y.Z GitHub release tag. Mark the complete release as latest. Add GLIDEPAIR_VERIFY_PUBLIC=1 to the verification command to compare the live index and both downloads with the local packages.

## Outputs
../release/Glidepair.app, its ../release/Glidepair.exe link, the arm64 ZIP, checksums and signed update index

## Human check
Check the installed icon against the panel. For a signed release, open Properties on Glidepair.exe in Windows. Check Digital Signatures for the expected publisher and a valid signature.
