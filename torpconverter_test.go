package torpconverter

import (
	"strings"
	"testing"
)

// ---- Helper ----

func fllSheet(actions ...FLLAction) FLLSheet {
	return FLLSheet{Version: "1.0", Inverted: false, Range: 90, Actions: actions}
}

func act(pos, at int) FLLAction { return FLLAction{Pos: pos, At: at} }

// ---- launchSpeedToA10PistonSpeed ----

func TestLaunchSpeedToA10PistonSpeed(t *testing.T) {
	cases := []struct {
		ls   float64
		want int
	}{
		{0.0, 3}, // ≤ 2.5 → 3
		{2.5, 3},
		{3.0, 5},   // 3×18/5−6 = 4.8 → 5
		{4.0, 8},   // 4×18/5−6 = 8.4 → 8
		{5.0, 12},  // 5×18/5−6 = 12
		{6.0, 16},  // 6×18/5−6 = 15.6 → 16
		{7.0, 19},  // 7×18/5−6 = 19.2 → 19
		{8.0, 23},  // 8×18/5−6 = 22.8 → 23
		{9.0, 26},  // 9×18/5−6 = 26.4 → 26
		{10.0, 30}, // ≥ 10 → 30
		{20.0, 30},
	}
	for _, c := range cases {
		got := launchSpeedToA10PistonSpeed(c.ls)
		if got != c.want {
			t.Errorf("launchSpeedToA10PistonSpeed(%v) = %d, want %d", c.ls, got, c.want)
		}
	}
}

// ---- a10PistonSpeedToLaunchSpeed ----

func TestA10PistonSpeedToLaunchSpeed(t *testing.T) {
	cases := []struct {
		s    int
		want float64
	}{
		{3, 2.5},
		{30, 10.0},
	}
	for _, c := range cases {
		got := a10PistonSpeedToLaunchSpeed(c.s)
		if got != c.want {
			t.Errorf("a10PistonSpeedToLaunchSpeed(%d) = %v, want %v", c.s, got, c.want)
		}
	}
}

// ---- FLLToA10Piston ----

func TestFLLToA10Piston_basic(t *testing.T) {
	// FLL: pos=10@1000ms → pos=90@2000ms
	// |dp|=80, dt=1000ms → Launch速度=60×80/1000=4.8
	// A10速度=round(4.8×18/5−6)=round(11.28)=11
	// A10 row: Time=1000/100=10, Pos=90×2=180, Speed=11
	sheet := fllSheet(act(10, 1000), act(90, 2000))
	rows := FLLToA10Piston(sheet)
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
	r := rows[0]
	if r.Time != 10 || r.Pos != 180 || r.Speed != 11 {
		t.Errorf("got %+v, want {Time:10 Pos:180 Speed:11}", r)
	}
}

func TestFLLToA10Piston_skipZeroDp(t *testing.T) {
	// Two actions at same pos → should produce no row.
	sheet := fllSheet(act(50, 0), act(50, 1000))
	rows := FLLToA10Piston(sheet)
	if len(rows) != 0 {
		t.Errorf("expected 0 rows for zero dp, got %d", len(rows))
	}
}

func TestFLLToA10Piston_maxSpeed(t *testing.T) {
	// Very fast movement → Launch速度 > 10 → A10速度=30.
	sheet := fllSheet(act(0, 0), act(100, 100)) // dt=100ms, dp=100 → ls=60
	rows := FLLToA10Piston(sheet)
	if len(rows) != 1 || rows[0].Speed != 30 {
		t.Errorf("expected speed=30, got %+v", rows)
	}
}

func TestFLLToA10Piston_minSpeed(t *testing.T) {
	// Very slow movement → Launch速度 ≤ 2.5 → A10速度=3.
	// ls=2.5: dp=1, dt should give ls≤2.5 → dt ≥ 60×1/2.5=24ms
	sheet := fllSheet(act(0, 0), act(1, 100)) // dt=100ms, dp=1 → ls=60×1/100=0.6
	rows := FLLToA10Piston(sheet)
	if len(rows) != 1 || rows[0].Speed != 3 {
		t.Errorf("expected speed=3, got %+v", rows)
	}
}

// ---- A10PistonToFLL ----

func TestA10PistonToFLL_empty(t *testing.T) {
	sheet := A10PistonToFLL(nil)
	if len(sheet.Actions) != 0 {
		t.Errorf("expected no actions for empty input")
	}
}

func TestA10PistonToFLL_stop(t *testing.T) {
	// Row with s=0: device stops at its current estimated position.
	// Initial p1=0. Row 0 attempts full move from 0→100 but t3=10 is very close.
	// Row 1 has s=0: emits {pos: estimated_p1/2, at: 10×100=1000}.
	rows := []A10PistonRow{
		{Time: 0, Pos: 100, Speed: 15},
		{Time: 10, Pos: 100, Speed: 0},
		{Time: 20, Pos: 100, Speed: 15},
	}
	sheet := A10PistonToFLL(rows)
	// There should be an action at at=1000 (the stop row).
	found := false
	for _, a := range sheet.Actions {
		if a.At == 1000 {
			found = true
		}
	}
	if !found {
		t.Errorf("expected an action at at=1000 in %v", sheet.Actions)
	}
}

