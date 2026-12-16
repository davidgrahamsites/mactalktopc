Improve Glidepair after the M1 Mac and Windows 11 builds. Test the first pairing, monitor changes and Skydive panel. Keep Stop available even when the browser closes. Verify icons, local startup and working handoff instructions.

Require codes to match, one crossing per event each way, local seams preserved and no unintended action after wake or display change. Check Stop after closing the panel. Test a synthetic screen with Playwright. Require no UI errors. Check Skydive only if available.

The wake handler in app/http.go supports a second launch. Add Open, Stop and Quit to the native Mac menu in platform/input_darwin.m. Check the Escape path when a viewer holds a button. Keep explicit permission on each computer.

1. Allow 1 h for menu bar and tray controls. Check Open, Stop and Quit with the panel closed.
2. Allow 30 min to check synthetic layouts, sleep, HDMI, input release and Escape. Reject stale geometry.
3. Allow 30 min for browser checks. Separate simulated results from live desktop and Skydive results. Rebuild and verify actual icon resources.

Use one crossing per physical approach. Rearm after leaving the edge. Ignore synthetic input. Wire Open, Stop and Quit to the Windows 11 tray. Label Skydive untested until a real session runs.
