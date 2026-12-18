Create a custom Home Screen widget called "Stato Metro" for the user's phone. It shows the real-time status of the Milan metro lines (M1-M5) from the ATM Milano info dashboard, as a private Claude artifact.

PLATFORM
- First find out the device: iPhone or iPad, or Android. If it isn't clear from the chat, tool list, preferences or memory, ask one short question: "iPhone/iPad or Android?"
- iPhone or iPad: use the iphone-widget-builder skill. Android: use the android-widget-builder skill. Load it before anything else, and follow its rules for sizes, files, checker, review and publishing.
- Everything below is the platform-neutral spec. Map it to the closest sizes and features the chosen builder offers. Where a platform lacks something (for example Lock Screen widgets on Android, or the iPad extra-wide size), skip that part and don't invent a substitute.

DATA
- GET https://<your-dashboard-host>/api/v1/status (no key). It returns a JSON array, one item per line:
  [{"line":"M1","text":"Regolare","status":"Regolare"}, ... up to M5]
- "Regolare" means the line runs normally. Any other status text means a problem.
- If the host is unreachable from your workspace, use this sample as the test reply: all five lines M1-M5 with text and status "Regolare".
- Fail on a bad HTTP status or an unexpected shape, so the last good data stays on screen. Keep at most 5 lines.

BEHAVIOR
- Refresh every 30 minutes. The OS decides the real timing, so expect roughly 15 to 60 minutes.
- A round orange refresh button (arrow-clockwise icon, at least 32x32) re-fetches on tap. It sits in the band or header, and is left out of the smallest size.
- Tapping the widget opens https://<your-dashboard-host>/ in the browser. In the smallest size the whole widget is the link. In larger sizes the title, the stat tile and the line rows are links. The refresh button is NOT inside a link.
- If the last good load is older than 2x the refresh interval, show a relative-time hint ("x min ago").
- State: lines, last-load time, and a tick counter that goes up on each refresh and drives the animations.

LOOK (copy the ATM Milano Info dashboard's visual language, with no logo or brand marks)
- Navy ground #0F172A, cards #1E293B, white ink, gray text #FFFFFFB3.
- Orange header band, a gradient from #F28C28 to #E8730C with dark ink #1A1207. It is about 64pt/dp tall, single line, "Metro Milano" at 17 semibold, refresh button at the right. Used in the large sizes.
- Stat tile: a rounded rectangle with a 3-4 wide vertical green edge (#4ADE80) at the left, a big "5/5" in green (count of regular lines / total lines) and the label "Linee metro regolari". If any line is not regular, the edge and number turn amber #FBBF24, the count drops, and a warning icon replaces the check.
- Line badges: rounded squares (radius about 8), bold text with enough contrast.
  M1 #D71920, M2 #4A7A12, M3 #F5A300, M4 #3366CC, M5 #9B7BE0.
- Each line row: badge, then a long colored dashed line (dash about 6 on / 4 off, round caps, the line's color), then a status pill: green dot plus "Regolare" in green. A problem line gets an amber warning icon plus its status text.
- Typography: the standard system font, with a size scale of 13/15/17/20/28/34 (48 for the big number in the tallest size). Contrast: dark ink on bright fields, white only on deep fields.
- Words are in Italian, because the data is Italian. Keep them short.

LAYOUT PER SIZE (use each platform's nearest sizes)
- Small (about 160x160): green edge, "5/5" at 34, "Linee metro regolari" at 13, and five colored rounded squares in a row, each with a check-circle icon. The whole widget is the link.
- Medium / wide (about 340x160): at left the tile (edge, "5/5", "Linee regolari"). At right a title "Metropolitana" with the refresh button, then five columns, each with a badge, a short dashed line and a check/warning mark.
- Large (about 340x360): orange band, then the tile (5/5 beside the label), then a card with five rows (badge, dashed line, "Regolare" pill), row height about 38, and a spacer at the bottom.
- Extra large, if the platform has it (about 340x550): the same, with the label above a 48pt "5/5" and taller rows (about 68).
- Tablet extra-wide, if the platform has it (iPad, about 740x360): same structure as large, with long dashed lines.
- Lock Screen, only where the platform supports it (iOS):
  - circular: a gauge of 5/5 with the label "Metro"
  - rectangular: "Metro", then "Tutto regolare", then a progress bar
  - inline: "Metro: tutto regolare" (use the real count if there are problems)

ANIMATIONS
Widgets cannot loop, so animations only play when the widget refreshes or on a tap:
- the count animates as a number change
- check and warning icons bounce on refresh
- rows re-insert with a fade and a staggered delay per row
- the refresh tap increments the tick, then re-fetches
Do not promise a pulsing "live" dot, because it is impossible.

CONSTRAINTS
- Declare only the host <your-dashboard-host>. Use no location and no settings.
- Every size must pass the builder's checker. A contrast or "controls take too much of small" warning is acceptable in the smallest size, because the whole widget is a link by request.
- Review the checker's sheets for each size before publishing, then create or update the artifact.
- If you build both platforms, make two separate artifacts, one per platform. Don't try to put both in one.
