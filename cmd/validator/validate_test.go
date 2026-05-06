package main

import (
	"strings"
	"testing"
)

// ---- validateFLL ----

func TestValidateFLL_Valid(t *testing.T) {
	input := `{"version":"1.0","range":90,"actions":[{"pos":0,"at":0},{"pos":100,"at":500}]}`
	issues := validateFLL(strings.NewReader(input))
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %v", issues)
	}
}

func TestValidateFLL_BadJSON(t *testing.T) {
	issues := validateFLL(strings.NewReader(`not json`))
	if len(issues) != 1 || issues[0].Severity != severityError {
		t.Errorf("expected 1 error, got %v", issues)
	}
}

func TestValidateFLL_PosOutOfRange(t *testing.T) {
	input := `{"version":"1.0","range":90,"actions":[{"pos":101,"at":0}]}`
	issues := validateFLL(strings.NewReader(input))
	if !hasErrors(issues) {
		t.Error("expected error for pos=101")
	}
}

func TestValidateFLL_NonMonotonicAt(t *testing.T) {
	input := `{"version":"1.0","range":90,"actions":[{"pos":50,"at":500},{"pos":50,"at":100}]}`
	issues := validateFLL(strings.NewReader(input))
	if !hasErrors(issues) {
		t.Error("expected error for non-monotonic at")
	}
}

func TestValidateFLL_EmptyVersion(t *testing.T) {
	input := `{"version":"","range":90,"actions":[]}`
	issues := validateFLL(strings.NewReader(input))
	if len(issues) != 1 || issues[0].Severity != severityWarning {
		t.Errorf("expected 1 warning for empty version, got %v", issues)
	}
}

func TestValidateFLL_RangeOutOfBounds(t *testing.T) {
	input := `{"version":"1.0","range":150,"actions":[]}`
	issues := validateFLL(strings.NewReader(input))
	if len(issues) != 1 || issues[0].Severity != severityWarning {
		t.Errorf("expected 1 warning for range=150, got %v", issues)
	}
}

// ---- validateA10Piston ----

func TestValidateA10Piston_Valid(t *testing.T) {
	input := "0,100,10\n10,50,15\n20,0,0\n"
	issues := validateA10Piston(strings.NewReader(input))
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %v", issues)
	}
}

func TestValidateA10Piston_PosOutOfRange(t *testing.T) {
	input := "0,201,10\n"
	issues := validateA10Piston(strings.NewReader(input))
	if !hasErrors(issues) {
		t.Error("expected error for pos=201")
	}
}

func TestValidateA10Piston_SpeedLowWarning(t *testing.T) {
	input := "0,100,2\n"
	issues := validateA10Piston(strings.NewReader(input))
	if len(issues) != 1 || issues[0].Severity != severityWarning {
		t.Errorf("expected 1 warning for speed=2, got %v", issues)
	}
}

func TestValidateA10Piston_SpeedZeroNoWarning(t *testing.T) {
	input := "0,100,0\n"
	issues := validateA10Piston(strings.NewReader(input))
	if len(issues) != 0 {
		t.Errorf("expected no issues for speed=0 (stop), got %v", issues)
	}
}

func TestValidateA10Piston_NonMonotonicTime(t *testing.T) {
	input := "10,100,10\n5,50,10\n"
	issues := validateA10Piston(strings.NewReader(input))
	if !hasErrors(issues) {
		t.Error("expected error for non-monotonic time")
	}
}

// ---- validateA10Cyclone ----

func TestValidateA10Cyclone_Valid(t *testing.T) {
	input := "0,0,60\n10,1,70\n20,0,0\n"
	issues := validateA10Cyclone(strings.NewReader(input))
	if len(issues) != 0 {
		t.Errorf("expected no issues, got %v", issues)
	}
}

func TestValidateA10Cyclone_DirInvalid(t *testing.T) {
	input := "0,2,60\n"
	issues := validateA10Cyclone(strings.NewReader(input))
	if !hasErrors(issues) {
		t.Error("expected error for dir=2")
	}
}

func TestValidateA10Cyclone_SpeedLowWarning(t *testing.T) {
	input := "0,0,44\n"
	issues := validateA10Cyclone(strings.NewReader(input))
	if len(issues) != 1 || issues[0].Severity != severityWarning {
		t.Errorf("expected 1 warning for speed=44, got %v", issues)
	}
}

func TestValidateA10Cyclone_SpeedHighWarning(t *testing.T) {
	input := "0,0,81\n"
	issues := validateA10Cyclone(strings.NewReader(input))
	if len(issues) != 1 || issues[0].Severity != severityWarning {
		t.Errorf("expected 1 warning for speed=81, got %v", issues)
	}
}

func TestValidateA10Cyclone_SpeedZeroNoWarning(t *testing.T) {
	input := "0,0,0\n"
	issues := validateA10Cyclone(strings.NewReader(input))
	if len(issues) != 0 {
		t.Errorf("expected no issues for speed=0 (stop), got %v", issues)
	}
}

// ---- detectCSVType ----

func TestDetectCSVType_A10Piston(t *testing.T) {
	data := []byte("0,150,10\n10,50,15\n")
	if got := detectCSVType(data); got != "a10piston" {
		t.Errorf("expected a10piston, got %s", got)
	}
}

func TestDetectCSVType_A10Cyclone(t *testing.T) {
	data := []byte("0,0,60\n10,1,70\n")
	if got := detectCSVType(data); got != "a10cyclone" {
		t.Errorf("expected a10cyclone, got %s", got)
	}
}

func TestDetectCSVType_Empty(t *testing.T) {
	data := []byte("")
	if got := detectCSVType(data); got != "a10cyclone" {
		t.Errorf("expected a10cyclone for empty input, got %s", got)
	}
}
