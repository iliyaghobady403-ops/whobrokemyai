// WhoBrokeMyAI — diagnose why a coding agent got worse.
// Created by @qyyur (https://t.me/qyyur).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/analyze"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/bisect"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/claude"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/report"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "diagnose":
		os.Exit(cmdDiagnose(os.Args[2:]))
	case "bisect":
		os.Exit(cmdBisect(os.Args[2:]))
	case "baseline":
		os.Exit(cmdBaseline(os.Args[2:]))
	case "report":
		os.Exit(cmdReport(os.Args[2:]))
	case "version", "--version", "-V":
		fmt.Printf("whobrokemyai %s (%s)\ncreated by %s (%s)\n%s\n",
			version.Version, version.Commit, version.Creator, version.CreatorURL, version.Slogan)
		return
	case "help", "--help", "-h":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `WhoBrokeMyAI — %s
Created by %s (%s)

Usage:
  whobrokemyai diagnose [flags]     Local free scan of Claude Code skills/config
  whobrokemyai bisect [flags]       Plan (or --live run) a skill bisection
  whobrokemyai baseline save|show   Snapshot / inspect a known-good config
  whobrokemyai report [--html] -o   Re-render the last diagnosis
  whobrokemyai version

Flags common to diagnose:
  --project <dir>     Project root to search for .claude (default: cwd)
  --home <dir>        Override user home (tests / unusual layouts)
  --json              Emit machine-readable JSON
  --html -o FILE      Also write a single-file HTML report
  --no-color          Disable ANSI colors
  --baseline <file>   Baseline path (default: ~/.config/whobrokemyai/baseline.json)
  --agent <name>      claude, codex or auto (default: auto)

Codex CLI: scans ~/.codex/skills (incl. .system), plugin-cache skills,
~/.agents/skills, project .codex/skills and .agents/skills, plus AGENTS.md.

Bisect flags:
  --live              Actually toggle skills and run --check (costs tokens)
  --check <script>    Exit 0 = good, non-zero = still broken (required for --live)
  --auto-disable      Rename SKILL.md of disabled suspects during --live

Examples:
  whobrokemyai diagnose
  whobrokemyai diagnose --html -o report.html
  whobrokemyai baseline save
  whobrokemyai bisect
  whobrokemyai bisect --live --check ./scripts/repro.sh --auto-disable

Docs: %s
`, version.Slogan, version.Creator, version.CreatorURL, version.Repo)
}


// discoverFor picks the agent layout. "auto" uses Claude Code when ~/.claude
// exists and falls back to Codex CLI when only ~/.codex exists.
func discoverFor(agent, home, project string) (*claude.Install, error) {
	agent = strings.ToLower(strings.TrimSpace(agent))
	if agent == "" || agent == "auto" {
		h := home
		if h == "" {
			h, _ = os.UserHomeDir()
		}
		agent = "claude"
		if _, err := os.Stat(filepath.Join(h, ".claude")); err != nil {
			if st, err2 := os.Stat(filepath.Join(h, ".codex")); err2 == nil && st.IsDir() {
				agent = "codex"
			}
		}
	}
	switch agent {
	case "claude", "claude-code":
		return claude.Discover(claude.Options{Home: home, Project: project})
	case "codex", "codex-cli":
		return claude.DiscoverCodex(claude.Options{Home: home, Project: project})
	}
	return nil, fmt.Errorf("unknown --agent %q (use claude, codex or auto)", agent)
}

func targetName(in *claude.Install) string {
	if in.Agent != "" {
		return in.Agent
	}
	return "Claude Code"
}

func baselinePathFor(flagPath, agent string, in *claude.Install) string {
	if flagPath != "" {
		return flagPath
	}
	p := analyze.DefaultBaselinePath()
	if in.Agent == "Codex CLI" {
		return filepath.Join(filepath.Dir(p), "baseline-codex.json")
	}
	return p
}

