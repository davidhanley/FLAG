package repl

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	flagrt "flag-lang/runtime"
)

func TestRunCollectionPrinting(t *testing.T) {
	cases := []struct {
		expr string
		want string
	}{
		{expr: "(list 1 2 3)", want: "(1 2 3)"},
		{expr: "'(1 2 3)", want: "(1 2 3)"},
		{expr: "(list)", want: "()"},
		{expr: "(array 1 2 3)", want: "[1 2 3]"},
		{expr: "[1 2 3]", want: "[1 2 3]"},
		{expr: "(array)", want: "[]"},
		{expr: "(vector/vector 1 2 3)", want: "| 1 2 3 |"},
		{expr: "| 1 2 3 |", want: "| 1 2 3 |"},
		{expr: "| |", want: "| |"},
		{expr: "{:a 1}", want: "{:a 1}"},
		{expr: "#{1}", want: "#{1}"},
		{expr: "true", want: "true"},
		{expr: `"hi"`, want: "hi"},
	}

	exprs := make([]string, 0, len(cases))
	wants := make([]string, 0, len(cases))
	for _, tc := range cases {
		exprs = append(exprs, tc.expr)
		wants = append(wants, tc.want)
	}

	got := replEval(t, exprs...)
	if len(got) != len(wants) {
		t.Fatalf("expected %d printed results, got %d:\n%q", len(wants), len(got), got)
	}
	for i, want := range wants {
		if got[i] != want {
			t.Fatalf("expr %s: want %q, got %q", exprs[i], want, got[i])
		}
	}
}

func TestRunApplyMapKwargs(t *testing.T) {
	got := replEval(t,
		`(map inc [1 2 3] & :target :vector)`,
		`(apply map [inc [1 2 3] & :target :vector])`,
		`(apply map [inc [1 2 3]] & :target :vector)`,
		`(apply map inc [[1 2 3]] & :target :vector)`,
	)
	want := []string{"| 2 3 4 |", "| 2 3 4 |", "| 2 3 4 |", "| 2 3 4 |"}
	if len(got) != len(want) {
		t.Fatalf("expected %d printed results, got %d:\n%q", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("result %d: want %q, got %q", i, want[i], got[i])
		}
	}
}

