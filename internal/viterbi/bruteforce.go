package viterbi

import (
	"errors"
	"fmt"

	"hmm-viterbi/internal/logmath"
	"hmm-viterbi/internal/spec"
)

// maxBruteForcePaths 是穷举基准的路径数上限。超过就拒绝，防止把
// 测试里的对照计算变成指数爆炸。
const maxBruteForcePaths = 1 << 17 // 131072

// BruteForceBestPath 用穷举方式枚举 N^T 条路径，返回联合概率最大者。
// 并列时取字典序最小路径，与 Decode 的「并列取小下标」语义一致。
//
// 只适合小规模模型（N^T <= maxBruteForcePaths），作为 Viterbi 的
// 独立正确性基准。规模超限返回错误。
func BruteForceBestPath(m *spec.Model) (*Result, error) {
	if m == nil {
		return nil, errors.New("viterbi: nil model")
	}
	n, t := m.N(), m.T()
	if n < 1 || t < 1 {
		return nil, fmt.Errorf("viterbi: cannot brute-force N=%d T=%d", n, t)
	}
	total := 1
	for i := 0; i < t; i++ {
		total *= n
		if total > maxBruteForcePaths {
			return nil, fmt.Errorf("viterbi: brute force too large (N=%d T=%d, %d paths)", n, t, total)
		}
	}

	bestPath := make([]int, t)
	bestLP := logmath.LnZero
	cur := make([]int, t)

	var rec func(depth int, lp float64)
	rec = func(depth int, lp float64) {
		if depth == t {
			if lp > bestLP {
				bestLP = lp
				copy(bestPath, cur)
			}
			return
		}
		o := m.ObsIndexAt(depth)
		for s := 0; s < n; s++ {
			next := lp
			if depth == 0 {
				next += logmath.Ln(m.Pi[s]) + logmath.Ln(m.B[s][o])
			} else {
				next += logmath.Ln(m.A[cur[depth-1]][s]) + logmath.Ln(m.B[s][o])
			}
			cur[depth] = s
			rec(depth+1, next)
		}
	}
	rec(0, 0)

	if bestLP == logmath.LnZero {
		return nil, errImpossible
	}
	return &Result{Path: bestPath, LogProb: bestLP}, nil
}

// BruteForceLogProb 用穷举方式计算观测序列的（log 域）边缘概率
// log P(o) = log Σ_s P(s, o)。与 fwdback.Forward 的结果应一致，
// 作为前向算法的小规模对照基准。
func BruteForceLogProb(m *spec.Model) (float64, error) {
	if m == nil {
		return 0, errors.New("viterbi: nil model")
	}
	n, t := m.N(), m.T()
	if n < 1 || t < 1 {
		return 0, fmt.Errorf("viterbi: cannot brute-force N=%d T=%d", n, t)
	}
	total := 1
	for i := 0; i < t; i++ {
		total *= n
		if total > maxBruteForcePaths {
			return 0, fmt.Errorf("viterbi: brute force too large (N=%d T=%d)", n, t)
		}
	}

	cur := make([]int, t)
	acc := make([]float64, 0, total)
	var rec func(depth int, lp float64)
	rec = func(depth int, lp float64) {
		if depth == t {
			acc = append(acc, lp)
			return
		}
		o := m.ObsIndexAt(depth)
		for s := 0; s < n; s++ {
			next := lp
			if depth == 0 {
				next += logmath.Ln(m.Pi[s]) + logmath.Ln(m.B[s][o])
			} else {
				next += logmath.Ln(m.A[cur[depth-1]][s]) + logmath.Ln(m.B[s][o])
			}
			cur[depth] = s
			rec(depth+1, next)
		}
	}
	rec(0, 0)
	return logmath.LogSumExpVec(acc), nil
}
