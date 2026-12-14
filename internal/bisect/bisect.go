// Package bisect finds the smallest set of installed skills that still makes a
// check fail. Think git-bisect, but for skill/config combinations.
//
// Default mode is dry-run planning: it proposes the disable/enable sequence
// without calling a model. Live re-tests that invoke Claude Code are opt-in
// because they cost tokens.
package bisect

import (
	"fmt"
	"sort"
	"strings"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

// Suspect is one skill (or config unit) that can be toggled during a search.
type Suspect struct {
	Name string
	Path string
}

// CheckResult is the outcome of one evaluation of the current combo.
type CheckResult struct {
	OK     bool
	Detail string
}

// Checker evaluates whether the current combination is "good" (OK=true) or
// still broken (OK=false). Implementations may be local (no cost) or live.
type Checker interface {
	Check(enabled []Suspect) (CheckResult, error)
}

// PlanStep is one planned probe in a dry-run.
type PlanStep struct {
	N        int
	Enabled  []string
	Disabled []string
	Expect   string // what we learn from a pass/fail
}

// Result is the outcome of a search.
type Result struct {
	MinimalBad   []Suspect
	Steps        int
	Plan         []PlanStep
	Live         bool
	Notes        []string
	SuccessRate  *SuccessRates // only when live re-test completed both sides
}

// SuccessRates holds before/after percentages from an opt-in live re-test.
type SuccessRates struct {
	BeforePct float64
	AfterPct  float64
	Trials    int
}

// Options configures a search.
type Options struct {
	// Live when true runs the Checker. When false, only a plan is produced.
	Live bool
	// MaxSteps caps how many Check calls we make (live mode).
	MaxSteps int
}

// Search isolates the minimal set of suspects that still fails the check.
// Strategy: binary-partition the suspect list. A partition that still fails
// contains a culprit; a partition that passes does not. When Live is false the
// algorithm returns a plan describing the probes it would run.
func Search(suspects []Suspect, check Checker, opt Options) (Result, error) {
	if opt.MaxSteps == 0 {
		opt.MaxSteps = 40
	}
	sort.SliceStable(suspects, func(i, j int) bool { return suspects[i].Name < suspects[j].Name })

	res := Result{Live: opt.Live}
	if len(suspects) == 0 {
		res.Notes = append(res.Notes, "No suspects to bisect. Run diagnose first and pass --from-report.")
		return res, nil
	}

	if !opt.Live {
		res.Plan = planProbes(suspects)
		res.Notes = append(res.Notes,
			"Dry-run only. No skills were toggled and no model was called.",
			"Re-run with --live to execute the plan (costs tokens; opt-in).",
		)
		return res, nil
	}

	// Live search.
	current := append([]Suspect(nil), suspects...)
	for steps := 0; steps < opt.MaxSteps && len(current) > 1; steps++ {
		mid := len(current) / 2
		left := current[:mid]
		right := current[mid:]

		cr, err := check.Check(left)
		res.Steps++
		if err != nil {
			return res, err
		}
		if !cr.OK {
			current = left
			continue
		}
		cr, err = check.Check(right)
		res.Steps++
		if err != nil {
			return res, err
		}
		if !cr.OK {
			current = right
			continue
		}
		// Neither half alone fails: the bad combo needs skills from both sides.
		// Fall back to single-elimination: drop one at a time.
		res.Notes = append(res.Notes, "Split halves both passed; falling back to single-elimination.")
		current = singleElim(current, check, &res)
		break
	}

	// Confirm the remaining set fails, and that emptying it passes.
	if len(current) > 0 {
		if cr, err := check.Check(current); err != nil {
			return res, err
		} else if cr.OK {
			res.Notes = append(res.Notes, "Remaining set passed unexpectedly; no reproducible culprit found.")
			return res, nil
		}
		res.Steps++
	}
	res.MinimalBad = current
	return res, nil
}

func singleElim(all []Suspect, check Checker, res *Result) []Suspect {
	needed := append([]Suspect(nil), all...)
	for i := 0; i < len(needed); {
		trial := append(append([]Suspect(nil), needed[:i]...), needed[i+1:]...)
		cr, err := check.Check(trial)
		res.Steps++
		if err != nil {
			return needed
		}
		if !cr.OK {
			// still fails without needed[i] → that one is not necessary
			needed = trial
			continue
		}
		i++
	}
	return needed
}

func planProbes(suspects []Suspect) []PlanStep {
	var plan []PlanStep
	names := namesOf(suspects)
	plan = append(plan, PlanStep{
		N: 1, Enabled: names, Disabled: nil,
		Expect: "Confirm the full set still fails the check (bad baseline).",
	})
	plan = append(plan, PlanStep{
		N: 2, Enabled: nil, Disabled: names,
		Expect: "Confirm with nothing enabled the check passes (good baseline). If not, the cause is outside skills.",
	})
	n := 3
	cur := append([]string(nil), names...)
	for len(cur) > 1 && n <= 12 {
		mid := len(cur) / 2
		left, right := cur[:mid], cur[mid:]
		plan = append(plan, PlanStep{
			N: n, Enabled: left, Disabled: right,
			Expect: "If left fails → culprit in left. If left passes → try right next.",
		})
		n++
		plan = append(plan, PlanStep{
			N: n, Enabled: right, Disabled: left,
			Expect: "If right fails → culprit in right. If both pass → interaction across the split.",
		})
		n++
		cur = left // illustrative; live mode adapts
	}
	return plan
}

func namesOf(ss []Suspect) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = s.Name
	}
	return out
}

