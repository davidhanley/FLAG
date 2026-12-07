package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"flag-lang/internal/compiler"
	"flag-lang/internal/repl"
)

func TestRunCompileAcceptsOutputFlagAfterInput(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "hello.flag")
	outputDir := filepath.Join(dir, "out")

	source := `(ns hello.core)
(println "Hello from FLAG")
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile input: %v", err)
	}

	if err := run([]string{"compile", inputPath, "-o", outputDir}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	assertPackageEmit(t, outputDir, `fmt.Println(flagrt.Str("Hello from FLAG"))`)
}

func TestRunCompileHelloWorldDoesNotInlineIncDec(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "hello.flag")
	staleGo := filepath.Join(dir, "hello.go")
	source := `{:namespace "hello"}
(println "Hello from FLAG")
(println (inc 1))
(println (dec 2))
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile input: %v", err)
	}
	stale := "func prologue__inc_arity_1(x flagrt.Value) flagrt.Value { return x }\n" +
		"func prologue__dec_arity_1(x flagrt.Value) flagrt.Value { return x }\n"
	if err := os.WriteFile(staleGo, []byte(stale), 0o644); err != nil {
		t.Fatalf("WriteFile stale: %v", err)
	}

	if err := run([]string{"compile", inputPath, "-o", staleGo}); err != nil {
		t.Fatalf("compile: %v", err)
	}

	if data, err := os.ReadFile(staleGo); err == nil {
		t.Fatalf("compile -o hello.go left inlined Go; inc/dec must not be in this file:\n%s", data)
	}
	inspect := filepath.Join(dir, ".flag-build")
	assertPackageEmit(t, inspect, "flagrt.Inc")
	main, err := os.ReadFile(filepath.Join(inspect, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(main)
	for _, refuse := range []string{"prologue__inc", "prologue__dec", "func inc_arity", "func dec_arity"} {
		if strings.Contains(got, refuse) {
			t.Fatalf("main.go inlined prologue %q:\n%s", refuse, got)
		}
	}
	if !strings.Contains(got, "flagrt.Dec") {
		t.Fatalf("main.go missing flagrt.Dec:\n%s", got)
	}
}

func TestRunCompileWritesDefaultGoFile(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "hello.flag")
	defaultOutput := filepath.Join(dir, ".flag-build")

	source := `{:namespace "hello"}
(println (inc 41))
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile input: %v", err)
	}

	if err := run([]string{"compile", inputPath}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	assertPackageEmit(t, defaultOutput, "flagrt.Inc")
	if _, err := os.Stat(filepath.Join(dir, "hello.go")); err == nil {
		t.Fatalf("did not expect sidecar %s", filepath.Join(dir, "hello.go"))
	}
}

func assertPackageEmit(t *testing.T, dir, mainWant string) {
	t.Helper()
	mainPath := filepath.Join(dir, "main.go")
	generated, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatalf("ReadFile %s: %v", mainPath, err)
	}
	got := string(generated)
	if !strings.Contains(got, mainWant) {
		t.Fatalf("unexpected main.go:\n%s", got)
	}
	for _, refuse := range []string{"var Inc =", "var Dec =", "prologue__inc", "prologue__dec", "func inc_arity", "func dec_arity"} {
		if strings.Contains(got, refuse) {
			t.Fatalf("main inlined prologue %q:\n%s", refuse, got)
		}
	}
	prologuePath := filepath.Join(dir, "prologue", "prologue.go")
	prologue, err := os.ReadFile(prologuePath)
	if err != nil {
		t.Fatalf("ReadFile %s: %v", prologuePath, err)
	}
	if !strings.Contains(string(prologue), "package prologue") || !strings.Contains(string(prologue), "var Inc =") {
		t.Fatalf("prologue:\n%s", prologue)
	}
}

func TestRunBuildCreatesRunnableBinary(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "fib.flag")
	outputPath := filepath.Join(dir, "fibbin")

	source := `(defn fib [x] (if (< x 3) 1 (+ (fib (- x 1)) (fib (- x 2)))))
(println (fib 7))
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile input: %v", err)
	}

	if err := run([]string{"build", inputPath, "-o", outputPath}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("built binary failed: %v\n%s", err, string(result))
	}
	if strings.TrimSpace(string(result)) != "13" {
		t.Fatalf("unexpected output from built binary: %q", result)
	}

	inspect := filepath.Join(dir, ".flag-build")
	assertPackageEmit(t, inspect, "func fib_")
	if _, err := os.Stat(filepath.Join(dir, "fib.go")); err == nil {
		t.Fatalf("did not expect sidecar %s", filepath.Join(dir, "fib.go"))
	}
}

