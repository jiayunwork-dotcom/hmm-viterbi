package spec

import (
	"fmt"

	"hmm-viterbi/internal/logmath"
)

// Validate 对模型做完整合法性检查。不满足任何一条都返回
// *ValidationError。检查顺序固定，便于诊断第一条违规。
//
// 规则（与第 1 轮提问一致）：
//
//	状态数 N >= 2 且状态名互异；
//	符号字母表非空且互异；
//	A 为 N×N、B 为 N×M、pi 为 N，维数与状态数/符号数相符；
//	A、B、pi 所有元素有限且非负；A、B 每行和为 1，pi 和为 1；
//	观测序列非空，且每个观测符号都在字母表内（解析阶段已保证）。
func (m *Model) Validate() error {
	if m == nil {
		return flattenSpecErr(&ValidationError{Kind: KindMalformed, Detail: "nil model"})
	}

	if err := m.validateStateNames(); err != nil {
		return flattenSpecErr(err)
	}
	if err := m.validateAlphabet(); err != nil {
		return flattenSpecErr(err)
	}
	if err := m.validateTransition(); err != nil {
		return flattenSpecErr(err)
	}
	if err := m.validateEmission(); err != nil {
		return flattenSpecErr(err)
	}
	if err := m.validateInitial(); err != nil {
		return flattenSpecErr(err)
	}
	if err := m.validateObservations(); err != nil {
		return flattenSpecErr(err)
	}
	return nil
}

func (m *Model) validateStateNames() error {
	n := len(m.States)
	if n < 2 {
		return &ValidationError{
			Kind:   KindTooFewStates,
			Detail: fmt.Sprintf("need at least 2 states for Viterbi decoding, got %d", n),
		}
	}
	seen := make(map[string]bool, n)
	for i, s := range m.States {
		if s == "" {
			return &ValidationError{Kind: KindMalformed, Detail: fmt.Sprintf("state name at index %d is empty", i)}
		}
		if seen[s] {
			return &ValidationError{Kind: KindDuplicateState, Detail: fmt.Sprintf("state %q appears twice", s)}
		}
		seen[s] = true
	}
	return nil
}

func (m *Model) validateAlphabet() error {
	// 空字母表在 prepareIndices 里已报 KindEmptyAlphabet；这里兜底，
	// 覆盖绕过 prepareIndices 直接构造 Model 的情况。
	if len(m.Symbols) == 0 {
		return &ValidationError{Kind: KindEmptyAlphabet, Detail: "symbol alphabet must not be empty"}
	}
	return nil
}

func (m *Model) validateTransition() error {
	n := m.N()
	if len(m.A) != n {
		return &ValidationError{
			Kind:   KindDimensionMismatch,
			Detail: fmt.Sprintf("transition matrix A has %d rows but there are %d states", len(m.A), n),
		}
	}
	for i, row := range m.A {
		if len(row) != n {
			return &ValidationError{
				Kind:   KindDimensionMismatch,
				Detail: fmt.Sprintf("transition row %d has %d columns, want %d (one per state)", i, len(row), n),
			}
		}
		if !allFinite(row) {
			return &ValidationError{
				Kind:   KindBadTransitionRows,
				Detail: fmt.Sprintf("transition row %d contains NaN or infinite values", i),
			}
		}
		if !allNonNegative(row) {
			return &ValidationError{
				Kind:   KindBadTransitionRows,
				Detail: fmt.Sprintf("transition row %d has a negative entry", i),
			}
		}
		if !logmath.SumToOne(row) {
			return &ValidationError{
				Kind:   KindBadTransitionRows,
				Detail: fmt.Sprintf("transition row %d sums to %g, want 1 (row normalization)", i, logmath.Sum(row)),
			}
		}
	}
	return nil
}

func (m *Model) validateEmission() error {
	n, mSym := m.N(), m.M()
	if len(m.B) != n {
		return &ValidationError{
			Kind:   KindDimensionMismatch,
			Detail: fmt.Sprintf("emission matrix B has %d rows but there are %d states", len(m.B), n),
		}
	}
	for i, row := range m.B {
		if len(row) != mSym {
			return &ValidationError{
				Kind:   KindDimensionMismatch,
				Detail: fmt.Sprintf("emission row %d has %d columns, want %d (one per symbol)", i, len(row), mSym),
			}
		}
		if !allFinite(row) {
			return &ValidationError{
				Kind:   KindBadEmissionRows,
				Detail: fmt.Sprintf("emission row %d contains NaN or infinite values", i),
			}
		}
		if !allNonNegative(row) {
			return &ValidationError{
				Kind:   KindBadEmissionRows,
				Detail: fmt.Sprintf("emission row %d has a negative entry", i),
			}
		}
		if !logmath.SumToOne(row) {
			return &ValidationError{
				Kind:   KindBadEmissionRows,
				Detail: fmt.Sprintf("emission row %d sums to %g, want 1 (row normalization)", i, logmath.Sum(row)),
			}
		}
	}
	return nil
}

func (m *Model) validateInitial() error {
	n := m.N()
	if len(m.Pi) != n {
		return &ValidationError{
			Kind:   KindDimensionMismatch,
			Detail: fmt.Sprintf("pi has %d entries but there are %d states", len(m.Pi), n),
		}
	}
	if !allFinite(m.Pi) {
		return &ValidationError{Kind: KindBadInitial, Detail: "pi contains NaN or infinite values"}
	}
	if !allNonNegative(m.Pi) {
		return &ValidationError{Kind: KindBadInitial, Detail: "pi has a negative entry"}
	}
	if !logmath.SumToOne(m.Pi) {
		return &ValidationError{
			Kind:   KindBadInitial,
			Detail: fmt.Sprintf("pi sums to %g, want 1 (initial distribution must normalize)", logmath.Sum(m.Pi)),
		}
	}
	return nil
}

func (m *Model) validateObservations() error {
	if len(m.Observations) == 0 {
		return &ValidationError{
			Kind:   KindEmptyObservations,
			Detail: "observation sequence must not be empty",
		}
	}
	// 每个观测符号已在 prepareIndices 映射为下标；此处兜底检查缓存存在。
	if m.obsIdx == nil || len(m.obsIdx) != len(m.Observations) {
		return &ValidationError{
			Kind:   KindMalformed,
			Detail: "observation indices were not prepared; construct via ParseJSON or FromParts",
		}
	}
	return nil
}

func allFinite(xs []float64) bool {
	for _, x := range xs {
		if !logmath.IsFinite(x) {
			return false
		}
	}
	return true
}

func allNonNegative(xs []float64) bool {
	for _, x := range xs {
		if x < 0 {
			return false
		}
	}
	return true
}
