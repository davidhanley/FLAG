package runtime

import "testing"

func TestTransientArrayRoundTrip(t *testing.T) {
	orig := NewArray(NewLong(1), NewLong(2))
	tr := Transient(orig)
	if !IsTransient(tr) {
		t.Fatal("expected transient")
	}
	if TypeOf(tr).String() != ":transient-array" {
		t.Fatalf("type-of: %s", TypeOf(tr))
	}
	if tr.String() != "#<transient-array>" {
		t.Fatalf("string: %s", tr.String())
	}
	if Count(tr) != 2 {
		t.Fatalf("count: %d", Count(tr))
	}
	got := PersistentBang(tr)
	if !isType[*arrayImpl](got) {
		t.Fatalf("persistent! type: %s", TypeOf(got))
	}
	if !Eq(got, orig) {
		t.Fatalf("round trip: %s", got)
	}
	if !Eq(orig, NewArray(NewLong(1), NewLong(2))) {
		t.Fatal("original array mutated")
	}
	assertPanics(t, func() { Count(tr) })
	assertPanics(t, func() { ConjBang(tr, NewLong(3)) })
	assertPanics(t, func() { PersistentBang(tr) })
}

func TestConjBangMutatesInPlaceAndGrows(t *testing.T) {
	tr := Transient(NewArray())
	if cap := tr.impl.(*transientArrayImpl).data.items; len(cap) != transientArrayMinCap {
		t.Fatalf("empty transient cap: %d", len(cap))
	}
	out := ConjBang(tr)
	if out.impl != tr.impl {
		t.Fatal("zero-arity conj! should return same value")
	}
	out = ConjBang(tr, NewLong(0), NewLong(1), NewLong(2), NewLong(3), NewLong(4),
		NewLong(5), NewLong(6), NewLong(7), NewLong(8), NewLong(9))
	if out.impl != tr.impl {
		t.Fatal("conj! should return the same transient")
	}
	if Count(tr) != 10 {
		t.Fatalf("count after conj!: %d", Count(tr))
	}
	frozen := PersistentBang(tr)
	want := NewArray(NewLong(0), NewLong(1), NewLong(2), NewLong(3), NewLong(4),
		NewLong(5), NewLong(6), NewLong(7), NewLong(8), NewLong(9))
	if !Eq(frozen, want) {
		t.Fatalf("got %s want %s", frozen, want)
	}
	if len(frozen.arrayItems()) != 10 {
		t.Fatalf("persistent array should have no spare cap, got %d", len(frozen.arrayItems()))
	}
}

func TestAssocBangAndPopBang(t *testing.T) {
	tr := Transient(NewArray(NewLong(1), NewLong(2)))
	AssocBang(tr, NewLong(1), NewLong(9))
	AssocBang(tr, NewLong(2), NewLong(3))
	if Count(tr) != 3 {
		t.Fatalf("count after append-at-count: %d", Count(tr))
	}
	assertPanics(t, func() { AssocBang(tr, NewLong(4), NewLong(0)) })
	PopBang(tr)
	frozen := PersistentBang(tr)
	if !Eq(frozen, NewArray(NewLong(1), NewLong(9))) {
		t.Fatalf("got %s", frozen)
	}

	empty := Transient(NewArray())
	assertPanics(t, func() { PopBang(empty) })
}

func TestTransientNthGet(t *testing.T) {
	tr := Transient(NewArray(NewLong(1), NewLong(2), NewLong(3)))
	if Nth(tr, NewLong(1)).Long() != 2 {
		t.Fatal("nth")
	}
	if Get(tr, NewLong(0)).Long() != 1 {
		t.Fatal("get")
	}
	if !IsNil(Get(tr, NewLong(9))) {
		t.Fatal("get missing")
	}
	if Get(tr, NewLong(9), NewKeyword("missing")).String() != ":missing" {
		t.Fatal("get default")
	}
	if Nth(tr, NewLong(9), NewLong(0)).Long() != 0 {
		t.Fatal("nth default")
	}
}

func TestTransientDoesNotShareWithOriginal(t *testing.T) {
	orig := NewArray(NewLong(1), NewLong(2))
	tr := Transient(orig)
	ConjBang(tr, NewLong(3))
	AssocBang(tr, NewLong(0), NewLong(99))
	if !Eq(orig, NewArray(NewLong(1), NewLong(2))) {
		t.Fatalf("original mutated: %s", orig)
	}
	if !Eq(PersistentBang(tr), NewArray(NewLong(99), NewLong(2), NewLong(3))) {
		t.Fatal("transient edits lost")
	}
}

