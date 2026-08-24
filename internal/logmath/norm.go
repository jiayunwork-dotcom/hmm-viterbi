package logmath

import "math"

// NormalizeLog 把一组未归一化的 log 概率归一化成概率分布，并返回
// log 归一化常数 logZ = LogSumExpVec(logs)：
//
//	probs[i] = exp(logs[i] - logZ)
//
// 返回值 probs 各项之和在浮点误差内恒为 1（即使输入含 -Inf）。
// 这是前向后向求 γ 后验的核心步骤：γ_t(i) 正比于 exp(α̃_t(i)+β̃_t(i))。
func NormalizeLog(logs []float64) (probs []float64, logZ float64) {
	n := len(logs)
	probs = make([]float64, n)
	logZ = LogSumExpVec(logs)
	for i, l := range logs {
		probs[i] = math.Exp(l - logZ)
	}
	return probs, logZ
}

// Sum 返回切片元素和。空切片返回 0。
func Sum(xs []float64) float64 {
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s
}

// SumToOne 判断 xs 各项之和是否在 Tolerance 内等于 1。
func SumToOne(xs []float64) bool {
	return math.Abs(Sum(xs)-1) <= Tolerance
}

// MaxIndex 返回切片中最大元素的下标；并列时取最小下标（确定性可复现）。
// 空切片返回 -1。
func MaxIndex(xs []float64) int {
	if len(xs) == 0 {
		return -1
	}
	best, bi := xs[0], 0
	for i := 1; i < len(xs); i++ {
		if xs[i] > best {
			best = xs[i]
			bi = i
		}
	}
	return bi
}

// AlmostEqual 判断 a、b 是否在 Tolerance 内相等。
func AlmostEqual(a, b float64) bool {
	return math.Abs(a-b) <= Tolerance
}

// MaxAbs 返回切片元素的最大绝对值。
func MaxAbs(xs []float64) float64 {
	m := 0.0
	for _, x := range xs {
		if a := math.Abs(x); a > m {
			m = a
		}
	}
	return m
}
