package fwdback

import "hmm-viterbi/internal/spec"

// LogProbability 是观测边缘对数概率 log P(o) 的便捷入口，等价于
// Forward(m).LogProb。所有计算都在 log 域完成。
func LogProbability(m *spec.Model) (float64, error) {
	fw, err := Forward(m)
	if err != nil {
		return 0, err
	}
	return fw.LogProb, nil
}

// PosteriorLogProbability 同 LogProbability，但复用已算好的后验，
// 避免重复做一次前向。
func (p *PosteriorResult) PosteriorLogProbability() float64 {
	return p.LogProb
}

// MarginalAt 返回时刻 t 的后验分布（P(s_t=i|o)，i=0..N-1）。
// 若 t 越界返回 nil。
func (p *PosteriorResult) MarginalAt(t int) []float64 {
	if t < 0 || t >= len(p.Gamma) {
		return nil
	}
	return p.GammaRow(t)
}