func TestTransientRejectsUnsupported(t *testing.T) {
	assertPanics(t, func() { Transient(NilValue) })
	assertPanics(t, func() { Transient(Transient(NewArray())) })
	assertPanics(t, func() { PersistentBang(NewArray()) })
	assertPanics(t, func() { ConjBang(NewArray(), NewLong(1)) })
	assertPanics(t, func() { AssocBang(NewArray(), NewLong(0), NewLong(1)) })
	assertPanics(t, func() { PopBang(NewArray()) })
	assertPanics(t, func() { Conj(Transient(NewArray()), NewLong(1)) })
	assertPanics(t, func() { Assoc(Transient(NewArray()), NewLong(0), NewLong(1)) })
	assertPanics(t, func() { First(Transient(NewArray(NewLong(1)))) })
	assertPanics(t, func() { Seq(Transient(NewArray(NewLong(1)))) })
}

func TestTransientEqualityAndArity(t *testing.T) {
	a := Transient(NewArray())
	b := Transient(NewArray())
	if Eq(a, b) {
		t.Fatal("distinct transients should not be equal")
	}
	if !Eq(a, a) {
		t.Fatal("transient should equal itself")
	}
	assertPanics(t, func() { FnTransient() })
	assertPanics(t, func() { FnPersistentBang() })
	assertPanics(t, func() { FnConjBang() })
	assertPanics(t, func() { FnAssocBang() })
	assertPanics(t, func() { FnPopBang() })
	assertPanics(t, func() { AssocBang(Transient(NewArray()), NewLong(0)) })
}

func TestIntoArrayUsesTransient(t *testing.T) {
	orig := NewArray(NewLong(1), NewLong(2))
	got := Into(orig, NewArray(NewLong(3), NewLong(4)))
	if !Eq(got, NewArray(NewLong(1), NewLong(2), NewLong(3), NewLong(4))) {
		t.Fatalf("into: %s", got)
	}
	if !Eq(orig, NewArray(NewLong(1), NewLong(2))) {
		t.Fatalf("into mutated source: %s", orig)
	}
	if !Eq(Into(NewArray(), NewArray()), NewArray()) {
		t.Fatal("into empty")
	}
}

func TestConjBangAfterPersistentIdentityArity(t *testing.T) {
	tr := Transient(NewArray(NewLong(1)))
	PersistentBang(tr)
	got := ConjBang(tr)
	if got.impl != tr.impl {
		t.Fatal("zero-arity conj! after persistent! should still return coll")
	}
}

func TestTransientListRoundTrip(t *testing.T) {
	orig := NewList(NewLong(1), NewLong(2), NewLong(3))
	tr := Transient(orig)
	if !IsTransient(tr) {
		t.Fatal("expected transient")
	}
	if TypeOf(tr).String() != ":transient-list" {
		t.Fatalf("type-of: %s", TypeOf(tr))
	}
	if tr.String() != "#<transient-list>" {
		t.Fatalf("string: %s", tr.String())
	}
	if Count(tr) != 3 {
		t.Fatalf("count: %d", Count(tr))
	}
	got := PersistentBang(tr)
	if !isType[*listImpl](got) {
		t.Fatalf("persistent! type: %s", TypeOf(got))
	}
	if !Eq(got, orig) {
		t.Fatalf("round trip: %s", got)
	}
	assertPanics(t, func() { Count(tr) })
	assertPanics(t, func() { ConjBang(tr, NewLong(0)) })
}

func TestTransientListConjPrependsAndPopDropsFirst(t *testing.T) {
	orig := NewList(NewLong(1), NewLong(2))
	tr := Transient(orig)
	out := ConjBang(tr, NewLong(0), NewLong(-1))
	if out.impl != tr.impl {
		t.Fatal("conj! should return the same transient")
	}
	if Count(tr) != 4 {
		t.Fatalf("count: %d", Count(tr))
	}
	if SlowNth(tr, NewLong(0)).Long() != -1 {
		t.Fatal("conj! should prepend last item first")
	}
	assertPanics(t, func() { Nth(tr, NewLong(0)) })
	assertPanics(t, func() { AssocBang(tr, NewLong(0), NewLong(9)) })
	PopBang(tr)
	frozen := PersistentBang(tr)
	if !Eq(frozen, NewList(NewLong(0), NewLong(1), NewLong(2))) {
		t.Fatalf("got %s", frozen)
	}
	if !Eq(orig, NewList(NewLong(1), NewLong(2))) {
		t.Fatalf("original list mutated: %s", orig)
	}

	empty := Transient(NewList())
	assertPanics(t, func() { PopBang(empty) })
	if !Eq(PersistentBang(ConjBang(Transient(NewList()), NewLong(1))), NewList(NewLong(1))) {
		t.Fatal("conj! onto empty list")
	}
}

