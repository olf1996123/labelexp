package exporter

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestExportWritesHeaderAndRows(t *testing.T) {
	input := strings.Join([]string{
		`{"text":"alpha, beta","label":"keep","notes":"quoted"}`,
		"",
		`{"text":"gamma","label":"drop"}`,
	}, "\n")
	var out bytes.Buffer
	stats, err := Export(strings.NewReader(input), &out, Options{})
	if err != nil {
		t.Fatalf("Export returned error: %v", err)
	}
	if stats.Written != 2 {
		t.Fatalf("written = %d, want 2", stats.Written)
	}
	if stats.SkippedBlank != 1 {
		t.Fatalf("skipped blank = %d, want 1", stats.SkippedBlank)
	}
	want := "label,text,notes\nkeep,\"alpha, beta\",quoted\ndrop,gamma,\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}

func TestExportSkipsEmptyText(t *testing.T) {
	input := `{"text":"   ","label":"skip"}` + "\n" + `{"text":"ok","label":"keep"}`
	var out bytes.Buffer
	stats, err := Export(strings.NewReader(input), &out, Options{NoHeader: true})
	if err != nil {
		t.Fatalf("Export returned error: %v", err)
	}
	if stats.SkippedEmptyText != 1 || stats.Written != 1 {
		t.Fatalf("stats = %+v, want one skipped and one written", stats)
	}
	if out.String() != "keep,ok,\n" {
		t.Fatalf("output = %q", out.String())
	}
}

func TestExportRejectsMissingLabel(t *testing.T) {
	_, err := Export(strings.NewReader(`{"text":"x"}`), io.Discard, Options{})
	if err == nil || !strings.Contains(err.Error(), "missing label") {
		t.Fatalf("err = %v, want missing label", err)
	}
}

func TestExportRejectsInvalidJSON(t *testing.T) {
	_, err := Export(strings.NewReader("{not json}"), io.Discard, Options{})
	if err == nil || !strings.Contains(err.Error(), "invalid json") {
		t.Fatalf("err = %v, want invalid json", err)
	}
}

func TestExportScannerLimit(t *testing.T) {
	input := `{"text":"` + strings.Repeat("a", 80) + `","label":"x"}`
	_, err := Export(strings.NewReader(input), io.Discard, Options{MaxLineBytes: 32})
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("err = %v, want line limit error", err)
	}
}
