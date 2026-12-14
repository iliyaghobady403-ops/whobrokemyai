# Design notes (anti-AI-look)

WhoBrokeMyAI is a diagnostic tool. The UI (terminal + HTML report + Pages)
should feel like a lab notebook on a desk, not a SaaS landing page.

## Decisions

- **Palette**: warm paper `#f7f3ee`, ink `#1c1917`, single vermillion accent
  `#9a3412` for high severity / CTAs. Semantic red/amber/green for badges.
  No purple gradients, no aurora, no glass.
- **Type**: Source Serif 4 for the title (memorable), IBM Plex Sans for UI.
  Not Inter-everywhere.
- **Layout**: left-aligned single column / two-column hero with the terminal
  shot as the memorable element. Competitor comparison is a table, not three
  feature cards.
- **Copy**: concrete ("47 skills", "3 conflicts"). No "Unlock", "Elevate",
  "Seamless".
- **Radius**: 6px. Shadows: one quiet layer under the terminal shot only.

Created by @qyyur.
