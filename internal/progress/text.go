package progress

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// pct formats a tally as "82% (n=20)", or "-" when empty.
func pct(t Tally) string {
	p, ok := t.Pct()
	if !ok {
		return "-"
	}

	return fmt.Sprintf("%.0f%% (n=%d)", p, t.Total)
}

// WriteText prints a terminal summary.
func WriteText(w io.Writer, s Summary) error {
	b := &strings.Builder{}
	fmt.Fprintf(b, "%s progress · %s\n\n", strings.ToUpper(s.CertID), s.Now.Format("2006-01-02"))

	fmt.Fprintf(b, "Objectives  %d/%d done, %d learning", s.Overall.Done, s.Overall.Objectives, s.Overall.Learning)
	if s.Overall.AvgConfidence > 0 {
		fmt.Fprintf(b, ", avg confidence %.1f", s.Overall.AvgConfidence)
	}

	fmt.Fprintf(b, "\nAccuracy    7d %s · 30d %s · all %s\n", pct(s.Overall.Week), pct(s.Overall.Month), pct(s.Overall.All))
	if s.Coverage > 0 {
		fmt.Fprintf(b, "Weighted    %.0f%% over the last 30 days, covering %.0f%% of the exam weight\n", s.WeightedMonth, s.Coverage)
	}

	q := s.Queue
	fmt.Fprintf(b, "Mistakes    %d open · %d overdue · %d due today · %d due in the next 7 days\n", q.Open, q.Overdue, q.DueToday, q.DueWeek)
	var boxes []string
	for _, k := range BoxOrder {
		boxes = append(boxes, fmt.Sprintf("%s:%d", k, q.Boxes[k]))
	}

	fmt.Fprintf(b, "Boxes       %s\n", strings.Join(boxes, "  "))
	if len(q.TopTags) > 0 {
		var tags []string
		for _, t := range q.TopTags {
			tags = append(tags, fmt.Sprintf("%s×%d", t.Tag, t.Count))
		}

		fmt.Fprintf(b, "Top tags    %s\n", strings.Join(tags, ", "))
	}

	var cal []string
	for _, k := range []string{"sure", "unsure", "guessed"} {
		if t, ok := s.Calibration[k]; ok {
			p, _ := t.Pct()
			cal = append(cal, fmt.Sprintf("%s %d (%.0f%% right)", k, t.Total, p))
		}
	}

	if len(cal) > 0 {
		fmt.Fprintf(b, "Confidence  %s\n", strings.Join(cal, " · "))
	}

	b.WriteString("\n")
	tw := tabwriter.NewWriter(b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "Domain\tWeight\tDone\tConf\t7d\t30d\tAll")
	for _, d := range s.Domains {
		conf := "-"
		if d.AvgConfidence > 0 {
			conf = fmt.Sprintf("%.1f", d.AvgConfidence)
		}

		fmt.Fprintf(tw, "%s %s\t%.0f%%\t%d/%d\t%s\t%s\t%s\t%s\n",
			d.ID, truncate(d.Name, 34), d.Weight, d.Done, d.Objectives, conf, pct(d.Week), pct(d.Month), pct(d.All))
	}

	if err := tw.Flush(); err != nil {
		return err
	}

	if len(s.Mocks) > 0 {
		b.WriteString("\nMocks\n")
		for _, m := range s.Mocks {
			fmt.Fprintf(b, "  %s  %s  %s\n", m.Date.Format("2006-01-02"), pct(m.Tally), m.Session)
		}
	}

	_, err := io.WriteString(w, b.String())

	return err
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}

	return string(r[:n-1]) + "…"
}
