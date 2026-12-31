package runtime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withSourceRoot(t *testing.T, cwd, muse string) {
	t.Helper()
	origCwd, origMuse := sourceCwd, findMuseRoot
	t.Cleanup(func() {
		sourceCwd, findMuseRoot = origCwd, origMuse
	})
	sourceCwd = func() (string, error) { return cwd, nil }
	findMuseRoot = func(string) string { return muse }
}

const sampleDivByZeroStack = `goroutine 1 [running]:
math/big.(*Rat).Quo(0x68bc8d102240, 0x68bc8d10ed18, 0x68bc8d10ecd8)
	/usr/local/go/src/math/big/rat.go:552 +0x180
flag-lang/runtime.divRats(...)
	/Users/davidhanley/projects/FLAG/runtime/numerics.go:521
flag-lang/runtime.longImpl.divLong(...)
	/Users/davidhanley/projects/FLAG/runtime/long.go:87 +0xac
flag-lang/runtime.Div(...)
	/Users/davidhanley/projects/FLAG/runtime/numerics.go:141
main.foo_arity_1(...)
	/Users/davidhanley/projects/FLAG/testex.flag:1
main.bar_arity_0(...)
	/Users/davidhanley/projects/FLAG/testex.flag:2
main.flag_main_arity_0(...)
	/Users/davidhanley/projects/FLAG/testex.flag:3
main.flag_main_variadic({0x0?, 0x102bdb3f4?, 0x68bc8d10eec8?})
	/Users/davidhanley/projects/FLAG/testex.flag:10 +0x58
flag-lang/runtime.Call(...)
	/Users/davidhanley/projects/FLAG/runtime/function.go:35
main.main()
	/Users/davidhanley/projects/FLAG/testex.flag:21 +0x44
`

func TestStacktraceFramesIncludeNamedDocs(t *testing.T) {
	RegisterDoc(NilValue, "foo", "does foo", "testex.flag", 1, "(defn foo [x] (/ x 0))")
	frames := StacktraceFrames(NewStacktrace(sampleDivByZeroStack))
	n := Count(frames)
	found := false
	for i := 0; i < n; i++ {
		fr := Nth(frames, NewLong(int64(i)))
		if Get(fr, NewKeyword("name")).StringValue() != "foo" {
			continue
		}
		found = true
		if Get(fr, NewKeyword("doc")).StringValue() != "does foo" {
			t.Fatalf("foo doc: %s", fr)
		}
		if Get(fr, NewKeyword("line")).Long() != 1 {
			t.Fatalf("foo line: %s", fr)
		}
	}
	if !found {
		t.Fatalf("expected foo frame, got %s", frames)
	}
}

func TestFormatFLAGStackDivByZeroDump(t *testing.T) {
	withSourceRoot(t, "/unrelated", "")
	got := FormatFLAGStack(sampleDivByZeroStack)
	want := []string{
		"foo\t/Users/davidhanley/projects/FLAG/testex.flag:1",
		"bar\t/Users/davidhanley/projects/FLAG/testex.flag:2",
		"main\t/Users/davidhanley/projects/FLAG/testex.flag:3",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestFormatFLAGStackEmptyWithoutFLAGFiles(t *testing.T) {
	raw := `goroutine 1 [running]:
runtime.Throw(...)
	/x/runtime/exception.go:43
`
	if got := FormatFLAGStack(raw); len(got) != 0 {
		t.Fatalf("expected no FLAG frames, got %v", got)
	}
}

func TestFormatFLAGStackTopLevelMainOnly(t *testing.T) {
	raw := `goroutine 1 [running]:
flag-lang/runtime.Throw(...)
	/x/runtime/exception.go:43
main.main()
	/tmp/boom.flag:1 +0x10
`
	got := FormatFLAGStack(raw)
	if len(got) != 1 || got[0] != "main\t/tmp/boom.flag:1" {
		t.Fatalf("got %v", got)
	}
}

func TestFlagFuncName(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"main.foo_arity_1(...)", "foo"},
		{"main.flag_main_arity_0(...)", "main"},
		{"main.flag_main_variadic(...)", ""},
		{"main.main()", ""},
		{"main.boom__explode_arity_0(...)", "boom/explode"},
		{"main.prologue__inc_arity_1(...)", "inc"},
		{"main.split_at_arity_2(...)", "split-at"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := flagFuncName(tt.in); got != tt.want {
			t.Errorf("flagFuncName(%q)=%q want %q", tt.in, got, tt.want)
		}
	}
}

func TestPanicMessage(t *testing.T) {
	if got := panicMessage("division by zero"); got != "division by zero" {
		t.Fatalf("string: %q", got)
	}
	if got := panicMessage(NewString("nope")); got != "nope" {
		t.Fatalf("value: %q", got)
	}
}

func TestRelFLAGPathCwd(t *testing.T) {
	withSourceRoot(t, "/proj", "")
	if got := RelFLAGPath("/proj/testex.flag"); got != "testex.flag" {
		t.Fatalf("got %q", got)
	}
	if got := RelFLAGPath("/proj/src/a.flag"); got != "src/a.flag" {
		t.Fatalf("nested %q", got)
	}
	if got := RelFLAGPath("/other/x.flag"); got != "/other/x.flag" {
		t.Fatalf("outside %q", got)
	}
	if got := RelFLAGPath("already.flag"); got != "already.flag" {
		t.Fatalf("relative %q", got)
	}
}

func TestRelFLAGPathMuseWinsOverCwd(t *testing.T) {
	withSourceRoot(t, "/proj", "/proj/examples/FRS")
	if got := RelFLAGPath("/proj/examples/FRS/frs.flag"); got != "frs.flag" {
		t.Fatalf("got %q", got)
	}
	if got := RelFLAGPath("/proj/examples/FRS/libraries/csv.lib"); got != "libraries/csv.lib" {
		t.Fatalf("lib %q", got)
	}
}

func TestFindMuseDirFromFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.muse"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(dir, "src")
	if err := os.Mkdir(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(nested, "main.flag")
	if got := findMuseDirFromFile(file); got != dir {
		t.Fatalf("got %q want %q", got, dir)
	}
}

func TestFormatFLAGStackRelativizesToCwd(t *testing.T) {
	withSourceRoot(t, "/Users/davidhanley/projects/FLAG", "")
	got := FormatFLAGStack(sampleDivByZeroStack)
	want := []string{
		"foo\ttestex.flag:1",
		"bar\ttestex.flag:2",
		"main\ttestex.flag:3",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestStacktraceToStringsPrefersFLAGFrames(t *testing.T) {
	withSourceRoot(t, "/unrelated", "")
	st := NewStacktrace(sampleDivByZeroStack)
	got := seqStrings(StacktraceToStrings(st))
	if len(got) != 3 || !strings.HasPrefix(got[0], "foo\t") {
		t.Fatalf("got %v", got)
	}
	if strings.Contains(strings.Join(got, "\n"), "math/big") {
		t.Fatal("FLAG stack still has Go frames")
	}
}

func TestStacktraceToStringsFallsBackWithoutFLAGFiles(t *testing.T) {
	raw := "runtime.Throw()\n\t/x/runtime/exception.go:43\n"
	got := strings.Join(seqStrings(StacktraceToStrings(NewStacktrace(raw))), "\n")
	if !strings.Contains(got, "exception.go") {
		t.Fatalf("fallback missing go frame:\n%s", got)
	}
}
