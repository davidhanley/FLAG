package runtime

import "testing"

func longsVector(n int) Value {
	vals := make([]Value, n)
	for i := 0; i < n; i++ {
		vals[i] = NewLong(int64(i))
	}
	return NewVector(vals...)
}

func assertVectorLongs(t *testing.T, v Value, n int) {
	t.Helper()
	if !isType[*vectorImpl](v) {
		t.Fatalf("expected vector, got %s", TypeOf(v))
	}
	if v.VectorLen() != n {
		t.Fatalf("len %d want %d", v.VectorLen(), n)
	}
	for i := 0; i < n; i++ {
		if VectorGet(v, i).Long() != int64(i) {
			t.Fatalf("index %d: %s", i, VectorGet(v, i))
		}
	}
}

func TestPersistentVectorSmallAndTail(t *testing.T) {
	for _, n := range []int{0, 1, 31, 32, 33, 40} {
		v := longsVector(n)
		assertVectorLongs(t, v, n)
		if n > 0 && VectorGet(v, n-1).Long() != int64(n-1) {
			t.Fatalf("last of %d", n)
		}
	}
	empty := NewVector()
	if empty.String() != "| |" || empty.VectorLen() != 0 {
		t.Fatalf("empty: %s", empty)
	}
	if First(empty) != NilValue || Last(empty) != NilValue {
		t.Fatal("empty first/last")
	}
}

func TestPersistentVectorTreeAndRootOverflow(t *testing.T) {
	for _, n := range []int{1024, 1025, 1056, 1057} {
		v := longsVector(n)
		assertVectorLongs(t, v, n)
	}
	v := longsVector(1056)
	if v.vectorTree().tree.shift != 5 {
		t.Fatalf("shift at 1056 (full tail, no overflow yet): %d", v.vectorTree().tree.shift)
	}
	v = VectorAppend(v, NewLong(1056))
	if v.vectorTree().tree.shift != 10 {
		t.Fatalf("expected shift 10 after root overflow, got %d", v.vectorTree().tree.shift)
	}
	v32 := longsVector(32)
	if v32.vectorTree().tree.shift != 5 {
		t.Fatalf("shift at 32: %d", v32.vectorTree().tree.shift)
	}
}

func TestPersistentVectorAssocSharesAndLeavesOriginal(t *testing.T) {
	orig := longsVector(40)
	tail := VectorAssoc(orig, 39, NewKeyword("tail"))
	if orig.vectorTree().tree.root != tail.vectorTree().tree.root {
		t.Fatal("assoc in tail should share root")
	}
	if VectorGet(orig, 39).Long() != 39 {
		t.Fatal("original tail mutated")
	}
	if !Eq(VectorGet(tail, 39), NewKeyword("tail")) {
		t.Fatal("tail assoc")
	}

	tree := VectorAssoc(orig, 0, NewKeyword("head"))
	if orig.vectorTree().tree.root == tree.vectorTree().tree.root {
		t.Fatal("assoc in tree should copy root")
	}
	if VectorGet(orig, 0).Long() != 0 {
		t.Fatal("original head mutated")
	}
	if !Eq(VectorGet(tree, 0), NewKeyword("head")) || VectorGet(tree, 1).Long() != 1 {
		t.Fatal("tree assoc")
	}
	assertVectorLongs(t, orig, 40)
}

func TestPersistentVectorAppendPopRestDrop(t *testing.T) {
	v := longsVector(32)
	appended := VectorAppend(v, NewLong(32))
	assertVectorLongs(t, v, 32)
	assertVectorLongs(t, appended, 33)

	popped := VectorPop(appended)
	assertVectorLongs(t, popped, 32)
	if !Eq(popped, v) {
		t.Fatal("pop after append of 33 should match 32-vector")
	}

	one := VectorPop(NewVector(NewLong(1)))
	if one.VectorLen() != 0 {
		t.Fatal("pop to empty")
	}
	assertPanics(t, func() { VectorPop(NewVector()) })

	rest := VectorRest(longsVector(5))
	if rest.VectorLen() != 4 || VectorGet(rest, 0).Long() != 1 {
		t.Fatalf("rest: %s", rest)
	}
	if !isType[*vectorImpl](rest) {
		t.Fatal("rest should stay a vector")
	}
	assocRest := VectorAssoc(rest, 0, NewKeyword("x"))
	if VectorGet(assocRest, 0).String() != ":x" {
		t.Fatal("assoc rest")
	}
	if VectorGet(longsVector(5), 1).Long() != 1 {
		t.Fatal("rest assoc mutated source of a fresh vector")
	}
	src := longsVector(5)
	_ = VectorAssoc(VectorRest(src), 0, NewKeyword("x"))
	assertVectorLongs(t, src, 5)

	dropped := src.impl.drop(src, 3)
	if dropped.VectorLen() != 2 || VectorGet(dropped, 0).Long() != 3 {
		t.Fatalf("drop: %s", dropped)
	}
	if src.impl.drop(src, 5).VectorLen() != 0 {
		t.Fatal("drop all")
	}
}

func TestPersistentVectorEqHashPeekPop(t *testing.T) {
	a := longsVector(40)
	b := longsVector(40)
	if !Eq(a, b) {
		t.Fatal("equal vectors")
	}
	if Hash(a) != Hash(b) {
		t.Fatal("equal hashes")
	}
	if Eq(a, VectorAssoc(b, 7, NewLong(0))) {
		t.Fatal("different after assoc")
	}
	if Peek(a).Long() != 39 {
		t.Fatal("peek")
	}
	p := Pop(a)
	assertVectorLongs(t, p, 39)
	assertVectorLongs(t, a, 40)
}

func TestPersistentVectorTransientLarge(t *testing.T) {
	orig := longsVector(40)
	tr := Transient(orig)
	ConjBang(tr, NewLong(40))
	AssocBang(tr, NewLong(0), NewKeyword("z"))
	AssocBang(tr, NewLong(32), NewKeyword("leaf"))
	if Count(tr) != 41 {
		t.Fatalf("count %d", Count(tr))
	}
	if !Eq(Nth(tr, NewLong(0)), NewKeyword("z")) {
		t.Fatal("nth 0")
	}
	frozen := PersistentBang(tr)
	if VectorGet(frozen, 40).Long() != 40 {
		t.Fatal("conj! 40")
	}
	if !Eq(VectorGet(frozen, 32), NewKeyword("leaf")) {
		t.Fatal("assoc! in tree")
	}
	assertVectorLongs(t, orig, 40)
	assertPanics(t, func() { Count(tr) })

	big := Transient(NewVector())
	for i := 0; i < 1057; i++ {
		ConjBang(big, NewLong(int64(i)))
	}
	PopBang(big)
	got := PersistentBang(big)
	assertVectorLongs(t, got, 1056)
}

func TestTransientFromVectorRestCopiesView(t *testing.T) {
	src := longsVector(5)
	rest := VectorRest(src)
	tr := Transient(rest)
	ConjBang(tr, NewLong(99))
	frozen := PersistentBang(tr)
	if frozen.VectorLen() != 5 || VectorGet(frozen, 0).Long() != 1 || VectorGet(frozen, 4).Long() != 99 {
		t.Fatalf("rest transient: %s", frozen)
	}
	assertVectorLongs(t, src, 5)
}
