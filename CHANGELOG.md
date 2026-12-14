# Changelog

## 1.0.1 — 2026-12-15

- Codex: only plugins enabled in ~/.codex/config.toml ([plugins."name@marketplace"]
  enabled = true) are scanned. Cached copies of the same plugin from other
  marketplaces were reported as duplicate / overlapping skills.
- Release archives now contain a binary named whobrokemyai (and
  whobrokemyai.exe), so the README install commands work as written, plus a
  SHA256SUMS file. Releases are built from tags by .github/workflows/release.yml.
- Codex CLI support: --agent codex, or auto-detected when ~/.claude is absent.
- When no agent configuration is found, diagnose now says so instead of
  reporting "Config looks clean".
- bisect --no-color no longer fails with "flag provided but not defined".
- Codex baselines are kept in a separate baseline-codex.json.
- README: removed the npx whobrokemyai install path (not published on npm) and
  documented the release-binary download.

## 1.0.0 — 2026-12-14

- First public release.
- Local Claude Code discoverer (skills, plugins, CLAUDE.md, settings).
- Detectors: duplicate skills, trigger overlap, instruction conflicts, context
  bloat, baseline drift, recent changes.
- Free bisect planner + opt-in live bisection with `--check` / `--auto-disable`.
- Terminal + single-file HTML reports.
- CI on Linux / macOS / Windows, Dockerfile, Pages landing.
