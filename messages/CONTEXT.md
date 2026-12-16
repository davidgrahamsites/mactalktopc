# Conversations

## Inputs
Use ../plans/conversations/final.md, ../app/messages.go, ../parcels/CONTEXT.md and ../history/CONTEXT.md.

## Process
1. Accept posts only within the confirmed generation. Validate immutable thread and reply references.
2. Save posts and receipts before acknowledging. Retry missing receipts on the paired transport.
3. Pass authorized attachment actions to the file worker. Prepare files in private storage from local chunks.

## Outputs
A local snapshot for the window, queued posts and bounded peer frames.

## Human check
Drop a connection during a reply. Reconnect and check for one copy in the original thread.
