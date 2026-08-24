package logmath

import (
	"math"
	"testing"
)

func TestLogSumExpPair(t *testing.T) {
	cases := []struct {
		name string
		a, b float64
		want float64
	}{
		{"both zero", math.Log(0.5), math.Log(0.5), math.Log(1.0)},
		{"one zero", LnZero, math.Log(0.3), math.Log(0.3)},
		{"both neg", math.Log(0.001), math.Log(0.002), math.Log(0.003)},
		{"small", math.Log(1e-300), math.Log(2e-300), math.Log(3e-300)},
		{"equal", math.Log(7), math.Log(7), math.Log(14)},
		{"big", math.Log(1e10), math.Log(1), math.Log(1e10 + 1)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := LogSumExp(c.a, c.b)
			if math.Abs(got-c.want) > 1e-12 {
				t.Errorf("LogSumExp(%g, %g) = %g, want %g", c.a, c.b, got, c.want)
			}
		})
	}
}

func TestLogSumExpVec(t *testing.T) {
	xs := []float64{math.Log(0.1), math.Log(0.2), math.Log(0.7)}
	got := LogSumExpVec(xs)
	want := 0.0 // log(1)
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("LogSumExpVec = %g, want %g (log of sum must be 0)", got, want)
	}

	empty := LogSumExpVec(nil)
	if !math.IsInf(empty, -1) {
		t.Errorf("LogSumExpVec(empty) = %g, want -Inf", empty)
	}

	shift := 100.0
	shifted := make([]float64, len(xs))
	for i, x := range xs {
		shifted[i] = x + shift
	}
	if math.Abs(LogSumExpVec(shifted)-(got+shift)) > 1e-9 {
		t.Errorf("LogSumExpVec not shift invariant: got %g, want %g", LogSumExpVec(shifted), got+shift)
	}
}

func TestLogSumExpVecNoUnderflow(t *testing.T) {
	xs := []float64{-700, -710, -720, -730}
	got := LogSumExpVec(xs)
	if !IsFinite(got) {
		t.Errorf("LogSumExpVec(%v) = %g, want finite (no underflow)", xs, got)
	}
	max := xs[0]
	for _, x := range xs {
		if x > max {
			max = x
		}
	}
	if got > max+math.Log(4)+1e-9 || got < max {
		t.Errorf("LogSumExpVec(%v) = %g, out of expected range [%g, %g]", xs, got, max, max+math.Log(4))
	}
}

func TestNormalizeLog(t *testing.T) {
	logs := []float64{math.Log(2), math.Log(3), math.Log(5)}
	probs, logZ := NormalizeLog(logs)
	if math.Abs(logZ-math.Log(10)) > 1e-12 {
		t.Errorf("logZ = %g, want %g", logZ, math.Log(10))
	}
	sum := Sum(probs)
	if math.Abs(sum-1) > 1e-12 {
		t.Errorf("normalized probs sum = %g, want 1", sum)
	}
	if math.Abs(probs[0]-0.2) > 1e-12 || math.Abs(probs[1]-0.3) > 1e-12 || math.Abs(probs[2]-0.5) > 1e-12 {
		t.Errorf("probs = %v, want [0.2 0.3 0.5]", probs)
	}
}

func TestNormalizeLogWithNegInf(t *testing.T) {
	probs, logZ := NormalizeLog([]float64{math.Log(0.25), LnZero, math.Log(0.75)})
	if math.Abs(logZ) > 1e-12 {
		t.Errorf("logZ = %g, want 0", logZ)
	}
	if probs[1] != 0 {
		t.Errorf("probs[1] = %g, want 0", probs[1])
	}
	if math.Abs(Sum(probs)-1) > 1e-12 {
		t.Errorf("sum = %g, want 1", Sum(probs))
	}
}

func TestLogSub(t *testing.T) {
	// log(0.8 - 0.3) = log 0.5
	got := LogSub(math.Log(0.8), math.Log(0.3))
	if math.Abs(got-math.Log(0.5)) > 1e-12 {
		t.Errorf("LogSub = %g, want %g", got, math.Log(0.5))
	}
	if !math.IsInf(LogSub(math.Log(0.3), math.Log(0.3)), -1) {
		t.Errorf("LogSub(equal) should be -Inf")
	}
}

func TestMaxIndex(t *testing.T) {
	if got := MaxIndex([]float64{0.1, 9, 3}); got != 1 {
		t.Errorf("MaxIndex = %d, want 1", got)
	}
	if got := MaxIndex([]float64{5, 5, 5}); got != 0 {
		t.Errorf("MaxIndex(tie) = %d, want 0", got)
	}
	if got := MaxIndex(nil); got != -1 {
		t.Errorf("MaxIndex(nil) = %d, want -1", got)
	}
}

func TestStatsHelpers(t *testing.T) {
	xs := []float64{1, 2, 3, 4}
	if got := Mean(xs); math.Abs(got-2.5) > 1e-12 {
		t.Errorf("Mean = %g, want 2.5", got)
	}
	if got := Min(xs); got != 1 {
		t.Errorf("Min = %g, want 1", got)
	}
	if got := MinIndex(xs); got != 0 {
		t.Errorf("MinIndex = %d, want 0", got)
	}
	if got := Var(xs); math.Abs(got-1.25) > 1e-12 {
		t.Errorf("Var = %g, want 1.25", got)
	}
	if got := Entropy([]float64{1, 0}); got != 0 {
		t.Errorf("Entropy(deterministic) = %g, want 0", got)
	}
	if got := Entropy([]float64{0.5, 0.5}); math.Abs(got-math.Log(2)) > 1e-12 {
		t.Errorf("Entropy(uniform) = %g, want ln2", got)
	}
	if got := KLDivergence([]float64{0.5, 0.5}, []float64{0.5, 0.5}); got != 0 {
		t.Errorf("KLDivergence(self) = %g, want 0", got)
	}
	if got := KLDivergence([]float64{1, 0}, []float64{0, 1}); !math.IsInf(got, 1) {
		t.Errorf("KLDivergence with zero q = %g, want +Inf", got)
	}
}

func TestSumToOne(t *testing.T) {
	if !SumToOne([]float64{0.5, 0.25, 0.25}) {
		t.Errorf("SumToOne([0.5 0.25 0.25]) = false, want true")
	}
	if SumToOne([]float64{0.5, 0.2, 0.25}) {
		t.Errorf("SumToOne([0.5 0.2 0.25]) = true, want false")
	}
}