func TestRestKwargsReplMatchesBuild(t *testing.T) {
	defs := `(defn rest-kw [a & xs & {:keys [k] :or {k 0}}]
  [a xs k])
(defn kw-add [a b & {:keys [c] :or {c 0}}]
  (+ a b c))
`
	exprs := []string{
		`(rest-kw 1 2 3 & :k 9)`,
		`(kw-add 1 2 & :c 4)`,
		`(apply rest-kw [1 2 3 & :k 9])`,
		`(apply rest-kw [1 2 3] & :k 9)`,
		`(map inc [1 2 3] & :target :vector)`,
		`(apply map [inc [1 2 3] & :target :vector])`,
		`(apply map [inc [1 2 3]] & :target :vector)`,
		`(apply map inc [[1 2 3]] & :target :vector)`,
		`(name &)`,
		`(rest-kw 1)`,
		`(rest-kw 1 & :k 9)`,
	}
	var compiled strings.Builder
	compiled.WriteString(defs)
	for _, expr := range exprs {
		compiled.WriteString("(println ")
		compiled.WriteString(expr)
		compiled.WriteString(")\n")
	}

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "kwargs.flag")
	bin := filepath.Join(dir, "kwargsbin")
	if err := os.WriteFile(inputPath, []byte(compiled.String()), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := run([]string{"build", inputPath, "-o", bin}); err != nil {
		t.Fatalf("build: %v", err)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("binary failed: %v\n%s", err, out)
	}
	built := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(built) != len(exprs) {
		t.Fatalf("compiled printed %d lines, want %d:\n%q", len(built), len(exprs), built)
	}

	replForms := []string{
		`(defn rest-kw [a & xs & {:keys [k] :or {k 0}}] [a xs k])`,
		`(defn kw-add [a b & {:keys [c] :or {c 0}}] (+ a b c))`,
	}
	replForms = append(replForms, exprs...)
	got := replEvalPrinted(t, replForms...)
	if len(got) != len(replForms) {
		t.Fatalf("REPL printed %d results, want %d:\n%q", len(got), len(replForms), got)
	}
	replVals := got[2:]
	for i, want := range built {
		if replVals[i] != want {
			t.Fatalf("expr %s:\n compiled %q\n    repl %q", exprs[i], want, replVals[i])
		}
	}
}

func replEvalPrinted(t *testing.T, forms ...string) []string {
	t.Helper()
	input := strings.NewReader(strings.Join(append(append([]string{}, forms...), ":quit"), "\n") + "\n")
	var output bytes.Buffer
	if err := repl.Run(input, &output); err != nil {
		t.Fatalf("repl.Run: %v", err)
	}
	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("REPL error:\n%s", got)
	}
	parts := strings.Split(got, "flag> ")
	if len(parts) > 0 && parts[0] == "" {
		parts = parts[1:]
	}
	if len(parts) > 0 && strings.TrimSpace(parts[len(parts)-1]) == "" {
		parts = parts[:len(parts)-1]
	}
	results := make([]string, 0, len(parts))
	for _, part := range parts {
		results = append(results, strings.TrimSuffix(part, "\n"))
	}
	return results
}

func TestRunBuildDirectoryCreatesRunnableBinary(t *testing.T) {
	dir := t.TempDir()
	sourceDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(sourceDir, 0o755); err != nil {
		t.Fatalf("MkdirAll sourceDir: %v", err)
	}

	file1 := filepath.Join(sourceDir, "a.flag")
	file2 := filepath.Join(sourceDir, "b.clj")
	file3 := filepath.Join(sourceDir, "ignore.txt")
	outputPath := filepath.Join(dir, "appbin")

	if err := os.WriteFile(file1, []byte("(defn sq [x] (* x x))\n"), 0o644); err != nil {
		t.Fatalf("WriteFile %s: %v", file1, err)
	}
	if err := os.WriteFile(file2, []byte("(println (sq 7))\n"), 0o644); err != nil {
		t.Fatalf("WriteFile %s: %v", file2, err)
	}
	if err := os.WriteFile(file3, []byte("not code"), 0o644); err != nil {
		t.Fatalf("WriteFile %s: %v", file3, err)
	}

	if err := run([]string{"build", sourceDir, "-o", outputPath}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("built binary failed: %v\n%s", err, string(result))
	}
	if strings.TrimSpace(string(result)) != "49" {
		t.Fatalf("unexpected output from built binary: %q", result)
	}
}

