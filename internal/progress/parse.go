// Package progress reads a cert's definitions and the learner's state files
// and turns them into study statistics.
package progress

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Domain is one weighted exam domain from cert.md.
type Domain struct {
	ID     string
	Name   string
	Weight float64 // percent, e.g. 27
}

// Objective is one objective or task statement from blueprint.md,
// merged with its row in progress.md.
type Objective struct {
	ID         string
	Domain     string
	Title      string
	Status     string // todo, learning, done, removed
	Confidence int    // 1-5, 0 when not rated yet
}

// Result is one answered question from results.jsonl.
type Result struct {
	TS         time.Time `json:"ts"`
	Session    string    `json:"session"`
	Mode       string    `json:"mode"`
	Objective  string    `json:"objective"`
	Domain     string    `json:"domain"`
	Scenario   string    `json:"scenario"`
	Correct    bool      `json:"correct"`
	Confidence string    `json:"confidence"`
	Multi      bool      `json:"multi"`
	MistakeID  string    `json:"mistake_id"`
}

// Mistake is one entry header from mistakes.md.
type Mistake struct {
	ID         string
	Date       string
	Objective  string
	Tag        string
	Scenario   string
	Box        string    // "1".."4" or "done"
	NextReview time.Time // zero when missing or not a date
}

// Cert is everything loaded for one certification.
type Cert struct {
	ID         string
	Domains    []Domain
	Objectives []Objective
	Results    []Result
	Mistakes   []Mistake
}

// Load reads certs/<id>/ under kitDir and data/<id>/ under dataDir.
// Missing state files are treated as empty, so a fresh cert still loads.
func Load(kitDir, dataDir, id string) (*Cert, error) {
	defDir := filepath.Join(kitDir, "certs", id)
	stateDir := filepath.Join(dataDir, id)

	certMD, err := os.ReadFile(filepath.Join(defDir, "cert.md"))
	if err != nil {
		return nil, fmt.Errorf("read cert definition: %w", err)
	}

	blueprint, err := os.ReadFile(filepath.Join(defDir, "blueprint.md"))
	if err != nil {
		return nil, fmt.Errorf("read blueprint: %w", err)
	}

	c := &Cert{ID: id, Domains: ParseDomains(certMD)}
	c.Objectives = ParseBlueprint(blueprint)

	if b, err := readOptional(filepath.Join(stateDir, "progress.md")); err != nil {
		return nil, err
	} else {
		applyProgress(c.Objectives, ParseProgress(b))
	}

	if b, err := readOptional(filepath.Join(stateDir, "mistakes.md")); err != nil {
		return nil, err
	} else {
		c.Mistakes = ParseMistakes(b)
	}

	if b, err := readOptional(filepath.Join(stateDir, "results.jsonl")); err != nil {
		return nil, err
	} else if c.Results, err = ParseResults(b); err != nil {
		return nil, err
	}

	objDomain := make(map[string]string, len(c.Objectives))
	for _, o := range c.Objectives {
		objDomain[o.ID] = o.Domain
	}

	for i := range c.Results {
		if c.Results[i].Domain == "" {
			c.Results[i].Domain = objDomain[c.Results[i].Objective]
		}
	}

	return c, nil
}

func readOptional(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	return b, nil
}

var (
	domainRow    = regexp.MustCompile(`^\|\s*(D\d+)\s*\|\s*([^|]+?)\s*\|\s*(\d+(?:\.\d+)?)%\s*\|`)
	domainHeader = regexp.MustCompile(`^##\s+(D\d+)\b`)
	objectiveRow = regexp.MustCompile(`^\|\s*(\d+\.\d+)\s*\|\s*([^|]+?)\s*\|`)
	progressRow  = regexp.MustCompile(`^\|\s*(\d+\.\d+)\s*\|[^|]*\|\s*([a-z]+)\s*\|\s*([^|]*?)\s*\|`)
	mistakeHead  = regexp.MustCompile(`^###\s+(M-\d+)\s+·\s+(\S+)\s+·\s+(\S+)\s+·\s+(.+?)\s+·\s+(.+?)\s*$`)
	mistakeBox   = regexp.MustCompile(`\*\*Box:\*\*\s*(\S+)\s*·\s*\*\*Next review:\*\*\s*(\S+)`)
	overlapNote  = regexp.MustCompile(`\s*\(overlaps [^)]*\)`)
)

