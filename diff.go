package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"text/tabwriter"
)

// Status values reported for a single case.
const (
	StatusRegressed = "regressed"
	StatusImproved  = "improved"
	StatusUnchanged = "unchanged"
	StatusAdded     = "added"
	StatusRemoved   = "removed"
)

// Change is the diff for one case id.
type Change struct {
	ID        string  `json:"id"`
	Status    string  `json:"status"`
	BaseScore float64 `json:"base_score"`
	NewScore  float64 `json:"new_score"`
	Delta     float64 `json:"delta"`
}

// Report is the full comparison between two runs.
type Report struct {
	Base         string   `json:"base"`
	Next         string   `json:"next"`
	Threshold    float64  `json:"threshold"`
	Regressions  int      `json:"regressions"`
	Improvements int      `json:"improvements"`
	Added        int      `json:"added"`
	Removed      int      `json:"removed"`
	Changes      []Change `json:"changes"`
}

func indexCases(run *Run) map[string]CaseResult {
	index := make(map[string]CaseResult, len(run.Cases))
	for _, c := range run.Cases {
		index[c.ID] = c
	}
	return index
}

func round(v float64) float64 { return math.Round(v*1e6) / 1e6 }

// Compare aligns cases by id and classifies each one against the threshold.
func Compare(base, next *Run, threshold float64) Report {
	report := Report{Base: base.Name, Next: next.Name, Threshold: threshold, Changes: []Change{}}
	baseIndex := indexCases(base)
	nextIndex := indexCases(next)
	ids := make([]string, 0, len(baseIndex)+len(nextIndex))
	seen := make(map[string]bool, cap(ids))
	for id := range baseIndex {
		ids = append(ids, id)
		seen[id] = true
	}
	for id := range nextIndex {
		if !seen[id] {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)

	for _, id := range ids {
		b, inBase := baseIndex[id]
		n, inNext := nextIndex[id]
		change := Change{ID: id}
		switch {
		case inBase && !inNext:
			change.Status = StatusRemoved
			change.BaseScore = b.Score
		case !inBase && inNext:
			change.Status = StatusAdded
			change.NewScore = n.Score
		default:
			change.BaseScore = b.Score
			change.NewScore = n.Score
			change.Delta = round(n.Score - b.Score)
			switch {
			case b.Passed && !n.Passed:
				change.Status = StatusRegressed
			case !b.Passed && n.Passed:
				change.Status = StatusImproved
			case change.Delta <= -threshold:
				change.Status = StatusRegressed
			case change.Delta >= threshold:
				change.Status = StatusImproved
			default:
				change.Status = StatusUnchanged
			}
		}
		switch change.Status {
		case StatusRegressed:
			report.Regressions++
		case StatusImproved:
			report.Improvements++
		case StatusAdded:
			report.Added++
		case StatusRemoved:
			report.Removed++
		}
		report.Changes = append(report.Changes, change)
	}
	return report
}

// WriteJSON renders the report as indented JSON.
func WriteJSON(w io.Writer, report Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(report)
}

// WriteText renders a fixed-width table plus a summary line.
func WriteText(w io.Writer, report Report) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "status\tcase\tbase\tnew\tdelta")
	for _, c := range report.Changes {
		fmt.Fprintf(tw, "%s\t%s\t%.4f\t%.4f\t%+.4f\n", c.Status, c.ID, c.BaseScore, c.NewScore, c.Delta)
	}
	tw.Flush()
	fmt.Fprintf(w, "\n%d regressed, %d improved, %d added, %d removed (threshold %.4f)\n",
		report.Regressions, report.Improvements, report.Added, report.Removed, report.Threshold)
}
