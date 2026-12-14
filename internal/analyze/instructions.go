package analyze

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/claude"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

var (
	rePositive = regexp.MustCompile(`(?i)^\s*(?:[-*]\s+)?(?:always|must|prefer|use|require|do)\b(.+)`)
	reNegative = regexp.MustCompile(`(?i)^\s*(?:[-*]\s+)?(?:never|avoid|don't|do not|forbid|disallow|no)\b(.+)`)
	reObject   = regexp.MustCompile(`(?i)\b([a-z][a-z0-9._-]{2,}(?:\s+[a-z][a-z0-9._-]{2,}){0,3})\b`)
)

// ConflictingInstructions parses CLAUDE.md and settings files for imperative
// directives and reports pairs that contradict each other about the same object.
func ConflictingInstructions(in *claude.Install) (all []diag.Instruction, findings []diag.Finding) {
	for _, m := range in.ClaudeMD {
		all = append(all, parseDirectives(m.Content, m.Path)...)
	}
	for _, s := range in.Settings {
		// settings.json may contain free-text keys like "instructions" or nested
		// "claudeMdExtra". We scan the raw text; JSON keys themselves are not
		// treated as directives.
		all = append(all, parseDirectives(s.Content, s.Path)...)
	}

	type key struct {
		obj string
		pos bool
	}
	index := map[key][]diag.Instruction{}
	for _, d := range all {
		if d.Object == "" {
			continue
		}
		k := key{obj: d.Object, pos: d.Positive}
		index[k] = append(index[k], d)
	}

	seen := map[string]bool{}
	for _, d := range all {
		if d.Object == "" {
			continue
		}
		opp := index[key{obj: d.Object, pos: !d.Positive}]
		if len(opp) == 0 {
			continue
		}
		id := "conflict-" + d.Object
		if seen[id] {
			continue
		}
		seen[id] = true
		items := []string{}
		for _, x := range index[key{obj: d.Object, pos: true}] {
			items = append(items, fmt.Sprintf("+ %s:%d  %s", short(x.Source), x.Line, trim(x.Text, 100)))
		}
		for _, x := range opp {
			items = append(items, fmt.Sprintf("- %s:%d  %s", short(x.Source), x.Line, trim(x.Text, 100)))
		}
		findings = append(findings, diag.Finding{
			ID:       id,
			Title:    fmt.Sprintf("Conflicting instructions about %q", d.Object),
			Severity: diag.SevHigh,
			Detail:   "One place tells the agent to do something; another tells it not to. The model resolves the contradiction unpredictably.",
			Items:    items,
			Fix:      "Pick one side. Delete or rewrite the opposing directive so every source agrees.",
		})
	}
	return all, findings
}

func parseDirectives(content, source string) []diag.Instruction {
	lines := strings.Split(content, "\n")
	var out []diag.Instruction
	for i, ln := range lines {
		ln = strings.TrimSpace(ln)
		if ln == "" || strings.HasPrefix(ln, "#") || strings.HasPrefix(ln, "```") {
			continue
		}
		var pos bool
		var rest string
		if m := rePositive.FindStringSubmatch(ln); m != nil {
			pos = true
			rest = m[1]
		} else if m := reNegative.FindStringSubmatch(ln); m != nil {
			pos = false
			rest = m[1]
		} else {
			continue
		}
		obj := extractObject(rest)
		out = append(out, diag.Instruction{
			Source:   source,
			Line:     i + 1,
			Text:     ln,
			Positive: pos,
			Object:   obj,
		})
	}
	return out
}

func extractObject(rest string) string {
	rest = strings.TrimSpace(rest)
	rest = strings.Trim(rest, ".,;:")
	// drop leading filler words
	for _, p := range []string{"to ", "the ", "a ", "an ", "using ", "with "} {
		if strings.HasPrefix(strings.ToLower(rest), p) {
			rest = rest[len(p):]
		}
	}
	m := reObject.FindStringSubmatch(rest)
	if m == nil {
		return ""
	}
	obj := strings.ToLower(strings.TrimSpace(m[1]))
	// keep only the first 1-3 meaningful tokens
	parts := strings.Fields(obj)
	if len(parts) > 3 {
		parts = parts[:3]
	}
	return strings.Join(parts, " ")
}

func short(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

func trim(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
