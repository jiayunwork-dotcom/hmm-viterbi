// Command hmm-viterbi 是离散隐马尔可夫模型（HMM）状态解码核算的命令行工具。
//
// 用法：
//
//	hmm-viterbi decode <model.json>
//	hmm-viterbi version
//	hmm-viterbi help
//
// decode 子命令读取一份 JSON 配置文件（转移矩阵 A、发射矩阵 B、初始分布
// pi、状态名、符号字母表与观测序列），输出：
//
//  1. log 域 Viterbi 最大联合路径（不是逐时刻后验众数）；
//  2. 观测的对数似然 log P(o)；
//  3. 前向后向算出的逐时刻后验 γ_t(i) = P(s_t=i|o)，每行和为 1。
//
// 非法输入（文件缺失、JSON 错误、A/B/pi 行和不为 1、观测符号不在字母表、
// 观测为空、状态数小于 2、矩阵维数与观测不符）一律写入标准错误并返回
// 非零退出码，不会静默输出看似正常的结果。
package main

import (
	"fmt"
	"io"
	"os"

	"hmm-viterbi/internal/fwdback"
	"hmm-viterbi/internal/spec"
	"hmm-viterbi/internal/viterbi"
)

// version 是 `hmm-viterbi version` 输出的版本号。
const version = "0.1.0"

const usageText = `usage: hmm-viterbi <subcommand> [arguments]

subcommands:
  decode <model.json>   read a discrete HMM (transition A, emission B,
                        initial pi, alphabet, observations) and print the
                        Viterbi path, the observation log-likelihood
                        log P(o), and the per-time posterior gamma
  version               print the version string
  help                  show this help

examples:
  hmm-viterbi decode example/three-regime.json

model file fields (see example/three-regime.json):
  states        state names, at least two
  symbols       observation symbol alphabet, at least one
  A             N x N transition matrix, each row non-negative and sums to 1
  B             N x M emission matrix, each row non-negative and sums to 1
  pi            initial state distribution, non-negative and sums to 1
  observations  non-empty sequence of symbols from the alphabet
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run 是 CLI 的可测试入口：args 不含程序名。返回值即进程退出码：
// 0 成功；1 核算失败（配置读取或校验失败）；2 用法错误。
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	switch args[0] {
	case "decode":
		return runDecode(args[1:], stdout, stderr)
	case "version":
		fmt.Fprintf(stdout, "hmm-viterbi %s\n", version)
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usageText)
		return 0
	default:
		fmt.Fprintf(stderr, "hmm-viterbi: unknown subcommand %q\n\n", args[0])
		fmt.Fprint(stderr, usageText)
		return 2
	}
}

// runDecode 实现 decode 子命令：读取并校验模型、执行 Viterbi 解码与
// 前向后向，然后打印报告。
func runDecode(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprint(stderr, usageText)
		return 2
	}
	m, err := spec.ParseFile(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "hmm-viterbi: %v\n", err)
		return 1
	}
	decoded, err := viterbi.Decode(m)
	if err != nil {
		fmt.Fprintf(stderr, "hmm-viterbi: %v\n", err)
		return 1
	}
	post, err := fwdback.Posterior(m)
	if err != nil {
		fmt.Fprintf(stderr, "hmm-viterbi: %v\n", err)
		return 1
	}
	if err := writeDecodeReport(stdout, m, decoded, post); err != nil {
		fmt.Fprintf(stderr, "hmm-viterbi: %v\n", err)
		return 1
	}
	return 0
}
