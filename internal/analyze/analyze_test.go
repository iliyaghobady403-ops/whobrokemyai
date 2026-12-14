package analyze

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/claude"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

func loadFixture(t *testing.T) *claude.Install {
	t.Helper()
	root := filepath.Join("..", "..", "testdata", "fixture")
	in, err := claude.Discover(claude.Options{
		Home:    filepath.Join(root, "home"),
		Project: filepath.Join(root, "project"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return in
}

func TestRunFindsConflictsAndDupes(t *testing.T) {
	in := loadFixture(t)
	d := Run(in, Default())
	if len(d.Skills) < 4 {
		t.Fatalf("skills=%d", len(d.Skills))
	}
	ids := map[string]bool{}
	for _, f := range d.Findings {
		ids[f.ID] = true
	}
	if !ids["dup-design-ui"] {
		t.Fatalf("missing duplicate finding; have %v", keys(ids))
	}
	foundOverlap := false
	for id := range ids {
		if strings.HasPrefix(id, "overlap-") {
			foundOverlap = true
		}
	}
	if !foundOverlap {
		t.Fatalf("expected overlap finding; have %v", keys(ids))
	}
	foundConflict := false
	for id := range ids {
		if strings.HasPrefix(id, "conflict-") {
			foundConflict = true
		}
	}
	if !foundConflict {
		t.Fatalf("expected instruction conflict; have %v", keys(ids))
	}
	foundBloat := false
	for id := range ids {
		if strings.HasPrefix(id, "bloat-desc-") {
			foundBloat = true
		}
	}
	if !foundBloat {
		t.Fatalf("expected bloat finding; have %v", keys(ids))
	}
	if d.Headline == "" {
		t.Fatal("empty headline")
	}
	high, _, _ := d.Counts()
	if high == 0 {
		t.Fatal("expected high-severity findings")
	}
}

func TestBaselineDrift(t *testing.T) {
	in := loadFixture(t)
	b := Snapshot(in, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	// Simulate a removed skill by deleting from baseline expectation:
	// just compare against a baseline missing one name.
	b.SkillNames = b.SkillNames[:len(b.SkillNames)-1]
	findings := DriftFindings(in, b)
	found := false
	for _, f := range findings {
		if f.ID == "drift-added" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected drift-added; got %#v", findings)
	}
}

func TestJaccard(t *testing.T) {
	a := []string{"frontend", "ui", "components", "layouts"}
	b := []string{"frontend", "ui", "components", "color"}
	j := jaccard(a, b)
	if j < 0.5 {
		t.Fatalf("j=%v", j)
	}
	if jaccard(nil, a) != 0 {
		t.Fatal("empty")
	}
}

func TestDuplicateSeverity(t *testing.T) {
	skills := []diag.Skill{
		{Name: "x", Path: "/a", Scope: diag.ScopeUser},
		{Name: "x", Path: "/b", Scope: diag.ScopePlugin, Plugin: "p"},
	}
	f := DuplicateSkills(skills)
	if len(f) != 1 || f[0].Severity != diag.SevHigh {
		t.Fatalf("%#v", f)
	}
}

func keys(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
