# WhoBrokeMyAI

> Your AI got dumber. Find out why.

**WhoBrokeMyAI** is a local diagnostic CLI that finds why a coding agent
(Claude Code or Codex CLI) got worse. It scans installed skills,
plugins, CLAUDE.md directives and settings for conflicts and drift, then —
optionally — bisects the install like `git bisect` until it isolates the
smallest reproducible bad combination.

Created by [@qyyur](https://t.me/qyyur).

[Docs site](https://iliyaghobady403-ops.github.io/whobrokemyai/) ·
[Research](./RESEARCH.md) · [Release notes](./RELEASE_NOTES.md)

---

## Why this exists

Developers keep posting "Claude got worse this week". Sometimes the model
changed. Often the install did: a new skill with an overlapping trigger, a
`CLAUDE.md` that contradicts itself, a 2 KB description that burns tokens on
every turn, a settings tweak from last Tuesday.

A 2026 study (*One Skill Too Many*, arXiv:2610.11647) found roughly one in four
co-installed skills overlaps a sibling — and the conflict can drop expected
behavior without failing the main task.

Existing tools inventory skills, evaluate a skill in a lab, or trim context.
None of them start from a failing behavior, search the whole install, and hand
you the minimal culprit. That is the gap.

## Install

### Go

```bash
go install github.com/iliyaghobady403-ops/whobrokemyai/cmd/whobrokemyai@latest
```

### Binary release

Grab the asset for your OS from the
[latest release](https://github.com/iliyaghobady403-ops/whobrokemyai/releases/latest)
and put it on your `PATH`.

### Docker

```bash
docker build -t whobrokemyai .
docker run --rm -v "$HOME/.claude:/home/diag/.claude:ro" \
  -v "$PWD:/work:ro" -w /work whobrokemyai diagnose
```

### Without Go: download the release binary

```bash
# Linux x86_64 (swap in darwin-arm64, darwin-amd64, linux-arm64 or windows-amd64.zip)
curl -sL https://github.com/iliyaghobady403-ops/whobrokemyai/releases/download/v1.0.0/whobrokemyai-1.0.0-linux-amd64.tar.gz | tar xz
sudo install whobrokemyai /usr/local/bin/   # or move it anywhere on your PATH
```

> `npx whobrokemyai` does not work yet: the package is not published on npm.

## Quick start (free, local, no API keys)

```bash
# 1. Scan your install. Auto-detects Claude Code (~/.claude) or, if that is
#    missing, Codex CLI (~/.codex). Force one with --agent claude|codex.
whobrokemyai diagnose
whobrokemyai diagnose --agent codex

# 2. Save a known-good snapshot (do this on a good day)
whobrokemyai baseline save

# 3. Get a free bisect plan for the suspects diagnose found
whobrokemyai bisect

# 4. Optional HTML report
whobrokemyai diagnose --html -o report.html
```

### Sample terminal output

```
WhoBrokeMyAI  v1.0.0  ·  Your AI got dumber. Find out why.
created by @qyyur (https://t.me/qyyur)
────────────────────────────────────────────────────────────────────────
Summary
  Installed skills                 47
  Conflicting / duplicate skills   3
  Conflicting instructions         6
  Unnecessary context              12400 tokens
  High-severity findings           3
```

## What is free vs. opt-in

| Mode | Cost | What it does |
|---|---|---|
| `diagnose` | **Free / local** | Scan skills, plugins, CLAUDE.md, settings. Detect duplicates, trigger overlap, instruction conflicts, context bloat, baseline drift, recent changes. |
| `baseline save/show` | **Free / local** | Snapshot or inspect a known-good install. |
| `bisect` (default) | **Free / local** | Print the probe plan. Touches nothing. |
| `bisect --live --check ./repro.sh` | **Opt-in (tokens)** | Actually toggle skills and run your check script. Your script may call the model. |
| `--auto-disable` | **Opt-in** | During live bisect, rename `SKILL.md` of disabled suspects so Claude Code cannot see them; restore after. |

Live re-tests are **never** the default. No API key is required for the free path.

## Live bisect

Write a small script that exits `0` when the agent behaves correctly and
non-zero when it is still broken. WhoBrokeMyAI sets
`WHOBROKEMYAI_ENABLED` to the comma-separated skill names under test.

```bash
#!/usr/bin/env bash
# scripts/repro.sh — example
set -euo pipefail
# Option A: your script itself respects WHOBROKEMYAI_ENABLED
# Option B: use --auto-disable so SKILL.md files are renamed for you
claude -p "Add a unit test for Foo" --output-format json | \
  jq -e '.result | test("PASS")'
```

```bash
whobrokemyai bisect --live --check ./scripts/repro.sh --auto-disable
```

## Codex CLI support

`whobrokemyai diagnose --agent codex` (or auto-detection when there is no
`~/.claude`) reads:

| What | Where |
|---|---|
| User skills | `~/.codex/skills/*/SKILL.md` |
| Bundled system skills | `~/.codex/skills/.system/*/SKILL.md` |
| Plugin skills | `~/.codex/plugins/cache/<marketplace>/<plugin>/<newest version>/skills/*/SKILL.md` |
| Cross-agent skills | `~/.agents/skills/*/SKILL.md` |
| Project skills | `<repo>/.codex/skills`, `<repo>/.agents/skills` |
| Instructions | `~/.codex/AGENTS.md`, `<repo>/AGENTS.md`, `AGENTS.override.md` |
| Settings | `~/.codex/config.toml` |

Codex baselines are stored separately in `baseline-codex.json`.

## What it reads (Claude Code)

| Path | Role |
|---|---|
| `~/.claude/skills/*/SKILL.md` | User skills |
| `~/.claude/plugins/*/skills/*/SKILL.md` | Plugin skills |
| `<repo>/.claude/skills/*/SKILL.md` | Project skills |
| `~/.claude/CLAUDE.md`, `<repo>/CLAUDE.md`, `CLAUDE.local.md` | Always-loaded memory |
| `settings.json`, `settings.local.json` | Agent settings |
| `~/.config/whobrokemyai/baseline.json` | Your saved known-good snapshot |

Override with `--home` / `--project` (useful in CI and Docker).
Cursor / Codex adapters are sketched for a later release; the analyzer is
agent-agnostic once a discoverer exists.

## vs. the field

See [RESEARCH.md](./RESEARCH.md) for the full competitor write-up. Short version:

- **drskill / skill-doctor / skill-curator / claude-trim** — inventory or hygiene. No fail-seeded bisection.
- **NVIDIA SkillEvaluator / RepoBench** — lab evaluation for skill authors or repo benchmarks. Not "why did *my* daily agent regress".
- **context-mode** — prevents context pollution at runtime. Complementary; WhoBrokeMyAI diagnoses which skill/instruction is the culprit.

WhoBrokeMyAI is the only one that closes:
**failing behavior → search all skills/plugins/instructions/config → minimal bad combo → re-test**.

## Development

```bash
git clone https://github.com/iliyaghobady403-ops/whobrokemyai
cd whobrokemyai
go test ./...
go build -o whobrokemyai ./cmd/whobrokemyai
```

## License

MIT. See [LICENSE](./LICENSE) and [NOTICE](./NOTICE).

Created by [@qyyur](https://t.me/qyyur).
