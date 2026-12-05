package runtime

import "testing"

func seqKW(kvs ...Value) []Value {
	out := []Value{AmpersandSymbol()}
	return append(out, kvs...)
}

func withSeqKW(fixed []Value, kvs ...Value) []Value {
	return append(append([]Value{}, fixed...), seqKW(kvs...)...)
}

func posPred(args ...Value) Value {
	return NewBool(args[0].Long() > 0)
}

func evenPred(args ...Value) Value {
	return NewBool(args[0].Long()%2 == 0)
}

func identityFn(args ...Value) Value {
	return args[0]
}

func TestTakeWhileTargets(t *testing.T) {
	src := NewArray(NewLong(1), NewLong(2), NewLong(-1), NewLong(3))
	pred := NewFunction(posPred)
	got := TakeWhile(pred, src)
	if !isType[*arrayImpl](got) || got.String() != "[1 2]" {
		t.Fatalf("default take-while: %s", got)
	}
	got = TakeWhile(pred, src, seqKW(kwSeqTarget, typeVector)...)
	if !Eq(got, NewVector(NewLong(1), NewLong(2))) {
		t.Fatalf("vector: %s", got)
	}
	got = TakeWhile(pred, src, seqKW(kwSeqTarget, typeList)...)
	if !Eq(got, NewList(NewLong(1), NewLong(2))) {
		t.Fatalf("list: %s", got)
	}
	lazy := TakeWhile(pred, src, seqKW(kwSeqTarget, typeLazyList)...)
	if !isType[*lazyListImpl](lazy) || Vec(lazy).String() != "[1 2]" {
		t.Fatalf("lazy: %s", lazy)
	}
	ch := TakeWhile(pred, src, seqKW(kwSeqTarget, typeChannel, kwSeqBufferSize, NewLong(4))...)
	drained := drainMapChannel(t, ch)
	if len(drained) != 2 || drained[0].Long() != 1 || drained[1].Long() != 2 {
		t.Fatalf("channel: %v", drained)
	}
	if TakeWhile(pred, NilValue).String() != "[]" {
		t.Fatalf("nil coll: %s", TakeWhile(pred, NilValue))
	}
	if TakeWhile(pred, NewArray(NewLong(-1))).String() != "[]" {
		t.Fatalf("empty prefix: %s", TakeWhile(pred, NewArray(NewLong(-1))))
	}
	assertPanics(t, func() {
		TakeWhile(pred, src, seqKW(kwSeqBufferSize, NewLong(1))...)
	})
}

func TestFilterAndRemoveTargets(t *testing.T) {
	src := NewArray(NewLong(1), NewLong(2), NewLong(3), NewLong(4))
	even := NewFunction(evenPred)
	got := Filter(even, src)
	if got.String() != "[2 4]" {
		t.Fatalf("filter default: %s", got)
	}
	got = Filter(even, src, seqKW(kwSeqTarget, typeVector)...)
	if !Eq(got, NewVector(NewLong(2), NewLong(4))) {
		t.Fatalf("filter vector: %s", got)
	}
	got = Remove(even, src, seqKW(kwSeqTarget, typeList)...)
	if !Eq(got, NewList(NewLong(1), NewLong(3))) {
		t.Fatalf("remove list: %s", got)
	}
	if Filter(even, NilValue).String() != "[]" {
		t.Fatalf("filter nil: %s", Filter(even, NilValue))
	}
}

func TestKeepAndIndexedTargets(t *testing.T) {
	src := NewArray(NewLong(1), NewLong(2), NewLong(3), NewLong(4))
	keepPos := NewFunction(func(args ...Value) Value {
		if args[0].Long() > 2 {
			return args[0]
		}
		return NilValue
	})
	got := Keep(keepPos, src)
	if got.String() != "[3 4]" {
		t.Fatalf("keep: %s", got)
	}
	got = Keep(keepPos, src, seqKW(kwSeqTarget, typeVector)...)
	if !Eq(got, NewVector(NewLong(3), NewLong(4))) {
		t.Fatalf("keep vector: %s", got)
	}
	idx := NewFunction(func(args ...Value) Value {
		return NewArray(args[0], args[1])
	})
	got = MapIndexed(idx, NewArray(NewLong(1), NewLong(2)), seqKW(kwSeqTarget, typeArray)...)
	if got.String() != "[[0 1] [1 2]]" {
		t.Fatalf("map-indexed: %s", got)
	}
	keepEvenI := NewFunction(func(args ...Value) Value {
		if args[0].Long()%2 == 0 {
			return args[1]
		}
		return NilValue
	})
	got = KeepIndexed(keepEvenI, src, seqKW(kwSeqTarget, typeList)...)
	if !Eq(got, NewList(NewLong(1), NewLong(3))) {
		t.Fatalf("keep-indexed: %s", got)
	}
	if MapIndexed(idx, NewArray()).String() != "[]" {
		t.Fatalf("map-indexed empty: %s", MapIndexed(idx, NewArray()))
	}
}

