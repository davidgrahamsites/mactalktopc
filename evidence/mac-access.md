# Mac input access repair · 0.4.1

## What failed

The Mac was linked to the PC and both switches were enabled. Secure Input was off. The live panel still requested access. The macOS privacy log rejected the Accessibility code requirement for the current app. The previous ad hoc build and installed code had different hashes. The control checks stopped before the screen edge logic.

See [Apple’s code signing requirements](https://developer.apple.com/documentation/technotes/tn3127-inside-code-signing-requirements) for the effect of ad hoc signatures on privacy approvals.

## What changed

- Installed the Apple Development signed Mac build at the same App Opener Hub path. Checked the bundle ID, signature and icon. Kept the existing Windows executable and checked its SHA-256 against the published record.
- With the owner’s approval, cleared only the existing Mac Accessibility and Input Monitoring decisions for Glidepair. The OS and app still require the owner’s approvals.
- Opened the repaired Mac app. Verified the new local panel and an established Windows connection. Verified that the new Accessibility step and the actual switch agreed.
- Rebuilt with the prior certificate selected from the installed bundle. Checked the second signature against the installed designated requirement. The test build was discarded.

## Regression checks

The Mac Go race suite passed. Vet passed on Mac and Windows x64. The panel simulation checked both setting destinations, missing permissions, Finder help, secure pause, input retry, dual control grants, Windows fallback and both edge directions at four widths. The Mac-only package check verified all seven Windows icon sizes.

## Human check

Turn on the requested Mac permissions. Choose Allow control on both computers. With Mac on the left, release all keys and buttons. Move through the middle of the Mac’s right edge. Return through the PC’s left edge. Press Escape to stop. Verify each actual desktop before marking pointer travel complete.
