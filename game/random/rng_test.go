package random

import (
	"math"
	"testing"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestVBADefaultSequence(t *testing.T) {
	// Documented VBA Rnd() default unseeded sequence (initial seed 0x50000).
	want := []float32{
		0.7055475,
		0.533424,
		0.5795186,
		0.2895625,
		0.301948,
	}

	rng := New()
	for i, w := range want {
		got := rng.Rnd()
		if !almostEqual(float64(got), float64(w), 1e-6) {
			t.Fatalf("step %d: got %.7f, want %.7f", i+1, got, w)
		}
	}
}

func TestVBARndZeroRepeatsLast(t *testing.T) {
	rng := New()
	first := rng.Rnd()
	repeat := rng.RndArg(0)
	if first != repeat {
		t.Fatalf("Rnd(0) = %v, want %v", repeat, first)
	}
}

func TestVBARndNegativeAndReset(t *testing.T) {
	// Verified VBA: Rnd(-1) -> 0.22400701...
	rng := New()
	got := rng.RndArg(-1)
	if !almostEqual(float64(got), 0.22400701, 1e-6) {
		t.Fatalf("Rnd(-1) = %.8f, want 0.22400701", got)
	}

	// Verified VBA: Rnd(-1); Randomize 1 -> 0.3335753, 0.06816387, 0.5938293, 0.7660395, 0.1892894
	want := []float32{
		0.3335753,
		0.06816387,
		0.5938293,
		0.7660395,
		0.1892894,
	}
	rng.Reset(1)
	for i, w := range want {
		v := rng.Rnd()
		if !almostEqual(float64(v), float64(w), 1e-6) {
			t.Fatalf("Reset(1) step %d: got %.7f, want %.7f", i+1, v, w)
		}
	}

	// Resetting again from any state must reproduce the exact same sequence.
	rng2 := NewSeeded(1)
	for i, w := range want {
		v := rng2.Rnd()
		if !almostEqual(float64(v), float64(w), 1e-6) {
			t.Fatalf("NewSeeded(1) step %d: got %.7f, want %.7f", i+1, v, w)
		}
	}
}

func TestRollChaosLevels(t *testing.T) {
	rng := NewSeeded(42)

	// Pure order returns 0.5 without consuming RNG.
	seedBefore := rng.Seed()
	if got := rng.Roll(-1.0); got != 0.5 {
		t.Fatalf("Roll(-1.0) = %v, want 0.5", got)
	}
	if rng.Seed() != seedBefore {
		t.Fatalf("Roll(-1.0) should not advance seed")
	}

	// Neutral plane matches Rnd64 directly.
	expected := NewSeeded(42).Rnd64()
	if got := rng.Roll(0); got != expected {
		t.Fatalf("Roll(0) = %v, want %v", got, expected)
	}

	// Pure chaos returns 0, 0.5, or 1.
	for range 20 {
		v := rng.Roll(1.0)
		if v != 0 && v != 0.5 && v != 1 {
			t.Fatalf("Roll(1.0) = %v, want 0, 0.5, or 1", v)
		}
	}

	// Intermediate chaos stays in [0, 1].
	for _, chaos := range []float32{-0.5, 0.5} {
		for range 50 {
			v := rng.Roll(chaos)
			if v < 0 || v > 1 {
				t.Fatalf("Roll(%v) = %v out of [0,1]", chaos, v)
			}
		}
	}
}

func TestBellCurveExpectancy(t *testing.T) {
	rng := NewSeeded(12345)
	const n = 5000
	for _, peak := range []float64{0.25, 0.5, 0.75} {
		var sum float64
		for range n {
			v := rng.Bell(peak, 2)
			if v < 0 || v > 1 {
				t.Fatalf("Bell(%v) = %v out of [0,1]", peak, v)
			}
			sum += v
		}
		mean := sum / n
		if !almostEqual(mean, peak, 0.05) {
			t.Fatalf("Bell(%v) mean = %.4f, expected near %.2f", peak, mean, peak)
		}
	}
}

func TestSharpJumpProbability(t *testing.T) {
	// Examples directly from the mstd_math.txt comment header.
	cases := []struct {
		x    float64
		want float64
	}{
		{-2, 3.43411903520884e-2},
		{-1, 0.1},
		{-0.5, 0.5},
		{0, 0.9},
		{0.5, 0.948735306213297},
		{1, 0.965658809647912},
		{2, 0.979344013164649},
	}
	for _, tc := range cases {
		got := SharpJumpProbability(tc.x, -0.5, 0, 0.9)
		if !almostEqual(got, tc.want, 1e-12) {
			t.Errorf("SharpJumpProbability(%v) = %.15f, want %.15f", tc.x, got, tc.want)
		}
	}
}

func TestMathHelpers(t *testing.T) {
	if got := RandomInt(0.0, 1, 6); got != 1 {
		t.Errorf("RandomInt(0.0, 1, 6) = %d, want 1", got)
	}
	if got := RandomInt(0.999999, 1, 6); got != 6 {
		t.Errorf("RandomInt(0.999999, 1, 6) = %d, want 6", got)
	}
	if !RandomBool(0.1) || RandomBool(0.9) {
		t.Errorf("RandomBool mismatch")
	}
	if got := RandomRound(5.3, 0.2); got != 6 {
		t.Errorf("RandomRound(5.3, 0.2) = %v, want 6", got)
	}
	if got := RandomRound(5.3, 0.5); got != 5 {
		t.Errorf("RandomRound(5.3, 0.5) = %v, want 5", got)
	}
	if got := Round(3.456, 2); !almostEqual(got, 3.46, 1e-12) {
		t.Errorf("Round(3.456, 2) = %v, want 3.46", got)
	}
	if got := RandomVariation(0.2, 0.5); !almostEqual(got, 1.0, 1e-12) {
		t.Errorf("RandomVariation(0.2, 0.5) = %v, want 1.0", got)
	}
	if got := RandomVariation(2.0, 0.0); !almostEqual(got, 0.5, 1e-12) {
		t.Errorf("RandomVariation(2.0, 0.0) = %v, want 0.5", got)
	}
	if got := RandomVariation(2.0, 1.0); !almostEqual(got, 2.0, 1e-12) {
		t.Errorf("RandomVariation(2.0, 1.0) = %v, want 2.0", got)
	}

	rng := NewSeeded(7)
	if idx := rng.SelectByWeights([]float64{1, 3}, 0.2); idx != 0 {
		t.Errorf("SelectByWeights(0.2) = %d, want 0", idx)
	}
	if idx := rng.SelectByWeights([]float64{1, 3}, 0.3); idx != 1 {
		t.Errorf("SelectByWeights(0.3) = %d, want 1", idx)
	}

	if got := BitCount(0b1010_0101, true); got != 4 {
		t.Errorf("BitCount = %d, want 4", got)
	}
	if got := rng.BitSelect(0b1010_0101, true, 2); got != 2 {
		t.Errorf("BitSelect(2nd set bit) = %d, want 2", got)
	}

	line := DrawLine(1, 1, 5, 3)
	if len(line) != 5 || line[0] != [2]int{1, 1} || line[4] != [2]int{5, 3} {
		t.Errorf("DrawLine(1,1,5,3) = %v", line)
	}
}