func TestRunBuildExampleProjectDirectory(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "hello"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}

	outputPath := filepath.Join(t.TempDir(), "hello-bin")
	if err := run([]string{"build", exampleDir, "-o", outputPath}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("built example binary failed: %v\n%s", err, string(result))
	}
	if strings.TrimSpace(string(result)) != "Hello from FLAG" {
		t.Fatalf("unexpected output from example binary: %q", result)
	}
}

func TestRunBuildGoFormRunsAsync(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "async.flag")
	outputPath := filepath.Join(dir, "async-bin")
	// Requires libraries/async.lib on the search path (repo root / go.mod walk).
	source := `
{:namespace "demo"
 :imports [["async.lib" :refer [go sleep]]]}
(go (do (sleep 30) (println "from-go")))
(println "from-main")
(sleep 100)
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := run([]string{"build", inputPath, "-o", outputPath}); err != nil {
		t.Fatalf("build: %v", err)
	}
	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("run: %v\n%s", err, result)
	}
	out := string(result)
	if !strings.Contains(out, "from-main") {
		t.Fatalf("expected from-main in output:\n%s", out)
	}
	if !strings.Contains(out, "from-go") {
		t.Fatalf("expected from-go in output:\n%s", out)
	}
}

func TestRunBuildCompilerTokenizerLibrary(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "main.flag")
	sourcePath := filepath.Join(dir, "sample.flag")
	outputPath := filepath.Join(dir, "tokenizer-bin")

	source := "(+ x 10)\nfoo[bar]\n"
	if err := os.WriteFile(sourcePath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile source: %v", err)
	}

	program := `
{:namespace "main"
 :imports [["compiler/tokenizer.lib" :as "c"]
           ["async.lib" :refer [channel-receive]]]}
(defn drain [ch]
  (let [token (channel-receive ch)]
    (if (nil? token)
      nil
      (do
        (println (:token token) ":" (:line token) ":" (:offset token))
        (drain ch)))))
(defn main [& _args]
  (drain (c/tokenize-file "` + strings.ReplaceAll(sourcePath, "\\", "\\\\") + `")))
`

	if err := os.WriteFile(inputPath, []byte(program), 0o644); err != nil {
		t.Fatalf("WriteFile program: %v", err)
	}

	if err := run([]string{"build", inputPath, "-o", outputPath}); err != nil {
		t.Fatalf("build: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("tokenizer binary failed: %v\n%s", err, result)
	}
	out := string(result)
	for _, want := range []string{
		"(:1:1",
		"+:1:2",
		"x:1:4",
		"10:1:6",
		"):1:8",
		"foo:2:1",
		"[:2:4",
		"bar:2:5",
		"]:2:8",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in output:\n%s", want, out)
		}
	}
}

func TestRunBuildCompilerTokenizerMatchesGoTokenizer(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "compiler_tokenizer"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}

	fixtures, err := filepath.Glob(filepath.Join(exampleDir, "*.txt"))
	if err != nil {
		t.Fatalf("Glob fixtures: %v", err)
	}
	sort.Strings(fixtures)
	if len(fixtures) == 0 {
		t.Fatal("no compiler_tokenizer fixtures found")
	}

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "tokenizer_parity.flag")
	outputPath := filepath.Join(dir, "tokenizer-parity-bin")
	program := `
{:namespace "main"
 :imports [["compiler/tokenizer.lib" :as "c"]
           ["async.lib" :refer [channel-receive]]]}
(defn drain [ch]
  (let [token (channel-receive ch)]
    (if (nil? token)
      nil
      (do
        (println (format "%q|%d|%d"
                         (:token token)
                         (:line token)
                         (:offset token)))
        (drain ch)))))
