# Local control panel

## Inputs
Use ../_shared/panel.md, ../app/http.go, ../app/actions.go and ../app/session.go.
Follow ../plans/conversations/final.md and ../plans/thread-files/final.md for Messages.

## Process
1. Show the two machine states.
2. Submit explicit local choices.
3. Show the Windows download link only on the Mac when the Windows package is available. Reuse the same controls in setup and Details.
4. Open the Messages window from either panel. Keep credentials in api.js.
5. Group posts by thread ID. Keep drafts separate. Hand files to the local process only on Send. Require Save on the other computer.
6. Show the Mac ↔ Windows clipboard switch on Desk after pairing. Read both saved choices and two-way support from /state. Submit only this computer's choice to /action. Keep clipboard content out of Messages.

7. Show separate image and file permission, transfer progress and cancellation. Never display clipboard contents. Show the PC prefix length and an inline message for a different subnet.

8. Distinguish the network link from input control. Show the missing Mac permission, an explicit settings button, Finder help, protected input and retry states. Wait for both control grants before showing the test edge.
9. Keep the Mac IP visible in Desk, Screens, Send, Details and Messages. Prefer the active download host if it still appears in Addr. Show other private addresses separately. Copy only the address the user chose.
10. Read Update from /state on each computer. Show the installed version, automatic setting, download progress, errors and ready state. Send update-check, update-auto and update-install through api.js. The app decides whether to install on quit.

## Outputs
Use input-guide.js for permission steps. Use index.html, app.js, diagram.js, viewer.js and style.css for the desk.
Use updates.js and updates.css for the shared header. Messages refreshes /state separately because conversation revisions do not track updates or network changes.
Use messages.html and messages.css for the conversation layout. Use message-threads.js for draft state and message-view.js for display. Use messages.js for interaction. Route both windows through api.js. Include the bundled dependency licenses in notices.txt.

## Human check
Start the link on the Mac. Check that Copy link copies the displayed address without a panel token. Select Stop link. Check that the address disappears and the separate Stop control still works.

Copy the Mac IP from a connected Desk and Messages. Check the same address at phone width. If several addresses appear, check that each copy button selects only its own address.

Check for updates on both computers. Turn automatic updates off and on. With a pending update, check the quit confirmation. Select Cancel. Check that Install & Restart stays available.

Open Messages. Draft a reply. Switch conversations and return. Check the text, quote and file point to the original conversation. Send a file and a caption. Check that Save appears on the other computer.

Enable the Mac ↔ Windows clipboard on one device. Confirm the panel still asks for the other device. Enable both. Copy harmless text on the Mac. Paste on Windows. Copy a test link on Windows. Paste on the Mac. Restart both apps. Confirm the same pair keeps both choices. Turn off the upper switch and check new copies stay local in both directions. Test a media transfer with both switches on. Check Cancel transfer. Paste a full download URL into the PC field.
