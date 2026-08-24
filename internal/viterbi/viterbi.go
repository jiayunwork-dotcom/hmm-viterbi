// Package viterbi 实现离散 HMM 的 log 域 Viterbi 解码。
//
// 目标：在给定转移矩阵 A、发射矩阵 B、初始分布 pi 与观测序列 o 时，
// 找出使联合概率 P(s, o) 最大的状态路径 s* = argmax_s P(s, o)，
// 并给出该路径的联合对数概率 log P(s*, o)。
//
// 递推（全部在 log 域）：
//
//	δ_1(i)      = ln π_i + ln b_i(o_1)
//	δ_t(j)      = max_i [δ_{t-1}(i) + ln a_ij] + ln b_j(o_t)
//	ψ_t(j)      = argmax_i [δ_{t-1}(i) + ln a_ij]
//
// 回溯：s*_T = argmax_j δ_T(j)，s*_t = ψ_{t+1}(s*_{t+1})。
//
// 这是「最大联合路径」而不是逐时刻后验众数 argmax_i γ_t(i)：γ 是平滑后
// 的边际后验，其逐时刻众数拼成的路径不一定在联合意义上最优（见
// fwdback.ArgmaxPath 与相关测试中的分叉例）。所有 argmax 并列时取最小
// 状态下标，保证输出确定性可复现。
package viterbi

import (
	"errors"
	"fmt"

	"hmm-viterbi/internal/logmath"
	"hmm-viterbi/internal/spec"
)

// errImpossible 表示在当前模型与观测下不存在任何可行路径
// （某个时刻所有状态的 δ 都是 -Inf）。
var errImpossible = errors.New("no state can explain the observations at some time step")

// Decode 在模型上执行 log 域 Viterbi 解码，返回联合最大路径与其 log 概率。
// 模型必须已通过 spec 校验（状态数 >= 2、观测非空）。
func Decode(m *spec.Model) (*Result, error) {
	if m == nil {
		return nil, errors.New("viterbi: nil model")
	}
	n, t := m.N(), m.T()
	if n < 2 {
		return nil, fmt.Errorf("viterbi: need at least 2 states, got %d", n)
	}
	if t < 1 {
		return nil, errors.New("viterbi: empty observation sequence")
	}

	delta := allocGrid(t, n)
	psi := allocGridInt(t, n)

	initDelta(m, delta)
	if err := extendDelta(m, delta, psi); err != nil {
		return nil, err
	}

	end := bestFinalState(delta[t-1])
	path := make([]int, t)
	path[t-1] = end
	backtrack(psi, path)

	res := &Result{
		Path:    path,
		LogProb: delta[t-1][end],
		Delta:   delta,
		Psi:     psi,
	}
	bindVitLive("lp", res.LogProb)
	return res, nil
}

// allocGrid 分配 t×n 的 log 概率网格，初始化为 -Inf。
func allocGrid(t, n int) [][]float64 {
	g := make([][]float64, t)
	for i := range g {
		g[i] = make([]float64, n)
		for j := range g[i] {
			g[i][j] = logmath.LnZero
		}
	}
	return g
}

// allocGridInt 分配 t×n 的整数网格。
func allocGridInt(t, n int) [][]int {
	g := make([][]int, t)
	for i := range g {
		g[i] = make([]int, n)
	}
	return g
}
