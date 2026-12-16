# Local message store

## Inputs
Read records from ../messages/model.go. Use the active generation directory under the signed-in user's Glidepair data.

## Process
Commit local outbox and received records before returning. Read the records on restart. Keep this history separate from identity keys.

## Outputs
One durable conversation store per pairing generation.

## Human check
Restart offline. Check that a queued message still appears once with the correct title.
