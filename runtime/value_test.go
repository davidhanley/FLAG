package runtime

import (
	"math/big"
	"testing"
	"time"
)

func TestImmediateConstructorsNoAlloc(t *testing.T) {
	if n := testing.AllocsPerRun(1000, func() { _ = NewLong(42) }); n != 0 {
		t.Fatalf("NewLong allocated %.2f times", n)
	}
	if n := testing.AllocsPerRun(1000, func() { _ = NewDouble(1.5) }); n != 0 {
		t.Fatalf("NewDouble allocated %.2f times", n)
	}
	if n := testing.AllocsPerRun(1000, func() { _ = NewBool(true) }); n != 0 {
		t.Fatalf("NewBool allocated %.2f times", n)
	}
	acc := NewLong(0)
	if n := testing.AllocsPerRun(1000, func() { acc = Inc(acc) }); n != 0 {
		t.Fatalf("Inc allocated %.2f times", n)
	}
	one := NewLong(1)
	acc = NewLong(0)
	if n := testing.AllocsPerRun(1000, func() { acc = Add(acc, one) }); n != 0 {
		t.Fatalf("Add longs allocated %.2f times", n)
	}
	two := NewLong(2)
	acc = NewLong(0)
	if n := testing.AllocsPerRun(1000, func() { acc = Mod(acc, two) }); n != 0 {
		t.Fatalf("Mod longs allocated %.2f times", n)
	}
	if n := testing.AllocsPerRun(1000, func() { acc = Rem(acc, two) }); n != 0 {
		t.Fatalf("Rem longs allocated %.2f times", n)
	}
}

func TestCall1KeywordNoAlloc(t *testing.T) {
	m := NewMap(NewKeyword("name"), NewString("ADA"), NewKeyword("age"), NewLong(40))
	kw := NewKeyword("name")
	if n := testing.AllocsPerRun(1000, func() { _ = Call1(kw, m) }); n != 0 {
		t.Fatalf("Call1 keyword allocated %.2f times", n)
	}
	if got := Call1(kw, m).StringValue(); got != "ADA" {
		t.Fatalf("Call1 :name => %q", got)
	}
	missing := NewKeyword("missing")
	if got := Call2(kw, m, missing).StringValue(); got != "ADA" {
		t.Fatalf("Call2 hit => %q", got)
	}
	if got := Call2(NewKeyword("nope"), m, missing); got != missing {
		t.Fatalf("Call2 miss => %v", got)
	}
}

func TestKeywordGetArrayMapNoAlloc(t *testing.T) {
	m := NewMap(NewKeyword("name"), NewString("ADA"), NewKeyword("age"), NewLong(40))
	kw := NewKeyword("name")
	if n := testing.AllocsPerRun(1000, func() { _ = KeywordGet(m, kw) }); n != 0 {
		t.Fatalf("KeywordGet allocated %.2f times", n)
	}
	if got := KeywordGet(m, kw).StringValue(); got != "ADA" {
		t.Fatalf("KeywordGet :name => %q", got)
	}
	inner := NewMap(NewKeyword("race-name"), NewString("BOSTON"))
	outer := NewMap(NewKeyword("header"), inner)
	if got := KeywordGet(KeywordGet(outer, NewKeyword("header")), NewKeyword("race-name")).StringValue(); got != "BOSTON" {
		t.Fatalf("nested KeywordGet => %q", got)
	}
}

func TestSubAndDiv(t *testing.T) {
	sub := Sub(NewLong(10), NewDouble(2.5))
	if got := sub.Double(); got != 7.5 {
		t.Fatalf("expected subtraction result 7.5, got %v", got)
	}

	div := Div(NewLong(3), NewLong(2))
	if !isType[*ratioImpl](div) {
		t.Fatalf("expected ratio result, got tag %v", TypeOf(div))
	}

	rat := div.Ratio()
	if rat.Cmp(big.NewRat(3, 2)) != 0 {
		t.Fatalf("expected division result 3/2, got %s", rat.RatString())
	}
}

