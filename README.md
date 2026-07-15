# labelexp

Small Go CLI for turning labeled JSONL into a compact CSV that reviewers can open in a spreadsheet. Built for quick env-audit style datasets where labels are already assigned and the next step is human review.

## What it does

- Reads one JSON object per line from the input file.
- Writes `label,text,notes` to CSV with a header by default.
- Uses `encoding/csv`, so commas, quotes, and newlines inside text stay valid.
- Skips blank input lines and records whose text is empty.
- Fails on invalid JSON or a missing label, with the line number in the error.
- Caps scanner memory with `--max-line` and defaults to 1 MiB per line.

## Usage

```sh
go run . data.jsonl --out review.csv
```

Input:

```json
{"text":"public bucket","label":"risk","notes":"needs owner"}
{"text":"ok to ship","label":"pass"}
```

Output:

```csv
label,text,notes
risk,public bucket,needs owner
pass,ok to ship,
```

Useful flags:

```sh
go run . data.jsonl --out review.csv --no-header --max-line 2097152
```

## Caveats

- The exporter keeps input order and does not deduplicate records.
- Notes are optional and stay in the third column as-is.
- Very long lines fail instead of being truncated, so raise `--max-line` when needed.
- This is a review helper, not a label validation framework.

## Tests

```sh
go test ./...
```
