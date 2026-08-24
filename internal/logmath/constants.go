// Package logmath 提供离散 HMM 概率核算所需的 log 域算术原语。
//
// 全仓统一在 log 域做概率计算：概率相乘变成 log 值相加，概率求和用
// log-sum-exp 保持数值稳定。这样长观测序列的联合概率（可能远小于
// 1e-300）不会在中间步骤下溢成 0，Viterbi 的 δ 表、前向 α、后向 β
// 全部以自然对数存放。
package logmath

import "math"

// LnZero 表示 log(0)，即 -Inf。math.Inf 不是常量表达式，故用 var。
var LnZero = math.Inf(-1)

// LnMin 是允许的有限 log 概率下限。低于它的输入一律视为 -Inf，
// 避免极端参数造成中间计算溢出。
const LnMin = -1e300

// Tolerance 用于「和为 1」类判定的绝对容差。
const Tolerance = 1e-6

// Ln 返回自然对数；x <= 0 时返回 log(0) = -Inf。
// 概率矩阵中的 0 项（不可能转移/不可能发射）在 log 域就是 -Inf。
func Ln(x float64) float64 {
	if x <= 0 {
		return LnZero
	}
	return math.Log(x)
}

// IsFinite 判断 v 是否为有限数（排除 NaN 与 ±Inf）。
func IsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// IsProb 判断 p 是否为 [0,1] 内的有限概率。
func IsProb(p float64) bool {
	return IsFinite(p) && p >= 0 && p <= 1
}

// Clamp 把 v 钳制到 [lo, hi] 内。
func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
