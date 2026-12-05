package runtime

import "testing"

func TestAmpersandSymbol(t *testing.T) {
	amp := AmpersandSymbol()
	if amp == NilValue {
		t.Fatalf("AmpersandSymbol returned nil")
	}
	if !IsAmpersand(amp) {
		t.Fatalf("AmpersandSymbol not recognized by IsAmpersand")
	}
}

func TestIsAmpersand(t *testing.T) {
	amp := AmpersandSymbol()
	otherSym := NewSymbol("x")

	if !IsAmpersand(amp) {
		t.Fatalf("IsAmpersand failed for ampersand")
	}
	if IsAmpersand(otherSym) {
		t.Fatalf("IsAmpersand wrongly matched other symbol")
	}
	if IsAmpersand(NewKeyword("a")) {
		t.Fatalf("IsAmpersand wrongly matched keyword")
	}
	if IsAmpersand(NilValue) {
		t.Fatalf("IsAmpersand wrongly matched nil")
	}
}

func TestSplitRestKWArgsNoSentinel(t *testing.T) {
	kTarget := NewKeyword("target")
	kBuf := NewKeyword("buffer-size")
	extras := []Value{kTarget, NewKeyword("vector"), kBuf, NewLong(10)}

	rest, kvs := SplitRestKWArgs(extras)

	if kvs != nil {
		t.Fatalf("expected kvs=nil when no sentinel, got %v", kvs)
	}
	if len(rest) != 4 {
		t.Fatalf("expected rest len 4, got %d", len(rest))
	}
	if !Eq(rest[0], kTarget) {
		t.Fatalf("rest[0] mismatch")
	}
}

func TestSplitRestKWArgsEmptyExtras(t *testing.T) {
	rest, kvs := SplitRestKWArgs(nil)

	if rest != nil || kvs != nil {
		t.Fatalf("expected nil for both rest and kvs on empty input")
	}
}

func TestSplitRestKWArgsEmptySlice(t *testing.T) {
	rest, kvs := SplitRestKWArgs([]Value{})

	if rest == nil || len(rest) != 0 || kvs != nil {
		t.Fatalf("expected empty rest slice and nil kvs")
	}
}

func TestSplitRestKWArgsSentinelAtStart(t *testing.T) {
	amp := AmpersandSymbol()
	kTarget := NewKeyword("target")
	extras := []Value{amp, kTarget, NewKeyword("vector")}

	rest, kvs := SplitRestKWArgs(extras)

	if len(rest) != 0 {
		t.Fatalf("expected empty rest, got %d elements", len(rest))
	}
	if len(kvs) != 2 {
		t.Fatalf("expected kvs len 2, got %d", len(kvs))
	}
	if !Eq(kvs[0], kTarget) {
		t.Fatalf("kvs[0] mismatch")
	}
}

func TestSplitRestKWArgsSentinelInMiddle(t *testing.T) {
	amp := AmpersandSymbol()
	v1 := NewLong(1)
	v2 := NewLong(2)
	kTarget := NewKeyword("target")
	extras := []Value{v1, v2, amp, kTarget, NewKeyword("vector")}

	rest, kvs := SplitRestKWArgs(extras)

	if len(rest) != 2 {
		t.Fatalf("expected rest len 2, got %d", len(rest))
	}
	if !Eq(rest[0], v1) || !Eq(rest[1], v2) {
		t.Fatalf("rest mismatch")
	}
	if len(kvs) != 2 {
		t.Fatalf("expected kvs len 2, got %d", len(kvs))
	}
	if !Eq(kvs[0], kTarget) {
		t.Fatalf("kvs[0] mismatch")
	}
}

func TestSplitRestKWArgsSentinelAtEnd(t *testing.T) {
	amp := AmpersandSymbol()
	v1 := NewLong(1)
	v2 := NewLong(2)
	extras := []Value{v1, v2, amp}

	rest, kvs := SplitRestKWArgs(extras)

	if len(rest) != 2 {
		t.Fatalf("expected rest len 2, got %d", len(rest))
	}
	if len(kvs) != 0 {
		t.Fatalf("expected empty kvs, got %d elements", len(kvs))
	}
	if !Eq(rest[0], v1) || !Eq(rest[1], v2) {
		t.Fatalf("rest mismatch")
	}
}

