# Clipboard sharing · Glidepair 0.3.1

## Use

See the [operating guide](../README.md). Update both computers. Open Desk and enable the clipboard switch on each one. Use Ctrl+C on Windows and ⌘V on the Mac. Try ⌘C on the Mac and Ctrl+V on Windows. Use disposable text first.

## Design

Both desktops must agree to the two-way capability. A 0.2.0 peer cannot activate the new mode. Each stores its own choice for that pairing. Forget clears it. The live clipboard is independent of screen and input control.

The [session worker](../app/clipboard.go) watches for changes every 75 ms while connected and authorized. It ignores earlier copies after unlock or reconnect. A new local edit takes priority over an unapplied remote edit. Same-order simultaneous copies resolve to the Mac. Newer queued items replace older ones. The adapters mark their own writes to prevent echoes. Clipboard contents stay out of SQLite and are never queued for offline use.

The [Windows reader](../platform/clipboard_windows.go) checks the [clipboard sequence number](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getclipboardsequencenumber) and resolves [RtlMoveMemory](https://learn.microsoft.com/en-us/windows/win32/devnotes/rtlmovememory) from Ntdll.dll before copying bounded text. The [Mac adapter](../platform/clipboard_darwin.m) checks the pasteboard version and marks incoming text for this host. Both reject unknown or protected clipboard types. Unmarked passwords can still transfer as plain text.

## Verification

- Paired Go sessions on the Mac used synthetic clipboards. They tested both directions, Unicode, links, repeated copies, echo prevention, rapid changes, a simultaneous copy, stale grants, lock, reconnect, opt-out, Forget, preference recovery and old clients.
- The Go race suite passed on the Mac. Vet passed for both platforms. The two apps built for Mac arm64 and Windows amd64. Both app icon checks and Mac signature verification passed.
- Physical Windows paste, two-device Wi-Fi behavior, clipboard access prompts and application-specific clipboard types still need the PC. Files and pictures use Messages. The Windows program is an unsigned development build.

The Mac adapter also passed a named pasteboard test with sample data. It checked text, links with titles, HTML and RTF alternatives, private markers, files, Unicode writes, no echo and stale-version rejection. No general clipboard data was used. The full ICM check and all 14 scoped checks passed.

## Release

The app is running on the Mac. The private Windows route returned HTTP 200. All 12,430,848 bytes matched the executable. The unauthenticated local Messages API returned HTTP 403. The two-hour route can be restarted with **Start download link**. Use the address displayed by the running Mac.

    091acfed06efd167a8e964cf1da80a29e786310f764f6ec4496a5ddda504df95  release/Glidepair.exe
    3a328a90582e3290d2f0f2cbf53086a37bdb1841da386a804f9a0eba984191fc  release/Glidepair.app/Contents/MacOS/Glidepair
