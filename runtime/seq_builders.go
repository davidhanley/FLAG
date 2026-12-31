package runtime

import "reflect"

var fnRestPtr = reflect.ValueOf(FnRest).Pointer()

func isFnRest(fn Value) bool {
	f, ok := fn.impl.(*functionImpl)
	if !ok || f.obj == nil || f.obj.Fn == nil {
		return false
	}
	return reflect.ValueOf(f.obj.Fn).Pointer() == fnRestPtr
}

func TakeWhile(pred, coll Value, extras ...Value) Value {
	rest, kvs := SplitRestKWArgs(extras)
	requireNoRest("take-while expects predicate and collection", rest)
	target, buffer := seqTargetFromKVs(kvs)
	cursor := newSeqCursor(coll)
	done := false
	return emitNext(func() (Value, bool) {
		if done {
			return Value{}, false
		}
		item, ok := cursor.nextOrDone()
		if !ok {
			return Value{}, false
		}
		if !IsTruthy(Call(pred, item)) {
			done = true
			return Value{}, false
		}
		return item, true
	}, target, buffer, true)
}

func Remove(pred, coll Value, extras ...Value) Value {
	rest, kvs := SplitRestKWArgs(extras)
	requireNoRest("remove expects predicate and collection", rest)
	target, buffer := seqTargetFromKVs(kvs)
	cursor := newSeqCursor(coll)
	return emitNext(func() (Value, bool) {
		for {
			item, ok := cursor.nextOrDone()
			if !ok {
				return Value{}, false
			}
			if !IsTruthy(Call(pred, item)) {
				return item, true
			}
		}
	}, target, buffer, true)
}

func Keep(f, coll Value, extras ...Value) Value {
	rest, kvs := SplitRestKWArgs(extras)
	requireNoRest("keep expects function and collection", rest)
	target, buffer := seqTargetFromKVs(kvs)
	cursor := newSeqCursor(coll)
	return emitNext(func() (Value, bool) {
		for {
			item, ok := cursor.nextOrDone()
			if !ok {
				return Value{}, false
			}
			v := Call(f, item)
			if !IsNil(v) {
				return v, true
			}
		}
	}, target, buffer, true)
}

func MapIndexed(f, coll Value, extras ...Value) Value {
	rest, kvs := SplitRestKWArgs(extras)
	requireNoRest("map-indexed expects function and collection", rest)
	target, buffer := seqTargetFromKVs(kvs)
	cursor := newSeqCursor(coll)
	i := int64(0)
	return emitNext(func() (Value, bool) {
		item, ok := cursor.nextOrDone()
		if !ok {
			return Value{}, false
		}
		idx := NewLong(i)
		i++
		return Call(f, idx, item), true
	}, target, buffer, !allLazySeqs([]Value{coll}))
}

func KeepIndexed(f, coll Value, extras ...Value) Value {
	rest, kvs := SplitRestKWArgs(extras)
	requireNoRest("keep-indexed expects function and collection", rest)
	target, buffer := seqTargetFromKVs(kvs)
	cursor := newSeqCursor(coll)
	i := int64(0)
	return emitNext(func() (Value, bool) {
		for {
			item, ok := cursor.nextOrDone()
			if !ok {
				return Value{}, false
			}
			idx := NewLong(i)
			i++
			v := Call(f, idx, item)
			if !IsNil(v) {
				return v, true
			}
		}
	}, target, buffer, true)
}

func Distinct(coll Value, extras ...Value) Value {
	rest, kvs := SplitRestKWArgs(extras)
	requireNoRest("distinct expects a collection", rest)
	target, buffer := seqTargetFromKVs(kvs)
	cursor := newSeqCursor(coll)
	seen := NewSet()
	return emitNext(func() (Value, bool) {
		for {
			item, ok := cursor.nextOrDone()
			if !ok {
				return Value{}, false
			}
			if Contains(seen, item) {
				continue
			}
			seen = Conj(seen, item)
			return item, true
		}
	}, target, buffer, true)
}

func Flatten(x Value, extras ...Value) Value {
	rest, kvs := SplitRestKWArgs(extras)
	requireNoRest("flatten expects a collection", rest)
	target, buffer := seqTargetFromKVs(kvs)
	if !isSequentialColl(x) {
		return emitCollected(nil, target, buffer)
	}
	stack := []seqCursor{newSeqCursor(x)}
	return emitNext(func() (Value, bool) {
		for len(stack) > 0 {
			cur := stack[len(stack)-1]
			item, ok := cur.nextOrDone()
			if !ok {
				stack = stack[:len(stack)-1]
				continue
			}
			stack[len(stack)-1] = cur
			if isSequentialColl(item) {
				stack = append(stack, newSeqCursor(item))
				continue
			}
			return item, true
		}
		return Value{}, false
	}, target, buffer, true)
}

func Interpose(sep, coll Value, extras ...Value) Value {
	rest, kvs := SplitRestKWArgs(extras)
	requireNoRest("interpose expects separator and collection", rest)
	target, buffer := seqTargetFromKVs(kvs)
	cursor := newSeqCursor(coll)
	first := true
	var pending *Value
	return emitNext(func() (Value, bool) {
		if pending != nil {
			v := *pending
			pending = nil
			return v, true
		}
		item, ok := cursor.nextOrDone()
		if !ok {
			return Value{}, false
		}
		if first {
			first = false
			return item, true
		}
		pending = &item
		return sep, true
	}, target, buffer, true)
}

