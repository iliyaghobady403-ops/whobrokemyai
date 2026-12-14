# Competitor research — WhoBrokeMyAI

Researched 2026-12-14. Goal: beat every tool in this space by owning the
**failing-behavior → minimal reproducible culprit → quantified fix** loop that
nobody else closes end-to-end.

## Market signal

- Reddit threads (Dec 2026) with 100–230 upvotes asking why Claude / Codex
  "got worse this week".
- Academic paper *One Skill Too Many* (arXiv:2610.11647, Oct 2026): ~1 in 4
  co-installed skills overlaps a sibling; conflicts can drop expected behavior
  without failing the primary task. Study scale: 20,947 repos, 6,368 trials,
  169,294 tool calls, 542 agent-hours.
- `context-mode` hit #1 on GitHub Trending with tens of thousands of stars by
  solving a neighboring pain (context window pollution). The audience is primed.

## Competitor matrix

| Project | What it does | Stars (approx / public page) | Approach | Gap WhoBrokeMyAI fills |
|---|---|---|---|---|
| **dbreunig/drskill** ("Dr. Skill") | Manage an agent's skill loadout; keep context clean; detect some conflicts | Low / early | Inventory + hygiene for installed skills | Stops at inventory. No failing-task seed, no automatic search across *all* skills/plugins/instructions/config, no bisection to a minimal bad combo, no before/after re-test. |
| **NVIDIA/SkillEvaluator** | Multi-tier skill/plugin evaluation: quality gates, security scan, harness checks, semantic overlap, synthetic datasets, live agent eval, CI templates | Low / new | Lab-style evaluation framework for skill authors | Built for authors shipping a skill, not for a developer whose daily agent just got worse. No "start from my broken behavior and find the culprit in *my* install". Heavy; not a one-command local diagnose. |
| **RepoBench** (felipcsousa / A5omics) | Benchmark an agent against a personal repository | Modest | Task suite → success metrics | Measures *how well* an agent does on your repo. Does not explain *why* it regressed, and does not search skill/config space. |
| **Self-Optimize / cctune / claude-kaizen / usage-advisor** | Analyze Claude Code usage and suggest settings tweaks | Low | Heuristics on settings / spend | Settings advice only. No skill-conflict graph, no instruction contradiction detection, no bisect, no baseline drift. |
| **mksglu/context-mode** | MCP server that keeps tool output out of the context window (sandbox + SQLite FTS5); claimed ~99% fewer bytes in context | Trending / very high | Prevention: stop context pollution at the source | Complementary, not competing. It prevents bloat; it does not diagnose *which skill or instruction* broke behavior. WhoBrokeMyAI cites context-mode as a sibling tool. |
| **MindiveLabs/skill-doctor** | Claude Code *skill* that diagnoses other skills (conflicts, quality) | ~5 | Meta-skill invoked inside the agent | Runs inside the same compromised context it is trying to diagnose. No offline bisect, no baseline, no HTML report, no CI binary. |
| **Luxuzhou/skill-monitor-plugin** | Skill health dashboard: security, token cost, budget, hooks | ~11 | Observability plugin | Dashboard ≠ root-cause. No search/bisect from a failing task. |
| **d0d012/claude-trim** | Audit which skills eat the context budget; flag conflicts | ~10 | Token-budget auditor (Go) | Closest neighbor on bloat. Still no fail-seeded bisection, no instruction polarity conflicts, no config-drift baseline, no quantified re-test. |
| **lexielin99-code/skill-curator** | Meta-skill: list / diagnose / tune installed skills | ~10 | In-agent curator | Same class as skill-doctor: helpful checklist, not a deterministic search. |

## The gap (one sentence)

> Nobody starts from a *failing or degraded behavior*, automatically searches
> across **all** skills + plugins + instructions + settings, isolates the
> **smallest reproducible bad combination** (git-bisect style), and then
> **re-tests** to show the fix's impact.

## How WhoBrokeMyAI is designed to win

1. **Fail-seeded.** `diagnose` is free/local; `bisect --live --check ./repro.sh`
   starts from a check the user already knows is red.
2. **Full surface.** Skills (user / project / plugin), CLAUDE.md directives
   (polarity-aware), settings.json, and a saved baseline for drift.
3. **Bisection.** Binary partition + single-elimination fallback → minimal bad
   set. Dry-run plan is the default (free); live toggling is opt-in.
4. **Quantified.** Live mode can report before/after success rates when the
   check script supports repeated trials.
5. **Local-first.** Default path never calls a model. Token spend is a conscious
   flag, not a surprise.
6. **Ship shape.** Go single binary, tests, CI on Linux/macOS/Windows, Docker,
   HTML report, Pages landing, `npx whobrokemyai diagnose` wrapper.

## Non-goals (v1)

- Replacing model eval harnesses (that's SkillEvaluator / RepoBench).
- Preventing context pollution at runtime (that's context-mode).
- Auto-rewriting the user's skills.

## Sources

- https://github.com/dbreunig/drskill
- https://github.com/NVIDIA/SkillEvaluator
- https://github.com/mksglu/context-mode
- https://github.com/MindiveLabs/skill-doctor
- https://github.com/Luxuzhou/skill-monitor-plugin
- https://github.com/d0d012/claude-trim
- https://arxiv.org/html/2610.11647v2
- https://code.claude.com/docs/en/settings
- https://code.claude.com/docs/en/skills
