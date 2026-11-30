package runtime

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPanicValue(t *testing.T) {
	if got := PanicValue(nil); !IsNil(got) {
		t.Fatalf("nil panic: %v", got.String())
	}
	v := NewString("nope")
	if got := PanicValue(v); !Eq(got, v) {
		t.Fatalf("Value panic: %v", got.String())
	}
	if got := PanicValue("quot by zero"); !isType[*stringImpl](got) || got.StringValue() != "quot by zero" {
		t.Fatalf("string panic: %v", got.String())
	}
}

func TestExInfoMessageDataCause(t *testing.T) {
	info := NewMap(exMessageKey, NewString("boom"), exDataKey, NewMap(NewKeyword("a"), NewLong(1)))
	if !IsExInfo(info) {
		t.Fatal("expected ExceptionInfo")
	}
	if got := ExMessage(info); !isType[*stringImpl](got) || got.StringValue() != "boom" {
		t.Fatalf("ex-message: %v", got.String())
	}
	if got := ExData(info); !Eq(got, NewMap(NewKeyword("a"), NewLong(1))) {
		t.Fatalf("ex-data: %v", got.String())
	}
	if got := ExCause(info); !IsNil(got) {
		t.Fatalf("ex-cause empty: %v", got.String())
	}
	if !CatchMatches("ExceptionInfo", info) || !CatchMatches("Exception", info) {
		t.Fatal("ExceptionInfo should match ExceptionInfo and Exception")
	}
	if CatchMatches("ExceptionInfo", NewString("x")) {
		t.Fatal("string should not match ExceptionInfo")
	}
	if !CatchMatches(":default", NewString("x")) {
		t.Fatal(":default should match any value")
	}
	if got := ExMessage(NewString("nope")); !isType[*stringImpl](got) || got.StringValue() != "nope" {
		t.Fatalf("string ex-message: %v", got.String())
	}
	if got := ExMessage(NilValue); !IsNil(got) {
		t.Fatalf("nil ex-message: %v", got.String())
	}
	if got := ExData(NewString("x")); !IsNil(got) {
		t.Fatalf("string ex-data: %v", got.String())
	}
}

func catchThrown(t *testing.T, v Value) Value {
	t.Helper()
	var got Value
	func() {
		defer func() { got = PanicValue(recover()) }()
		Throw(v)
	}()
	return got
}

func seqStrings(v Value) []string {
	items := DoAll(v)
	n := Count(items)
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = Nth(items, NewLong(int64(i))).StringValue()
	}
	return out
}

func TestThrowKeepsValueIdentity(t *testing.T) {
	msg := NewString("nope")
	got := catchThrown(t, msg)
	if !Eq(got, NewString("nope")) {
		t.Fatalf("thrown string identity: %v", got.String())
	}
	if got.StringValue() != "nope" {
		t.Fatalf("string value: %q", got.StringValue())
	}
}

func TestExStacktraceFromThrow(t *testing.T) {
	got := catchThrown(t, NewString("probe"))
	st := ExStacktrace(got)
	if TypeOf(st).String() != ":stacktrace" {
		t.Fatalf("type-of stacktrace: %s", TypeOf(st).String())
	}
	lines := StacktraceToStrings(st)
	joined := strings.Join(seqStrings(lines), "\n")
	if !strings.Contains(joined, "exception_test.go") {
		t.Fatalf("stack missing exception_test.go:\n%s", joined)
	}
	if strings.Contains(joined, "runtime/debug.Stack(") {
		t.Fatalf("stack should omit debug.Stack internals:\n%s", joined)
	}
}

func TestPrintStackTraceMatchesStacktraceToStrings(t *testing.T) {
	got := catchThrown(t, NewString("probe"))
	st := ExStacktrace(got)
	want := StacktraceToStrings(st)
	dir := t.TempDir()
	path := filepath.Join(dir, "stack.txt")
	w := OpenWriter(path)
	if !IsNil(PrintStackTrace(got, w)) {
		t.Fatal("print-stack-trace should return nil")
	}
	CloseFile(w)
	printed := DoAll(FileToStringsPath(path))
	if !Eq(want, printed) {
		t.Fatalf("file print != stacktrace-to-strings\nwant %q\ngot %q", seqStrings(want), seqStrings(printed))
	}

	ch := MakeChannel(NewLong(256))
	PrintStackTrace(got, ch)
	ChannelClose(ch)
	var fromCh []Value
	for {
		v := ChannelReceive(ch)
		if IsNil(v) {
			break
		}
		fromCh = append(fromCh, v)
	}
	if !Eq(want, NewArray(fromCh...)) {
		t.Fatalf("channel print != stacktrace-to-strings\nwant %q\ngot %q", seqStrings(want), seqStrings(NewArray(fromCh...)))
	}
}

func TestPrintStackTraceRejectsBadDest(t *testing.T) {
	got := catchThrown(t, NewString("probe"))
	assertPanics(t, func() { PrintStackTrace(got, NewString("/tmp/nope")) })
	assertPanics(t, func() { StacktraceToStrings(NewLong(1)) })
}

func TestExStacktraceNilWithoutCapture(t *testing.T) {
	if !IsNil(ExStacktrace(NewLong(1))) {
		t.Fatal("long has no stacktrace")
	}
	if Count(StacktraceToStrings(NilValue)) != 0 {
		t.Fatal("nil stacktrace-to-strings should be empty")
	}
}

func TestPanicValueStringHasStack(t *testing.T) {
	var got Value
	func() {
		defer func() { got = PanicValue(recover()) }()
		panic("quot by zero")
	}()
	st := ExStacktrace(got)
	if IsNil(st) {
		t.Fatal("expected stack on recovered Go panic string")
	}
	joined := strings.Join(seqStrings(StacktraceToStrings(st)), "\n")
	if !strings.Contains(joined, "exception_test.go") {
		t.Fatalf("recover stack missing test file:\n%s", joined)
	}
}
