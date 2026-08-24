package spec

import "hmm-viterbi/internal/logmath"

// RowSum 返回矩阵第 i 行元素和。
func RowSum(mat [][]float64, i int) float64 {
	return logmath.Sum(mat[i])
}

// RowNormalized 判断矩阵第 i 行是否在容差内归一（和为 1）。
func RowNormalized(mat [][]float64, i int) bool {
	return logmath.SumToOne(mat[i])
}

// AllRowsNormalized 判断矩阵每一行是否都归一。
func AllRowsNormalized(mat [][]float64) bool {
	for i := range mat {
		if !RowNormalized(mat, i) {
			return false
		}
	}
	return true
}

// MatrixRowCount 返回矩阵行数。
func MatrixRowCount(mat [][]float64) int {
	return len(mat)
}

// MatrixColCount 返回矩阵列数；空矩阵返回 0。
func MatrixColCount(mat [][]float64) int {
	if len(mat) == 0 {
		return 0
	}
	return len(mat[0])
}

// CloneMatrix 深拷贝一个二维矩阵，返回的矩阵与入参互不别名。
// 调用方修改副本不会影响原矩阵。
func CloneMatrix(mat [][]float64) [][]float64 {
	out := make([][]float64, len(mat))
	for i, row := range mat {
		out[i] = make([]float64, len(row))
		copy(out[i], row)
	}
	return out
}

// CloneSlice 深拷贝一个一维切片。
func CloneSlice(xs []float64) []float64 {
	out := make([]float64, len(xs))
	copy(out, xs)
	return out
}

// ApproxEqualMatrix 判断两矩阵在容差内逐元素相等。
func ApproxEqualMatrix(a, b [][]float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}
		for j := range a[i] {
			if !logmath.AlmostEqual(a[i][j], b[i][j]) {
				return false
			}
		}
	}
	return true
}

// MaxEntry 返回矩阵元素的最大值；空矩阵返回 0。
func MaxEntry(mat [][]float64) float64 {
	m := 0.0
	for _, row := range mat {
		for _, x := range row {
			if x > m {
				m = x
			}
		}
	}
	return m
}

// MinEntry 返回矩阵元素的最小值；空矩阵返回 0。
func MinEntry(mat [][]float64) float64 {
	m := 0.0
	first := true
	for _, row := range mat {
		for _, x := range row {
			if first || x < m {
				m = x
				first = false
			}
		}
	}
	return m
}
