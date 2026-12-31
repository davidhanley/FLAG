package runtime

import (
	"strings"
	"testing"
)

func TestDocLookupTablesDoNotTouchFunctionObject(t *testing.T) {
	fn := NewFunction(func(args ...Value) Value { return args[0] })
	if fn.FunctionObject().Fn == nil {
		t.Fatal("expected Fn")
	}
	if DocOf(fn, "") != NilValue {
		t.Fatal("undocumented fn should have no doc")
	}
}

func TestRegisterDocByFunctionPointer(t *testing.T) {
	impl := func(args ...Value) Value { return args[0] }
	f := NewFunction(impl)
	RegisterDoc(f, "doc-test-fn", "a documented lambda", "doc_test.go", 11, `(fn "a documented lambda" [x] x)`)
	if got := DocOf(f, ""); got.StringValue() != "a documented lambda" {
		t.Fatalf("doc of value: %s", got)
	}
	other := NewFunction(impl)
	if got := DocOf(other, ""); got.StringValue() != "a documented lambda" {
		t.Fatalf("same pointer should share docs: %s", got)
	}
	if got := SourceOf(f, ""); got.StringValue() != `(fn "a documented lambda" [x] x)` {
		t.Fatalf("source: %s", got)
	}
	info := DocInfoOf(f, "")
	if Get(info, NewKeyword("name")).StringValue() != "doc-test-fn" {
		t.Fatalf("name: %s", info)
	}
	if Get(info, NewKeyword("line")).Long() != 11 {
		t.Fatalf("line: %s", info)
	}
}

func TestDocNamedRegistryForValues(t *testing.T) {
	RegisterDoc(NewLong(42), "doc-test-answer", "the answer", "doc_test.go", 3, `(def doc-test-answer "the answer" 42)`)
	if got := DocOf(NewLong(42), "doc-test-answer"); got.StringValue() != "the answer" {
		t.Fatalf("named doc: %s", got)
	}
	if got := DocOf(NewSymbol("doc-test-answer"), ""); got.StringValue() != "the answer" {
		t.Fatalf("symbol doc: %s", got)
	}
	if DocOf(NewLong(42), "") != NilValue {
		t.Fatal("bare 42 should not have docs")
	}
}

func TestAproposMatchesNameAndDoc(t *testing.T) {
	RegisterDoc(NilValue, "doc-test-unique-xyz", "blurguish helper", "", 0, "")
	found := false
	names := Apropos(NewString("unique-xyz"))
	n := Count(names)
	for i := 0; i < n; i++ {
		if Nth(names, NewLong(int64(i))).String() == "doc-test-unique-xyz" {
			found = true
		}
	}
	if !found {
		t.Fatalf("apropos name: %s", names)
	}
	found = false
	names = Apropos(NewString("blurguish"))
	n = Count(names)
	for i := 0; i < n; i++ {
		if Nth(names, NewLong(int64(i))).String() == "doc-test-unique-xyz" {
			found = true
		}
	}
	if !found {
		t.Fatalf("apropos docstring: %s", names)
	}
}

func TestBuiltinDocTable(t *testing.T) {
	if got := DocOf(NewFunction(FnPlus), ""); got.StringValue() == "" {
		t.Fatal("expected + docs via function pointer")
	}
	if got := DocOf(NilValue, "if"); got.StringValue() == "" {
		t.Fatal("expected special-form docs")
	}
	if got := DocOf(NilValue, "doc"); got.StringValue() == "" {
		t.Fatal("expected doc's own docstring")
	}
}

func TestDocBuiltinsArity(t *testing.T) {
	mustPanic(t, "doc expects", func() { FnDoc() })
	mustPanic(t, "source expects", func() { FnSource() })
	mustPanic(t, "apropos expects", func() { FnApropos() })
	mustPanic(t, "doc-info expects", func() { FnDocInfo() })
	mustPanic(t, "stacktrace-frames expects", func() { FnStacktraceFrames() })
}

func TestNewFunctionWithRegisters(t *testing.T) {
	f := NewFunctionWith(func(args ...Value) Value { return NilValue }, "doc-test-with", "via with", "", 0, "(fn [])")
	if DocOf(f, "").StringValue() != "via with" {
		t.Fatal(DocOf(f, ""))
	}
}

func mustPanic(t *testing.T, substr string, fn func()) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic containing %q", substr)
		}
		msg := panicMessage(r)
		if !strings.Contains(msg, substr) {
			t.Fatalf("panic %q does not contain %q", msg, substr)
		}
	}()
	fn()
}
