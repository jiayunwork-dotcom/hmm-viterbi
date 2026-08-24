package fwdback

import (
	"math"
	"math/rand"
	"testing"

	"hmm-viterbi/internal/logmath"
	"hmm-viterbi/internal/spec"
	"hmm-viterbi/internal/viterbi"
)

func TestForwardMatchesBruteForce(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for trial := 0; trial < 12; trial++ {
		n := 2 + r.Intn(2)
		m := 2 + r.Intn(2)
		tl := 2 + r.Intn(5)
		model := spec.RandomModel(r, n, m, tl)
		fw, err := Forward(model)
		if err != nil {
			t.Fatalf("trial %d Forward error: %v", trial, err)
		}
		want, err := viterbi.BruteForceLogProb(model)
		if err != nil {
			t.Fatalf("trial %d BruteForceLogProb error: %v", trial, err)
		}
		if math.Abs(fw.LogProb-want) > 1e-9 {
			t.Errorf("trial %d: Forward logP = %g, brute force = %g", trial, fw.LogProb, want)
		}
	}
}

func TestGammaRowsSumToOne(t *testing.T) {
	models := []*spec.Model{spec.ThreeRegime(), spec.DivergenceModel(), spec.TwoStateSym()}
	for i, m := range models {
		post, err := Posterior(m)
		if err != nil {
			t.Fatalf("model %d Posterior error: %v", i, err)
		}
		if msg := ValidatePosterior(post.Gamma); msg != "" {
			t.Errorf("model %d posterior invalid: %s", i, msg)
		}
		for tt := 0; tt < m.T(); tt++ {
			sum := 0.0
			for _, v := range post.Gamma[tt] {
				sum += v
			}
			if math.Abs(sum-1) > 1e-9 {
				t.Errorf("model %d time %d gamma row sums to %g, want 1", i, tt, sum)
			}
		}
	}
}

func TestGammaMatchesConditionalProbability(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	for trial := 0; trial < 8; trial++ {
		n := 2 + r.Intn(2)
		tl := 2 + r.Intn(4)
		model := spec.RandomModel(r, n, 2, tl)
		post, err := Posterior(model)
		if err != nil {
			t.Fatalf("trial %d Posterior error: %v", trial, err)
		}
		for tt := 0; tt < tl; tt++ {
			want := bruteForceCond(model, tt)
			for i := 0; i < n; i++ {
				if math.Abs(post.Gamma[tt][i]-want[i]) > 1e-9 {
					t.Errorf("trial %d t=%d i=%d: gamma %g != brute-force conditional %g",
						trial, tt, i, post.Gamma[tt][i], want[i])
				}
			}
		}
	}
}

func TestVerifyGammaIdentity(t *testing.T) {
	models := []*spec.Model{spec.ThreeRegime(), spec.DivergenceModel(), spec.TwoStateSym()}
	for i, m := range models {
		post, err := Posterior(m)
		if err != nil {
			t.Fatalf("model %d Posterior error: %v", i, err)
		}
		if err := post.VerifyGammaIdentity(); err != nil {
			t.Errorf("model %d gamma identity violated: %v", i, err)
		}
	}
}

func TestNoUnderflowLongSequence(t *testing.T) {
	r := rand.New(rand.NewSource(99))
	model := spec.RandomModel(r, 3, 3, 3000)
	post, err := Posterior(model)
	if err != nil {
		t.Fatalf("Posterior error: %v", err)
	}
	if !logmath.IsFinite(post.LogProb) {
		t.Errorf("log P(o) = %g, want finite (no underflow)", post.LogProb)
	}
	if msg := ValidatePosterior(post.Gamma); msg != "" {
		t.Errorf("long-sequence posterior invalid: %s", msg)
	}
	for tt := 0; tt < model.T(); tt++ {
		for i := 0; i < model.N(); i++ {
			if !logmath.IsProb(post.Gamma[tt][i]) {
				t.Errorf("gamma[%d][%d] = %g out of [0,1]", tt, i, post.Gamma[tt][i])
			}
		}
	}
}

func TestArgmaxPath(t *testing.T) {
	m := spec.DivergenceModel()
	post, err := Posterior(m)
	if err != nil {
		t.Fatalf("Posterior error: %v", err)
	}
	want := []int{0, 0, 1, 1, 0, 1}
	got := post.ArgmaxPath()
	if !equalInts(got, want) {
		t.Errorf("ArgmaxPath = %v, want %v", got, want)
	}
}

