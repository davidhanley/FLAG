package runtime

import (
	"strings"
	"testing"
)

func TestCheckHintAcceptsMatchingTypes(t *testing.T) {
	if CheckHint(NewLong(1), "int").Long() != 1 {
		t.Fatal("int")
	}
	if CheckHint(NewLong(2), "long").Long() != 2 {
		t.Fatal("long")
	}
	if CheckHint(NewDouble(1.5), "float").Double() != 1.5 {
		t.Fatal("float")
	}
	if CheckHint(NewDouble(2.5), "double").Double() != 2.5 {
		t.Fatal("double")
	}
	if CheckHint(NewString("hi"), "string").StringValue() != "hi" {
		t.Fatal("string")
	}
	if !CheckHint(NewBool(true), "bool").Bool() {
		t.Fatal("bool")
	}
	if CheckHint(NewBool(false), "boolean").Bool() {
		t.Fatal("boolean false")
	}
	if CheckHint(NewLong(3), "").Long() != 3 {
		t.Fatal("empty hint")
	}
}

func TestCheckHintRejectsMismatches(t *testing.T) {
	cases := []struct {
		v    Value
		hint string
		want string
	}{
		{NewString("x"), "int", "expected integer"},
		{NewDouble(1.0), "long", "expected integer"},
		{NewLong(1), "float", "expected double"},
		{NewLong(1), "string", "expected string"},
		{NewString("t"), "bool", "expected boolean"},
		{NilValue, "string", "expected string"},
		{NewLong(1), "nope", "unsupported type hint"},
	}
	for _, c := range cases {
		func() {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatalf("hint %s on %s: expected panic", c.hint, c.v)
				}
				msg, ok := r.(string)
				if !ok {
					t.Fatalf("hint %s: panic %T %v", c.hint, r, r)
				}
				if !strings.Contains(msg, c.want) {
					t.Fatalf("hint %s: got %q want %q", c.hint, msg, c.want)
				}
			}()
			CheckHint(c.v, c.hint)
		}()
	}
}
