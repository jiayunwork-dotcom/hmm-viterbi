package logmath

import "math"

// LogSumExp 返回 log(exp(a) + exp(b))，数值稳定。
//
// 朴素写法 log(exp(a)+exp(b)) 在 a、b 都小于约 -745 时会把
// exp 下溢成 0，得到 -Inf。这里把较大项提到指数外：
//
//	log(exp(a)+exp(b)) = m + log(exp(a-m) + exp(b-m))，m = max(a,b)
//
// 两个参数都可以是 -Inf（表示 log 0），结果相应退化为另一个值或 -Inf。
func LogSumExp(a, b float64) float64 {
	if a == LnZero {
		return b
	}
	if b == LnZero {
		return a
	}
	m := a
	if b > m {
		m = b
	}
	return m + math.Log(math.Exp(a-m)+math.Exp(b-m))
}

// LogSumExpVec 返回 log(Σ exp(x_i))，数值稳定，与元素顺序无关。
// 空切片返回 -Inf。实现同样先做最大项平移，避免 Σ 下溢。
func LogSumExpVec(xs []float64) float64 {
	n := len(xs)
	if n == 0 {
		return LnZero
	}
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	if m == LnZero {
		return LnZero
	}
	var s float64
	for _, x := range xs {
		s += math.Exp(x - m)
	}
	return m + math.Log(s)
}

// LogAdd 是 log 域加法：log(a+b) = logsumexp(log a, log b)。
// 它是 LogSumExp 的语义别名，读起来更像概率运算。
func LogAdd(a, b float64) float64 {
	return LogSumExp(a, b)
}

// LogSub 返回 log(exp(a) - exp(b))，要求 a >= b。
// a == b 时结果为 -Inf（两概率相等则差为 0）。
// 用于从一组 log 概率里扣掉被排除的项，保持全程 log 域。
func LogSub(a, b float64) float64 {
	if a == LnZero {
		return LnZero
	}
	if b == LnZero {
		return a
	}
	if b > a {
		return LnZero
	}
	if a == b {
		return LnZero
	}
	return a + math.Log(1-math.Exp(b-a))
}

// LogProd 是 log 域乘法：log(a*b) = log a + log b。
func LogProd(a, b float64) float64 {
	return a + b
}

// LogMean 返回一组 log 值的 log 平均，即 log(Σ exp(x_i) / n)。
func LogMean(xs []float64) float64 {
	if len(xs) == 0 {
		return LnZero
	}
	return LogSumExpVec(xs) - math.Log(float64(len(xs)))
}
