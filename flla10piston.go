package torpconverter

import "math"

// fllToA10Piston implements the Fleshlight Launch → A10 Piston SA conversion.
//
// Algorithm (html/algorithm/fll_a10p.html):
//
//  1. For each consecutive pair of FLL actions (p1,t1) and (p2,t2):
//     - Skip if |p2-p1| = 0.
//     - Launch速度 = 60 × |p2-p1| / (t2-t1)  (t in ms)
//     - A10速度 = clamp(round(Launch速度 × 18/5 − 6), 3, 30)
//     - Output row: (t1/100, p2×2, A10速度)
func fllToA10Piston(sheet FLLSheet) []A10PistonRow {
	actions := sheet.Actions
	var rows []A10PistonRow

	for i := 0; i+1 < len(actions); i++ {
		a1, a2 := actions[i], actions[i+1]
		dt := a2.At - a1.At
		dp := abs(a2.Pos - a1.Pos)
		if dp == 0 || dt == 0 {
			continue
		}

		launchSpeed := 60.0 * float64(dp) / float64(dt)
		a10Speed := launchSpeedToA10PistonSpeed(launchSpeed)

		rows = append(rows, A10PistonRow{
			Time:  a1.At / 100,
			Pos:   a2.Pos * 2,
			Speed: a10Speed,
		})
	}
	return rows
}

// a10PistonToFLL implements the A10 Piston SA → Fleshlight Launch conversion.
//
// Algorithm (html/algorithm/fll_a10p.html):
//
// For each row (t2,p2,s2), previous accumulated position p1:
//   - Launch速度 = clamp((s2+6)×5/18, 2.5, 10)
//   - Δt = 60 × |p2-p1| / Launch速度  (result in ms, since p2/p1 in A10 units × conversion)
//   - s2=0: stop — output {pos:p1/2, at:t2×100}, update p1←p2
//   - s2≠0, t2+Δt < t3: full move — output two rows, p1←p2
//   - s2≠0, t2+Δt ≥ t3: partial move — output one row, p1←px
func a10PistonToFLL(rows []A10PistonRow) FLLSheet {
	if len(rows) == 0 {
		return FLLSheet{Version: "1.0", Inverted: false, Range: 90}
	}

	var actions []FLLAction
	// p1 tracks the running estimated position in A10 units (0-200).
	// The device starts at the home position (0 = front) before the first row.
	p1 := 0

	for i := 0; i < len(rows); i++ {
		row := rows[i]
		t2 := row.Time
		p2 := row.Pos
		s2 := row.Speed

		var t3 int
		if i+1 < len(rows) {
			t3 = rows[i+1].Time
		} else {
			// Last row: treat as if t3 is far enough in the future.
			t3 = t2 + 99999
		}

		if s2 == 0 {
			// Stop: emit current position at t2, update p1.
			actions = append(actions, FLLAction{
				Pos: p1 / 2,
				At:  t2 * 100,
			})
			p1 = p2
			continue
		}

		launchSpeed := a10PistonSpeedToLaunchSpeed(s2)

		dp := abs(p2 - p1)
		var deltaT float64
		if launchSpeed > 0 {
			// Δt in A10 time units (0.1s); convert to ms by × 100
			deltaT = 60.0 * float64(dp) / launchSpeed
		}

		// t2, t3 are in 0.1s units; deltaT is also in 0.1s units.
		if t2+int(math.Round(deltaT)) < t3 {
			// Full move: emit start; emit end only if there is actual movement.
			actions = append(actions, FLLAction{Pos: p1 / 2, At: t2 * 100})
			if dp > 0 {
				actions = append(actions, FLLAction{Pos: p2 / 2, At: (t2*100 + int(math.Round(deltaT*100)))})
			}
			p1 = p2
		} else {
			// Partial move: emit start only; estimate position at t3.
			actions = append(actions, FLLAction{
				Pos: p1 / 2,
				At:  t2 * 100,
			})
			if deltaT > 0 {
				// px = p1 + (p2-p1) × (t3-t2) / Δt
				px := float64(p1) + float64(p2-p1)*float64(t3-t2)/deltaT
				p1 = int(math.Round(px))
			} else {
				p1 = p2
			}
		}
	}

	return FLLSheet{
		Version:  "1.0",
		Inverted: false,
		Range:    90,
		Actions:  actions,
	}
}

// launchSpeedToA10PistonSpeed converts Launch速度 to A10 Piston SA speed.
// Formula: A10速度 = Launch速度 × 18/5 − 6, clamped to [3, 30].
// At Launch速度 ≤ 2.5 → 3 (minimum); ≥ 10 → 30 (maximum).
func launchSpeedToA10PistonSpeed(ls float64) int {
	if ls <= 2.5 {
		return 3
	}
	if ls >= 10 {
		return 30
	}
	return clampInt(roundInt(ls*18.0/5.0-6.0), 3, 30)
}

// a10PistonSpeedToLaunchSpeed converts A10 Piston SA speed to Launch速度.
// Formula: Launch速度 = (s + 6) × 5 / 18, clamped to [2.5, 10].
func a10PistonSpeedToLaunchSpeed(s int) float64 {
	if s <= 3 {
		return 2.5
	}
	if s >= 30 {
		return 10.0
	}
	v := float64(s+6) * 5.0 / 18.0
	if v < 2.5 {
		return 2.5
	}
	if v > 10.0 {
		return 10.0
	}
	return v
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func roundInt(f float64) int {
	return int(math.Round(f))
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
