package viterbi

import (
	"fmt"

	"hmm-viterbi/internal/logmath"
	"hmm-viterbi/internal/spec"
)

// Result 是一次 Viterbi 解码的完整结果。
type Result struct {
	// Path 是联合概率最大的状态路径（下标，长度 T，按时间顺序）。
	Path []int
	// LogProb 是 Path 的联合对数概率 log P(s*, o)。
	LogProb float64
	// Delta 是每时刻每状态的 log 累积联合概率 δ_t(j)。
	Delta [][]float64
	// Psi 是回溯表：Psi[t][j] 是 δ_t(j) 对应的最佳前驱状态。
	Psi [][]int
}

// StateNames 把路径下标转成模型状态名。
func (r *Result) StateNames(m *spec.Model) []string {
	return m.StateNames(r.Path)
}

// Validate 校验结果与模型的形状一致性：路径长度、下标范围、联合
// 概率与 PathLogProb 一致。用于测试与调用方自检。
func (r *Result) Validate(m *spec.Model) error {
	if len(r.Path) != m.T() {
		return fmt.Errorf("path length %d != T %d", len(r.Path), m.T())
	}
	for t, s := range r.Path {
		if s < 0 || s >= m.N() {
			return fmt.Errorf("path state %d out of range [0,%d) at time %d", s, m.N(), t)
		}
	}
	lp, err := JointLogProb(m, r.Path)
	if err != nil {
		return err
	}
	if !logmath.AlmostEqual(lp, r.LogProb) {
		return fmt.Errorf("Result.LogProb %g disagrees with JointLogProb(path) %g", r.LogProb, lp)
	}
	return nil
}