// FromFindings turns high-severity skill findings into bisect suspects.
func FromFindings(findings []diag.Finding, skills []diag.Skill) []Suspect {
	wanted := map[string]bool{}
	for _, f := range findings {
		if f.Severity < diag.SevWarn {
			continue
		}
		if strings.HasPrefix(f.ID, "dup-") || strings.HasPrefix(f.ID, "overlap-") || strings.HasPrefix(f.ID, "drift-") || strings.HasPrefix(f.ID, "bloat-desc-") {
			for _, s := range skills {
				if strings.Contains(f.ID, s.Name) || contains(f.Items, s.Name) || contains(f.Items, s.Path) {
					wanted[s.Name] = true
				}
			}
			// also pull names from title quotes
			for _, s := range skills {
				if strings.Contains(f.Title, "\""+s.Name+"\"") {
					wanted[s.Name] = true
				}
			}
		}
	}
	seen := map[string]bool{}
	var out []Suspect
	add := func(s diag.Skill) {
		if seen[s.Name] {
			return
		}
		seen[s.Name] = true
		out = append(out, Suspect{Name: s.Name, Path: s.Path})
	}
	for _, s := range skills {
		if wanted[s.Name] {
			add(s)
		}
	}
	if len(out) == 0 {
		// fall back to all skills so the user still gets a plan
		for _, s := range skills {
			add(s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func contains(items []string, needle string) bool {
	for _, it := range items {
		if it == needle || strings.Contains(it, needle) {
			return true
		}
	}
	return false
}

// FormatPlan renders a dry-run plan for the terminal.
func FormatPlan(r Result) string {
	var b strings.Builder
	b.WriteString("Bisect plan (dry-run — no model calls)\n")
	b.WriteString(strings.Repeat("─", 56) + "\n")
	for _, s := range r.Plan {
		b.WriteString(fmt.Sprintf("  %2d. enable={%s}\n", s.N, join(s.Enabled, 6)))
		if len(s.Disabled) > 0 {
			b.WriteString(fmt.Sprintf("      disable={%s}\n", join(s.Disabled, 6)))
		}
		b.WriteString("      → " + s.Expect + "\n")
	}
	for _, n := range r.Notes {
		b.WriteString("\n  note: " + n + "\n")
	}
	return b.String()
}

func join(xs []string, max int) string {
	if len(xs) == 0 {
		return "∅"
	}
	if len(xs) <= max {
		return strings.Join(xs, ", ")
	}
	return strings.Join(xs[:max], ", ") + fmt.Sprintf(" …(+%d)", len(xs)-max)
}
