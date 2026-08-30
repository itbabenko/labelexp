package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeJSONL(t *testing.T, dir, body string) string {
	t.Helper()
	path := filepath.Join(dir, "data.jsonl")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write input: %v", err)
	}
	return path
}

func readCSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open output: %v", err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("read csv: %v", err)
	}
	return rows
}

func TestExportFileWritesRows(t *testing.T) {
	dir := t.TempDir()
	input := writeJSONL(t, dir, strings.Join([]string{
		`{"id":"row-1","text":"reset cron schedule","label":"ops","confidence":0.92}`,
		`{"id":"row-2","text":"rotate job secret","label":"security"}`,
		"",
	}, "\n"))
	output := filepath.Join(dir, "review.csv")
	stats, err := ExportFile(input, output, ExportOptions{})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if stats.Written != 2 || stats.Skipped != 0 {
		t.Fatalf("stats = %+v", stats)
	}
	rows := readCSV(t, output)
	if len(rows) != 3 {
		t.Fatalf("rows = %d", len(rows))
	}
	if rows[1][2] != "0.9200" {
		t.Fatalf("confidence = %q", rows[1][2])
	}
	if rows[2][2] != "" {
		t.Fatalf("missing confidence should be blank")
	}
}

func TestExportFileFiltersAndPreviews(t *testing.T) {
	dir := t.TempDir()
	input := writeJSONL(t, dir, strings.Join([]string{
		`{"id":"a","text":"keep this long text","label":"ops","confidence":0.80}`,
		`{"id":"b","text":"drop this row","label":"ops","confidence":0.10}`,
	}, "\n"))
	output := filepath.Join(dir, "review.csv")
	stats, err := ExportFile(input, output, ExportOptions{MinConfidence: 0.5, PreviewRunes: 4})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if stats.Written != 1 || stats.Skipped != 1 {
		t.Fatalf("stats = %+v", stats)
	}
	rows := readCSV(t, output)
	if rows[1][3] != "keep..." {
		t.Fatalf("preview = %q", rows[1][3])
	}
}

func TestExportFileStrictFails(t *testing.T) {
	dir := t.TempDir()
	input := writeJSONL(t, dir, `{"id":"bad","label":"ops"}`+"\n")
	output := filepath.Join(dir, "review.csv")
	_, err := ExportFile(input, output, ExportOptions{Strict: true})
	if err == nil {
		t.Fatal("expected strict error")
	}
	if _, statErr := os.Stat(output); !os.IsNotExist(statErr) {
		t.Fatalf("output should not exist after strict failure")
	}
}

func TestParseRecordValidation(t *testing.T) {
	cases := []string{
		`{"id":"","text":"x","label":"y"}`,
		`{"id":"x","text":"","label":"y"}`,
		`{"id":"x","text":"y","label":""}`,
		`{"id":"x","text":"y","label":"z","confidence":1.5}`,
	}
	for _, body := range cases {
		if _, err := parseRecord([]byte(body)); err == nil {
			t.Fatalf("expected error for %s", body)
		}
	}
}
