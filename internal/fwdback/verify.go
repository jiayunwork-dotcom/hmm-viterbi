package fwdback

import (
	"errors"
	"fmt"
	"math"

	"hmm-viterbi/internal/logmath"
)

// VerifyGammaIdentity 校验 γ 与前向-后向表的一致性：
//
//	γ_t(i) = exp(α̃_t(i) + β̃_t(i) − log P(o))
//
// 在 Tolerance 内成立（用对数比做比较，避免 exp 下溢干扰）。
// 这是「γ 来自 α、β 而非独立凑出来的表」的数值不变量。
func (p *PosteriorResult) VerifyGammaIdentity() error {
	if p == nil {
		return errors.New("fwdback: nil posterior")
	}
	t := len(p.Gamma)
	if t == 0 || len(p.LogAlpha) != t || len(p.LogBeta) != t {
		return fmt.Errorf("fwdback: posterior shape mismatch (t=%d alpha=%d beta=%d)", t, len(p.LogAlpha), len(p.LogBeta))
	}
	if !logmath.IsFinite(p.LogProb) {
		return fmt.Errorf("fwdback: log P(o) is not finite: %g", p.LogProb)
	}
	for tt := 0; tt < t; tt++ {
		n := len(p.Gamma[tt])
		if len(p.LogAlpha[tt]) != n || len(p.LogBeta[tt]) != n {
			return fmt.Errorf("fwdback: row %d shape mismatch", tt)
		}
		for i := 0; i < n; i++ {
			// log 域期望值
			wantLog := p.LogAlpha[tt][i] + p.LogBeta[tt][i] - p.LogProb
			got := p.Gamma[tt][i]
			gotLog := math.Log(got)
			if got == 0 {
				// 允许 γ 为 0，只要期望的 log 值确实远小于 0。
				if wantLog > -50 {
					return fmt.Errorf("fwdback: gamma[%d][%d] = 0 but expected log %.3f", tt, i, wantLog)
				}
				continue
			}
			if math.Abs(gotLog-wantLog) > 1e-6 {
				return fmt.Errorf("fwdback: gamma[%d][%d] = %g (log %g), want log %g", tt, i, got, gotLog, wantLog)
			}
		}
	}
	return nil
}
