package claude

import (
	"path/filepath"
	"testing"
)

func TestDiscoverFixture(t *testing.T) {
	root := filepath.Join("..", "..", "testdata", "fixture")
	in, err := Discover(Options{
		Home:    filepath.Join(root, "home"),
		Project: filepath.Join(root, "project"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(in.Skills) < 4 {
		t.Fatalf("expected >=4 skills, got %d", len(in.Skills))
	}
	names := map[string]int{}
	for _, s := range in.Skills {
		names[s.Name]++
		if s.DescChars == 0 && s.Name != "" {
			t.Errorf("skill %s has empty description", s.Name)
		}
	}
	if names["design-ui"] < 2 {
		t.Fatalf("expected duplicate design-ui, got %d", names["design-ui"])
	}
	if len(in.ClaudeMD) < 2 {
		t.Fatalf("expected >=2 CLAUDE.md, got %d", len(in.ClaudeMD))
	}
	if len(in.Settings) < 1 {
		t.Fatal("expected settings.json")
	}
}

func TestParseSkill(t *testing.T) {
	name, desc, body := parseSkill("---\nname: foo\ndescription: Bar baz\n---\n# Body\n", "fallback")
	if name != "foo" || desc != "Bar baz" || body == "" {
		t.Fatalf("got name=%q desc=%q body=%q", name, desc, body)
	}
}

func TestTokenize(t *testing.T) {
	toks := Tokenize("Use when designing frontend UI components and layouts")
	if len(toks) < 3 {
		t.Fatalf("too few tokens: %v", toks)
	}
	for _, w := range toks {
		if w == "use" || w == "when" || w == "and" {
			t.Fatalf("stop word leaked: %v", toks)
		}
	}
}
