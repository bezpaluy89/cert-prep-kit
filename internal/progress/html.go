package progress

import (
	"fmt"
	"html"
	"html/template"
	"io"
	"strings"
)

// Chart geometry shared by the SVG builders.
const (
	chartW     = 640
	targetPct  = 80 // pass-signal reference line
	barH       = 18
	barGap     = 14
	labelW     = 250
	valueW     = 90
	plotPadTop = 8
)

func esc(s string) string { return html.EscapeString(s) }

// hbarPath draws a horizontal bar anchored at x0 with a 4px rounded data end.
func hbarPath(x0, y, w, h float64) string {
	if w < 4 {
		return fmt.Sprintf(`M%.1f %.1fh%.1fv%.1fh%.1fz`, x0, y, w, h, -w)
	}

	r := 4.0

	return fmt.Sprintf(`M%.1f %.1fh%.1fa%.0f %.0f 0 0 1 %.0f %.0fv%.1fa%.0f %.0f 0 0 1 %.0f %.0fh%.1fz`,
		x0, y, w-r, r, r, r, r, h-2*r, r, r, -r, r, -(w - r))
}

// vbarPath draws a vertical bar anchored at the baseline with a 4px rounded top.
func vbarPath(x, base, w, h float64) string {
	if h < 4 {
		return fmt.Sprintf(`M%.1f %.1fv%.1fh%.1fv%.1fz`, x, base, -h, w, h)
	}

	r := 4.0

	return fmt.Sprintf(`M%.1f %.1fv%.1fa%.0f %.0f 0 0 1 %.0f %.0fh%.1fa%.0f %.0f 0 0 1 %.0f %.0fv%.1fz`,
		x, base, -(h - r), r, r, r, -r, w-2*r, r, r, r, r, h-r)
}

// domainChart: one bar per domain, 30-day accuracy, with the 80% target line.
func domainChart(s Summary) template.HTML {
	n := len(s.Domains)
	if n == 0 {
		return ""
	}

	h := plotPadTop + n*(barH+barGap) + 20
	plotW := float64(chartW - labelW - valueW)
	x := func(p float64) float64 { return float64(labelW) + plotW*p/100 }

	b := &strings.Builder{}
	fmt.Fprintf(b, `<svg viewBox="0 0 %d %d" role="img" aria-label="Accuracy by domain over the last 30 days">`, chartW, h)

	for _, g := range []float64{0, 50, 100} {
		fmt.Fprintf(b, `<line class="grid" x1="%.1f" x2="%.1f" y1="%d" y2="%d"/>`, x(g), x(g), plotPadTop-4, h-18)
		fmt.Fprintf(b, `<text class="axis" x="%.1f" y="%d" text-anchor="middle">%.0f%%</text>`, x(g), h-4, g)
	}

	fmt.Fprintf(b, `<line class="target" x1="%.1f" x2="%.1f" y1="%d" y2="%d"/>`, x(targetPct), x(targetPct), plotPadTop-4, h-18)
	fmt.Fprintf(b, `<text class="axis" x="%.1f" y="%d" text-anchor="middle">target %d%%</text>`, x(targetPct), h-4, targetPct)

	for i, d := range s.Domains {
		y := float64(plotPadTop + i*(barH+barGap))
		label := fmt.Sprintf("%s %s · %.0f%%", d.ID, truncate(d.Name, 28), d.Weight)

		fmt.Fprintf(b, `<text class="label" x="0" y="%.1f">%s</text>`, y+barH-5, esc(label))

		p, ok := d.Month.Pct()
		tip := fmt.Sprintf("%s %s: %s in the last 30 days, %s all time", d.ID, d.Name, pct(d.Month), pct(d.All))

		fmt.Fprintf(b, `<g><title>%s</title><rect class="hit" x="0" y="%.1f" width="%d" height="%d"/>`, esc(tip), y-barGap/2, chartW, barH+barGap)

		if ok {
			fmt.Fprintf(b, `<path class="bar" d="%s"/>`, hbarPath(x(0), y, plotW*p/100, barH))
			fmt.Fprintf(b, `<text class="value" x="%.1f" y="%.1f">%.0f%% <tspan class="muted">n=%d</tspan></text>`, x(100)+8, y+barH-5, p, d.Month.Total)
		} else {
			fmt.Fprintf(b, `<text class="muted" x="%.1f" y="%.1f">no answers yet</text>`, x(0)+6, y+barH-5)
		}

		b.WriteString(`</g>`)
	}

	b.WriteString(`</svg>`)

	return template.HTML(b.String())
}

