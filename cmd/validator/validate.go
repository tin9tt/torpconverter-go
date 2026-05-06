package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// validateFLL validates a Fleshlight Launch funscript read from r.
//
// Rules:
//   - Must be valid JSON.
//   - version must be non-empty (warning if empty).
//   - range should be in [0, 100] (warning if outside).
//   - Each action: pos in [0, 100], at >= 0.
//   - at values must be non-decreasing.
//
// Issue.Line is the 1-based index into the actions array, not a source line number.
func validateFLL(r io.Reader) []Issue {
	var raw struct {
		Version string `json:"version"`
		Range   int    `json:"range"`
		Actions []struct {
			Pos int `json:"pos"`
			At  int `json:"at"`
		} `json:"actions"`
	}

	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return []Issue{{Severity: severityError, Message: "JSON parse error: " + err.Error()}}
	}

	var issues []Issue
	add := func(line int, sev, msg string) {
		issues = append(issues, Issue{Line: line, Severity: sev, Message: msg})
	}

	if raw.Version == "" {
		add(0, severityWarning, "version field is empty")
	}
	if raw.Range < 0 || raw.Range > 100 {
		add(0, severityWarning, fmt.Sprintf("range %d is outside [0, 100]", raw.Range))
	}

	prevAt := -1
	for i, a := range raw.Actions {
		line := i + 1
		if a.Pos < 0 || a.Pos > 100 {
			add(line, severityError, fmt.Sprintf("actions[%d].pos %d is outside [0, 100]", i, a.Pos))
		}
		if a.At < 0 {
			add(line, severityError, fmt.Sprintf("actions[%d].at %d is negative", i, a.At))
		}
		if prevAt >= 0 && a.At < prevAt {
			add(line, severityError, fmt.Sprintf("actions[%d].at %d precedes previous at %d (non-monotonic)", i, a.At, prevAt))
		}
		prevAt = a.At
	}

	return issues
}

// validateA10Piston validates an A10 Piston SA CSV file read from r.
//
// Expected columns: time (0.1s units, non-decreasing), pos (200), speed (100).00
// Non-zero speed outside the practical range [3, 30] is reported as a warning.
func validateA10Piston(r io.Reader) []Issue {
	rows, err := readCSVRows(r)
	if err != nil {
		return []Issue{{Severity: severityError, Message: "CSV parse error: " + err.Error()}}
	}

	var issues []Issue
	add := func(line int, sev, msg string) {
		issues = append(issues, Issue{Line: line, Severity: sev, Message: msg})
	}

	prevTime := -1
	for i, rec := range rows {
		line := i + 1
		if len(rec) != 3 {
			add(line, severityError, fmt.Sprintf("expected 3 fields, got %d", len(rec)))
			continue
		}

		t, err1 := strconv.Atoi(strings.TrimSpace(rec[0]))
		pos, err2 := strconv.Atoi(strings.TrimSpace(rec[1]))
		speed, err3 := strconv.Atoi(strings.TrimSpace(rec[2]))
		if err1 != nil || err2 != nil || err3 != nil {
			add(line, severityError, fmt.Sprintf("non-integer field: %v", rec))
			continue
		}

		if t < 0 {
			add(line, severityError, fmt.Sprintf("time %d is negative", t))
		}
		if prevTime >= 0 && t < prevTime {
			add(line, severityError, fmt.Sprintf("time %d precedes previous %d (non-monotonic)", t, prevTime))
		}
		prevTime = t

		if pos < 0 || pos > 200 {
			add(line, severityError, fmt.Sprintf("pos %d is outside [0, 200]", pos))
		}
		if speed < 0 || speed > 100 {
			add(line, severityError, fmt.Sprintf("speed %d is outside [0, 100]", speed))
		} else if speed != 0 && (speed < 3 || speed > 30) {
			add(line, severityWarning, fmt.Sprintf("speed %d is outside practical range [3, 30] (or 0=stop)", speed))
		}
	}

	return issues
}

// validateA10Cyclone validates an A10 Cyclone SA CSV file read from r.
//
// Expected columns: time (0.1s units, non-decreasing), dir (0=CW or 1=CCW), speed (100).0
// Non-zero speed outside the practical range [45, 80] is reported as a warning.
func validateA10Cyclone(r io.Reader) []Issue {
	rows, err := readCSVRows(r)
	if err != nil {
		return []Issue{{Severity: severityError, Message: "CSV parse error: " + err.Error()}}
	}

	var issues []Issue
	add := func(line int, sev, msg string) {
		issues = append(issues, Issue{Line: line, Severity: sev, Message: msg})
	}

	prevTime := -1
	for i, rec := range rows {
		line := i + 1
		if len(rec) != 3 {
			add(line, severityError, fmt.Sprintf("expected 3 fields, got %d", len(rec)))
			continue
		}

		t, err1 := strconv.Atoi(strings.TrimSpace(rec[0]))
		dir, err2 := strconv.Atoi(strings.TrimSpace(rec[1]))
		speed, err3 := strconv.Atoi(strings.TrimSpace(rec[2]))
		if err1 != nil || err2 != nil || err3 != nil {
			add(line, severityError, fmt.Sprintf("non-integer field: %v", rec))
			continue
		}

		if t < 0 {
			add(line, severityError, fmt.Sprintf("time %d is negative", t))
		}
		if prevTime >= 0 && t < prevTime {
			add(line, severityError, fmt.Sprintf("time %d precedes previous %d (non-monotonic)", t, prevTime))
		}
		prevTime = t

		if dir != 0 && dir != 1 {
			add(line, severityError, fmt.Sprintf("dir %d is not 0 (CW) or 1 (CCW)", dir))
		}
		if speed < 0 || speed > 100 {
			add(line, severityError, fmt.Sprintf("speed %d is outside [0, 100]", speed))
		} else if speed != 0 && (speed < 45 || speed > 80) {
			add(line, severityWarning, fmt.Sprintf("speed %d is outside practical range [45, 80] (or 0=stop)", speed))
		}
	}

	return issues
}

// readCSVRows reads all rows from r as CSV with flexible field count.
func readCSVRows(r io.Reader) ([][]string, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = -1
	return cr.ReadAll()
}
