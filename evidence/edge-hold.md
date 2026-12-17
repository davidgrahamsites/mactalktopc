# Edge hold verification · 0.6.1

## Report and correction

The owner reported that both cursors moved on reversal in 0.6.0. Hiding a cursor did not guarantee a fixed position. The previous session could also cancel on an ordinary reversal while a move was awaiting confirmation. The tests reproduced the transition errors. The exact sequence on the owner's computers was not recorded.

The [current plan](../plans/edge-hold/final.md) uses a deliberate push at each edge. The first touch keeps control on the current desktop. The source counts six outward movement units in 180 ms. Remote travel up to the final pixel does not count. The number measures motion rather than force. The Windows hook estimates native movement from a proposed position, so feel can differ by mouse. When starting with a Windows mouse already clamped at an edge, step inward and approach the edge again.

## Review

The independent check called out drift, stale confirmations and stuck input. All three reviewers agreed to save the crossing point, route relative motion, check the active trip and release input once. Their recommendations were compatible. We used the existing sequence and handoff identity. We also tested movement past the far edge, interrupted held buttons, late replies and both layouts. During implementation the owner requested a deliberate push on both legs. That replaces release on mere contact.

The Mac adapter uses [Quartz positioning](https://developer.apple.com/documentation/coregraphics/cgwarpmousecursorposition%28_%3A%29) to restore one crossing point without emitting a second movement event. It does not bring Glidepair forward or disconnect the mouse. The observer tolerates one transient correction mismatch. A failed read, rejected correction or two consecutive failed position checks restores local input. A correction cannot overwrite the verified return landing.

## Automated checks

- Before the fix, targeted tests exposed early release during entry and return, a transition press, a press at timeout, a diagonal corner and a multi-display overshoot. The additional pressure tests failed on contact alone. All passed after the changes.
- In both layouts the long reversal stayed remote through the width of the Mac display. With Windows left, x = 2559 alone and five additional units left the Mac held. A full push started the verified return. A receiver reply for a different transfer cannot release this one.
- The Mac event callback processed 2,200 leftward and 2,100 rightward samples through a fake positioning adapter. It preserved the signed total and suppressed every movement while held. This test posted no desktop input. Observer tests covered transient drift, permanent drift, a failed correction and a correction concurrent with return.
- Chromium and WebKit passed the panel fixture for eight combinations of layout, mouse source and panel viewpoint. Both builds passed vet. The Go race suite, JavaScript syntax checks and Windows amd64 compilation passed.

## Physical check

Use the same physical mouse with an ordinary Mac app in front. Make a firm push through the Mac left edge. Move to the far side of Windows and then reverse. Watch the Mac cursor. It should stay fixed until the rightward push through the Windows right edge. Check the reverse trip, clipped pointers, a held button, Esc, lock, HDMI changes and loss of the link. The real pair, Windows installation and background pointer motion still need hands-on verification.
