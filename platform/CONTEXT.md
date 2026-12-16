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

## Outputs
Native event loop, display functions, Menu, Indicator, Unread and OpenMessages.
The Mac keeps a WebKit window. Windows opens an Edge app window when available.
Run messages_smoke.py on the Mac for the temporary loopback window test.
ClipboardVersion, ClipboardText and SetClipboardText only adapt OS calls. The app worker owns permission, pairing and lock checks. Call it outside the input and session locks.

## Human check
Unplug the HDMI monitor and check that its bounds disappear.
Close Messages. Receive a reply. Check the unread count in the tray or menu.
Open Messages again. Try Attach, paste, a file drop and a link. Verify that Stop and Quit still work.
For clipboard checks, use a test account with disposable text. Confirm a copy on either side reaches the other once after both opt in. Check that a newer local copy wins over a delayed write. Confirm file objects stay local until both media grants are on. Use media_smoke.py with a private Mac pasteboard. Check an image in Paint and a file in Explorer on a real PC.
