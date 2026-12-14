package report

import (
	"fmt"
	"html"
	"io"
	"strings"
	"time"

	"github.com/iliyaghobady403-ops/whobrokemyai/internal/diag"
	"github.com/iliyaghobady403-ops/whobrokemyai/internal/version"
)

// WriteHTML emits a single-file, self-contained report. Palette and type are
// chosen for a diagnostic tool (ink on paper, ink accent, IBM Plex / Source
// Serif) — deliberately not a purple-gradient SaaS landing page.
func WriteHTML(w io.Writer, d diag.Diagnosis) error {
	high, warn, info := d.Counts()
	_, _ = high, info

	var findings strings.Builder
	for _, f := range d.Findings {
		findings.WriteString(renderFinding(f))
	}
	var metrics strings.Builder
	for _, m := range d.Metrics {
		metrics.WriteString(fmt.Sprintf(
			`<tr><th scope="row">%s</th><td class="sev-%s">%s</td></tr>
`,
			html.EscapeString(m.Label), m.Severity.String(), html.EscapeString(m.Value),
		))
	}

	_, err := fmt.Fprintf(w, htmlTmpl,
		html.EscapeString(version.Slogan),
		html.EscapeString(version.Version),
		html.EscapeString(d.TargetAgent),
		html.EscapeString(d.GeneratedAt.Format(time.RFC3339)),
		html.EscapeString(strings.Join(d.ConfigDirs, ", ")),
		metrics.String(),
		html.EscapeString(d.Headline),
		high, warn, info,
		findings.String(),
		html.EscapeString(version.CreatorURL),
		html.EscapeString(version.Creator),
		html.EscapeString(version.Repo),
	)
	return err
}

func renderFinding(f diag.Finding) string {
	var items strings.Builder
	if len(f.Items) > 0 {
		items.WriteString("<ul class=\"items\">")
		for _, it := range f.Items {
			items.WriteString("<li><code>")
			items.WriteString(html.EscapeString(it))
			items.WriteString("</code></li>")
		}
		items.WriteString("</ul>")
	}
	fix := ""
	if f.Fix != "" {
		fix = "<p class=\"fix\"><span>Fix</span> " + html.EscapeString(f.Fix) + "</p>"
	}
	return fmt.Sprintf(`
<article class="finding sev-%s">
  <header>
    <span class="badge">%s</span>
    <h3>%s</h3>
  </header>
  <p class="detail">%s</p>
  %s
  %s
</article>
`, f.Severity.String(), strings.ToUpper(f.Severity.String()),
		html.EscapeString(f.Title),
		html.EscapeString(f.Detail),
		items.String(),
		fix,
	)
}

// Design decisions (anti-ai-look):
//   - Palette from a paper-on-desk diagnostic tool: warm off-white, ink black,
//     a single vermillion accent for high severity. No purple gradients.
//   - Type: IBM Plex Sans for UI + Source Serif 4 for the title — a tool face
//     with a readable display, not Inter-everywhere.
//   - Layout: left-aligned single column, table for metrics, stacked findings.
//     No hero with three feature cards.
const htmlTmpl = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>WhoBrokeMyAI report</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@400;500;600&family=Source+Serif+4:opsz,wght@8..60,600&display=swap" rel="stylesheet">
<style>
:root{
  --ink:#1c1917; --ink-2:#44403c; --muted:#78716c;
  --paper:#f7f3ee; --panel:#fffdf9; --line:#e7e0d6;
  --high:#b42318; --warn:#a16207; --info:#57534e; --ok:#166534;
  --accent:#9a3412;
  --radius:6px;
  --pad:24px;
  --max:880px;
}
*{box-sizing:border-box}
html,body{margin:0;padding:0;background:var(--paper);color:var(--ink);
  font-family:"IBM Plex Sans",system-ui,sans-serif;font-size:16px;line-height:1.55}
body{padding:32px 24px 64px}
.wrap{max-width:var(--max);margin:0 auto}
header.top{border-bottom:1px solid var(--line);padding-bottom:24px;margin-bottom:32px}
header.top .mark{font-family:"Source Serif 4",Georgia,serif;font-size:28px;font-weight:600;
  letter-spacing:-0.02em;line-height:1.15;margin:0 0 8px}
