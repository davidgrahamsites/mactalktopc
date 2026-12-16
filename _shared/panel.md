# Local panel contract

Load panel/index.html and panel/messages.html from the local process. Serve only embedded assets. Keep all credentials out of URLs after initial launch. Verify the local Host, Origin and per-run X-Edge token. Use app/http.go and app/actions.go and app/messages_http.go as the interface definitions.

Show both machine roles, display layout, control state and task labels. Use clear controls with visible names. Give the user a visible way to stop. Treat all device and task text as untrusted. Keep the panel usable without Skydive. A task label describes the user's intent. It does not query Codex.

Use the second clipboard switch for images and files. Show progress and send the displayed transfer ID on cancel. Show only this PC’s address list and the manual connection result in the Windows setup form.