func TestRunProjectBindsPublicValues(t *testing.T) {
	add := flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {
		return flagrt.NewLong(args[0].Long() + args[1].Long())
	})
	input := strings.NewReader("(add 2 3)\n(math/add 4 5)\n(secret 1 2)\n:quit\n")
	var output bytes.Buffer
	err := RunProject(input, &output, RunOptions{Bindings: []Binding{{
		FlagName: "add",
		QualName: "math/add",
		GoIdent:  "Add",
		Value:    add,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	got := output.String()
	if !strings.Contains(got, "5") || !strings.Contains(got, "9") {
		t.Fatalf("project bindings were not callable:\n%s", got)
	}
	if !strings.Contains(got, "error:") {
		t.Fatalf("private name unexpectedly resolved:\n%s", got)
	}
}

func TestRunProjectDuplicateNamesAreQualifiedOnly(t *testing.T) {
	first := flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value { return flagrt.NewLong(1) })
	second := flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value { return flagrt.NewLong(2) })
	input := strings.NewReader("(left/value)\n(right/value)\n(value)\n:quit\n")
	var output bytes.Buffer
	err := RunProject(input, &output, RunOptions{Bindings: []Binding{
		{FlagName: "value", QualName: "left/value", GoIdent: "Value", Value: first},
		{FlagName: "value", QualName: "right/value", GoIdent: "Value", Value: second},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got := output.String()
	if !strings.Contains(got, "1") || !strings.Contains(got, "2") || !strings.Contains(got, "error:") {
		t.Fatalf("qualified binding behavior:\n%s", got)
	}
}

func TestStartProjectTCPUsesSharedInterpreter(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	if err := StartProject(RunOptions{}, port); err != nil {
		t.Fatal(err)
	}

	first, err := dialProjectRepl(t, port)
	if err != nil {
		t.Fatal(err)
	}
	_ = first.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.WriteString(first, "(def shared 7)\r\n:quit\r\n"); err != nil {
		t.Fatal(err)
	}
	firstOutput, _ := io.ReadAll(first)
	_ = first.Close()
	if !strings.Contains(string(firstOutput), "7") {
		t.Fatalf("first TCP session:\n%s", firstOutput)
	}

	second, err := dialProjectRepl(t, port)
	if err != nil {
		t.Fatal(err)
	}
	_ = second.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.WriteString(second, "shared\n(+ 1 2)\n:quit\n"); err != nil {
		t.Fatal(err)
	}
	secondOutput, _ := io.ReadAll(second)
	_ = second.Close()
	got := string(secondOutput)
	if !strings.Contains(got, "7") || !strings.Contains(got, "3") {
		t.Fatalf("shared TCP session:\n%s", got)
	}
}

func dialProjectRepl(t *testing.T, port int) (net.Conn, error) {
	t.Helper()
	var last error
	for i := 0; i < 50; i++ {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 100*time.Millisecond)
		if err == nil {
			return conn, nil
		}
		last = err
		time.Sleep(10 * time.Millisecond)
	}
	return nil, last
}

func TestRunVectorPrintsPipeSyntax(t *testing.T) {
	got := replEval(t,
		"(def v (vector/vector 1 2 3))",
		"v",
		"| 1 2 3 |",
		"(nth v 1)",
		"(= [1 2 3] v)",
	)
	want := []string{"| 1 2 3 |", "| 1 2 3 |", "| 1 2 3 |", "2", "false"}
	if len(got) != len(want) {
		t.Fatalf("expected %d printed results, got %d:\n%q", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("result %d: want %q, got %q", i, want[i], got[i])
		}
	}
}

func TestRunTryCatch(t *testing.T) {
	stderr := captureStderr(t)
	got := replEval(t,
		`(try (/ 1 0) (catch Exception e :caught))`,
		`(try (throw (ex-info "boom" {:a 1})) (catch ExceptionInfo e (ex-data e)))`,
		`(ex-message (ex-info "boom" {}))`,
	)
	want := []string{":caught", "{:a 1}", "boom"}
	if len(got) != len(want) {
		t.Fatalf("expected %d printed results, got %d:\n%q", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("result %d: want %q, got %q", i, want[i], got[i])
		}
	}
	if errOut := stderr(); strings.Contains(errOut, "panic:") {
		t.Fatalf("caught try should not print panic traces, stderr:\n%s", errOut)
	}
}

func captureStderr(t *testing.T) func() string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("stderr pipe: %v", err)
	}
	old := os.Stderr
	os.Stderr = w
	t.Cleanup(func() {
		os.Stderr = old
		_ = w.Close()
		_ = r.Close()
	})
	return func() string {
		_ = w.Close()
		os.Stderr = old
		b, readErr := io.ReadAll(r)
		if readErr != nil {
			t.Fatalf("read stderr: %v", readErr)
		}
		return string(b)
	}
}

func replEval(t *testing.T, forms ...string) []string {
	t.Helper()
	input := strings.NewReader(strings.Join(append(append([]string{}, forms...), ":quit"), "\n") + "\n")
	var output bytes.Buffer
	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("expected no REPL errors, got:\n%s", got)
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

func TestRunQuotRemCompareNumericEq(t *testing.T) {
	got := replEval(t,
		"(quot 10 3)",
		"(quot -10 3)",
		"(rem -10 3)",
		"(mod -10 3)",
		"(<= 1 2 2)",
		"(>= 3 2 2)",
		"(== 1 1.0 1)",
		"(compare 1 2)",
	)
	want := []string{"3", "-3", "-1", "2", "true", "true", "true", "-1"}
	if len(got) != len(want) {
		t.Fatalf("expected %d printed results, got %d:\n%q", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("result %d: want %q, got %q", i, want[i], got[i])
		}
	}
}

func TestRunDefAssocMap(t *testing.T) {
	input := strings.NewReader("(def a {:a 1 :b 2})\n(def b (assoc a :c 3))\nb\n:quit\n")
	var output bytes.Buffer

	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("expected no REPL errors, got:\n%s", got)
	}
	if !strings.Contains(got, "{:a 1 :b 2 :c 3}") {
		t.Fatalf("expected assoc result in output, got:\n%s", got)
	}
}

func TestRunJSONFunctions(t *testing.T) {
	input := strings.NewReader("(to-json {:a 1 :b [2 3]})\n(from-json \"{\\\"a\\\":1}\")\n:quit\n")
	var output bytes.Buffer

	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("expected no REPL errors, got:\n%s", got)
	}
	if !strings.Contains(got, "\"a\":1") || !strings.Contains(got, "\"b\":[2,3]") {
		t.Fatalf("expected JSON output in REPL response, got:\n%s", got)
	}
	if !strings.Contains(got, "{:a 1}") {
		t.Fatalf("expected parsed map output in REPL response, got:\n%s", got)
	}
}

