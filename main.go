package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "labelexp:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("labelexp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	out := fs.String("out", "", "output CSV path")
	minConfidence := fs.Float64("min-confidence", 0, "drop rows below this confidence")
	preview := fs.Int("preview", 0, "truncate text to N runes; 0 keeps full text")
	strict := fs.Bool("strict", false, "fail on malformed JSONL")
	summary := fs.Bool("summary", false, "print per-label counts to stderr")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "usage: labelexp data.jsonl --out review.csv [options]\n\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return fmt.Errorf("need exactly one input file")
	}
	if *out == "" {
		return fmt.Errorf("--out is required")
	}
	if *minConfidence < 0 || *minConfidence > 1 {
		return fmt.Errorf("--min-confidence must be in [0,1]")
	}
	if *preview < 0 {
		return fmt.Errorf("--preview must be >= 0")
	}
	stats, err := ExportFile(fs.Arg(0), *out, ExportOptions{
		MinConfidence: *minConfidence,
		PreviewRunes:  *preview,
		Strict:        *strict,
	})
	if err != nil {
		return err
	}
	if *summary {
		for _, line := range stats.Lines() {
			fmt.Fprintln(os.Stderr, line)
		}
	}
	fmt.Printf("wrote %d rows to %s (%d skipped)\n", stats.Written, *out, stats.Skipped)
	return nil
}
