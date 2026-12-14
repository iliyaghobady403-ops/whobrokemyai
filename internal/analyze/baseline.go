package analyze

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/claude"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

// Baseline is a snapshot of a "known good" install, used for drift detection.
type Baseline struct {
	SavedAt    time.Time         `json:"saved_at"`
	SkillNames []string          `json:"skill_names"`
	SkillHash  map[string]string `json:"skill_hash"`  // name -> sha256 of SKILL.md
	MemoryHash map[string]string `json:"memory_hash"` // basename -> sha256
	SettingsH  map[string]string `json:"settings_hash"`
}

// Snapshot captures the current install as a baseline.
func Snapshot(in *claude.Install, now time.Time) *Baseline {
	b := &Baseline{
		SavedAt:    now,
		SkillHash:  map[string]string{},
		MemoryHash: map[string]string{},
		SettingsH:  map[string]string{},
	}
	for _, s := range in.Skills {
		b.SkillNames = append(b.SkillNames, s.Name)
		if raw, err := os.ReadFile(s.Path); err == nil {
			b.SkillHash[s.Name] = sha(raw)
		}
	}
	sort.Strings(b.SkillNames)
	for _, m := range in.ClaudeMD {
		b.MemoryHash[filepath.Base(m.Path)] = sha([]byte(m.Content))
	}
	for _, s := range in.Settings {
		b.SettingsH[filepath.Base(s.Path)] = sha([]byte(s.Content))
	}
	return b
}

// Save writes the baseline as JSON.
func (b *Baseline) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

// LoadBaseline reads a previously saved baseline. Missing file returns (nil, nil).
func LoadBaseline(path string) (*Baseline, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var b Baseline
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

// DefaultBaselinePath is ~/.config/whobrokemyai/baseline.json (or CLAUDE_CONFIG_DIR sibling).
func DefaultBaselinePath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "whobrokemyai", "baseline.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "whobrokemyai-baseline.json"
	}
	return filepath.Join(home, ".config", "whobrokemyai", "baseline.json")
}

// DriftFindings compares the current install to a baseline.
func DriftFindings(in *claude.Install, b *Baseline) []diag.Finding {
	if b == nil {
		return []diag.Finding{{
			ID:       "baseline-missing",
			Title:    "No baseline saved yet",
			Severity: diag.SevInfo,
			Detail:   "A baseline lets WhoBrokeMyAI detect what changed since the last time things worked. Save one after a clean run.",
			Fix:      "Run: whobrokemyai baseline save",
		}}
	}
	var out []diag.Finding
	have := map[string]diag.Skill{}
	for _, s := range in.Skills {
		have[s.Name] = s
	}
	baseSet := map[string]bool{}
	for _, n := range b.SkillNames {
		baseSet[n] = true
	}

	var added, removed, changed []string
	for n := range have {
		if !baseSet[n] {
			added = append(added, n)
		}
	}
	for n := range baseSet {
		if _, ok := have[n]; !ok {
			removed = append(removed, n)
		}
	}
	for n, h := range b.SkillHash {
		s, ok := have[n]
		if !ok {
			continue
		}
		raw, err := os.ReadFile(s.Path)
		if err != nil {
			continue
		}
		if sha(raw) != h {
			changed = append(changed, n)
		}
	}
	sort.Strings(added)
	sort.Strings(removed)
	sort.Strings(changed)

	if len(added) > 0 {
		out = append(out, diag.Finding{
			ID: "drift-added", Title: fmt.Sprintf("%d skill(s) added since baseline", len(added)),
			Severity: diag.SevWarn, Detail: "New skills expand the always-loaded description set and can collide with existing ones.",
			Items: added, Fix: "If the regression started after these were installed, disable them and re-test. Or update the baseline if they are intentional.",
		})
	}
	if len(removed) > 0 {
		out = append(out, diag.Finding{
			ID: "drift-removed", Title: fmt.Sprintf("%d skill(s) removed since baseline", len(removed)),
			Severity: diag.SevWarn, Detail: "Missing skills can drop procedures the agent used to follow.",
			Items: removed, Fix: "Restore the skill, or update the baseline if the removal was intentional.",
		})
	}
	if len(changed) > 0 {
		out = append(out, diag.Finding{
			ID: "drift-changed", Title: fmt.Sprintf("%d skill(s) content changed since baseline", len(changed)),
			Severity: diag.SevHigh, Detail: "Edited skills alter triggers and instructions. A silent edit is a common cause of 'it used to work'.",
			Items: changed, Fix: "Diff against the baseline, or temporarily restore the old SKILL.md and re-run your failing task.",
		})
	}

	// Memory / settings hash drift.
	for _, m := range in.ClaudeMD {
		base := filepath.Base(m.Path)
		if h, ok := b.MemoryHash[base]; ok && h != sha([]byte(m.Content)) {
			out = append(out, diag.Finding{
				ID: "drift-memory-" + base, Title: fmt.Sprintf("%s changed since baseline", base),
				Severity: diag.SevHigh, Detail: "Always-loaded memory changed. Conflicting edits here frequently cause the agent to ignore earlier instructions.",
				Items: []string{m.Path}, Fix: "Diff the file against your known-good copy, or restore it and update the baseline after verifying.",
			})
		}
	}
	for _, s := range in.Settings {
		base := filepath.Base(s.Path)
		if h, ok := b.SettingsH[base]; ok && h != sha([]byte(s.Content)) {
			out = append(out, diag.Finding{
				ID: "drift-settings-" + base, Title: fmt.Sprintf("%s changed since baseline", base),
				Severity: diag.SevWarn, Detail: "Settings drift (model, permissions, env) changes agent behavior without touching skills.",
				Items: []string{s.Path}, Fix: "Compare with the baseline. Revert keys you did not mean to change.",
			})
		}
	}
	return out
}

// RecentChanges flags skills/memory modified recently relative to the baseline
// timestamp (or, if no baseline, in the last 7 days).
func RecentChanges(in *claude.Install, b *Baseline, now time.Time) []diag.Finding {
	cutoff := now.Add(-7 * 24 * time.Hour)
	if b != nil && !b.SavedAt.IsZero() {
		cutoff = b.SavedAt
	}
	var items []string
	for _, s := range in.Skills {
		if s.ModTime.After(cutoff) {
			items = append(items, fmt.Sprintf("%s  modified %s", s.Name, s.ModTime.Format("2006-01-02 15:04")))
		}
	}
	for _, m := range in.ClaudeMD {
		if m.ModTime.After(cutoff) {
			items = append(items, fmt.Sprintf("%s  modified %s", short(m.Path), m.ModTime.Format("2006-01-02 15:04")))
		}
	}
	if len(items) == 0 {
		return nil
	}
	return []diag.Finding{{
		ID: "recent-changes", Title: fmt.Sprintf("%d file(s) changed since %s", len(items), cutoff.Format("2006-01-02")),
		Severity: diag.SevInfo, Detail: "Recent edits are the first place to look when behavior shifted 'this week'.",
		Items: items, Fix: "If the regression lines up with one of these timestamps, start the bisect there.",
	}}
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
