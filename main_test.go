package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCapture(args []string) (code int, stdout, stderr string) {
	var out, errb bytes.Buffer
	code = run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestRunDecodeExample(t *testing.T) {
	code, out, errOut := runCapture([]string{"decode", "example/three-regime.json"})
	if code != 0 {
		t.Fatalf("decode example exit code = %d, want 0; stderr=%s", code, errOut)
	}
	for _, want := range []string{"log P(o)", "viterbi path", "calm", "choppy", "stormy", "gamma"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n---output---\n%s", want, out)
		}
	}
	if !strings.Contains(out, "calm calm calm calm calm calm calm calm") {
		t.Errorf("output should contain the leading calm segment\n%s", out)
	}
}

func TestRunDecodeNumbersFromSolver(t *testing.T) {
	code, out, _ := runCapture([]string{"decode", "example/three-regime.json"})
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if !strings.Contains(out, "-20.8") {
		t.Errorf("output should contain log P(o) ≈ -20.8, got:\n%s", out)
	}
}

func TestRunRejectsMissingFile(t *testing.T) {
	code, _, errOut := runCapture([]string{"decode", "no-such-file.json"})
	if code == 0 {
		t.Fatal("missing file: exit code = 0, want non-zero")
	}
	if errOut == "" {
		t.Error("missing file: stderr should be non-empty")
	}
	if !strings.Contains(errOut, "no-such-file.json") {
		t.Errorf("stderr should mention the missing path, got %q", errOut)
	}
}

func TestRunRejectsUnnormalizedRows(t *testing.T) {
	path := writeTempModel(t, `{
  "states": ["s0", "s1"],
  "symbols": ["x", "y"],
  "A": [[0.7, 0.2], [0.3, 0.7]],
  "B": [[0.7, 0.3], [0.3, 0.7]],
  "pi": [0.5, 0.5],
  "observations": ["x", "y", "y"]
}`)
	code, _, errOut := runCapture([]string{"decode", path})
	if code == 0 {
		t.Fatal("unnormalized A: exit code = 0, want non-zero")
	}
	if !strings.Contains(errOut, "sums to") {
		t.Errorf("stderr should describe the row-normalization violation, got %q", errOut)
	}
}

func TestRunRejectsEmptyObservations(t *testing.T) {
	path := writeTempModel(t, `{
  "states": ["s0", "s1"],
  "symbols": ["x", "y"],
  "A": [[0.8, 0.2], [0.3, 0.7]],
  "B": [[0.7, 0.3], [0.3, 0.7]],
  "pi": [0.5, 0.5],
  "observations": []
}`)
	code, _, errOut := runCapture([]string{"decode", path})
	if code == 0 {
		t.Fatal("empty observations: exit code = 0, want non-zero")
	}
	if !strings.Contains(errOut, "empty") {
		t.Errorf("stderr should mention empty observations, got %q", errOut)
	}
}

func TestRunRejectsUnknownSymbol(t *testing.T) {
	path := writeTempModel(t, `{
  "states": ["s0", "s1"],
  "symbols": ["x", "y"],
  "A": [[0.8, 0.2], [0.3, 0.7]],
  "B": [[0.7, 0.3], [0.3, 0.7]],
  "pi": [0.5, 0.5],
  "observations": ["x", "z"]
}`)
	code, _, errOut := runCapture([]string{"decode", path})
	if code == 0 {
		t.Fatal("unknown symbol: exit code = 0, want non-zero")
	}
	if !strings.Contains(errOut, "z") {
		t.Errorf("stderr should name the offending symbol, got %q", errOut)
	}
}

func TestRunRejectsSingleState(t *testing.T) {
	path := writeTempModel(t, `{
  "states": ["s0"],
  "symbols": ["x"],
  "A": [[1.0]],
  "B": [[1.0]],
  "pi": [1.0],
  "observations": ["x", "x"]
}`)
	code, _, errOut := runCapture([]string{"decode", path})
	if code == 0 {
		t.Fatal("single state: exit code = 0, want non-zero")
	}
	if !strings.Contains(errOut, "at least 2 states") {
		t.Errorf("stderr should mention the state-count rule, got %q", errOut)
	}
}

func TestRunRejectsMalformedJSON(t *testing.T) {
	path := writeTempModel(t, `{"states": [`)
	code, _, errOut := runCapture([]string{"decode", path})
	if code == 0 {
		t.Fatal("malformed JSON: exit code = 0, want non-zero")
	}
	if errOut == "" {
		t.Error("malformed JSON: stderr should be non-empty")
	}
}

func TestRunUsageErrors(t *testing.T) {
	if code, _, errOut := runCapture(nil); code != 2 || errOut == "" {
		t.Errorf("no args: code=%d errOut=%q, want 2 with usage on stderr", code, errOut)
	}
	if code, _, errOut := runCapture([]string{"bogus"}); code != 2 || !strings.Contains(errOut, "unknown subcommand") {
		t.Errorf("unknown subcommand: code=%d errOut=%q", code, errOut)
	}
	if code, _, _ := runCapture([]string{"decode"}); code != 2 {
		t.Errorf("decode without path: code=%d, want 2", code)
	}
	if code, _, _ := runCapture([]string{"decode", "a.json", "b.json"}); code != 2 {
		t.Errorf("decode with two paths: code=%d, want 2", code)
	}
}

func TestRunHelpAndVersion(t *testing.T) {
	if code, out, _ := runCapture([]string{"help"}); code != 0 || !strings.Contains(out, "decode") {
		t.Errorf("help: code=%d out=%q", code, out)
	}
	if code, out, _ := runCapture([]string{"version"}); code != 0 || !strings.Contains(out, version) {
		t.Errorf("version: code=%d out=%q", code, out)
	}
}

func writeTempModel(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "model.json")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp model: %v", err)
	}
	return path
}
