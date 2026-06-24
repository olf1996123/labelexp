package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/olf1996123/labelexp/internal/exporter"
)

var errHelp = errors.New("help requested")

type config struct {
	input        string
	out          string
	noHeader     bool
	maxLineBytes int
}

func parseArgs(args []string) (config, error) {
	cfg := config{out: "review.csv", maxLineBytes: exporter.DefaultMaxLineBytes}
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return cfg, errHelp
		case arg == "--out" || arg == "-out" || arg == "-o":
			i++
			if i >= len(args) {
				return cfg, fmt.Errorf("%s needs a value", arg)
			}
			cfg.out = args[i]
		case strings.HasPrefix(arg, "--out="):
			cfg.out = strings.TrimPrefix(arg, "--out=")
		case arg == "--no-header":
			cfg.noHeader = true
		case arg == "--max-line" || arg == "-max-line":
			i++
			if i >= len(args) {
				return cfg, fmt.Errorf("%s needs a value", arg)
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n <= 0 {
				return cfg, fmt.Errorf("%s must be a positive integer", arg)
			}
			cfg.maxLineBytes = n
		case strings.HasPrefix(arg, "--max-line="):
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "--max-line="))
			if err != nil || n <= 0 {
				return cfg, errors.New("--max-line must be a positive integer")
			}
			cfg.maxLineBytes = n
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown flag %s", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) != 1 {
		return cfg, fmt.Errorf("expected one input file, got %d", len(positional))
	}
	cfg.input = positional[0]
	if cfg.out == "" {
		return cfg, errors.New("--out must not be empty")
	}
	return cfg, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseArgs(args)
	if errors.Is(err, errHelp) {
		fmt.Fprintln(stdout, "usage: labelexp data.jsonl --out review.csv [--no-header] [--max-line bytes]")
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, "labelexp:", err)
		return 2
	}

	in, err := os.Open(cfg.input)
	if err != nil {
		fmt.Fprintln(stderr, "labelexp:", err)
		return 1
	}
	defer in.Close()

	out, err := os.Create(cfg.out)
	if err != nil {
		fmt.Fprintln(stderr, "labelexp:", err)
		return 1
	}
	defer out.Close()

	stats, err := exporter.Export(in, out, exporter.Options{
		NoHeader:     cfg.noHeader,
		MaxLineBytes: cfg.maxLineBytes,
	})
	if err != nil {
		fmt.Fprintln(stderr, "labelexp:", err)
		return 1
	}
	if err := out.Close(); err != nil {
		fmt.Fprintln(stderr, "labelexp:", err)
		return 1
	}
	fmt.Fprintf(stderr, "wrote %d rows to %s (blank=%d empty_text=%d)\n", stats.Written, cfg.out, stats.SkippedBlank, stats.SkippedEmptyText)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
