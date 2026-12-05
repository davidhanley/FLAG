package runtime

import (
	"io"
	"os"
	"strings"
	"testing"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	fn()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	os.Stdout = old
	out, err := io.ReadAll(r)
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestPrintEmpty(t *testing.T) {
	got := captureStdout(t, func() {
		if Print() != NilValue {
			t.Fatal("print of no args should return nil")
		}
	})
	if got != "" {
		t.Fatalf("empty print wrote %q", got)
	}
}

func TestPrintSpacesNoNewline(t *testing.T) {
	got := captureStdout(t, func() {
		if Print(NewLong(1), NewLong(2), NewLong(3)) != NilValue {
			t.Fatal("print should return nil")
		}
	})
	if got != "1 2 3" {
		t.Fatalf("got %q", got)
	}
}

func TestPrintUnquotedStringsAndNil(t *testing.T) {
	got := captureStdout(t, func() {
		Print(NewString("hi"), NilValue, NewString("there"))
	})
	if got != "hi nil there" {
		t.Fatalf("got %q", got)
	}
}

func TestPrintBoolKeywordEmptyString(t *testing.T) {
	got := captureStdout(t, func() {
		Print(NewString(""), TrueValue, FalseValue, NewKeyword("k"))
	})
	if got != " true false :k" {
		t.Fatalf("got %q", got)
	}
}

func TestPrintCollections(t *testing.T) {
	got := captureStdout(t, func() {
		Print(NewArray(NewLong(1), NewLong(2)), NewList(NewLong(3)))
	})
	if got != "[1 2] (3)" {
		t.Fatalf("got %q", got)
	}
}

func TestCollectionStringNestedNil(t *testing.T) {
	cases := []struct {
		got  string
		want string
	}{
		{NewArray(NilValue).String(), "[nil]"},
		{NewArray(NewLong(1), NilValue, NilValue).String(), "[1 nil nil]"},
		{NewList(NilValue).String(), "(nil)"},
		{NewList(NewLong(1), NilValue).String(), "(1 nil)"},
		{NewList(NewLong(3), NewArray(), NewArray(NilValue, NilValue)).String(), "(3 [] [nil nil])"},
		{NewVector(NilValue).String(), "| nil |"},
		{NewVector(NewLong(1), NilValue).String(), "| 1 nil |"},
		{NewMap(NewKeyword("a"), NilValue).String(), "{:a nil}"},
		{NewMap(NilValue, NewLong(1)).String(), "{nil 1}"},
		{NewMap(NewKeyword("a"), NewArray(NilValue)).String(), "{:a [nil]}"},
		{NewSet(NilValue).String(), "#{nil}"},
		{NewSet(NewLong(1), NilValue).String(), "#{nil 1}"},
		{NewList(NewArray(NilValue), NewVector(NilValue), NewSet(NilValue)).String(), "([nil] | nil | #{nil})"},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("got %q want %q", tc.got, tc.want)
		}
	}
	if NilValue.String() != "" {
		t.Fatalf("bare nil String should stay empty, got %q", NilValue.String())
	}

	hamt := nKeywordMap(8)
	hamt = Assoc(hamt, NewKeyword("z"), NilValue)
	if !isType[*mapImpl](hamt) {
		t.Fatalf("expected HAMT map, got %T", hamt.impl)
	}
	got := hamt.String()
	if !strings.Contains(got, ":z nil") {
		t.Fatalf("HAMT map missing nil value: %q", got)
	}
}

func TestPrintArrayWithNil(t *testing.T) {
	got := captureStdout(t, func() {
		Print(NewArray(NewLong(1), NilValue, NilValue))
	})
	if got != "[1 nil nil]" {
		t.Fatalf("got %q", got)
	}
}

func TestPrintGoStringLiteral(t *testing.T) {
	got := captureStdout(t, func() {
		Print("a", NewLong(1))
	})
	if got != "a 1" {
		t.Fatalf("got %q", got)
	}
}

func TestFnPrintAndBuiltin(t *testing.T) {
	got := captureStdout(t, func() {
		if FnPrint(NewLong(9), NewString("x")) != NilValue {
			t.Fatal("FnPrint should return nil")
		}
	})
	if got != "9 x" {
		t.Fatalf("FnPrint got %q", got)
	}
	got = captureStdout(t, func() {
		Call(BuiltinFunction("print"), NewString("ok"), NewLong(2))
	})
	if got != "ok 2" {
		t.Fatalf("builtin print got %q", got)
	}
	got = captureStdout(t, func() {
		Apply(BuiltinFunction("print"), NewArray(NewLong(1), NewLong(2), NewLong(3)))
	})
	if got != "1 2 3" {
		t.Fatalf("apply print got %q", got)
	}
}
