package torpconverter

import "math"

const (
	fllPosMin = 10  // FLL piston near end (A10サイクロン mode)
	fllPosMax = 90  // FLL piston far end  (A10サイクロン mode)
	a10cMin   = 45  // A10サイクロン speed minimum
	a10cMax   = 80  // A10サイクロン speed maximum
	lsMin     = 2.5 // Launch speed minimum
	lsMax     = 10.0
	// Minimum interval (in ms) between A10 Cyclone rows.
	// The spec says "前行からの経過時間が0.4秒未満" → skip row.
	minCycloneIntervalMs = 400 // 0.4s in ms (FLL at units are ms)
	// Launch stop prediction threshold: Launch speed lower bound
	lsLowerBound = 2.5
)

// fllToA10Cyclone implements the Fleshlight Launch → A10 Cyclone SA conversion.
//
// Algorithm (html/algorithm/fll_a10c.html):
//
// For each consecutive pair of FLL actions (p1,t1) → (p2,t2):
//
//   - |p2-p1| = 0: emit stop row (t1/100, 0, 0)
//
//   - |p2-p1| > 0:
//
//     dir: p2>p1 → 0 (right), p2<p1 → 1 (left)
//     Exception: if FLL piston direction changed from previous row, use opposite of previous dir.
//     Launch速度 = 60 × |p2-p1| / (t2-t1)
//     A10速度 = clamp(round((Launch速度×14+100)/3), 45, 80)
//
//     If elapsed from last A10 row < 0.4s → skip
//     Otherwise → emit (t1/100, dir, A10速度)
//
//     Launch停止予測時間 = t1 + |p2-p1| × 60 / 2.5
//     If Launch停止予測時間 < t2 → emit stop row at that time
func fllToA10Cyclone(sheet FLLSheet) []A10CycloneRow {
	actions := sheet.Actions
	var rows []A10CycloneRow

	// lastA10At tracks the FLL timestamp of the last emitted A10 row (ms).
	lastA10At := -minCycloneIntervalMs - 1
	// lastDir tracks the last emitted A10 cyclone direction.
	lastDir := -1
	// prevFLLDir: +1 = forward (pos increasing), -1 = backward, 0 = unknown
	prevFLLDir := 0

	for i := 0; i+1 < len(actions); i++ {
		a1, a2 := actions[i], actions[i+1]
		t1, p1 := a1.At, a1.Pos
		t2, p2 := a2.At, a2.Pos
		dp := p2 - p1
		absDp := abs(dp)
		dt := t2 - t1

		if absDp == 0 {
			// Stop state.
			rows = append(rows, A10CycloneRow{Time: t1 / 100, Dir: 0, Speed: 0})
			lastA10At = t1
			lastDir = 0
			prevFLLDir = 0
			continue
		}

		// Determine FLL piston direction for this segment.
		fllDir := 1
		if dp < 0 {
			fllDir = -1
		}

		// Determine A10 cyclone rotation direction.
		dir := a10CycloneDirFromFLL(dp, prevFLLDir, fllDir, lastDir)

		prevFLLDir = fllDir

		launchSpeed := 60.0 * float64(absDp) / float64(dt)
		a10Speed := launchSpeedToA10CycloneSpeed(launchSpeed)

		// Check 0.4s interval constraint.
		if t1-lastA10At >= minCycloneIntervalMs {
			rows = append(rows, A10CycloneRow{Time: t1 / 100, Dir: dir, Speed: a10Speed})
			lastA10At = t1
			lastDir = dir
		}

		// Add stop prediction row if FLL will stop before t2.
		// Launch停止予測時間 = t1 + |dp| × 60 / 2.5  (ms, since t is in ms)
		stopPredAt := float64(t1) + float64(absDp)*60.0/lsLowerBound
		if stopPredAt < float64(t2) {
			stopTime := int(math.Round(stopPredAt))
			if stopTime-lastA10At >= minCycloneIntervalMs {
				rows = append(rows, A10CycloneRow{Time: stopTime / 100, Dir: 0, Speed: 0})
				lastA10At = stopTime
				lastDir = 0
			}
		}
	}

	return rows
}

// a10CycloneDirFromFLL determines the A10 cyclone direction.
// When the FLL piston direction changes from prevFLLDir, use the opposite of lastDir.
func a10CycloneDirFromFLL(dp, prevFLLDir, fllDir, lastDir int) int {
	directionChanged := prevFLLDir != 0 && fllDir != prevFLLDir

	if directionChanged && lastDir >= 0 {
		// Opposite of previous A10 direction.
		return 1 - lastDir
	}

	// p2-p1 > 0 → forward → dir=0 (right rotation)
	if dp > 0 {
		return 0
	}
	return 1
}

