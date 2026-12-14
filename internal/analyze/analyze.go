// Package analyze runs the local, free diagnostics over a discovered Claude
// Code install and produces a diag.Diagnosis. No model calls happen here.
package analyze

import (
	"fmt"
	"sort"
	"time"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/claude"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

// Config controls a run.
type Config struct {
	OverlapThreshold float64 // Jaccard over trigger tokens, default 0.5
	BloatDescChars   int     // a single description this long is flagged, default 500
	BigMemoryChars   int     // a CLAUDE.md this long is flagged, default 6000
	Baseline         *Baseline
	Now              time.Time
}

// Default returns sensible thresholds.
func Default() Config {
	return Config{OverlapThreshold: 0.5, BloatDescChars: 500, BigMemoryChars: 6000, Now: time.Now()}
}

func targetAgent(in *claude.Install) string {
	if in.Agent != "" {
		return in.Agent
	}
	return "Claude Code"
}

// Run executes every detector and assembles the report.
func Run(in *claude.Install, cfg Config) diag.Diagnosis {
	if cfg.OverlapThreshold == 0 {
		cfg = Default()
	}
	if cfg.Now.IsZero() {
		cfg.Now = time.Now()
	}
	d := diag.Diagnosis{
		GeneratedAt: cfg.Now,
		Tool:        "whobrokemyai",
		TargetAgent: targetAgent(in),
		ConfigDirs:  in.Dirs,
		Skills:      in.Skills,
		Creator:     "@qyyur",
	}

	dupes := DuplicateSkills(in.Skills)
	overlaps := OverlappingSkills(in.Skills, cfg.OverlapThreshold)
	instr, conflicts := ConflictingInstructions(in)
	bloatTokens, bloatFindings := ContextBloat(in, cfg)
	drift := DriftFindings(in, cfg.Baseline)
	updates := RecentChanges(in, cfg.Baseline, cfg.Now)

	d.Findings = append(d.Findings, dupes...)
	d.Findings = append(d.Findings, overlaps...)
	d.Findings = append(d.Findings, conflicts...)
	d.Findings = append(d.Findings, bloatFindings...)
	d.Findings = append(d.Findings, drift...)
	d.Findings = append(d.Findings, updates...)

	// Total always-loaded context across skills + memory files.
	totalChars := 0
	for _, s := range in.Skills {
		totalChars += s.AlwaysLoadedChars()
	}
	for _, m := range in.ClaudeMD {
		totalChars += len(m.Content)
	}
	d.TotalCtxTokens = diag.EstTokens(totalChars)
	d.BloatTokens = bloatTokens

	sort.SliceStable(d.Findings, func(i, j int) bool {
		return d.Findings[i].Severity > d.Findings[j].Severity
	})

	d.Metrics = metrics(d, in, instr)
	d.Headline = headline(d)
	return d
}

func sev(n int, warnAt, highAt int) diag.Severity {
	switch {
	case n >= highAt:
		return diag.SevHigh
	case n >= warnAt:
		return diag.SevWarn
	default:
		return diag.SevOK
	}
}

func metrics(d diag.Diagnosis, in *claude.Install, instr []diag.Instruction) []diag.Metric {
	high, warn, _ := d.Counts()
	countBy := func(prefix string) int {
		n := 0
		for _, f := range d.Findings {
			if len(f.ID) >= len(prefix) && f.ID[:len(prefix)] == prefix {
				n++
			}
		}
		return n
	}
	conflicting := countBy("dup-") + countBy("overlap-")
	confInstr := countBy("conflict-")
	return []diag.Metric{
		{Label: "Installed skills", Value: fmt.Sprintf("%d", len(in.Skills)), Severity: diag.SevInfo},
		{Label: "Conflicting / duplicate skills", Value: fmt.Sprintf("%d", conflicting), Severity: sev(conflicting, 1, 3)},
		{Label: "Conflicting instructions", Value: fmt.Sprintf("%d", confInstr), Severity: sev(confInstr, 1, 3)},
		{Label: "Unnecessary context", Value: fmt.Sprintf("%d tokens", d.BloatTokens), Severity: sev(d.BloatTokens, 1500, 6000)},
		{Label: "Always-loaded context", Value: fmt.Sprintf("%d tokens", d.TotalCtxTokens), Severity: sev(d.TotalCtxTokens, 20000, 40000)},
		{Label: "Directives parsed", Value: fmt.Sprintf("%d", len(instr)), Severity: diag.SevInfo},
		{Label: "High-severity findings", Value: fmt.Sprintf("%d", high), Severity: sev(high, 1, 1)},
		{Label: "Warnings", Value: fmt.Sprintf("%d", warn), Severity: sev(warn, 1, 4)},
	}
}

func headline(d diag.Diagnosis) string {
	high, warn, _ := d.Counts()
	switch {
	case high > 0:
		return fmt.Sprintf("%d likely culprit(s) found. Run 'whobrokemyai bisect' to isolate the minimal bad combo.", high)
	case warn > 0:
		return fmt.Sprintf("No clear culprit, but %d thing(s) worth cleaning up.", warn)
	default:
		return "Config looks clean. If behavior still regressed, suspect a model/provider change, not your setup."
	}
}
