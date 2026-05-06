package main

import "fmt"

// Severity constants for [Issue].
const (
severityError   = "error"
severityWarning = "warning"
)

// Issue is a single validation finding within a timescript file.
type Issue struct {
// Line is the 1-based row number for CSV files, or the 1-based action index
// for JSON (funscript) files. 0 means file-level (not tied to a specific row).
Line     int
Severity string // "error" or "warning"
Message  string // human-readable description of the finding
}

// String returns a human-readable representation formatted for terminal output.
func (iss Issue) String() string {
if iss.Line > 0 {
return fmt.Sprintf("  [%s] line %d: %s", iss.Severity, iss.Line, iss.Message)
}
return fmt.Sprintf("  [%s] %s", iss.Severity, iss.Message)
}