(defn main [& argv]
  (drain (c/tokenize-file (first argv))))
`
	if err := os.WriteFile(inputPath, []byte(program), 0o644); err != nil {
		t.Fatalf("WriteFile parity program: %v", err)
	}

	if err := run([]string{"build", inputPath, "-o", outputPath}); err != nil {
		t.Fatalf("build parity tokenizer binary: %v", err)
	}

	for _, fixture := range fixtures {
		fixture := fixture
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			source, err := os.ReadFile(fixture)
			if err != nil {
				t.Fatalf("ReadFile fixture: %v", err)
			}

			want := goTokenizerOutput(string(source))
			got := runFlagTokenizerOutput(t, outputPath, fixture)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("tokenizer mismatch for %s\nwant: %#v\ngot:  %#v", fixture, want, got)
			}
		})
	}
}

func goTokenizerOutput(source string) []compiler.SourceToken {
	tokens := make([]compiler.SourceToken, 0, 32)
	for tok := range compiler.TokenizeSourceToChannel(source) {
		tokens = append(tokens, tok)
	}
	return tokens
}

func runFlagTokenizerOutput(t *testing.T, binaryPath, sourcePath string) []compiler.SourceToken {
	t.Helper()

	result, err := exec.Command(binaryPath, sourcePath).CombinedOutput()
	if err != nil {
		t.Fatalf("flag tokenizer binary failed for %s: %v\n%s", sourcePath, err, result)
	}
	out := strings.TrimSuffix(string(result), "\n")
	if out == "" {
		return []compiler.SourceToken{}
	}

	lines := strings.Split(out, "\n")
	tokens := make([]compiler.SourceToken, 0, len(lines))
	for _, line := range lines {
		token, err := parseFlagTokenizerLine(line)
		if err != nil {
			t.Fatalf("parse tokenizer line %q: %v", line, err)
		}
		tokens = append(tokens, token)
	}
	return tokens
}

func parseFlagTokenizerLine(line string) (compiler.SourceToken, error) {
	var (
		tokenText string
		lineNum   int
		offset    int
	)
	n, err := fmt.Sscanf(line, "%q|%d|%d", &tokenText, &lineNum, &offset)
	if err != nil {
		return compiler.SourceToken{}, fmt.Errorf("scan token line: %w", err)
	}
	if n != 3 {
		return compiler.SourceToken{}, fmt.Errorf("expected 3 parsed fields, got %d", n)
	}
	return compiler.SourceToken{
		Token:  tokenText,
		Line:   int64(lineNum),
		Offset: int64(offset),
	}, nil
}

// Acceptance: FLAG tests for ->> hygiene with (mapcat rest) then map.
func TestAcceptanceThreadingFlagTests(t *testing.T) {
	chdirRepoRoot(t)
	testsDir, err := filepath.Abs(filepath.Join("tests"))
	if err != nil {
		t.Fatalf("Abs testsDir: %v", err)
	}
	cleanup := func() {
		_ = os.Remove(filepath.Join(testsDir, "tests.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", testsDir}); err != nil {
		t.Fatalf("flag-lang test tests: %v", err)
	}
}

// Acceptance: examples/compiler_tokenizer FLAG tests for tokenizer behavior.
func TestAcceptanceCompilerTokenizerFlagTests(t *testing.T) {
	chdirRepoRoot(t)
	exampleDir, err := filepath.Abs(filepath.Join("examples", "compiler_tokenizer"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "compiler_tokenizer.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", exampleDir}); err != nil {
		t.Fatalf("flag-lang test examples/compiler_tokenizer: %v", err)
	}
}

// Acceptance: examples/FRS FLAG tests (modular imports, ratios, CSV/JSON, prologue).
func TestAcceptanceFRSFlagTests(t *testing.T) {
	chdirRepoRoot(t)
	exampleDir, err := filepath.Abs(filepath.Join("examples", "FRS"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "FRS.go"))
		_ = os.RemoveAll(filepath.Join(exampleDir, ".flag-build"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", exampleDir}); err != nil {
		t.Fatalf("flag-lang test examples/FRS: %v", err)
	}
}

// Acceptance: lispbench work functions (FRS-shaped seq/map/ratio kernels).
func TestAcceptanceLispBenchFlagTests(t *testing.T) {
	chdirRepoRoot(t)
	workPath, err := filepath.Abs(filepath.Join("examples", "lispbench", "work.flag"))
	if err != nil {
		t.Fatalf("Abs workPath: %v", err)
	}
	cleanup := func() {
		_ = os.RemoveAll(filepath.Join(filepath.Dir(workPath), ".flag-build"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", workPath}); err != nil {
		t.Fatalf("flag-lang test examples/lispbench/work.flag: %v", err)
	}
}

// Acceptance: `flag-lang build` of FRS must typecheck (function Values are not
// wrapped in NewFunction).
func TestAcceptanceFRSBuild(t *testing.T) {
	chdirRepoRoot(t)
	exampleDir, err := filepath.Abs(filepath.Join("examples", "FRS"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	entry := filepath.Join(exampleDir, "frs.flag")
	outputPath := filepath.Join(t.TempDir(), "frs-bin")
	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "FRS.go"))
		_ = os.Remove(filepath.Join(exampleDir, "frs.go"))
		_ = os.RemoveAll(filepath.Join(exampleDir, ".flag-build"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"build", entry, "-o", outputPath}); err != nil {
		t.Fatalf("flag-lang build examples/FRS/frs.flag: %v", err)
	}
}

// Acceptance: examples/concurrency FLAG tests (sleep, go, fib) via `flag-lang test`.
func TestAcceptanceConcurrencyFlagTests(t *testing.T) {
	chdirRepoRoot(t)
	exampleDir, err := filepath.Abs(filepath.Join("examples", "concurrency"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "concurrency.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", exampleDir}); err != nil {
		t.Fatalf("flag-lang test examples/concurrency: %v", err)
	}
}

// Acceptance: build and run the concurrency demo binary.
func TestAcceptanceConcurrencyDemo(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "concurrency"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	entry := filepath.Join(exampleDir, "main.flag")
	outputPath := filepath.Join(t.TempDir(), "concurrency-bin")

	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "concurrency.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"build", entry, "-o", outputPath}); err != nil {
		t.Fatalf("build concurrency example: %v", err)
	}
	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("concurrency binary failed: %v\n%s", err, result)
	}
	out := string(result)
	for _, want := range []string{
		"main: start",
		"go: computing fib(28)...",
		"go: fib(28) = 317811",
		"go: later task done",
		"future: computing fib(20)...",
		"main: future started (not waiting yet)",
		"main: future result = 6765",
		"main: future again = 6765",
		"channel: sending 7",
		"channel: received 7",
		"select: processed 2 channels, sum = 30",
		"main: kicked off work",
		"main: end",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in output:\n%s", want, out)
		}
	}
}

// Acceptance: examples/http FLAG tests for local server routing and client calls.
func TestAcceptanceHTTPFlagTests(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "http"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "http.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", exampleDir}); err != nil {
		t.Fatalf("flag-lang test examples/http: %v", err)
	}
}

// Acceptance: build and run the HTTP demo binary.
func TestAcceptanceHTTPDemo(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "http"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	entry := filepath.Join(exampleDir, "main.flag")
	outputPath := filepath.Join(t.TempDir(), "http-bin")

	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "http.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"build", entry, "-o", outputPath}); err != nil {
		t.Fatalf("build http example: %v", err)
	}
	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("http binary failed: %v\n%s", err, result)
	}
	out := string(result)
	for _, want := range []string{
		"server: 127.0.0.1:",
		"GET / -> 200 home",
		"GET /hello/:name -> 200 hello flag from FLAG",
		"POST /echo -> 201 echo payload method=POST",
		"GET /static/*path -> 200 static css/site.css",
		"DELETE /echo -> 405 method not allowed",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in output:\n%s", want, out)
		}
	}
}

func TestRunBuildExampleModules(t *testing.T) {
	// Multi-file module graph: math -> greeter -> main (qualified, :as, :refer).
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "modules"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	entry := filepath.Join(exampleDir, "main.flag")
	outputPath := filepath.Join(t.TempDir(), "modules-bin")

	// Remove any inspection .go artifacts so this directory is never a Go package.
	cleanupModulesGo := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "modules.go"))
	}
	cleanupModulesGo()
	t.Cleanup(cleanupModulesGo)

	if err := run([]string{"build", entry, "-o", outputPath}); err != nil {
		t.Fatalf("build modules entry: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("modules binary failed: %v\n%s", err, string(result))
	}
	want := "5\nHello, world x2 = 10\nHI FLAG"
	if strings.TrimSpace(string(result)) != want {
		t.Fatalf("unexpected modules output:\n got: %q\nwant: %q", result, want)
	}
}

func TestRunBuildExampleModulesDirectory(t *testing.T) {
	// Directory build should pick up main.flag as the modular entry.
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "modules"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	outputPath := filepath.Join(t.TempDir(), "modules-dir-bin")

	cleanupModulesGo := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "modules.go"))
	}
	cleanupModulesGo()
	t.Cleanup(cleanupModulesGo)

	if err := run([]string{"build", exampleDir, "-o", outputPath}); err != nil {
		t.Fatalf("build modules directory: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("modules directory binary failed: %v\n%s", err, string(result))
	}
	want := "5\nHello, world x2 = 10\nHI FLAG"
	if strings.TrimSpace(string(result)) != want {
		t.Fatalf("unexpected modules directory output:\n got: %q\nwant: %q", result, want)
	}
}

func TestRunTestRunsAssociatedTests(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "math.flag")
	testPath := filepath.Join(dir, "math_test.flag")

	source := `(ns math.core)
