package runtime

// Merge implements merge. Nil arguments are skipped. An empty call is nil.
// Map sources are copied by pairs. That skips the seq sort, which allocated
// a ":" + name string per keyword comparison. Ordered-map destinations still
// walk seq order so newly inserted keys keep the previous append order.
// Non-maps fall back to that seq walk.
func Merge(maps ...Value) Value {
	var out Value
	have := false
	for _, m := range maps {
		if IsNil(m) {
			continue
		}
		if !have {
			out = m
			have = true
			continue
		}
		out = mergeInto(out, m)
	}
	if !have {
		return NilValue
	}
	return out
}

func mergeInto(dst, src Value) Value {
	if _, ordered := dst.impl.(*orderedMapImpl); ordered {
		return mergeFromSeq(dst, src)
	}
	if pairs, ok := mapPairs(src); ok {
		if len(pairs) == 0 {
			return dst
		}
		return Assoc(dst, pairs...)
	}
	return mergeFromSeq(dst, src)
}

func mapPairs(v Value) ([]Value, bool) {
	switch v.impl.(type) {
	case *litMap0, *litMap1, *litMap2, *litMap3, *litMap4, *litMap5, *litMap6, *litMap7:
		return litPairs(v)
	case *arrayMapImpl:
		am := v.impl.(*arrayMapImpl)
		return am.kvs[:am.n], true
	case *mapImpl, *stringMapImpl, *sortedMapImpl, *orderedMapImpl:
		return entriesToPairs(unsortedMapEntries(v)), true
	default:
		return nil, false
	}
}

func entriesToPairs(entries []MapEntry) []Value {
	pairs := make([]Value, 0, len(entries)*2)
	for _, entry := range entries {
		pairs = append(pairs, entry.Key, entry.Value)
	}
	return pairs
}

func mergeFromSeq(dst, src Value) Value {
	if IsNil(dst) {
		dst = NewMap()
	}
	zero := NewLong(0)
	one := NewLong(1)
	cursor := newSeqCursor(src)
	for {
		pair, ok := cursor.nextOrDone()
		if !ok {
			return dst
		}
		dst = Assoc(dst, Nth(pair, zero), Nth(pair, one))
	}
}

// SelectKeys implements select-keys. Missing keys are omitted. Nil coll or
// keys is an empty map. Pairs are built once instead of reduce + assoc.
func SelectKeys(coll, keys Value) Value {
	if IsNil(coll) || IsNil(keys) {
		return NewMap()
	}
	pairs := make([]Value, 0, 8)
	cursor := newSeqCursor(keys)
	for {
		key, ok := cursor.nextOrDone()
		if !ok {
			break
		}
		if !Contains(coll, key) {
			continue
		}
		pairs = append(pairs, key, Get(coll, key))
	}
	if len(pairs) == 0 {
		return NewMap()
	}
	return NewMap(pairs...)
}
