package viterbi

import (
	"math"
	"math/rand"
	"path/filepath"
	"testing"

	"hmm-viterbi/internal/fwdback"
	"hmm-viterbi/internal/spec"
)

func examplePath() string {
	return filepath.Join("..", "..", "example", "three-regime.json")
}

func equalPath(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestViterbiSimpleChain(t *testing.T) {
	m := spec.TwoStateSym()
	res, err := Decode(m)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	want := []int{1, 1, 1}
	if !equalPath(res.Path, want) {
		t.Errorf("path = %v, want %v", res.Path, want)
	}
	if math.Abs(res.LogProb-(-3.323820)) > 1e-4 {
		t.Errorf("LogProb = %g, want ≈ -3.3238", res.LogProb)
	}
	if err := res.Validate(m); err != nil {
		t.Errorf("Result.Validate: %v", err)
	}
	lp, err := JointLogProb(m, res.Path)
	if err != nil || math.Abs(lp-res.LogProb) > 1e-12 {
		t.Errorf("JointLogProb(path) = %g vs Result.LogProb %g", lp, res.LogProb)
	}
}

func TestViterbiTracksRegimeSwitches(t *testing.T) {
	m, err := spec.ParseFile(examplePath())
	if err != nil {
		t.Fatalf("ParseFile error: %v", err)
	}
	res, err := Decode(m)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	want := []int{}
	for _, seg := range [][]int{{0, 8}, {1, 8}, {2, 8}, {1, 8}, {0, 8}} {
		for i := 0; i < seg[1]; i++ {
			want = append(want, seg[0])
		}
	}
	if !equalPath(res.Path, want) {
		t.Errorf("path does not track embedded regime switches:\n got %v\nwant %v", res.Path, want)
	}
	if math.Abs(res.LogProb-(-21.424473)) > 1e-3 {
		t.Errorf("LogProb = %g, want ≈ -21.4245", res.LogProb)
	}
	runs := stateRuns(res.Path)
	if len(runs) != 5 {
		t.Errorf("expected 5 regime segments, got %d: %v", len(runs), runs)
	}
	for _, r := range runs {
		if r[1] != 8 {
			t.Errorf("regime segment length = %d, want 8 (runs=%v)", r[1], runs)
		}
	}
}

func stateRuns(path []int) [][2]int {
	if len(path) == 0 {
		return nil
	}
	runs := [][2]int{{path[0], 1}}
	for _, s := range path[1:] {
		last := &runs[len(runs)-1]
		if s == last[0] {
			last[1]++
		} else {
			runs = append(runs, [2]int{s, 1})
		}
	}
	return runs
}

func TestViterbiMatchesBruteForce(t *testing.T) {
	r := rand.New(rand.NewSource(20260823))
	for trial := 0; trial < 12; trial++ {
		n := 2 + r.Intn(2)  // 2..3
		m := 2 + r.Intn(2)  // 2..3
		tl := 2 + r.Intn(5) // 2..6
		model := spec.RandomModel(r, n, m, tl)
		res, err := Decode(model)
		if err != nil {
			t.Fatalf("trial %d Decode error: %v", trial, err)
		}
		bf, err := BruteForceBestPath(model)
		if err != nil {
			t.Fatalf("trial %d BruteForceBestPath error: %v", trial, err)
		}
		if !equalPath(res.Path, bf.Path) {
			t.Errorf("trial %d: Viterbi path %v != brute force best %v", trial, res.Path, bf.Path)
		}
		if math.Abs(res.LogProb-bf.LogProb) > 1e-9 {
			t.Errorf("trial %d: Viterbi logP %g != brute force %g", trial, res.LogProb, bf.LogProb)
		}
	}
}

func TestPathFollowsSymbolSwitch(t *testing.T) {
	m, err := spec.FromParts(
		[]string{"s0", "s1"},
		[]string{"x", "y"},
		[][]float64{{0.7, 0.3}, {0.3, 0.7}},
		[][]float64{{0.95, 0.05}, {0.05, 0.95}},
		[]float64{0.5, 0.5},
		[]string{"x", "x", "y", "x", "x"},
	)
	if err != nil {
		t.Fatalf("FromParts error: %v", err)
	}
	res, err := Decode(m)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	want := []int{0, 0, 1, 0, 0}
	if !equalPath(res.Path, want) {
		t.Errorf("path = %v, want %v (symbol switch must be tracked)", res.Path, want)
	}
}

func TestFlatEmissionDefersToTransitionPrior(t *testing.T) {
	m, err := spec.FromParts(
		[]string{"s0", "s1"},
		[]string{"x", "y"},
		[][]float64{{0.95, 0.05}, {0.05, 0.95}},
		[][]float64{{0.49, 0.51}, {0.51, 0.49}},
		[]float64{0.8, 0.2},
		[]string{"x", "x", "x", "x", "x", "x"},
	)
	if err != nil {
		t.Fatalf("FromParts error: %v", err)
	}
	if m.SymbolIndex("x") != 0 {
		t.Fatal("fixture setup broken")
	}
	if m.B[0][0] >= m.B[1][0] {
		t.Fatalf("fixture: emission argmax for x should be state 1 (B0x=%g B1x=%g)", m.B[0][0], m.B[1][0])
	}
	res, err := Decode(m)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	for tt, s := range res.Path {
		if s != 0 {
			t.Errorf("path[%d] = %d, want 0 (flat emission column must defer to transition prior)", tt, s)
		}
	}
}

func TestUnreachableStateNotLingering(t *testing.T) {
	m, err := spec.FromParts(
		[]string{"s0", "s1", "s2"},
		[]string{"a", "b", "c"},
		[][]float64{
			{0.98, 0.001, 0.019},
			{0.98, 0.001, 0.019},
			{0.98, 0.001, 0.019},
		},
		[][]float64{
			{0.90, 0.05, 0.05},
			{0.05, 0.90, 0.05},
			{0.05, 0.05, 0.90},
		},
		[]float64{0.4, 0.4, 0.2},
		[]string{"a", "a", "a", "a", "a", "a", "a", "a", "a", "a"},
	)
	if err != nil {
		t.Fatalf("FromParts error: %v", err)
	}
	res, err := Decode(m)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	for tt, s := range res.Path {
		if s == 1 {
			t.Errorf("path[%d] lingers in nearly-unreachable state 1", tt)
		}
	}
	if res.Path[0] != 0 {
		t.Errorf("path[0] = %d, want 0", res.Path[0])
	}
}

func TestViterbiBeatsGammaArgmax(t *testing.T) {
	m := spec.DivergenceModel()
	res, err := Decode(m)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	post, err := fwdback.Posterior(m)
	if err != nil {
		t.Fatalf("Posterior error: %v", err)
	}
	gammaPath := post.ArgmaxPath()

	if equalPath(gammaPath, res.Path) {
		t.Fatalf("fixture should diverge, but gamma argmax %v == viterbi %v", gammaPath, res.Path)
	}
	wantVp := []int{0, 0, 0, 0, 0, 0}
	if !equalPath(res.Path, wantVp) {
		t.Errorf("viterbi path = %v, want %v", res.Path, wantVp)
	}
	gammaJoint, err := JointLogProb(m, gammaPath)
	if err != nil {
		t.Fatalf("JointLogProb(gammaPath) error: %v", err)
	}
	if res.LogProb <= gammaJoint {
		t.Errorf("viterbi logP %g must exceed marginal-mode path logP %g", res.LogProb, gammaJoint)
	}
	bf, err := BruteForceBestPath(m)
	if err != nil {
		t.Fatalf("BruteForceBestPath error: %v", err)
	}
	if !equalPath(bf.Path, res.Path) {
		t.Errorf("viterbi path %v != brute-force best %v", res.Path, bf.Path)
	}
	if math.Abs(bf.LogProb-res.LogProb) > 1e-9 {
		t.Errorf("logP mismatch: viterbi %g vs brute force %g", res.LogProb, bf.LogProb)
	}
	if math.Abs(res.LogProb-(-6.490808)) > 1e-3 {
		t.Errorf("LogProb = %g, want ≈ -6.4908", res.LogProb)
	}
}

func TestTieBreakDeterministic(t *testing.T) {
	m, err := spec.FromParts(
		[]string{"s0", "s1"},
		[]string{"x", "y"},
		[][]float64{{0.5, 0.5}, {0.5, 0.5}},
		[][]float64{{0.5, 0.5}, {0.5, 0.5}},
		[]float64{0.5, 0.5},
		[]string{"x", "x", "x"},
	)
	if err != nil {
		t.Fatalf("FromParts error: %v", err)
	}
	r1, err := Decode(m)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	r2, err := Decode(m)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	if !equalPath(r1.Path, r2.Path) {
		t.Errorf("decode not deterministic: %v vs %v", r1.Path, r2.Path)
	}
	for tt, s := range r1.Path {
		if s != 0 {
			t.Errorf("path[%d] = %d, want 0 (tie must resolve to smallest index)", tt, s)
		}
	}
}

func TestJointLogProbErrors(t *testing.T) {
	m := spec.TwoStateSym()
	if _, err := JointLogProb(m, []int{1, 1}); err == nil {
		t.Error("path length mismatch: want error, got nil")
	}
	if _, err := JointLogProb(m, []int{5, 1, 1}); err == nil {
		t.Error("out-of-range state: want error, got nil")
	}
	if _, err := JointLogProb(nil, []int{1, 1, 1}); err == nil {
		t.Error("nil model: want error, got nil")
	}
}

func TestImpossibleModelError(t *testing.T) {
	m, err := spec.FromParts(
		[]string{"s0", "s1"},
		[]string{"x", "y"},
		[][]float64{{0.5, 0.5}, {0.5, 0.5}},
		[][]float64{{1.0, 0.0}, {1.0, 0.0}},
		[]float64{0.5, 0.5},
		[]string{"y", "x"},
	)
	if err != nil {
		t.Fatalf("FromParts error: %v", err)
	}
	if _, err := Decode(m); err == nil {
		t.Error("Decode with impossible observation: want error, got nil")
	}
}

func TestBruteForceGuards(t *testing.T) {
	m := spec.ThreeRegime()
	if _, err := BruteForceBestPath(m); err == nil {
		t.Error("BruteForceBestPath on large model: want error (too many paths), got nil")
	}
	if _, err := BruteForceLogProb(m); err == nil {
		t.Error("BruteForceLogProb on large model: want error (too many paths), got nil")
	}
}

func TestSegmentsAndPathDiff(t *testing.T) {
	segs := Segments([]int{0, 0, 1, 1, 1, 0})
	want := [][2]int{{0, 2}, {1, 3}, {0, 1}}
	if len(segs) != len(want) {
		t.Fatalf("Segments = %v, want %v", segs, want)
	}
	for i := range want {
		if segs[i] != want[i] {
			t.Errorf("Segments[%d] = %v, want %v", i, segs[i], want[i])
		}
	}
	if !EqualPaths([]int{1, 2}, []int{1, 2}) {
		t.Error("EqualPaths identical paths = false")
	}
	if EqualPaths([]int{1, 2}, []int{1, 3}) {
		t.Error("EqualPaths different paths = true")
	}
	diffs := DiffPositions([]int{0, 0, 1}, []int{0, 1, 1})
	if len(diffs) != 1 || diffs[0] != 1 {
		t.Errorf("DiffPositions = %v, want [1]", diffs)
	}
	m := spec.DivergenceModel()
	res, err := Decode(m)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	contrib, err := PerStepLogProb(m, res.Path)
	if err != nil {
		t.Fatalf("PerStepLogProb error: %v", err)
	}
	total := 0.0
	for _, c := range contrib {
		total += c
	}
	if math.Abs(total-res.LogProb) > 1e-9 {
		t.Errorf("sum of per-step contributions %g != path logP %g", total, res.LogProb)
	}
	if BestStateAt(res.Delta, 0) < 0 || MaxDeltaValue(res.Delta, 0) == math.Inf(-1) {
		t.Errorf("BestStateAt/MaxDeltaValue broken")
	}
}

func TestResultValidation(t *testing.T) {
	m := spec.TwoStateSym()
	res, err := Decode(m)
	if err != nil {
		t.Fatalf("Decode error: %v", err)
	}
	if names := res.StateNames(m); len(names) != 3 {
		t.Errorf("StateNames length = %d, want 3", len(names))
	}
	names := res.StateNames(m)
	for i, name := range names {
		if name != m.States[res.Path[i]] {
			t.Errorf("StateNames[%d] = %q, want %q", i, name, m.States[res.Path[i]])
		}
	}
}
