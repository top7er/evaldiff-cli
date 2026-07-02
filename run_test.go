package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFixture(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "run.json")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

func TestLoadRunSortsCases(t *testing.T) {
	path := writeFixture(t, `{"name":"base","cases":[{"id":"b","score":0.5},{"id":"a","score":0.7}]}`)
	run, err := LoadRun(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(run.Cases) != 2 {
		t.Fatalf("want 2 cases, got %d", len(run.Cases))
	}
	if run.Cases[0].ID != "a" {
		t.Fatalf("want sorted ids, got %q first", run.Cases[0].ID)
	}
}

func TestLoadRunDefaultsName(t *testing.T) {
	path := writeFixture(t, `{"cases":[{"id":"a"}]}`)
	run, err := LoadRun(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if run.Name != path {
		t.Fatalf("want name %q, got %q", path, run.Name)
	}
}

func TestLoadRunRejectsDuplicateID(t *testing.T) {
	path := writeFixture(t, `{"cases":[{"id":"a"},{"id":"a"}]}`)
	if _, err := LoadRun(path); err == nil {
		t.Fatal("want duplicate id error")
	}
}

func TestLoadRunRejectsMissingID(t *testing.T) {
	path := writeFixture(t, `{"cases":[{"score":0.1}]}`)
	if _, err := LoadRun(path); err == nil {
		t.Fatal("want missing id error")
	}
}