// weeklyChart: overall accuracy per ISO week, last 12 weeks.
func weeklyChart(s Summary) template.HTML {
	weeks := s.Weekly

	if len(weeks) > 12 {
		weeks = weeks[len(weeks)-12:]
	}

	if len(weeks) == 0 {
		return ""
	}

	const h, left, right, top, bottom = 220, 40, 16, 12, 28
	plotW := float64(chartW - left - right)
	plotH := float64(h - top - bottom)
	x := func(i int) float64 {
		if len(weeks) == 1 {
			return left + plotW/2
		}

		return left + plotW*float64(i)/float64(len(weeks)-1)
	}

	y := func(p float64) float64 { return top + plotH*(1-p/100) }

	b := &strings.Builder{}

	fmt.Fprintf(b, `<svg viewBox="0 0 %d %d" role="img" aria-label="Weekly accuracy">`, chartW, h)

	for _, g := range []float64{0, 50, 100} {
		fmt.Fprintf(b, `<line class="grid" x1="%d" x2="%d" y1="%.1f" y2="%.1f"/>`, left, chartW-right, y(g), y(g))
		fmt.Fprintf(b, `<text class="axis" x="%d" y="%.1f" text-anchor="end">%.0f%%</text>`, left-6, y(g)+4, g)
	}

	fmt.Fprintf(b, `<line class="target" x1="%d" x2="%d" y1="%.1f" y2="%.1f"/>`, left, chartW-right, y(targetPct), y(targetPct))

	var pts []string
	for i, w := range weeks {
		p, _ := w.Pct()
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", x(i), y(p)))
	}

	if len(pts) > 1 {
		fmt.Fprintf(b, `<polyline class="line" points="%s"/>`, strings.Join(pts, " "))
	}

	for i, w := range weeks {
		p, _ := w.Pct()
		tip := fmt.Sprintf("Week of %s: %.0f%% correct, %d questions", w.Start.Format("Jan 2"), p, w.Total)

		fmt.Fprintf(b, `<g><title>%s</title><circle class="hit" cx="%.1f" cy="%.1f" r="14"/><circle class="dot" cx="%.1f" cy="%.1f" r="4.5"/></g>`,
			esc(tip), x(i), y(p), x(i), y(p))

		if i == 0 || i == len(weeks)-1 || len(weeks) <= 6 {
			fmt.Fprintf(b, `<text class="axis" x="%.1f" y="%d" text-anchor="middle">%s</text>`, x(i), h-8, w.Start.Format("Jan 2"))
		}
	}

	last := weeks[len(weeks)-1]
	if p, ok := last.Pct(); ok {
		fmt.Fprintf(b, `<text class="value" x="%.1f" y="%.1f" text-anchor="end">%.0f%%</text>`, x(len(weeks)-1)-8, y(p)-10, p)
	}

	b.WriteString(`</svg>`)

	return template.HTML(b.String())
}