header.top .slogan{color:var(--ink-2);margin:0 0 16px;font-size:15px}
header.top .meta{display:grid;grid-template-columns:120px 1fr;gap:4px 16px;
  font-size:13px;color:var(--muted)}
header.top .meta b{color:var(--ink-2);font-weight:500}
h2{font-size:13px;font-weight:600;letter-spacing:0.04em;text-transform:uppercase;
  color:var(--muted);margin:32px 0 12px}
table.metrics{width:100%%;border-collapse:collapse;background:var(--panel);
  border:1px solid var(--line);border-radius:var(--radius);overflow:hidden}
table.metrics th,table.metrics td{padding:10px 14px;text-align:left;border-bottom:1px solid var(--line);
  font-size:14px}
table.metrics tr:last-child th,table.metrics tr:last-child td{border-bottom:0}
table.metrics th{font-weight:500;color:var(--ink-2);width:60%%}
table.metrics td{font-variant-numeric:tabular-nums;font-weight:600}
.sev-high{color:var(--high)} .sev-warn{color:var(--warn)}
.sev-info{color:var(--info)} .sev-ok{color:var(--ok)}
.headline{margin:20px 0 0;padding:14px 16px;background:var(--panel);
  border-left:3px solid var(--accent);font-size:15px}
.counts{display:flex;gap:16px;margin:16px 0 0;font-size:13px;color:var(--muted)}
.counts strong{color:var(--ink);font-weight:600}
.finding{background:var(--panel);border:1px solid var(--line);border-radius:var(--radius);
  padding:16px 18px;margin:12px 0}
.finding header{display:flex;align-items:baseline;gap:10px;margin:0 0 8px}
.finding h3{margin:0;font-size:15px;font-weight:600;line-height:1.35}
.badge{font-size:11px;font-weight:600;letter-spacing:0.04em;padding:2px 7px;
  border-radius:999px;border:1px solid currentColor}
.finding.sev-high .badge{color:var(--high)}
.finding.sev-warn .badge{color:var(--warn)}
.finding.sev-info .badge{color:var(--info)}
.finding .detail{margin:0 0 8px;color:var(--ink-2);font-size:14px}
.finding .items{margin:0 0 8px;padding:0 0 0 18px;font-size:13px}
.finding .items code{font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:12px;
  color:var(--ink-2);word-break:break-all}
.finding .fix{margin:8px 0 0;font-size:13px;color:var(--ink)}
.finding .fix span{font-weight:600;color:var(--accent);margin-right:6px}
footer{margin-top:48px;padding-top:16px;border-top:1px solid var(--line);
  font-size:12px;color:var(--muted);display:flex;justify-content:space-between;gap:16px;flex-wrap:wrap}
footer a{color:var(--accent);text-decoration:none}
footer a:hover{text-decoration:underline}
@media (max-width:560px){
  body{padding:20px 16px 48px}
  header.top .mark{font-size:24px}
  header.top .meta{grid-template-columns:1fr}
}
</style>
</head>
<body>
<main class="wrap">
  <header class="top">
    <p class="mark">WhoBrokeMyAI</p>
    <p class="slogan">%s</p>
    <div class="meta">
      <b>Version</b><span>%s</span>
      <b>Target</b><span>%s</span>
      <b>Scanned</b><span>%s</span>
      <b>Config</b><span>%s</span>
    </div>
  </header>

  <h2>Summary</h2>
  <table class="metrics">%s</table>
  <p class="headline">%s</p>
  <p class="counts">
    <span><strong>%d</strong> high</span>
    <span><strong>%d</strong> warn</span>
    <span><strong>%d</strong> info</span>
  </p>

  <h2>Findings</h2>
  %s

  <footer>
    <span>Created by <a href="%s">%s</a></span>
    <span><a href="%s">github.com/iliyaghobady403-ops/whobrokemyai</a></span>
  </footer>
</main>
</body>
</html>
`