func TestRunOpenFileAndFileToStrings(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.flag")
	if err := os.WriteFile(path, []byte("line-a\nline-b\n"), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	input := strings.NewReader(fmt.Sprintf("(def f (open-file %q))\n(first (file-to-strings f))\n:quit\n", path))
	var output bytes.Buffer

	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("expected no REPL errors, got:\n%s", got)
	}
	if !strings.Contains(got, "line-a") {
		t.Fatalf("expected first file line in output, got:\n%s", got)
	}
}

func TestRunGoFunctionLookup(t *testing.T) {
	input := strings.NewReader(`(def p (go-fn "fmt.Sprintf"))
(p "dave is %d years old" 23)
(go-fn-args "fmt.Sprintf")
:quit
`)
	var output bytes.Buffer

	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("expected no REPL errors, got:\n%s", got)
	}
	if !strings.Contains(got, "dave is 23 years old") {
		t.Fatalf("expected formatted go function output, got:\n%s", got)
	}
	if !strings.Contains(got, ":params") || !strings.Contains(got, ":returns") {
		t.Fatalf("expected go function metadata in output, got:\n%s", got)
	}
}

func TestRunMultiLineForm(t *testing.T) {
	input := strings.NewReader("(defn add1 [x]\n  (+ x 1))\n(add1 2)\n:quit\n")
	var output bytes.Buffer

	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("expected no REPL errors, got:\n%s", got)
	}
	if !strings.Contains(got, "3") {
		t.Fatalf("expected multiline form result in output, got:\n%s", got)
	}
}

func TestRunDefrecord(t *testing.T) {
	input := strings.NewReader("(defrecord Food [weight calories])\n(:weight (->Food 10 200))\n:quit\n")
	var output bytes.Buffer

	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("expected no REPL errors, got:\n%s", got)
	}
	if !strings.Contains(got, "10") {
		t.Fatalf("expected record field lookup in output, got:\n%s", got)
	}
}

func TestRunRestAndKeywordArgs(t *testing.T) {
	got := replEval(t,
		`(defn rest-only [a & xs] [a xs])`,
		`(rest-only 1 2 3)`,
		`(defn mapv [a b & c & {:keys [x y z]}] (list (+ a b) c [x y z]))`,
		`(mapv 1 2 3 4 & :x 9)`,
		`(mapv 1 2)`,
	)
	want := []string{"rest-only", "[1 [2 3]]", "mapv", "(3 [3 4] [9 nil nil])", "(3 [] [nil nil nil])"}
	if len(got) != len(want) {
		t.Fatalf("expected %d results, got %d:\n%q", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("result %d: want %q, got %q", i, want[i], got[i])
		}
	}
}

func TestRunDefnDashRejected(t *testing.T) {
	input := strings.NewReader("(defn- hidden-helper [x] (+ x 1))\n:quit\n")
	var output bytes.Buffer

	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := output.String()
	if !strings.Contains(got, "defn- is not supported") {
		t.Fatalf("expected defn- rejection error, got:\n%s", got)
	}
}

func TestRunImportLibraryIntoRepl(t *testing.T) {
	input := strings.NewReader(":import [\"async.lib\" :refer [future sleep]]\n(def f (future (do (sleep 10) 42)))\n(f)\n:quit\n")
	var output bytes.Buffer

	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("expected no REPL errors, got:\n%s", got)
	}
	if !strings.Contains(got, "42") {
		t.Fatalf("expected imported async future result in output, got:\n%s", got)
	}
}