(defn add1 [x] (+ x 1))
`
	tests := `(ns math.core-test)
(deftest add1-test
  (is (= (add1 2) 3)))
`
	if err := os.WriteFile(sourcePath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile source: %v", err)
	}
	if err := os.WriteFile(testPath, []byte(tests), 0o644); err != nil {
		t.Fatalf("WriteFile test: %v", err)
	}

	if err := run([]string{"test", dir}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
}

func TestRunTestRemapsTestFileErrors(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "math.flag")
	testPath := filepath.Join(dir, "math_test.flag")

	source := `(ns math.core)
(defn add1 [x] (+ x 1))
`
	tests := `(ns math.core-test)
(deftest bad-test
	  (println {:a (defer (fn [] 1))}))
`
	if err := os.WriteFile(sourcePath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile source: %v", err)
	}
	if err := os.WriteFile(testPath, []byte(tests), 0o644); err != nil {
		t.Fatalf("WriteFile test: %v", err)
	}

	err := run([]string{"test", dir})
	if err == nil {
		t.Fatal("run succeeded unexpectedly")
	}
	if !strings.Contains(err.Error(), "at 3:") {
		t.Fatalf("expected remapped line number in error, got: %v", err)
	}
}

func TestRunBuildMuseFetchesGitLibrary(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	cache := t.TempDir()
	t.Setenv("MUSE_CACHE", cache)

	libRepo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(libRepo, "libraries"), 0o755); err != nil {
		t.Fatal(err)
	}
	libSrc := `{:namespace "demo"
 :exports   [ping]}
