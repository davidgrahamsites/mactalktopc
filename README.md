# Glidepair

Use one mouse and keyboard with your M1 Mac and Windows 11 PC. Keep both Codex jobs running in their own workspaces. Use Glidepair **0.6.1** on both computers for firm edge switching. Older peers can stay linked while you update.

## Download for Windows 11 x64

[Download Glidepair.exe for Windows](https://github.com/davidgrahamsites/mactalktopc/releases/latest/download/Glidepair.exe) · [Release notes and SHA-256](https://github.com/davidgrahamsites/mactalktopc/releases/latest)

This unsigned development build can trigger a Windows publisher warning. Keep SmartScreen enabled. Compare the file with [the recorded SHA-256](evidence/Glidepair.exe.sha256). You can download it from any network. Connect the PC and Mac to the same private IPv4 subnet before pairing.

## Mac and Windows updates

[Download Glidepair for Apple silicon](https://github.com/davidgrahamsites/mactalktopc/releases/latest/download/Glidepair-mac-arm64.zip). This development package uses an Apple Development signature. It is not notarized. Keep macOS security protections enabled.

1. For a build older than 0.5.0, quit Glidepair from its menu. Install the new build once. Keep the app in a local folder you can write to. Keep the Mac app named Glidepair.app.
2. Select **Check for updates** in Desk, Messages or the native menu. Wait for **Up to date** or the download progress.
3. Finish active transfers. Choose **Quit Glidepair** to install a ready update on exit. Choose **Install & Restart** to apply it now and reopen. Closing the browser tab leaves the app running.
4. Turn off **Auto updates** on either computer to stop scheduled checks and installation on exit. Manual checks and **Install & Restart** remain available.

Glidepair checks GitHub Releases at launch and every six hours. Checks require internet access. GitHub receives a normal HTTPS request. Messages, clipboard contents and pairing data stay on your computers. A failed check leaves the LAN connection available. Both apps check the signed release index, package size and SHA-256 before installation. The Mac also checks the existing signing requirement. A partial download will be retried on a later check.

## Start from source

Read the [Windows Codex handoff](WINDOWS-CODEX.md) for the Windows build and the latest test checklist. Use the mac branch on the Mac and the windows branch on the PC. Both branches contain the full project.

Run `./packaging/build.sh` on Apple silicon with Xcode command line tools and Go installed. The script makes both apps in `release/` and checks their icons. Keep build outputs outside Git. Follow the [release instructions](packaging/CONTEXT.md) for signed updates.

## Connect

1. Open `release/Glidepair.app` on the Mac. Find **Mac IP** at the top of Desk or Messages, or open the Glidepair menu. Click the address in the panel to copy it. If there is more than one, choose the address on the PC’s subnet.
2. Download the Windows executable from the link above. For a local download, choose **Start download link** on the Mac.
3. For a local download, enter the displayed HTTP address in the PC browser.
4. Run the downloaded **Glidepair.exe**. Keep both computers on the same private IPv4 subnet. Enter the Mac IPv4 address or paste the download link in the Windows panel if discovery fails.
5. Check all four groups of the code on both screens. Choose **Codes match** on each computer only if the groups agree.
6. On the Mac, select **Open Accessibility**. Turn on **Glidepair** in **System Settings → Privacy & Security → Accessibility**.
7. Return to **Desk**. If it asks for **Input Monitoring**, open that page and turn on **Glidepair**. Choose **Quit & Reopen** if asked.
8. Select **Desk → Edge switching** on each computer. Select **Allow control** on each computer you trust.
9. With Windows on the left, wait for **Push past the left edge** on the Mac. Release all keys and mouse buttons. Reach the Mac’s left edge. Push farther left. Only Windows should move. Reach the Windows right edge with the same mouse. Push farther right to return.

If Glidepair is missing from a settings list, click **Show Glidepair in Finder**. Drag the selected app into the permission list. A previous ad hoc build can leave a switch that looks enabled for an older signature. If macOS keeps prompting, remove only the old Glidepair row with **−**. Add the current app from Finder. Turn on the new row. Return to Desk. A password field can pause input. Click outside it before testing.

Both apps use the default browser for the local control panel. Keep the app running. Reopen the panel from the Mac menu bar or Windows notification area. Closing the tab leaves the connector running. Use **Quit Glidepair** to close it.

The Mac package is locally signed. The Windows executable is unsigned. Both are development builds. Keep existing OS security protections in place. If a managed computer blocks the app, use a signed release approved by the administrator.

## Open Messages

1. Run the updated Glidepair app on each computer. Put both on the same private Wi-Fi network. Check the pairing code on both displays if asked.
2. Choose **Messages** in the panel, Mac menu bar or Windows tray. Mac opens a WebKit window. Windows uses an Edge app window when available. The default browser is the fallback.
3. Choose **+ New**. Enter a thread name such as **Windows build**. Send the first post to share the conversation.
4. Press Enter to send text or a link. Press Shift+Enter for a new line. Choose **Reply** to quote a post. Select the quote to jump to the original. A link opens only when you select it.
5. Attach, drop or paste one file into the selected conversation. Choose **Send**. Wait for preparation to finish before quitting. Leave room for one private copy on the sender. Each file can be up to 8 GiB. Up to eight offers can be open in each direction.
6. On the receiving computer, choose **Save** in the thread. The file content starts crossing the network only after Save. Choose **Decline** to skip it.
7. Choose **Open folder** after verification. Check **Downloads → Glidepair Inbox**. An existing name gets a number. Use **Pause**, **Resume**, **Retry** or **Cancel** on the receiving card. Cancel preserves completed files.

The window can stay closed after Send. Keep Glidepair running on both machines for delivery. After the first connection between updated versions, offline messages queue for the same pair. A partial download resumes from a verified block when possible. If the card says to check the destination, check for a completed file before choosing Retry.

Messages uses the paired local connection. It works independently of screen sharing and input permission. No Bluetooth or cloud relay is used. Messages and transfer records stay in the local user profile. History uses SQLite without separate database encryption. Forget retires the queue and hides the old conversation history. It leaves the old database on disk. Protect the local account.

## Copy and paste both ways

1. Use 0.5.0 or later on both computers. Check the version under **Details**.
2. Open **Desk** on the Mac and the PC. Under **Mac ↔ Windows clipboard**, turn on the switch on each computer.
3. Copy text or a link with **Ctrl+C** on Windows. Paste on the Mac with **⌘V**.
4. Copy with **⌘C** on the Mac. Paste on Windows with **Ctrl+V**.

Glidepair remembers both choices for this pair. Only new copies cross the network. Sharing pauses while a computer is locked or disconnected. Unlocking or reconnecting does not send the previous clipboard. Turn off either switch to stop sharing. Forget clears the saved choice. Clipboard sharing works independently of control and screen sharing.

Plain text and links can be up to 8 KiB. Each new copy replaces the other clipboard. Glidepair skips protected items and unrecognized formats. Passwords copied as ordinary text can still transfer. Switch sharing off before copying private information.

### Paste an image or files

1. Enable **Share images and files** on the Mac and PC. This separate choice starts off. Each new copy starts a transfer immediately.
2. Copy a screenshot or an image in an editor. To copy files, select up to 32 local files in Finder or File Explorer. Use Copy. ZIP a folder before copying it.
3. Wait for **Ready to paste** on Desk. Paste an image into an editor. Paste files into a folder on the receiving computer. Press Command+V on Mac or Ctrl+V on Windows.
4. Choose **Cancel transfer** to stop a pending copy. Turn off the lower switch to keep text sharing only.

An image can contain up to 40 million pixels and 64 MiB of PNG data. One file selection can total up to 8 GiB. Skip network shares, shortcuts to remote storage and cloud placeholders. Temporary files stay in the local app cache. The app keeps the current selection and at most three earlier, unchanged copies for up to an hour. Paste files into your chosen folder before quitting. Clipboard copies do not create Messages posts. Use Messages to let the other person choose Save first.

## Download from your Mac

Keep `Glidepair.exe` beside `Glidepair.app` on the Mac. The Mac checks that the file belongs to this release. The link shares just that file over HTTP on TCP port 8787 for up to two hours. Anyone on that private subnet can download it while the link is active. Use a trusted network. The link does not grant desktop access.

Choose **Stop link** to close it early. If the Mac changes networks, stop and restart the link. The controls are also on **Details**. If a hotspot isolates clients, use a Wi-Fi network that allows the two computers to reach each other.

The Windows app is unsigned. Compare the hash shown on the Mac against this PowerShell result before running the file. Adjust the filename if your browser renamed it.

```powershell
Get-FileHash -Algorithm SHA256 "$HOME\Downloads\Glidepair.exe"
```

## Move across

Select one of three modes. Starting Glidepair leaves control off. An existing layout is kept. New setups place Windows on the left.

- **Edge switching** in Desk moves the mouse and keyboard between computers. Allow control on both. Only the active desktop should receive the shared input. The idle Windows pointer may stay visible.
- **Local only** in Desk keeps input on each computer. Pairing, Messages and approved clipboard sharing stay available.
- **Screen clicks** in Screens allows one click on a shared primary display. Share one screen. Choose this mode and **Allow one click** on both computers. On the viewer select **Target one click**. Click the frozen image within four seconds. Moving over it, dragging and typing stay local. A changed image can cancel the click. Check an unconfirmed result on the receiving screen before trying again.

### Edge switching checks

- Use **Swap sides** on the Mac if the drawing is reversed. Allow control again on both after changing sides.
- Touching the edge keeps control on the current computer. Push outward in one short stroke. Glidepair counts six movement units in 180 ms. There is no dwell delay. The keyboard follows the pointer. While Windows has control, reversing in the middle of the screen keeps the Mac pointer fixed. Keep using your normal Mac app. Glidepair can stay in the background.
- Release keys and mouse buttons before switching. A drag stays on its original computer. Send a file in **Messages**.
- Each computer keeps its own monitor layout. One outermost vertical edge on each connects the computers. For tied edges, Glidepair prefers the primary display, then a stable display ID. A halfway crossing lands halfway down the destination. Internal monitor boundaries stay local.
- Check **Details** after plugging in HDMI or changing display resolution. Allow control again when the map is correct. A lock, sleep, link loss or local takeover can also disarm input.
- Press **Esc** while driving the other desktop to return control. Select **Stop** in the panel or **Stop control and sharing** in the native menu to stop both. Use **Details → Forget computer** to remove the remembered peer. Forget on both to clear both saved identities.

## Run two Codex jobs

Start with [the cross-computer handoff](HANDOFF.md) and [the project chat transcript](CHAT-TRANSCRIPT.md). The Windows session can read the [Windows guide](WINDOWS-CODEX.md) without access to the Mac.

1. Check out the same starting commit in two separate local Git clones. Keep live checkouts outside synced folders.
2. Open one local Codex session on the Mac. Give it the `mac` branch and Mac-specific files.
3. Open another local Codex session on the PC. Give it the `windows` branch and Windows-specific files.
4. Assign changes to shared interfaces to just one session at a time. Record the agreed inputs and outputs in the project.
5. Give each job a short label on the Desk tab. These labels are manual. Each Codex session keeps its own prompts, approvals, files and credentials.
6. Review the two changes and run the native tests on each computer. Merge from one integration checkout.

A Git remote is optional. For an offline handoff, use a Git bundle containing the intended commits. Verify it in the receiving clone before fetching a new review branch. For example, start both clones at the same commit. Name that base tag `desk-base` on the sender and use `windows-work` as the source branch. Run these commands in the sender's checkout.

```sh
git bundle create windows.bundle desk-base..windows-work
git bundle list-heads windows.bundle
```

Review the bundle contents. Attach it in **Messages**. Choose Save on the other computer. Run the next commands in the receiving checkout. Adjust the file path if needed.

```sh
git bundle verify "$HOME/Downloads/Glidepair Inbox/windows.bundle"
git fetch "$HOME/Downloads/Glidepair Inbox/windows.bundle" windows-work:refs/heads/review-windows
git diff HEAD...review-windows
```

These commands create a review branch. They do not merge it. See [Git bundle](https://git-scm.com/docs/git-bundle) and [Codex worktrees](https://learn.chatgpt.com/docs/environments/git-worktrees). Codex needs its own service access.

## Use Skydive

Open the Mac panel. Start [Skydive in ChatGPT](https://help.openai.com/en/articles/20001745-using-skydive-on-your-mac) on an eligible account. Try “In Glidepair, open Details and read the two display sizes.” Then try “Show me which computer has control.” Verify the named target before sending work. Handle permissions, pairing and Codex approvals yourself.

Skydive can see what is displayed on the Mac. This can include a Windows preview. Close private windows first. Glidepair connects over the LAN. Skydive uses OpenAI services separately. There is no direct Skydive API integration or Windows Skydive client in this build.

## View and exchange

- Open **Screens** on the host. Choose **Share screen**. On the Mac, allow screen recording when prompted. Retry after granting access. Open **Screens** on the other computer. Only the primary display streams. Viewing starts without click access. Use **Screen clicks** for a single click. Use **Edge switching** for keyboard control. This is a periodic JPEG preview without audio.
- Use **Send** for one file up to 32 MiB or plain text up to 16 KiB. Accept or decline on the receiver. Files arrive in **Downloads → Glidepair Inbox**. Duplicate filenames receive a number. Use Messages for threads and larger files.
- The two named requests open the receiver's panel or inbox after acceptance. No arbitrary shell command is offered. An interrupted legacy Send item needs a new offer. Stopping input and screen sharing does not cancel a completed or accepted transfer. Quit to break the connection.

## Troubleshoot

If Windows reports different subnets, compare the Mac address with **This PC** under Connect. For a /24 mask (255.255.255.0), the first three numbers must match. Join the same private Wi-Fi or connect Ethernet to that router. Check guest isolation and VPN routing. Leave address assignment automatic. Restart the Mac download link if the Mac changes networks.

Check that the Mac allows local network access. Check that the app can communicate on the private network. Discovery uses UDP 49172. The PC connects to the Mac over TCP 49172. The browser uses loopback port 49173. No router changes are needed. Guest network isolation can prevent a connection. Login screens, protected windows, elevation prompts and some system shortcuts remain local.

See [Messages checks](evidence/messages-build.md), [build checks](evidence/checks.md), [handoff](HANDOFF.md) and [architecture](CONTEXT.md).
