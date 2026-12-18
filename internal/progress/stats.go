package progress

import (
	"sort"
	"time"
)

// Tally counts answers and how many were correct.
type Tally struct {
	Total, Correct int
}

func (t *Tally) add(correct bool) {
	t.Total++
	if correct {
		t.Correct++
	}
}

// Pct returns the share correct in percent, and false when there is no data.
func (t Tally) Pct() (float64, bool) {
	if t.Total == 0 {
		return 0, false
	}

	return 100 * float64(t.Correct) / float64(t.Total), true
}

// DomainStats summarizes one domain.
type DomainStats struct {
	Domain
	Objectives, Done, Learning int
	AvgConfidence              float64 // 0 when nothing is rated
	Week, Month, All           Tally   // last 7 days, last 30 days, all time
}

// WeekStats is accuracy for one ISO week.
type WeekStats struct {
	Year, Week int
	Start      time.Time // Monday of that week
	Tally
}

// MockStats is one mock exam session.
type MockStats struct {
	Session string
	Date    time.Time
	Tally
	ByDomain map[string]Tally
}

// QueueStats is the state of the spaced-repetition queue.
type QueueStats struct {
	Boxes    map[string]int // "1".."4", "done"
	Open     int
	Overdue  int
	DueToday int
	DueWeek  int // due in the next 7 days, after today
	TopTags  []TagCount
}

// TagCount is how many open mistakes carry one tag.
type TagCount struct {
	Tag   string
	Count int
}

// Summary is the full report for one cert at a point in time.
type Summary struct {
	CertID      string
	Now         time.Time
	Domains     []DomainStats
	Overall     DomainStats // totals across domains; Domain fields empty
	Weekly      []WeekStats
	Mocks       []MockStats
	Queue       QueueStats
	Calibration map[string]Tally // by confidence: sure, unsure, guessed
	// WeightedMonth is the 30-day accuracy weighted by domain weight, over
	// the domains that have answers. Coverage is the summed weight of those
	// domains, in percent.
	WeightedMonth, Coverage float64
}

// BoxOrder is the display order of the queue boxes.
var BoxOrder = []string{"1", "2", "3", "4", "done"}

// Summarize computes all statistics for c as of now.
func Summarize(c *Cert, now time.Time) Summary {
	s := Summary{CertID: c.ID, Now: now, Calibration: map[string]Tally{}}
	byID := map[string]*DomainStats{}

	for _, d := range c.Domains {
		s.Domains = append(s.Domains, DomainStats{Domain: d})
	}

	for i := range s.Domains {
		byID[s.Domains[i].ID] = &s.Domains[i]
	}

	confSum := map[string]int{}
	confN := map[string]int{}
	for _, o := range c.Objectives {
		if o.Status == "removed" {
			continue
		}

		d := byID[o.Domain]
		if d == nil {
			continue
		}

		d.Objectives++
		s.Overall.Objectives++

		switch o.Status {
		case "done":
			d.Done++
			s.Overall.Done++
		case "learning":
			d.Learning++
			s.Overall.Learning++
		}

		if o.Confidence > 0 {
			confSum[o.Domain] += o.Confidence
			confN[o.Domain]++
			confSum[""] += o.Confidence
			confN[""]++
		}
	}

	for id, n := range confN {
		avg := float64(confSum[id]) / float64(n)

		if id == "" {
			s.Overall.AvgConfidence = avg
		} else if d := byID[id]; d != nil {
			d.AvgConfidence = avg
		}
	}

	weekAgo := now.AddDate(0, 0, -7)
	monthAgo := now.AddDate(0, 0, -30)
	weeks := map[[2]int]*WeekStats{}
	mocks := map[string]*MockStats{}

	for _, r := range c.Results {
		targets := []*DomainStats{&s.Overall}

		if d := byID[r.Domain]; d != nil {
			targets = append(targets, d)
		}

		for _, t := range targets {
			t.All.add(r.Correct)

			if !r.TS.Before(monthAgo) {
				t.Month.add(r.Correct)
			}

			if !r.TS.Before(weekAgo) {
				t.Week.add(r.Correct)
			}
		}

		y, w := r.TS.ISOWeek()
		k := [2]int{y, w}
		if weeks[k] == nil {
			weeks[k] = &WeekStats{Year: y, Week: w, Start: mondayOf(r.TS)}
		}

		weeks[k].add(r.Correct)

		if r.Confidence != "" {
			t := s.Calibration[r.Confidence]
			t.add(r.Correct)
			s.Calibration[r.Confidence] = t
		}

		if r.Mode == "mock" {
			m := mocks[r.Session]
			if m == nil {
				m = &MockStats{Session: r.Session, Date: r.TS, ByDomain: map[string]Tally{}}
				mocks[r.Session] = m
			}

			if r.TS.Before(m.Date) {
				m.Date = r.TS
			}
			m.add(r.Correct)
			t := m.ByDomain[r.Domain]
			t.add(r.Correct)
			m.ByDomain[r.Domain] = t
		}
	}

	for _, w := range weeks {
		s.Weekly = append(s.Weekly, *w)
	}

	sort.Slice(s.Weekly, func(i, j int) bool { return s.Weekly[i].Start.Before(s.Weekly[j].Start) })

	for _, m := range mocks {
		s.Mocks = append(s.Mocks, *m)
	}

	sort.Slice(s.Mocks, func(i, j int) bool { return s.Mocks[i].Date.Before(s.Mocks[j].Date) })

	var weighted, cover float64
	for _, d := range s.Domains {
		if p, ok := d.Month.Pct(); ok {
			weighted += d.Weight * p
			cover += d.Weight
		}
	}

	if cover > 0 {
		s.WeightedMonth = weighted / cover
	}

	s.Coverage = cover

	s.Queue = queueStats(c.Mistakes, now)

	return s
}

func queueStats(ms []Mistake, now time.Time) QueueStats {
	q := QueueStats{Boxes: map[string]int{}}
	today := dayOf(now)
	inWeek := today.AddDate(0, 0, 7)
	tags := map[string]int{}
	for _, m := range ms {
		q.Boxes[m.Box]++

		if m.Box == "done" {
			continue
		}

		q.Open++
		tags[m.Tag]++
		if m.NextReview.IsZero() {
			continue
		}

		due := dayOf(m.NextReview)
		switch {
		case due.Before(today):
			q.Overdue++
		case due.Equal(today):
			q.DueToday++
		case !due.After(inWeek):
			q.DueWeek++
		}
	}

	for t, n := range tags {
		q.TopTags = append(q.TopTags, TagCount{Tag: t, Count: n})
	}

	sort.Slice(q.TopTags, func(i, j int) bool {
		if q.TopTags[i].Count != q.TopTags[j].Count {
			return q.TopTags[i].Count > q.TopTags[j].Count
		}

		return q.TopTags[i].Tag < q.TopTags[j].Tag
	})

	if len(q.TopTags) > 5 {
		q.TopTags = q.TopTags[:5]
	}

	return q
}

func dayOf(t time.Time) time.Time {
	y, m, d := t.Date()

	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func mondayOf(t time.Time) time.Time {
	d := dayOf(t)
	offset := (int(d.Weekday()) + 6) % 7 // Monday = 0

	return d.AddDate(0, 0, -offset)
}
