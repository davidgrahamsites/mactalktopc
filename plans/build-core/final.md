Build the Go LAN session and native input for one M1 Mac and Windows 11 pair. Test discovery, consent, one input owner, release and reconnect. Check simulated peers and native builds.

Use mutual TLS with a visible check, private LAN only. Route pointer, wheel, buttons and common key positions both ways. Check permissions, elevation refusal, release on disconnect, delay and reconnect.

Use [Go's TLS exporter](https://pkg.go.dev/crypto/tls#ConnectionState.ExportKeyingMaterial) with both public key hashes in fixed client/server order. [RFC 8446 E.1](https://www.rfc-editor.org/rfc/rfc8446.html#appendix-E.1) explains why the client identity must be bound. Compare a long code before saving pins. Block changes. Handle [Windows hook timeout](https://learn.microsoft.com/windows/win32/winmsg/lowlevelmouseproc) by keeping network work outside callbacks. Restore local input on failure.

1. Allow 1 day for discovery and pairing. Test matching and changed peers.
2. Allow 2 days for native events. Filter synthetic input. Resolve simultaneous requests at the Mac. Verify no loops.
3. Allow 1 day to force a stalled peer. Check heartbeat expiry and local release independently of TCP. Record reconnect time. Require a new control grant.

Reserve local Escape. Drop prior grants and release all injected keys and buttons on exit.
