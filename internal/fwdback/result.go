package fwdback

import "hmm-viterbi/internal/logmath"

// ValidatePosterior 检查 γ 后验表的结构不变量：
//   - 非空且行数与观测长度一致；
//   - 每个元素在 [0, 1] 内；
//   - 每行和为 1（浮点误差内）。
//
// 返回第一个违例的说明；全部通过返回空字符串。
func ValidatePosterior(gamma [][]float64) string {
	if len(gamma) == 0 {
		return "posterior is empty"
	}
	n := 0
	if len(gamma) > 0 {
		n = len(gamma[0])
	}
	for _, row := range gamma {
		if len(row) != n {
			return "row length inconsistent"
		}
		for _, v := range row {
			if !logmath.IsProb(v) {
				return "gamma value out of [0,1]"
			}
		}
		if !logmath.SumToOne(row) {
			return "gamma row sum != 1"
		}
	}
	return ""
}