func TestModIntegers(t *testing.T) {
	cases := []struct {
		name string
		lhs  int64
		rhs  int64
		want int64
	}{
		{name: "positive", lhs: 5, rhs: 3, want: 2},
		{name: "negative dividend", lhs: -5, rhs: 3, want: 1},
		{name: "negative divisor", lhs: 5, rhs: -3, want: -1},
		{name: "both negative", lhs: -5, rhs: -3, want: -2},
	}

	for _, tc := range cases {
		got := Mod(NewLong(tc.lhs), NewLong(tc.rhs))
		if !isType[longImpl](got) || got.Long() != tc.want {
			t.Fatalf("%s: expected %d, got %#v", tc.name, tc.want, got)
		}
	}
}

func TestQuotRemMod(t *testing.T) {
	if got := Quot(NewLong(10), NewLong(3)); !isType[longImpl](got) || got.Long() != 3 {
		t.Fatalf("quot 10 3: expected 3, got %#v", got)
	}
	if got := Quot(NewLong(-10), NewLong(3)); !isType[longImpl](got) || got.Long() != -3 {
		t.Fatalf("quot -10 3: expected -3, got %#v", got)
	}
	if got := Quot(NewLong(10), NewLong(-3)); !isType[longImpl](got) || got.Long() != -3 {
		t.Fatalf("quot 10 -3: expected -3, got %#v", got)
	}
	if got := Quot(NewRatio(5, 2), NewRatio(1, 2)); !isType[longImpl](got) || got.Long() != 5 {
		t.Fatalf("quot 5/2 1/2: expected 5, got %#v", got)
	}
	if got := Quot(NewDouble(10), NewLong(3)); !isType[doubleImpl](got) || got.Double() != 3 {
		t.Fatalf("quot 10.0 3: expected 3.0, got %#v", got)
	}

	if got := Rem(NewLong(10), NewLong(3)); !isType[longImpl](got) || got.Long() != 1 {
		t.Fatalf("rem 10 3: expected 1, got %#v", got)
	}
	if got := Rem(NewLong(-10), NewLong(3)); !isType[longImpl](got) || got.Long() != -1 {
		t.Fatalf("rem -10 3: expected -1, got %#v", got)
	}
	if got := Rem(NewLong(10), NewLong(-3)); !isType[longImpl](got) || got.Long() != 1 {
		t.Fatalf("rem 10 -3: expected 1, got %#v", got)
	}
	if got := Rem(NewLong(-10), NewLong(-3)); !isType[longImpl](got) || got.Long() != -1 {
		t.Fatalf("rem -10 -3: expected -1, got %#v", got)
	}

	if got := Mod(NewLong(10), NewLong(3)); !isType[longImpl](got) || got.Long() != 1 {
		t.Fatalf("mod 10 3: expected 1, got %#v", got)
	}
	if got := Mod(NewLong(-10), NewLong(3)); !isType[longImpl](got) || got.Long() != 2 {
		t.Fatalf("mod -10 3: expected 2, got %#v", got)
	}
	if got := Mod(NewLong(10), NewLong(-3)); !isType[longImpl](got) || got.Long() != -2 {
		t.Fatalf("mod 10 -3: expected -2, got %#v", got)
	}
	if got := Mod(NewLong(-10), NewLong(-3)); !isType[longImpl](got) || got.Long() != -1 {
		t.Fatalf("mod -10 -3: expected -1, got %#v", got)
	}
	if got := Mod(NewLong(0), NewLong(2)); !isType[longImpl](got) || got.Long() != 0 {
		t.Fatalf("mod 0 2: expected 0, got %#v", got)
	}
	assertPanics(t, func() { Mod(NewLong(1), NewLong(0)) })
	assertPanics(t, func() { Rem(NewLong(1), NewLong(0)) })
	if got := Mod(NewDouble(-5), NewLong(3)); !isType[doubleImpl](got) || got.Double() != 1 {
		t.Fatalf("mod -5.0 3: expected 1.0, got %#v", got)
	}
}

