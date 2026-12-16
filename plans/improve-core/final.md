Improve Glidepair after the M1 Mac and Windows 11 builds. Verify TLS identity and two-sided permission. Check keyboard release, stale input and speed under a file load. Fix the failed cases, rebuild and repeat tests.

Capture the failing one-byte frame baseline. Add an automated two-peer run in memory with 1 MiB of dummy data. Check ordering, permissions, Stop, disconnect and pairing. Test both roles. Compare idle and loaded round trips on one clock. Keep p95 <50 ms for the physical LAN test after wake.

The length check in link/peer.go excluded valid single-byte values in link/secure_test.go. Reject zero-length frames. Preserve the size ceiling. Add an in-memory transport test with key releases and stale grant rejection.

1. Allow 30 min to run framing tests with zero, one and over-limit payloads. Accept one byte only among these cases.
2. Allow 1 h for a two-peer check. Start input after a nonempty chunk arrives. Check ordering, file equality and reverse text delivery.
3. Allow 30 min to force disconnect and wake. Confirm held input clears and previous grants cannot work. Record missing physical coverage.

Run 100 round trips per role both idle and with a producer active through the last reply. Report p95 for each. Require <50 ms in each physical test. Keep in-memory results separate from LAN timing.
