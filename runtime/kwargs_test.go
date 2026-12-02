package runtime

import "testing"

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