func cmdDiagnose(args []string) int {
	fs := flag.NewFlagSet("diagnose", flag.ExitOnError)
	project := fs.String("project", "", "project root")
	home := fs.String("home", "", "override home")
	asJSON := fs.Bool("json", false, "json output")
	htmlOut := fs.String("o", "", "write HTML report to this path")
	wantHTML := fs.Bool("html", false, "write HTML (requires -o)")
	noColor := fs.Bool("no-color", false, "disable color")
	basePath := fs.String("baseline", "", "baseline file")
	agent := fs.String("agent", "auto", "claude, codex or auto")
	_ = fs.Parse(args)

	in, err := discoverFor(*agent, *home, *project)
	if err != nil {
		fmt.Fprintf(os.Stderr, "discover: %v\n", err)
		return 1
	}
	base, err := analyze.LoadBaseline(baselinePathFor(*basePath, *agent, in))
	if err != nil {
		fmt.Fprintf(os.Stderr, "baseline: %v\n", err)
		return 1
	}
	cfg := analyze.Default()
	cfg.Baseline = base
	d := analyze.Run(in, cfg)
	if len(in.Dirs) == 0 {
		d.Findings = append([]diag.Finding{{ID: "no-install", Title: "No " + d.TargetAgent + " configuration found", Severity: diag.SevWarn,
			Detail: "Nothing was scanned, so clean here does not mean your setup is healthy. Looked for the agent's config directories under your home and project.",
			Fix:    "Point at the right place with --home / --project, or choose the agent with --agent claude or --agent codex."}}, d.Findings...)
		d.Headline = "No " + d.TargetAgent + " configuration found. Nothing was scanned."
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(d)
	} else {
		_ = report.WriteTerminal(os.Stdout, d, report.Options{NoColor: *noColor || os.Getenv("NO_COLOR") != ""})
	}

	if *wantHTML || *htmlOut != "" {
		path := *htmlOut
		if path == "" {
			path = "whobrokemyai-report.html"
		}
		if err := writeHTML(path, d); err != nil {
			fmt.Fprintf(os.Stderr, "html: %v\n", err)
			return 1
		}
		if !*asJSON {
			fmt.Fprintf(os.Stderr, "wrote %s\n", path)
		}
	}

	// Cache last diagnosis for 'report' / 'bisect'.
	_ = saveLast(d)

	high, _, _ := d.Counts()
	if high > 0 {
		return 0 // findings are not a hard failure; user asked for a report
	}
	return 0
}

func cmdBisect(args []string) int {
	fs := flag.NewFlagSet("bisect", flag.ExitOnError)
	project := fs.String("project", "", "project root")
	home := fs.String("home", "", "override home")
	live := fs.Bool("live", false, "run live checks (costs tokens)")
	check := fs.String("check", "", "check script for --live")
	auto := fs.Bool("auto-disable", false, "rename disabled SKILL.md during live")
	agent := fs.String("agent", "auto", "claude, codex or auto")
	_ = fs.Bool("no-color", false, "accepted for consistency with diagnose (bisect output is plain)")
	_ = fs.Parse(args)

	in, err := discoverFor(*agent, *home, *project)
	if err != nil {
		fmt.Fprintf(os.Stderr, "discover: %v\n", err)
		return 1
	}
	cfg := analyze.Default()
	d := analyze.Run(in, cfg)
	suspects := bisect.FromFindings(d.Findings, in.Skills)

	var checker bisect.Checker
	if *live {
		if *check == "" {
			fmt.Fprintln(os.Stderr, "--live requires --check <script> (exit 0 = good, non-zero = still broken)")
			return 2
		}
		if err := bisect.EnsureScript(*check); err != nil {
			fmt.Fprintf(os.Stderr, "check script: %v\n", err)
			return 2
		}
		inner := &bisect.LocalScriptChecker{Script: *check}
		if *auto {
			checker = bisect.WrapWithDisabler(suspects, inner)
		} else {
			checker = inner
			fmt.Fprintln(os.Stderr, "note: without --auto-disable your script must honor WHOBROKEMYAI_ENABLED")
		}
	}

	res, err := bisect.Search(suspects, checker, bisect.Options{Live: *live})
	if err != nil {
		fmt.Fprintf(os.Stderr, "bisect: %v\n", err)
		return 1
	}

	if !*live {
		fmt.Print(bisect.FormatPlan(res))
		fmt.Printf("\nsuspects (%d): %s\n", len(suspects), joinNames(suspects))
		return 0
	}

	fmt.Printf("Live bisect finished in %d check(s).\n", res.Steps)
	if len(res.MinimalBad) == 0 {
		fmt.Println("No reproducible skill culprit. Cause is likely outside skills (model, settings, CLAUDE.md).")
		return 0
	}
	fmt.Println("Minimal bad combination:")
	for _, s := range res.MinimalBad {
		fmt.Printf("  · %s  (%s)\n", s.Name, s.Path)
	}
	for _, n := range res.Notes {
		fmt.Println("note:", n)
	}
	return 0
}