// queueChart: open mistakes per Leitner box.
func queueChart(s Summary) template.HTML {
	const h, top, bottom, bw = 170, 22, 26, 56

	max := 0
	for _, k := range BoxOrder {
		if s.Queue.Boxes[k] > max {
			max = s.Queue.Boxes[k]
		}
	}

	if max == 0 {
		return ""
	}

	plotH := float64(h - top - bottom)
	step := float64(chartW) / float64(len(BoxOrder))
	labels := map[string]string{"1": "Box 1 · 1 day", "2": "Box 2 · 3 days", "3": "Box 3 · 7 days", "4": "Box 4 · 14 days", "done": "Resolved"}

	b := &strings.Builder{}
	fmt.Fprintf(b, `<svg viewBox="0 0 %d %d" role="img" aria-label="Mistakes per review box">`, chartW, h)

	base := float64(h - bottom)
	fmt.Fprintf(b, `<line class="grid" x1="0" x2="%d" y1="%.1f" y2="%.1f"/>`, chartW, base, base)

	for i, k := range BoxOrder {
		n := s.Queue.Boxes[k]
		cx := step*float64(i) + step/2
		bh := plotH * float64(n) / float64(max)
		tip := fmt.Sprintf("%s: %d mistakes", labels[k], n)

		fmt.Fprintf(b, `<g><title>%s</title><rect class="hit" x="%.1f" y="0" width="%.1f" height="%d"/>`, esc(tip), step*float64(i), step, h)

		if n > 0 {
			fmt.Fprintf(b, `<path class="bar" d="%s"/>`, vbarPath(cx-bw/2, base, bw, bh))
		}

		fmt.Fprintf(b, `<text class="value" x="%.1f" y="%.1f" text-anchor="middle">%d</text>`, cx, base-bh-6, n)
		fmt.Fprintf(b, `<text class="axis" x="%.1f" y="%d" text-anchor="middle">%s</text>`, cx, h-8, esc(labels[k]))

		b.WriteString(`</g>`)
	}

	b.WriteString(`</svg>`)

	return template.HTML(b.String())
}

type tile struct{ Label, Value, Note string }

type page struct {
	Title, Generated string
	Tiles            []tile
	Domains          template.HTML
	Weekly           template.HTML
	Queue            template.HTML
	S                Summary
	Pct              func(Tally) string
	Conf             func(float64) string
	CalibOrder       []string
}

// WriteHTML renders a self-contained dashboard page.
func WriteHTML(w io.Writer, s Summary) error {
	tiles := []tile{
		{"Objectives done", fmt.Sprintf("%d / %d", s.Overall.Done, s.Overall.Objectives), fmt.Sprintf("%d learning", s.Overall.Learning)},
		{"Accuracy, 30 days", orDash(s.Overall.Month), fmt.Sprintf("%d questions", s.Overall.Month.Total)},
	}

	if s.Coverage > 0 {
		tiles = append(tiles, tile{"Weighted by exam", fmt.Sprintf("%.0f%%", s.WeightedMonth), fmt.Sprintf("covers %.0f%% of the weight", s.Coverage)})
	}

	tiles = append(tiles, tile{"Mistakes to review", fmt.Sprintf("%d", s.Queue.Overdue+s.Queue.DueToday), fmt.Sprintf("%d overdue · %d more this week", s.Queue.Overdue, s.Queue.DueWeek)})

	if n := len(s.Mocks); n > 0 {
		tiles = append(tiles, tile{"Last mock", orDash(s.Mocks[n-1].Tally), s.Mocks[n-1].Date.Format("Jan 2")})
	}

	p := page{
		Title:     strings.ToUpper(s.CertID) + " progress",
		Generated: s.Now.Format("2006-01-02 15:04"),
		Tiles:     tiles,
		Domains:   domainChart(s),
		Weekly:    weeklyChart(s),
		Queue:     queueChart(s),
		S:         s,
		Pct:       pct,
		Conf: func(f float64) string {
			if f == 0 {
				return "-"
			}
			return fmt.Sprintf("%.1f", f)
		},
		CalibOrder: []string{"sure", "unsure", "guessed"},
	}

	return pageTmpl.Execute(w, p)
}

