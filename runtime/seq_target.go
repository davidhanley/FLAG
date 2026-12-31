package runtime

var (
	kwSeqTarget     = NewKeyword("target")
	kwSeqBufferSize = NewKeyword("buffer-size")
	kwSeqWorkers    = NewKeyword("workers")
)

func seqTargetFromKVs(kvs []Value) (target, buffer Value) {
	if kvs == nil {
		return NilValue, NilValue
	}
	CheckKWArgs(kvs)
	return KWGet(kvs, kwSeqTarget, NilValue), KWGet(kvs, kwSeqBufferSize, NilValue)
}

func seqWorkersFromKVs(kvs []Value, itemCount int) int {
	if kvs == nil {
		return pmapWorkerCount(itemCount)
	}
	CheckKWArgs(kvs)
	w := KWGet(kvs, kwSeqWorkers, NilValue)
	if IsNil(w) {
		return pmapWorkerCount(itemCount)
	}
	if !w.impl.isNumeric(w) {
		panic("pmap :workers must be a positive integer")
	}
	n := w.Long()
	if n < 1 {
		panic("pmap :workers must be a positive integer")
	}
	if n > int64(^uint(0)>>1) {
		panic("pmap :workers too large")
	}
	workers := int(n)
	if workers > itemCount && itemCount > 0 {
		workers = itemCount
	}
	return workers
}

func requireNoRest(name string, rest []Value) {
	if len(rest) != 0 {
		panic(name)
	}
}

func emitCollected(items []Value, target, buffer Value) Value {
	if !IsNil(buffer) && (IsNil(target) || !Eq(target, typeChannel)) {
		panic(":buffer-size requires :target :channel")
	}
	if IsNil(target) || Eq(target, typeArray) {
		return NewArray(items...)
	}
	if Eq(target, typeVector) {
		return NewVector(items...)
	}
	if Eq(target, typeList) {
		return NewList(items...)
	}
	if Eq(target, typeLazyList) {
		return lazyFromSlice(items)
	}
	if Eq(target, typeChannel) {
		return sliceToChannel(items, buffer)
	}
	panic(":target must be :array, :vector, :list, :channel, or :lazy-list")
}

// EmitSeq turns a producer into a sequence. A nil target is a lazy list.
// Otherwise target is :array, :vector, :list, :lazy-list, or :channel.
func EmitSeq(next func() (Value, bool), target Value) Value {
	return emitNext(next, target, NilValue, false)
}

func emitNext(next func() (Value, bool), target, buffer Value, defaultArray bool) Value {
	if !IsNil(buffer) && (IsNil(target) || !Eq(target, typeChannel)) {
		panic(":buffer-size requires :target :channel")
	}
	t := target
	if IsNil(t) {
		if defaultArray {
			t = typeArray
		} else {
			t = typeLazyList
		}
	}
	if Eq(t, typeLazyList) {
		return NewLazyList(next)
	}
	if Eq(t, typeChannel) {
		return nextToChannel(next, buffer)
	}
	var items []Value
	for {
		v, ok := next()
		if !ok {
			break
		}
		items = append(items, v)
	}
	return emitCollected(items, t, NilValue)
}

func lazyFromSlice(items []Value) Value {
	i := 0
	return NewLazyList(func() (Value, bool) {
		if i >= len(items) {
			return Value{}, false
		}
		v := items[i]
		i++
		return v, true
	})
}

func sliceToChannel(items []Value, buffer Value) Value {
	out := newChannelValue(make(chan Value, mapBufferSize(buffer)))
	go func() {
		defer ChannelClose(out)
		for _, v := range items {
			if !ChannelSend(out, v).Bool() {
				return
			}
		}
	}()
	return out
}

func nextToChannel(next func() (Value, bool), buffer Value) Value {
	out := newChannelValue(make(chan Value, mapBufferSize(buffer)))
	go func() {
		defer ChannelClose(out)
		for {
			v, ok := next()
			if !ok {
				return
			}
			if !ChannelSend(out, v).Bool() {
				return
			}
		}
	}()
	return out
}

func isSequentialColl(v Value) bool {
	if IsNil(v) {
		return false
	}
	return isType[*listImpl](v) || isType[*arrayImpl](v) || isType[*vectorImpl](v) ||
		isType[*lazyListImpl](v) || isType[*rangeImpl](v)
}