func TestTransientVectorRoundTrip(t *testing.T) {
	orig := NewVector(NewLong(1), NewLong(2))
	tr := Transient(orig)
	if !IsTransient(tr) {
		t.Fatal("expected transient")
	}
	if TypeOf(tr).String() != ":transient-vector" {
		t.Fatalf("type-of: %s", TypeOf(tr))
	}
	if tr.String() != "#<transient-vector>" {
		t.Fatalf("string: %s", tr.String())
	}
	if Count(tr) != 2 {
		t.Fatalf("count: %d", Count(tr))
	}
	ConjBang(tr, NewLong(3))
	AssocBang(tr, NewLong(0), NewLong(9))
	if Nth(tr, NewLong(1)).Long() != 2 {
		t.Fatal("nth")
	}
	if Get(tr, NewLong(2)).Long() != 3 {
		t.Fatal("get")
	}
	PopBang(tr)
	frozen := PersistentBang(tr)
	if !isType[*vectorImpl](frozen) {
		t.Fatalf("persistent! type: %s", TypeOf(frozen))
	}
	if !Eq(frozen, NewVector(NewLong(9), NewLong(2))) {
		t.Fatalf("got %s", frozen)
	}
	if !Eq(orig, NewVector(NewLong(1), NewLong(2))) {
		t.Fatalf("original mutated: %s", orig)
	}
	assertPanics(t, func() { Count(tr) })
	assertPanics(t, func() { ConjBang(tr, NewLong(4)) })
	empty := Transient(NewVector())
	assertPanics(t, func() { PopBang(empty) })
}

func TestVectorAppendDoesNotMutateOriginal(t *testing.T) {
	original := NewVector(NewLong(1), NewLong(2))
	appended := VectorAppend(original, NewLong(3))
	if !Eq(original, NewVector(NewLong(1), NewLong(2))) {
		t.Fatalf("original mutated: %s", original)
	}
	if !Eq(appended, NewVector(NewLong(1), NewLong(2), NewLong(3))) {
		t.Fatalf("appended: %s", appended)
	}
}

func TestIntoVectorUsesTransient(t *testing.T) {
	orig := NewVector(NewLong(1), NewLong(2))
	got := Into(orig, NewArray(NewLong(3), NewLong(4)))
	if !Eq(got, NewVector(NewLong(1), NewLong(2), NewLong(3), NewLong(4))) {
		t.Fatalf("into vector: %s", got)
	}
	if !Eq(orig, NewVector(NewLong(1), NewLong(2))) {
		t.Fatalf("into mutated source: %s", orig)
	}
}

func TestIntoListUsesTransient(t *testing.T) {
	orig := NewList(NewLong(1))
	got := Into(orig, NewArray(NewLong(2), NewLong(3)))
	if !Eq(got, NewList(NewLong(3), NewLong(2), NewLong(1))) {
		t.Fatalf("into list: %s", got)
	}
	if !Eq(orig, NewList(NewLong(1))) {
		t.Fatalf("into mutated source: %s", orig)
	}
	if !Eq(Into(NewList(), NewArray(NewLong(1), NewLong(2))), NewList(NewLong(2), NewLong(1))) {
		t.Fatal("into empty list")
	}
}

