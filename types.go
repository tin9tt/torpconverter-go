package torpconverter

import (
	"encoding/json"
	"fmt"
)

// FLLSheet is a Fleshlight Launch timescript.
// Time (At) is in milliseconds (0.001-second units).
// Position (Pos) is in the range 0–100.
type FLLSheet struct {
	Version  string      `json:"version"`
	Inverted bool        `json:"inverted"`
	Range    int         `json:"range"`
	Actions  []FLLAction `json:"actions"`
}

// FLLAction is a single action entry in a Fleshlight Launch timescript.
type FLLAction struct {
	Pos int `json:"pos"` // 0–100
	At  int `json:"at"`  // milliseconds
}

// UnmarshalJSON implements [json.Unmarshaler] so that floating-point at and pos
// values (as sometimes written by third-party tools) are accepted and truncated
// to int.
func (a *FLLAction) UnmarshalJSON(b []byte) error {
	var raw struct {
		Pos json.Number `json:"pos"`
		At  json.Number `json:"at"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	pos, err := raw.Pos.Float64()
	if err != nil {
		return fmt.Errorf("FLLAction.pos: %w", err)
	}
	at, err := raw.At.Float64()
	if err != nil {
		return fmt.Errorf("FLLAction.at: %w", err)
	}
	a.Pos = int(pos)
	a.At = int(at)
	return nil
}

// A10PistonRow is a single row in an A10 Piston SA timescript (CSV).
// Time is in 0.1-second units; Pos is 0–200; Speed is 0–100 (practical: 3–30).
type A10PistonRow struct {
	Time  int
	Pos   int
	Speed int
}

// A10CycloneRow is a single row in an A10 Cyclone SA timescript (CSV).
// Time is in 0.1-second units; Dir is 0 (clockwise) or 1 (counter-clockwise); Speed is 0–100 (practical: 45–80).
type A10CycloneRow struct {
	Time  int
	Dir   int
	Speed int
}
