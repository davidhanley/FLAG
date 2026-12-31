package runtime

import (
	"unsafe"
)

const transientArrayMinCap = 8

type transientIndexedData struct {
	items    []Value
	length   int
	editable bool
}

type transientArrayImpl struct {
	defaultImpl
	data *transientIndexedData
}

type transientVectorImpl struct {
	defaultImpl
	data *transientVectorData
}

func newTransientIndexed(src []Value, n int) *transientIndexedData {
	if n < 0 || n > len(src) {
		panic("invalid transient indexed length")
	}
	cap := transientArrayCap(n)
	items := make([]Value, cap)
	copy(items, src[:n])
	return &transientIndexedData{items: items, length: n, editable: true}
}

func newTransientArrayFrom(src []Value, n int) Value {
	return Value{impl: &transientArrayImpl{data: newTransientIndexed(src, n)}}
}

func newTransientVectorFromTree(tree *vecTree) Value {
	return Value{impl: &transientVectorImpl{data: tree.asTransient()}}
}

func IsTransient(v Value) bool {
	return isType[*transientArrayImpl](v) || isType[*transientListImpl](v) || isType[*transientVectorImpl](v) || isType[*transientMapImpl](v) || isType[*transientSetImpl](v) || isType[*transientStringImpl](v)
}

// Transient is Clojure transient: a mutable view of a persistent collection.
func Transient(coll Value) Value {
	switch {
	case isType[*arrayImpl](coll):
		n := coll.ArrayLen()
		return newTransientArrayFrom(coll.arrayItems()[:n], n)
	case isType[*vectorImpl](coll):
		impl := coll.vectorTree()
		n := coll.VectorLen()
		if impl.origin == 0 && n == impl.tree.cnt {
			return newTransientVectorFromTree(impl.tree)
		}
		tr := emptyVecTree.asTransient()
		for i := 0; i < n; i++ {
			tr.conj(VectorGet(coll, i))
		}
		return Value{impl: &transientVectorImpl{data: tr}}
	case isType[*listImpl](coll):
		return newTransientList(coll.listPointer(), coll.ListLen())
	case isLitMap(coll):
		kvs, _ := litPairs(coll)
		return newTransientMapFromArray(kvs)
	case isType[*arrayMapImpl](coll):
		m := asImpl[*arrayMapImpl](coll, "transient map")
		return newTransientMapFromArray(m.pairs())
	case isType[*mapImpl](coll):
		return newTransientMapFromHamt(coll.mapPointer().items)
	case isType[*stringMapImpl](coll):
		return Transient(stringMapToHAMT(coll))
	case isType[*setImpl](coll):
		return newTransientSetFrom(coll.setPointer().items)
	case isType[*stringImpl](coll):
		return newTransientString(coll.StringValue())
	case IsTransient(coll):
		panic("Can't create transient from transient")
	default:
		panic("transient expects array, list, vector, map, set, or string Value")
	}
}

func freezeIndexed(d *transientIndexedData) []Value {
	d.ensureEditable()
	d.editable = false
	return d.items[:d.length:d.length]
}

// PersistentBang is Clojure persistent!: freeze a transient and invalidate it.
func PersistentBang(coll Value) Value {
	switch t := coll.impl.(type) {
	case *transientArrayImpl:
		return newArrayValue(freezeIndexed(t.data), t.data.length)
	case *transientVectorImpl:
		return t.data.persistent()
	case *transientMapImpl:
		return t.data.persistent()
	case *transientSetImpl:
		return t.data.persistent()
	case *transientListImpl:
		t.ensureEditable()
		d := t.data
		d.editable = false
		return newListValue(d.head, d.length)
	case *transientStringImpl:
		return t.data.persistent()
	default:
		panic("persistent! expects transient")
	}
}

