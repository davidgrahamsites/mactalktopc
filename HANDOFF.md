# Glidepair handoff

The Mac build produces both apps in [release](release). Keep one current build per target. Start with the [setup guide](README.md), then read [verification](evidence/checks.md). Use the [shared GitHub repository](https://github.com/davidgrahamsites/mactalktopc). Work on the mac branch here and the windows branch on Windows. Both branches start with the full project. Use separate clones. Use [GitHub Releases](https://github.com/davidgrahamsites/mactalktopc/releases/latest) for both packages.

## Sync the two Codex workspaces

Read the [Windows guide](WINDOWS-CODEX.md), [project decisions](DECISIONS.md), [test record](evidence/media-clipboard.md) and [project chat](CHAT-TRANSCRIPT.md). The chat captures the visible conversation through the first Windows download instructions and Mac launcher checks. Git shares committed project files. It does not copy live sessions or approvals.

1. Run `git status --short --branch` in the local clone. Keep existing work intact.
2. Run `git fetch origin mac windows`. If offline, report the age of the last available commit.
3. On Windows, read `git show origin/mac:HANDOFF.md`. On Mac, read `git show origin/windows:HANDOFF.md`.
4. Check `git log --left-right --oneline origin/mac...origin/windows` to find changes unique to either branch. Use `git pull --ff-only` on a clean checkout to update the current tracking branch. Review changes from the other platform before integrating them.
5. Record changes, tests and the next hardware check here when handing off work. Keep credentials, machine addresses and private data out of Git. Commit and push the handoff with the work when requested. Read the peer branch again before editing shared interfaces.

### Current handoff

## 2026-12-17 · Glidepair 0.6.1

[0.6.1 is public](https://github.com/davidgrahamsites/mactalktopc/releases/tag/v0.6.1) from b9a77bb. Both public downloads passed the signed update check. The installed Mac matched the archive. The panel showed 0.6.1, Up to date, the paired PC and then Windows control with the Mac pointer held. This is a software state observation. Verify the physical hold, rightward return and installed PC version on the pair.

Use [the edge hold plan](plans/edge-hold/final.md) and [current checks](evidence/edge-hold.md). This replaces the simple contact rule in 0.6.0. Update both apps. Choose **Desk → Edge switching** and **Allow control** on both. The older 0.6.0 protocol still works. The computer with the physical mouse applies its installed switching rules.

With another Mac app in front, reach the left edge and push farther left. Reverse far inside Windows. Only Windows should move. Touch the Windows right edge. Push farther right to return. Repeat in the opposite direction. Use Esc or Stop for recovery. Record the actual hardware result separately. No pairing or Mac privacy settings need to be reset.

## 2026-12-17 · Glidepair 0.6.0

Both apps now have Edge switching, Local only and Screen clicks. Read [release checks](evidence/pointer-release.md). See [the combined design](plans/pointer-handoff/final.md) and [the original failure](evidence/pointer-modes.md) for background.

[Release 0.6.0](https://github.com/davidgrahamsites/mactalktopc/releases/tag/v0.6.0) is public. The release tag points to b9ab647. The Mac updated from 0.5.0 with Install & Restart. It reconnected to the existing Windows peer. The diagram kept Windows on the left. The Mac reported **Up to date** and **Update the Windows PC**. Input stayed off. The public updater verified both packages.

On Windows use **Check for updates** then **Install & Restart**. Confirm both versions before enabling input. Keep Windows on the left. Select **Desk → Edge switching → Allow control** on both computers. Cross the Mac’s outer left edge and return through the Windows right edge with the same mouse. Watch the stationary screen. Press **Esc** if the wrong pointer moves. Repeat from Windows. Test a held button, a display change, Stop and one deliberate click in Screens. Record hardware results separately. Do not publish real addresses or input.

## 2026-12-16 · Automatic updates 0.5.0

Glidepair 0.5.0 adds **Check for updates** to Desk, Messages and the native menus. The Mac also shows **Mac IP** when paired. See [update verification](evidence/updates.md). Quit any older Windows copy and install [Glidepair.exe](https://github.com/davidgrahamsites/mactalktopc/releases/latest/download/Glidepair.exe) once. Check the Mac address on the PC’s private subnet. The Mac panel reported **Up to date**. The public update client verified both downloads. Verify **Up to date** on Windows. Test an upgrade on Windows 11 with the next signed release.

Use [packaging](packaging/CONTEXT.md) on the release Mac. Reuse the installed Mac signing identity and the separate release key. Never commit either private key. Keep both apps on the same version and publish the signed index together with the two packages.

## 2026-12-16 · Mac access repair 0.4.1

Mac 0.4.1 is installed with an Apple Development signature. The original Windows 0.4.0 executable is unchanged. The Mac reconnected to the Windows PC after the repair. The owner must approve the current Mac build and allow control on both computers. Check actual pointer travel in both directions. Keep the Windows release unchanged for this Mac repair. See [Mac access checks](evidence/mac-access.md).

The Swift hub points to the local release bundle. Keep that path. Future local Mac updates should reuse the installed certificate. Use `./packaging/build.sh --mac-only --check` to verify compatibility before installing. A fresh checkout requires a signing identity to preserve permissions across builds. Never reset permissions in build scripts.

## 2026-12-16 · Glidepair 0.4.0

Start with the [Windows Codex brief](WINDOWS-CODEX.md) and [0.4.0 checks](evidence/media-clipboard.md). The Mac changed networks. The owner confirmed the PC now uses the same Wi-Fi or Ethernet network. The old download address expired. The refreshed local link served the correct file in a Mac-side test. Recheck both addresses if discovery fails. The Windows executable is unsigned. The packaging script can use a trusted publisher signer when configured.

Enable both clipboard switches on both computers to send new images and files automatically. The host keeps the currently selected temporary files while the app runs. A copy in Messages still needs Save. Test paste and cancellation in both directions on a real pair. Keep all addresses, credentials, pairing data and clipboard samples out of public commits.

## 2026-12-16 · Two-way clipboard 0.3.1

Use [the operating guide](README.md) and [clipboard release checks](evidence/clipboard-build.md). Both clients must support two-way clipboard sharing. Keep clipboard grants separate from control and screen sharing. Check the live Windows and Mac pair with disposable text. Test copying in both directions after a restart and after lock. Confirm that no earlier copy is sent.

## 2026-12-16 · Earlier Messages 0.2.0

Use [the operating guide](README.md) and [release checks](evidence/messages-build.md). Both packages include Messages and optional Mac-to-Windows text clipboard sharing. Update both copies. One-sided updates keep the existing Desk, Screens and Send routes. Pair once before queuing offline. The Mac menu and PC tray both open Messages.

Review [delivery improvements](plans/message-delivery/final.md) and [daily use](plans/message-use/final.md). The two physical systems still need a live check. Run the existing desk checks plus the file, link, consent and paste checks. Leave real projects out of fault tests.

## 2026-12-16 · Earlier Messages planning

Read the [conversation plan](plans/conversations/final.md) and the [file plan](plans/thread-files/final.md). Try the [preview](plans/conversations/preview.html). See the [review record](evidence/messages-review.md) for checks. The earlier release used Send only.

The owner wants threads on both computers, with links, replies and files. Show the file in the thread. Wait for Save. Support videos and project archives over 1 GB in the first version. The proposed 8 GiB limit is a design choice.

The initial plan called for shared fixtures for two named threads. Test a quoted reply, a repeated title and a repeated attachment name. Check mixed versions before enabling new message types. Leave Desk and Screens independent of Messages. Keep the Windows download route separate.

## Current behavior

Go owns the protocol and desk. Go with native Objective-C and C adapters runs on the Mac. Go calls Win32 on Windows. The two OS roles are symmetric for control. The Mac listens and the PC dials. A new connection remembers the peer key. Control and screen sharing need a fresh grant after a disconnect.

The [plan index](plans/CONTEXT.md) separates proposals from checks. The [decision record](DECISIONS.md) identifies the user priorities. The [panel contract](_shared/panel.md) and [native contract](_shared/native.md) define the interfaces.

## First download on a PC without Glidepair

1. On the Mac, open **App Opener Hub → Utilities → Glidepair**. Search for Glidepair if needed. The Mac entry and its icon were verified.
2. Choose **Start download link** in Glidepair. If the Mac has changed networks since the link started, choose **Stop link** first.
3. On Windows, open Edge and press Ctrl+L. Type the entire address shown by the Mac, including http:// and port 8787. Press Enter. No existing pairing is needed.
4. Check the downloaded executable against the Mac panel or the GitHub release checksum. Start the Windows app. For manual pairing, enter only the current Mac IPv4 address in the Windows app.

## Windows distribution

Use **Start download link** on the Mac setup panel or Details. Keep both release files together. The Mac binds TCP 8787 for two hours on its first private IPv4 broadcast interface. Only the matching Windows executable is served. A normal launch leaves the link off. Launch with `--share-windows` to start it immediately. Use **Stop link** to close it.

## Next live check

1. Run the Windows 11 x64 package on the same private subnet.
2. Confirm the code on both displays. Grant access to Glidepair yourself.
3. Move across both outer edges. Check center and corner landings. Check that internal monitor seams stay local.
4. Use sample text. Hold a modifier while interrupting the link. Verify local input recovers. Reconnect without restoring a grant.
5. Attach and disconnect HDMI. Confirm the map updates and control pauses. Check primary-screen sharing and file acceptance both ways.
6. Run one Codex job in each local checkout. Use distinct task labels. Verify both jobs keep running during a switch.
7. If Skydive is available, ask it to read the labels from the Mac panel. Use dummy work. Do not approve any permission prompts through voice control.

## Build

Use a Mac with Xcode tools, Go and Python 3. Run `go test -race ./...` and `go vet ./...`. Run `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...`. Rebuild icons with `./packaging/icons.sh` after artwork changes. Quit the running copy before replacing it with `./packaging/build.sh`. Run the root and scoped ICM checks.

The app is for one trusted pair. Full desktop control can operate visible application controls. Review sensitive actions locally. The native adapters do not target locked screens or administrator prompts. The first release does not automate shared edits, merge branches, or use a private Codex or Skydive interface.