func TestTransientMapRoundTripAndAssoc(t *testing.T) {
	orig := NewMap(NewKeyword("a"), NewLong(1), NewKeyword("b"), NewLong(2))
	tr := Transient(orig)
	if TypeOf(tr).String() != ":transient-map" {
		t.Fatalf("type-of: %s", TypeOf(tr))
	}
	if tr.String() != "#<transient-map>" {
		t.Fatalf("string: %s", tr.String())
	}
	if Count(tr) != 2 {
		t.Fatalf("count: %d", Count(tr))
	}
	if Get(tr, NewKeyword("a")).Long() != 1 {
		t.Fatal("get")
	}
	if !Contains(tr, NewKeyword("b")) {
		t.Fatal("contains?")
	}
	AssocBang(tr, NewKeyword("b"), NewLong(9), NewKeyword("c"), NewLong(3))
	DissocBang(tr, NewKeyword("a"))
	if Count(tr) != 2 {
		t.Fatalf("count after edits: %d", Count(tr))
	}
	frozen := PersistentBang(tr)
	if !isMap(frozen) {
		t.Fatalf("persistent! type: %s", TypeOf(frozen))
	}
	if !Eq(frozen, NewMap(NewKeyword("b"), NewLong(9), NewKeyword("c"), NewLong(3))) {
		t.Fatalf("got %s", frozen)
	}
	if !Eq(orig, NewMap(NewKeyword("a"), NewLong(1), NewKeyword("b"), NewLong(2))) {
		t.Fatalf("original mutated: %s", orig)
	}
	assertPanics(t, func() { Count(tr) })
	assertPanics(t, func() { AssocBang(tr, NewKeyword("x"), NewLong(1)) })
	assertPanics(t, func() { DissocBang(tr, NewKeyword("b")) })
}

func TestTransientMapPromotesAtNineKeys(t *testing.T) {
	eight := Transient(NewMap())
	for i := 0; i < arrayMapMax; i++ {
		AssocBang(eight, NewLong(int64(i)), NewLong(int64(i)))
	}
	frozenEight := PersistentBang(eight)
	if !isType[*arrayMapImpl](frozenEight) {
		t.Fatal("8 keys should stay array-map")
	}
	nine := Transient(NewMap())
	for i := 0; i < arrayMapMax+1; i++ {
		AssocBang(nine, NewLong(int64(i)), NewLong(int64(i)))
	}
	frozen := PersistentBang(nine)
	if !isType[*mapImpl](frozen) {
		t.Fatalf("9 keys should be HAMT, got %s", TypeOf(frozen))
	}
	if Count(frozen) != 9 {
		t.Fatalf("count: %d", Count(frozen))
	}
	if Get(frozen, NewLong(8)).Long() != 8 || Get(frozen, NewLong(0)).Long() != 0 {
		t.Fatal("promoted lookup")
	}
}

func TestTransientMapConjPairsAndMaps(t *testing.T) {
	tr := Transient(NewMap())
	ConjBang(tr, NewArray(NewKeyword("a"), NewLong(1)), NewMap(NewKeyword("b"), NewLong(2)))
	frozen := PersistentBang(tr)
	if !Eq(frozen, NewMap(NewKeyword("a"), NewLong(1), NewKeyword("b"), NewLong(2))) {
		t.Fatalf("conj!: %s", frozen)
	}
	assertPanics(t, func() { AssocBang(Transient(NewSet()), NewKeyword("a"), NewLong(1)) })
	assertPanics(t, func() { PopBang(Transient(NewMap())) })
	assertPanics(t, func() { DissocBang(Transient(NewSet()), NewLong(1)) })
}

func TestTransientSetRoundTripConjDisj(t *testing.T) {
	orig := NewSet(NewLong(1), NewLong(2), NewLong(3))
	tr := Transient(orig)
	if TypeOf(tr).String() != ":transient-set" {
		t.Fatalf("type-of: %s", TypeOf(tr))
	}
	if tr.String() != "#<transient-set>" {
		t.Fatalf("string: %s", tr.String())
	}
	if Count(tr) != 3 {
		t.Fatalf("count: %d", Count(tr))
	}
	if !Contains(tr, NewLong(2)) {
		t.Fatal("contains?")
	}
	if Get(tr, NewLong(1)).Long() != 1 {
		t.Fatal("get present")
	}
	if !IsNil(Get(tr, NewLong(9))) {
		t.Fatal("get missing")
	}
	ConjBang(tr, NewLong(4), NewLong(2))
	DisjBang(tr, NewLong(1))
	frozen := PersistentBang(tr)
	if !Eq(frozen, NewSet(NewLong(2), NewLong(3), NewLong(4))) {
		t.Fatalf("got %s", frozen)
	}
	if !Eq(orig, NewSet(NewLong(1), NewLong(2), NewLong(3))) {
		t.Fatalf("original mutated: %s", orig)
	}
	assertPanics(t, func() { Count(tr) })
	assertPanics(t, func() { ConjBang(tr, NewLong(5)) })
	assertPanics(t, func() { DisjBang(tr, NewLong(2)) })
	assertPanics(t, func() { PopBang(Transient(NewSet())) })
	assertPanics(t, func() { DisjBang(Transient(NewMap()), NewKeyword("a")) })
	empty := Transient(NewSet())
	if Count(empty) != 0 {
		t.Fatal("empty set transient")
	}
	if !Eq(PersistentBang(empty), NewSet()) {
		t.Fatal("empty persistent!")
	}
}