// ConjBang is Clojure conj!. Zero extra args return coll (even if already
// persistent!). Otherwise mutates a transient in place and returns it.
// Array, vector, and string transients append; list transients prepend.
func ConjBang(coll Value, entries ...Value) Value {
	if len(entries) == 0 {
		return coll
	}
	switch t := coll.impl.(type) {
	case *transientArrayImpl:
		t.data.ensureEditable()
		for _, item := range entries {
			t.data.conjOne(item)
		}
	case *transientVectorImpl:
		t.data.ensureEditable()
		for _, item := range entries {
			t.data.conj(item)
		}
	case *transientListImpl:
		t.ensureEditable()
		for _, item := range entries {
			t.conjOne(item)
		}
	case *transientMapImpl:
		t.data.ensureEditable()
		for _, item := range entries {
			t.data.conj(item)
		}
	case *transientSetImpl:
		t.data.ensureEditable()
		for _, item := range entries {
			t.data.items.Add(item)
		}
	case *transientStringImpl:
		t.data.ensureEditable()
		for _, item := range entries {
			t.data.conj(item)
		}
	default:
		panic("conj! expects transient")
	}
	return coll
}

// AssocBang is Clojure assoc! on a vector/array transient: replace at index,
// or append when index equals count. List transients are not associative.
func AssocBang(coll Value, entries ...Value) Value {
	if len(entries) < 2 || len(entries)%2 != 0 {
		panic("assoc! expects transient and key/value pairs")
	}
	switch t := coll.impl.(type) {
	case *transientArrayImpl:
		t.data.assocPairs(entries)
	case *transientVectorImpl:
		t.data.ensureEditable()
		for i := 0; i < len(entries); i += 2 {
			index := nonNegativeCount("assoc!", entries[i])
			t.data.assoc(index, entries[i+1])
		}
	case *transientMapImpl:
		t.data.ensureEditable()
		for i := 0; i < len(entries); i += 2 {
			t.data.assoc(entries[i], entries[i+1])
		}
	case *transientListImpl:
		t.ensureEditable()
		panic("assoc! expects transient array, vector, or map")
	case *transientSetImpl:
		t.data.ensureEditable()
		panic("assoc! expects transient array, vector, or map")
	case *transientStringImpl:
		t.data.ensureEditable()
		panic("assoc! expects transient array, vector, or map")
	default:
		panic("assoc! expects transient")
	}
	return coll
}

// PopBang drops the last array/vector item or the first list item.
func PopBang(coll Value) Value {
	switch t := coll.impl.(type) {
	case *transientArrayImpl:
		t.data.popLast("Can't pop empty array")
	case *transientVectorImpl:
		t.data.pop()
	case *transientListImpl:
		t.ensureEditable()
		if t.data.length == 0 {
			panic("Can't pop empty list")
		}
		t.data.head = t.data.head.next
		t.data.length--
	case *transientMapImpl:
		t.data.ensureEditable()
		panic("pop! expects transient array, vector, or list")
	case *transientSetImpl:
		t.data.ensureEditable()
		panic("pop! expects transient array, vector, or list")
	case *transientStringImpl:
		t.data.ensureEditable()
		panic("pop! expects transient array, vector, or list")
	default:
		panic("pop! expects transient")
	}
	return coll
}

func transientArrayCap(length int) int {
	cap := grownCapacity(length)
	if cap < transientArrayMinCap {
		cap = transientArrayMinCap
	}
	if cap < length {
		return length
	}
	return cap
}

func (d *transientIndexedData) ensureEditable() {
	if d == nil || !d.editable {
		panic("Transient used after persistent! call")
	}
}

func (d *transientIndexedData) conjOne(item Value) {
	d.ensureEditable()
	if d.length == len(d.items) {
		nextCap := grownCapacity(d.length)
		if nextCap < d.length+1 {
			nextCap = d.length + 1
		}
		next := make([]Value, nextCap)
		copy(next, d.items[:d.length])
		d.items = next
	}
	d.items[d.length] = item
	d.length++
}

func (d *transientIndexedData) popLast(emptyMsg string) {
	d.ensureEditable()
	if d.length == 0 {
		panic(emptyMsg)
	}
	d.length--
	d.items[d.length] = Value{}
}

func (d *transientIndexedData) assocPairs(entries []Value) {
	d.ensureEditable()
	for i := 0; i < len(entries); i += 2 {
		index := nonNegativeCount("assoc!", entries[i])
		item := entries[i+1]
		n := d.length
		switch {
		case index < n:
			d.items[index] = item
		case index == n:
			d.conjOne(item)
		default:
			panic("assoc! index out of bounds")
		}
	}
}

