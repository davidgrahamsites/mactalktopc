# Verification log

## Inputs
../HANDOFF.md and ../plans/CONTEXT.md

For Messages, use ../plans/conversations/final.md, ../plans/thread-files/final.md, ../plans/conversations/preview.html, ../plans/message-delivery/final.md and ../plans/message-use/final.md.

## Process
1. Keep reviews separate from build checks.
2. Report missing hardware evidence.

## Outputs
reviews.md and checks.md

Keep the Messages plan review in messages-review.md. Keep the sample window in messages-preview.png. Keep the release checks in messages-build.md and the real interface capture in messages-live.png.

Record clipboard and Windows download results for 0.3.1 in clipboard-build.md.

Use Glidepair.exe.sha256 to compare the published Windows release with the current build.

## Human check
Check whether each platform actually ran.
Check whether each Messages result used the preview or a real file on two computers.

Check media-clipboard.md for 0.4.0. Compare the packaged Windows SHA-256 to the copy downloaded from the Mac. Keep real addresses and clipboard contents out of evidence.

See mac-access.md for Mac 0.4.1. Verify the actual app signature, the selected permission step, both control grants and physical movement separately.

See updates.md for 0.5.0. Distinguish mock update tests, local package checks and public downloads.

Use [pointer-modes.md](pointer-modes.md) for routing probes, mechanism sources and mode reviews. Keep a physical test separate from the two simulated routers.

See [0.6.0 checks](pointer-release.md) for the two improvement reviews and build evidence. The earlier pointer-modes.md describes the starting build.

Use [edge-hold.md](edge-hold.md) for the 0.6.1 push, reversal and release checks.
