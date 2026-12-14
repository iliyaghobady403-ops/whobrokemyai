package analyze

import (
	"fmt"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/claude"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

// ContextBloat estimates always-loaded context that is likely wasteful:
// oversized skill descriptions (always in context) and huge CLAUDE.md files.
func ContextBloat(in *claude.Install, cfg Config) (tokens int, findings []diag.Finding) {
	chars := 0
	for _, s := range in.Skills {
		if s.DescChars >= cfg.BloatDescChars {
			chars += s.DescChars
			findings = append(findings, diag.Finding{
				ID:       "bloat-desc-" + s.Name,
				Title:    fmt.Sprintf("Skill %q has a %d-char description", s.Name, s.DescChars),
				Severity: diag.SevWarn,
				Detail:   "Skill descriptions are always loaded into the model's context, even when the skill is never invoked. Long descriptions burn tokens on every turn.",
				Items:    []string{s.Path},
				Fix:      "Trim the description to a one-sentence trigger. Move detail into the skill body, which loads only when used.",
			})
		}
	}
	for _, m := range in.ClaudeMD {
		if len(m.Content) >= cfg.BigMemoryChars {
			chars += len(m.Content)
			sev := diag.SevWarn
			if len(m.Content) >= cfg.BigMemoryChars*2 {
				sev = diag.SevHigh
			}
			findings = append(findings, diag.Finding{
				ID:       "bloat-memory-" + short(m.Path),
				Title:    fmt.Sprintf("%s is %d chars (always loaded)", short(m.Path), len(m.Content)),
				Severity: sev,
				Detail:   "CLAUDE.md is injected on every turn. A sprawling memory file crowds out the actual task and can bury the directives that matter.",
				Items:    []string{m.Path},
				Fix:      "Move procedures into skills (loaded on demand). Keep CLAUDE.md to durable facts under a few kilobytes.",
			})
		}
	}
	return diag.EstTokens(chars), findings
}
