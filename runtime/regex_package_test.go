package runtime

import "testing"

func TestRegexPackageFunctionsAreRegistered(t *testing.T) {
	compile := GoFunction("regex/compile")
	matcher := Call(compile, NewString("^he.*o$"))
	if !isType[*functionImpl](matcher) {
		t.Fatalf("expected matcher function, got %#v", matcher)
	}
	if got := Call(matcher, NewString("hello")); !isType[boolImpl](got) || !got.Bool() {
		t.Fatalf("expected match for hello, got %#v", got)
	}

	if got := Call(GoFunction("re-pattern"), NewString("^he.*o$")); !isType[*functionImpl](got) {
		t.Fatalf("expected re-pattern matcher function, got %#v", got)
	}
	if got := Call(GoFunction("re-matches"), matcher, NewString("hello")); !isType[boolImpl](got) || !got.Bool() {
		t.Fatalf("expected re-matches truthy result, got %#v", got)
	}
	if got := Call(GoFunction("re-matches"), matcher, NewString("bye")); !isType[boolImpl](got) || got.Bool() {
		t.Fatalf("expected re-matches false result, got %#v", got)
	}

	caseInsensitive := Call(compile, NewString("^hello$"), NewLong(0x02))
	if !isType[*functionImpl](caseInsensitive) {
		t.Fatalf("expected regex/compile with flags to return matcher function, got %#v", caseInsensitive)
	}
	if got := Call(caseInsensitive, NewString("HELLO")); !isType[boolImpl](got) || !got.Bool() {
		t.Fatalf("expected case-insensitive match for HELLO, got %#v", got)
	}

	if got := Call(compile, matcher, NewString("hello")); !isType[boolImpl](got) || !got.Bool() {
		t.Fatalf("expected two-arity regex/compile matcher+value to return true, got %#v", got)
	}
}

func TestReFindAndReSeq(t *testing.T) {
	matcher := Call(GoFunction("re-pattern"), NewString("(he)(llo)"))

	if got := Call(BuiltinFunction("re-find"), matcher, NewString("--hello--")); !isType[*arrayImpl](got) {
		t.Fatalf("expected re-find grouped match array, got %#v", got)
	} else {
		if got.ArrayLen() != 3 {
			t.Fatalf("expected 3 re-find groups, got %d", got.ArrayLen())
		}
		if ArrayGet(got, 0).StringValue() != "hello" || ArrayGet(got, 1).StringValue() != "he" || ArrayGet(got, 2).StringValue() != "llo" {
			t.Fatalf("unexpected re-find groups: %#v", got)
		}
	}

	if got := Call(BuiltinFunction("re-find"), NewString(`\d+`), NewString("ab12cd")); !isType[*stringImpl](got) || got.StringValue() != "12" {
		t.Fatalf("expected string re-find match, got %#v", got)
	}

	if got := Call(BuiltinFunction("re-find"), NewString(`z+`), NewString("ab12cd")); !IsNil(got) {
		t.Fatalf("expected nil re-find when no match, got %#v", got)
	}

	seq := Call(BuiltinFunction("re-seq"), NewString(`(\w+)-(\d+)`), NewString("a-1 b-22"))
	if !isType[*arrayImpl](seq) {
		t.Fatalf("expected re-seq array, got %#v", seq)
	}
	if seq.ArrayLen() != 2 {
		t.Fatalf("expected 2 re-seq matches, got %d", seq.ArrayLen())
	}
	first := ArrayGet(seq, 0)
	if !isType[*arrayImpl](first) || first.ArrayLen() != 3 {
		t.Fatalf("expected grouped match array in re-seq, got %#v", first)
	}
	if ArrayGet(first, 0).StringValue() != "a-1" || ArrayGet(first, 1).StringValue() != "a" || ArrayGet(first, 2).StringValue() != "1" {
		t.Fatalf("unexpected first re-seq match: %#v", first)
	}
	second := ArrayGet(seq, 1)
	if ArrayGet(second, 0).StringValue() != "b-22" || ArrayGet(second, 1).StringValue() != "b" || ArrayGet(second, 2).StringValue() != "22" {
		t.Fatalf("unexpected second re-seq match: %#v", second)
	}

	if got := Call(BuiltinFunction("re-seq"), NewString(`\d+`), NewString("a1b22")); !isType[*arrayImpl](got) || got.ArrayLen() != 2 || ArrayGet(got, 0).StringValue() != "1" || ArrayGet(got, 1).StringValue() != "22" {
		t.Fatalf("expected plain string re-seq matches, got %#v", got)
	}

	if got := Call(BuiltinFunction("re-seq"), NewString(`z+`), NewString("a1b22")); !IsNil(got) {
		t.Fatalf("expected nil re-seq when no matches, got %#v", got)
	}
}

func TestReFindAndReSeqPreserveMissingGroupsAsNil(t *testing.T) {
	match := Call(BuiltinFunction("re-find"), NewString(`(a)?b`), NewString("b"))
	if !isType[*arrayImpl](match) || match.ArrayLen() != 2 {
		t.Fatalf("expected grouped re-find array, got %#v", match)
	}
	if ArrayGet(match, 0).StringValue() != "b" {
		t.Fatalf("unexpected full match: %#v", ArrayGet(match, 0))
	}
	if !IsNil(ArrayGet(match, 1)) {
		t.Fatalf("expected missing optional group to be nil, got %#v", ArrayGet(match, 1))
	}

	if got := Call(BuiltinFunction("re-seq"), NewString(`(a)?b`), NewString("b b")); !isType[*arrayImpl](got) {
		t.Fatalf("expected re-seq grouped array, got %#v", got)
	} else {
		for i := 0; i < got.ArrayLen(); i++ {
			item := ArrayGet(got, i)
			if !isType[*arrayImpl](item) || item.ArrayLen() != 2 || !IsNil(ArrayGet(item, 1)) {
				t.Fatalf("expected nil missing group in re-seq item %d, got %#v", i, item)
			}
		}
	}
}

func TestReFindRejectsUnknownMatcherFunction(t *testing.T) {
	assertPanicContains(t, "re-find expects a regex function", func() {
		Call(BuiltinFunction("re-find"), NewFunction(func(args ...Value) Value { return NewBool(true) }), NewString("x"))
	})
}

func TestSomeWorksWithRegexMatcher(t *testing.T) {
	matcher := Call(GoFunction("regex/compile"), NewString("^he.*o$"))
	values := NewArray(NewString("bye"), NewString("hello"))
	if got := Some(NewFunction(func(args ...Value) Value {
		if IsTruthy(Call(matcher, args[0])) {
			return args[0]
		}
		return NilValue
	}), values); !isType[*stringImpl](got) || got.StringValue() != "hello" {
		t.Fatalf("unexpected some regex result: %#v", got)
	}
}
