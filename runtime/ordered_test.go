package runtime

import "testing"

func TestOrderedMapAssocGetSeq(t *testing.T) {
	m := NewOrderedMap()
	if !isOrdered(m) || TypeOf(m).String() != ":map" || m.MapLen() != 0 {
		t.Fatalf("empty ordered-map: %#v type=%s len=%d", m.impl, TypeOf(m), m.MapLen())
	}
	m = Assoc(m, NewKeyword("b"), NewLong(2), NewKeyword("a"), NewLong(1), NewKeyword("c"), NewLong(3))
	if m.MapLen() != 3 {
		t.Fatalf("len %d", m.MapLen())
	}
	if got := Get(m, NewKeyword("a")); got.Long() != 1 {
		t.Fatalf("get :a: %s", got)
	}
	keys := Keys(m)
	if keys.ArrayLen() != 3 || keys.arrayItems()[0].String() != ":b" || keys.arrayItems()[1].String() != ":a" || keys.arrayItems()[2].String() != ":c" {
		t.Fatalf("keys insertion order: %s", keys)
	}
	if got := m.String(); got != "{:b 2 :a 1 :c 3}" {
		t.Fatalf("string %q", got)
	}
	hash := NewMap(NewKeyword("b"), NewLong(2), NewKeyword("a"), NewLong(1), NewKeyword("c"), NewLong(3))
	if !Eq(m, hash) {
		t.Fatalf("ordered should = hash-map: %s vs %s", m, hash)
	}
	if Hash(m) != Hash(hash) {
		t.Fatalf("hash mismatch %d vs %d", Hash(m), Hash(hash))
	}
}

func TestOrderedMapDissocReplaceKeepPosition(t *testing.T) {
	m := NewOrderedMap(NewKeyword("a"), NewLong(1), NewKeyword("b"), NewLong(2), NewKeyword("c"), NewLong(3))
	m2 := Dissoc(m, NewKeyword("b"))
	if m.MapLen() != 3 {
		t.Fatalf("persistent: orig len %d", m.MapLen())
	}
	if m2.MapLen() != 2 || Contains(m2, NewKeyword("b")) {
		t.Fatalf("dissoc :b: %s", m2)
	}
	if Keys(m2).arrayItems()[0].String() != ":a" || Keys(m2).arrayItems()[1].String() != ":c" {
		t.Fatalf("dissoc keeps neighbors: %s", Keys(m2))
	}
	m3 := Assoc(m, NewKeyword("a"), NewLong(99))
	if Get(m3, NewKeyword("a")).Long() != 99 || Get(m, NewKeyword("a")).Long() != 1 {
		t.Fatalf("replace: %s / orig %s", m3, m)
	}
	if Keys(m3).arrayItems()[0].String() != ":a" {
		t.Fatalf("replace keeps first position: %s", Keys(m3))
	}
	empty := Dissoc(m, NewKeyword("a"), NewKeyword("b"), NewKeyword("c"))
	if empty.MapLen() != 0 || !isOrdered(empty) {
		t.Fatalf("empty after dissoc: %s", empty)
	}
	same := Dissoc(m, NewKeyword("z"))
	if same.MapLen() != 3 {
		t.Fatalf("missing key dissoc")
	}
}

func TestOrderedMapCtorLastValueWins(t *testing.T) {
	m := NewOrderedMap(NewKeyword("a"), NewLong(1), NewKeyword("b"), NewLong(2), NewKeyword("a"), NewLong(3))
	if m.MapLen() != 2 || Get(m, NewKeyword("a")).Long() != 3 {
		t.Fatalf("dup key: %s", m)
	}
	keys := Keys(m)
	if keys.ArrayLen() != 2 || keys.arrayItems()[0].String() != ":a" || keys.arrayItems()[1].String() != ":b" {
		t.Fatalf("first insertion kept: %s", keys)
	}
}

func TestOrderedMapManyKeys(t *testing.T) {
	m := NewOrderedMap()
	for i := 0; i < 200; i++ {
		k := NewLong(int64(i))
		m = Assoc(m, k, k)
	}
	if m.MapLen() != 200 {
		t.Fatalf("len %d", m.MapLen())
	}
	keys := Keys(m)
	for i := 0; i < 200; i++ {
		k := NewLong(int64(i))
		if !Contains(m, k) || !Eq(Get(m, k), k) {
			t.Fatalf("missing %d", i)
		}
		if keys.arrayItems()[i].Long() != int64(i) {
			t.Fatalf("key %d at %d", keys.arrayItems()[i].Long(), i)
		}
	}
	for i := 0; i < 200; i += 2 {
		m = Dissoc(m, NewLong(int64(i)))
	}
	if m.MapLen() != 100 {
		t.Fatalf("after even dissoc len %d", m.MapLen())
	}
	if Contains(m, NewLong(0)) || !Contains(m, NewLong(1)) {
		t.Fatalf("parity after dissoc")
	}
	keys = Keys(m)
	if keys.arrayItems()[0].Long() != 1 || keys.arrayItems()[99].Long() != 199 {
		t.Fatalf("odd keys remain in order: first=%s last=%s", keys.arrayItems()[0], keys.arrayItems()[99])
	}
}