func TestIntoMapAndSetUseTransients(t *testing.T) {
	origM := NewMap(NewKeyword("a"), NewLong(1))
	gotM := Into(origM, NewArray(NewArray(NewKeyword("b"), NewLong(2))))
	if !Eq(gotM, NewMap(NewKeyword("a"), NewLong(1), NewKeyword("b"), NewLong(2))) {
		t.Fatalf("into map: %s", gotM)
	}
	if !Eq(origM, NewMap(NewKeyword("a"), NewLong(1))) {
		t.Fatalf("into mutated map: %s", origM)
	}
	origS := NewSet(NewLong(1))
	gotS := Into(origS, NewArray(NewLong(2), NewLong(3)))
	if !Eq(gotS, NewSet(NewLong(1), NewLong(2), NewLong(3))) {
		t.Fatalf("into set: %s", gotS)
	}
	if !Eq(origS, NewSet(NewLong(1))) {
		t.Fatalf("into mutated set: %s", origS)
	}
}

func TestDissocDisjBangZeroArityAfterPersistent(t *testing.T) {
	tm := Transient(NewMap(NewKeyword("a"), NewLong(1)))
	PersistentBang(tm)
	if DissocBang(tm).impl != tm.impl {
		t.Fatal("zero-arity dissoc! after persistent!")
	}
	ts := Transient(NewSet(NewLong(1)))
	PersistentBang(ts)
	if DisjBang(ts).impl != ts.impl {
		t.Fatal("zero-arity disj! after persistent!")
	}
}

func TestTransientStringRoundTripAndConj(t *testing.T) {
	orig := NewString("he")
	tr := Transient(orig)
	if TypeOf(tr).String() != ":transient-string" {
		t.Fatalf("type-of: %s", TypeOf(tr))
	}
	if tr.String() != "#<transient-string>" {
		t.Fatalf("string: %s", tr.String())
	}
	if Count(tr) != 2 {
		t.Fatalf("count: %d", Count(tr))
	}
	ConjBang(tr, NewString("llo"), NewString("!"))
	if Count(tr) != 6 {
		t.Fatalf("count after conj!: %d", Count(tr))
	}
	frozen := PersistentBang(tr)
	if !isType[*stringImpl](frozen) || frozen.StringValue() != "hello!" {
		t.Fatalf("got %s", frozen)
	}
	if orig.StringValue() != "he" {
		t.Fatalf("original mutated: %s", orig)
	}
	assertPanics(t, func() { Count(tr) })
	assertPanics(t, func() { ConjBang(tr, NewString("x")) })
	assertPanics(t, func() { AssocBang(Transient(NewString("")), NewLong(0), NewString("x")) })
	assertPanics(t, func() { PopBang(Transient(NewString("a"))) })
	assertPanics(t, func() { ConjBang(Transient(NewString("")), NewLong(1)) })
	empty := PersistentBang(Transient(NewString("")))
	if empty.StringValue() != "" {
		t.Fatal("empty string transient")
	}
}

func TestTransientStringUnicodeAndInto(t *testing.T) {
	tr := Transient(NewString("é"))
	if Count(tr) != 1 {
		t.Fatalf("rune count: %d", Count(tr))
	}
	ConjBang(tr, NewString("日"))
	if Count(tr) != 2 {
		t.Fatalf("rune count after conj: %d", Count(tr))
	}
	if PersistentBang(tr).StringValue() != "é日" {
		t.Fatal("unicode freeze")
	}
	orig := NewString("pre")
	got := Into(orig, NewArray(NewString("x"), NewString("y")))
	if got.StringValue() != "prexy" {
		t.Fatalf("into string: %s", got)
	}
	if orig.StringValue() != "pre" {
		t.Fatalf("into mutated string: %s", orig)
	}
	if Into(NewString(""), NewString("ab")).StringValue() != "ab" {
		t.Fatal("into \"\" from string seq")
	}
}
