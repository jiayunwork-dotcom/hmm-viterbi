package spec

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func examplePath() string {
	return filepath.Join("..", "..", "example", "three-regime.json")
}

func mustJSON(states, symbols []string, a, b [][]float64, pi []float64, obs []string) string {
	js := func(xs []float64) string {
		parts := make([]string, len(xs))
		for i, v := range xs {
			parts[i] = fmt.Sprintf("%g", v)
		}
		return "[" + strings.Join(parts, ",") + "]"
	}
	jsMat := func(mat [][]float64) string {
		rows := make([]string, len(mat))
		for i, row := range mat {
			rows[i] = js(row)
		}
		return "[" + strings.Join(rows, ",") + "]"
	}
	names := func(xs []string) string {
		parts := make([]string, len(xs))
		for i, s := range xs {
			parts[i] = `"` + s + `"`
		}
		return "[" + strings.Join(parts, ",") + "]"
	}
	return `{"states":` + names(states) +
		`,"symbols":` + names(symbols) +
		`,"A":` + jsMat(a) +
		`,"B":` + jsMat(b) +
		`,"pi":` + js(pi) +
		`,"observations":` + names(obs) + `}`
}

func baseParts() ([]string, []string, [][]float64, [][]float64, []float64, []string) {
	return []string{"s0", "s1"},
		[]string{"x", "y"},
		[][]float64{{0.8, 0.2}, {0.3, 0.7}},
		[][]float64{{0.7, 0.3}, {0.3, 0.7}},
		[]float64{0.5, 0.5},
		[]string{"x", "y", "y"}
}

func TestParseValidModel(t *testing.T) {
	st, sy, a, b, pi, obs := baseParts()
	m, err := ParseJSON([]byte(mustJSON(st, sy, a, b, pi, obs)))
	if err != nil {
		t.Fatalf("ParseJSON(valid) error: %v", err)
	}
	if m.N() != 2 || m.M() != 2 || m.T() != 3 {
		t.Errorf("N/M/T = %d/%d/%d, want 2/2/3", m.N(), m.M(), m.T())
	}
	wantIdx := []int{0, 1, 1}
	if got := m.ObsIndices(); !equalInts(got, wantIdx) {
		t.Errorf("ObsIndices = %v, want %v", got, wantIdx)
	}
	if m.StateName(1) != "s1" || m.SymbolName(0) != "x" {
		t.Errorf("StateName/SymbolName accessors wrong")
	}
	if !RowNormalized(m.A, 0) || !RowNormalized(m.B, 1) {
		t.Errorf("parsed matrices should be row-normalized")
	}
}

func TestParseExampleThreeRegime(t *testing.T) {
	m, err := ParseFile(examplePath())
	if err != nil {
		t.Fatalf("ParseFile(example) error: %v", err)
	}
	if m.N() != 3 {
		t.Errorf("N = %d, want 3", m.N())
	}
	if m.T() != 40 {
		t.Errorf("T = %d, want 40", m.T())
	}
	if !AllRowsNormalized(m.A) || !AllRowsNormalized(m.B) {
		t.Errorf("example A/B rows must be normalized")
	}
}

func TestParseRejectsRowSumNotOne(t *testing.T) {
	st, sy, a, b, pi, obs := baseParts()
	a[0][0] = 0.7 // 第一行 0.7+0.2=0.9
	_, err := ParseJSON([]byte(mustJSON(st, sy, a, b, pi, obs)))
	if err == nil {
		t.Fatal("ParseJSON with unnormalized A row: want error, got nil")
	}
	if !IsKind(err, KindBadTransitionRows) {
		t.Errorf("error kind = %v, want KindBadTransitionRows; err=%v", err, err)
	}

	st2, sy2, a2, b2, pi2, obs2 := baseParts()
	b2[1][1] = 0.6 // 第二行 0.3+0.6=0.9
	_, err = ParseJSON([]byte(mustJSON(st2, sy2, a2, b2, pi2, obs2)))
	if err == nil || !IsKind(err, KindBadEmissionRows) {
		t.Errorf("unnormalized B row: got err=%v, want KindBadEmissionRows", err)
	}
}

func TestParseRejectsEmptyObservations(t *testing.T) {
	st, sy, a, b, pi, _ := baseParts()
	_, err := ParseJSON([]byte(mustJSON(st, sy, a, b, pi, nil)))
	if err == nil {
		t.Fatal("ParseJSON with empty observations: want error, got nil")
	}
	if !IsKind(err, KindEmptyObservations) {
		t.Errorf("error kind = %v, want KindEmptyObservations", err)
	}
}

