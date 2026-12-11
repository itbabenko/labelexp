package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestConfidenceBoundary(t *testing.T) {
	dir := t.TempDir()
	input := writeJSONL(t, dir, strings.Join([]string{
		`{"id":"edge","text":"boundary row","label":"ops","confidence":0.5}`,
		`{"id":"missing","text":"no confidence","label":"ops"}`,
	}, "\n"))
	output := filepath.Join(dir, "review.csv")
	stats, err := ExportFile(input, output, ExportOptions{MinConfidence: 0.5})
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if stats.Written != 2 {
		t.Fatalf("written = %d", stats.Written)
	}
}
