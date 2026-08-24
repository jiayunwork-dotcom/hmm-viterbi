package viterbi

import "fmt"

// backtrack 沿回溯表 ψ 从终点反推整条最优路径。
//
//	s*_T = argmax_j δ_T(j)         （由调用方填在 path[T-1]）
//	s*_t = ψ_{t+1}(s*_{t+1})       （t = T-1 .. 1）
//
// 最终 path 按下标 0..T-1 排列，即时间顺序。
func backtrack(psi [][]int, path []int) {
	t := len(path)
	for tt := t - 1; tt > 0; tt-- {
		prev := psi[tt][path[tt]]
		if prev < 0 || prev >= len(psi[0]) {
			// 理论上不会发生：ψ 由 extendDelta 保证落在 [0, N)，
			// 这里作为防御，避免越界写出错误路径。
			panic(fmt.Sprintf("viterbi: corrupt backpointer %d at time %d", prev, tt))
		}
		path[tt-1] = prev
	}
}

// checkPathConsistency 校验一条路径与回溯表一致：从末时刻向前走，
// 每一步都必须落在 ψ 记录的最佳前驱上。用于调试与测试。
func checkPathConsistency(psi [][]int, path []int) bool {
	t := len(path)
	if t == 0 {
		return true
	}
	for tt := t - 1; tt > 0; tt-- {
		if path[tt-1] != psi[tt][path[tt]] {
			return false
		}
	}
	return true
}
