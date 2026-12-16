# Glidepair Messages

[Try the conversation preview](preview.html) with sample data. No files or messages leave the page.

## What the owner does

Open Messages from the Mac menu bar or Windows tray. Choose a named conversation such as **Windows build** or **Screen recordings**. Read both sides of its history. Send text, a clickable link or one file with a caption. Reply to any item, including a file. Keep replies in the same timeline with a jump to the original. Show a timestamp and Mac or Windows on each item. Keep the message and its file together when switching threads.

The owner confirmed a Save button in the thread and first-release support above 1 GB. Other limits and designs below are proposals for one paired M1 Mac and Windows 11 PC on the same LAN.

## Delivery plan

Effort is in engineer-days. These are estimates for the proposed feature. The [file work](../thread-files/final.md) has its own estimate.

### 1. Agree on the message contract · 1 day

Create two example threads, **Windows build** and **Screen recordings**. Use distinct IDs even for duplicate titles. Carry the immutable thread ID, title and creator ID with each post. Freeze the destination when attaching, pasting or replying. Keep a draft and its reply target per thread. Only the first sent post publishes the thread. Leave renaming, group chat, message edits and cloud sync outside this release.

Give each post a pairing generation, author key ID, message ID, optional parent author and message ID, logical counter, displayed time, text and optional attachment ID. Bind every reference to the same generation and thread. Show an unresolved quote until its parent arrives. Never jump into another thread.

**Pass** when both clients can render the same fixtures, including an out-of-order quoted reply and two identically named files, with no reference to the active tab.

### 2. Agree on the paired session · 1–2 days

Keep [Glidepair's approved connection](../../app/session.go). Advertise messaging support as optional fields in the existing state frame. Wait for support on both ends before sending new types. The current [receiver](../../app/transfer.go) disconnects on unknown types. Test the [JSON decoder](https://pkg.go.dev/encoding/json#Unmarshal) with an old peer. Show “Update Glidepair on the other computer” when needed. Preserve Desk, Screens, legacy Send and the Windows download.

On first compatible contact with no prior generation on either computer, persist one random pairing generation proposed by the Mac, echoed and confirmed by the PC. Enable sending only after the generation is durably agreed. Before that, allow local drafts. Resume the same negotiation after an interruption. Thereafter, queue while offline. Forget stops workers and retires the generation. Keep local history separate and read-only. Do not resend old work even if the same machine pairs again. On one-sided Forget or a conflicting previously confirmed generation, pause sync. Archive the former history locally. Retire its pending sends. Require fresh pairing approval on both devices. This differs from an incomplete first handshake, which resumes the recorded proposal.

**Pass** when mixed versions stay connected for existing functions, first-contact interruptions converge, and a new pair gets no earlier messages. Forget on one device while the other is offline. Check for no automatic replay. Keep input and screen sharing off throughout.

### 3. Make delivery durable · 2–3 days

Use one local SQLite database per user, separate from [identity settings](../../state/store.go). Before committing to a [Go driver](https://pkg.go.dev/modernc.org/sqlite), check license, Go compatibility and both [build targets](../../packaging/build.sh), including Windows without cgo. Use a single writer outside the session lock. Never record message contents or paths in logs.

Commit the thread, message, logical time and pending send in [one transaction](https://www.sqlite.org/transactional.html). Only then show **Queued**. Advance logical time on send. On first receipt, set the counter to max(local, incoming) + 1. Order posts by logical time, author ID and message ID using [Lamport’s rule](https://lamport.azurewebsites.net/pubs/time-clocks.pdf). Use timestamps only for display.

Retry the same ID after reconnect or an acknowledgement timeout with capped backoff, following [transaction ID semantics](https://spec.matrix.org/latest/client-server-api/#transaction-identifiers). Require uniqueness on generation, author and message. Acknowledge after committing. Re-acknowledge identical duplicates. Reject changed content under that key. Accept a receipt only from the approved peer for the same generation, thread, author and message ID. Mark **Delivered** and remove the pending send in one write. Delivery of an attachment means the file card arrived. Only the receiver can report **Saved**.

**Pass** when both devices post offline with different clocks, reconnect and show the same ordered history. Drop a receipt on a live connection. Then crash after commit but before acknowledgement. Retry without duplicating a message or clearing read status.

### 4. Build the small window · 3–5 days

Add **Messages** to the [Mac menu](../../platform/menu_darwin.m), [Windows tray](../../platform/tray_windows.go) and panel. Show or focus one compact app window per device. Hide it on close. Keep Stop and Quit available. Start with shared local views hosted in a Mac and Windows window. Verify the [Windows WebView2 runtime](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/distribution) before selecting that host. Keep app navigation local. Preserve the existing browser setup.

Choose **New conversation**, enter a title and send the first post. For duplicate titles, show the creator and a short ID in both the list and the composer. List threads by recent activity. Show unread counts, thread search and the last local draft. Keep a narrow single-thread view with a Back button. Add a tray or menu badge while hidden. Count incoming messages as read locally only after they are visible in a focused thread. Do not switch threads automatically. Restore the last open thread per pair.

Render text literally. Offer Copy and Open for explicit HTTP and HTTPS links. Open on a user click in the external browser. Never fetch link previews automatically. Enter sends. Shift+Enter starts a line. Keep clipboard access tied to a paste gesture.

**Pass** when both systems can create a thread, open a thread from the resident menu, hide it, receive a reply, show a badge and reopen at the right message. Check keyboard access, duplicate titles, narrow windows and long links.

### 5. Integrate file cards · 1–2 days

Use Attach, a native drop or a pasted file reference. A [browser file name](https://developer.mozilla.org/en-US/docs/Web/API/File_API/Using_files_from_web_applications) alone cannot reopen an original path. Show the selected thread and the file before Send. Display progress, Save, Decline, Pause, Resume, Cancel, Retry and Show in folder only where applicable. Save while the sender is offline waits for the sender. Keep every status change on the original card. Give messages and acknowledgements priority between bounded file chunks.

**Pass** when a quoted reply arrives in one thread while a video over 1 GB transfers in another, and neither window needs to stay open. Deliver the reply before the transfer finishes. Check the reverse direction with a project archive over 1 GB. Verify both saved files against their sources.

### 6. Release check · 1–2 days

Split work after the contract is fixed. The message model owns ordering and validation. A store owns transactions. A sync worker owns delivery. A file worker owns streaming. Mac and Windows adapters own native events. The UI renders state and submits intent. Assign one Codex branch to the shared contract and use separate native branches.

Run Go race tests, both vet targets, scoped ICM checks and both native builds. Verify app icons and Windows download integrity. Check sleep, restart, delivery under load, HDMI changes and retention of local history. Disable the messaging capability if mixed-client or input tests fail. Preserve the database and all user files.

**Pass** when both physical machines pass the messaging and [file gates](../thread-files/final.md). Record simulations separately from native observations.
