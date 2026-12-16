# Switch without a bounce

Reject wrong or trapped input. Prefer the fastest reliable return. Use the same travel budget and paths. No live desk evidence yet.

## Source mechanisms

- A. [Synergy settings](https://support.symless.com/hc/en-us/articles/51545644314769-Miscellaneous-settings-in-Synergy-3-switching-delays-meta-key-port-and-UAC) allow zero delay or dwell. Dwell trades speed for deliberate intent.
- B. [Input Leap](https://github.com/input-leap/input-leap/blob/master/src/lib/server/Server.cpp#L653-L706) offsets the arrival point. An inset needs space on the destination. Both options need the native hooks.

## Matched options

- Conventional A. Cross at once. Simple and fast. Arrival at the boundary risks bounce. Count unrequested returns.
- Combined A+B. Land two units inside. Same small implementation budget. Small extra travel may cost a reversal. Count missed returns.

## Decision

Prefer the small inset and outward motion. Avoid a timer. Both mechanisms are established. Reject a mandatory second tap for normal switching.

## Test

Compare a button, direct crossing and spatial re-entry guard. Switch mouse and keyboard together. Replay 100 identical trips both ways across exposed side edges at mixed scales. Include corners, rapid reversals, held input and dropped links. Count false entries and missed returns. Target edge to peer echo p95 <50 ms. Keep a local escape.

1. Allow 1 h to construct fixtures. Confirm two whole destination coordinate units of inset after rounding.
2. Allow 2 h per variant. Count one entry per crossing. Require an immediate outward reversal to work. Stop on one missed return.
3. Allow 1 h to drop the link in each direction. Check host-side release of every injected key and button plus local pointer recovery. Revert to manual control on failure.

Count only physical movements. Test a one-unit outward reversal at the edge. Ignore synthetic arrivals. Reject one false entry or missed return.
