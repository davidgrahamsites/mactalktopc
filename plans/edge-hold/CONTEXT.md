# Edge switching correction

## Inputs
Use ../../DECISIONS.md, ../pointer-handoff/final.md, ../../desk/control.go and ../../platform/pointer.go.

## Process
Trace the relative motion and the physical cursor separately. Check each change against the same two directions and the extra push at the edge.

## Outputs
Use final.md for the current plan, v1.md to v4.md for earlier versions and ../../evidence/edge-hold.md for review and results.

## Human check
Open a normal Mac app. Push through the Mac left edge. Turn back in the middle of Windows. Confirm only Windows responds until the deliberate rightward push at its right edge.
