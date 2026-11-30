package runtime

import (
	"flag-lang/runtime/hamt"
	"unsafe"
)

type transientMapData struct {
	kvs      []Value
	hamt     *hamt.Transient[Value, Value]
	editable bool
}

type transientMapImpl struct {
	defaultImpl
	data *transientMapData
}

type transientSetData struct {
	items    *hamt.TSet[Value]
	editable bool
}

type transientSetImpl struct {
	defaultImpl
	data *transientSetData
}

func newTransientMapFromArray(kvs []Value) Value {
	out := make([]Value, len(kvs), arrayMapSlots)
	copy(out, kvs)
	return Value{impl: &transientMapImpl{data: &transientMapData{kvs: out, editable: true}}}
}

func newTransientMapFromHamt(m hamt.Map[Value, Value]) Value {
	return Value{impl: &transientMapImpl{data: &transientMapData{hamt: m.Transient(), editable: true}}}
}

func newTransientSetFrom(s hamt.Set[Value]) Value {
	return Value{impl: &transientSetImpl{data: &transientSetData{items: s.Transient(), editable: true}}}
}

func (d *transientMapData) ensureEditable() {
	if d == nil || !d.editable {
		panic("Transient used after persistent! call")
	}
}

func (d *transientSetData) ensureEditable() {
	if d == nil || !d.editable {
		panic("Transient used after persistent! call")
	}
}

func (d *transientMapData) len() int {
	d.ensureEditable()
	if d.hamt != nil {
		return d.hamt.Len()
	}
	return len(d.kvs) / 2
}

func (d *transientMapData) lookup(key Value) (Value, bool) {
	d.ensureEditable()
	if d.hamt != nil {
		return d.hamt.Get(key)
	}
	return arrayMapLookup(d.kvs, key)
}

func (d *transientMapData) promote() {
	tr := hamt.NewMap[Value, Value](Hash, valuesHamtEq).Transient()
	for i := 0; i < len(d.kvs); i += 2 {
		tr.Assoc(d.kvs[i], d.kvs[i+1])
	}
	d.hamt = tr
	d.kvs = nil
}

func (d *transientMapData) assoc(key, val Value) {
	d.ensureEditable()
	if d.hamt != nil {
		d.hamt.Assoc(key, val)
		return
	}
	if i := arrayMapKeyIndex(d.kvs, key); i >= 0 {
		d.kvs[i+1] = val
		return
	}
	if len(d.kvs)/2 >= arrayMapMax {
		d.promote()
		d.hamt.Assoc(key, val)
		return
	}
	d.kvs = append(d.kvs, key, val)
}

func (d *transientMapData) dissoc(key Value) {
	d.ensureEditable()
	if d.hamt != nil {
		d.hamt.Dissoc(key)
		return
	}
	i := arrayMapKeyIndex(d.kvs, key)
	if i < 0 {
		return
	}
	copy(d.kvs[i:], d.kvs[i+2:])
	d.kvs = d.kvs[:len(d.kvs)-2]
}

func (d *transientMapData) conj(entry Value) {
	d.ensureEditable()
	if isMap(entry) {
		for _, mapEntry := range unsortedMapEntries(entry) {
			d.assoc(mapEntry.Key, mapEntry.Value)
		}
		return
	}
	key, value := conjMapEntry(entry)
	d.assoc(key, value)
}

func (d *transientMapData) persistent() Value {
	d.ensureEditable()
	d.editable = false
	if d.hamt != nil {
		return newMapValue(d.hamt.Persistent())
	}
	return newArrayMap(append([]Value(nil), d.kvs...))
}

func (d *transientSetData) persistent() Value {
	d.ensureEditable()
	d.editable = false
	return newSetValue(d.items.Persistent())
}

func (transientMapImpl) hashImpl(v Value) uint64 {
	return hashPointer(hashSeedTransient, uintptr(unsafe.Pointer(v.impl.(*transientMapImpl))))
}
func (transientMapImpl) typ(Value) Value     { return typeTransientMap }
func (transientMapImpl) String(Value) string { return "#<transient-map>" }
func (t *transientMapImpl) count(Value) int {
	return t.data.len()
}
func (t *transientMapImpl) get(_ Value, key Value, missing Value) Value {
	if val, ok := t.data.lookup(key); ok {
		return val
	}
	return missing
}
func (t *transientMapImpl) contains(_ Value, key Value) bool {
	_, ok := t.data.lookup(key)
	return ok
}
func (t *transientMapImpl) seq(Value) Value {
	t.data.ensureEditable()
	panic("Don't know how to create seq from transient")
}

func (transientSetImpl) hashImpl(v Value) uint64 {
	return hashPointer(hashSeedTransient, uintptr(unsafe.Pointer(v.impl.(*transientSetImpl))))
}
func (transientSetImpl) typ(Value) Value     { return typeTransientSet }
func (transientSetImpl) String(Value) string { return "#<transient-set>" }
func (t *transientSetImpl) count(Value) int {
	t.data.ensureEditable()
	return t.data.items.Len()
}
func (t *transientSetImpl) get(_ Value, key Value, missing Value) Value {
	t.data.ensureEditable()
	if t.data.items.Has(key) {
		return key
	}
	return missing
}
func (t *transientSetImpl) contains(_ Value, key Value) bool {
	t.data.ensureEditable()
	return t.data.items.Has(key)
}
func (t *transientSetImpl) seq(Value) Value {
	t.data.ensureEditable()
	panic("Don't know how to create seq from transient")
}

// DissocBang is Clojure dissoc!. Zero extra keys return coll (even after
// persistent!). Otherwise removes keys from a map transient.
func DissocBang(coll Value, keys ...Value) Value {
	if len(keys) == 0 {
		return coll
	}
	t, ok := coll.impl.(*transientMapImpl)
	if !ok {
		if _, set := coll.impl.(*transientSetImpl); set {
			panic("dissoc! expects transient map")
		}
		if IsTransient(coll) {
			panic("dissoc! expects transient map")
		}
		panic("dissoc! expects transient")
	}
	t.data.ensureEditable()
	for _, key := range keys {
		t.data.dissoc(key)
	}
	return coll
}

// DisjBang is Clojure disj!. Zero extra values return coll (even after
// persistent!). Otherwise removes values from a set transient.
func DisjBang(coll Value, values ...Value) Value {
	if len(values) == 0 {
		return coll
	}
	t, ok := coll.impl.(*transientSetImpl)
	if !ok {
		if IsTransient(coll) {
			panic("disj! expects transient set")
		}
		panic("disj! expects transient")
	}
	t.data.ensureEditable()
	for _, v := range values {
		t.data.items.Delete(v)
	}
	return coll
}
