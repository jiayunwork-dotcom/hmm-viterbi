package spec

// 一组用于测试与命令行示例的规范模型。fixtures 保证各测试包用
// 同一套「已知答案」的算例，方便对照手工核算与暴力枚举。

// ThreeRegime 返回 example/three-regime.json 所对应的三状态模型：
// 三个状态的发射高度可分，观测序列内嵌五段区制切换
// （calm×8 → choppy×8 → stormy×8 → choppy×8 → calm×8）。
// Viterbi 解码应精确还原这五段。
func ThreeRegime() *Model {
	obs := []string{}
	seg := func(s string, n int) {
		for i := 0; i < n; i++ {
			obs = append(obs, s)
		}
	}
	seg("low", 8)
	seg("medium", 8)
	seg("high", 8)
	seg("medium", 8)
	seg("low", 8)

	m, err := FromParts(
		[]string{"calm", "choppy", "stormy"},
		[]string{"low", "medium", "high"},
		[][]float64{
			{0.92, 0.05, 0.03},
			{0.03, 0.92, 0.05},
			{0.03, 0.05, 0.92},
		},
		[][]float64{
			{0.88, 0.07, 0.05},
			{0.06, 0.88, 0.06},
			{0.04, 0.06, 0.90},
		},
		[]float64{0.34, 0.33, 0.33},
		obs,
	)
	if err != nil {
		// 构造是仓库自带的静态数据，校验必须恒通过；失败说明代码回归。
		panic("three-regime fixture is invalid: " + err.Error())
	}
	return m
}

// TwoStateSym 返回两状态对称模型：转移与发射都对角占优但不完全对称，
// 观测为 x,y,y。手工核算可得 Viterbi 路径为 [1,1,1]。
func TwoStateSym() *Model {
	m, err := FromParts(
		[]string{"s0", "s1"},
		[]string{"x", "y"},
		[][]float64{
			{0.8, 0.2},
			{0.3, 0.7},
		},
		[][]float64{
			{0.7, 0.3},
			{0.3, 0.7},
		},
		[]float64{0.5, 0.5},
		[]string{"x", "y", "y"},
	)
	if err != nil {
		panic("two-state fixture is invalid: " + err.Error())
	}
	return m
}

// DivergenceModel 返回用于检验「逐时刻 argmax γ ≠ Viterbi 联合最大」
// 的两状态模型：观测 x,x,y,y,x,y（六个时刻）下，Viterbi 全程停在
// 状态 0（log P ≈ -6.4908），而 γ 后验的逐时刻众数路径是
// [0,0,1,1,0,1]，后者的联合概率（≈ -7.8359）严格更小。
func DivergenceModel() *Model {
	m, err := FromParts(
		[]string{"s0", "s1"},
		[]string{"x", "y"},
		[][]float64{
			{0.8, 0.2},
			{0.3, 0.7},
		},
		[][]float64{
			{0.7, 0.3},
			{0.3, 0.7},
		},
		[]float64{0.5, 0.5},
		[]string{"x", "x", "y", "y", "x", "y"},
	)
	if err != nil {
		panic("divergence fixture is invalid: " + err.Error())
	}
	return m
}
