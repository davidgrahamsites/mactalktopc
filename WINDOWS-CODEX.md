# Glidepair 0.6.1 for Windows Codex

Use this brief to discuss the shared Mac and Windows build. Read the Windows branch first. This is a development build for two computers that belong to one user.

## Start here on Windows

[Download Glidepair.exe](https://github.com/davidgrahamsites/mactalktopc/releases/latest/download/Glidepair.exe) · [Release page](https://github.com/davidgrahamsites/mactalktopc/releases/latest) · [SHA-256](evidence/Glidepair.exe.sha256)

The public download works even when the computers are on different networks. The app still needs a shared private subnet to pair. This Windows build is unsigned.

Read the [project transcript](CHAT-TRANSCRIPT.md), [handoff](HANDOFF.md) and [decisions](DECISIONS.md). On an existing clone, run `git fetch origin mac windows` and read `git show origin/mac:HANDOFF.md` for the Mac’s latest status. On a new PC, use the clone command below. Work on the `windows` branch.

Quit a pre-0.5.0 version from the Windows notification area before opening the new file. Check **Mac IP** on the Mac panel or menu. Enter that address in Glidepair on Windows.

Use **Check for updates** in the notification area, Desk or Messages. With **Auto updates** enabled, the app checks at launch and every six hours. It installs a verified release on Quit. Use **Install & Restart** to update sooner. Keep the app on a writable local drive. Check that the new version opens and the previous executable is removed. Retest pairing, Messages and input in both directions. Keep SmartScreen enabled.

## If Glidepair is missing on Windows

To download directly from the Mac, open Glidepair in App Opener Hub under Utilities. Choose **Start download link**. In Edge on the PC, press Ctrl+L. Enter the full address displayed by the Mac, including port 8787. Press Enter. After a network change, stop the old link and start a new one on the Mac. Each link expires after two hours. After download and verification, start the Windows app and compare pairing codes.

## Start with the connection

The original Mac and Windows addresses were on different private IPv4 subnets. Both used a /24 mask. The Mac has since joined the PC network. A Mac-side check verified the new download link. The live PC test is pending. The old error appeared before a socket opened. Windows SmartScreen is a separate issue.

1. Check the active Windows adapter with `ipconfig`. Keep the output private.
2. Compare the network prefix with the address on the Mac. With mask 255.255.255.0, the first three numbers must match. The last number must differ.
3. Put both computers on the same private LAN. Check Ethernet, guest Wi-Fi and VPN routing if the prefixes differ. Leave IP assignment automatic.
4. Open Glidepair on both computers. Let the PC find the Mac. For manual setup, enter the Mac IPv4 address or paste its Glidepair download link. Compare all pairing code groups on both displays before approving.
5. Check **Details** for Mac **0.6.1** and Windows **0.6.1**. A previous copy may still be running in the notification area.

The Mac advertises on UDP 49172. The PC connects to the Mac on TCP 49172. The optional two-hour download uses TCP 8787 on the Mac. The control panel uses loopback only. Keep discovery, download and pairing local. Never post real addresses, pairing codes, credentials or clipboard contents to GitHub.

## Permission and pointer check

The real Mac and Windows PC linked. The Mac previously showed two enabled switches, but macOS rejected the Accessibility grant for an older ad hoc signature. The repaired Mac uses a development certificate. On the Mac, follow **Desk → Open Accessibility** and enable Glidepair. Do the same for Input Monitoring if Desk asks. Select **Edge switching** in Desk. Approve control on each computer after reconnecting. With Windows on the left, push past the middle of the Mac’s left edge. Reverse direction in the middle of Windows. The Mac must stay fixed. Touch the PC’s right edge. Push farther right with the same mouse to return. Check that only the receiving pointer moves. See the [three modes](README.md#move-across) and [release checks](evidence/edge-hold.md). Release buttons and keys before crossing. Keep the connection and each control grant separate when diagnosing a failure.

## What changed

- The PC shows its IPv4 addresses with prefix lengths. The entry field accepts the Mac download link and reports why an address fails.
- **Desk → Mac ↔ Windows clipboard** shares new plain text and links up to 8 KiB after both computers opt in.
- **Share images and files** needs its own approval on each computer. Copying starts the transfer immediately. Wait for **Ready to paste**. Use Ctrl+V on Windows or Command+V on macOS.
- Copy a screenshot to paste pixels into an editor. Copy files in Explorer or Finder to paste files into a folder. Images use PNG up to 64 MiB and 40 million pixels. A selection can hold up to 32 regular local files and 8 GiB total. ZIP a folder first.
- The receiver verifies the sizes and SHA-256 values before publishing. It stages files in a private cache. A newer copy, cancellation, lock, disconnect or revoked grant stops a pending transfer. Turn sharing off before copying private data.
- **Messages** has conversation threads. Its attachment bytes wait for **Save** on the receiver. Clipboard copies stay out of chat history.
- The current Windows executable is unsigned. The build supports an optional trusted Authenticode signer. A trusted publisher certificate is still needed. Keep SmartScreen enabled. Compare the downloaded SHA-256 with the Mac panel. A matching hash confirms the file matches the Mac copy. It cannot establish publisher identity. See [Microsoft’s SmartScreen guidance](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/smartscreen-reputation).

## Work from Windows

Clone the Windows branch into a new folder if there is no existing checkout.

```powershell
git clone --branch windows https://github.com/davidgrahamsites/mactalktopc.git
Set-Location mactalktopc
```

Read AGENTS.md, CONTEXT.md, HANDOFF.md and the contract in the folder being changed. Use Go 1.23 or newer on Windows 11 x64. Close any running Windows copy before replacing its executable.

```powershell
go test ./...
go vet ./...
go build -trimpath -ldflags="-s -w -H windowsgui" -o .\release\Glidepair.exe .
Get-FileHash .\release\Glidepair.exe -Algorithm SHA256
```

The Mac build script produces both packages and binds its Windows download to that exact binary. A local rebuild can have a different hash. Keep the Mac package and its matching Windows file together.

## Checks still needed on the real pair

1. Confirm the live Wi-Fi connection and matching code. Report only which check failed.
2. Turn on both clipboard switches on each computer. Copy disposable text and a screenshot in both directions. Paste the image into Paint or Preview.
3. Copy two local files, including a Unicode name. Paste into an empty folder. Compare checksums in each direction. Repeat with an archive over 1 GiB.
4. Cancel a transfer. Repeat with a newer local copy and a locked desktop. Verify that the previous file never replaces a newer copy. Turn off sharing and confirm that further copies stay local.
5. Send an attachment in a Messages thread. Check that it waits for Save. Test the outer screen edge and an HDMI layout change separately.

The Mac checks covered isolated native pasteboards, simulated peer sessions, file streaming over 1 GiB and the panel. Windows was cross-compiled. Live Windows clipboard behavior, pairing and trusted publisher signing remain unverified.

## Code map

- `link/` validates private IPv4 addresses and handles authenticated transport.
- `app/clipboard.go` owns grants and order. `app/clipboard_media.go` owns the worker.
- `platform/media_windows.go` handles PNG, DIB and CF_HDROP. The Mac adapter uses AppKit.
- `clipmedia/` streams and verifies temporary copies. `messages/` and `parcels/` handle conversations and saved attachments.
- `panel/` owns the controls. `packaging/` owns release verification and signing.

The mac and windows branches start from the same source. Keep protocol changes compatible. Discuss test results before merging changes from either branch.
