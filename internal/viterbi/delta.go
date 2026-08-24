package viterbi

import (
	"hmm-viterbi/internal/logmath"
	"hmm-viterbi/internal/spec"
)

// initDelta 计算第一时刻的 δ：
//
//	δ_1(i) = ln π_i + ln b_i(o_1)
//
// 若某个状态发射 o_1 的概率为 0，该状态的 δ 就是 -Inf（不可行）。
func initDelta(m *spec.Model, delta [][]float64) {
	n := m.N()
	o := m.ObsIndexAt(0)
	for i := 0; i < n; i++ {
		delta[0][i] = logmath.Ln(m.Pi[i]) + logmath.Ln(m.B[i][o])
	}
}

// extendDelta 对 t = 2..T 逐时刻推进：
//
//	δ_t(j) = max_i [δ_{t-1}(i) + ln a_ij] + ln b_j(o_t)
//	ψ_t(j) = argmax_i [δ_{t-1}(i) + ln a_ij]   （并列取最小 i）
//
// 若某时刻所有状态的 δ 都是 -Inf（观测完全不可解释），返回
// errImpossible。
func extendDelta(m *spec.Model, delta [][]float64, psi [][]int) error {
	n, t := m.N(), m.T()
	for tt := 1; tt < t; tt++ {
		o := m.ObsIndexAt(tt)
		for j := 0; j < n; j++ {
			best := delta[tt-1][0] + logmath.Ln(m.A[0][j])
			bi := 0
			for i := 1; i < n; i++ {
				v := delta[tt-1][i] + logmath.Ln(m.A[i][j])
				if v > best {
					best = v
					bi = i
				}
			}
			delta[tt][j] = best + logmath.Ln(m.B[j][o])
			psi[tt][j] = bi
		}
		allImpossible := true
		for j := 0; j < n; j++ {
			if delta[tt][j] != logmath.LnZero {
				allImpossible = false
				break
			}
		}
		if allImpossible {
			return errImpossible
		}
	}
	return nil
}

// bestFinalState 返回最后时刻 δ 最大（并列取小下标）的状态。
func bestFinalState(last []float64) int {
	return logmath.MaxIndex(last)
}
