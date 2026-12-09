package main

import "testing"

func run(name string, cases ...CaseResult) *Run {
	return &Run{Name: name, Cases: cases}
}

func TestCompareClassifiesChanges(t *testing.T) {
	base := run("base",
		CaseResult{ID: "drop", Score: 0.90, Passed: true},
		CaseResult{ID: "gain", Score: 0.40, Passed: false},
		CaseResult{ID: "same", Score: 0.75, Passed: true},
		CaseResult{ID: "gone", Score: 0.60, Passed: true},
	)
	next := run("next",
		CaseResult{ID: "drop", Score: 0.50, Passed: true},
		CaseResult{ID: "gain", Score: 0.80, Passed: true},
		CaseResult{ID: "same", Score: 0.755, Passed: true},
		CaseResult{ID: "fresh", Score: 0.30, Passed: false},
	)
	report := Compare(base, next, 0.02)
	status := make(map[string]string, len(report.Changes))
	for _, c := range report.Changes {
		status[c.ID] = c.Status
	}
	want := map[string]string{
		"drop":  StatusRegressed,
		"gain":  StatusImproved,
		"same":  StatusUnchanged,
		"gone":  StatusRemoved,
		"fresh": StatusAdded,
	}
	for id, expected := range want {
		if status[id] != expected {
			t.Errorf("case %s: want %s, got %s", id, expected, status[id])
		}
	}
	if report.Regressions != 1 {
		t.Errorf("want 1 regression, got %d", report.Regressions)
	}
	if len(report.Changes) != 5 {
		t.Errorf("want 5 changes, got %d", len(report.Changes))
	}
}

func TestComparePassFlipBeatsSmallDelta(t *testing.T) {
	base := run("base", CaseResult{ID: "x", Score: 0.80, Passed: true})
	next := run("next", CaseResult{ID: "x", Score: 0.79, Passed: false})
	report := Compare(base, next, 0.05)
	if report.Regressions != 1 {
		t.Fatalf("want 1 regression, got %d", report.Regressions)
	}
	if report.Changes[0].Delta != -0.01 {
		t.Fatalf("want delta -0.01, got %v", report.Changes[0].Delta)
	}
}

func TestCompareThresholdIsInclusive(t *testing.T) {
	base := run("base", CaseResult{ID: "x", Score: 0.50, Passed: true})
	next := run("next", CaseResult{ID: "x", Score: 0.48, Passed: true})
	report := Compare(base, next, 0.02)
	if report.Regressions != 1 {
		t.Fatalf("want drop at threshold to regress, got %d", report.Regressions)
	}
}

func TestCompareEmptyRuns(t *testing.T) {
	report := Compare(run("base"), run("next"), 0.02)
	if len(report.Changes) != 0 {
		t.Fatalf("want no changes, got %d", len(report.Changes))
	}
	if report.Regressions != 0 {
		t.Fatalf("want no regressions, got %d", report.Regressions)
	}
}
