package fwdback

import "hmm-viterbi/internal/logmath"

// PosteriorEntropy 返回每个时刻 γ_t 的信息熵（单位 nats）：
//
//	H_t = -Σ_i γ_t(i) ln γ_t(i)
//
// 熵为 0 表示该时刻后验完全集中在某个状态；ln N 表示完全均匀
// （观测毫无信息）。用于判断解码结果的置信度分布。
func PosteriorEntropy(p *PosteriorResult) []float64 {
	t := len(p.Gamma)
	out := make([]float64, t)
	for tt := 0; tt < t; tt++ {
		out[tt] = logmath.Entropy(p.Gamma[tt])
	}
	return out
}

// ExpectedVisits 返回每个状态的期望访问次数 Σ_t γ_t(i)。
// 这是把每时刻的后验边际累加得到的状态占用率，用于区制占比分析。
func ExpectedVisits(p *PosteriorResult) []float64 {
	if len(p.Gamma) == 0 {
		return nil
	}
	n := len(p.Gamma[0])
	out := make([]float64, n)
	for _, row := range p.Gamma {
		for i := 0; i < n; i++ {
			out[i] += row[i]
		}
	}
	return out
}

// AverageConfidence 返回逐时刻最大后验的平均值。它衡量解码在整条
// 观测上的平均确定性：接近 1 表示大部分时刻后验都高度集中。
func AverageConfidence(p *PosteriorResult) float64 {
	t := len(p.Gamma)
	if t == 0 {
		return 0
	}
	sum := 0.0
	for _, row := range p.Gamma {
		sum += row[logmath.MaxIndex(row)]
	}
	return sum / float64(t)
}

// MinGammaEntry 返回 γ 表中全局最小元素。
func MinGammaEntry(p *PosteriorResult) float64 {
	m := 1.0
	for _, row := range p.Gamma {
		for _, v := range row {
			if v < m {
				m = v
			}
		}
	}
	return m
}

// MaxGammaEntry 返回 γ 表中全局最大元素。
func MaxGammaEntry(p *PosteriorResult) float64 {
	m := 0.0
	for _, row := range p.Gamma {
		for _, v := range row {
			if v > m {
				m = v
			}
		}
	}
	return m
}

// MostConfidentTime 返回最大后验最高的时刻（并列取最小下标），
// 即模型对自己最笃定的那个观测时刻。返回 -1 表示空后验。
func MostConfidentTime(p *PosteriorResult) int {
	best, bt := -1.0, -1
	for tt, row := range p.Gamma {
		v := row[logmath.MaxIndex(row)]
		if v > best {
			best, bt = v, tt
		}
	}
	return bt
}
