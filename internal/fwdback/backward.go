package fwdback

import (
	"errors"
	"fmt"

	"hmm-viterbi/internal/logmath"
	"hmm-viterbi/internal/spec"
)

// BackwardResult 是后向算法输出。
type BackwardResult struct {
	// LogBeta 是 β̃ 表：LogBeta[t][i] = log P(o_{t+1..T} | s_t=i)。
	LogBeta [][]float64
}

// Backward 计算 log 域后向递推：
//
//	β̃_T(i)      = 0
//	β̃_t(i)      = logsumexp_j [ln a_ij + ln b_j(o_{t+1}) + β̃_{t+1}(j)]
//
// 与 α̃ 一样全程 log 域。β̃ 本身未归一化（也没有必要归一化，
// 因为与 α̃ 相乘做 γ 时归一化常数会消掉）。
func Backward(m *spec.Model) (*BackwardResult, error) {
	if m == nil {
		return nil, errors.New("fwdback: nil model")
	}
	n, t := m.N(), m.T()
	if n < 2 || t < 1 {
		return nil, fmt.Errorf("fwdback: need N>=2, T>=1 (got N=%d T=%d)", n, t)
	}

	beta := allocLogGrid(t, n)
	for i := 0; i < n; i++ {
		beta[t-1][i] = 0 // ln 1
	}
	for tt := t - 2; tt >= 0; tt-- {
		o := m.ObsIndexAt(tt + 1)
		for i := 0; i < n; i++ {
			s := logmath.LnZero
			for j := 0; j < n; j++ {
				s = logmath.LogAdd(s, logmath.Ln(m.A[i][j])+logmath.Ln(m.B[j][o])+beta[tt+1][j])
			}
			beta[tt][i] = s
		}
	}
	return &BackwardResult{LogBeta: beta}, nil
}
