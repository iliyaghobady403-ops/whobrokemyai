// Package diag defines the data model shared between the analyzers and the
// reporters, so neither side depends on the other.
package diag

import "time"

// Severity ranks how much a finding should worry the user.
type Severity int

const (
	// SevOK means the check passed.
	SevOK Severity = iota
	// SevInfo is a neutral observation.
	SevInfo
	// SevWarn is worth a look but not urgent.
	SevWarn
	// SevHigh is a likely cause of degraded behavior.
	SevHigh
)

// String renders a short lowercase label.
func (s Severity) String() string {
	switch s {
	case SevHigh:
		return "high"
	case SevWarn:
		return "warn"
	case SevInfo:
		return "info"
	default:
		return "ok"
	}
}

// Scope is where a piece of configuration lives.
type Scope string

const (
	// ScopeUser is the per-user config (e.g. ~/.claude).
	ScopeUser Scope = "user"
	// ScopeProject is the repository's .claude directory.
	ScopeProject Scope = "project"
	// ScopePlugin is config contributed by an installed plugin.
	ScopePlugin Scope = "plugin"
	// ScopeLocal is a developer's untracked local override.
	ScopeLocal Scope = "local"
)

// Skill is one discovered SKILL.md, always-loaded by its name + description.
type Skill struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Scope       Scope     `json:"scope"`
	Plugin      string    `json:"plugin,omitempty"`
	Path        string    `json:"path"`
	DescChars   int       `json:"desc_chars"`
	BodyChars   int       `json:"body_chars"`
	Triggers    []string  `json:"triggers"`
	ModTime     time.Time `json:"mod_time"`
}

// EstTokens approximates how many tokens a string of n characters costs.
// Roughly four characters per token for English prose; this is an estimate,
// not a tokenizer.
func EstTokens(chars int) int { return (chars + 3) / 4 }

// AlwaysLoadedChars is the context a skill spends before it is ever invoked:
// its name and description are always in the model's context.
func (s Skill) AlwaysLoadedChars() int { return len(s.Name) + s.DescChars }

// Instruction is a single imperative directive parsed from a CLAUDE.md or a
// settings file, tagged with its polarity and the object it governs.
type Instruction struct {
	Source   string `json:"source"`
	Line     int    `json:"line"`
	Text     string `json:"text"`
	Positive bool   `json:"positive"` // "always/use/prefer" vs "never/avoid/don't"
	Object   string `json:"object"`   // normalized thing it governs
}

// Finding is one diagnosis entry shown in the report.
type Finding struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Severity Severity `json:"severity"`
	Detail   string   `json:"detail"`
	Items    []string `json:"items,omitempty"`
	Fix      string   `json:"fix,omitempty"`
}

// Metric is a headline number for the summary table.
type Metric struct {
	Label    string   `json:"label"`
	Value    string   `json:"value"`
	Severity Severity `json:"severity"`
}

// Diagnosis is the full result of a local scan.
type Diagnosis struct {
	GeneratedAt    time.Time `json:"generated_at"`
	Tool           string    `json:"tool"`
	TargetAgent    string    `json:"target_agent"`
	ConfigDirs     []string  `json:"config_dirs"`
	Skills         []Skill   `json:"skills"`
	Metrics        []Metric  `json:"metrics"`
	Findings       []Finding `json:"findings"`
	BloatTokens    int       `json:"bloat_tokens"`
	TotalCtxTokens int       `json:"total_ctx_tokens"`
	Headline       string    `json:"headline"`
	Creator        string    `json:"creator"`
}

// Counts summarizes findings by severity for a one-line verdict.
func (d Diagnosis) Counts() (high, warn, info int) {
	for _, f := range d.Findings {
		switch f.Severity {
		case SevHigh:
			high++
		case SevWarn:
			warn++
		case SevInfo:
			info++
		}
	}
	return
}
