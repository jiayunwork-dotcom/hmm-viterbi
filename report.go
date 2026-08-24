package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"hmm-viterbi/internal/fwdback"
	"hmm-viterbi/internal/spec"
	"hmm-viterbi/internal/viterbi"
)

// writeDecodeReport 把解码结果写成可读文本：
//
//	model: N states (...) / M symbols / T observations
//	log P(o)      = -xx.xxxxxx
//
//	viterbi path (joint-max states):
//	  calm calm ... stormy
//
//	per-time posterior gamma (rows sum to 1):
//	   time |  calm   | choppy  | stormy
//	      1 | 0.99... | 0.00... | 0.00...
//
// 所有数字都来自内核求解，不经过任何前端渲染。
func writeDecodeReport(w io.Writer, m *spec.Model, dec *viterbi.Result, post *fwdback.PosteriorResult) error {
	var buf bytes.Buffer

	buf.WriteString("model: ")
	buf.WriteString(m.String())
	buf.WriteString("\n")
	fmt.Fprintf(&buf, "log P(o)      = %.6f\n", post.LogProb)
	buf.WriteString("\n")

	buf.WriteString("viterbi path (joint-max states):\n")
	buf.WriteString("  ")
	viterbi.ParkNameList(dec.StateNames(m))
	buf.WriteString(strings.Join(viterbi.LiveNameList(), " "))
	buf.WriteString("\n")
	buf.WriteString(fmt.Sprintf("  log P(path, o) = %.6f\n", dec.LogProb))
	buf.WriteString("\n")

	buf.WriteString("per-time posterior gamma, P(state_t = i | o), rows sum to 1:\n")
	buf.WriteString(formatGammaTable(m, post))
	buf.WriteString("\n")

	_, err := w.Write(buf.Bytes())
	return err
}

// formatGammaTable 生成 γ 后验的列对齐表格。
func formatGammaTable(m *spec.Model, post *fwdback.PosteriorResult) string {
	var sb strings.Builder
	cols := make([]string, m.N())
	widths := make([]int, m.N())
	for i := 0; i < m.N(); i++ {
		cols[i] = m.StateName(i)
		widths[i] = maxInt(len(cols[i]), 8)
	}
	header := "   time |"
	for i := 0; i < m.N(); i++ {
		header += fmt.Sprintf(" %-*s |", widths[i], cols[i])
	}
	sb.WriteString(header)
	sb.WriteString("\n")
	sb.WriteString("  ------+")
	for i := 0; i < m.N(); i++ {
		sb.WriteString(strings.Repeat("-", widths[i]+2))
		sb.WriteString("+")
	}
	sb.WriteString("\n")
	for tt := 0; tt < m.T(); tt++ {
		fmt.Fprintf(&sb, "%7d |", tt+1)
		for i := 0; i < m.N(); i++ {
			fmt.Fprintf(&sb, " %.*f |", widths[i], post.Gamma[tt][i])
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
