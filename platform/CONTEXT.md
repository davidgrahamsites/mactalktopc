# Native desktop adapters

## Inputs
types.go, ../_shared/native.md, ../app/http.go, ../app/actions.go, ../panel/messages.html and ../packaging/Info.plist

## Process
1. Map physical events and active display bounds.
2. Apply approved input or capture the primary display.
3. Report the unread count without changing the sharing indicator.
4. Open only the authenticated loopback Messages page from the local menu or panel.
5. Keep menu commands and window callbacks on their platform thread.
6. Check the local clipboard version before reading or writing on either platform. For text, read at most one public plain text item. Reject protected markers, unknown formats, files and our own origin marker.
7. Limit text to 8 KiB of UTF-8. Tag received text with local.glidepair.clipboard-origin. Set Windows history and cloud exclusions. Keep Mac writes transient and local to this host.

8. Use ClipboardMedia and SetClipboardMedia for native images and regular local files. Use PNG or local paths at this boundary. Reject cut operations on Windows. Keep private, origin and OS history markers intact.
9. Report protected sessions first. On the Mac, check Accessibility, Input Monitoring and event posting access in the same order as Request. Report retry when the input tap or hooks are inactive.
10. Open a Mac settings pane or reveal the running app in Finder only after a local click. Derive the bundle path from the running executable.
11. Read the Mac address from MenuAddress when the menu opens. Send update-check from either native menu. The app owns the actual update check.
12. Consume source movement before it reaches the desktop. Use Quartz deltas on the Mac and the proposed Windows position minus the current physical position on Windows. Never center the pointer or change system clipping. Hide the Mac cursor once during forwarding. Balance that hide on return or cancellation.
13. Use anchor.go for the Mac crossing point. Read signed motion once. Reposition with CGWarpMouseCursorPosition. Keep focus with the user's app. The observer checks every 12 ms. One mismatched verification may settle. Stop on a second mismatch, a refused warp or a failed read. Windows uses immediate drift detection. Serialize corrections with the verified return move. On the injection worker, post one landing and check the native position twice within 60 ms. Refuse clipped or inaccessible destinations.
14. Reject input on a protected desktop. During recovery, check mouse buttons and modifiers. Check an ordinary key only when the injector reports its failed release. Keep input values out of logs.

## Outputs
Native event loop, display functions, Menu, Indicator, Unread and OpenMessages.
InputStatus returns protected, retry or ready. The Mac can also report accessibility, monitoring or post. This check never prompts or enables control.
SetForwarding follows the outgoing handoff only. InjectVerified confirms one move. InputNeutral and Released report recovery checks. The desk worker owns pending input and retries no clicks.
OpenInputHelp accepts only accessibility, monitoring and reveal on the Mac. Windows returns an unsupported action error.
The Mac keeps a WebKit window. Windows opens an Edge app window when available.
Run messages_smoke.py on the Mac for the temporary loopback window test.
ClipboardVersion, ClipboardText and SetClipboardText only adapt OS calls. The app worker owns permission, pairing and lock checks. Call it outside the input and session locks.

## Human check
Unplug the HDMI monitor and check that its bounds disappear.
Use one mouse to push past the Mac left edge with a different foreground app. Check that only Windows moves. Push past the Windows right edge to return. Repeat with the Windows mouse. Use an independent position observer on both computers. Check for drift while the Mac pointer is hidden.
Press Escape while forwarding. Test lock, a dropped connection and a refused landing. Verify local control returns and no key or mouse button stays down.
Open the Mac menu before and after a network change. Compare the address with the panel. Select Check for updates… on each computer. Confirm the update check starts and both apps stay open.
Check the panel before and after granting each Mac permission. Confirm it still requires Allow control on both desktops. Lock and unlock one desktop. Confirm control stays off until granted again.
Click each settings shortcut. Confirm the matching pane opens with no change to the permission. Check that Finder selects the running Glidepair.app.
Close Messages. Receive a reply. Check the unread count in the tray or menu.
Open Messages again. Try Attach, paste, a file drop and a link. Verify that Stop and Quit still work.
For clipboard checks, use a test account with disposable text. Confirm a copy on either side reaches the other once after both opt in. Check that a newer local copy wins over a delayed write. Confirm file objects stay local until both media grants are on. Use media_smoke.py with a private Mac pasteboard. Check an image in Paint and a file in Explorer on a real PC.
