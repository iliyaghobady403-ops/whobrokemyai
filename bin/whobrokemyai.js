#!/usr/bin/env node
// WhoBrokeMyAI npx wrapper — created by @qyyur (https://t.me/qyyur)
// Prefers a Go binary on PATH; falls back to `go run` from the package's
// sibling source when developing from a checkout.
"use strict";
const { spawnSync } = require("child_process");
const path = require("path");
const fs = require("fs");

const args = process.argv.slice(2);

function run(cmd, cmdArgs) {
  const r = spawnSync(cmd, cmdArgs, { stdio: "inherit" });
  if (r.error && r.error.code === "ENOENT") return null;
  process.exit(r.status === null ? 1 : r.status);
}

// 1) Binary already on PATH
if (run("whobrokemyai", args) === null) {
  // 2) go run from a source checkout sitting next to this package
  const root = path.resolve(__dirname, "..");
  const mainGo = path.join(root, "cmd", "whobrokemyai", "main.go");
  if (fs.existsSync(mainGo)) {
    if (run("go", ["run", "./cmd/whobrokemyai", ...args]) === null) {
      console.error(
        "WhoBrokeMyAI: neither the 'whobrokemyai' binary nor the Go toolchain was found.\n" +
          "Install: go install github.com/iliyaghobady403-ops/whobrokemyai/cmd/whobrokemyai@latest\n" +
          "Created by @qyyur (https://t.me/qyyur)"
      );
      process.exit(1);
    }
  } else {
    console.error(
      "WhoBrokeMyAI: binary not on PATH.\n" +
        "Install: go install github.com/iliyaghobady403-ops/whobrokemyai/cmd/whobrokemyai@latest\n" +
        "Created by @qyyur (https://t.me/qyyur)"
    );
    process.exit(1);
  }
}
