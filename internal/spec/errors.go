package spec

import "fmt"

// Kind 标识一条校验错误属于哪一类，便于测试断言与命令行给出稳定文案。
type Kind int

const (
	// KindMalformed 是 JSON 结构层面的错误（反序列化失败）。
	KindMalformed Kind = iota
	// KindTooFewStates 是状态数小于 2。
	KindTooFewStates
	// KindDuplicateState 是状态名重复。
	KindDuplicateState
	// KindEmptyAlphabet 是符号字母表为空。
	KindEmptyAlphabet
	// KindDuplicateSymbol 是符号名重复。
	KindDuplicateSymbol
	// KindUnknownSymbol 是观测序列里出现字母表外的符号。
	KindUnknownSymbol
	// KindEmptyObservations 是观测序列为空。
	KindEmptyObservations
	// KindBadTransitionRows 是 A 的维数/非负性/行和不为 1。
	KindBadTransitionRows
	// KindBadEmissionRows 是 B 的维数/非负性/行和不为 1。
	KindBadEmissionRows
	// KindBadInitial 是 pi 的维数/非负性/和不为 1。
	KindBadInitial
	// KindDimensionMismatch 是矩阵维数与状态数/符号数不符。
	KindDimensionMismatch
)

// ValidationError 描述模型不合法的一个具体原因。Error() 输出可直接
// 面向终端用户；Kind 供程序化判断。
type ValidationError struct {
	Kind   Kind
	Detail string
}

// Error 实现 error 接口。
func (e *ValidationError) Error() string {
	if e == nil {
		return "<nil>"
	}
	return e.Detail
}

// IsKind 判断 err 是否为指定类别的 ValidationError。
func IsKind(err error, k Kind) bool {
	if ve, ok := err.(*ValidationError); ok {
		return ve.Kind == k
	}
	return false
}

// describe 返回人类可读的类别名，用于 CLI 在错误前加前缀说明。
func (k Kind) describe() string {
	switch k {
	case KindMalformed:
		return "malformed config"
	case KindTooFewStates:
		return "too few states"
	case KindDuplicateState:
		return "duplicate state name"
	case KindEmptyAlphabet:
		return "empty symbol alphabet"
	case KindDuplicateSymbol:
		return "duplicate symbol name"
	case KindUnknownSymbol:
		return "unknown observation symbol"
	case KindEmptyObservations:
		return "empty observation sequence"
	case KindBadTransitionRows:
		return "transition matrix rows must be non-negative and sum to 1"
	case KindBadEmissionRows:
		return "emission matrix rows must be non-negative and sum to 1"
	case KindBadInitial:
		return "initial distribution pi must be non-negative and sum to 1"
	case KindDimensionMismatch:
		return "matrix dimension does not match states or symbols"
	default:
		return "invalid model"
	}
}

// DescribeError 把任意 error 转成一行诊断文案；对 ValidationError
// 会附上类别说明，方便命令行直接展示。
func DescribeError(err error) string {
	if err == nil {
		return ""
	}
	if ve, ok := err.(*ValidationError); ok {
		return fmt.Sprintf("%s: %s", ve.Kind.describe(), ve.Detail)
	}
	return err.Error()
}