func TestDistinctFlattenInterposeInterleaveTargets(t *testing.T) {
	got := Distinct(NewArray(NewLong(1), NewLong(2), NewLong(1), NewLong(3)), seqKW(kwSeqTarget, typeVector)...)
	if !Eq(got, NewVector(NewLong(1), NewLong(2), NewLong(3))) {
		t.Fatalf("distinct: %s", got)
	}
	if Distinct(NilValue).String() != "[]" {
		t.Fatalf("distinct nil: %s", Distinct(NilValue))
	}
	nested := NewArray(NewLong(1), NewArray(NewLong(2), NewLong(3)), NewArray(NewArray(NewLong(4)), NewLong(5)))
	got = Flatten(nested)
	if got.String() != "[1 2 3 4 5]" {
		t.Fatalf("flatten: %s", got)
	}
	got = Flatten(nested, seqKW(kwSeqTarget, typeList)...)
	if !Eq(got, NewList(NewLong(1), NewLong(2), NewLong(3), NewLong(4), NewLong(5))) {
		t.Fatalf("flatten list: %s", got)
	}
	if Flatten(NewLong(1)).String() != "[]" {
		t.Fatalf("flatten atom: %s", Flatten(NewLong(1)))
	}
	flat := Flatten(NewArray(NewLong(1), NewSet(NewLong(2)), NewLong(3)))
	if flat.ArrayLen() != 3 || ArrayGet(flat, 0).Long() != 1 || !Eq(ArrayGet(flat, 1), NewSet(NewLong(2))) || ArrayGet(flat, 2).Long() != 3 {
		t.Fatalf("flatten set leaf: %s", flat)
	}
	got = Interpose(NewKeyword("a"), NewArray(NewLong(1), NewLong(2), NewLong(3)), seqKW(kwSeqTarget, typeVector)...)
	if !Eq(got, NewVector(NewLong(1), NewKeyword("a"), NewLong(2), NewKeyword("a"), NewLong(3))) {
		t.Fatalf("interpose: %s", got)
	}
	if Interpose(NewKeyword("a"), NewArray()).String() != "[]" {
		t.Fatalf("interpose empty: %s", Interpose(NewKeyword("a"), NewArray()))
	}
	got = Interleave(withSeqKW([]Value{NewArray(NewLong(1), NewLong(2), NewLong(3)), NewArray(NewKeyword("a"), NewKeyword("b"))}, kwSeqTarget, typeArray)...)
	if got.String() != "[1 :a 2 :b]" {
		t.Fatalf("interleave: %s", got)
	}
	if Interleave().String() != "[]" {
		t.Fatalf("interleave zero: %s", Interleave())
	}
	if Interleave(NewArray(NewLong(1), NewLong(2)), NilValue).String() != "[]" {
		t.Fatalf("interleave nil: %s", Interleave(NewArray(NewLong(1)), NilValue))
	}
}

func TestMapCatAndConcatTargets(t *testing.T) {
	dup := NewFunction(func(args ...Value) Value {
		return NewArray(args[0], Add(args[0], NewLong(10)))
	})
	got := MapCat(dup, NewArray(NewLong(1), NewLong(2)))
	if !isType[*lazyListImpl](got) || Vec(got).String() != "[1 11 2 12]" {
		t.Fatalf("mapcat default lazy: %s", got)
	}
	got = MapCat(dup, withSeqKW([]Value{NewArray(NewLong(1), NewLong(2))}, kwSeqTarget, typeVector)...)
	if !Eq(got, NewVector(NewLong(1), NewLong(11), NewLong(2), NewLong(12))) {
		t.Fatalf("mapcat vector: %s", got)
	}
	got = Concat(withSeqKW([]Value{NewArray(NewLong(1), NewLong(2)), NewArray(NewLong(3))}, kwSeqTarget, typeArray)...)
	if got.String() != "[1 2 3]" {
		t.Fatalf("concat array: %s", got)
	}
	lazy := Concat(NewArray(NewLong(1)), NewArray(NewLong(2)))
	if !isType[*lazyListImpl](lazy) {
		t.Fatalf("concat default lazy, got %v", TypeOf(lazy))
	}
}

