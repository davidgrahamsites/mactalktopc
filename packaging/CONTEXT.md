# Native packaging

## Inputs
../go.mod, ../main.go, Info.plist, Glidepair.icns and ../icon_windows_amd64.syso.
Optional GLIDEPAIR_WINDOWS_SIGNER points to a trusted executable on the build Mac.

## Process
1. Generate the icon resources.
2. Build Glidepair.exe first. Match the version in Info.plist with the Details panel.
3. Leave GLIDEPAIR_WINDOWS_SIGNER unset for an unsigned Windows build. For a signed build, set it to an absolute executable path. The signer receives the staged Glidepair.exe path as its only argument. It must sign in place with the publisher certificate and return zero on success. Keep hardware or remote provider credentials outside the project.
4. Verify the Authenticode signature and certificate chain with osslsigncode and /etc/ssl/cert.pem. Use the same CA bundle for any timestamp. If signing is configured, any missing tool, signing error or failed verification stops the build.
5. Embed the final Windows SHA-256 in the Mac executable.
6. Verify both packages and their icons before replacing the previous release. Use ./packaging/build.sh --check for a disposable build. It also runs the signer if configured.

7. Set GLIDEPAIR_MAC_SIGN_IDENTITY to the approved local Apple Development certificate fingerprint when adopting a signing identity. Keep this value outside Git. A later build reuses the installed certificate and checks its designated requirement before replacing the app. A new checkout without a certificate or an existing signed app uses an ad hoc signature for testing. Its permissions can become stale on the next build.
8. Use ./packaging/build.sh --mac-only --check to test a Mac update while retaining the verified Windows release. Run ./packaging/build.sh --mac-only to install it after quitting Glidepair. The Windows file must match ../evidence/Glidepair.exe.sha256. Preserve the bundle ID, certificate identity and path.

## Outputs
../release/Glidepair.app and ../release/Glidepair.exe

## Human check
Check the installed icon against the panel. For a signed release, open Properties on Glidepair.exe in Windows. Check Digital Signatures for the expected publisher and a valid signature.
