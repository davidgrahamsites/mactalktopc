# Native adapter contract

Use platform/types.go for the event and display shapes. Supply a single native adapter per target. Install the menu callback before running the input loop on its locked OS thread.

- Report signed desktop bounds in native units. Keep the primary display first. Exclude mirrored duplicates. Include the scale percentage.
- Pass physical events to the desk only. Ignore injected input. Never log input. Stop if the hook fails.
- Use USB HID positions for common keys. Use left, right and middle button numbers 1, 2 and 3. Send signed wheel notches.
- Honor local permission and lock state. Accept a primary display capture request only during an explicit share.
- Open the local panel, local Messages window or inbox. Hand a web link to the browser only on a user click. Expose Open, Messages, Stop and Quit on both systems.
- Keep two-way clipboard consent in the app. Check versions at the native boundary. Mark Glidepair writes and ignore them on read.

- Pass images as PNG and files as absolute local paths between each native adapter and its local worker. Never send a source path across the network. Check the clipboard sequence at read and write. Reject protected and origin-tagged content.

For Edge switching call SetForwarding on source ownership changes. Confirm landings with InjectVerified on the destination worker. Keep hook callbacks brief. On the Mac keep one crossing point. Check it on motion and during a hold. Never send the corrective move over the link. Stop if the position cannot be held. Leave the foreground application unchanged. Check InputNeutral and Released for each unresolved release before clearing Recovery.
