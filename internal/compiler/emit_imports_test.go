package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	flagrt "flag-lang/runtime"
)

func TestEntryUsesCLIArgs(t *testing.T) {
	kwHasRest := flagrt.NewKeyword("has-rest")
	kwParams := flagrt.NewKeyword("param-count")
	tests := []struct {
		name  string
		entry flagrt.Value
		want  bool
	}{
		{"nil", flagrt.NilValue, false},
		{"zero-arg", flagrt.NewMap(kwParams, flagrt.NewLong(0)), false},
		{"one-arg", flagrt.NewMap(kwParams, flagrt.NewLong(1)), true},
		{"rest", flagrt.NewMap(kwHasRest, flagrt.NewBool(true)), true},
		{"rest-false-zero", flagrt.NewMap(kwHasRest, flagrt.NewBool(false), kwParams, flagrt.NewLong(0)), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := compiler__entry_uses_cli_args_q_arity_1(tt.entry)
			if flagrt.IsTruthy(got) != tt.want {
				t.Fatalf("entry-uses-cli-args? => %v want %v", got, tt.want)
			}
		})
	}
}

func TestEmitImportsOmitsOSWithoutCLIOrTests(t *testing.T) {
	src := compiler__emit_imports_arity_5(
		flagrt.NewBool(false),
		flagrt.NewBool(true),
		flagrt.NewVector(),
		flagrt.NewMap(flagrt.NewKeyword("param-count"), flagrt.NewLong(0)),
		flagrt.NewVector(),
	)
	got := src.StringValue()
	if strings.Contains(got, `"os"`) {
		t.Fatalf("zero-arg main imported os:\n%s", got)
	}
	if !strings.Contains(got, `"strings"`) {
		t.Fatalf("missing strings import:\n%s", got)
	}
}

func TestEmitImportsIncludesOSForCLIArgs(t *testing.T) {
	src := compiler__emit_imports_arity_5(
		flagrt.NewBool(false),
		flagrt.NewBool(true),
		flagrt.NewVector(),
		flagrt.NewMap(flagrt.NewKeyword("param-count"), flagrt.NewLong(1)),
		flagrt.NewVector(),
	)
	got := src.StringValue()
	if !strings.Contains(got, `"os"`) {
		t.Fatalf("CLI main missing os:\n%s", got)
	}
}

func TestEmitImportsIncludesOSForTests(t *testing.T) {
	src := compiler__emit_imports_arity_5(
		flagrt.NewBool(true),
		flagrt.NewBool(true),
		flagrt.NewVector(flagrt.NewMap(flagrt.NewKeyword("label"), flagrt.NewString("t"))),
		flagrt.NilValue,
		flagrt.NewVector(),
	)
	got := src.StringValue()
	if !strings.Contains(got, `"os"`) {
		t.Fatalf("tests missing os:\n%s", got)
	}
}

func writeFlagFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func goBuildGenerated(t *testing.T, src []byte) {
	t.Helper()
	dir := t.TempDir()
	mainPath := filepath.Join(dir, "main.go")
	if err := os.WriteFile(mainPath, src, 0o644); err != nil {
		t.Fatal(err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-o", filepath.Join(dir, "out"), mainPath)
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build failed: %v\n%s\n--- source ---\n%s", err, out, src)
	}
}

func TestZeroArgMainGoBuild(t *testing.T) {
	path := writeFlagFile(t, t.TempDir(), "test.flag", `(defn foo [n] (/ 20 n))
(defn bar [] (foo 1))
(defn main [] (bar))
`)
	src, err := CompileProgram(path)
	if err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	got := string(src)
	if strings.Contains(got, `"os"`) {
		t.Fatalf("zero-arg main imported os:\n%s", got)
	}
	goBuildGenerated(t, src)
}

func TestMainWithArgsStillImportsOS(t *testing.T) {
	path := writeFlagFile(t, t.TempDir(), "test.flag", `(defn main [n] n)
`)
	src, err := CompileProgram(path)
	if err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	got := string(src)
	if !strings.Contains(got, "os.Args") {
		t.Fatalf("args main missing os.Args:\n%s", got)
	}
	goBuildGenerated(t, src)
}
