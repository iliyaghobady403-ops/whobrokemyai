# Security

WhoBrokeMyAI is a **read-only** diagnostic by default. It does not send your
code or config to any network service.

- `diagnose`, `baseline`, and dry-run `bisect` only read local files.
- `bisect --live --auto-disable` temporarily renames `SKILL.md` files and
  restores them afterwards. Interruptions mid-run leave
  `*.SKILL.md.whobrokemyai.bak` files you can rename back by hand.
- Your `--check` script is your responsibility; if it calls a model, it will
  use whatever credentials that tool already has.

Report vulnerabilities privately to the maintainer via Telegram:
[@qyyur](https://t.me/qyyur).
