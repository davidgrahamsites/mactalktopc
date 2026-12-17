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

## Release and Mac upgrade

The [public v0.6.0 tag](https://github.com/davidgrahamsites/mactalktopc/releases/tag/v0.6.0) points to [b9ab647](https://github.com/davidgrahamsites/mactalktopc/commit/b9ab64732c81dbf929fc76261b11c3a1a7e55d0e). Both local branches and both GitHub branches matched that source at publication. The follow-up commit records the results and the [Windows checksum](Glidepair.exe.sha256). No release binary goes into the source branches.

| Package | Bytes | SHA-256 |
| --- | ---: | --- |
| Glidepair.exe | 13001728 | 62b558efd083b797854a35d6a64cc0a6bec4d4cb444ecd7fb2086091b0735a9e |
| Glidepair-mac-arm64.zip | 11694009 | 3104bbf793e55e82850088ca35cf364a787706eea8c96a38dcca99e98ea8b24a |

- Built from the clean tagged source. The Mac bundle met the existing Apple Development signing requirement. The Mac icon matched the source. The Windows PE icon group linked all seven sizes from 16 to 256 pixels. The Mac is not notarized. Windows has no Authenticode publisher signature.
- The installer unpacked the archive and verified its identity. The updater verified the signed update file and both payloads. All five GitHub draft downloads matched byte for byte. GitHub marked the release latest. The production feed client verified both public packages. The two public checksum files and update file matched their local copies.
- The running 0.5.0 Mac downloaded 0.6.0. Install & Restart reopened 0.6.0. The panel reported Up to date. It reconnected to the existing Windows PC, displayed Windows on the left and blocked remote input with Update the Windows PC. The installed bundle matched every file in the public archive. Both release checks passed again after installation. Removed the temporary package copies.
- The scoped ICM checks and all five pointer plan folders passed. The design review and simulated tests do not replace a hardware trial.

## Hardware checks remaining

On Windows 11 check the upgrade from 0.5.0, launch and icon. On the pair, check one visible moving cursor with each physical mouse, the right-edge return, fast reversals, takeover, Stop with held input, HDMI changes, clipping, sleep, lock and link loss. Check both target directions on a harmless test window. Measure landing time and source drift during a file transfer. Simulated coordinates and network ping do not establish physical performance.
