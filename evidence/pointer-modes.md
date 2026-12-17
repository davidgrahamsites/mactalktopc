# Cursor routing checks · 17 December 2026

## Scope

Use these results to plan an update. The installed build remains 0.5.0. No native hooks, permissions or release packages changed. No test input was sent to the PC. The local probe used synthetic events. No user events or screen images were recorded.

## Observed on the Mac

The connected Desk panel said to exit on the right. Both sides had allowed control. The owner wants Windows to the left. Selecting **Swap sides** once in Desk saved the new layout. The panel stayed linked and returned to **Allow control**. [The layout handler](../app/actions.go) calls Stop. [The peer state handler](../app/session.go) also stops control on a changed layout. Each owner must allow control again. No test of physical pointer travel followed.

## Reproduction on 0.5.0

Source at 42c027f. Used temporary Go test overlays with fake injectors and Node 24 with a mock canvas and fetch. All input was synthetic. Each expected failure below is a proposed requirement. A failing probe does not establish what happened on an unseen screen.

| Probe | Result | Meaning |
|---|---|---|
| Mac 1312 × 848 at 200%, Windows 2560 × 1600 at 150%. Move to Mac x=0, y=424 with dx=−1. Repeat for each layout. | Mac on left ignored the motion. Windows on left sent one move to (2557, 800). | The saved side determines the route. |
| Then dx=−400 and +402 using the same Mac mouse. | Only the PC moved to (2157, 800). The Mac received one return at (2, 424). Both routers became local. | The normal route passed twice. The probes measure requested OS events. Physical movement remains unverified. |
| Re-enter. Move right by one unit. | Both runs returned early. The PC target would be x=2558. The last column is 2559. | The first reverse step currently bypasses the edge test. Replace the old single-step expectation only if adopting strict boundary return. |
| Enable the Screens viewer. Move a primary pointer with no buttons to the center of the canvas. | One point request at (5000, 5000). The same hover with control off sent zero. A separate receiving desk probe applied a valid button-free point at (1279, 799). | There is a concrete route for both pointers to move over a shared preview. It does not establish that the user was in Screens. |
| Hold delivery after entry. Press the primary button. | Two outbound packets were ready before the receiving desk processed entry. A changed grant rejected stale entry. | Grant checking exists. No per-crossing acceptance gate exists. |
| Stack a second display above the primary at the same x origin. | Only the primary won the equal-edge tie. | Label the chosen edge. Do not imply all exposed edges are active. |

Run the existing control tests with `go test -count=1 ./desk ./app`. To reproduce the additional cases use [the fixture helper](../desk/control_test.go), the event sequences above and [the viewer](../panel/viewer.js) with a mock endpoint. The temporary assertions were never added to the shipped test suite.

## Native limits

