# labelexp

Turns labeled JSONL into a review CSV with stable columns and optional confidence filtering.

## Quick start

```sh
go run . data.jsonl --out review.csv
```

Sample input (`data.jsonl`):

```json
{"id":"row-1","text":"reset cron schedule","label":"ops","confidence":0.92}
{"id":"row-2","text":"rotate job secret","label":"security"}
```

Sample output:

```text
wrote 2 rows to review.csv (0 skipped)
```

```csv
id,label,confidence,text
row-1,ops,0.9200,reset cron schedule
row-2,security,,rotate job secret
```

## Input rules

- One JSON object per line.
- `id`, `text`, and `label` must be non-empty strings.
- `confidence` is optional and must be between 0 and 1.
- Blank lines are ignored.
- Malformed lines are skipped unless `--strict` is set.

## Output

The exporter writes four columns: `id`, `label`, `confidence`, `text`.
Confidence is left blank when the input omits it. Text is passed through
unless `--preview` is set, in which case long values end with `...`.

## Options

```text
--out string             output CSV path (required)
--min-confidence float   drop rows below this value (default 0)
--preview int            truncate text to N runes, 0 keeps full text
--strict                 fail on the first malformed JSONL line
--summary                print per-label counts to stderr
```

## Development

```sh
git clone https://github.com/itbabenko/labelexp
cd labelexp
go test ./...
go vet ./...
```

The code uses only the Go standard library. Input is scanned line by line,
so large JSONL files do not need to fit in memory.

## Limits

This is a review helper, not a label store. It does not rewrite input files,
merge labels, or validate label vocabularies. Keep the source JSONL as the
canonical record.
