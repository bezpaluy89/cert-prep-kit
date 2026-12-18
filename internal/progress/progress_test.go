package progress

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func loadDemo(t *testing.T) *Cert {
	t.Helper()
	c, err := Load("testdata/kit", "testdata/data", "demo")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	return c
}

func TestLoadDefinitions(t *testing.T) {
	c := loadDemo(t)

	if len(c.Domains) != 2 || c.Domains[0].ID != "D1" || c.Domains[0].Weight != 60 || c.Domains[1].Name != "Tools" {
		t.Fatalf("domains = %+v", c.Domains)
	}

	want := []Objective{
		{ID: "1.1", Domain: "D1", Title: "Run a loop", Status: "done", Confidence: 4},
		{ID: "1.2", Domain: "D1", Title: "Use hooks", Status: "learning", Confidence: 2},
		{ID: "2.1", Domain: "D2", Title: "Design tools", Status: "todo"},
	}

	if len(c.Objectives) != len(want) {
		t.Fatalf("objectives = %+v, want %d (scenario and anti-pattern tables must be ignored)", c.Objectives, len(want))
	}

	for i, w := range want {
		if c.Objectives[i] != w {
			t.Errorf("objective %d = %+v, want %+v", i, c.Objectives[i], w)
		}
	}
}

func TestLoadState(t *testing.T) {
	c := loadDemo(t)

	if len(c.Results) != 5 {
		t.Fatalf("results = %d, want 5 (blank lines skipped)", len(c.Results))
	}

	if c.Results[1].Domain != "D1" {
		t.Errorf("result without domain should get it from its objective, got %q", c.Results[1].Domain)
	}

	if len(c.Mistakes) != 3 {
		t.Fatalf("mistakes = %+v, want 3 (the fenced example must be ignored)", c.Mistakes)
	}

	m := c.Mistakes[1]
	if m.ID != "M-2" || m.Objective != "1.2" || m.Tag != "AP03" || m.Scenario != "S1" || m.Box != "2" {
		t.Errorf("mistake = %+v", m)
	}

	if got := m.NextReview.Format("2006-01-02"); got != "2026-12-15" {
		t.Errorf("next review = %s", got)
	}

	if !c.Mistakes[2].NextReview.IsZero() || c.Mistakes[2].Box != "done" {
		t.Errorf("resolved mistake = %+v", c.Mistakes[2])
	}
}

func TestParseResultsReportsLine(t *testing.T) {
	_, err := ParseResults([]byte("{\"correct\":true}\n\n{oops}\n"))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("err = %v, want a line-3 error", err)
	}
}

func TestActiveCert(t *testing.T) {
	id, err := ActiveCert("testdata/data/profile.md")
	if err != nil || id != "demo" {
		t.Fatalf("ActiveCert = %q, %v", id, err)
	}
}

func TestSummarize(t *testing.T) {
	c := loadDemo(t)
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.Local)
	s := Summarize(c, now)

	if s.Overall.Objectives != 3 || s.Overall.Done != 1 || s.Overall.Learning != 1 {
		t.Errorf("overall objectives = %+v", s.Overall)
	}

	if s.Overall.AvgConfidence != 3 {
		t.Errorf("avg confidence = %v, want 3", s.Overall.AvgConfidence)
	}

	if s.Overall.All != (Tally{Total: 5, Correct: 3}) {
		t.Errorf("all = %+v", s.Overall.All)
	}

	if s.Overall.Week != (Tally{Total: 3, Correct: 2}) {
		t.Errorf("7 days = %+v", s.Overall.Week)
	}

	d1, d2 := s.Domains[0], s.Domains[1]
	if d1.Month != (Tally{Total: 3, Correct: 2}) || d2.Month != (Tally{Total: 2, Correct: 1}) {
		t.Errorf("30 days: D1 %+v, D2 %+v", d1.Month, d2.Month)
	}
	// (60*66.67 + 40*50) / 100
	if got := s.WeightedMonth; got < 59.9 || got > 60.1 || s.Coverage != 100 {
		t.Errorf("weighted = %.2f over %.0f%%", got, s.Coverage)
	}

	if len(s.Weekly) != 3 || s.Weekly[0].Start.Format("2006-01-02") != "2026-11-30" {
		t.Errorf("weekly = %+v", s.Weekly)
	}

	if len(s.Mocks) != 1 || s.Mocks[0].Tally != (Tally{Total: 2, Correct: 1}) || s.Mocks[0].ByDomain["D2"] != (Tally{Total: 1}) {
		t.Errorf("mocks = %+v", s.Mocks)
	}

	if sure := s.Calibration["sure"]; sure != (Tally{Total: 3, Correct: 2}) {
		t.Errorf("sure = %+v", sure)
	}

	q := s.Queue
	if q.Open != 2 || q.DueToday != 2 || q.Overdue != 0 || q.Boxes["done"] != 1 {
		t.Errorf("queue = %+v", q)
	}

	if len(q.TopTags) != 2 || q.TopTags[0].Tag != "AP03" && q.TopTags[0].Tag != "AP08" {
		t.Errorf("top tags = %+v", q.TopTags)
	}

	// A day later both open items are overdue.
	if q := Summarize(c, now.AddDate(0, 0, 1)).Queue; q.Overdue != 2 || q.DueToday != 0 {
		t.Errorf("next day queue = %+v", q)
	}
}

func TestRenderers(t *testing.T) {
	s := Summarize(loadDemo(t), time.Date(2026, 12, 15, 12, 0, 0, 0, time.Local))

	var txt bytes.Buffer
	if err := WriteText(&txt, s); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"DEMO progress", "1/3 done", "D1 Agents", "Mocks"} {
		if !strings.Contains(txt.String(), want) {
			t.Errorf("text output lacks %q:\n%s", want, txt.String())
		}
	}

	var page bytes.Buffer
	if err := WriteHTML(&page, s); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"<svg", "Accuracy by domain", "prefers-color-scheme: dark", "Table view"} {
		if !strings.Contains(page.String(), want) {
			t.Errorf("html lacks %q", want)
		}
	}
}

func TestRenderEmpty(t *testing.T) {
	s := Summarize(&Cert{ID: "empty"}, time.Now())
	var page bytes.Buffer

	if err := WriteHTML(&page, s); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(page.String(), "No answered questions yet") {
		t.Error("empty dashboard should explain that there is no data")
	}
}