- [The Mac event tap](../platform/input_darwin.m) filters injected events and consumes selected physical events. It has no explicit sender cursor hide or parking lifecycle. The local CoreGraphics SDK documents counted [hide](https://developer.apple.com/documentation/coregraphics/cgdisplayhidecursor%28_%3A%29) and show calls in CGDirectDisplay.h and a [position change without an event](https://developer.apple.com/documentation/coregraphics/cgwarpmousecursorposition%28_%3A%29) in CGRemoteOperation.h. A foreground-only disconnect operation is a poor fit for a menu app. Test drift and restoration before selecting any technique.
- [The Windows hook](../platform/hooks_windows.go) suppresses consumed input and posts a center move. Test that pending move after cancellation. Microsoft documents [silent hook loss after timeout](https://learn.microsoft.com/en-us/windows/win32/winmsg/lowlevelmouseproc) and [integrity limits on SendInput](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput). Keep callbacks short. Respect protected windows. Never elevate.
- [Pointer Events](https://www.w3.org/TR/pointerevents3/#the-pointermove-event) includes movement with no button pressed. Check the gate in the browser, [local API](../app/http.go) and [receiver](../app/session.go). A hidden button alone changes no routing rules.

## Round 1 review

The fresh spot-check added a receiver gate, delayed acceptance and selected segments. Three independent reviewers then agreed on separating preview and edge input, checking old requests and replacing early reversal. Retain the current map, pairing checks and reset. Reuse tests and show who has control. Keep Stop separate from the Local only choice. Include native cursor measurement early and make estimates provisional. Resolve pending state by allowing ordinary local actions to cancel a request and requiring a completed destination landing for remote input. The recommendation for held canvas drags conflicts with single motion. Exclude them unless native exclusivity is proven. Keep a bounded failure timeout but no intentional delay at the edge. No new transport or map editor.

## Alien Method comparison

This is a small qualitative exercise. Use the ordinary 0.5.0 behavior as a control. The question is which smallest change delivers one moving pointer and a predictable return. First reject a duplicate action, an unintended switch, trapped input, a broken local seam, or dependence on new privileges. Next compare correctness, time to visible movement, effort and reversibility. Retain only on a matched pass. Revise a correct but slow option once within budget. Stop unsafe trials. Defer unmeasured outcomes. Familiarity has no vote over safety.

### Mechanisms

Sources marked 0.5.0 use the release tag. Native references are linked above.

| ID | Operation and source | Expected benefit | Assumptions and limits | Status |
|---|---|---|---|---|
| A | Choose the outer display and map the height fraction, [desk/map.go](../desk/map.go) 0.5.0 | Preserve screen position | Signed bounds and one selected edge per side. A tied secondary edge cannot switch. | Exists |
| B | Offset landing two units and treat any first reversal as leave, [desk/control.go](../desk/control.go) 0.5.0 | Quick return | A tiny reversal can leave early. | Exists |
| C | Use the same outward boundary check for every return, [crossing](../desk/map.go) 0.5.0 | Avoid early leave | Requires a reliable position and direction. Virtual and actual locations can differ. | Existing test for ordinary movement. Proposed on first reversal. |
| D | Consume physical motion at the source and ignore tagged injected motion, [Mac](../platform/input_darwin.m) and [Windows](../platform/hooks_windows.go) 0.5.0 | Avoid feedback | Requires permission and a healthy hook. The OS cursor may move independently. | Exists |
| E | Hold a fixed source position using a no-event position correction, Apple CoreGraphics CGRemoteOperation.h | Remove drift if the tap alone fails | Warp only on verified drift within a live switch. It may change subsequent deltas. A Windows equivalent needs separate evidence. | Proposed for Mac |
| F | Balance one successful hide with exactly one show, Apple CoreGraphics CGDirectDisplay.h | Reduce confusion from a parked pointer | A hidden pointer can still move. Requires every exit to restore visibility. | Proposed follow-up |
| G | Drop a stale generation and release held inputs, [desk/injector.go](../desk/injector.go) 0.5.0 | Reject queued input after exit | Reset cannot undo an event already injected. Queue entry proves no movement. | Exists. Extend to each crossing. |

The catalogue covers layout, early reversal, co-motion, lost ownership and false visual success. The preview path is a separate mandatory fix. Excluded mechanisms include broadcasting actions, an always-on lock, post-hoc correction of clicks, foreground-only mouse disconnection and simulating a second cursor. None meets the safety and menu app constraints.


### Candidate cards frozen before selection

Give each option the same concise description and the same fixtures inside its pair. Each pair shares a two-hour experiment budget after test setup. Each combined option changes just one factor against its conventional control. The reset rule G applies to every case.

| Card | Operation and hypothesis | Expected gain | Prerequisite and failure | Effort and decisive observation |
|---|---|---|---|---|
| K | Consume source events plus a bounded position correction on drift, D+E | Correct visible or invisible source drift | A passing OS position read and safe warp. Warp may affect deltas. | Medium. Compare source drift and remote travel with M. |
| P | Land two units inside and leave at the actual outward edge, A+C | Eliminate the early reversal | Stable bounds. A clamped desktop or a bad map can miss a return. | Small. One unit must stay. Two must return. |
| M | Consume the local event, D | Use the cheapest available suppression | Active hook. Native cursor may still move. | Small. Check the source while the remote cursor travels. |
| T | Existing two-unit inset and immediate reverse leave, A+B | Fast retreat | Correct active map. Small jitter may cause early release. | Small. A one-unit reversal must not switch. |

Conventional controls are M and T. Combined alternatives are K and P. Keep the matched input and reporting budget. Compare all four pairings in simulation. Unusualness and familiarity describe only this small source set. Neither proves that a proposal works.

### Shortlist

Prioritize strict return P over T. The one-unit case already rejects T for the requested behavior. Keep M as the first native choice. It is present and cheapest. Test K only in isolation if evidence shows it could prevent drift. Correction after a visible jump already fails. Treat correction as a hypothesis. Never hide a moving cursor to pass. F can improve clarity only after the position checks pass. G stays mandatory. All selected mechanisms are familiar within the small catalogue. None establishes a universal improvement.

Use an independent [Mac position sampler](https://developer.apple.com/documentation/appkit/nsevent/mouselocation) and [mouse-move capable test windows](https://developer.apple.com/documentation/appkit/nswindow/acceptsmousemovedevents). Compare unrounded positions in a single screen coordinate convention. Use [GetPhysicalCursorPos](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getphysicalcursorpos) on the PC and [verify thread DPI awareness](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getthreaddpiawarenesscontext). The code requests per-monitor v2 in platform/desktop_windows.go. Verify the result, including signed desktop origins. [SendInput](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-sendinput) reports insertion. Independently confirm visible landing. Stop on short writes or read failure. Do not change privileges. Apple describes [position changes that generate no events](https://developer.apple.com/library/archive/documentation/GraphicsImaging/Conceptual/QuartzDisplayServicesConceptual/Articles/MouseCursor.html). A quiet source application alone cannot prove a motionless cursor.

## Round 2 review

The first external review added the four combinations, tied and partial edges, matched counts, deadlines, hardware checks and losses. Two research checks separated actual cursor position from application effects and linked the platform APIs. The pre-mortem added correlated trials with independent observers, a second speed and scale, exact edge selection and paired releases. A late click cannot be replayed into a new destination. A screen or event trace alone is insufficient.

The final experiment review added phase boundaries, a single physical mouse for both legs, offset HDMI trials on hardware, 20 distinct paired traces and explicit labels for options that never ran. Use the nearest valid position on the chosen destination segment. Never switch at a local seam. Test a separate Windows-source run. Require effective DPI awareness, ordinary unlocked desktops, a real change from the known initial location and bounded readback outside the OS hook. A failed measurement is inconclusive. A wrong movement fails.

## Combined checks

The spot-check found discarded release errors in desk/injector.go, unconditional locked-desktop rejection in platform/inject_windows.go and a delayed center move governed only by held state in platform/hooks_windows.go. A calculated coordinate cannot prove a return. Microsoft documents [cursor clipping](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-clipcursor) and [checking the rectangle](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getclipcursor). Respect other apps’ confinement. Verify the reached point after dispatch. [Windows may combine motion events](https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-mouseinput). Compare path checkpoints and target effects instead of raw event counts.

The existing Go suite passed with the race detector. Its tests expect early reversal. This explains the difference from the proposed regression tests. Chromium and WebKit checked the file-only preview at desktop and narrow widths. The test covered the two-step reversal, proportional height, local blocking, Esc mid-transition, a deliberate one-shot click, no hover sends, drag refusal and reduced motion. No live peer was driven.

## Combined review

Three fresh reviewers converged on real edge readback, old-peer refusal, one cleanup path and an explicit click instead of hover. Front-load native suppression. Keep the existing map, Swap sides, Allow control, injector and transport. Remove centering rather than retaining an asynchronous jump. Track held input before arming. Report a refused release and prevent further remote control until neutral state is verified. Separate conditional estimates from measured results. Keep the single hardware trip as a smoke test and then run the matched set. No proposals were rejected outright in this round. The proposed 250 ms limit bounds a pending transition. It is not an intentional activation delay or an established performance figure.