func TestOrderedMapNilKey(t *testing.T) {
	m := NewOrderedMap(NilValue, NewLong(1), NewKeyword("a"), NewLong(2))
	if m.MapLen() != 2 || Get(m, NilValue).Long() != 1 {
		t.Fatalf("nil key: %s", m)
	}
	if Keys(m).arrayItems()[0].impl != NilValue.impl {
		t.Fatalf("nil first: %s", Keys(m))
	}
	m = Dissoc(m, NilValue)
	if m.MapLen() != 1 || Contains(m, NilValue) {
		t.Fatalf("dissoc nil: %s", m)
	}
}

func TestOrderedSetConjSeqEq(t *testing.T) {
	s := NewOrderedSet(NewLong(3), NewLong(1), NewLong(2), NewLong(1))
	if !isOrdered(s) || TypeOf(s).String() != ":set" || s.SetLen() != 3 {
		t.Fatalf("ordered-set %#v %s len=%d", s.impl, TypeOf(s), s.SetLen())
	}
	if got := s.String(); got != "#{3 1 2}" {
		t.Fatalf("string %q", got)
	}
	hash := NewSet(NewLong(1), NewLong(2), NewLong(3))
	if !Eq(s, hash) {
		t.Fatalf("ordered-set should = hash-set")
	}
	if Hash(s) != Hash(hash) {
		t.Fatalf("set hash mismatch")
	}
	s2 := Conj(s, NewLong(0))
	if s.SetLen() != 3 || s2.SetLen() != 4 {
		t.Fatalf("persistent conj")
	}
	if First(s2).Long() != 3 {
		t.Fatalf("first of ordered-set %s", First(s2))
	}
	if First(s2).Long() == 0 {
		t.Fatalf("new member should append, not prepend")
	}
	vals := s2.SetValues()
	if vals[3].Long() != 0 {
		t.Fatalf("conj appends: %v", vals)
	}
}

func TestOrderedSetAlgebra(t *testing.T) {
	a := NewOrderedSet(NewLong(1), NewLong(2))
	b := NewSet(NewLong(2), NewLong(3))
	u := Union(a, b)
	if !isOrdered(u) || !Eq(u, NewSet(NewLong(1), NewLong(2), NewLong(3))) {
		t.Fatalf("union first ordered: %s ordered=%v", u, isOrdered(u))
	}
	if First(u).Long() != 1 {
		t.Fatalf("union keeps first insertion: %s", u)
	}
	inter := Intersection(a, b)
	if !isOrdered(inter) || !Eq(inter, NewSet(NewLong(2))) {
		t.Fatalf("intersection %s", inter)
	}
	diff := Difference(a, b)
	if !isOrdered(diff) || !Eq(diff, NewSet(NewLong(1))) {
		t.Fatalf("difference %s", diff)
	}
	if !Subset(a, Union(a, b)) {
		t.Fatalf("subset")
	}
	if !Disjoint(NewOrderedSet(NewLong(1)), NewSet(NewLong(2))) {
		t.Fatalf("disjoint")
	}
	hashFirst := Union(b, a)
	if isOrdered(hashFirst) {
		t.Fatalf("union first hash is not ordered: %s", hashFirst)
	}
}

func TestOrderedSetSelect(t *testing.T) {
	s := NewOrderedSet(NewLong(1), NewLong(2), NewLong(3), NewLong(4))
	got := SetSelect(NewFunction(evenQ), s)
	if !isOrdered(got) || !Eq(got, NewSet(NewLong(2), NewLong(4))) {
		t.Fatalf("select even %s", got)
	}
	vals := got.SetValues()
	if len(vals) != 2 || vals[0].Long() != 2 || vals[1].Long() != 4 {
		t.Fatalf("select keeps insertion: %v", vals)
	}
}

func TestOrderedMapConjAndApply(t *testing.T) {
	m := NewOrderedMap(NewKeyword("a"), NewLong(10))
	m = Conj(m, NewArray(NewKeyword("b"), NewLong(20)))
	if Get(m, NewKeyword("b")).Long() != 20 {
		t.Fatalf("conj pair %s", m)
	}
	if Call1(m, NewKeyword("a")).Long() != 10 {
		t.Fatalf("map apply")
	}
	s := NewOrderedSet(NewLong(5))
	if Call1(s, NewLong(5)).Long() != 5 {
		t.Fatalf("set apply member")
	}
	if !IsNil(Call1(s, NewLong(6))) {
		t.Fatalf("set apply missing")
	}
}

func TestOrderedQ(t *testing.T) {
	if !isOrdered(NewOrderedMap()) || !isOrdered(NewOrderedSet()) {
		t.Fatalf("ordered? true")
	}
	if isOrdered(NewMap()) || isOrdered(NewSet()) || isOrdered(NewSortedMap()) || isOrdered(NewLong(1)) {
		t.Fatalf("ordered? false")
	}
	if isSorted(NewOrderedMap()) || isSorted(NewOrderedSet()) {
		t.Fatalf("ordered is not sorted?")
	}
}

func TestOrderedMapOddPairsPanic(t *testing.T) {
	assertPanics(t, func() { NewOrderedMap(NewLong(1)) })
}
