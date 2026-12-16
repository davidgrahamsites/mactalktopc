# Glidepair development build checks

## Builds

- Mac arm64. The app launched. Its local HTTP panel served the correct page and the exact expected PNG. An unauthenticated state request returned HTTP 403. The process listened on loopback 49173 and TCP 49172. Its ad hoc signature passed codesign verification. The bundle resource matches the generated ICNS.
- Windows 11 x64. Cross-built a PE32+ GUI application on the Mac. All seven icon images from 16 through 256 pixels matched their group references. No Windows desktop was available.
- The native Mac menu inspection timed out. No pairing, screen sharing or input grants were made against real computers during verification.

## Tests

- Go tests with the race detector passed in app, desk, exchange, link, platform and state. Go vet passed for macOS arm64 and Windows amd64. The root ICM check and module checks were clean.
- Desk tests included 400 simulated round trips, both layouts, both directions, rapid reversal, overshoot, signed origins, unequal display scale, monitor removal, stale grants, held input and simultaneous requests.
- In-memory peer tests covered wrong and correct pairing codes, both approvals, automatic trusted reconnect without control, a 1 MiB file with ordered mouse input, reverse text and Forget. TLS tests covered channel codes and changed keys. A one-byte JSON framing failure was fixed. Empty frames are rejected.
- File tests covered partial writes, repeat IDs, duplicate names and rejected paths. A sample Git bundle went to a review branch in a second temporary clone. The receiving working tree stayed unchanged.
- Chromium used simulated state for [setup](setup.png), [the connected desk](desk.png), narrow pairing, four tabs and Stop. The screenshots are examples. The IP address, labels and displayed timing are fixtures.

## In-memory TLS echo timing

The Go test used 100 round trips per row on one Mac. The loaded cases kept a 16 KiB bulk producer running. Values below are from the non-race run.

| Simulated source | Load | p95 | p99 |
|---|---|---:|---:|
| Mac | Idle | 19.542 µs | 27.417 µs |
| Mac | Bulk | 189.917 µs | 305.500 µs |
| Windows | Idle | 16.208 µs | 24.542 µs |
| Windows | Bulk | 183.709 µs | 255.083 µs |

These figures exclude Wi-Fi, native input and display refresh. The physical 50 ms target remains unmeasured. The adaptive pacing experiment is a proposal. The build uses bounded queues with priority for input, small bulk writes and a fixed pause.

## Open hardware checks

Run the [two-computer checks](../HANDOFF.md) before relying on this build for daily work. Verify Windows launch, tray actions, the Mac menu, real permissions, both physical input directions, HDMI changes, sleep, capture, file transfer and actual Skydive operation. The build has no independent security audit. Neither app has a publisher distribution signature.

## Local Windows download • 2026-12-15

The updated Mac app started with a two-hour Windows download. The download listener bound to the active private interface on port 8787. The local browser panel stayed on 127.0.0.1. A GET from the Mac through the LAN address returned all 8,188,928 bytes. The download matched release/Glidepair.exe byte for byte. The named route had the same SHA-256. A HEAD request returned the expected attachment name. The LAN listener returned 404 for /state. The panel rejected unauthenticated state access with 403.

The download tests cover off-subnet rejection, the Host check, unsupported methods, traversal, a wrong file digest and stale timer behavior. Node tests covered the Mac link controls. Go race tests and vet checks passed. Windows hardware and passage through the actual Wi-Fi network from a second device remain untested.

## SHA-256

- Windows executable — `3fa76b83643dcf82c84a18e239931bfc1cabac5cd6a19cb5f2f52b0dc01f6c0f`
- Mac executable — `4d0e2e06632b776026fe00dd8539c0a95d68125df72f81588cdbf10aceed1116`
