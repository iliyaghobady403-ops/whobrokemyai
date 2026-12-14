# Contributing

Thanks for helping. WhoBrokeMyAI is created by [@qyyur](https://t.me/qyyur).

1. Fork under your account, open a PR against `main`.
2. `go test ./...` must stay green on Linux, macOS and Windows.
3. Keep the default path **local and free**. Anything that calls a model must
   sit behind an explicit opt-in flag.
4. No purple-gradient / emoji-slop UI. The HTML report follows the anti-AI-look
   rules in the repo's design notes.
5. Do not commit secrets, tokens, or personal Claude configs.
