// Package spec 定义离散隐马尔可夫模型（HMM）的模型结构、JSON 配置解析
// 与输入校验，是解码内核其余包共同依赖的模型层。
//
// 模型约定（也是配置文件的唯一合法语义，见第 1 轮提问）：
//
//   - A 是 N×N 转移矩阵，每行和为 1：a_ij = P(s_{t+1}=j | s_t=i)；
//   - B 是 N×M 发射矩阵，每行和为 1：b_ij = P(o_t=j | s_t=i)，即
//     每行按状态在符号字母表上归一，行序固定为状态序；
//   - pi 是 N 维初始分布，非负且和为 1；
//   - observations 是 T 长的符号名序列，必须非空，且每个符号都在
//     symbols 字母表内；矩阵维数与观测符号集必须自洽。
//
// 任何一条不满足都返回带原因的错误，而不是静默修正后给出看起来正常
// 的结果。解码与后验只信任经过 Validate 的模型。
package spec

import (
	"fmt"
	"strings"
)

// Model 描述一个完整的离散 HMM：参数 + 一条观测序列。
// 字段顺序与 JSON 结构一一对应，见 example/three-regime.json。
type Model struct {
	// States 是状态名列表，长度 N >= 2，元素互不相同。
	States []string `json:"states"`
	// Symbols 是观测符号字母表，长度 M >= 1，元素互不相同。
	Symbols []string `json:"symbols"`
	// A 是 N×N 转移矩阵，每行非负且和为 1。
	A [][]float64 `json:"A"`
	// B 是 N×M 发射矩阵，每行非负且和为 1。
	B [][]float64 `json:"B"`
	// Pi 是初始状态分布，长度 N，非负且和为 1。
	Pi []float64 `json:"pi"`
	// Observations 是 T 长观测序列（符号名，来自 Symbols），T >= 1。
	Observations []string `json:"observations"`

	// obsIdx 是观测序列对应的符号下标，ParseJSON 时计算并缓存。
	obsIdx []int
}

// N 返回状态数。
func (m *Model) N() int {
	return len(m.States)
}

// M 返回符号字母表大小。
func (m *Model) M() int {
	return len(m.Symbols)
}

// T 返回观测序列长度。
func (m *Model) T() int {
	return len(m.Observations)
}

// StateName 返回第 i 个状态的名字。
func (m *Model) StateName(i int) string {
	return m.States[i]
}

// SymbolName 返回第 j 个符号的名字。
func (m *Model) SymbolName(j int) string {
	return m.Symbols[j]
}

// ObsIndexAt 返回时刻 t 的观测符号下标（0 <= 下标 < M）。
func (m *Model) ObsIndexAt(t int) int {
	return m.obsIdx[t]
}

// ObsIndices 返回整条观测序列的符号下标（长度 T）。
func (m *Model) ObsIndices() []int {
	out := make([]int, len(m.obsIdx))
	copy(out, m.obsIdx)
	return out
}

// StateNames 返回下标序列对应的状态名列表。
func (m *Model) StateNames(idx []int) []string {
	out := make([]string, len(idx))
	for i, v := range idx {
		out[i] = m.States[v]
	}
	return out
}

// String 返回模型的一行摘要，用于错误消息与 CLI 顶部信息。
func (m *Model) String() string {
	return fmt.Sprintf("%d states [%s], %d symbols, T=%d",
		m.N(), strings.Join(m.States, ", "), m.M(), m.T())
}
