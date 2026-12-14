package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
)

func sample() diag.Diagnosis {
	return diag.Diagnosis{
		GeneratedAt: time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC),
		Tool:        "whobrokemyai",
		TargetAgent: "Claude Code",
		ConfigDirs:  []string{"/home/u/.claude"},
		Headline:    "1 likely culprit(s) found.",
		Creator:     "@qyyur",
		Metrics: []diag.Metric{
			{Label: "Installed skills", Value: "5", Severity: diag.SevInfo},
			{Label: "Conflicting / duplicate skills", Value: "1", Severity: diag.SevHigh},
		},
		Findings: []diag.Finding{{
			ID: "dup-x", Title: "Duplicate skill name \"x\"", Severity: diag.SevHigh,
			Detail: "Same skill name defined more than once.",
			Items:  []string{"/a", "/b"},
			Fix:    "Keep one definition.",
		}},
		BloatTokens:    100,
		TotalCtxTokens: 2000,
	}
}

func TestWriteTerminal(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteTerminal(&buf, sample(), Options{NoColor: true}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"WhoBrokeMyAI", "@qyyur", "Duplicate skill", "Summary", "Fix"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
}

func TestWriteHTML(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteHTML(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"WhoBrokeMyAI", "@qyyur", "t.me/qyyur", "Duplicate skill", "IBM Plex Sans", "sev-high"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Contains(out, "purple") || strings.Contains(out, "gradient") {
		t.Fatal("AI-look palette leaked")
	}
}