// ParseDomains reads the domain table from cert.md.
func ParseDomains(b []byte) []Domain {
	var out []Domain
	for _, line := range lines(b) {
		m := domainRow.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		w, _ := strconv.ParseFloat(m[3], 64)
		out = append(out, Domain{ID: m[1], Name: m[2], Weight: w})
	}

	return out
}

// ParseBlueprint reads objective rows, assigning each to the "## D<n>"
// section it appears under.
func ParseBlueprint(b []byte) []Objective {
	var out []Objective
	current := ""

	for _, line := range lines(b) {
		if m := domainHeader.FindStringSubmatch(line); m != nil {
			current = m[1]

			continue
		}

		if strings.HasPrefix(line, "## ") {
			current = ""

			continue
		}

		if current == "" {
			continue
		}

		if m := objectiveRow.FindStringSubmatch(line); m != nil {
			title := overlapNote.ReplaceAllString(m[2], "")
			out = append(out, Objective{ID: m[1], Domain: current, Title: title, Status: "todo"})
		}
	}

	return out
}

type progressEntry struct {
	status     string
	confidence int
}

// ParseProgress reads status and confidence per objective ID from progress.md.
func ParseProgress(b []byte) map[string]progressEntry {
	out := map[string]progressEntry{}

	for _, line := range lines(b) {
		m := progressRow.FindStringSubmatch(line)
		if m == nil {
			continue
		}

		conf, err := strconv.Atoi(m[3])

		if err != nil || conf < 1 || conf > 5 {
			conf = 0
		}

		out[m[1]] = progressEntry{status: m[2], confidence: conf}
	}

	return out
}

func applyProgress(objs []Objective, p map[string]progressEntry) {
	for i := range objs {
		if e, ok := p[objs[i].ID]; ok {
			objs[i].Status = e.status
			objs[i].Confidence = e.confidence
		}
	}
}

// ParseMistakes reads entry headers and their box lines from mistakes.md,
// ignoring anything inside fenced code blocks (the format example).
func ParseMistakes(b []byte) []Mistake {
	var out []Mistake
	inFence := false

	for _, line := range lines(b) {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence

			continue
		}

		if inFence {
			continue
		}

		if m := mistakeHead.FindStringSubmatch(line); m != nil {
			out = append(out, Mistake{ID: m[1], Date: m[2], Objective: m[3], Tag: m[4], Scenario: m[5], Box: "1"})

			continue
		}

		if len(out) == 0 {
			continue
		}

		if m := mistakeBox.FindStringSubmatch(line); m != nil {
			last := &out[len(out)-1]
			last.Box = m[1]

			if t, err := time.ParseInLocation("2006-01-02", m[2], time.Local); err == nil {
				last.NextReview = t
			}
		}
	}

	return out
}

// ParseResults decodes results.jsonl, one JSON object per non-empty line.
func ParseResults(b []byte) ([]Result, error) {
	var out []Result
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	n := 0

	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())

		if line == "" {
			continue
		}

		var r Result
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return nil, fmt.Errorf("results.jsonl line %d: %w", n, err)
		}

		out = append(out, r)
	}

	return out, sc.Err()
}

func lines(b []byte) []string {
	return strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
}

// ActiveCert reads "active_cert: <id>" from a profile file.
func ActiveCert(profilePath string) (string, error) {
	b, err := os.ReadFile(profilePath)
	if err != nil {
		return "", err
	}

	for _, line := range lines(b) {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "active_cert:"); ok {
			if id := strings.TrimSpace(rest); id != "" {
				return id, nil
			}
		}
	}

	return "", fmt.Errorf("no active_cert in %s", profilePath)
}
