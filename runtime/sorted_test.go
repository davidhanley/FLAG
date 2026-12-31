package runtime

import "testing"

func TestSortedMapAssocGetSeq(t *testing.T) {
	m := NewSortedMap()
	if !isSorted(m) || TypeOf(m).String() != ":map" || m.MapLen() != 0 {
		t.Fatalf("empty sorted-map: %#v type=%s len=%d", m.impl, TypeOf(m), m.MapLen())
	}
	m = Assoc(m, NewLong(2), NewKeyword("b"), NewLong(1), NewKeyword("a"), NewLong(3), NewKeyword("c"))
	if m.MapLen() != 3 {
		t.Fatalf("len %d", m.MapLen())
	}
	if got := Get(m, NewLong(1)); !Eq(got, NewKeyword("a")) {
		t.Fatalf("get 1: %s", got)
	}
	keys := Keys(m)
	if keys.ArrayLen() != 3 || keys.arrayItems()[0].Long() != 1 || keys.arrayItems()[2].Long() != 3 {
		t.Fatalf("keys in order: %s", keys)
	}
	if got := m.String(); got != "{1 :a 2 :b 3 :c}" {
		t.Fatalf("string %q", got)
	}
	hash := NewMap(NewLong(1), NewKeyword("a"), NewLong(2), NewKeyword("b"), NewLong(3), NewKeyword("c"))
	if !Eq(m, hash) {
		t.Fatalf("sorted should = hash-map: %s vs %s", m, hash)
	}
	if Hash(m) != Hash(hash) {
		t.Fatalf("hash mismatch %d vs %d", Hash(m), Hash(hash))
	}
}

func TestSortedMapDissocAndReplace(t *testing.T) {
	m := NewSortedMap(NewLong(1), NewLong(10), NewLong(2), NewLong(20), NewLong(3), NewLong(30))
	m2 := Dissoc(m, NewLong(2))
	if m.MapLen() != 3 {
		t.Fatalf("persistent: orig len %d", m.MapLen())
	}
	if m2.MapLen() != 2 || Contains(m2, NewLong(2)) {
		t.Fatalf("dissoc 2: %s", m2)
	}
	if Get(m, NewLong(2)).Long() != 20 {
		t.Fatalf("orig still has 2")
	}
	m3 := Assoc(m, NewLong(2), NewLong(99))
	if Get(m3, NewLong(2)).Long() != 99 || Get(m, NewLong(2)).Long() != 20 {
		t.Fatalf("replace: %s / orig %s", m3, m)
	}
	empty := Dissoc(m, NewLong(1), NewLong(2), NewLong(3))
	if empty.MapLen() != 0 || !isSorted(empty) {
		t.Fatalf("empty after dissoc: %s", empty)
	}
	same := Dissoc(m, NewLong(99))
	if same.MapLen() != 3 {
		t.Fatalf("missing key dissoc")
	}
}

func TestSortedMapManyKeys(t *testing.T) {
	m := NewSortedMap()
	for i := 0; i < 200; i++ {
		k := NewLong(int64((i * 37) % 200))
		m = Assoc(m, k, k)
	}
	if m.MapLen() != 200 {
		t.Fatalf("len %d", m.MapLen())
	}
	for i := 0; i < 200; i++ {
		k := NewLong(int64(i))
		if !Contains(m, k) || !Eq(Get(m, k), k) {
			t.Fatalf("missing %d", i)
		}
	}
	keys := Keys(m)
	for i := 0; i < 200; i++ {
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
		t.Fatalf("parity after dissoc: %s", m)
	}
}

func TestSortedMapKeywordKeys(t *testing.T) {
	m := NewSortedMap(NewKeyword("b"), NewLong(2), NewKeyword("a"), NewLong(1))
	if got := m.String(); got != "{:a 1 :b 2}" {
		t.Fatalf("keyword order %q", got)
	}
	if Compare(NewKeyword("a"), NewKeyword("b")).Long() != -1 {
		t.Fatalf("keyword compare")
	}
}