func TestCompareAndNumericEq(t *testing.T) {
	if got := Compare(NewLong(1), NewLong(2)); !isType[longImpl](got) || got.Long() != -1 {
		t.Fatalf("compare 1 2: expected -1, got %#v", got)
	}
	if got := Compare(NewLong(2), NewLong(1)); !isType[longImpl](got) || got.Long() != 1 {
		t.Fatalf("compare 2 1: expected 1, got %#v", got)
	}
	if got := Compare(NewLong(1), NewDouble(1)); !isType[longImpl](got) || got.Long() != 0 {
		t.Fatalf("compare 1 1.0: expected 0, got %#v", got)
	}
	if got := Compare(NewString("a"), NewString("b")); !isType[longImpl](got) || got.Long() != -1 {
		t.Fatalf("compare a b: expected -1, got %#v", got)
	}
	if got := Compare(NilValue, NewLong(1)); !isType[longImpl](got) || got.Long() != -1 {
		t.Fatalf("compare nil 1: expected -1, got %#v", got)
	}
	if got := Compare(NewLong(1), NilValue); !isType[longImpl](got) || got.Long() != 1 {
		t.Fatalf("compare 1 nil: expected 1, got %#v", got)
	}
	if !NumericEq() || !NumericEq(NewLong(1)) || !NumericEq(NewLong(1), NewDouble(1), NewRatio(2, 2)) {
		t.Fatal("expected numeric == to hold")
	}
	if NumericEq(NewLong(1), NewLong(2)) {
		t.Fatal("expected 1 == 2 to be false")
	}
	assertPanics(t, func() { NumericEq(NewLong(1), NewKeyword("a")) })
}

func TestNumeratorDenominator(t *testing.T) {
	if got := Numerator(NewRatio(5, 6)); !isType[longImpl](got) || got.Long() != 5 {
		t.Fatalf("numerator 5/6: %#v", got)
	}
	if got := Denominator(NewRatio(5, 6)); !isType[longImpl](got) || got.Long() != 6 {
		t.Fatalf("denominator 5/6: %#v", got)
	}
	if got := Numerator(NewRatio(4, 6)); !isType[longImpl](got) || got.Long() != 2 {
		t.Fatalf("numerator 4/6 reduced: %#v", got)
	}
	if got := Denominator(NewRatio(4, 6)); !isType[longImpl](got) || got.Long() != 3 {
		t.Fatalf("denominator 4/6 reduced: %#v", got)
	}
	if got := Numerator(NewRatio(-2, 3)); !isType[longImpl](got) || got.Long() != -2 {
		t.Fatalf("numerator -2/3: %#v", got)
	}
	if got := Denominator(NewRatio(-2, 3)); !isType[longImpl](got) || got.Long() != 3 {
		t.Fatalf("denominator -2/3: %#v", got)
	}
	if got := Numerator(NewLong(7)); !isType[longImpl](got) || got.Long() != 7 {
		t.Fatalf("numerator 7: %#v", got)
	}
	if got := Denominator(NewLong(7)); !isType[longImpl](got) || got.Long() != 1 {
		t.Fatalf("denominator 7: %#v", got)
	}
	if got := Denominator(NewBigInt(10)); !isType[longImpl](got) || got.Long() != 1 {
		t.Fatalf("denominator bigint: %#v", got)
	}
	assertPanics(t, func() { Numerator(NewDouble(1.5)) })
	assertPanics(t, func() { Denominator(NewKeyword("a")) })
}

