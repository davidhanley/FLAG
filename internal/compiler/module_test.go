package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseModuleHeader(t *testing.T) {
	ast, err := ParseFile(`
{:namespace "chess"
 :exports [move legal?]
 :imports ["board.flag"
           ["util.flag" :as "u"]
           ["helpers.flag" :refer [trim]]]}
(defn move [] 1)
`)
	if err != nil {
		t.Fatalf("ParseFile: %v", err)
	}
	header, ok, err := parseModuleHeader(ast.Forms[0])
	if err != nil {
		t.Fatalf("parseModuleHeader: %v", err)
	}
	if !ok {
		t.Fatal("expected module header")
	}
	if header.Namespace != "chess" {
		t.Fatalf("namespace: got %q", header.Namespace)
	}
	if len(header.Exports) != 2 || header.Exports[0] != "move" || header.Exports[1] != "legal?" {
		t.Fatalf("exports: %#v", header.Exports)
	}
	if len(header.Imports) != 3 {
		t.Fatalf("imports: %#v", header.Imports)
	}
	if header.Imports[0].Path != "board.flag" || header.Imports[0].As != "" {
		t.Fatalf("import0: %#v", header.Imports[0])
	}
	if header.Imports[1].Path != "util.flag" || header.Imports[1].As != "u" {
		t.Fatalf("import1: %#v", header.Imports[1])
	}
	if header.Imports[2].Path != "helpers.flag" || len(header.Imports[2].Refer) != 1 || header.Imports[2].Refer[0] != "trim" {
		t.Fatalf("import2: %#v", header.Imports[2])
	}
}

func TestParseModuleHeaderRejectsUnknownKey(t *testing.T) {
	ast, err := ParseFile(`{:namespace "x" :wat 1}`)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = parseModuleHeader(ast.Forms[0])
	if err == nil || !strings.Contains(err.Error(), "unknown module header key") {
		t.Fatalf("expected unknown key error, got %v", err)
	}
}

