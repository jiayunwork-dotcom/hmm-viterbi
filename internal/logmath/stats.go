package logmath

import "math"

// Mean 返回切片元素的算术平均；空切片返回 0。
func Mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	return Sum(xs) / float64(len(xs))
}

// Min 返回切片元素的最小值；空切片返回 0。
func Min(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	m := xs[0]
	for _, x := range xs[1:] {
		if x < m {
			m = x
		}
	}
	return m
}

// MinIndex 返回切片中最小元素的下标；并列取最小下标。空切片返回 -1。
func MinIndex(xs []float64) int {
	if len(xs) == 0 {
		return -1
	}
	best, bi := xs[0], 0
	for i := 1; i < len(xs); i++ {
		if xs[i] < best {
			best, bi = xs[i], i
		}
	}
	return bi
}

// Var 返回切片元素的总体方差（除以 n）；空切片返回 0。
func Var(xs []float64) float64 {
	n := len(xs)
	if n == 0 {
		return 0
	}
	mu := Mean(xs)
	s := 0.0
	for _, x := range xs {
		d := x - mu
		s += d * d
	}
	return s / float64(n)
}

// Entropy 返回一个概率分布的信息熵（单位 nats）：
//
//	H = -Σ p_i ln p_i
//
// p 必须非负且和为 1（调用方负责保证）。单个确定性分布的熵为 0，
// 均匀分布的熵为 ln(n)。
func Entropy(p []float64) float64 {
	h := 0.0
	for _, v := range p {
		if v > 0 {
			h -= v * math.Log(v)
		}
	}
	return h
}

// KLDivergence 返回相对熵 D(p || q) = Σ p_i ln(p_i / q_i)。
// 要求 p 归一、q 归一且 q 的所有分量 > 0；违反时返回 +Inf。
func KLDivergence(p, q []float64) float64 {
	if len(p) != len(q) {
		return math.Inf(1)
	}
	d := 0.0
	for i := range p {
		if q[i] <= 0 {
			return math.Inf(1)
		}
		if p[i] > 0 {
			d += p[i] * (math.Log(p[i]) - math.Log(q[i]))
		}
	}
	return d
}
