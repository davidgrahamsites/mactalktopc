# Keep pointer input moving

Reject lost keys first. Compare tail delay, then useful file throughput. Use the same fixtures and cap for both options. These are hypotheses.

## Source mechanisms

- A. [TCP §2.2](https://www.rfc-editor.org/rfc/rfc9293.html#section-2.2) delivers in order. Short writes limit bytes ahead but cannot preempt network queues.
- B. [RFC 8289 §3](https://www.rfc-editor.org/rfc/rfc8289.html#section-3) measures time in a queue. Application wait can reveal local backlog only. Neither adapter exists yet.

## Matched options

- Conventional A. Cap chunks at 16 KiB with a 4 MiB/s pacer. Small change. A slow receiver can still stall. Measure p99.
- Combined A+B. Reduce bulk admission while input waits. Needs timestamps. May starve files. Same implementation budget. Check goodput.

## Decision

Start with bounded chunks and priority. Measure before adapting. Treat separate TLS streams as a later option if blocking remains. A queue timer is an analogy to active queue management. No claim of novelty.

## Test

Use a single clock from enqueue to echo. Replay 125 Hz input for 3 × 60 s each way, idle and with synthetic 4 MiB/s upload or download, on Wi-Fi and Ethernet. Compare fixed and adaptive pacing. Bound queued writes. Target p95 <30 ms, p99 <60 ms and ≥80% baseline throughput. Check sequence gaps, key releases and Stop.

1. Budget 1 h to instrument timing at the producer, socket and receiver. Log counters only. Confirm an idle echo follows injection.
2. Budget 2 h per variant. Limit pending chunks. Give bulk a minimum share. Check echo delay as well as local backlog. Compare goodput against the fixed cap. Stop on any mismatch.
3. Budget 2 h for repetitions. Check visible motion separately. Keep fixed pacing on ties. If both fail, compare an isolated data socket. Revert by disabling the experiment.

In the experimental arm allow one unacknowledged 16 KiB chunk. Pause bulk admission while input waits. Resume on an empty input queue. Reject starvation against the goodput gate.
