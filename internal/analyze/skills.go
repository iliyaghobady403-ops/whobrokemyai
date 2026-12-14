package analyze

import (
	"fmt"
	"sort"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

// DuplicateSkills flags skills that share a name across scopes. Claude Code
// resolves the collision by precedence, so one definition silently shadows the
// other and the model may load instructions you did not expect.
func DuplicateSkills(skills []diag.Skill) []diag.Finding {
	byName := map[string][]diag.Skill{}
	order := []string{}
	for _, s := range skills {
		if _, ok := byName[s.Name]; !ok {
			order = append(order, s.Name)
		}
		byName[s.Name] = append(byName[s.Name], s)
	}
	var out []diag.Finding
	for _, name := range order {
		g := byName[name]
		if len(g) < 2 {
			continue
		}
		items := make([]string, 0, len(g))
		for _, s := range g {
			loc := string(s.Scope)
			if s.Plugin != "" {
				loc = "plugin:" + s.Plugin
			}
			items = append(items, fmt.Sprintf("%s  (%s)  %s", s.Name, loc, s.Path))
		}
		out = append(out, diag.Finding{
			ID:       "dup-" + name,
			Title:    fmt.Sprintf("Duplicate skill name %q in %d places", name, len(g)),
			Severity: diag.SevHigh,
			Detail:   "Same skill name defined more than once. Only one wins by precedence; the others are dead weight or, worse, shadow the one you meant to use.",
			Items:    items,
			Fix:      "Keep one definition. Remove or rename the shadowed copies, then re-run diagnose.",
		})
	}
	return out
}

// OverlappingSkills flags pairs whose trigger vocabulary overlaps heavily.
// Per the 2026 study, when two skills describe the same trigger the agent may
// load one and drop the behavior you expected from the other.
func OverlappingSkills(skills []diag.Skill, threshold float64) []diag.Finding {
	type pair struct {
		a, b string
		j    float64
		pa   string
		pb   string
	}
	var pairs []pair
	for i := 0; i < len(skills); i++ {
		for j := i + 1; j < len(skills); j++ {
			if skills[i].Name == skills[j].Name {
				continue // handled by DuplicateSkills
			}
			jac := jaccard(skills[i].Triggers, skills[j].Triggers)
			if jac >= threshold {
				pairs = append(pairs, pair{skills[i].Name, skills[j].Name, jac, skills[i].Path, skills[j].Path})
			}
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].j > pairs[j].j })
	var out []diag.Finding
	for _, p := range pairs {
		sev := diag.SevWarn
		if p.j >= 0.7 {
			sev = diag.SevHigh
		}
		out = append(out, diag.Finding{
			ID:       "overlap-" + p.a + "-" + p.b,
			Title:    fmt.Sprintf("Skills %q and %q overlap (%.0f%% shared triggers)", p.a, p.b, p.j*100),
			Severity: sev,
			Detail:   "These skills compete for the same situations. The agent can pick one and silently skip the other's steps.",
			Items:    []string{p.pa, p.pb},
			Fix:      "Narrow one skill's description so their triggers stop colliding, merge them, or disable the weaker one.",
		})
	}
	return out
}

func jaccard(a, b []string) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	set := make(map[string]bool, len(a))
	for _, w := range a {
		set[w] = true
	}
	inter := 0
	for _, w := range b {
		if set[w] {
			inter++
		}
	}
	union := len(set)
	for _, w := range b {
		if !set[w] {
			union++
		}
	}
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}
