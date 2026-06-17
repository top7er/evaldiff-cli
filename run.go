package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// CaseResult is one scored case inside a run.
type CaseResult struct {
	ID     string  `json:"id"`
	Score  float64 `json:"score"`
	Passed bool    `json:"passed"`
}

// Run is a single evaluation run loaded from disk.
type Run struct {
	Name  string       `json:"name"`
	Cases []CaseResult `json:"cases"`
}

// LoadRun reads a run file, validates case ids, and sorts cases by id.
func LoadRun(path string) (*Run, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var run Run
	if err := json.Unmarshal(data, &run); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if run.Name == "" {
		run.Name = path
	}
	seen := make(map[string]bool, len(run.Cases))
	for i := range run.Cases {
		id := run.Cases[i].ID
		if id == "" {
			return nil, fmt.Errorf("%s: case %d has no id", path, i)
		}
		if seen[id] {
			return nil, fmt.Errorf("%s: duplicate case %q", path, id)
		}
		seen[id] = true
	}
	sort.Slice(run.Cases, func(i, j int) bool { return run.Cases[i].ID < run.Cases[j].ID })
	return &run, nil
}
