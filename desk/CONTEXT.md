# Desk control

## Inputs
Use ../platform/types.go for physical input and signed display bounds. Use ../app/pointer.go for the paired session, both grants, mode checks, the timeout clock and native callbacks. Use ../DECISIONS.md for the current ownership rule. The source stays held through reversals on entry and return.

## Process
1. Select the outermost display on each side. Resolve ties by primary status and stable ID. Map height using both endpoints. Land two native units inside the edge.
2. Track physical presses even while disarmed. Use push.go to require a firm outward push after contact with no held input. Count only the part beyond the outer edge when returning. Clear the count on reversal or a local action. Start one pending request. Bind each packet to the session grants, layout, origin, increasing handoff ID and sequence.
3. Verify the destination landing before acknowledging. During entry, retain bounded signed movement inside the destination desktop. Apply the final displacement once on acceptance. Ignore the source position. Check the selected outer edge after clamping each move. Hold the source through reversals, the verified last pixel and the verified source inset.
4. Consume clicks, keys and scrolling during transition checks. Discard matching repeats and releases. Never replay these actions. A held key or button blocks a fresh transition. Esc and Stop remain immediate exits.
5. Verify the destination boundary after previous releases. Reset its injection queue. Verify the source inset before returning both ends to local input. The app stops on a failed operation or a 250 ms transition timeout.
6. Run native work on the serial injector. Reject canceled work. Release held keys and buttons on reset. Report any unresolved releases to the app. Reject legacy viewer points. Target maps a single normalized location for the separate Screens approval flow.

## Outputs
Control emits ordered packets and sends only approved actions to the injector. The session serializes physical input, packet handling and verification callbacks. Home restores the local owner. Stop clears the local grant. Recovery and further consent belong to the app.

## Human check
Use one mouse. Move across a local HDMI seam. Check it stays local. With Windows on the left, cross the outer Mac left edge. Move to the far side of Windows. Reverse slowly. Check that the Mac stays fixed even after moving farther than the Mac screen width. Touch the Windows right edge. Check that Windows still owns the pointer. Push farther right to return. Repeat with one fast diagonal move. Check that only the Mac pointer moves. Repeat with the other mouse. Interrupt a crossing with Esc. Check that no old motion or held button remains.