func TestValueToAnyForRatio(t *testing.T) {
	div := Div(NewLong(3), NewLong(2))
	rat, ok := ValueToAny(div).(*big.Rat)
	if !ok {
		t.Fatalf("expected *big.Rat conversion, got %T", ValueToAny(div))
	}
	if rat.Cmp(big.NewRat(3, 2)) != 0 {
		t.Fatalf("expected converted ratio 3/2, got %s", rat.RatString())
	}
}

func TestEqNumeric(t *testing.T) {
	cases := []struct {
		name string
		lhs  Value
		rhs  Value
		want bool
	}{
		{name: "long eq long", lhs: NewLong(2), rhs: NewLong(2), want: true},
		{name: "long eq double", lhs: NewLong(3), rhs: NewDouble(3.0), want: true},
		{name: "ratio eq long", lhs: NewRatio(4, 2), rhs: NewLong(2), want: true},
		{name: "ratio eq double", lhs: NewRatio(3, 2), rhs: NewDouble(1.5), want: true},
		{name: "not equal", lhs: NewLong(1), rhs: NewLong(2), want: false},
	}

	for _, tc := range cases {
		if got := Eq(tc.lhs, tc.rhs); got != tc.want {
			t.Fatalf("%s: expected %v, got %v", tc.name, tc.want, got)
		}
	}
}

func TestLtGtNumeric(t *testing.T) {
	if !Lt(NewLong(1), NewLong(2)) {
		t.Fatal("expected 1 < 2")
	}
	if Lt(NewLong(2), NewLong(1)) {
		t.Fatal("expected 2 !< 1")
	}
	if !Gt(NewRatio(5, 2), NewDouble(2.0)) {
		t.Fatal("expected 5/2 > 2.0")
	}
	if Gt(NewDouble(1.25), NewRatio(3, 2)) {
		t.Fatal("expected 1.25 !> 1.5")
	}
}

func TestOrderedComparisonsNumericAndString(t *testing.T) {
	if !Le(NewLong(2), NewLong(2)) {
		t.Fatal("expected 2 <= 2")
	}
	if !Ge(NewLong(3), NewLong(2)) {
		t.Fatal("expected 3 >= 2")
	}
	if !Lt(NewString("apple"), NewString("banana")) {
		t.Fatal(`expected "apple" < "banana"`)
	}
	if !Le(NewString("apple"), NewString("apple")) {
		t.Fatal(`expected "apple" <= "apple"`)
	}
	if !Gt(NewString("cat"), NewString("banana")) {
		t.Fatal(`expected "cat" > "banana"`)
	}
	if !Ge(NewString("cat"), NewString("cat")) {
		t.Fatal(`expected "cat" >= "cat"`)
	}
}

func TestAbsAcrossNumericTypes(t *testing.T) {
	if got := Abs(NewLong(-7)); !isType[longImpl](got) || got.Long() != 7 {
		t.Fatalf("expected abs long 7, got %#v", got)
	}

	if got := Abs(NewDouble(-3.5)); !isType[doubleImpl](got) || got.Double() != 3.5 {
		t.Fatalf("expected abs double 3.5, got %#v", got)
	}

	if got := Abs(NewRatio(-3, 2)); !isType[*ratioImpl](got) || got.Ratio().Cmp(big.NewRat(3, 2)) != 0 {
		t.Fatalf("expected abs ratio 3/2, got %#v", got)
	}

	minAbs := Abs(NewLong(minInt64))
	if !isType[*bigIntImpl](minAbs) || minAbs.BigInt().Cmp(new(big.Int).Abs(big.NewInt(minInt64))) != 0 {
		t.Fatalf("expected bigint abs for min int64, got %#v", minAbs)
	}
}