(defn ping [] "pong")
`
	if err := os.WriteFile(filepath.Join(libRepo, "libraries", "demo.lib"), []byte(libSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"git", "init", "-q"},
		{"git", "config", "user.email", "muse@example.com"},
		{"git", "config", "user.name", "muse"},
		{"git", "add", "."},
		{"git", "commit", "-qm", "demo lib"},
	} {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = libRepo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}

	project := t.TempDir()
	musePath := filepath.Join(project, "app.muse")
	if err := os.WriteFile(musePath, []byte("{:libraries [\""+libRepo+"\"]}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mainPath := filepath.Join(project, "main.flag")
	if err := os.WriteFile(mainPath, []byte(`{:namespace "main"
 :imports   ["demo.lib"]}
(println (demo/ping))
`), 0o644); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(project, "app")
	if err := run([]string{"build", musePath, "-o", bin}); err != nil {
		t.Fatalf("build muse: %v", err)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("run bin: %v\n%s", err, out)
	}
	if strings.TrimSpace(string(out)) != "pong" {
		t.Fatalf("output: %q", out)
	}
}

func chdirRepoRoot(t *testing.T) {
	t.Helper()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("Abs repoRoot: %v", err)
	}
	prevWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(repoRoot); err != nil {
		t.Fatalf("Chdir repoRoot: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(prevWD)
	})
}