func TestPosteriorAccessors(t *testing.T) {
	m := spec.TwoStateSym()
	post, err := Posterior(m)
	if err != nil {
		t.Fatalf("Posterior error: %v", err)
	}
	row := post.GammaRow(0)
	row[0] = 999 // 修改副本不得影响内部
	if post.Gamma[0][0] == 999 {
		t.Error("GammaRow aliased internal storage")
	}
	if post.MarginalAt(100) != nil {
		t.Error("MarginalAt out of range should return nil")
	}
	if p := post.PosteriorLogProbability(); !logmath.IsFinite(p) {
		t.Errorf("PosteriorLogProbability = %g, want finite", p)
	}
}

func TestPosteriorDiagnostics(t *testing.T) {
	m := spec.ThreeRegime()
	post, err := Posterior(m)
	if err != nil {
		t.Fatalf("Posterior error: %v", err)
	}
	ent := PosteriorEntropy(post)
	if len(ent) != m.T() {
		t.Fatalf("entropy length = %d, want %d", len(ent), m.T())
	}
	for tt, h := range ent {
		if h < 0 || h > math.Log(float64(m.N()))+1e-9 {
			t.Errorf("entropy[%d] = %g, must be in [0, ln N]", tt, h)
		}
	}
	visits := ExpectedVisits(post)
	if len(visits) != m.N() {
		t.Fatalf("visits length = %d, want %d", len(visits), m.N())
	}
	sumVisits := 0.0
	for _, v := range visits {
		sumVisits += v
	}
	if math.Abs(sumVisits-float64(m.T())) > 1e-9 {
		t.Errorf("expected visits sum = %g, want T=%d", sumVisits, m.T())
	}
	if conf := AverageConfidence(post); conf <= 0 || conf > 1 {
		t.Errorf("AverageConfidence = %g, must be in (0,1]", conf)
	}
	if MinGammaEntry(post) < 0 || MaxGammaEntry(post) > 1 {
		t.Errorf("gamma range broken: min=%g max=%g", MinGammaEntry(post), MaxGammaEntry(post))
	}
	if MostConfidentTime(post) < 0 {
		t.Errorf("MostConfidentTime = %d, want >= 0", MostConfidentTime(post))
	}
}

func TestBackwardTelescopesToPrior(t *testing.T) {
	m, err := spec.FromParts(
		[]string{"s0", "s1"},
		[]string{"x", "y"},
		[][]float64{{0.8, 0.2}, {0.3, 0.7}},
		[][]float64{{0.7, 0.3}, {0.3, 0.7}},
		[]float64{0.5, 0.5},
		[]string{"y"},
	)
	if err != nil {
		t.Fatalf("FromParts error: %v", err)
	}
	post, err := Posterior(m)
	if err != nil {
		t.Fatalf("Posterior error: %v", err)
	}
	// γ_1(i) ∝ π_i b_i(y)
	probs, _ := logmath.NormalizeLog([]float64{
		logmath.Ln(m.Pi[0]) + logmath.Ln(m.B[0][1]),
		logmath.Ln(m.Pi[1]) + logmath.Ln(m.B[1][1]),
	})
	if math.Abs(post.Gamma[0][0]-probs[0]) > 1e-12 || math.Abs(post.Gamma[0][1]-probs[1]) > 1e-12 {
		t.Errorf("T=1 gamma = %v, want %v", post.Gamma[0], probs)
	}
}

func TestLogProbabilityHelper(t *testing.T) {
	m := spec.DivergenceModel()
	lp, err := LogProbability(m)
	if err != nil {
		t.Fatalf("LogProbability error: %v", err)
	}
	fw, err := Forward(m)
	if err != nil {
		t.Fatalf("Forward error: %v", err)
	}
	if math.Abs(lp-fw.LogProb) > 1e-12 {
		t.Errorf("LogProbability %g != Forward.LogProb %g", lp, fw.LogProb)
	}
	vp, err := viterbi.Decode(m)
	if err != nil {
		t.Fatalf("viterbi error: %v", err)
	}
	if lp < vp.LogProb {
		t.Errorf("log P(o)=%g must be >= best-path logP %g", lp, vp.LogProb)
	}
}

func bruteForceCond(m *spec.Model, tt int) []float64 {
	n, T := m.N(), m.T()
	joint := make([]float64, n)
	total := 0.0
	path := make([]int, T)
	var rec func(depth int, p float64)
	rec = func(depth int, p float64) {
		if depth == T {
			total += p
			joint[path[tt]] += p
			return
		}
		o := m.ObsIndexAt(depth)
		for s := 0; s < n; s++ {
			np := p
			if depth == 0 {
				np *= m.Pi[s] * m.B[s][o]
			} else {
				np *= m.A[path[depth-1]][s] * m.B[s][o]
			}
			path[depth] = s
			rec(depth+1, np)
		}
	}
	rec(0, 1.0)
	out := make([]float64, n)
	for i := range out {
		out[i] = joint[i] / total
	}
	return out
}

func equalInts(a, b []int) bool {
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
