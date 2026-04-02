package rand

import "testing"

func TestStandard_Roll_InRange(t *testing.T) {
	rng := New()
	for range 100 {
		v := rng.Roll(6)
		if v < 1 || v > 6 {
			t.Errorf("Roll(6): expected [1,6], got %d", v)
		}
	}
}

func TestStandard_Roll_ZeroSides(t *testing.T) {
	rng := New()
	if got := rng.Roll(0); got != 0 {
		t.Errorf("Roll(0): expected 0, got %d", got)
	}
}

func TestStandard_Roll_NegativeSides(t *testing.T) {
	rng := New()
	if got := rng.Roll(-1); got != 0 {
		t.Errorf("Roll(-1): expected 0, got %d", got)
	}
}

func TestStandard_Intn_InRange(t *testing.T) {
	rng := New()
	for range 100 {
		v := rng.Intn(10)
		if v < 0 || v >= 10 {
			t.Errorf("Intn(10): expected [0,10), got %d", v)
		}
	}
}

func TestStandard_Intn_Zero(t *testing.T) {
	rng := New()
	if got := rng.Intn(0); got != 0 {
		t.Errorf("Intn(0): expected 0, got %d", got)
	}
}

func TestStandard_Intn_Negative(t *testing.T) {
	rng := New()
	if got := rng.Intn(-5); got != 0 {
		t.Errorf("Intn(-5): expected 0, got %d", got)
	}
}

func TestNewSeeded_Deterministic(t *testing.T) {
	a := NewSeeded(42)
	b := NewSeeded(42)
	for range 20 {
		if a.Roll(20) != b.Roll(20) {
			t.Error("same seed produced different Roll sequence")
		}
	}
}

func TestFixed_DefaultValue(t *testing.T) {
	f := NewFixed()
	if got := f.Roll(20); got < 1 || got > 20 {
		t.Errorf("NewFixed() Roll(20): expected [1,20], got %d", got)
	}
}

func TestFixed_Roll_Cycles(t *testing.T) {
	f := NewFixed(3, 7)
	first := f.Roll(20)
	second := f.Roll(20)
	third := f.Roll(20) // wraps back to first value
	if first == second {
		t.Error("expected different values on consecutive rolls")
	}
	if first != third {
		t.Errorf("expected cycling: first=%d third=%d", first, third)
	}
}

func TestFixed_Roll_ClampedToRange(t *testing.T) {
	f := NewFixed(5)
	v := f.Roll(6)
	if v < 1 || v > 6 {
		t.Errorf("Roll(6): expected [1,6], got %d", v)
	}
}

func TestFixed_Roll_ZeroSides(t *testing.T) {
	f := NewFixed(5)
	if got := f.Roll(0); got != 0 {
		t.Errorf("Roll(0): expected 0, got %d", got)
	}
}

func TestFixed_Intn_ReturnsModN(t *testing.T) {
	f := NewFixed(7)
	if got := f.Intn(5); got != 2 { // 7 % 5 = 2
		t.Errorf("Intn(5): expected 2, got %d", got)
	}
}

func TestFixed_Intn_Zero(t *testing.T) {
	f := NewFixed(5)
	if got := f.Intn(0); got != 0 {
		t.Errorf("Intn(0): expected 0, got %d", got)
	}
}

func TestNewUInt64_NonZero(t *testing.T) {
	// Statistical check: with 64-bit output, probability of zero is ~5e-20.
	if v := NewUInt64(); v == 0 {
		t.Error("NewUInt64: unexpectedly got 0")
	}
}