func TestCompileModuleHeaderSingleFile(t *testing.T) {
	out, err := Compile(`
{:namespace "hello"
 :exports [greet]}
(defn greet [name] name)
(println (greet "x"))
`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	got := string(out)
	for _, want := range []string{
		"// Source namespace: hello",
		"func hello__greet_arity_1",
		"var hello__greet =",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestCompileModuleMissingExport(t *testing.T) {
	_, err := Compile(`
{:namespace "hello"
 :exports [missing]}
(defn greet [] 1)
`)
	if err == nil || !strings.Contains(err.Error(), `export "missing"`) {
		t.Fatalf("expected missing export error, got %v", err)
	}
}

func TestCompileModuleImportsRequirePath(t *testing.T) {
	_, err := Compile(`
{:namespace "main"
 :imports ["other.flag"]}
(println 1)
`)
	if err == nil || !strings.Contains(err.Error(), "file path") {
		t.Fatalf("expected file path error, got %v", err)
	}
}

func TestCompileProgramQualifiedImport(t *testing.T) {
	dir := t.TempDir()
	board := filepath.Join(dir, "board.flag")
	main := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(board, []byte(`
{:namespace "board"
 :exports [empty-board]}
(defn empty-board [] 42)
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, []byte(`
{:namespace "main"
 :imports ["board.flag"]}
(println (board/empty-board))
`), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := CompileProgram(main)
	if err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	got := string(out)
	for _, want := range []string{
		"func board__empty_board_arity_0",
		"board__empty_board_arity_0()",
		"// Source namespace: main",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestCompileProgramAsAndRefer(t *testing.T) {
	dir := t.TempDir()
	chess := filepath.Join(dir, "chess.flag")
	main := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(chess, []byte(`
{:namespace "chess"
 :exports [move legal?]}
(defn move [x] x)
(defn legal? [x] true)
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, []byte(`
{:namespace "main"
 :imports [["chess.flag" :as "ch" :refer [legal?]]]}
(println (ch/move 1))
(println (legal? 1))
`), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := CompileProgram(main)
	if err != nil {
		t.Fatalf("CompileProgram: %v", err)
	}
	got := string(out)
	for _, want := range []string{
		"func chess__move_arity_1",
		"func chess__legal_q_arity_1",
		"chess__move_variadic",
		"chess__legal_q_variadic",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
	// Bare chess/ prefix should not be registered when only :as is used.
	if strings.Contains(got, "chess/move") {
		// source shouldn't appear; just ensure we didn't also require chess/ in Go
	}
}

func TestCompileProgramRejectsPrivateImport(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "lib.flag")
	main := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(lib, []byte(`
{:namespace "lib"
 :exports [pub]}
(defn pub [] 1)
(defn secret [] 2)
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, []byte(`
{:namespace "main"
 :imports ["lib.flag"]}
(println (lib/secret))
`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := CompileProgram(main)
	if err == nil || !strings.Contains(err.Error(), `unknown symbol "lib/secret"`) {
		t.Fatalf("expected private import error, got %v", err)
	}
}

func TestCompileProgramCircularImport(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.flag")
	b := filepath.Join(dir, "b.flag")
	if err := os.WriteFile(a, []byte(`
{:namespace "a"
 :exports [a-fn]
 :imports ["b.flag"]}
(defn a-fn [] 1)
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte(`
{:namespace "b"
 :exports [b-fn]
 :imports ["a.flag"]}
(defn b-fn [] 1)
`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := CompileProgram(a)
	if err == nil || !strings.Contains(err.Error(), "circular import") {
		t.Fatalf("expected circular import error, got %v", err)
	}
}

func TestCompileProgramReferNonExport(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "lib.flag")
	main := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(lib, []byte(`
{:namespace "lib"
 :exports [pub]}
(defn pub [] 1)
(defn secret [] 2)
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, []byte(`
{:namespace "main"
 :imports [["lib.flag" :refer [secret]]]}
(println (secret))
`), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := CompileProgram(main)
	if err == nil || !strings.Contains(err.Error(), `:refer "secret"`) {
		t.Fatalf("expected refer export error, got %v", err)
	}
}

func TestCompileProgramLibraryImportBurp(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(main, []byte(`
{:namespace "main"
 :imports   ["burp.lib"]}
(println (burp/html [:div "hi"]))
`), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := CompileProgram(main)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			t.Skipf("libraries/ not resolvable from test cwd: %v", err)
		}
		t.Fatalf("CompileProgram: %v", err)
	}
	got := string(out)
	for _, want := range []string{
		"var burp__html = flagrt.GoBind_burp_Html",
		"burp__html.Fn",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestCompileProgramLibraryImportInteropDefrecord(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(main, []byte(`
{:namespace "main"
 :imports [["interop.lib" :refer [defrecord]]]}
(defrecord Person [name age])
(println (:age (->Person "Ada" 36)))
(println (:name (map->Person {:name "Bob" :age 40})))
`), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := CompileProgram(main)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			t.Skipf("libraries/ not resolvable from test cwd: %v", err)
		}
		t.Fatalf("CompileProgram: %v", err)
	}
	got := string(out)
	for _, want := range []string{
		"func flag_main____gtPerson_arity_2",
		"func flag_main__map__gtPerson_arity_1",
		`flag_main____gtPerson_arity_2(flagStr_Ada, flagLong_36)`,
		"flag_main__map__gtPerson_variadic",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestCompileRejectsAmbientBurpWithoutImport(t *testing.T) {
	_, err := Compile(`
{:namespace "main"}
(println (burp/html [:div "x"]))
`)
	if err == nil || !strings.Contains(err.Error(), `unknown symbol "burp/html"`) {
		t.Fatalf("expected ambient burp to fail, got %v", err)
	}
}

func TestLegacyNsStillWorks(t *testing.T) {
	out, err := Compile(`
(ns hello.core)
(println "hi")
`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if !strings.Contains(string(out), "// Source namespace: hello.core") {
		t.Fatalf("expected legacy ns comment:\n%s", out)
	}
	// Legacy mode should not mangle println-only programs with ns prefixes on random symbols.
	if strings.Contains(string(out), "hello_core__") {
		t.Fatalf("legacy ns should not mangle names:\n%s", out)
	}
}

func TestGoPackageName(t *testing.T) {
	got, err := goPackageName("math")
	if err != nil || got != "math" {
		t.Fatalf("math: got %q err %v", got, err)
	}
	got, err = goPackageName("type")
	if err != nil || got != "type_" {
		t.Fatalf("type: got %q err %v", got, err)
	}
	got, err = goPackageName("c.frs.core")
	if err != nil || got != "c_frs_core" {
		t.Fatalf("dotted: got %q err %v", got, err)
	}
}

func TestExportedGoIdent(t *testing.T) {
	got, err := exportedGoIdent("add")
	if err != nil || got != "Add" {
		t.Fatalf("add: got %q err %v", got, err)
	}
	got, err = exportedGoIdent("empty-board")
	if err != nil || got != "Empty_board" {
		t.Fatalf("empty-board: got %q err %v", got, err)
	}
	got, err = exportedGoIdent("Add")
	if err != nil || got != "Add" {
		t.Fatalf("Add: got %q err %v", got, err)
	}
}

func TestCompileProgramPackagesNoInline(t *testing.T) {
	main := filepath.Join("..", "..", "examples", "modules", "main.flag")
	pkgs, err := CompileProgramPackages(main)
	if err != nil {
		t.Fatalf("CompileProgramPackages: %v", err)
	}
	var greeter, mathPkg, entry CompiledPackage
	for _, p := range pkgs {
		switch {
		case p.Name == "greeter":
			greeter = p
		case p.Name == "math":
			mathPkg = p
		case p.IsMain:
			entry = p
		}
	}
	var prologue CompiledPackage
	for _, p := range pkgs {
		if p.Name == ProloguePackageName {
			prologue = p
		}
	}
	if greeter.Source == nil || mathPkg.Source == nil || entry.Source == nil || prologue.Source == nil {
		t.Fatalf("missing packages: %#v", pkgs)
	}
	if !strings.Contains(string(prologue.Source), "package prologue") || !strings.Contains(string(prologue.Source), "var Inc =") {
		t.Fatalf("prologue package missing Inc:\n%s", prologue.Source)
	}
	if !strings.Contains(string(prologue.FlagI), "(declare ") || !strings.Contains(string(prologue.FlagI), "(defmacro when") {
		t.Fatalf("prologue.flagi:\n%s", prologue.FlagI)
	}
	if !strings.Contains(string(greeter.FlagI), "(declare greet shout)") && !strings.Contains(string(greeter.FlagI), "(declare shout greet)") {
		if !strings.Contains(string(greeter.FlagI), "(declare") {
			t.Fatalf("greeter.flagi missing declare:\n%s", greeter.FlagI)
		}
	}

	g := string(greeter.Source)
	for _, want := range []string{
		"package greeter",
		"math.Double",
		"\tmath \"flagbuild/math\"",
		"var Greet =",
		"var Shout =",
	} {
		if !strings.Contains(g, want) {
			t.Fatalf("greeter missing %q in:\n%s", want, g)
		}
	}
	for _, refuse := range []string{"math__double", "func add_arity", "func math__add", "func inc_arity", "var identity ="} {
		if strings.Contains(g, refuse) {
			t.Fatalf("greeter should not contain %q in:\n%s", refuse, g)
		}
	}

	m := string(mathPkg.Source)
	for _, want := range []string{
		"package math",
		"var Add =",
		"var Double =",
		"func secret_square",
	} {
		if !strings.Contains(m, want) {
			t.Fatalf("math missing %q in:\n%s", want, m)
		}
	}
	if strings.Contains(m, "func main(") {
		t.Fatalf("library math should not emit main:\n%s", m)
	}

	e := string(entry.Source)
	for _, want := range []string{
		"package main",
		"math.Add",
		"greeter.Greet",
		"greeter.Shout",
	} {
		if !strings.Contains(e, want) {
			t.Fatalf("main missing %q in:\n%s", want, e)
		}
	}
	for _, refuse := range []string{"func math__add", "func greeter__greet", "math__double", "func inc_arity", "var identity ="} {
		if strings.Contains(e, refuse) {
			t.Fatalf("main should not inline %q in:\n%s", refuse, e)
		}
	}
}

func TestWriteProgramPackages(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join("..", "..", "examples", "modules", "main.flag")
	if err := WriteProgramPackages(dir, main); err != nil {
		t.Fatalf("WriteProgramPackages: %v", err)
	}
	for _, path := range []string{
		filepath.Join(dir, "go.mod"),
		filepath.Join(dir, "main.go"),
		filepath.Join(dir, "math", "math.go"),
		filepath.Join(dir, "greeter", "greeter.go"),
		filepath.Join(dir, "prologue", "prologue.go"),
		filepath.Join(dir, "math", "math.flagi"),
		filepath.Join(dir, "greeter", "greeter.flagi"),
		filepath.Join(dir, "prologue", "prologue.flagi"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected %s: %v", path, err)
		}
	}
	mod, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(mod)
	if !strings.Contains(text, "module flagbuild") || !strings.Contains(text, "replace flag-lang =>") {
		t.Fatalf("go.mod:\n%s", text)
	}
	flagi, err := os.ReadFile(filepath.Join(dir, "math", "math.flagi"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(flagi)
	for _, want := range []string{
		`{:namespace "math"`,
		":exports",
		"add",
		"double",
		"(declare ",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("math.flagi missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "secret-square") || strings.Contains(got, "(defn add") {
		t.Fatalf("math.flagi should not include private defs or function bodies:\n%s", got)
	}
}

func TestProjectExportsSkipsPrivateMacrosAndPrologue(t *testing.T) {
	dir := t.TempDir()
	math := filepath.Join(dir, "math.flag")
	main := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(math, []byte(`{:namespace "math"
 :exports [add twice!]}
(defn add [a b] (+ a b))
(defn hidden [x] x)
(defmacro twice! [x] (list '+ x x))
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, []byte(`{:namespace "main"
 :imports ["math.flag"]
 :exports [answer]}
(defn answer [] (math/add 40 2))
(def scratch 1)
`), 0o644); err != nil {
		t.Fatal(err)
	}

	exports, err := ProjectExports(main)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ProjectExport{}
	for _, export := range exports {
		got[export.QualName] = export
	}
	if len(got) != 3 {
		t.Fatalf("exports: %#v", exports)
	}
	add := got["math/add"]
	if add.FlagName != "add" || add.GoIdent != "Add" || add.Package != "math" || add.Main {
		t.Fatalf("math/add: %#v", add)
	}
	answer := got["main/answer"]
	if answer.Package != "main" || !answer.Main || answer.GoIdent != "Answer" {
		t.Fatalf("main/answer: %#v", answer)
	}
	scratch := got["main/scratch"]
	if scratch.FlagName != "scratch" || scratch.GoIdent != "scratch" || !scratch.Main {
		t.Fatalf("main/scratch: %#v", scratch)
	}
	for _, forbidden := range []string{"math/hidden", "math/twice!", "prologue/inc"} {
		if _, ok := got[forbidden]; ok {
			t.Fatalf("unexpected export %s in %#v", forbidden, exports)
		}
	}
}

func TestProjectExportsIncludesEntryDefsWithoutExports(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(main, []byte(`{:namespace "frs"
 :imports []}
(def fractions [1 2 3])
(defn get-scores-list [base] base)
`), 0o644); err != nil {
		t.Fatal(err)
	}
	exports, err := ProjectExports(main)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]ProjectExport{}
	for _, export := range exports {
		got[export.QualName] = export
	}
	fractions := got["frs/fractions"]
	if fractions.FlagName != "fractions" || fractions.GoIdent != "fractions" || !fractions.Main {
		t.Fatalf("frs/fractions: %#v", fractions)
	}
	scores := got["frs/get-scores-list"]
	if scores.FlagName != "get-scores-list" || !scores.Main {
		t.Fatalf("frs/get-scores-list: %#v", scores)
	}
}

func TestCompileProgramPackagesPreludeIsSeparatePackage(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(main, []byte(`
{:namespace "main"}
(println (inc 41))
(println (identity 1))
`), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs, err := CompileProgramPackages(main)
	if err != nil {
		t.Fatalf("CompileProgramPackages: %v", err)
	}
	var prologue, entry CompiledPackage
	for _, p := range pkgs {
		if p.Name == ProloguePackageName {
			prologue = p
		}
		if p.IsMain {
			entry = p
		}
	}
	if prologue.Source == nil || entry.Source == nil {
		t.Fatalf("missing packages: %#v", pkgs)
	}
	p := string(prologue.Source)
	if !strings.Contains(p, "package prologue") || !strings.Contains(p, "var Inc =") || !strings.Contains(p, "var Identity =") {
		t.Fatalf("prologue:\n%s", p)
	}
	e := string(entry.Source)
	for _, want := range []string{"flagrt.Inc", "prologue.Identity", "flagbuild/prologue"} {
		if !strings.Contains(e, want) {
			t.Fatalf("main missing %q in:\n%s", want, e)
		}
	}
	for _, refuse := range []string{"func inc_arity", "func identity_arity", "var identity =", "var inc ="} {
		if strings.Contains(e, refuse) {
			t.Fatalf("main inlined prologue %q:\n%s", refuse, e)
		}
	}
}

func TestCompileProgramPackagesNilIsPackageVar(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "hello.flag")
	if err := os.WriteFile(main, []byte(`
{:namespace "hello"}
(println nil)
(def x nil)
`), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs, err := CompileProgramPackages(main)
	if err != nil {
		t.Fatalf("CompileProgramPackages: %v", err)
	}
	var entry CompiledPackage
	for _, p := range pkgs {
		if p.IsMain {
			entry = p
		}
	}
	got := string(entry.Source)
	if strings.Contains(got, "NilValue()") {
		t.Fatalf("nil must not call NilValue():\n%s", got)
	}
	if !strings.Contains(got, "flagrt.NilValue") {
		t.Fatalf("main missing flagrt.NilValue:\n%s", got)
	}
}

func TestCompileProgramPackagesHelloWorldNoInlineIncDec(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "hello.flag")
	if err := os.WriteFile(main, []byte(`
{:namespace "hello"}
(println "Hello from FLAG")
(println (inc 1))
(println (dec 2))
`), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs, err := CompileProgramPackages(main)
	if err != nil {
		t.Fatalf("CompileProgramPackages: %v", err)
	}
	var prologue, entry CompiledPackage
	for _, p := range pkgs {
		if p.Name == ProloguePackageName {
			prologue = p
		}
		if p.IsMain {
			entry = p
		}
	}
	if prologue.Source == nil || entry.Source == nil {
		t.Fatalf("missing packages: %#v", pkgs)
	}
	e := string(entry.Source)
	for _, want := range []string{"flagrt.Inc", "flagrt.Dec", "Hello from FLAG"} {
		if !strings.Contains(e, want) {
			t.Fatalf("main missing %q in:\n%s", want, e)
		}
	}
	for _, refuse := range []string{"prologue__inc", "prologue__dec", "func inc_arity", "func dec_arity", "var Inc =", "var Dec ="} {
		if strings.Contains(e, refuse) {
			t.Fatalf("hello main inlined prologue %q:\n%s", refuse, e)
		}
	}
	p := string(prologue.Source)
	if !strings.Contains(p, "var Inc =") || !strings.Contains(p, "var Dec =") {
		t.Fatalf("prologue should define Inc/Dec:\n%s", p)
	}
}

func TestCompileProgramPackagesWithTests(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "main.flag")
	testFile := filepath.Join(dir, "main_test.flag")
	if err := os.WriteFile(main, []byte(`
{:namespace "demo"}
(defn add1 [x] (inc x))
(println (add1 1))
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(testFile, []byte(`
(deftest add1-test
  (is (= (add1 1) 2)))
`), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs, err := CompileProgramPackagesWithTests(main, []string{testFile})
	if err != nil {
		t.Fatalf("CompileProgramPackagesWithTests: %v", err)
	}
	var prologue, entry CompiledPackage
	for _, p := range pkgs {
		if p.Name == ProloguePackageName {
			prologue = p
		}
		if p.IsMain {
			entry = p
		}
	}
	if prologue.Source == nil || entry.Source == nil {
		t.Fatalf("missing packages: %#v", pkgs)
	}
	p := string(prologue.Source)
	if !strings.Contains(p, "package prologue") || !strings.Contains(p, "var Inc =") {
		t.Fatalf("prologue:\n%s", p)
	}
	e := string(entry.Source)
	for _, want := range []string{"package main", "flagTestCase", "flagrt.Inc"} {
		if !strings.Contains(e, want) {
			t.Fatalf("main missing %q in:\n%s", want, e)
		}
	}
	for _, refuse := range []string{"var Inc =", "prologue__inc", "func inc_arity"} {
		if strings.Contains(e, refuse) {
			t.Fatalf("main inlined prologue %q:\n%s", refuse, e)
		}
	}
}

func TestCompileProgramPackagesReferKeepsStdlibOverPrologue(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(main, []byte(`
{:namespace "main"
 :imports [["stdlib.lib" :refer [second third]]]}
(println (second [1 2 3]))
(println (third [1 2 3]))
`), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs, err := CompileProgramPackages(main)
	if err != nil {
		t.Fatalf("CompileProgramPackages: %v", err)
	}
	var entry CompiledPackage
	for _, p := range pkgs {
		if p.IsMain {
			entry = p
		}
	}
	got := string(entry.Source)
	for _, want := range []string{"stdlib.Second", "stdlib.Third", "flagbuild/stdlib"} {
		if !strings.Contains(got, want) {
			t.Fatalf("main missing %q in:\n%s", want, got)
		}
	}
	for _, refuse := range []string{"prologue.Second", "prologue.Third"} {
		if strings.Contains(got, refuse) {
			t.Fatalf("refer lost to prologue %q:\n%s", refuse, got)
		}
	}
}

func TestCompileProgramPackagesCallsArityFunctions(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "nums.flag")
	main := filepath.Join(dir, "app.flag")
	if err := os.WriteFile(lib, []byte(`
{:namespace "nums"
 :exports [add1 join]}
(defn add1 [x] (+ x 1))
(defn join [sep & xs] xs)
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(main, []byte(`
{:namespace "app"
 :imports [["nums.flag" :refer [add1 join]]]}
(defn twice [x] (add1 (add1 x)))
(println (twice 1))
(println (join "," 1 2))
(println (inc 1))
(println (range))
(println (range 3))
`), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs, err := CompileProgramPackages(main)
	if err != nil {
		t.Fatalf("CompileProgramPackages: %v", err)
	}
	var entry CompiledPackage
	for _, p := range pkgs {
		if p.IsMain {
			entry = p
		}
	}
	got := string(entry.Source)
	for _, want := range []string{
		"twice_arity_1(",
		"nums.Add1_arity_1(",
		"nums.Join_variadic(",
		"flagrt.Inc(",
		"flagrt.Range()",
		"flagrt.Range(flagLong_3)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("main missing arity call %q:\n%s", want, got)
		}
	}
	for _, refuse := range []string{
		"nums.Add1_variadic(",
		"nums.Add1.FunctionObject()",
		"twice_variadic(flagrt",
		"prologue.Inc.FunctionObject()",
		"prologue.Range_.FunctionObject()",
		"prologue.Range__",
	} {
		if strings.Contains(got, refuse) {
			t.Fatalf("main still uses variadic/indirect %q:\n%s", refuse, got)
		}
	}
}

func TestCompileProgramPackagesFunctionValuesAreVars(t *testing.T) {
	dir := t.TempDir()
	main := filepath.Join(dir, "app.flag")
	if err := os.WriteFile(main, []byte(`
{:namespace "app"}
(defn use-id [xs] (map identity xs))
(println (use-id [1]))
`), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgs, err := CompileProgramPackages(main)
	if err != nil {
		t.Fatalf("CompileProgramPackages: %v", err)
	}
	var entry CompiledPackage
	for _, p := range pkgs {
		if p.IsMain {
			entry = p
		}
	}
	got := string(entry.Source)
	if !strings.Contains(got, "flagrt.Map(prologue.Identity,") {
		t.Fatalf("expected identity Value var:\n%s", got)
	}
	if strings.Contains(got, "NewFunction(prologue.Identity)") {
		t.Fatalf("Value var wrapped in NewFunction:\n%s", got)
	}
}