func Interleave(args ...Value) Value {
	rest, kvs := SplitRestKWArgs(args)
	target, buffer := seqTargetFromKVs(kvs)
	if len(rest) == 0 {
		return emitCollected(nil, target, buffer)
	}
	cursors := make([]seqCursor, len(rest))
	for i, coll := range rest {
		cursors[i] = newSeqCursor(coll)
	}
	col := 0
	var row []Value
	return emitNext(func() (Value, bool) {
		for {
			if row == nil {
				row = make([]Value, len(cursors))
				for i := range cursors {
					v, ok := cursors[i].nextOrDone()
					if !ok {
						return Value{}, false
					}
					row[i] = v
				}
				col = 0
			}
			v := row[col]
			col++
			if col == len(row) {
				row = nil
			}
			return v, true
		}
	}, target, buffer, true)
}

func MapCat(fn Value, args ...Value) Value {
	rest, kvs := SplitRestKWArgs(args)
	if len(rest) == 0 {
		panic("mapcat expects function and at least one sequence")
	}
	target, buffer := seqTargetFromKVs(kvs)
	// (mapcat rest some-map) is the values in key order. Building a [k v]
	// pair per entry, then calling rest, only to discard the key, showed up
	// as most of FRS scoring.
	if len(rest) == 1 && isFnRest(fn) && isMap(rest[0]) {
		return mapCatRestMap(rest[0], target, buffer)
	}
	prod := mapProducer(fn, rest)
	var inner seqCursor
	hasInner := false
	return emitNext(func() (Value, bool) {
		for {
			if hasInner {
				next, ok := inner.nextOrDone()
				if ok {
					return next, true
				}
				hasInner = false
			}
			outer, ok := prod()
			if !ok {
				return Value{}, false
			}
			if IsNil(outer) {
				continue
			}
			inner = newSeqCursor(outer)
			hasInner = true
		}
	}, target, buffer, false)
}

func mapCatRestMap(m, target, buffer Value) Value {
	entries := m.MapEntries()
	i := 0
	return emitNext(func() (Value, bool) {
		if i >= len(entries) {
			return Value{}, false
		}
		v := entries[i].Value
		i++
		return v, true
	}, target, buffer, false)
}

func collectSeq(coll Value) []Value {
	cursor := newSeqCursor(coll)
	var out []Value
	for {
		v, ok := cursor.nextOrDone()
		if !ok {
			return out
		}
		out = append(out, v)
	}
}

func Partition(args ...Value) Value {
	rest, kvs := SplitRestKWArgs(args)
	target, buffer := seqTargetFromKVs(kvs)
	var nVal, stepVal, pad, coll Value
	usePad := false
	switch len(rest) {
	case 2:
		nVal, coll = rest[0], rest[1]
		stepVal = nVal
	case 3:
		nVal, stepVal, coll = rest[0], rest[1], rest[2]
	case 4:
		nVal, stepVal, pad, coll = rest[0], rest[1], rest[2], rest[3]
		usePad = true
	default:
		panic("partition expects 2, 3, or 4 arguments")
	}
	n := nonNegativeCount("partition", nVal)
	step := nonNegativeCount("partition", stepVal)
	if n == 0 {
		panic("partition size must be positive")
	}
	if step == 0 {
		panic("partition step must be positive")
	}
	items := collectSeq(coll)
	i := 0
	return emitNext(func() (Value, bool) {
		for i < len(items) {
			start := i
			i += step
			end := start + n
			if end <= len(items) {
				return NewArray(items[start:end]...), true
			}
			if !usePad {
				return Value{}, false
			}
			part := append([]Value{}, items[start:]...)
			part = append(part, collectSeq(pad)...)
			if len(part) > n {
				part = part[:n]
			}
			if len(part) == 0 {
				return Value{}, false
			}
			return NewArray(part...), true
		}
		return Value{}, false
	}, target, buffer, true)
}

func PartitionAll(args ...Value) Value {
	rest, kvs := SplitRestKWArgs(args)
	target, buffer := seqTargetFromKVs(kvs)
	var nVal, stepVal, coll Value
	switch len(rest) {
	case 2:
		nVal, coll = rest[0], rest[1]
		stepVal = nVal
	case 3:
		nVal, stepVal, coll = rest[0], rest[1], rest[2]
	default:
		panic("partition-all expects 2 or 3 arguments")
	}
	n := nonNegativeCount("partition-all", nVal)
	step := nonNegativeCount("partition-all", stepVal)
	if n == 0 {
		panic("partition-all size must be positive")
	}
	if step == 0 {
		panic("partition-all step must be positive")
	}
	items := collectSeq(coll)
	i := 0
	return emitNext(func() (Value, bool) {
		if i >= len(items) {
			return Value{}, false
		}
		start := i
		i += step
		end := start + n
		if end > len(items) {
			end = len(items)
		}
		if start >= end {
			return Value{}, false
		}
		return NewArray(items[start:end]...), true
	}, target, buffer, true)
}

func PartitionBy(f, coll Value, extras ...Value) Value {
	rest, kvs := SplitRestKWArgs(extras)
	requireNoRest("partition-by expects function and collection", rest)
	target, buffer := seqTargetFromKVs(kvs)
	items := collectSeq(coll)
	i := 0
	return emitNext(func() (Value, bool) {
		if i >= len(items) {
			return Value{}, false
		}
		fv := Call(f, items[i])
		start := i
		i++
		for i < len(items) && Eq(Call(f, items[i]), fv) {
			i++
		}
		return NewArray(items[start:i]...), true
	}, target, buffer, true)
}
