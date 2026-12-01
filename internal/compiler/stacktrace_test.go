package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	flagrt "flag-lang/runtime"
)

func writeBoomFlag(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "boom.flag")
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestCompileProgramEmitsLineDirectives(t *testing.T) {
	path := writeBoomFlag(t, `{:namespace "boom"}
(defn explode []
  (throw "nope"))
(explode)
`)
	out, err := CompileProgram(path)
	if err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	got := string(out)
	if !strings.Contains(got, "//line "+path+":") {
		t.Fatalf("generated Go missing //line for %s:\n%s", path, got)
	}
	if !strings.Contains(got, "boom.flag:3") {
		t.Fatalf("generated Go missing boom.flag:3:\n%s", got)
	}
}

func runGeneratedMain(t *testing.T, goSource []byte) (string, error) {
	t.Helper()
	dir := t.TempDir()
	mainPath := filepath.Join(dir, "main.go")
	if err := os.WriteFile(mainPath, goSource, 0o644); err != nil {
		t.Fatal(err)
	}
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", mainPath)
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func assertFLAGStackFrame(t *testing.T, output, fileFragment string, line int) {
	t.Helper()
	want := fileFragment + ":"
	if !strings.Contains(output, want) {
		t.Fatalf("stack missing %q:\n%s", want, output)
	}
	marker := fileFragment + ":" + strconv.Itoa(line)
	if !strings.Contains(output, marker) {
		t.Fatalf("stack missing FLAG location %q:\n%s", marker, output)
	}
}

func TestPanicStackShowsFLAGThrowSite(t *testing.T) {
	path := writeBoomFlag(t, `{:namespace "boom"}
(defn explode []
  (throw "nope"))
(explode)
`)
	src, err := CompileProgram(path)
	if err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	out, runErr := runGeneratedMain(t, src)
	if runErr == nil {
		t.Fatalf("expected panic, got success:\n%s", out)
	}
	if !strings.Contains(out, "nope") {
		t.Fatalf("expected panic message nope:\n%s", out)
	}
	assertFLAGStackFrame(t, out, "boom.flag", 3)
}

func TestStacktraceToStringsShowsFLAGThrowSite(t *testing.T) {
	path := writeBoomFlag(t, `{:namespace "boom"}
(defn explode []
  (throw "nope"))
(let [e (try (explode) (catch Exception e e))]
  (doseq [s (stacktrace-to-strings (ex-stacktrace e))]
    (println s)))
`)
	src, err := CompileProgram(path)
	if err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	out, runErr := runGeneratedMain(t, src)
	if runErr != nil {
		t.Fatalf("expected success printing stack, got:\n%s\n%v", out, runErr)
	}
	assertFLAGStackFrame(t, out, "boom.flag", 3)
}

func TestDivByZeroPrintsFLAGOnlyStack(t *testing.T) {
	path := writeBoomFlag(t, `(defn foo [n] (/ 20 n))
(defn bar [] (foo 0))
(defn main [] (bar))
`)
	src, err := CompileProgram(path)
	if err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	if !strings.Contains(string(src), "defer flagrt.ExitOnPanic()") {
		t.Fatalf("generated main missing ExitOnPanic:\n%s", src)
	}
	out, runErr := runGeneratedMain(t, src)
	if runErr == nil {
		t.Fatalf("expected panic, got success:\n%s", out)
	}
	if !strings.Contains(out, "division by zero") {
		t.Fatalf("missing panic message:\n%s", out)
	}
	if strings.Contains(out, "goroutine ") || strings.Contains(out, "math/big") || strings.Contains(out, ".go:") {
		t.Fatalf("Go frames leaked:\n%s", out)
	}
	if !strings.Contains(out, "foo\t") || !strings.Contains(out, "bar\t") || !strings.Contains(out, "main\t") {
		t.Fatalf("missing FLAG function names:\n%s", out)
	}
	assertFLAGStackFrame(t, out, "boom.flag", 1)
	assertFLAGStackFrame(t, out, "boom.flag", 2)
	assertFLAGStackFrame(t, out, "boom.flag", 3)
}

func TestPanicStackShowsFLAGNthSite(t *testing.T) {
	path := writeBoomFlag(t, `{:namespace "boom"}
(defn explode []
  (nth [] 0))
(explode)
`)
	src, err := CompileProgram(path)
	if err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	out, runErr := runGeneratedMain(t, src)
	if runErr == nil {
		t.Fatalf("expected panic, got success:\n%s", out)
	}
	assertFLAGStackFrame(t, out, "boom.flag", 3)
}

func TestSourceLineStmtEdgeCases(t *testing.T) {
	stmt := compiler__source_line_stmt_arity_3(flagrt.NewString("a.flag"), flagrt.NewLong(4), flagrt.NewLong(2))
	if flagrt.IsNil(stmt) {
		t.Fatal("expected line stmt")
	}
	got := flagString(flagMapGet(stmt, "code"))
	if got != "//line a.flag:4:2\n" {
		t.Fatalf("code %q", got)
	}
	if !flagrt.IsNil(compiler__source_line_stmt_arity_3(flagrt.NewString(""), flagrt.NewLong(1), flagrt.NewLong(1))) {
		t.Fatal("empty file should skip")
	}
	if !flagrt.IsNil(compiler__source_line_stmt_arity_3(flagrt.NewString("a.flag"), flagrt.NewLong(0), flagrt.NewLong(1))) {
		t.Fatal("line 0 should skip")
	}
	if !flagrt.IsNil(compiler__source_line_stmt_arity_3(flagrt.NewString("a\nb.flag"), flagrt.NewLong(1), flagrt.NewLong(1))) {
		t.Fatal("newline in path should skip")
	}
	noCol := compiler__source_line_stmt_arity_3(flagrt.NewString("a.flag"), flagrt.NewLong(8), flagrt.NewLong(0))
	if flagString(flagMapGet(noCol, "code")) != "//line a.flag:8\n" {
		t.Fatalf("col 0 should omit column: %q", flagString(flagMapGet(noCol, "code")))
	}
}

func TestWithSourcePosOnlyLists(t *testing.T) {
	ctx := flagrt.NewMap(flagrt.NewKeyword("source-file"), flagrt.NewString("x.flag"))
	part := flagrt.NewMap(
		flagrt.NewKeyword("stmts"), flagrt.NewArray(),
		flagrt.NewKeyword("ctx"), ctx,
	)
	sym := flagrt.NewMap(
		flagrt.NewKeyword("kind"), flagrt.NewKeyword("symbol"),
		flagrt.NewKeyword("line"), flagrt.NewLong(3),
		flagrt.NewKeyword("col"), flagrt.NewLong(1),
	)
	unchanged := compiler__with_source_pos_arity_2(part, sym)
	if flagrt.Count(flagMapGet(unchanged, "stmts")) != 0 {
		t.Fatal("symbols should not get //line")
	}
	list := flagrt.NewMap(
		flagrt.NewKeyword("kind"), flagrt.NewKeyword("list"),
		flagrt.NewKeyword("line"), flagrt.NewLong(3),
		flagrt.NewKeyword("col"), flagrt.NewLong(1),
	)
	lined := compiler__with_source_pos_arity_2(part, list)
	stmts := flagMapGet(lined, "stmts")
	if flagrt.Count(stmts) != 1 {
		t.Fatalf("list should append one line stmt, got %d", flagrt.Count(stmts))
	}
	code := flagString(flagMapGet(flagrt.Nth(stmts, flagrt.NewLong(0)), "code"))
	if code != "//line x.flag:3:1\n" {
		t.Fatalf("code %q", code)
	}
}

func TestCompileStringHasNoLineDirectives(t *testing.T) {
	out, err := Compile(`
(defn explode []
  (throw "nope"))
(explode)
`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if strings.Contains(string(out), "//line ") {
		t.Fatalf("Compile(string) should not emit //line:\n%s", out)
	}
}
