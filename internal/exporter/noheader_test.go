package exporter

import (
	"bytes"
	"strings"
	"testing"
)

func TestExportNoHeaderSkipsHeader(t *testing.T) {
	var out bytes.Buffer
	stats, err := Export(strings.NewReader(`{"text":"alpha","label":"keep"}`+"\n"), &out, Options{NoHeader: true})
	if err != nil {
		t.Fatalf("Export returned error: %v", err)
	}
	if stats.Written != 1 {
		t.Fatalf("written = %d, want 1", stats.Written)
	}
	want := "keep,alpha,\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}
