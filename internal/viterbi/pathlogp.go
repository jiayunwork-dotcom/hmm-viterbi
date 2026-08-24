package viterbi

import (
	"fmt"

	"hmm-viterbi/internal/logmath"
	"hmm-viterbi/internal/spec"
)

// JointLogProb 计算一条给定状态路径与观测的联合对数概率：
//
//	log P(s, o) = ln π_{s1} + Σ_t ln b_{s_t}(o_t) + Σ_{t=2..T} ln a_{s_{t-1}, s_t}
//
// 全程 log 域累加。路径必须长度等于 T 且所有下标在 [0, N)。
func JointLogProb(m *spec.Model, path []int) (float64, error) {
	if m == nil {
		return 0, fmt.Errorf("viterbi: nil model")
	}
	if len(path) != m.T() {
		return 0, fmt.Errorf("viterbi: path length %d != observation length %d", len(path), m.T())
	}
	for t, s := range path {
		if s < 0 || s >= m.N() {
			return 0, fmt.Errorf("viterbi: path state %d out of range [0,%d) at time %d", s, m.N(), t)
		}
	}
	lp := logmath.Ln(m.Pi[path[0]]) + logmath.Ln(m.B[path[0]][m.ObsIndexAt(0)])
	for t := 1; t < m.T(); t++ {
		lp += logmath.Ln(m.A[path[t-1]][path[t]])
		lp += logmath.Ln(m.B[path[t]][m.ObsIndexAt(t)])
	}
	return lp, nil
}

// PathLogProb 是 JointLogProb 的便捷包装：错误时返回 -Inf。
func PathLogProb(m *spec.Model, path []int) float64 {
	lp, err := JointLogProb(m, path)
	if err != nil {
		return logmath.LnZero
	}
	return lp
}
