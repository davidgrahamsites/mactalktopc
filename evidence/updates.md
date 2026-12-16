# Glidepair 0.5.0 checks

## Build and installation

The Mac build used the installed Apple Development identity. The previous designated requirement passed. The installed bundle passed strict signature checks. The production ZIP extractor unpacked the actual Mac package into a disposable directory. The extracted app passed the original signing requirement, version, architecture and icon checks. The Windows x64 GUI executable contains seven icon sizes. It has no Authenticode signature. The Mac package has no notarization.

The embedded Ed25519 public key verified the signed release index. Both package sizes and SHA-256 values matched. The Mac bundle includes the Windows download. Compare [the Windows digest](Glidepair.exe.sha256) after downloading.

## Tests

- Go race tests passed across the project. Mac and Windows vet and the Windows amd64 cross-build passed.
- Controlled tests checked malformed signatures, digest mismatches, redirects, duplicate checks, interrupted downloads, no downgrade, manual restart, install on Quit, disabling updates, rollback and cleanup.
- Chromium and WebKit used simulated data in Desk and Messages. Both roles passed checks at widths from 320 to 1100 pixels. Cases included pairing, multiple IP addresses, changed addresses, offline status, copy controls, update progress and restart.
- The scoped ICM checks passed. Review the owner contracts before changing the signed release format.

## Public release and Mac panel

GitHub marked [v0.5.0](https://github.com/davidgrahamsites/mactalktopc/releases/tag/v0.5.0) as latest. All five uploaded SHA-256 digests matched the release Mac. Anonymous downloads of the signed index and both packages matched the local files byte for byte. During publication an initial request still redirected to the older release. A repeat of the unmodified production check verified the new signed index and both package downloads.

The installed Mac served the same Windows executable on the private two-hour link. Desk displayed the Mac IP and the copy button. The live **Check for updates** command changed to **Checking for updates** and then **Up to date** with automatic updates on. The Mac was waiting for the PC during this check.

## Hardware checks

Check a real Windows 11 installation and a full version change on both devices. Confirm that input permissions, paired identity and Messages survive. Test Quit and Install & Restart separately. Check pointer travel with the desktop layout shown on screen. Do not infer live hardware results from a mock test.
