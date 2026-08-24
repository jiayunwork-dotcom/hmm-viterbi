package spec

import "fmt"

// SymbolIndex 返回符号名字 j 在字母表中的下标；不在字母表时返回 -1。
// 供不持有 Model 的场合（如校验辅助代码）查询符号映射。
func (m *Model) SymbolIndex(name string) int {
	for j, s := range m.Symbols {
		if s == name {
			return j
		}
	}
	return -1
}

// StateIndex 返回状态名 i 在状态列表中的下标；不存在时返回 -1。
func (m *Model) StateIndex(name string) int {
	for i, s := range m.States {
		if s == name {
			return i
		}
	}
	return -1
}

// DescribeObservations 返回观测序列的可读摘要，最多显示前 maxShow 个
// 符号名，超长用省略号表示。
func (m *Model) DescribeObservations(maxShow int) string {
	if len(m.Observations) == 0 {
		return "[]"
	}
	n := len(m.Observations)
	if n > maxShow {
		return fmt.Sprintf("[%s ...] (%d total)", join(m.Observations[:maxShow], " "), n)
	}
	return "[" + join(m.Observations, " ") + "]"
}

func join(xs []string, sep string) string {
	out := ""
	for i, x := range xs {
		if i > 0 {
			out += sep
		}
		out += x
	}
	return out
}
