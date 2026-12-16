# Conversation files

## Inputs
Use [the file plan](../plans/thread-files/final.md), [safe names](../exchange/offers.go) and [peer frame limits](../link/peer.go). The owner supplies a separate private directory for each approved pairing generation. It supplies one immutable message ID and a staged source with a 4 MiB SHA-256 manifest for each outgoing offer.

## Process
1. Record an offer and its direction. Bind every frame to the approved generation and message ID through the session owner.
2. Let the receiver request bounded data only after Save. Check each block and journal durable progress. Recover the same job after a disconnect.
3. Verify the full file on disk. Publish it once. Return a receipt and release only managed temporary data.
4. Let the session owner call RetryReceipts on its timer. Rotate up to eight outstanding journal writes or receipts per call. Record withdrawn posts through AddCanceled even at the eight-offer limit.

## Outputs
Manager owns the file protocol and returns Status to the conversation owner. Keep per-transfer journals in the generation directory. Keep private partials on the destination volume. Place only verified files under the requested inbox names.

## Human check
Send a video over 1 GB. Check that no partial exists before Save. Disconnect halfway through. Reconnect and compare both SHA-256 values. Send the same name again and check that the first file remains unchanged.
