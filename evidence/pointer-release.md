# Glidepair 0.6.0 checks

## Scope

Use Edge switching for one moving pointer. Use Local only to leave the two desktops independent. Use Screen clicks for one approved target on the primary display. Compare with [the original 0.5.0 observations](pointer-modes.md).

## Review decisions

1. [Input safety](../plans/pointer-reliability/final.md). The spot check found a gap between the last captured image and the press, a misleading send message and a stale target that could keep consent. All three reviewers asked for a single request, both approvals, a second check, local release, duplicate handling and an explicit result. The pair of grants plus the share, frame and point identify the request. A second request cannot run while the first is pending. The connection retains the last reply. A stale request from an earlier grant cannot cancel a new one. A failed send or missing result never triggers a retry. The receiver checks the latest captured image and physical input. It cannot guarantee that an application did not change focus between captures. We did not add a separate cross-platform window tracker. Confirmation means the input adapters accepted both events. It cannot confirm the effect inside another application.
2. [Delivery](../plans/pointer-delivery/final.md). The spot check called for both update prompts, saved sides and package comparisons. All three reviewers wanted matching source, five checked files, Stop tests and separate hardware evidence. Use the existing Mac cross-build so both packages contain the same Windows file. Separate build hosts would duplicate this work. Preserve side placement. Do not persist a live mode grant or restore a screen click after restart. Refuse control with an older peer. It cannot negotiate a shared input mode. Keep the three approved choices. Record unavailable hardware checks below.

## Automated checks

- Go race suite on the Mac, vet for macOS and Windows amd64, Windows amd64 build and JavaScript syntax checks passed.
- Desk tests included 400 simulated round trips. The session test used a 1312 × 848 Mac at 200% and a 2560 × 1600 PC at 150%. Mac (0, 424) entered Windows at (2557, 800). The first rightward unit stayed there at x = 2558. At x = 2559 the return reached Mac (2, 424).
- Tests covered local seams, scaling, negative coordinates, delayed and conflicting transitions, old peers, hover rejection, click cancellation during landing, duplicate requests and replies, an interrupted press, a lost reply and recovery after failed releases. Stop with a held modifier passed from either side. The saved side test covered a new desk and an opposite saved arrangement.
- Chromium and WebKit ran panel/pointer_smoke.cjs with simulated screens. Both passed the three modes, old peer prompts from each side, permission steps, responsive widths down to 320 px, frozen-frame targeting and cancellation. No real desktop input was sent.

## Hardware checks remaining

On Windows 11 check the upgrade from 0.5.0, launch and icon. On the pair, check one visible moving cursor with each physical mouse, the right-edge return, fast reversals, takeover, Stop with held input, HDMI changes, clipping, sleep, lock and link loss. Check both target directions on a harmless test window. Measure landing time and source drift during a file transfer. Simulated coordinates and network ping do not establish physical performance.