func TestA10PistonToFLL_fullMove(t *testing.T) {
	// Row 0: t=0, p=0 (initial pos)
	// Row 1: t=10, p=200, s=15 → p1=0, p2=200
	// Row 2: t=100 (t3, far away)
	// Launch速度 = (15+6)×5/18 = 5.833...
	// Δt = 60×|200-0|/5.833 ≈ 2057 (in 0.1s units = 205.7s) — clearly < t3=100?
	// Wait, t values are in 0.1s units. t3=100 means 10s. Δt in 0.1s units = 60×200/5.833 ≈ 2057.
	// 2057 >> 100-10=90, so this is the partial move case, not full move.
	// Let's use a more realistic setup: small dp, fast speed, short t3.
	// p1=0, p2=20, s2=30 → ls=10 → Δt=60×20/10=120 (0.1s units = 12s)
	// t2=10, t3=200 → t2+Δt=130 < 200=t3 → full move
	rows := []A10PistonRow{
		{Time: 0, Pos: 0, Speed: 30},     // row 0 (initial state)
		{Time: 10, Pos: 20, Speed: 30},   // row 1: t2=10, p2=20, s2=30
		{Time: 200, Pos: 100, Speed: 15}, // row 2: t3=200
	}
	sheet := A10PistonToFLL(rows)
	if len(sheet.Actions) < 2 {
		t.Errorf("expected at least 2 actions for full move, got %d: %v", len(sheet.Actions), sheet.Actions)
	}
}

// ---- launchSpeedToA10CycloneSpeed ----

func TestLaunchSpeedToA10CycloneSpeed(t *testing.T) {
	cases := []struct {
		ls   float64
		want int
	}{
		{0.0, 45},
		{2.5, 45},
		{3.0, 47}, // round((3×14+100)/3) = round(142/3) = round(47.3) = 47
		{5.0, 57}, // round((5×14+100)/3) = round(170/3) = round(56.7) = 57
		{10.0, 80},
		{20.0, 80},
	}
	for _, c := range cases {
		got := launchSpeedToA10CycloneSpeed(c.ls)
		if got != c.want {
			t.Errorf("launchSpeedToA10CycloneSpeed(%v) = %d, want %d", c.ls, got, c.want)
		}
	}
}

// ---- a10CycloneSpeedToLaunchSpeed ----

func TestA10CycloneSpeedToLaunchSpeed(t *testing.T) {
	cases := []struct {
		s    int
		want float64
	}{
		{45, 2.5},
		{80, 10.0},
	}
	for _, c := range cases {
		got := a10CycloneSpeedToLaunchSpeed(c.s)
		if got != c.want {
			t.Errorf("a10CycloneSpeedToLaunchSpeed(%d) = %v, want %v", c.s, got, c.want)
		}
	}
}

// ---- FLLToA10Cyclone ----

func TestFLLToA10Cyclone_stop(t *testing.T) {
	// dp=0 → stop row.
	sheet := fllSheet(act(50, 0), act(50, 1000))
	rows := FLLToA10Cyclone(sheet)
	if len(rows) == 0 {
		t.Fatal("expected at least one row")
	}
	if rows[0].Speed != 0 {
		t.Errorf("expected stop row (speed=0), got %+v", rows[0])
	}
}

func TestFLLToA10Cyclone_forward(t *testing.T) {
	// p2-p1 > 0 → dir=0 (right).
	sheet := fllSheet(act(10, 0), act(90, 5000))
	rows := FLLToA10Cyclone(sheet)
	if len(rows) == 0 {
		t.Fatal("expected at least one row")
	}
	if rows[0].Dir != 0 {
		t.Errorf("expected dir=0 for forward move, got %d", rows[0].Dir)
	}
}

func TestFLLToA10Cyclone_backward(t *testing.T) {
	// p2-p1 < 0 → dir=1 (left).
	sheet := fllSheet(act(90, 0), act(10, 5000))
	rows := FLLToA10Cyclone(sheet)
	if len(rows) == 0 {
		t.Fatal("expected at least one row")
	}
	if rows[0].Dir != 1 {
		t.Errorf("expected dir=1 for backward move, got %d", rows[0].Dir)
	}
}

func TestFLLToA10Cyclone_intervalFilter(t *testing.T) {
	// Two rows less than 0.4s apart (dt=300ms) should produce only one row (first emitted).
	sheet := fllSheet(act(10, 0), act(90, 300), act(10, 600))
	rows := FLLToA10Cyclone(sheet)
	// First segment at t=0 should be emitted (interval from start is ≥400ms from init=-401).
	// Second segment at t=300ms: 300 - 0 = 300 < 400 → skip.
	speedNonZero := 0
	for _, r := range rows {
		if r.Speed > 0 {
			speedNonZero++
		}
	}
	if speedNonZero > 1 {
		t.Errorf("expected at most 1 non-stop row due to interval filter, got %d in %v", speedNonZero, rows)
	}
}

