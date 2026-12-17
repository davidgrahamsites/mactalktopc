# Single-desktop input safety · Final plan

1. Bind one request to the share, direction, two approval numbers, host frame and point. Reserve both approvals on the first attempt. Reject an older mode or share. Allow two seconds for a result.
2. Check the latest captured frame, local input and the landing on the destination worker. Refuse on change. Release after any attempted press, even on disconnect. Keep input off after a failed release until the system reports that specific key or button is up.
3. Confirm only after the destination accepts both input operations. A confirmed input does not prove what the destination application did. Refuse when no press was attempted. Mark uncertain delivery unconfirmed. Never retry. Keep one reply in memory for duplicates until the next result or disconnect.
4. Test both directions using simulated input. Duplicate requests during and after landing. Change the image during verification. Lose the reply. Require zero extra presses and no change to newer approvals. On failure, stop control. Keep pairing intact.

Budget one implementation pass and one repeat of the affected tests. See [check results](../../evidence/pointer-release.md).
