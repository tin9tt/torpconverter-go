// Command validator checks the structural integrity of timescript files used
// with Fleshlight Launch, A10 Piston SA, and A10 Cyclone SA devices.
//
// Usage:
//
//	validator [--type fll|a10piston|a10cyclone] <file> [<file>...]
//
// File type is auto-detected from the extension when --type is omitted:
//
//	.funscript  fll
//	.csv        a10piston or a10cyclone (inferred from second-column values)
//
// Auto-detection limitation: when all second-column values in a CSV file are 0
// or 1, the heuristic classifies the file as a10cyclone. Use --type a10piston
// to override when the A10 Piston file happens to contain only pos values of 0
// or 1.
//
// Exit codes:
//
//	0  all files passed
//	1  one or more validation errors found
//	2  program error (bad arguments, unreadable file, etc.)
package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	os.Exit(code)
}

// run executes the validator for the given CLI arguments.
// It returns 0 when all files pass, 1 when any file has validation errors,
// and a non-nil error on program failures (bad flags, bad --type value, or
// unreadable files).
func run(args []string) (int, error) {
	fs := flag.NewFlagSet("validator", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: validator [--type fll|a10piston|a10cyclone] <file> [<file>...]")
		fs.PrintDefaults()
	}
	fileType := fs.String("type", "", "file type: fll | a10piston | a10cyclone (auto-detect if omitted)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, nil
		}
		return 2, err
	}

	if *fileType != "" {
		norm := strings.ToLower(*fileType)
		if norm != "fll" && norm != "a10piston" && norm != "a10cyclone" {
			return 2, fmt.Errorf("unknown --type %q: must be fll, a10piston, or a10cyclone", *fileType)
		}
	}

	if fs.NArg() == 0 {
		fs.Usage()
		return 2, fmt.Errorf("at least one file is required")
	}

	exitCode := 0
	for _, path := range fs.Args() {
		issues, detectedType, err := checkFile(path, *fileType)
		if err != nil {
			return 2, fmt.Errorf("%s: %w", path, err)
		}

		status := "PASS"
		if hasErrors(issues) {
			exitCode = 1
			status = "FAIL"
		}
		fmt.Printf("%s [%s]: %s\n", path, detectedType, status)
		for _, iss := range issues {
			fmt.Println(iss)
		}
	}

	return exitCode, nil
}

// checkFile reads path and validates its contents as the given type.
// typ may be "fll", "a10piston", or "a10cyclone"; an empty string triggers
// auto-detection. It returns the issues found, the resolved type name, and
// any I/O error.
func checkFile(path, typ string) ([]Issue, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("read: %w", err)
	}

	resolved := typ
	if resolved == "" {
		resolved = detectType(path, data)
	}

	r := bytes.NewReader(data)
	switch strings.ToLower(resolved) {
	case "fll":
		return validateFLL(r), "fll", nil
	case "a10piston":
		return validateA10Piston(r), "a10piston", nil
	case "a10cyclone":
		return validateA10Cyclone(r), "a10cyclone", nil
	default:
		return []Issue{{Severity: severityError, Message: "cannot determine file type; use --type fll|a10piston|a10cyclone"}}, "unknown", nil
	}
}

// detectType infers the timescript format from path's extension and, for .csv
// files, from the second-column values (see [detectCSVType]).
func detectType(path string, data []byte) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".funscript":
		return "fll"
	case ".csv":
		return detectCSVType(data)
	default:
		return ""
	}
}

// detectCSVType distinguishes A10 Piston from A10 Cyclone by scanning the
// second column. Any value greater than 1 indicates A10 Piston (pos 0-200);
// if all second-column values are 0 or 1, the file is treated as A10 Cyclone
// (dir 0 or 1).
//
// Limitation: an A10 Piston file where all pos values happen to be 0 or 1
// will be misclassified. Use --type a10piston to override.
func detectCSVType(data []byte) string {
	cr := csv.NewReader(bytes.NewReader(data))
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1

	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil || len(rec) < 2 {
			continue
		}
		v, err := strconv.Atoi(strings.TrimSpace(rec[1]))
		if err != nil {
			continue
		}
		if v > 1 {
			return "a10piston"
		}
	}
	return "a10cyclone"
}

// hasErrors reports whether any issue in the slice has error severity.
func hasErrors(issues []Issue) bool {
	for _, iss := range issues {
		if iss.Severity == severityError {
			return true
		}
	}
	return false
}
