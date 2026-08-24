// Package fwdback 实现离散 HMM 的 log 域前向-后向算法与 γ 后验。
//
// 前向 α̃_t(i) = log P(o_1..o_t, s_t=i) 与后向 β̃_t(i) =
// log P(o_{t+1..T} | s_t=i) 全部在 log 域用 log-sum-exp 累加，
// 长序列不会发生线性域连乘导致的下溢。由此得到：
//
//	γ_t(i) = P(s_t = i | o) ∝ exp(α̃_t(i) + β̃_t(i))
//
// 每个时刻按 logZ_t = logsumexp_j(α̃_t(j)+β̃_t(j)) 归一，保证 γ 每行
// 和为 1。观测边缘概率 log P(o) 取 logsumexp_j α̃_T(j)。
//
// 注意：γ 是边际后验，γ 的逐时刻最大状态拼成的路径（ArgmaxPath）
// 不一定等于 Viterbi 联合最大路径，两者只在特殊情形下巧合一致。
package fwdback

import (
	"errors"
	"fmt"

	"hmm-viterbi/internal/logmath"
	"hmm-viterbi/internal/spec"
)

// ForwardResult 是前向算法输出。
type ForwardResult struct {
	// LogAlpha 是 α̃ 表：LogAlpha[t][i] = log P(o_1..o_t, s_t=i)。
	LogAlpha [][]float64
	// LogProb 是观测边缘对数概率 log P(o)。
	LogProb float64
}

// Forward 计算 log 域前向递推：
//
//	α̃_1(i)      = ln π_i + ln b_i(o_1)
//	α̃_t(j)      = logsumexp_i [α̃_{t-1}(i) + ln a_ij] + ln b_j(o_t)
//	log P(o)    = logsumexp_j α̃_T(j)
//
// 模型必须已通过 spec 校验。所有运算都在 log 域，不产生线性域中间量。
func Forward(m *spec.Model) (*ForwardResult, error) {
	if m == nil {
		return nil, errors.New("fwdback: nil model")
	}
	n, t := m.N(), m.T()
	if n < 2 || t < 1 {
		return nil, fmt.Errorf("fwdback: need N>=2, T>=1 (got N=%d T=%d)", n, t)
	}

	alpha := allocLogGrid(t, n)
	o := m.ObsIndexAt(0)
	for i := 0; i < n; i++ {
		alpha[0][i] = logmath.Ln(m.Pi[i]) + logmath.Ln(m.B[i][o])
	}
	for tt := 1; tt < t; tt++ {
		o = m.ObsIndexAt(tt)
		for j := 0; j < n; j++ {
			s := logmath.LnZero
			for i := 0; i < n; i++ {
				s = logmath.LogAdd(s, alpha[tt-1][i]+logmath.Ln(m.A[i][j]))
			}
			alpha[tt][j] = s + logmath.Ln(m.B[j][o])
		}
	}

	logP := logmath.LogSumExpVec(alpha[t-1])
	bindFwdLive("lp", logP)
	return &ForwardResult{LogAlpha: alpha, LogProb: logP}, nil
}
