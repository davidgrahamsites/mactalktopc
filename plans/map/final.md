Map different resolutions and HDMI displays for the M1 Mac and Windows 11. Compare pixel matching and percentage matching on the outermost edges. Simulate display changes. Stop on a wrong display.

Compare the outer right Mac edge with the outer left PC edge and allow swapping sides. Check negative origins and different scales. Target ≤1 destination unit of error, p95 echo <50 ms. Test rapid round trips during HDMI changes.

## Mechanisms and matched options

Reject a local seam or a wrong display first. Compare landing error and time under the same fixtures and two-hour cap. No operating system test has run.

- A. [Quartz](https://developer.apple.com/documentation/coregraphics/cgdisplaybounds%28_%3A%29) and [Windows](https://learn.microsoft.com/en-us/windows/win32/api/winuser/ns-winuser-monitorinfo) supply signed display bounds. [Per-monitor DPI](https://learn.microsoft.com/en-us/windows/win32/hidpi/high-dpi-desktop-application-development-on-windows) matters on Windows. Need native enumeration.
- B. [Mouse Ether](https://www.microsoft.com/en-us/research/publication/mouse-ether-accelerating-the-acquisition-of-targets-across-multi-monitor-displays/) accounts for display differences. Use only its coordinate correction idea. Physical dimensions remain unknown.
- Conventional A. Match local units from the top. Needs only bounds. Cheap but clips on smaller screens. Count clipped landings.
- Combined A+B. Use the same bounds and transform the fraction on the chosen outer edge into destination units. Round once. Cheap but uneven physical heights can shift the perceived point. Count landing error against the intended fraction.

Choose proportional mapping. Defer physical calibration. It would need actual display placement. Roll back to local control when uncertain.

1. Allow 30 min to choose the furthest edge. Prefer primary then stable ID on ties. Confirm seams are excluded.
2. Allow 1 h for fixtures. Check fractions from 0 through 1 using height minus one. Include staggered and mirrored displays.
3. Allow 30 min for hot-plug tests. Drop old events. Re-enumerate before a new grant. Accept only zero wrong displays.

Revoke immediately on a changed layout. Reject events from prior layouts. Measure p95 edge to first visible motion separately from echo.