func TestSplitRestKWArgsDuplicateSentinelPanics(t *testing.T) {
	amp := AmpersandSymbol()
	extras := []Value{NewLong(1), amp, NewKeyword("a"), amp, NewKeyword("b")}

	assertPanics(t, func() {
		SplitRestKWArgs(extras)
	})
}

func TestStripLeadingAmpersand(t *testing.T) {
	amp := AmpersandSymbol()
	kTarget := NewKeyword("target")
	kBuf := NewKeyword("buffer-size")

	// With leading ampersand
	kvs1 := []Value{amp, kTarget, NewKeyword("vector"), kBuf, NewLong(10)}
	result1 := StripLeadingAmpersand(kvs1)
	if len(result1) != 4 {
		t.Fatalf("expected len 4 after strip, got %d", len(result1))
	}
	if !Eq(result1[0], kTarget) {
		t.Fatalf("first element should be kTarget")
	}

	// Without leading ampersand
	kvs2 := []Value{kTarget, NewKeyword("vector"), kBuf, NewLong(10)}
	result2 := StripLeadingAmpersand(kvs2)
	if len(result2) != 4 {
		t.Fatalf("expected len 4 when no strip needed, got %d", len(result2))
	}
	if !Eq(result2[0], kTarget) {
		t.Fatalf("should return same slice when no ampersand")
	}

	// Empty
	result3 := StripLeadingAmpersand(nil)
	if result3 != nil {
		t.Fatalf("expected nil for nil input")
	}

	result4 := StripLeadingAmpersand([]Value{})
	if len(result4) != 0 {
		t.Fatalf("expected empty slice for empty input")
	}

	// Only ampersand
	result5 := StripLeadingAmpersand([]Value{amp})
	if len(result5) != 0 {
		t.Fatalf("expected empty slice after stripping sole ampersand")
	}
}

func TestKWGetLooksUpPairsWithoutMap(t *testing.T) {
	kTarget := NewKeyword("target")
	kBuf := NewKeyword("buffer-size")
	kvs := []Value{kTarget, NewKeyword("vector"), kBuf, NewLong(10)}
	if got := KWGet(kvs, kTarget, NilValue); !Eq(got, NewKeyword("vector")) {
		t.Fatalf("target => %v", got)
	}
	if got := KWGet(kvs, kBuf, NilValue); !Eq(got, NewLong(10)) {
		t.Fatalf("buffer-size => %v", got)
	}
	if got := KWGet(kvs, NewKeyword("missing"), NewLong(-1)); !Eq(got, NewLong(-1)) {
		t.Fatalf("missing => %v", got)
	}
}

func TestKWGetLastDuplicateWins(t *testing.T) {
	k := NewKeyword("c")
	kvs := []Value{k, NewLong(1), k, NewLong(9)}
	if got := KWGet(kvs, k, NilValue); !Eq(got, NewLong(9)) {
		t.Fatalf("last wins => %v", got)
	}
}

func TestKWGetEmpty(t *testing.T) {
	if got := KWGet(nil, NewKeyword("a"), NewLong(3)); !Eq(got, NewLong(3)) {
		t.Fatalf("empty => %v", got)
	}
}

func TestCheckKWArgsOddPanics(t *testing.T) {
	assertPanics(t, func() {
		CheckKWArgs([]Value{NewKeyword("a")})
	})
	assertPanics(t, func() {
		KWGet([]Value{NewKeyword("a")}, NewKeyword("a"), NilValue)
	})
}

func TestKWGetNumericKeyEq(t *testing.T) {
	kvs := []Value{NewLong(1), NewKeyword("yes")}
	if got := KWGet(kvs, NewDouble(1), NilValue); !Eq(got, NewKeyword("yes")) {
		t.Fatalf("1 vs 1.0 key => %v", got)
	}
}