func TestSortedMapByDescending(t *testing.T) {
	gt := NewFunction(FnGt)
	m := NewSortedMapBy(gt, NewLong(1), NewKeyword("a"), NewLong(2), NewKeyword("b"))
	keys := Keys(m)
	if keys.ArrayLen() != 2 || keys.arrayItems()[0].Long() != 2 || keys.arrayItems()[1].Long() != 1 {
		t.Fatalf("sorted-map-by > keys %s", keys)
	}
}

func TestSortedSetConjSeqEq(t *testing.T) {
	s := NewSortedSet(NewLong(3), NewLong(1), NewLong(2), NewLong(1))
	if !isSorted(s) || TypeOf(s).String() != ":set" || s.SetLen() != 3 {
		t.Fatalf("sorted-set %#v %s len=%d", s.impl, TypeOf(s), s.SetLen())
	}
	if got := s.String(); got != "#{1 2 3}" {
		t.Fatalf("string %q", got)
	}
	hash := NewSet(NewLong(1), NewLong(2), NewLong(3))
	if !Eq(s, hash) {
		t.Fatalf("sorted-set should = hash-set")
	}
	if Hash(s) != Hash(hash) {
		t.Fatalf("set hash mismatch")
	}
	s2 := Conj(s, NewLong(0))
	if s.SetLen() != 3 || s2.SetLen() != 4 {
		t.Fatalf("persistent conj")
	}
	if First(s2).Long() != 0 {
		t.Fatalf("first of sorted-set %s", First(s2))
	}
}

func TestSortedSetAlgebra(t *testing.T) {
	a := NewSortedSet(NewLong(1), NewLong(2))
	b := NewSet(NewLong(2), NewLong(3))
	u := Union(a, b)
	if !isSorted(u) || !Eq(u, NewSet(NewLong(1), NewLong(2), NewLong(3))) {
		t.Fatalf("union first sorted: %s sorted=%v", u, isSorted(u))
	}
	inter := Intersection(a, b)
	if !isSorted(inter) || !Eq(inter, NewSet(NewLong(2))) {
		t.Fatalf("intersection %s", inter)
	}
	diff := Difference(a, b)
	if !isSorted(diff) || !Eq(diff, NewSet(NewLong(1))) {
		t.Fatalf("difference %s", diff)
	}
	if !Subset(a, Union(a, b)) {
		t.Fatalf("subset")
	}
	if !Disjoint(NewSortedSet(NewLong(1)), NewSet(NewLong(2))) {
		t.Fatalf("disjoint")
	}
}

func evenQ(args ...Value) Value {
	if len(args) != 1 {
		panic("even?")
	}
	return NewBool(args[0].Long()%2 == 0)
}

func TestSortedSetSelect(t *testing.T) {
	s := NewSortedSet(NewLong(1), NewLong(2), NewLong(3), NewLong(4))
	got := SetSelect(NewFunction(evenQ), s)
	if !isSorted(got) || !Eq(got, NewSet(NewLong(2), NewLong(4))) {
		t.Fatalf("select even %s", got)
	}
}

func TestSortedMapConjAndApply(t *testing.T) {
	m := NewSortedMap(NewLong(1), NewLong(10))
	m = Conj(m, NewArray(NewLong(2), NewLong(20)))
	if Get(m, NewLong(2)).Long() != 20 {
		t.Fatalf("conj pair %s", m)
	}
	if Call1(m, NewLong(1)).Long() != 10 {
		t.Fatalf("map apply")
	}
	s := NewSortedSet(NewLong(5))
	if Call1(s, NewLong(5)).Long() != 5 {
		t.Fatalf("set apply member")
	}
	if !IsNil(Call1(s, NewLong(6))) {
		t.Fatalf("set apply missing")
	}
}

func TestSortedQ(t *testing.T) {
	if !isSorted(NewSortedMap()) || !isSorted(NewSortedSet()) {
		t.Fatalf("sorted? true")
	}
	if isSorted(NewMap()) || isSorted(NewSet()) || isSorted(NewLong(1)) {
		t.Fatalf("sorted? false")
	}
}

func TestSortedMapOddPairsPanic(t *testing.T) {
	assertPanics(t, func() { NewSortedMap(NewLong(1)) })
	assertPanics(t, func() { NewSortedMapBy(Value{}) })
}