func TestParseRejectsSingleState(t *testing.T) {
	st, sy, a, b, pi, obs := baseParts()
	st = []string{"only"}
	a = [][]float64{{1.0}}
	b = [][]float64{{0.7, 0.3}}
	pi = []float64{1.0}
	_, err := ParseJSON([]byte(mustJSON(st, sy, a, b, pi, obs)))
	if err == nil {
		t.Fatal("ParseJSON with a single state: want error, got nil")
	}
	if !IsKind(err, KindTooFewStates) {
		t.Errorf("error kind = %v, want KindTooFewStates", err)
	}
}

func TestParseRejectsUnknownSymbol(t *testing.T) {
	st, sy, a, b, pi, obs := baseParts()
	obs = []string{"x", "z", "y"} // z 不在字母表
	_, err := ParseJSON([]byte(mustJSON(st, sy, a, b, pi, obs)))
	if err == nil {
		t.Fatal("ParseJSON with unknown symbol: want error, got nil")
	}
	if !IsKind(err, KindUnknownSymbol) {
		t.Errorf("error kind = %v, want KindUnknownSymbol", err)
	}
}

func TestParseRejectsDimensionMismatch(t *testing.T) {
	st, sy, a, b, pi, obs := baseParts()
	_, err := ParseJSON([]byte(mustJSON(st, sy, a[:1], b, pi, obs)))
	if err == nil || !IsKind(err, KindDimensionMismatch) {
		t.Errorf("A row count mismatch: err=%v, want KindDimensionMismatch", err)
	}

	st2, sy2, a2, b2, pi2, obs2 := baseParts()
	b2 = [][]float64{{0.5, 0.3, 0.2}, {0.4, 0.4, 0.2}}
	_, err = ParseJSON([]byte(mustJSON(st2, sy2, a2, b2, pi2, obs2)))
	if err == nil || !IsKind(err, KindDimensionMismatch) {
		t.Errorf("B column count mismatch: err=%v, want KindDimensionMismatch", err)
	}
}

func TestParseRejectsBadInitial(t *testing.T) {
	st, sy, a, b, pi, obs := baseParts()
	pi = []float64{0.6, 0.5} // 和为 1.1
	_, err := ParseJSON([]byte(mustJSON(st, sy, a, b, pi, obs)))
	if err == nil || !IsKind(err, KindBadInitial) {
		t.Errorf("unnormalized pi: err=%v, want KindBadInitial", err)
	}
}

func TestParseRejectsDuplicateState(t *testing.T) {
	st, sy, a, b, pi, obs := baseParts()
	st = []string{"s0", "s0"}
	_, err := ParseJSON([]byte(mustJSON(st, sy, a, b, pi, obs)))
	if err == nil || !IsKind(err, KindDuplicateState) {
		t.Errorf("duplicate state: err=%v, want KindDuplicateState", err)
	}
}

func TestParseRejectsMalformedJSON(t *testing.T) {
	_, err := ParseJSON([]byte(`{"states": [`))
	if err == nil {
		t.Fatal("malformed JSON: want error, got nil")
	}
}

func TestFixtureModels(t *testing.T) {
	for name, m := range map[string]*Model{
		"three-regime": ThreeRegime(),
		"two-state":    TwoStateSym(),
		"divergence":   DivergenceModel(),
	} {
		if err := m.Validate(); err != nil {
			t.Errorf("%s fixture invalid: %v", name, err)
		}
	}
}

func TestAccessorsAndHelpers(t *testing.T) {
	m := DivergenceModel()
	if m.SymbolIndex("x") != 0 || m.SymbolIndex("y") != 1 || m.SymbolIndex("zz") != -1 {
		t.Errorf("SymbolIndex wrong: %d %d %d", m.SymbolIndex("x"), m.SymbolIndex("y"), m.SymbolIndex("zz"))
	}
	if m.StateIndex("s1") != 1 || m.StateIndex("nope") != -1 {
		t.Errorf("StateIndex wrong")
	}
	if MatrixRowCount(m.A) != 2 || MatrixColCount(m.B) != 2 {
		t.Errorf("MatrixRowCount/MatrixColCount wrong")
	}
	cl := CloneMatrix(m.A)
	cl[0][0] = 123
	if m.A[0][0] == 123 {
		t.Errorf("CloneMatrix aliased the original")
	}
	if !ApproxEqualMatrix(m.A, m.A) {
		t.Errorf("ApproxEqualMatrix(self) should be true")
	}
	if m.DescribeObservations(2) == "" {
		t.Errorf("DescribeObservations empty")
	}
	if m.String() == "" {
		t.Errorf("String empty")
	}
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
