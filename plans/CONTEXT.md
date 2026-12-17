# Plan library

## Inputs
Use [decisions](../DECISIONS.md) and the [method](../_shared/method.md).

## Process
1. Read the current plan for the selected question.
2. Compare it with [build evidence](../evidence/checks.md). Earlier versions are history.

## Outputs
Each folder contains four editable plan versions and one final plan.

| Round | Final plan | Question |
|---|---|---|
| 1 | [Connection](connection/final.md) | How do both devices identify each other? |
| 2 | [Remote screen](remote-screen/final.md) | Who controls viewing and input? |
| 3 | [Desk](desk-switch/final.md) | How does control move at the edge? |
| 4 | [Exchange](exchange/final.md) | How do files and tasks cross? |
| 5 | [Traffic](traffic/final.md) | How does bulk data affect input? |
| 6 | [Switch intent](switch-intent/final.md) | What avoids instant bounce? |
| 7 | [Display map](map/final.md) | Where should the pointer land? |
| 8 | [Skydive](skydive/final.md) | Which voice targets are clear? |
| 9 | [Core build](build-core/final.md) | How will the adapters interact? |
| 10 | [App build](build-app/final.md) | How will both packages work? |
| 11 | [Reliability](improve-core/final.md) | Which transport checks did the build need? |
| 12 | [Daily use](improve-app/final.md) | How can the owner always reach Stop? |
| 13 | [Conversations](conversations/final.md) | How do messages, links and replies stay in the right thread? |
| 14 | [Files in conversations](thread-files/final.md) | How do files over 1 GB arrive after Save while the pointer stays responsive? |
| 15 | [Delivery improvements](message-delivery/final.md) | How does the build recover pending messages and files? |
| 16 | [Daily improvements](message-use/final.md) | How do thread changes and clipboard grants behave? |
| 17 | [Pointer modes](pointer-modes/final.md) | Which desktop receives input? |
| 18 | [Pointer experiments](pointer-experiments/final.md) | How should we test cursor ownership and edge return? |
| 19 | [Combined pointer plan](pointer-handoff/final.md) | What must pass before a build? |

See [the Messages build record](../evidence/messages-build.md) for rounds 13–16. Try the [interactive preview](conversations/preview.html) with sample data. See the [review record](../evidence/messages-review.md) for tested behavior and open checks.

## Human check
Trace a disconnected HDMI display from the display map to the corresponding check in the evidence.
For Messages, trace a file from the selected thread to the Save action and the recovery check.

For 0.6.0 use [input safety](pointer-reliability/final.md) and [release verification](pointer-delivery/final.md). The three previous pointer plans are the design record.

For 0.6.1 use [the exclusive edge hold](edge-hold/final.md). It replaces the earlier rules for simple edge contact and reversal during handoff.