func cmdBaseline(args []string) int {
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "usage: whobrokemyai baseline save|show [--path FILE]")
		return 2
	}
	fs := flag.NewFlagSet("baseline", flag.ExitOnError)
	path := fs.String("path", "", "baseline file")
	project := fs.String("project", "", "project root")
	home := fs.String("home", "", "override home")
	agent := fs.String("agent", "auto", "claude, codex or auto")
	_ = fs.Bool("no-color", false, "accepted for consistency")
	sub := args[0]
	_ = fs.Parse(args[1:])

	switch sub {
	case "save":
		in, err := discoverFor(*agent, *home, *project)
		if err != nil {
			fmt.Fprintf(os.Stderr, "discover: %v\n", err)
			return 1
		}
		b := analyze.Snapshot(in, time.Now())
		if err := b.Save(baselinePathFor(*path, *agent, in)); err != nil {
			fmt.Fprintf(os.Stderr, "save: %v\n", err)
			return 1
		}
		fmt.Printf("saved baseline → %s  (%d skills, %s)\n", baselinePathFor(*path, *agent, in), len(b.SkillNames), targetName(in))
		return 0
	case "show":
		in, err := discoverFor(*agent, *home, *project)
		if err != nil {
			fmt.Fprintf(os.Stderr, "discover: %v\n", err)
			return 1
		}
		showPath := baselinePathFor(*path, *agent, in)
		b, err := analyze.LoadBaseline(showPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "load: %v\n", err)
			return 1
		}
		if b == nil {
			fmt.Println("no baseline at", showPath)
			return 0
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(b)
		return 0
	default:
		fmt.Fprintln(os.Stderr, "usage: whobrokemyai baseline save|show")
		return 2
	}
}

func cmdReport(args []string) int {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	htmlOut := fs.String("o", "whobrokemyai-report.html", "output path")
	wantHTML := fs.Bool("html", true, "write HTML")
	_ = fs.Parse(args)
	d, err := loadLast()
	if err != nil {
		fmt.Fprintf(os.Stderr, "no cached diagnosis; run 'whobrokemyai diagnose' first: %v\n", err)
		return 1
	}
	if *wantHTML {
		if err := writeHTML(*htmlOut, d); err != nil {
			fmt.Fprintf(os.Stderr, "html: %v\n", err)
			return 1
		}
		fmt.Println("wrote", *htmlOut)
	}
	return 0
}

func writeHTML(path string, d diag.Diagnosis) error {
	if err := os.MkdirAll(filepath.Dir(absOrDot(path)), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return report.WriteHTML(f, d)
}

func absOrDot(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(".", p)
}

func cachePath() string {
	if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
		return filepath.Join(xdg, "whobrokemyai", "last.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "whobrokemyai-last.json"
	}
	return filepath.Join(home, ".cache", "whobrokemyai", "last.json")
}

func saveLast(d diag.Diagnosis) error {
	p := cachePath()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, raw, 0o644)
}

func loadLast() (diag.Diagnosis, error) {
	var d diag.Diagnosis
	raw, err := os.ReadFile(cachePath())
	if err != nil {
		return d, err
	}
	err = json.Unmarshal(raw, &d)
	return d, err
}

func joinNames(ss []bisect.Suspect) string {
	names := make([]string, len(ss))
	for i, s := range ss {
		names[i] = s.Name
	}
	if len(names) > 12 {
		return strings.Join(names[:12], ", ") + fmt.Sprintf(" …(+%d)", len(names)-12)
	}
	return strings.Join(names, ", ")
}
