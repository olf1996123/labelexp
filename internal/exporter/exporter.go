// Package exporter converts labeled JSONL records into review CSV.
package exporter

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const DefaultMaxLineBytes = 1 << 20

const (
	headerLabel = "label"
	headerText  = "text"
	headerNotes = "notes"
)

// Record is one labeled text example from the input JSONL file.
type Record struct {
	Text  string `json:"text"`
	Label string `json:"label"`
	Notes string `json:"notes,omitempty"`
}

// Options controls CSV output and scanner limits.
type Options struct {
	NoHeader     bool
	MaxLineBytes int
}

// Stats reports how many rows were written or skipped.
type Stats struct {
	Written          int
	SkippedBlank     int
	SkippedEmptyText int
}

// Export reads JSONL from r and writes compact CSV to w.
func Export(r io.Reader, w io.Writer, opts Options) (Stats, error) {
	var stats Stats
	if opts.MaxLineBytes <= 0 {
		opts.MaxLineBytes = DefaultMaxLineBytes
	}

	initial := 64 * 1024
	if opts.MaxLineBytes < initial {
		initial = opts.MaxLineBytes
	}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, initial), opts.MaxLineBytes)

	writer := csv.NewWriter(w)
	defer writer.Flush()

	if !opts.NoHeader {
		if err := writer.Write([]string{headerLabel, headerText, headerNotes}); err != nil {
			return stats, fmt.Errorf("write header: %w", err)
		}
	}

	line := 0
	for scanner.Scan() {
		line++
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" {
			stats.SkippedBlank++
			continue
		}

		var rec Record
		if err := json.Unmarshal([]byte(raw), &rec); err != nil {
			return stats, fmt.Errorf("line %d: invalid json: %w", line, err)
		}
		rec.Label = strings.TrimSpace(rec.Label)
		if rec.Label == "" {
			return stats, fmt.Errorf("line %d: missing label", line)
		}
		if strings.TrimSpace(rec.Text) == "" {
			stats.SkippedEmptyText++
			continue
		}

		if err := writer.Write([]string{rec.Label, rec.Text, rec.Notes}); err != nil {
			return stats, fmt.Errorf("line %d: write csv: %w", line, err)
		}
		stats.Written++
	}
	if err := scanner.Err(); err != nil {
		if errors.Is(err, bufio.ErrTooLong) {
			return stats, fmt.Errorf("input line exceeds %d bytes: %w", opts.MaxLineBytes, err)
		}
		return stats, fmt.Errorf("scan input: %w", err)
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return stats, fmt.Errorf("flush csv: %w", err)
	}
	return stats, nil
}
