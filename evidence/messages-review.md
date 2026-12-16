# Glidepair Messages review · 16 December 2026

## Scope

The [decision record](../DECISIONS.md) calls for bidirectional text, links and files in named conversations between a paired M1 Mac and Windows 11 PC. Save starts the transfer. Videos and project archives above 1 GB must work in the first release.

The [Messages plan](../plans/conversations/final.md) and [file plan](../plans/thread-files/final.md) are proposals. An 8 GiB first limit, one attachment per post, a local SQLite store and a compact resident window are design choices. The installed app and packages are unchanged. The current Send route retains its 32 MiB limit.

## Design review

Each planning folder contains the draft, external critique revision, research revision, failure review revision and final plan. Research links appear with the decisions. Both plans went through a fresh final review.

- Duplicate thread titles and a lost delivery receipt could misdirect or repeat a reply. Carry the thread identity with each post. Match the complete receipt. Test offline Forget on either device.
- A receiver waiting to verify 4 MiB before returning 256 KiB of flow credit could stall. Return credit on writes. Confirm the recovery point separately after verification and sync. Send the same bytes that passed the source check.
- Cancel can race the final save. Give one worker the publication decision. Test both outcomes. Use the same file-only speed baseline for fixed and adaptive pacing.

The Alien Method comparison separates recovery from responsiveness. Compare restart with verified checkpoints. Then compare fixed with delay-based pacing if needed. The test cases, budgets, failure rules and rollback are in the file plan. Neither experiment has run.

## Preview check

Open the [sample window](../plans/conversations/preview.html) or view the [desktop capture](messages-preview.png). The preview runs in memory. Reset preview or reload to start again. Attach uses a sample file. The preview does not read local files, open websites or connect to a peer.

Playwright passed in Chromium on the Mac at 1110 × 825 and 390 × 765. It checked the embedded icon, Save, thread changes, a saved draft, an offline quoted reply, queued state, a jump to the original, reconnect, Pause, Resume, Cancel, a new thread, a sample attachment, reset, narrow navigation and simulated completion. The test observed no page errors or HTTP requests. Both layouts were checked visually.

## Workspace checks

The existing Go tests passed in all seven packages with tests. These cover current Glidepair behavior. The local link check found all 76 targets across 17 documents. The ICM checker reported clean for the workspace, plans, conversations, thread-files and evidence.

## Hardware checks still open

Use disposable test data on both machines. Prove that Save precedes file content on the network and on the receiving disk. Interrupt a transfer. Check recovery, the final hash and the existing destination. Send a reply in another thread during the transfer. Check pointer response. Repeat in the reverse direction. Record the timing, delivery and integrity results separately from the preview.
