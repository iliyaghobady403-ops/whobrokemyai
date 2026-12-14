// Package report renders a Diagnosis as terminal text or a single-file HTML
// page. The look is intentionally plain and tool-like — no emoji, no gradient
// banners — per the anti-ai-look design rules.
package report

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/version"
)

// Options controls terminal rendering.
type Options struct {
	NoColor bool
	Width   int
}

// WriteTerminal prints a compact, scannable diagnosis to w.
func WriteTerminal(w io.Writer, d diag.Diagnosis, opt Options) error {
	if opt.Width <= 0 {
		opt.Width = 72
	}
	c := palette(opt.NoColor)
	line := strings.Repeat("─", opt.Width)

	fmt.Fprintf(w, "%sWhoBrokeMyAI%s  v%s  ·  %s\n", c.bold, c.reset, version.Version, version.Slogan)
	fmt.Fprintf(w, "created by %s (%s)\n", version.Creator, version.CreatorURL)
	fmt.Fprintf(w, "%s\n", line)
	fmt.Fprintf(w, "target   %s\n", d.TargetAgent)
	fmt.Fprintf(w, "scanned  %s\n", d.GeneratedAt.Format(time.RFC3339))
	if len(d.ConfigDirs) > 0 {
		fmt.Fprintf(w, "dirs     %s\n", strings.Join(d.ConfigDirs, ", "))
	}
	fmt.Fprintf(w, "%s\n\n", line)

	fmt.Fprintf(w, "%sSummary%s\n", c.bold, c.reset)
	for _, m := range d.Metrics {
		fmt.Fprintf(w, "  %-32s %s%s%s\n", m.Label, c.sev(m.Severity), m.Value, c.reset)
	}
	fmt.Fprintf(w, "\n%s%s%s\n\n", c.bold, d.Headline, c.reset)

	if len(d.Findings) == 0 {
		fmt.Fprintf(w, "No findings.\n")
		return nil
	}
	fmt.Fprintf(w, "%sFindings%s\n", c.bold, c.reset)
	for i, f := range d.Findings {
		fmt.Fprintf(w, "\n  %s[%s]%s %s\n", c.sev(f.Severity), strings.ToUpper(f.Severity.String()), c.reset, f.Title)
		if f.Detail != "" {
			fmt.Fprintf(w, "      %s\n", wrap(f.Detail, opt.Width-6, "      "))
		}
		for _, it := range f.Items {
			fmt.Fprintf(w, "        · %s\n", it)
		}
		if f.Fix != "" {
			fmt.Fprintf(w, "      %sFix%s  %s\n", c.dim, c.reset, wrap(f.Fix, opt.Width-10, "           "))
		}
		if i == len(d.Findings)-1 {
			fmt.Fprintln(w)
		}
	}
	fmt.Fprintf(w, "%s\n", line)
	fmt.Fprintf(w, "next: whobrokemyai bisect          # plan a skill bisection (free)\n")
	fmt.Fprintf(w, "      whobrokemyai baseline save   # lock a known-good snapshot\n")
	fmt.Fprintf(w, "      whobrokemyai report --html -o report.html\n")
	return nil
}

type colors struct {
	bold, dim, red, amber, green, reset string
}

func (c colors) sev(s diag.Severity) string {
	switch s {
	case diag.SevHigh:
		return c.red
	case diag.SevWarn:
		return c.amber
	case diag.SevOK:
		return c.green
	default:
		return c.dim
	}
}

func palette(noColor bool) colors {
	if noColor {
		return colors{}
	}
	return colors{
		bold:  "\x1b[1m",
		dim:   "\x1b[2m",
		red:   "\x1b[31m",
		amber: "\x1b[33m",
		green: "\x1b[32m",
		reset: "\x1b[0m",
	}
}

func wrap(s string, width int, pad string) string {
	if width < 20 {
		return s
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return s
	}
	var b strings.Builder
	line := words[0]
	for _, w := range words[1:] {
		if len(line)+1+len(w) > width {
			b.WriteString(line)
			b.WriteByte('\n')
			b.WriteString(pad)
			line = w
		} else {
			line += " " + w
		}
	}
	b.WriteString(line)
	return b.String()
}