func (d *transientIndexedData) get(key, missing Value) Value {
	d.ensureEditable()
	if i, ok := associativeIndex(key); ok && i < d.length {
		return d.items[i]
	}
	return missing
}

func (d *transientIndexedData) nth(i int, missing Value, hasMissing bool) Value {
	d.ensureEditable()
	return nthAt(d.length, i, missing, hasMissing, func(idx int) Value {
		return d.items[idx]
	})
}

func (transientArrayImpl) hashImpl(v Value) uint64 {
	return hashPointer(hashSeedTransient, uintptr(unsafe.Pointer(v.impl.(*transientArrayImpl))))
}

func (transientArrayImpl) typ(Value) Value { return typeTransientArray }

func (transientArrayImpl) String(Value) string {
	return "#<transient-array>"
}

func (t *transientArrayImpl) count(Value) int {
	t.data.ensureEditable()
	return t.data.length
}

func (t *transientArrayImpl) get(_ Value, key Value, missing Value) Value {
	return t.data.get(key, missing)
}

func (t *transientArrayImpl) nth(_ Value, i int, missing Value, hasMissing bool) Value {
	return t.data.nth(i, missing, hasMissing)
}

func (t *transientArrayImpl) seq(Value) Value {
	t.data.ensureEditable()
	panic("Don't know how to create seq from transient")
}

func (transientVectorImpl) hashImpl(v Value) uint64 {
	return hashPointer(hashSeedTransient, uintptr(unsafe.Pointer(v.impl.(*transientVectorImpl))))
}

func (transientVectorImpl) typ(Value) Value { return typeTransientVector }

func (transientVectorImpl) String(Value) string {
	return "#<transient-vector>"
}

func (t *transientVectorImpl) count(Value) int {
	t.data.ensureEditable()
	return t.data.cnt
}

func (t *transientVectorImpl) get(_ Value, key Value, missing Value) Value {
	t.data.ensureEditable()
	if i, ok := associativeIndex(key); ok && i < t.data.cnt {
		return t.data.get(i)
	}
	return missing
}

func (t *transientVectorImpl) nth(_ Value, i int, missing Value, hasMissing bool) Value {
	t.data.ensureEditable()
	return nthAt(t.data.cnt, i, missing, hasMissing, func(idx int) Value {
		return t.data.get(idx)
	})
}

func (t *transientVectorImpl) seq(Value) Value {
	t.data.ensureEditable()
	panic("Don't know how to create seq from transient")
}

type transientListData struct {
	head     *listNode
	length   int
	editable bool
}

type transientListImpl struct {
	defaultImpl
	data *transientListData
}

func newTransientList(head *listNode, length int) Value {
	if length < 0 {
		panic("invalid transient list length")
	}
	return Value{impl: &transientListImpl{data: &transientListData{
		head:     head,
		length:   length,
		editable: true,
	}}}
}

func (t *transientListImpl) ensureEditable() {
	if t.data == nil || !t.data.editable {
		panic("Transient used after persistent! call")
	}
}

func (t *transientListImpl) conjOne(item Value) {
	t.ensureEditable()
	t.data.head = &listNode{value: item, next: t.data.head}
	t.data.length++
}

func (transientListImpl) hashImpl(v Value) uint64 {
	return hashPointer(hashSeedTransient, uintptr(unsafe.Pointer(v.impl.(*transientListImpl))))
}

func (transientListImpl) typ(Value) Value { return typeTransientList }

func (transientListImpl) String(Value) string {
	return "#<transient-list>"
}

func (t *transientListImpl) count(Value) int {
	t.ensureEditable()
	return t.data.length
}

func (t *transientListImpl) nth(Value, int, Value, bool) Value {
	t.ensureEditable()
	panic("nth does not support list or lazy-list; use slow-nth")
}

func (t *transientListImpl) slowNth(v Value, i int, missing Value, hasMissing bool) Value {
	t.ensureEditable()
	node := t.data.head
	for pos := 0; node != nil; pos++ {
		if pos == i {
			return node.value
		}
		node = node.next
	}
	if hasMissing {
		return missing
	}
	panic("slow-nth index out of range")
}

func (t *transientListImpl) seq(Value) Value {
	t.ensureEditable()
	panic("Don't know how to create seq from transient")
}
