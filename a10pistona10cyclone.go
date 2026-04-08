package torpconverter

// A10PistonToA10Cyclone converts A10 Piston SA rows to A10 Cyclone SA rows
// via an intermediate Fleshlight Launch (FLL) representation.
func A10PistonToA10Cyclone(rows []A10PistonRow) []A10CycloneRow {
	return FLLToA10Cyclone(A10PistonToFLL(rows))
}

// A10CycloneToA10Piston converts A10 Cyclone SA rows to A10 Piston SA rows
// via an intermediate Fleshlight Launch (FLL) representation.
func A10CycloneToA10Piston(rows []A10CycloneRow) []A10PistonRow {
	return FLLToA10Piston(A10CycloneToFLL(rows))
}