func TestRunImportQualifiedLibraryNames(t *testing.T) {
	input := strings.NewReader(":import \"async.lib\"\n(def ch (async/future :piped? true 42))\n(async/channel-receive ch)\n:quit\n")
	var output bytes.Buffer

	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("expected no REPL errors, got:\n%s", got)
	}
	if !strings.Contains(got, "42") {
		t.Fatalf("expected qualified async future result in output, got:\n%s", got)
	}
}

func TestRunLoadFileWithImports(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.flag")
	source := `{:namespace "session"
 :imports [["async.lib" :refer [future sleep]]]}

(defn answer []
  ((future (do (sleep 10) 42))))
`
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}

	input := strings.NewReader(fmt.Sprintf(":load %q\n(answer)\n:quit\n", path))
	var output bytes.Buffer

	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("expected no REPL errors, got:\n%s", got)
	}
	if !strings.Contains(got, "42") {
		t.Fatalf("expected loaded file function result in output, got:\n%s", got)
	}
}

func TestRunDoseqForAndBitOps(t *testing.T) {
	input := strings.NewReader("(def x (doseq [x [1 2 3 4]] (println x)))\nx\n:quit\n")
	var output bytes.Buffer
	if err := Run(input, &output); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	gotOut := output.String()
	if strings.Contains(gotOut, "error:") {
		t.Fatalf("expected doseq to eval in the REPL, got:\n%s", gotOut)
	}

	got := replEval(t,
		`(vec (for [n [1 2 3]] n))`,
		`(bit-and 6 3)`,
		`(bit-or 1 2)`,
		`(unsigned-bit-shift-right -1 1)`,
	)
	want := []string{"[1 2 3]", "2", "3", "9223372036854775807"}
	if len(got) != len(want) {
		t.Fatalf("expected %d printed results, got %d:\n%q", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("result %d: want %q, got %q", i, want[i], got[i])
		}
	}
}

func TestGeneratedRuntimeSymbolsCoverRuntimeExports(t *testing.T) {
	symbols := generatedRuntimeSymbols()
	required := []string{
		"MapCat", "DoAll", "BitAnd", "BitOr", "BitXor", "BitNot",
		"BitShiftLeft", "BitShiftRight", "UnsignedBitShiftRight",
		"BitTest", "BitSet", "BitClear", "BitFlip", "Value", "Println",
		"AmpersandSymbol", "IsAmpersand", "SplitRestKWArgs",
		"StripLeadingAmpersand", "CheckKWArgs", "KWGet",
	}
	for _, name := range required {
		if _, ok := symbols[name]; !ok {
			t.Errorf("generated runtime symbols missing %s; run go generate ./internal/repl", name)
		}
	}

	runtimeDir := filepath.Join("..", "..", "runtime")
	exports, err := listExportedRuntimeNames(runtimeDir)
	if err != nil {
		t.Fatalf("list runtime exports: %v", err)
	}
	if len(exports) == 0 {
		t.Fatal("expected exported runtime names")
	}
	for _, name := range exports {
		if _, ok := symbols[name]; !ok {
			t.Errorf("generated runtime symbols missing %s; run go generate ./internal/repl", name)
		}
	}
	if len(symbols) != len(exports) {
		t.Errorf("generated %d symbols, runtime exports %d; run go generate ./internal/repl", len(symbols), len(exports))
	}
}

func listExportedRuntimeNames(runtimeDir string) ([]string, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, runtimeDir, func(info os.FileInfo) bool {
		name := info.Name()
		return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
	}, 0)
	if err != nil {
		return nil, err
	}
	pkg, ok := pkgs["runtime"]
	if !ok {
		return nil, fmt.Errorf("package runtime not found in %s", runtimeDir)
	}
	seen := map[string]struct{}{}
	for _, file := range pkg.Files {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv != nil || d.Name == nil || !d.Name.IsExported() {
					continue
				}
				if d.Type != nil && d.Type.TypeParams != nil {
					continue
				}
				seen[d.Name.Name] = struct{}{}
			case *ast.GenDecl:
				if d.Tok != token.TYPE && d.Tok != token.VAR {
					continue
				}
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name != nil && s.Name.IsExported() {
							seen[s.Name.Name] = struct{}{}
						}
					case *ast.ValueSpec:
						for _, name := range s.Names {
							if name.IsExported() {
								seen[name.Name] = struct{}{}
							}
						}
					}
				}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	return out, nil
}
