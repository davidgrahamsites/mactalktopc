# Glidepair 0.2.0 · Messages release checks

16 December 2026 · Apple silicon Mac build host

Open the [operating guide](../README.md). See the [running interface](messages-live.png) with two local app sessions and synthetic data. Both production executables contain the current conversation window. The Mac and Windows packages use the same SQLite store, delivery rules and transfer worker. Threads stay separate from the existing Send route and the live clipboard.

## Delivery review

The [delivery loop](../plans/message-delivery/final.md) covered receipts, recovery, file integrity and input priority. The [daily-use loop](../plans/message-use/final.md) covered the window, lost HTTP replies and clipboard consent. Each folder has five versions. Each loop used separate critique, research, failure and final reviews.

- Keep a unique post ID through retries. Commit received posts before replying. Reconcile the transfer journal against the database on startup. Preserve a registered source if the journal disappears.
- Carry cancellation through a disconnected send. Bound terminal retries. Keep storage errors out of Desk control. Never open received files automatically.
- Restore reading position and keyboard focus. Avoid uploading again if the command already committed. Keep one-click Save into Downloads/Glidepair Inbox.
- Withdraw the clipboard grant on lock. Recheck consent and local clipboard versions. Reject private pasteboard types. Unmarked private text remains a risk.

## Observed results

All 14 scoped ICM checks and the workspace check passed. All 78 local links in the checked documents resolved.

| Check | Result |
|---|---|
| Go tests and vet | Race tests passed for all ten packages with tests. Vet passed for Mac arm64 and Windows amd64 without cgo on Windows. |
| History | SQLite rollback and reopen, missing file journal, repeated Send, lost acknowledgement after restart, invalid receipt, offline Forget, mixed versions and cross-thread rejection passed. |
| File gate | Save, decline, offline cancel and bounded recovery passed. Metadata tests covered 999,999,999, 1,000,000,000, 1,000,000,001 bytes and 8 GiB. A size one byte over 8 GiB was rejected. |
| Large file restart | The file worker verified a 2,147,483,649-byte file. Both workers restarted after 1,073,758,208 bytes. Transfer resumed at 1,073,741,824 bytes. |
| Two-way transfers | Two framed sessions over Go net.Pipe each saved 1,073,741,825 bytes simultaneously. Both hashes matched. The test checked no inbox before Save. One quoted post appeared after 4.09 ms. One Stop appeared after 1.06 ms. These are individual in-process observations. |
| Local browser test | Two isolated sessions with real Go handlers and a 5 MiB + 1 byte sample passed thread creation, a clickable link, quote, file picker, Save, saved receipt and narrow navigation. |
| UI regression | Mocked HTTP tests at widths 900 and 390 restored the same scroll position in a 100-post thread. Dropped file and text responses caused no extra upload or duplicate post on retry. JS syntax passed. |
| WebKit | The Mac window passed a loopback smoke test. It loaded the icon and thread, accepted a simulated drop, processed Save with fixture data, hid and reopened, and passed a link to a test observer. |
| Clipboard | Synthetic clipboard adapters exercised two grants, reconnect, earlier copies, newer Windows writes, lock, unlock and revocation. The real user clipboard was untouched. |
| Packaging | Confirmed arm64 Mach-O and x64 PE GUI. Mac ad hoc signature and icon bytes verified. Windows executable contains seven linked icon sizes. Both packages contain the current HTML, CSS, JS and license notices. The Mac embeds the Windows executable hash. |

The transfer test used a generated Recording.mov and Project.zip. The files contained deterministic test data. No user files were sent.

The updated Mac app launched from release. Its local Messages page matched the workspace file. The unauthenticated API returned HTTP 403. The two-hour private download returned HTTP 200 and all 12,423,168 bytes matched the Windows build. This check originated on the Mac.

## SHA-256

| File | SHA-256 |
|---|---|
| Glidepair.exe | `0f3f77b821bd4f966c7d59f77fb12dc439de456cc8f390e87a63863654c51946` |
| Mac executable | `aead3fff415a4b95d89dc1dc81fbd85462c1f2f64dc0053e42832f7af67d4cdb` |

## Still open

Windows 11 launch, tray and paste need a real PC. The physical two-computer Wi-Fi run remains open. Check Windows file locks, the actual network after sleep, the 8 GiB full transfer, clipboard permissions and the pointer, memory and latency targets. No Bluetooth transport is included. The Windows development executable is unsigned.

Use the [delivery tests](../app/parcel_session_test.go) with GLIDEPAIR_LARGE_TEST=1 for the full two-way load. Use the same flag with [the recovery test](../parcels/resume_test.go). Use [the Mac smoke test](../platform/messages_smoke.py) for the native window. Use temporary accounts and disposable text for the physical clipboard check.
