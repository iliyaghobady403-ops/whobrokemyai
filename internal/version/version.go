// Package version holds build metadata for WhoBrokeMyAI.
// Created by @qyyur (https://t.me/qyyur).
package version

// Version is the semantic version, overridable at build time with -ldflags.
var Version = "1.0.1"

// Commit is the short git SHA, injected at release build time.
var Commit = "dev"

// Creator is the author handle, shown in the banner and --version.
const Creator = "@qyyur"

// CreatorURL links to the creator.
const CreatorURL = "https://t.me/qyyur"

// Repo is the canonical source location.
const Repo = "https://github.com/iliyaghobady403-ops/whobrokemyai"

// Slogan is the project tagline.
const Slogan = "Your AI got dumber. Find out why."