func TestMaxAndMinAcrossNumericTypes(t *testing.T) {
	if got := Max(NewLong(7)); !isType[longImpl](got) || got.Long() != 7 {
		t.Fatalf("expected single-arg max passthrough, got %#v", got)
	}
	if got := Min(NewDouble(3.5)); !isType[doubleImpl](got) || got.Double() != 3.5 {
		t.Fatalf("expected single-arg min passthrough, got %#v", got)
	}

	maxed := Max(NewLong(2), NewRatio(5, 2), NewDouble(2.25), NewBigInt(2))
	if !isType[*ratioImpl](maxed) || maxed.Ratio().Cmp(big.NewRat(5, 2)) != 0 {
		t.Fatalf("expected max ratio 5/2, got %#v", maxed)
	}

	mined := Min(NewLong(2), NewRatio(3, 2), NewDouble(1.75), NewBigInt(5))
	if !isType[*ratioImpl](mined) || mined.Ratio().Cmp(big.NewRat(3, 2)) != 0 {
		t.Fatalf("expected min ratio 3/2, got %#v", mined)
	}

	tiedMax := Max(NewLong(2), NewDouble(2.0))
	if !isType[doubleImpl](tiedMax) || tiedMax.Double() != 2.0 {
		t.Fatalf("expected max to prefer later equal argument, got %#v", tiedMax)
	}

	tiedMin := Min(NewLong(2), NewBigInt(2))
	if !isType[*bigIntImpl](tiedMin) || tiedMin.BigInt().Cmp(big.NewInt(2)) != 0 {
		t.Fatalf("expected min to prefer later equal argument, got %#v", tiedMin)
	}
}

func TestBuiltinPlusSupportsZeroAndUnaryArity(t *testing.T) {
	plus := BuiltinFunction("+")

	if got := Call(plus); !isType[longImpl](got) || got.Long() != 0 {
		t.Fatalf("expected zero-arity + to return 0, got %#v", got)
	}

	if got := Call(plus, NewRatio(3, 2)); !isType[*ratioImpl](got) || got.Ratio().Cmp(big.NewRat(3, 2)) != 0 {
		t.Fatalf("expected unary + to return its argument, got %#v", got)
	}

	assertPanics(t, func() {
		Call(plus, NewString("x"))
	})
}

func TestValueFnInvokesFunction(t *testing.T) {
	fn := NewFunction(func(args ...Value) Value {
		if len(args) != 1 {
			t.Fatalf("expected 1 arg, got %d", len(args))
		}
		return args[0]
	})
	got := fn.Fn(NewLong(7))
	if !isType[longImpl](got) || got.Long() != 7 {
		t.Fatalf("Fn: got %#v", got)
	}
}

func TestValueFnPanicsOnNonFunction(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	NewLong(1).Fn()
}

func TestCallSupportsSetInvocation(t *testing.T) {
	set := NewSet(NewLong(1), NewLong(2))

	if got := Call(set, NewLong(2)); !isType[longImpl](got) || got.Long() != 2 {
		t.Fatalf("expected set lookup to return matching value, got %#v", got)
	}
	if got := Call(set, NewLong(3)); !IsNil(got) {
		t.Fatalf("expected set lookup miss to return nil, got %#v", got)
	}
	if got := Call(set, NewLong(3), NewString("missing")); !isType[*stringImpl](got) || got.StringValue() != "missing" {
		t.Fatalf("expected set lookup miss with default, got %#v", got)
	}
}

func TestNilValueIsTaggedNil(t *testing.T) {
	if !IsNil(NilValue) {
		t.Fatalf("NilValue type: got %v", TypeOf(NilValue))
	}
	if !IsNil(NilValue) {
		t.Fatal("expected IsNil(NilValue)")
	}
	if !Eq(NilValue, Value{impl: nilImpl{}}) {
		t.Fatal("expected NilValue to equal another nil Value")
	}
	if Eq(NilValue, NewLong(0)) || Eq(NilValue, NewBool(false)) {
		t.Fatal("nil is not 0 or false")
	}
}

