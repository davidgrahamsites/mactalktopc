# Temporary clipboard transfers

## Inputs
Use ../app/clipboard.go for grants and clipboard order. Use ../exchange/offers.go for file name rules and ../link/peer.go for transport. The caller provides a private cache root, one paired writer and one serial worker per session. The sending desktop supplies its own local paths.

## Process
1. Check one PNG up to 64 MiB and 40 million pixels or up to 32 local regular files totaling 8 GiB. Offer names and sizes. Keep source paths local.
2. On acceptance, request one 256 KiB window at a time. Stream 16 KiB frames. Verify offsets, SHA-256 and final size for each item. Check PNG headers, chunk checksums and termination. The desktop adapter decodes the image.
3. Close all staged files before handing them to the app. Publish only while the grant and clipboard version are current. Call Finish(true) after publication to send a receipt. Call Finish(false) on publication failure. Reset cancels an unfinished transfer.
4. Call Sweep(root, keepID, now) at launch and while idle. Pass the ID of the selected received files when known. Retain that ID and at most three other entries younger than one hour, measured from the last cache record. A private .glidepair-cache-v1 file tracks file identity and completion inside each ID folder. Skip unmarked directories, substituted files, links and completed files with changed size or modification time. Never recurse.

## Outputs
Transfer owns one active job. The app receives one verified PNG in memory or a list of staged paths under root/<32 hex digits>/<file name>. The app schedules cleanup. Only the local cache contains ownership records. Messages and its history remain separate.

## Human check
Copy two files including an empty file. Wait for readiness. Paste into a new folder on the other desktop. Compare both checksums. Repeat in reverse. Interrupt a copy and confirm no partial clipboard item appears. Confirm a selected copy still pastes after an idle cleanup.
