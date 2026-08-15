package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// ExportOptions controls filtering and formatting during export.
type ExportOptions struct {
	MinConfidence float64
	PreviewRunes  int
	Strict        bool
}

// Stats summarizes one export run.
type Stats struct {
	Written   int
	Skipped   int
	Malformed int
	Labels    map[string]int
}

// Lines returns sorted summary lines for stderr output.
func (s Stats) Lines() []string {
	names := make([]string, 0, len(s.Labels))
	for name := range s.Labels {
		names = append(names, name)
	}
	sort.Strings(names)
	lines := make([]string, 0, len(names)+1)
	lines = append(lines, fmt.Sprintf("rows: written=%d skipped=%d malformed=%d", s.Written, s.Skipped, s.Malformed))
	for _, name := range names {
		lines = append(lines, fmt.Sprintf("%s: %d", name, s.Labels[name]))
	}
	return lines
}

type labeledRecord struct {
	ID         string   `json:"id"`
	Text       string   `json:"text"`
	Label      string   `json:"label"`
	Confidence *float64 `json:"confidence"`
}

func parseRecord(line []byte) (labeledRecord, error) {
	var rec labeledRecord
	if err := json.Unmarshal(line, &rec); err != nil {
		return rec, err
	}
	if strings.TrimSpace(rec.ID) == "" {
		return rec, fmt.Errorf("missing id")
	}
	if strings.TrimSpace(rec.Text) == "" {
		return rec, fmt.Errorf("missing text")
	}
	if strings.TrimSpace(rec.Label) == "" {
		return rec, fmt.Errorf("missing label")
	}
	if rec.Confidence != nil && (*rec.Confidence < 0 || *rec.Confidence > 1) {
		return rec, fmt.Errorf("confidence out of range")
	}
	return rec, nil
}

// ExportFile reads JSONL from inputPath and writes a review CSV to outputPath.
func ExportFile(inputPath, outputPath string, opts ExportOptions) (Stats, error) {
	stats := Stats{Labels: map[string]int{}}
	in, err := os.Open(inputPath)
	if err != nil {
		return stats, err
	}
	defer in.Close()

	tmpPath := outputPath + ".tmp"
	out, err := os.Create(tmpPath)
	if err != nil {
		return stats, err
	}
	cleanup := func() {
		out.Close()
		os.Remove(tmpPath)
	}

	writer := csv.NewWriter(out)
	if err := writer.Write([]string{"id", "label", "confidence", "text"}); err != nil {
		cleanup()
		return stats, err
	}

	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		rec, err := parseRecord([]byte(line))
		if err != nil {
			stats.Malformed++
			if opts.Strict {
				cleanup()
				return stats, fmt.Errorf("line %d: %w", lineNo, err)
			}
			stats.Skipped++
			continue
		}
		confidence := 1.0
		if rec.Confidence != nil {
			confidence = *rec.Confidence
		}
		if confidence < opts.MinConfidence {
			stats.Skipped++
			continue
		}
		text := rec.Text
		if opts.PreviewRunes > 0 {
			text = truncateRunes(text, opts.PreviewRunes)
		}
		confidenceCell := ""
		if rec.Confidence != nil {
			confidenceCell = fmt.Sprintf("%.4f", *rec.Confidence)
		}
		if err := writer.Write([]string{rec.ID, rec.Label, confidenceCell, text}); err != nil {
			cleanup()
			return stats, err
		}
		stats.Written++
		stats.Labels[rec.Label]++
	}
	if err := scanner.Err(); err != nil {
		cleanup()
		return stats, err
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		cleanup()
		return stats, err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmpPath)
		return stats, err
	}
	if err := os.Rename(tmpPath, outputPath); err != nil {
		os.Remove(tmpPath)
		return stats, err
	}
	return stats, nil
}

func truncateRunes(s string, limit int) string {
	if limit <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= limit {
		return s
	}
	return string(runes[:limit]) + "..."
}
