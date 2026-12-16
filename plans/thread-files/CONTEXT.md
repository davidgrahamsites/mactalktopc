# Files in conversations

## Inputs
Use ../../DECISIONS.md, ../../_shared/method.md, ../../exchange/offers.go, ../../app/transfer.go and ../../link/peer.go.

## Process
1. Compare sending and resuming files within one message.
2. Separate source mechanisms from proposed combinations.
3. Define a bounded comparison that protects interactive input.

## Outputs
Keep v1.md, v2.md, v3.md, v4.md and final.md as editable proposals.

## Human check
Trace a file interrupted halfway through a transfer. Confirm the thread keeps one attachment with the correct status and destination.