func TestPartitionTargets(t *testing.T) {
	src := NewArray(NewLong(1), NewLong(2), NewLong(3), NewLong(4), NewLong(5), NewLong(6))
	got := Partition(NewLong(2), src)
	if got.String() != "[[1 2] [3 4] [5 6]]" {
		t.Fatalf("partition: %s", got)
	}
	got = Partition(withSeqKW([]Value{NewLong(2), src}, kwSeqTarget, typeVector)...)
	if !isType[*vectorImpl](got) || Count(got) != 3 {
		t.Fatalf("partition vector: %s", got)
	}
	got = Partition(NewLong(3), NewLong(3), NewArray(NewLong(0)), NewArray(NewLong(1), NewLong(2), NewLong(3), NewLong(4), NewLong(5)))
	if got.String() != "[[1 2 3] [4 5 0]]" {
		t.Fatalf("partition pad: %s", got)
	}
	got = Partition(NewLong(3), NewLong(3), NewArray(NewLong(0)), NewArray(NewLong(1), NewLong(2), NewLong(3), NewLong(4)))
	if got.String() != "[[1 2 3] [4 0]]" {
		t.Fatalf("partition short pad: %s", got)
	}
	got = PartitionAll(NewLong(2), NewArray(NewLong(1), NewLong(2), NewLong(3), NewLong(4), NewLong(5)))
	if got.String() != "[[1 2] [3 4] [5]]" {
		t.Fatalf("partition-all: %s", got)
	}
	got = PartitionBy(NewFunction(identityFn), NewArray(NewLong(1), NewLong(1), NewLong(1), NewLong(2), NewLong(2), NewLong(3)))
	if got.String() != "[[1 1 1] [2 2] [3]]" {
		t.Fatalf("partition-by: %s", got)
	}
	assertPanics(t, func() { Partition(NewLong(0), src) })
	assertPanics(t, func() { Partition(NewLong(2), NewLong(0), src) })
	assertPanics(t, func() { PartitionAll(NewLong(0), src) })
}

func TestTakeTargetsAndPMapWorkers(t *testing.T) {
	got := Take(NewLong(2), NewArray(NewLong(1), NewLong(2), NewLong(3)), seqKW(kwSeqTarget, typeList)...)
	if !Eq(got, NewList(NewLong(1), NewLong(2))) {
		t.Fatalf("take list: %s", got)
	}
	fn := NewFunction(mapInc)
	got = PMap(fn, withSeqKW([]Value{NewArray(NewLong(1), NewLong(2), NewLong(3))}, kwSeqTarget, typeVector, kwSeqWorkers, NewLong(1))...)
	if !Eq(got, NewVector(NewLong(2), NewLong(3), NewLong(4))) {
		t.Fatalf("pmap workers 1: %s", got)
	}
	got = PMap(fn, withSeqKW([]Value{NewArray()}, kwSeqTarget, typeChannel, kwSeqBufferSize, NewLong(1))...)
	if !isType[*channelImpl](got) {
		t.Fatalf("pmap empty channel: %v", TypeOf(got))
	}
	if v := ChannelReceive(got); !IsNil(v) {
		t.Fatalf("pmap empty channel value: %s", v)
	}
	assertPanics(t, func() {
		PMap(fn, withSeqKW([]Value{NewArray(NewLong(1))}, kwSeqWorkers, NewLong(0))...)
	})
	applied := Apply(NewFunction(FnTakeWhile), NewArray(NewFunction(posPred), NewArray(NewLong(1), NewLong(-1)), AmpersandSymbol(), kwSeqTarget, typeArray))
	if applied.String() != "[1]" {
		t.Fatalf("apply take-while: %s", applied)
	}
}

func TestBuilderKwargsViaFnAndApply(t *testing.T) {
	src := NewArray(NewLong(1), NewLong(2), NewLong(1))
	got := FnDistinct(src, AmpersandSymbol(), kwSeqTarget, typeVector)
	if !Eq(got, NewVector(NewLong(1), NewLong(2))) {
		t.Fatalf("FnDistinct: %s", got)
	}
	got = Apply(NewFunction(FnFlatten), NewArray(NewArray(NewLong(1), NewArray(NewLong(2))), AmpersandSymbol(), kwSeqTarget, typeArray))
	if got.String() != "[1 2]" {
		t.Fatalf("apply flatten: %s", got)
	}
}