// a10CycloneToFLL implements the A10 Cyclone SA → Fleshlight Launch conversion.
//
// Algorithm (html/algorithm/fll_a10c.html):
//
// For each row (t1,d1,s1) → (t2,d2,s2):
//
//   - Determine piston start direction (priority order):
//     1. Direction unchanged → keep FLL direction
//     2. Start pos close to near end → move forward
//     3. Start pos close to far end → move backward
//     4. Otherwise → reverse previous direction
//
//   - Launch速度 = clamp((s1×3−100)/14, 2.5, 10)
//
//   - Launch移動距離 = Launch速度 × (t2-t1)×100 / 60  (pos units, 0-100)
//
//   - Emit piston rows with bounce at fllPosMin(10) and fllPosMax(90).
func a10CycloneToFLL(rows []A10CycloneRow) FLLSheet {
	if len(rows) == 0 {
		return FLLSheet{Version: "1.0", Inverted: false, Range: 90}
	}

	var actions []FLLAction

	// Running piston state: position (0-100) and direction (+1=forward, -1=backward).
	curPos := float64(fllPosMin)
	pistonDir := 1 // start moving forward

	for i := 0; i+1 < len(rows); i++ {
		r1, r2 := rows[i], rows[i+1]
		t1, s1, d1 := r1.Time, r1.Speed, r1.Dir
		t2, d2 := r2.Time, r2.Dir

		launchSpeed := a10CycloneSpeedToLaunchSpeed(s1)

		// Update piston direction for this segment.
		pistonDir = choosePistonDir(d1, d2, curPos, pistonDir)

		// Launch移動距離 = Launch速度 × (t2-t1)×100 / 60
		// t2-t1 is in 0.1s units; ×100 converts to ms; /60 gives positions.
		dt := float64(t2-t1) * 100.0 // in ms (0.001s units)
		totalDist := launchSpeed * dt / 60.0

		// Emit the starting position at t1 (ms = t1 × 100).
		startAt := t1 * 100
		actions = append(actions, FLLAction{
			Pos: int(math.Round(curPos)),
			At:  startAt,
		})

		// Traverse totalDist with bouncing.
		remaining := totalDist
		timePerUnit := dt / totalDist // ms per position unit
		elapsed := 0.0

		for remaining > 0 {
			// Distance to the next wall in current direction.
			var distToWall float64
			if pistonDir > 0 {
				distToWall = float64(fllPosMax) - curPos
			} else {
				distToWall = curPos - float64(fllPosMin)
			}

			if distToWall <= 0 {
				// Already at wall — reverse.
				pistonDir = -pistonDir
				if pistonDir > 0 {
					distToWall = float64(fllPosMax) - curPos
				} else {
					distToWall = curPos - float64(fllPosMin)
				}
			}

			if remaining <= distToWall {
				// Move to final position without hitting a wall.
				curPos += float64(pistonDir) * remaining
				elapsed += remaining * timePerUnit
				remaining = 0
			} else {
				// Hit a wall.
				elapsed += distToWall * timePerUnit
				curPos += float64(pistonDir) * distToWall
				remaining -= distToWall
				pistonDir = -pistonDir

				// Emit wall-hit position (but not at the very end of the segment).
				if remaining > 0 {
					wallAt := startAt + int(math.Round(elapsed))
					actions = append(actions, FLLAction{
						Pos: int(math.Round(curPos)),
						At:  wallAt,
					})
				}
			}
		}
	}

	// Emit final position at the last row's time.
	last := rows[len(rows)-1]
	actions = append(actions, FLLAction{
		Pos: int(math.Round(curPos)),
		At:  last.Time * 100,
	})

	return FLLSheet{
		Version:  "1.0",
		Inverted: false,
		Range:    90,
		Actions:  actions,
	}
}

// choosePistonDir picks the FLL piston direction for a segment starting at curPos,
// given the A10 cyclone direction pair (d1 current, d2 next) and the previous piston direction.
//
// Priority (from spec):
//  1. Direction unchanged → keep prevDir
//  2. Start pos close to near end (≤ midpoint) → move forward (+1)
//  3. Start pos close to far end (> midpoint) → move backward (-1)
//  4. Otherwise → reverse prevDir
func choosePistonDir(d1, d2 int, curPos float64, prevDir int) int {
	mid := float64(fllPosMin+fllPosMax) / 2.0

	// Priority 1: rotation direction unchanged → keep.
	if d1 == d2 {
		return prevDir
	}

	// Priority 2: close to near end → forward.
	if curPos <= mid {
		return 1
	}

	// Priority 3: close to far end → backward.
	if curPos > mid {
		return -1
	}

	// Priority 4: reverse.
	return -prevDir
}

// launchSpeedToA10CycloneSpeed converts Launch速度 to A10 Cyclone SA speed.
// Formula: A10速度 = round((Launch速度×14+100)/3), clamped to [45, 80].
func launchSpeedToA10CycloneSpeed(ls float64) int {
	if ls <= lsMin {
		return a10cMin
	}
	if ls >= lsMax {
		return a10cMax
	}
	return clampInt(roundInt((ls*14.0+100.0)/3.0), a10cMin, a10cMax)
}

// a10CycloneSpeedToLaunchSpeed converts A10 Cyclone SA speed to Launch速度.
// Formula: Launch速度 = (s×3−100)/14, clamped to [2.5, 10].
func a10CycloneSpeedToLaunchSpeed(s int) float64 {
	if s <= a10cMin {
		return lsMin
	}
	if s >= a10cMax {
		return lsMax
	}
	v := (float64(s)*3.0 - 100.0) / 14.0
	if v < lsMin {
		return lsMin
	}
	if v > lsMax {
		return lsMax
	}
	return v
}
