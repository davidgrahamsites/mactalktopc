# Save files in a conversation

## Decision and test rules

Follow the [Messages plan](../conversations/final.md) for thread identity and delivery. Choose how to recover a file and keep the desk responsive. A card with Save and support above 1 GB are fixed. Change only one transfer rule in each comparison. Use matched data and time per candidate. Stop on file content sent to the peer before Save, a wrong thread, corruption, a duplicate published file or damage to an existing file. Then compare recovery, control latency, effort and reversibility. Keep the simpler method on a tie. Treat a missed effort cap as inconclusive. These are proposed tests. No performance results are available.

## Evidence and mechanisms

| ID | Mechanism and source | Value, assumptions and missing work |
|---|---|---|
| A | [Glidepair offers](../../app/transfer.go) send metadata and wait for consent. | Reuse consent. Replace the single, in-memory offer and the [32 MiB buffer](../../app/http.go). |
| B | [BagIt §2.1.3](https://www.rfc-editor.org/rfc/rfc8493.html#section-2.1.3) binds files to checksums. [Syncthing](https://docs.syncthing.net/users/syncing.html) checks individual blocks. | Build a local manifest of the selected version. This costs a read pass. No automatic sync or whole-folder access. |
| C | [tus 1.0](https://tus.io/protocols/resumable-upload) confirms byte offsets and rejects mismatches. | Keep an acknowledged durable prefix. This requires a new journal. A byte count alone does not prove content. |
| D | [Glidepair writer](../../link/peer.go) schedules urgent data before queued bulk data. [TCP](https://www.rfc-editor.org/rfc/rfc9293.html#section-2.2) delivers bytes in order. | Priority helps before writing. Already transmitted bytes can still block replies. |
| E | [RFC 8289 §3](https://www.rfc-editor.org/rfc/rfc8289.html#section-3) measures time spent in a queue. | Adapt the delay signal to slow bulk admission. It misses network congestion. No input is dropped. |

## Candidate pairs

Use the same catalogue and constraints on both sides of each row. Each entry gives the hypothesis, dependency, failure and decisive measure. Cap the implementation of each variant at four hours after the shared fixtures exist.

| Test | Conventional | Recombined |
|---|---|---|
| Recover | A+B. Verify the completed file and restart from zero after a break. Little persistent state. A late break repeats every byte. Measure resent bytes. | A+B+C. Save a verified offset with the version. Reuse the prefix after checking it. Needs atomic state. Bad offsets or costly rechecks can erase the benefit. Measure the same bytes and recovery time. |
| Responsiveness | D. Use fixed pacing and priority. Little code. Slow links may still queue data. Measure input delay and file speed. | D+E. Slow bulk writes during sustained queue delay. Needs timestamps. Constant interaction could starve the file. Measure the same delay and speed. |

The sources directly support offsets and checksums. Combining them is familiar in file synchronization. Use that combination as the first candidate for large archives. Queue delay is a less direct analogy. Test it only if fixed pacing misses the desk budget. Reject automatic downloads because they violate Save. Reject whole-file buffering because memory would grow with file size. Keep the old Send route separate.

## Implementation sequence

Estimate six to nine engineer-days beyond the Messages window, shared store and pairing. Validate the native file path first. Keep the legacy 32 MiB Send route unchanged.

### 1. Freeze the selected version · 1–2 days

Offer one file per message, up to a proposed 8 GiB. Use a queue of eight live offers per direction and stream one at a time each way. Support [Mac selection](https://developer.apple.com/documentation/appkit/nsopenpanel), [Windows selection](https://learn.microsoft.com/en-us/windows/win32/shell/common-file-dialog), a local drop and pasted file references. Bind the target before invoking native UI.

Keep a local read-only reference. Do not copy entire files to a second sender folder. Show Preparing locally. Hash the file and its 4 MiB blocks in one bounded local pass. Reject changes during preparation. Save the source reference and file identity locally with size, SHA-256 and the block manifest. Reopen and verify the original after a restart. If permission or identity is lost, ask for the same file. Match the full digest before resuming. Changed content needs a new offer.

**Pass** when an unchanged source survives a window close and a process restart. Verify handling of a revoked permission and a changed file with unchanged length. Never delete or modify the original.

### 2. Offer and consent · 1 day

Send only a safe basename, length, digest and immutable IDs for the file. Bind the card to pairing generation, thread, author, message and attachment. Never include a path or thumbnail. Save records local consent and reserves a destination under Downloads/Glidepair Inbox. If the sender is offline, show Waiting for sender. Decline ends the offer. Accept only a matching Save request on the approved session. Recheck free space, filename rules, destination volume and writability before streaming.

**Pass** with zero file bytes on the wire or receiver disk before Save. Test delayed Save, decline, thread changes, identical names, repeated clicks and obsolete requests after Forget.

### 3. Stream and recover · 2–3 days

Use 64-bit offsets. Replace [whole-file reads](../../app/http.go) and the [in-memory append](../../app/transfer.go) in this new path. Start with 16 KiB data slices within the 65,535-byte encoded limit. Send block index, exact byte range and expected block hash after Save. Read one block into a bounded buffer. Verify it against the manifest. Send slices from that same buffer. Stop on a mismatch. Verify each received block. Reject unexpected offsets, wrong version and overrun. Store a private, same-volume partial. [Sync the file](https://pkg.go.dev/os#File.Sync) before committing the consecutive offset and verified prefix digest. Only then confirm the checkpoint.

On transfer interruption, retain the same card. Restore the last good checkpoint after checking the original, receiver prefix and persisted consent. Trim only uncommitted bytes. Pause on disk full. Never append to an invalid prefix. Cancel before publication invalidates consent. Remove only that transfer's private partial. Keep the message visible.

Keep disk and hash work outside the socket reader and session lock. Use bounded outstanding bytes set by the receiver, initially 256 KiB per direction. Return flow credit as slices reach the partial file. Advance the durable offset only after verification, file sync and journal commit. Test a full 4 MiB block with 256 KiB of outstanding credit. Prioritize pointer, key and heartbeat traffic, then chat, then file chunks. The existing fixed 2 ms sleep per 16 KiB limits throughput to about 7.8 MiB/s. Keep it only as a legacy reference. Compare a fixed credit window with an adaptive window without a per-chunk sleep in either arm. For the adaptive test, halve the window if the shortest local queue delay over 100 ms exceeds 4 ms. Use a minimum of 16 KiB. Add 16 KiB per healthy interval up to 256 KiB. Keep the window steady when no samples arrive. Watch both local queue delay and end-to-end replies. TCP can block new urgent bytes behind old bytes. If both pacing variants fail, stop the release and isolate bulk traffic behind a separately authenticated channel before testing again.

**Pass** when a 2 GiB + 1 byte archive resumes from the last verified offset and the 8 GiB boundary works without a full-memory copy. Set a proposed 64 MiB extra process-memory budget per active direction. Test double sends, peer sleep, app restarts, stale chunks and loss of space.

### 4. Publish once · 1–2 days

Verify the final size and SHA-256 from disk. Flush. Journal the exact destination before publication. Use the [existing no-overwrite approach](../../exchange/offers.go) with a same-volume hard link on a tested [Mac volume](https://developer.apple.com/library/archive/documentation/System/Conceptual/ManPages_iPhoneOS/man2/link.2.html) or [Windows NTFS](https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-createhardlinkw). Add a number only after a confirmed collision. Treat unsupported volumes as a recoverable error.

Serialize Cancel and publication for each attachment. If Cancel wins, block publication. If the link already exists and belongs to this transfer, preserve the saved file and finish recovery. If interrupted during publication, verify that the proposed name still refers to the partial using [file identity](https://pkg.go.dev/os#SameFile). If ambiguous, including a file moved before recovery, stop in Check destination and request a user decision. Do not publish twice automatically. Commit Saved and the final receipt before releasing the temporary name. Reissue that receipt after a lost reply. Offer Show in folder. Never launch the received file.

**Pass** when crashes just before and after publication leave at most one completed file, preserve existing files, and show a truthful card state. Race Cancel against both sides of link creation.

### 5. Matched checks · 1 day plus optional experiments

Use identical synthetic fixtures and hardware. Run the same role order both ways and alternate which variant runs first. Record the OS, media, network, load, bytes, timing and memory. No user projects are required.

- **Recovery.** Hold scheduling fixed across both variants. Disconnect at 10%, 50% and 90% of a 2 GiB + 1 byte file. Repeat three times per direction. Replay the same Save and consent. Require no extra clicks if the approved original remains accessible. At 90% require at least 80% less resent data versus restarting and a faster median recovery through final verification. Reject one bad digest. If recovery misses the efficiency targets, retain the simple restart fallback and mark resume unproven.
- **Control.** Hold recovery fixed. Compare idle and both admission rules during an 8 GiB transfer. Use 100 physical crossings and 100 message receipts per role. Measure edge-to-visible-motion p95 with a single high-speed camera clock or equivalent test equipment. Measure reply latency on the originating computer. Target below 50 ms and 250 ms respectively. Measure reference goodput with a file-only transfer in each direction. Require both latency targets and at least 80% of that direction’s reference goodput for either variant. Keep fixed pacing if it passes. Record outcomes and overhead. No hidden queue growth or starvation.

Allow four hours per variant beyond shared infrastructure. Return to legacy Send by disabling the new capability. Preserve history, user files and paused jobs. These protocols have not run.
