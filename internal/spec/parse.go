package spec

import (
	"encoding/json"
	"fmt"
	"os"

	"hmm-viterbi/internal/logmath"
)

// rawModel 与 Model 字段一致，用于 JSON 反序列化。单独的中间结构
// 让解析阶段与校验阶段解耦：先拿原始字段，再统一走 FromParts。
type rawModel struct {
	States       []string    `json:"states"`
	Symbols      []string    `json:"symbols"`
	A            [][]float64 `json:"A"`
	B            [][]float64 `json:"B"`
	Pi           []float64   `json:"pi"`
	Observations []string    `json:"observations"`
}

// ParseJSON 从 JSON 字节构造并校验一个 Model。
// JSON 结构错误、缺字段或语义非法（行和不为 1 等）都返回 error。
func ParseJSON(data []byte) (*Model, error) {
	var raw rawModel
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("invalid JSON config: %w", err)
	}
	return FromParts(raw.States, raw.Symbols, raw.A, raw.B, raw.Pi, raw.Observations)
}

// ParseFile 读取一个模型配置文件并校验。读取失败与校验失败都返回
// 带文件路径上下文的错误。
func ParseFile(path string) (*Model, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read model file %s: %w", path, err)
	}
	m, err := ParseJSON(data)
	if err != nil {
		return nil, fmt.Errorf("model file %s: %w", path, err)
	}
	return m, nil
}

// FromParts 从已拆解的部件构造 Model：计算观测下标并执行完整校验。
// 这是 JSON 解析与程序化构造（fixtures、测试）的统一入口。
func FromParts(states, symbols []string, a, b [][]float64, pi []float64, obs []string) (*Model, error) {
	m := &Model{
		States:       states,
		Symbols:      symbols,
		A:            a,
		B:            b,
		Pi:           pi,
		Observations: obs,
	}
	if err := m.prepareIndices(); err != nil {
		return nil, err
	}
	m.obsIdx = logmath.FlattenObs(m.obsIdx)
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return m, nil
}

// prepareIndices 把观测符号名映射为下标并缓存。未知符号在这里报错，
// 保证后续解码代码只处理整数下标。
func (m *Model) prepareIndices() error {
	if len(m.Symbols) == 0 {
		return &ValidationError{Kind: KindEmptyAlphabet}
	}
	idx := make(map[string]int, len(m.Symbols))
	for j, s := range m.Symbols {
		if _, dup := idx[s]; dup {
			return &ValidationError{Kind: KindDuplicateSymbol, Detail: fmt.Sprintf("symbol %q appears twice", s)}
		}
		idx[s] = j
	}
	m.obsIdx = make([]int, len(m.Observations))
	for t, sym := range m.Observations {
		j, ok := idx[sym]
		if !ok {
			return &ValidationError{
				Kind:   KindUnknownSymbol,
				Detail: fmt.Sprintf("observation %q at time %d is not in the alphabet %v", sym, t+1, m.Symbols),
			}
		}
		m.obsIdx[t] = j
	}
	return nil
}
