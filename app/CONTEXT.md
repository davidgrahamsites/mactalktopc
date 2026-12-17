# Application coordination

## Inputs
../panel/index.html, ../desk/CONTEXT.md, ../download/CONTEXT.md, ../messages/CONTEXT.md and ../platform/CONTEXT.md

## Process
1. Bind transport state to desk and transfer services.
2. Expose a local authenticated panel.
3. Start and stop the Windows download on requests from the Mac panel.
4. Agree on a pairing generation. Route chat work outside the input loop. Serve authenticated message and staging requests.
5. Gate two-way clipboard forwarding on both grants, both compatible clients and unlocked sessions. Keep polling and writes outside the input loop. Drop old copies and echoes.

6. Share the same order counter across text, images and files. Require two additional media grants. Let clipboard_media.go call the [clipmedia worker](../clipmedia/CONTEXT.md) outside the session lock. Check the active pair, grants, order and clipboard version before publication.
7. Route the Windows field through link.MacAddress. Show network errors next to the field.

8. Report InputStatus only to the authenticated local panel. Check platform readiness, both grants and displays before routing input. Handle input-help through the platform allowlist outside the session lock.

9. Expose update status and controls only in authenticated local requests and native menus. Release the panel and LAN ports on Quit before the updater starts a replacement.

10. Keep the mode and approvals in pointer.go. Set the firm push distance in New. Report Origin for both sides of a pending or returning trip. Clear grants on a failed hold. Reject a stale arm value. Require compatible peers. Stop input on layout changes, permission loss or expired transitions. Recheck failed releases away from the session lock.
11. Let target.go authorize one click on a fresh captured primary display. Bind the reply to the same request and both grants. Mark lost replies unconfirmed. Keep hover and drag local.

## Outputs
Session owner and HTTP handlers

## Human check
Check all three modes. Stop the session and check that queued input has no effect. Forget the PC. Check for no old messages after pairing again. Copy a sample in each direction. Check that disabling either clipboard stops both directions. Cancel a file selection during transfer. Check that a newly copied item survives.
