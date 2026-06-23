package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const usageText = `evaldiff compares two evaluation runs.

usage:
  evaldiff <base.json> <new.json> [--threshold 0.02] [--json] [--fail-on-regression]

flags:
  --threshold, -t       minimum score delta that counts as a change (default 0.02)
  --json                print the report as JSON
  --fail-on-regression  exit 1 when any case regressed
`

// Options holds the parsed command line.
type Options struct {
	Base             string
	Next             string
	Threshold        float64
	Format           string
	FailOnRegression bool
	Help             bool
}

func parseArgs(args []string) (Options, error) {
	opts := Options{Threshold: 0.02, Format: "text"}
	positional := make([]string, 0, 2)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			opts.Help = true
		case arg == "--json":
			opts.Format = "json"
		case arg == "--fail-on-regression":
			opts.FailOnRegression = true
		case arg == "--threshold" || arg == "-t":
			i++
			if i >= len(args) {
				return opts, errors.New("--threshold needs a value")
			}
			value, err := strconv.ParseFloat(args[i], 64)
			if err != nil {
				return opts, fmt.Errorf("bad threshold %q", args[i])
			}
			opts.Threshold = value
		case strings.HasPrefix(arg, "--threshold="):
			value, err := strconv.ParseFloat(strings.TrimPrefix(arg, "--threshold="), 64)
			if err != nil {
				return opts, fmt.Errorf("bad threshold in %q", arg)
			}
			opts.Threshold = value
		case strings.HasPrefix(arg, "-") && arg != "-":
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if opts.Help {
		return opts, nil
	}
	if opts.Threshold < 0 {
		return opts, errors.New("threshold must not be negative")
	}
	if len(positional) != 2 {
		return opts, fmt.Errorf("want two run files, got %d", len(positional))
	}
	opts.Base = positional[0]
	opts.Next = positional[1]
	return opts, nil
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "evaldiff:", err)
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(2)
	}
	if opts.Help {
		fmt.Print(usageText)
		return
	}
	base, err := LoadRun(opts.Base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "evaldiff:", err)
		os.Exit(2)
	}
	next, err := LoadRun(opts.Next)
	if err != nil {
		fmt.Fprintln(os.Stderr, "evaldiff:", err)
		os.Exit(2)
	}
	report := Compare(base, next, opts.Threshold)
	if opts.Format == "json" {
		if err := WriteJSON(os.Stdout, report); err != nil {
			fmt.Fprintln(os.Stderr, "evaldiff:", err)
			os.Exit(2)
		}
	} else {
		WriteText(os.Stdout, report)
	}
	if opts.FailOnRegression && report.Regressions > 0 {
		os.Exit(1)
	}
}