func TestNilValueTruthiness(t *testing.T) {
	if ValueToAny(NilValue) != nil {
		t.Fatal("expected NilValue to convert to nil")
	}
	if IsTruthy(NilValue) {
		t.Fatal("expected NilValue to be falsey")
	}
	if !IsTruthy(NewLong(0)) {
		t.Fatal("expected numeric zero to be truthy")
	}
	if IsTruthy(NewBool(false)) {
		t.Fatal("expected false boolean Value to be falsey")
	}
	if !IsTruthy(NewBool(true)) {
		t.Fatal("expected true boolean Value to be truthy")
	}
	if got, ok := ValueToAny(NewBool(true)).(bool); !ok || !got {
		t.Fatalf("expected ValueToAny(bool) to return true, got %#v", ValueToAny(NewBool(true)))
	}
}

func TestValueToAnyForChannel(t *testing.T) {
	ch := MakeChannel(NewLong(1))
	converted, ok := ValueToAny(ch).(Value)
	if !ok {
		t.Fatalf("expected channel Value from ValueToAny, got %T", ValueToAny(ch))
	}
	if !isType[*channelImpl](converted) {
		t.Fatalf("expected TagChannel, got %#v", converted)
	}
}

func TestStr(t *testing.T) {
	if got := Str(); got != "" {
		t.Fatalf("expected empty str() result, got %q", got)
	}

	value := Str(
		"a",
		NewLong(1),
		NewDouble(2.5),
		NewRatio(3, 2),
		NewBool(false),
		NewSymbol("s"),
		NewKeyword("k"),
		true,
		NewList(NewLong(4), NewLong(5)),
		NewArray(NewLong(6), NewLong(7)),
		NilValue,
	)
	if value != "a12.53/2falses:ktrue(4 5)[6 7]" {
		t.Fatalf("unexpected str result: %q", value)
	}
}

func TestSymbolAndName(t *testing.T) {
	sym := Symbol("abc")
	if !isType[*symbolImpl](sym) {
		t.Fatalf("expected symbol tag, got %v", TypeOf(sym))
	}

	kw := Keyword("kw")
	if !isType[*symbolImpl](kw) || !kw.SymbolObject().IsKeyword {
		t.Fatalf("expected keyword tag, got %#v", kw)
	}

	if got := Name(sym); got != "abc" {
		t.Fatalf("expected symbol name abc, got %q", got)
	}
	if got := Name(kw); got != "kw" {
		t.Fatalf("expected keyword name kw, got %q", got)
	}

	kwAsSymbol := Symbol(kw)
	if got := kwAsSymbol.String(); got != "kw" {
		t.Fatalf("expected symbol conversion to drop keyword marker, got %q", got)
	}

	kwFromSym := Keyword(sym)
	if got := kwFromSym.String(); got != ":abc" {
		t.Fatalf("expected keyword conversion from symbol, got %q", got)
	}

	keywordAny, ok := ValueToAny(NewKeyword("key")).(Value)
	if !ok {
		t.Fatalf("expected Value from ValueToAny, got %T", ValueToAny(NewKeyword("key")))
	}
	if got := keywordAny.String(); got != ":key" {
		t.Fatalf("unexpected keyword value: %q", got)
	}
}

func TestIntegerOverflowPromotesToBigInt(t *testing.T) {
	added := Add(NewLong(9223372036854775807), NewLong(1))
	if !isType[*bigIntImpl](added) {
		t.Fatalf("expected bigint from add overflow, got %v", TypeOf(added))
	}
	if added.BigInt().Cmp(big.NewInt(0).Add(big.NewInt(9223372036854775807), big.NewInt(1))) != 0 {
		t.Fatalf("unexpected add overflow value: %s", added.BigInt().String())
	}

	subbed := Sub(NewLong(-9223372036854775808), NewLong(1))
	if !isType[*bigIntImpl](subbed) {
		t.Fatalf("expected bigint from sub overflow, got %v", TypeOf(subbed))
	}

	mulled := Mul(NewLong(3037000500), NewLong(3037000500))
	if !isType[*bigIntImpl](mulled) {
		t.Fatalf("expected bigint from mul overflow, got %v", TypeOf(mulled))
	}
}

