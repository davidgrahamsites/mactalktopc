# Glidepair 0.4.0 verification

## Package checks

Built the Mac arm64 and Windows x64 packages on Apple silicon. The Mac package passed the strict code signature check. Its icon matched the packaged ICNS. The Windows PE icon group referenced all seven sizes from 16 to 256 pixels.

The updated Mac application launched. Its local panel reported Glidepair 0.4.0. A GET on the temporary private IPv4 download returned the same 12,796,928 bytes as the Windows build. The comparison ran on the Mac. The Windows SHA-256 for this build is `89bef4b4e42e6af2d48ea4d784d6b90a52c077919aaef28374869bf141709495`.

No Windows publisher certificate was available. The Windows build is unsigned. The packaging script supports an optional signer and checks its result before recording a digest. Failure tests covered missing tools, invalid signer configuration and rejection. Actual trusted signing remains untested.

## GitHub release

[Version 0.4.0](https://github.com/davidgrahamsites/mactalktopc/releases/tag/v0.4.0) targets commit `1d3ed67ea63ddde5698c2595b6b8a8752fef738b`. The public [executable](https://github.com/davidgrahamsites/mactalktopc/releases/download/v0.4.0/Glidepair.exe) and [checksum](https://github.com/davidgrahamsites/mactalktopc/releases/download/v0.4.0/Glidepair.exe.sha256) both matched the local files byte for byte when downloaded over HTTPS without a GitHub login. The release is a Windows x64 development build. Compare the downloaded file with [the checksum record](Glidepair.exe.sha256).

## Automated checks

- Ran `go test -race -count=1 ./...` on the Mac. All tested packages passed. Ran Go vet for both target platforms. Cross-compiled the Windows test packages.
- Ran the isolated Mac pasteboard checks in `platform/media_smoke.py`. All 28 passed. These used generated content on a private pasteboard.
- Exercised both clipboard directions with simulated native adapters and the real framed transport. Checked file names, image bytes, empty files, several transfer windows, text fallback, separate grants, no chat posts, no echo, lock, newer copies, cancellation, timeout and Forget.
- Verified SHA-256 for a 1,073,741,825-byte sparse archive between two local transfer workers with `GLIDEPAIR_LARGE_TEST=1 go test -count=1 ./clipmedia`. This measured the stream and staging logic only. Separate tests exercised cache ownership, expiry and replacement handling.
- Checked the Windows image and file codecs against synthetic DIB, PNG and Unicode file lists. Checked private network address validation before and after a simulated subnet switch. Changed all example addresses to fixtures before publication.
- Ran JavaScript syntax checks. Used Playwright with synthetic panel data to check the full URL field, subnet mismatch, error reset, older peer, both grants, 4 GiB progress, cancellation and ready state at four widths.
- Ran the root and scoped ICM checks. Reviewed ownership of native calls, grants, clipboard ordering, streaming, cleanup, messaging and packaging.

## Pending hardware checks

Run the [Windows Codex checklist](../WINDOWS-CODEX.md) with the two computers on one private IPv4 subnet. Check the downloaded file against the Mac panel. Verify the actual Windows clipboard in Paint and Explorer. Confirm the Mac can read those copies. Repeat in the opposite direction and check the behavior after reconnecting. Keep sample data disposable.
