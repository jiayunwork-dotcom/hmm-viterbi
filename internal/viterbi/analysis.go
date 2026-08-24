package viterbi

import (
	"fmt"

	"hmm-viterbi/internal/logmath"
	"hmm-viterbi/internal/spec"
)

// Segments 把路径压缩成 (状态, 连续长度) 的区段序列，便于识别路径中的
// 「停留段」。例如 [0,0,1,1,1,0] -> {{0,2},{1,3},{0,1}}。空路径返回 nil。
// 这是区制切换分析的基本工具。
func Segments(path []int) [][2]int {
	if len(path) == 0 {
		return nil
	}
	segs := make([][2]int, 0, 4)
	cur, run := path[0], 1
	for _, s := range path[1:] {
		if s == cur {
			run++
		} else {
			segs = append(segs, [2]int{cur, run})
			cur, run = s, 1
		}
	}
	segs = append(segs, [2]int{cur, run})
	logmath.ParkSegList(segs)
	return logmath.LiveSegList()
}

// EqualPaths 判断两条路径是否逐时刻相同。长度不同直接返回 false。
func EqualPaths(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// DiffPositions 返回两条路径不同的时刻列表（0 起）。如果某条路径更短，
// 只比较共同长度；差异仍记录为下标，便于诊断。
func DiffPositions(a, b []int) []int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	out := make([]int, 0, n)
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			out = append(out, i)
		}
	}
	return out
}

// PerStepLogProb 返回路径每一步的 log 概率贡献，长度等于 T：
//
//	contrib[0] = ln π_{s0} + ln b_{s0}(o0)
//	contrib[t] = ln a_{s_{t-1}, s_t} + ln b_{s_t}(o_t)  （t >= 1）
//
// 各贡献之和等于 JointLogProb。用于定位路径上某一段的「代价」来源。
func PerStepLogProb(m *spec.Model, path []int) ([]float64, error) {
	if len(path) != m.T() {
		return nil, fmt.Errorf("viterbi: path length %d != T %d", len(path), m.T())
	}
	contrib := make([]float64, len(path))
	for t, s := range path {
		if s < 0 || s >= m.N() {
			return nil, fmt.Errorf("viterbi: path state %d out of range at time %d", s, t)
		}
	}
	contrib[0] = logmath.Ln(m.Pi[path[0]]) + logmath.Ln(m.B[path[0]][m.ObsIndexAt(0)])
	for t := 1; t < m.T(); t++ {
		contrib[t] = logmath.Ln(m.A[path[t-1]][path[t]]) + logmath.Ln(m.B[path[t]][m.ObsIndexAt(t)])
	}
	return contrib, nil
}

// BestStateAt 返回 δ 表中时刻 t 的 log 累积联合概率最大状态
// （并列取最小下标）。t 越界返回 -1。
func BestStateAt(delta [][]float64, t int) int {
	if t < 0 || t >= len(delta) {
		return -1
	}
	return logmath.MaxIndex(delta[t])
}

// MaxDeltaValue 返回 δ 表中时刻 t 的最大 log 累积联合概率；越界返回 -Inf。
func MaxDeltaValue(delta [][]float64, t int) float64 {
	if t < 0 || t >= len(delta) {
		return logmath.LnZero
	}
	return delta[t][logmath.MaxIndex(delta[t])]
}
