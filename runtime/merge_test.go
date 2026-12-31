package runtime

import "testing"

func TestMergeSkipsNilAndOverrides(t *testing.T) {
	if !IsNil(Merge()) {
		t.Fatal("merge of nothing should be nil")
	}
	base := NewMap(NewKeyword("a"), NewLong(1))
	extra := NewMap(NewKeyword("a"), NewLong(2), NewKeyword("c"), NewLong(3))
	got := Merge(base, NilValue, extra)
	if !Eq(got, NewMap(NewKeyword("a"), NewLong(2), NewKeyword("c"), NewLong(3))) {
		t.Fatalf("merge = %s", got.String())
	}
	if !Eq(Keys(got), NewArray(NewKeyword("a"), NewKeyword("c"))) {
		t.Fatalf("keys = %s", Keys(got).String())
	}
}

func TestSelectKeysOmitsMissing(t *testing.T) {
	m := NewMap(NewKeyword("a"), NewLong(1), NewKeyword("b"), NewLong(2))
	got := SelectKeys(m, NewArray(NewKeyword("a"), NewKeyword("z")))
	if !Eq(got, NewMap(NewKeyword("a"), NewLong(1))) {
		t.Fatalf("select-keys = %s", got.String())
	}
	if !Eq(SelectKeys(NilValue, NewArray(NewKeyword("a"))), NewMap()) {
		t.Fatal("select-keys of nil should be empty")
	}
}

func TestLazyChunkBoundary(t *testing.T) {
	n := lazyChunkSize + 5
	i := 0
	list := NewLazyList(func() (Value, bool) {
		if i >= n {
			return Value{}, false
		}
		v := NewLong(int64(i))
		i++
		return v, true
	})
	got := Vec(list)
	if Count(got) != n {
		t.Fatalf("count = %d", Count(got))
	}
	if !Eq(Nth(got, NewLong(0)), NewLong(0)) || !Eq(Nth(got, NewLong(int64(n-1))), NewLong(int64(n-1))) {
		t.Fatalf("ends = %s", got.String())
	}
	if !Eq(First(Rest(list)), NewLong(1)) {
		t.Fatal("rest should see the memoized chunk")
	}
}

func TestKeywordValueLessDoesNotUseColonPrefix(t *testing.T) {
	a := NewKeyword("a")
	b := NewKeyword("b")
	if !valueLess(a, b) || valueLess(b, a) {
		t.Fatal("keyword order should follow the name")
	}
	entries := NewMap(b, NewLong(2), a, NewLong(1)).MapEntries()
	if len(entries) != 2 || !Eq(entries[0].Key, a) || !Eq(entries[1].Key, b) {
		t.Fatalf("entries = %#v", entries)
	}
}
