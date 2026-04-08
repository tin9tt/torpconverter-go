package torpconverter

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
