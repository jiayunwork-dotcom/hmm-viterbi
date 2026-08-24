package spec

import (
	"fmt"
	"math/rand"
	"strconv"
)

// RandomModel 生成一个合法的随机 HMM 模型，用于测试与合成数据。
//
// 每行概率先取 [0.1, 1.1) 的随机值再归一化，保证 A、B、pi 每行严格
// 和为 1，且任何状态/符号都可行（无 0 概率），避免基准对照里的除零
// 与 -Inf 退化。r 由调用方提供：固定种子的 rand.New(rand.NewSource(k))
// 使生成结果完全可复现。
func RandomModel(r *rand.Rand, n, m, t int) *Model {
	if n < 2 || m < 1 || t < 1 {
		panic(fmt.Sprintf("RandomModel: need n>=2 m>=1 t>=1, got %d/%d/%d", n, m, t))
	}
	row := func(wide int) []float64 {
		xs := make([]float64, wide)
		for i := range xs {
			xs[i] = 0.1 + r.Float64()
		}
		s := 0.0
		for _, x := range xs {
			s += x
		}
		for i := range xs {
			xs[i] /= s
		}
		return xs
	}
	states := make([]string, n)
	for i := range states {
		states[i] = "s" + strconv.Itoa(i)
	}
	symbols := make([]string, m)
	for j := range symbols {
		symbols[j] = "q" + strconv.Itoa(j)
	}
	a := make([][]float64, n)
	b := make([][]float64, n)
	for i := 0; i < n; i++ {
		a[i] = row(n)
		b[i] = row(m)
	}
	obs := make([]string, t)
	for k := 0; k < t; k++ {
		obs[k] = symbols[r.Intn(m)]
	}
	model, err := FromParts(states, symbols, a, b, row(n), obs)
	if err != nil {
		panic("RandomModel produced an invalid model: " + err.Error())
	}
	return model
}
