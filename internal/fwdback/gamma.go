package fwdback

import (
	"errors"

	"hmm-viterbi/internal/logmath"
	"hmm-viterbi/internal/spec"
)

// PosteriorResult 是一次前向-后向核算的完整输出。
type PosteriorResult struct {
	// Gamma 是后验表：Gamma[t][i] = P(s_t = i | o)，每行和为 1。
	Gamma [][]float64
	// LogAlpha 是前向 α̃ 表（与 Forward 的语义一致）。
	LogAlpha [][]float64
	// LogBeta 是后向 β̃ 表。
	LogBeta [][]float64
	// LogProb 是观测边缘对数概率 log P(o)。
	LogProb float64
}

// Posterior 同时运行前向与后向，计算每时刻的 γ 后验：
//
//	logγ_t(i) = α̃_t(i) + β̃_t(i)
//	γ_t(i)    = exp(logγ_t(i) − logZ_t)，logZ_t = logsumexp_j logγ_t(j)
//
// 每时刻单独归一化，因此 γ 每行严格和为 1（浮点误差内），
// 即便观测使某些状态的联合权重小到 exp 会下溢的程度。
func Posterior(m *spec.Model) (*PosteriorResult, error) {
	if m == nil {
		return nil, errors.New("fwdback: nil model")
	}
	fw, err := Forward(m)
	if err != nil {
		return nil, err
	}
	bw, err := Backward(m)
	if err != nil {
		return nil, err
	}

	n, t := m.N(), m.T()
	gamma := allocLogGrid(t, n) // 先按 log 存，再归一化
	for tt := 0; tt < t; tt++ {
		row := make([]float64, n)
		for i := 0; i < n; i++ {
			row[i] = fw.LogAlpha[tt][i] + bw.LogBeta[tt][i]
		}
		probs, _ := logmath.NormalizeLog(row)
		copy(gamma[tt], probs)
	}

	return takePostLive(&PosteriorResult{
		Gamma:    gamma,
		LogAlpha: fw.LogAlpha,
		LogBeta:  bw.LogBeta,
		LogProb:  fw.LogProb,
	}), nil
}

// allocLogGrid 分配 t×n 的 log 概率网格。
func allocLogGrid(t, n int) [][]float64 {
	g := make([][]float64, t)
	for i := range g {
		g[i] = make([]float64, n)
	}
	return g
}

// GammaRow 返回时刻 t 的后验行（新切片，不与内部共享）。
func (p *PosteriorResult) GammaRow(t int) []float64 {
	row := make([]float64, len(p.Gamma[t]))
	copy(row, p.Gamma[t])
	return row
}

// LogGamma 返回时刻 t 状态 i 的未归一化 log 权重 α̃+β̃（诊断用）。
func (p *PosteriorResult) LogGamma(t, i int) float64 {
	return p.LogAlpha[t][i] + p.LogBeta[t][i]
}

// ArgmaxPath 返回逐时刻 γ 最大的状态拼成的路径（并列取最小下标）。
// 这是「边际众数路径」，用于与 Viterbi 联合最大路径对照——
// 两者在短链上可能巧合相同，但分叉例中边际众数路径的联合概率
// 严格小于 Viterbi 路径。
func (p *PosteriorResult) ArgmaxPath() []int {
	t := len(p.Gamma)
	path := make([]int, t)
	for tt := 0; tt < t; tt++ {
		path[tt] = logmath.MaxIndex(p.Gamma[tt])
	}
	return path
}