func orDash(t Tally) string {
	if p, ok := t.Pct(); ok {
		return fmt.Sprintf("%.0f%%", p)
	}

	return "-"
}

var pageTmpl = template.Must(template.New("page").Funcs(template.FuncMap{
	"calib": func(m map[string]Tally, k string) *Tally {
		if t, ok := m[k]; ok {
			return &t
		}
		return nil
	},
	"dom":  func(m map[string]Tally, k string) Tally { return m[k] },
	"pctp": func(t *Tally) string { return pct(*t) },
}).Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<style>
:root {
  color-scheme: light;
  --page: #f7f7f7; --surface-1: #ffffff; --border: #e3e3e3;
  --text-primary: #191919; --text-secondary: #666666;
  --grid: #e6e6e6; --series-1: #257de0;
}
@media (prefers-color-scheme: dark) {
  :root:where(:not([data-theme="light"])) {
    color-scheme: dark;
    --page: #111111; --surface-1: #191919; --border: #2e2e2e;
    --text-primary: #efefef; --text-secondary: #9c9c9c;
    --grid: #2f2f2f; --series-1: #338ced;
  }
}
:root[data-theme="dark"] {
  color-scheme: dark;
  --page: #111111; --surface-1: #191919; --border: #2e2e2e;
  --text-primary: #efefef; --text-secondary: #9c9c9c;
  --grid: #2f2f2f; --series-1: #338ced;
}
* { box-sizing: border-box; }
body { margin: 0; background: var(--page); color: var(--text-primary);
  font: 15px/1.5 -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; }
main { max-width: 760px; margin: 0 auto; padding: 24px 16px 48px; }
h1 { font-size: 22px; margin: 0 0 4px; }
h2 { font-size: 16px; margin: 0 0 12px; }
.muted, .sub { color: var(--text-secondary); }
.sub { margin: 0 0 20px; font-size: 13px; }
.tiles { display: grid; grid-template-columns: repeat(auto-fit, minmax(140px, 1fr)); gap: 12px; margin-bottom: 16px; }
.tile, section { background: var(--surface-1); border: 1px solid var(--border); border-radius: 10px; }
.tile { padding: 12px 14px; }
.tile .k { font-size: 12px; color: var(--text-secondary); }
.tile .v { font-size: 24px; font-weight: 600; font-variant-numeric: tabular-nums; }
.tile .n { font-size: 12px; color: var(--text-secondary); }
section { padding: 16px; margin-bottom: 16px; overflow-x: auto; }
svg { width: 100%; height: auto; display: block; }
svg text { font-size: 12px; fill: var(--text-primary); }
svg .axis, svg .muted { fill: var(--text-secondary); font-size: 11px; }
svg .value { font-variant-numeric: tabular-nums; paint-order: stroke; stroke: var(--surface-1); stroke-width: 4px; stroke-linejoin: round; }
svg .grid { stroke: var(--grid); stroke-width: 1; }
svg .target { stroke: var(--text-secondary); stroke-width: 1; stroke-dasharray: 4 3; }
svg .bar { fill: var(--series-1); }
svg .line { fill: none; stroke: var(--series-1); stroke-width: 2; stroke-linejoin: round; }
svg .dot { fill: var(--series-1); stroke: var(--surface-1); stroke-width: 2; }
svg .hit { fill: transparent; }
svg g:hover .bar, svg g:hover .dot { opacity: .8; }
table { width: 100%; border-collapse: collapse; font-size: 13px; font-variant-numeric: tabular-nums; }
th, td { text-align: left; padding: 6px 8px; border-bottom: 1px solid var(--border); white-space: nowrap; }
th { color: var(--text-secondary); font-weight: 500; }
details { margin-top: 12px; }
summary { cursor: pointer; color: var(--text-secondary); font-size: 13px; }
.empty { color: var(--text-secondary); font-size: 13px; margin: 0; }
</style>
</head>
<body>
<main>
<h1>{{.Title}}</h1>
<p class="sub">Generated {{.Generated}} from your study data. Dashed line: the 80% pass signal.</p>

<div class="tiles">
{{range .Tiles}}<div class="tile"><div class="k">{{.Label}}</div><div class="v">{{.Value}}</div><div class="n">{{.Note}}</div></div>
{{end}}</div>

<section>
<h2>Accuracy by domain, last 30 days</h2>
{{if .Domains}}{{.Domains}}{{else}}<p class="empty">No domains found in cert.md.</p>{{end}}
<details><summary>Table view</summary>
<table><thead><tr><th>Domain</th><th>Weight</th><th>Done</th><th>Confidence</th><th>7 days</th><th>30 days</th><th>All time</th></tr></thead><tbody>
{{range .S.Domains}}<tr><td>{{.ID}} {{.Name}}</td><td>{{printf "%.0f%%" .Weight}}</td><td>{{.Done}}/{{.Objectives}}</td><td>{{call $.Conf .AvgConfidence}}</td><td>{{call $.Pct .Week}}</td><td>{{call $.Pct .Month}}</td><td>{{call $.Pct .All}}</td></tr>
{{end}}</tbody></table></details>
</section>

<section>
<h2>Weekly accuracy</h2>
{{if .Weekly}}{{.Weekly}}
<details><summary>Table view</summary>
<table><thead><tr><th>Week of</th><th>Questions</th><th>Correct</th></tr></thead><tbody>
{{range .S.Weekly}}<tr><td>{{.Start.Format "2006-01-02"}}</td><td>{{.Total}}</td><td>{{call $.Pct .Tally}}</td></tr>
{{end}}</tbody></table></details>
{{else}}<p class="empty">No answered questions yet. Run /cert-quiz.</p>{{end}}
</section>

<section>
<h2>Mistake review queue</h2>
{{if .Queue}}{{.Queue}}{{else}}<p class="empty">No mistakes logged yet.</p>{{end}}
<p class="muted">{{.S.Queue.Open}} open · {{.S.Queue.Overdue}} overdue · {{.S.Queue.DueToday}} due today · {{.S.Queue.DueWeek}} due in the next 7 days{{if .S.Queue.TopTags}} · most frequent: {{range $i, $t := .S.Queue.TopTags}}{{if $i}}, {{end}}{{$t.Tag}} ×{{$t.Count}}{{end}}{{end}}</p>
</section>

<section>
<h2>Confidence calibration</h2>
{{if .S.Calibration}}<table><thead><tr><th>You said</th><th>Answers</th><th>Actually correct</th></tr></thead><tbody>
{{range .CalibOrder}}{{$k := .}}{{with calib $.S.Calibration $k}}<tr><td>{{$k}}</td><td>{{.Total}}</td><td>{{pctp .}}</td></tr>{{end}}
{{end}}</tbody></table>
<p class="muted">"Sure" answers should be right almost always. If they aren't, those topics are blind spots.</p>
{{else}}<p class="empty">No answers with a confidence rating yet.</p>{{end}}
</section>

<section>
<h2>Mock exams</h2>
{{if .S.Mocks}}<table><thead><tr><th>Date</th><th>Score</th>{{range .S.Domains}}<th>{{.ID}}</th>{{end}}</tr></thead><tbody>
{{range $m := .S.Mocks}}<tr><td>{{$m.Date.Format "2006-01-02"}}</td><td>{{call $.Pct $m.Tally}}</td>{{range $.S.Domains}}<td>{{call $.Pct (dom $m.ByDomain .ID)}}</td>{{end}}</tr>
{{end}}</tbody></table>
{{else}}<p class="empty">No mock exams yet. They are scheduled in the last two weeks of the plan.</p>{{end}}
</section>
</main>
</body>
</html>
`))
