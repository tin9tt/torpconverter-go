// Package torpconverter implements timescript conversion between Fleshlight Launch,
// A10 Piston SA, and A10 Cyclone SA devices.
package torpconverter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// FLLToA10Piston converts a Fleshlight Launch timescript to A10 Piston SA rows.
func FLLToA10Piston(sheet FLLSheet) []A10PistonRow {
	return fllToA10Piston(sheet)
}

// A10PistonToFLL converts A10 Piston SA rows to a Fleshlight Launch timescript.
func A10PistonToFLL(rows []A10PistonRow) FLLSheet {
	return a10PistonToFLL(rows)
}

// FLLToA10Cyclone converts a Fleshlight Launch timescript to A10 Cyclone SA rows.
func FLLToA10Cyclone(sheet FLLSheet) []A10CycloneRow {
	return fllToA10Cyclone(sheet)
}

// A10CycloneToFLL converts A10 Cyclone SA rows to a Fleshlight Launch timescript.
func A10CycloneToFLL(rows []A10CycloneRow) FLLSheet {
	return a10CycloneToFLL(rows)
}

// ReadFLL parses a Fleshlight Launch timescript from JSON.
func ReadFLL(r io.Reader) (FLLSheet, error) {
	var sheet FLLSheet
	if err := json.NewDecoder(r).Decode(&sheet); err != nil {
		return FLLSheet{}, fmt.Errorf("torpconverter: parse FLL: %w", err)
	}
	return sheet, nil
}

// WriteFLL encodes a Fleshlight Launch timescript as JSON.
func WriteFLL(w io.Writer, sheet FLLSheet) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "")
	if err := enc.Encode(sheet); err != nil {
		return fmt.Errorf("torpconverter: write FLL: %w", err)
	}
	return nil
}

// ReadA10Piston parses A10 Piston SA rows from CSV (time, pos, speed).
func ReadA10Piston(r io.Reader) ([]A10PistonRow, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = 3

	var rows []A10PistonRow
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("torpconverter: parse A10Piston CSV: %w", err)
		}
		t, err1 := strconv.Atoi(strings.TrimSpace(rec[0]))
		p, err2 := strconv.Atoi(strings.TrimSpace(rec[1]))
		s, err3 := strconv.Atoi(strings.TrimSpace(rec[2]))
		if err1 != nil || err2 != nil || err3 != nil {
			return nil, fmt.Errorf("torpconverter: parse A10Piston CSV: invalid row %v", rec)
		}
		rows = append(rows, A10PistonRow{Time: t, Pos: p, Speed: s})
	}
	return rows, nil
}

// WriteA10Piston encodes A10 Piston SA rows as CSV.
func WriteA10Piston(w io.Writer, rows []A10PistonRow) error {
	cw := csv.NewWriter(w)
	for _, row := range rows {
		rec := []string{
			strconv.Itoa(row.Time),
			strconv.Itoa(row.Pos),
			strconv.Itoa(row.Speed),
		}
		if err := cw.Write(rec); err != nil {
			return fmt.Errorf("torpconverter: write A10Piston CSV: %w", err)
		}
	}
	cw.Flush()
	return cw.Error()
}

// ReadA10Cyclone parses A10 Cyclone SA rows from CSV (time, dir, speed).
func ReadA10Cyclone(r io.Reader) ([]A10CycloneRow, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	cr.FieldsPerRecord = 3

	var rows []A10CycloneRow
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("torpconverter: parse A10Cyclone CSV: %w", err)
		}
		t, err1 := strconv.Atoi(strings.TrimSpace(rec[0]))
		d, err2 := strconv.Atoi(strings.TrimSpace(rec[1]))
		s, err3 := strconv.Atoi(strings.TrimSpace(rec[2]))
		if err1 != nil || err2 != nil || err3 != nil {
			return nil, fmt.Errorf("torpconverter: parse A10Cyclone CSV: invalid row %v", rec)
		}
		rows = append(rows, A10CycloneRow{Time: t, Dir: d, Speed: s})
	}
	return rows, nil
}

// WriteA10Cyclone encodes A10 Cyclone SA rows as CSV.
func WriteA10Cyclone(w io.Writer, rows []A10CycloneRow) error {
	cw := csv.NewWriter(w)
	for _, row := range rows {
		rec := []string{
			strconv.Itoa(row.Time),
			strconv.Itoa(row.Dir),
			strconv.Itoa(row.Speed),
		}
		if err := cw.Write(rec); err != nil {
			return fmt.Errorf("torpconverter: write A10Cyclone CSV: %w", err)
		}
	}
	cw.Flush()
	return cw.Error()
}