// ---- A10CycloneToFLL ----

func TestA10CycloneToFLL_empty(t *testing.T) {
	sheet := A10CycloneToFLL(nil)
	if len(sheet.Actions) != 0 {
		t.Errorf("expected no actions for empty input")
	}
}

func TestA10CycloneToFLL_basic(t *testing.T) {
	// Single segment: s=80 → Launch速度=10, dt=10 (0.1s) → dist=10×1000/60=166.7
	// Starting at pos=10, moving forward. 80-10=70 < 166.7, so hits far wall.
	rows := []A10CycloneRow{
		{Time: 0, Dir: 0, Speed: 80},
		{Time: 10, Dir: 0, Speed: 80},
	}
	sheet := A10CycloneToFLL(rows)
	if len(sheet.Actions) < 2 {
		t.Errorf("expected at least 2 actions, got %d: %v", len(sheet.Actions), sheet.Actions)
	}
	// All positions should be within [10, 90].
	for _, a := range sheet.Actions {
		if a.Pos < fllPosMin || a.Pos > fllPosMax {
			t.Errorf("position %d out of range [%d, %d]", a.Pos, fllPosMin, fllPosMax)
		}
	}
}

func TestA10CycloneToFLL_actionsAscending(t *testing.T) {
	// Timestamps in output should be non-decreasing.
	rows := []A10CycloneRow{
		{Time: 0, Dir: 0, Speed: 60},
		{Time: 20, Dir: 1, Speed: 60},
		{Time: 40, Dir: 0, Speed: 60},
	}
	sheet := A10CycloneToFLL(rows)
	for i := 1; i < len(sheet.Actions); i++ {
		if sheet.Actions[i].At < sheet.Actions[i-1].At {
			t.Errorf("non-ascending timestamps at index %d: %v", i, sheet.Actions)
			break
		}
	}
}

// ---- I/O round-trip ----

func TestReadWriteFLL(t *testing.T) {
	original := fllSheet(act(10, 1000), act(90, 2000))
	var buf strings.Builder
	if err := WriteFLL(&buf, original); err != nil {
		t.Fatal(err)
	}
	parsed, err := ReadFLL(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Actions) != len(original.Actions) {
		t.Errorf("action count mismatch: %d != %d", len(parsed.Actions), len(original.Actions))
	}
}

func TestReadWriteA10Piston(t *testing.T) {
	original := []A10PistonRow{{Time: 10, Pos: 20, Speed: 15}, {Time: 20, Pos: 180, Speed: 15}}
	var buf strings.Builder
	if err := WriteA10Piston(&buf, original); err != nil {
		t.Fatal(err)
	}
	parsed, err := ReadA10Piston(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != len(original) {
		t.Errorf("row count mismatch: %d != %d", len(parsed), len(original))
	}
	for i, r := range parsed {
		if r != original[i] {
			t.Errorf("row %d: got %+v, want %+v", i, r, original[i])
		}
	}
}

func TestReadWriteA10Cyclone(t *testing.T) {
	original := []A10CycloneRow{{Time: 10, Dir: 0, Speed: 50}, {Time: 20, Dir: 1, Speed: 60}}
	var buf strings.Builder
	if err := WriteA10Cyclone(&buf, original); err != nil {
		t.Fatal(err)
	}
	parsed, err := ReadA10Cyclone(strings.NewReader(buf.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != len(original) {
		t.Errorf("row count mismatch: %d != %d", len(parsed), len(original))
	}
	for i, r := range parsed {
		if r != original[i] {
			t.Errorf("row %d: got %+v, want %+v", i, r, original[i])
		}
	}
}

// ---- A10PistonToA10Cyclone / A10CycloneToA10Piston ----

func TestA10PistonToA10Cyclone_basic(t *testing.T) {
	rows := []A10PistonRow{
		{Time: 0, Pos: 0, Speed: 15},
		{Time: 10, Pos: 200, Speed: 15},
		{Time: 20, Pos: 0, Speed: 15},
	}
	result := A10PistonToA10Cyclone(rows)
	if len(result) == 0 {
		t.Error("expected at least one A10 Cyclone row")
	}
}

func TestA10CycloneToA10Piston_basic(t *testing.T) {
	rows := []A10CycloneRow{
		{Time: 0, Dir: 0, Speed: 60},
		{Time: 20, Dir: 1, Speed: 60},
		{Time: 40, Dir: 0, Speed: 60},
	}
	result := A10CycloneToA10Piston(rows)
	if len(result) == 0 {
		t.Error("expected at least one A10 Piston row")
	}
}