func TestBigIntNumericInterop(t *testing.T) {
	huge := Add(NewLong(9223372036854775807), NewLong(1))
	if !Eq(Sub(huge, NewLong(1)), NewLong(9223372036854775807)) {
		t.Fatal("expected bigint-long arithmetic interop to preserve value")
	}
	if !Gt(huge, NewLong(9223372036854775807)) {
		t.Fatal("expected bigint compare to work")
	}

	mod := Mod(huge, NewLong(2))
	if !isType[longImpl](mod) || mod.Long() != 0 {
		t.Fatalf("expected bigint mod 2 => 0, got %#v", mod)
	}

	ratio := Div(huge, NewLong(2))
	if !isType[*ratioImpl](ratio) {
		t.Fatalf("expected ratio from bigint division, got %v", TypeOf(ratio))
	}
}

func TestNewBigIntFromString(t *testing.T) {
	got := NewBigIntFromString("9223372036854775808")
	if !isType[*bigIntImpl](got) {
		t.Fatalf("expected bigint tag, got %v", TypeOf(got))
	}
	if got.BigInt().String() != "9223372036854775808" {
		t.Fatalf("unexpected bigint value: %s", got.BigInt().String())
	}
}

func TestStringValues(t *testing.T) {
	got := NewString("hello")
	if !isType[*stringImpl](got) {
		t.Fatalf("expected string tag, got %v", TypeOf(got))
	}
	if got.String() != `"hello"` {
		t.Fatalf("expected quoted string value, got %q", got.String())
	}
	if Str(got) != "hello" {
		t.Fatalf("expected raw string from Str, got %q", Str(got))
	}
	if native, ok := ValueToAny(got).(string); !ok || native != "hello" {
		t.Fatalf("expected native string from ValueToAny, got %#v", ValueToAny(got))
	}
}

func TestDateValues(t *testing.T) {
	got := NewDateFromYMD(2026, 3, 8)
	if !isType[*dateImpl](got) {
		t.Fatalf("expected date tag, got %v", TypeOf(got))
	}
	if got.String() != "{:year 2026 :month 3 :day 8}" {
		t.Fatalf("unexpected date string: %q", got.String())
	}
	if year := Get(got, NewKeyword("year")); year.Long() != 2026 {
		t.Fatalf("expected year 2026, got %v", ValueToAny(year))
	}
	if month := Call(NewKeyword("month"), got); month.Long() != 3 {
		t.Fatalf("expected month 3, got %v", ValueToAny(month))
	}
	if native, ok := ValueToAny(got).(time.Time); !ok || native.UTC().Year() != 2026 || native.UTC().Month() != 3 || native.UTC().Day() != 8 {
		t.Fatalf("expected native time.Time from ValueToAny, got %#v", ValueToAny(got))
	}
	if got := anyToValue(time.Date(2026, 3, 8, 12, 0, 0, 0, time.UTC)); !isType[*dateImpl](got) {
		t.Fatalf("expected anyToValue(time.Time) to produce date, got %v", TypeOf(got))
	}
}

func TestSymbolAndKeywordAcceptStringValues(t *testing.T) {
	if got := Symbol(NewString("alpha")); !isType[*symbolImpl](got) || got.SymbolObject().IsKeyword || got.SymbolObject().Name != "alpha" {
		t.Fatalf("unexpected symbol result: %#v", got)
	}
	if got := Keyword(NewString("beta")); !isType[*symbolImpl](got) || !got.SymbolObject().IsKeyword || got.SymbolObject().Name != "beta" {
		t.Fatalf("unexpected keyword result: %#v", got)
	}
}

func TestDoubleCoercesNumericValues(t *testing.T) {
	if got := Double(NewLong(3)); !isType[doubleImpl](got) || got.Double() != 3.0 {
		t.Fatalf("unexpected double result: %#v", got)
	}
}
