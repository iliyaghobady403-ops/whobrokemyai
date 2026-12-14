package bisect

import (
	"testing"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

type scripted struct {
	bad map[string]bool
	n   int
}

func (s *scripted) Check(enabled []Suspect) (CheckResult, error) {
	s.n++
	for _, e := range enabled {
		if s.bad[e.Name] {
			return CheckResult{OK: false, Detail: "still broken"}, nil
		}
	}
	return CheckResult{OK: true, Detail: "ok"}, nil
}

func TestSearchFindsMinimal(t *testing.T) {
	all := []Suspect{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"}, {Name: "e"}}
	chk := &scripted{bad: map[string]bool{"c": true}}
	res, err := Search(all, chk, Options{Live: true, MaxSteps: 40})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.MinimalBad) != 1 || res.MinimalBad[0].Name != "c" {
		t.Fatalf("got %#v after %d steps", res.MinimalBad, res.Steps)
	}
	if res.Steps == 0 {
		t.Fatal("no steps")
	}
}

func TestSearchInteraction(t *testing.T) {
	// Bad only when BOTH b and d are present.
	all := []Suspect{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"}}
	chk := CheckerFunc(func(enabled []Suspect) (CheckResult, error) {
		have := map[string]bool{}
		for _, e := range enabled {
			have[e.Name] = true
		}
		if have["b"] && have["d"] {
			return CheckResult{OK: false}, nil
		}
		return CheckResult{OK: true}, nil
	})
	res, err := Search(all, chk, Options{Live: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.MinimalBad) != 2 {
		t.Fatalf("expected 2, got %#v", res.MinimalBad)
	}
}

func TestDryRunPlan(t *testing.T) {
	all := []Suspect{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	res, err := Search(all, nil, Options{Live: false})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Plan) < 2 {
		t.Fatalf("plan=%d", len(res.Plan))
	}
	out := FormatPlan(res)
	if out == "" {
		t.Fatal("empty plan text")
	}
}

func TestFromFindings(t *testing.T) {
	skills := []diag.Skill{
		{Name: "design-ui", Path: "/x"},
		{Name: "other", Path: "/y"},
	}
	findings := []diag.Finding{{
		ID: "dup-design-ui", Title: `Duplicate skill name "design-ui"`, Severity: diag.SevHigh,
		Items: []string{"/x"},
	}}
	s := FromFindings(findings, skills)
	if len(s) != 1 || s[0].Name != "design-ui" {
		t.Fatalf("%#v", s)
	}
}

func TestRenameDisabler(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) string {
		p := dir + "/" + name + "/SKILL.md"
		_ = mkdirAll(dir + "/" + name)
		if err := writeFile(p, "---\nname: "+name+"\n---\n"); err != nil {
			t.Fatal(err)
		}
		return p
	}
	pa := write("a")
	pb := write("b")
	all := []Suspect{{Name: "a", Path: pa}, {Name: "b", Path: pb}}
	d := &RenameDisabler{}
	restore, err := d.Apply(all, []Suspect{{Name: "a", Path: pa}})
	if err != nil {
		t.Fatal(err)
	}
	if fileExists(pb) {
		t.Fatal("b should be disabled")
	}
	if !fileExists(pa) {
		t.Fatal("a should remain")
	}
	if err := restore(); err != nil {
		t.Fatal(err)
	}
	if !fileExists(pb) {
		t.Fatal("b should be restored")
	}
}

// tiny helpers to avoid importing os in every assert
func mkdirAll(p string) error     { return _mkdir(p) }
func writeFile(p, c string) error { return _write(p, c) }
func fileExists(p string) bool    { return _exists(p) }
