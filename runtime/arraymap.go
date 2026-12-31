package runtime

// arrayMapMax is Clojure PersistentArrayMap's pair limit (HASHTABLE_THRESHOLD/2).
const arrayMapMax = 8
const arrayMapSlots = arrayMapMax * 2

type arrayMapImpl struct {
	defaultImpl
	n   int
	kvs [arrayMapSlots]Value
}

func newArrayMap(kvs []Value) Value {
	if len(kvs) > arrayMapSlots {
		panic("newArrayMap overflow")
	}
	if len(kvs) == arrayMapSlots {
		m := &arrayMapImpl{n: len(kvs)}
		copy(m.kvs[:], kvs)
		return Value{impl: m}
	}
	return newExactLit(kvs)
}

// NewMapLit is the compiled form of {k v ...} when the pair count is known.
// n is that count. Distinct keywords are copied into an exact-size array-map:
// the variadic slice is not retained, so it stays on the stack. Any other key
// falls back to NewMap so last-wins and content equality hold. These are not vectors.
// NewMapLit0 through NewMapLit8 are the inlinable forms of a fixed literal.
// The compiler emits them only when every key is a distinct keyword constant,
// so last-wins is already resolved and these functions stay under the inline
// budget. NewMapLit remains the checked variadic path.
func NewMapLit0() Value { return Value{impl: &litMap0{}} }

func NewMapLit1(k1, v1 Value) Value {
	m := &litMap1{}
	m.kvs[0], m.kvs[1] = k1, v1
	return Value{impl: m}
}

func NewMapLit2(k1, v1, k2, v2 Value) Value {
	m := &litMap2{}
	m.kvs[0], m.kvs[1] = k1, v1
	m.kvs[2], m.kvs[3] = k2, v2
	return Value{impl: m}
}

func NewMapLit3(k1, v1, k2, v2, k3, v3 Value) Value {
	m := &litMap3{}
	m.kvs[0], m.kvs[1] = k1, v1
	m.kvs[2], m.kvs[3] = k2, v2
	m.kvs[4], m.kvs[5] = k3, v3
	return Value{impl: m}
}

func NewMapLit4(k1, v1, k2, v2, k3, v3, k4, v4 Value) Value {
	m := &litMap4{}
	m.kvs[0], m.kvs[1] = k1, v1
	m.kvs[2], m.kvs[3] = k2, v2
	m.kvs[4], m.kvs[5] = k3, v3
	m.kvs[6], m.kvs[7] = k4, v4
	return Value{impl: m}
}

func NewMapLit5(k1, v1, k2, v2, k3, v3, k4, v4, k5, v5 Value) Value {
	m := &litMap5{}
	m.kvs[0], m.kvs[1] = k1, v1
	m.kvs[2], m.kvs[3] = k2, v2
	m.kvs[4], m.kvs[5] = k3, v3
	m.kvs[6], m.kvs[7] = k4, v4
	m.kvs[8], m.kvs[9] = k5, v5
	return Value{impl: m}
}

func NewMapLit6(k1, v1, k2, v2, k3, v3, k4, v4, k5, v5, k6, v6 Value) Value {
	m := &litMap6{}
	m.kvs[0], m.kvs[1] = k1, v1
	m.kvs[2], m.kvs[3] = k2, v2
	m.kvs[4], m.kvs[5] = k3, v3
	m.kvs[6], m.kvs[7] = k4, v4
	m.kvs[8], m.kvs[9] = k5, v5
	m.kvs[10], m.kvs[11] = k6, v6
	return Value{impl: m}
}

func NewMapLit7(k1, v1, k2, v2, k3, v3, k4, v4, k5, v5, k6, v6, k7, v7 Value) Value {
	return Value{impl: &litMap7{kvs: [14]Value{k1, v1, k2, v2, k3, v3, k4, v4, k5, v5, k6, v6, k7, v7}}}
}

func NewMapLit8(k1, v1, k2, v2, k3, v3, k4, v4, k5, v5, k6, v6, k7, v7, k8, v8 Value) Value {
	return Value{impl: &arrayMapImpl{n: 16, kvs: [16]Value{k1, v1, k2, v2, k3, v3, k4, v4, k5, v5, k6, v6, k7, v7, k8, v8}}}
}

func NewMapLit(n int, kvs ...Value) Value {
	if n < 0 || len(kvs) != n*2 || n > arrayMapMax || !distinctKeywordPairs(kvs) {
		return NewMap(kvs...)
	}
	switch n {
	case 0:
		return NewMapLit0()
	case 1:
		return NewMapLit1(kvs[0], kvs[1])
	case 2:
		return NewMapLit2(kvs[0], kvs[1], kvs[2], kvs[3])
	case 3:
		return NewMapLit3(kvs[0], kvs[1], kvs[2], kvs[3], kvs[4], kvs[5])
	case 4:
		return NewMapLit4(kvs[0], kvs[1], kvs[2], kvs[3], kvs[4], kvs[5], kvs[6], kvs[7])
	case 5:
		return NewMapLit5(kvs[0], kvs[1], kvs[2], kvs[3], kvs[4], kvs[5], kvs[6], kvs[7], kvs[8], kvs[9])
	case 6:
		return NewMapLit6(kvs[0], kvs[1], kvs[2], kvs[3], kvs[4], kvs[5], kvs[6], kvs[7], kvs[8], kvs[9], kvs[10], kvs[11])
	case 7:
		return NewMapLit7(kvs[0], kvs[1], kvs[2], kvs[3], kvs[4], kvs[5], kvs[6], kvs[7], kvs[8], kvs[9], kvs[10], kvs[11], kvs[12], kvs[13])
	default:
		return NewMapLit8(kvs[0], kvs[1], kvs[2], kvs[3], kvs[4], kvs[5], kvs[6], kvs[7], kvs[8], kvs[9], kvs[10], kvs[11], kvs[12], kvs[13], kvs[14], kvs[15])
	}
}

func newExactLit(kvs []Value) Value {
	switch len(kvs) {
	case 0:
		return Value{impl: &litMap0{}}
	case 2:
		m := &litMap1{}
		copy(m.kvs[:], kvs)
		return Value{impl: m}
	case 4:
		m := &litMap2{}
		copy(m.kvs[:], kvs)
		return Value{impl: m}
	case 6:
		m := &litMap3{}
		copy(m.kvs[:], kvs)
		return Value{impl: m}
	case 8:
		m := &litMap4{}
		copy(m.kvs[:], kvs)
		return Value{impl: m}
	case 10:
		m := &litMap5{}
		copy(m.kvs[:], kvs)
		return Value{impl: m}
	case 12:
		m := &litMap6{}
		copy(m.kvs[:], kvs)
		return Value{impl: m}
	case 14:
		m := &litMap7{}
		copy(m.kvs[:], kvs)
		return Value{impl: m}
	default:
		m := &arrayMapImpl{n: len(kvs)}
		copy(m.kvs[:], kvs)
		return Value{impl: m}
	}
}

func distinctKeywordPairs(kvs []Value) bool {
	for i := 0; i < len(kvs); i += 2 {
		key := kvs[i]
		if !keywordKey(key) {
			return false
		}
		for j := 0; j < i; j += 2 {
			if kvs[j].impl == key.impl {
				return false
			}
		}
	}
	return true
}

func keywordKey(v Value) bool {
	s, ok := v.impl.(*symbolImpl)
	return ok && s.obj.IsKeyword
}

func isLitMap(v Value) bool {
	_, ok := litPairs(v)
	return ok
}

func litPairs(v Value) ([]Value, bool) {
	switch m := v.impl.(type) {
	case *litMap0:
		return nil, true
	case *litMap1:
		return m.kvs[:], true
	case *litMap2:
		return m.kvs[:], true
	case *litMap3:
		return m.kvs[:], true
	case *litMap4:
		return m.kvs[:], true
	case *litMap5:
		return m.kvs[:], true
	case *litMap6:
		return m.kvs[:], true
	case *litMap7:
		return m.kvs[:], true
	default:
		return nil, false
	}
}

func keywordGetPairs(kvs []Value, kw, missing Value) Value {
	kwImpl := kw.impl
	for i := 0; i < len(kvs); i += 2 {
		if kvs[i].impl == kwImpl {
			return kvs[i+1]
		}
	}
	return missing
}

func litGet(kvs []Value, key, missing Value) Value {
	if value, ok := arrayMapLookup(kvs, key); ok {
		return value
	}
	return missing
}

func litAssoc(v Value, kvs []Value, entries ...Value) Value {
	if len(entries) < 2 || len(entries)%2 != 0 {
		panic("assoc expects collection and key/value pairs")
	}
	return arrayMapAssocFrom(v, kvs, entries)
}

func litDissoc(v Value, kvs []Value, keys ...Value) Value {
	return arrayMapDissocFrom(v, kvs, keys...)
}

func litConj(v Value, entries ...Value) Value {
	return mapConj(v, entries...)
}

type litMap0 struct {
	defaultImpl
}

func (m *litMap0) pairs() []Value { return nil }

func (m *litMap0) hashImpl(v Value) uint64      { return mapsHash(v) }
func (m *litMap0) eq(v Value, other Value) bool { return mapsEq(v, other) }
func (litMap0) typ(Value) Value                 { return typeMap }
func (litMap0) String(v Value) string           { return mapString(v) }
func (m *litMap0) assoc(v Value, entries ...Value) Value {
	return litAssoc(v, m.pairs(), entries...)
}
func (m *litMap0) dissoc(v Value, keys ...Value) Value {
	return litDissoc(v, m.pairs(), keys...)
}
func (m *litMap0) get(_ Value, key Value, missing Value) Value {
	return litGet(m.pairs(), key, missing)
}
func (m *litMap0) contains(_ Value, key Value) bool {
	_, ok := arrayMapLookup(m.pairs(), key)
	return ok
}
func (m *litMap0) find(_ Value, key Value) Value {
	value, ok := arrayMapLookup(m.pairs(), key)
	return findEntry(key, value, ok)
}
func (litMap0) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (litMap0) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (litMap0) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (litMap0) toNative(v Value) any        { return nativeMap(v.MapEntries()) }
func (litMap0) toJSON(v Value) (any, error) { return mapToJSONValue(v) }
func (m *litMap0) exMessage(v Value) Value {
	if msg, ok := arrayMapLookup(m.pairs(), exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (m *litMap0) count(Value) int    { return len(m.pairs()) / 2 }
func (m *litMap0) isEmpty(Value) bool { return len(m.pairs()) == 0 }
func (m *litMap0) notEmpty(v Value) Value {
	return notEmptyIf(v, len(m.pairs()) == 0)
}
func (litMap0) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (m *litMap0) conj(v Value, entries ...Value) Value {
	return litConj(v, entries...)
}

type litMap1 struct {
	defaultImpl
	kvs [2]Value
}

func (m *litMap1) pairs() []Value { return m.kvs[:] }

func (m *litMap1) hashImpl(v Value) uint64      { return mapsHash(v) }
func (m *litMap1) eq(v Value, other Value) bool { return mapsEq(v, other) }
func (litMap1) typ(Value) Value                 { return typeMap }
func (litMap1) String(v Value) string           { return mapString(v) }
func (m *litMap1) assoc(v Value, entries ...Value) Value {
	return litAssoc(v, m.pairs(), entries...)
}
func (m *litMap1) dissoc(v Value, keys ...Value) Value {
	return litDissoc(v, m.pairs(), keys...)
}
func (m *litMap1) get(_ Value, key Value, missing Value) Value {
	return litGet(m.pairs(), key, missing)
}
func (m *litMap1) contains(_ Value, key Value) bool {
	_, ok := arrayMapLookup(m.pairs(), key)
	return ok
}
func (m *litMap1) find(_ Value, key Value) Value {
	value, ok := arrayMapLookup(m.pairs(), key)
	return findEntry(key, value, ok)
}
func (litMap1) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (litMap1) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (litMap1) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (litMap1) toNative(v Value) any        { return nativeMap(v.MapEntries()) }
func (litMap1) toJSON(v Value) (any, error) { return mapToJSONValue(v) }
func (m *litMap1) exMessage(v Value) Value {
	if msg, ok := arrayMapLookup(m.pairs(), exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (m *litMap1) count(Value) int    { return len(m.pairs()) / 2 }
func (m *litMap1) isEmpty(Value) bool { return len(m.pairs()) == 0 }
func (m *litMap1) notEmpty(v Value) Value {
	return notEmptyIf(v, len(m.pairs()) == 0)
}
func (litMap1) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (m *litMap1) conj(v Value, entries ...Value) Value {
	return litConj(v, entries...)
}

type litMap2 struct {
	defaultImpl
	kvs [4]Value
}

func (m *litMap2) pairs() []Value { return m.kvs[:] }

func (m *litMap2) hashImpl(v Value) uint64      { return mapsHash(v) }
func (m *litMap2) eq(v Value, other Value) bool { return mapsEq(v, other) }
func (litMap2) typ(Value) Value                 { return typeMap }
func (litMap2) String(v Value) string           { return mapString(v) }
func (m *litMap2) assoc(v Value, entries ...Value) Value {
	return litAssoc(v, m.pairs(), entries...)
}
func (m *litMap2) dissoc(v Value, keys ...Value) Value {
	return litDissoc(v, m.pairs(), keys...)
}
func (m *litMap2) get(_ Value, key Value, missing Value) Value {
	return litGet(m.pairs(), key, missing)
}
func (m *litMap2) contains(_ Value, key Value) bool {
	_, ok := arrayMapLookup(m.pairs(), key)
	return ok
}
func (m *litMap2) find(_ Value, key Value) Value {
	value, ok := arrayMapLookup(m.pairs(), key)
	return findEntry(key, value, ok)
}
func (litMap2) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (litMap2) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (litMap2) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (litMap2) toNative(v Value) any        { return nativeMap(v.MapEntries()) }
func (litMap2) toJSON(v Value) (any, error) { return mapToJSONValue(v) }
func (m *litMap2) exMessage(v Value) Value {
	if msg, ok := arrayMapLookup(m.pairs(), exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (m *litMap2) count(Value) int    { return len(m.pairs()) / 2 }
func (m *litMap2) isEmpty(Value) bool { return len(m.pairs()) == 0 }
func (m *litMap2) notEmpty(v Value) Value {
	return notEmptyIf(v, len(m.pairs()) == 0)
}
func (litMap2) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (m *litMap2) conj(v Value, entries ...Value) Value {
	return litConj(v, entries...)
}

type litMap3 struct {
	defaultImpl
	kvs [6]Value
}

func (m *litMap3) pairs() []Value { return m.kvs[:] }

func (m *litMap3) hashImpl(v Value) uint64      { return mapsHash(v) }
func (m *litMap3) eq(v Value, other Value) bool { return mapsEq(v, other) }
func (litMap3) typ(Value) Value                 { return typeMap }
func (litMap3) String(v Value) string           { return mapString(v) }
func (m *litMap3) assoc(v Value, entries ...Value) Value {
	return litAssoc(v, m.pairs(), entries...)
}
func (m *litMap3) dissoc(v Value, keys ...Value) Value {
	return litDissoc(v, m.pairs(), keys...)
}
func (m *litMap3) get(_ Value, key Value, missing Value) Value {
	return litGet(m.pairs(), key, missing)
}
func (m *litMap3) contains(_ Value, key Value) bool {
	_, ok := arrayMapLookup(m.pairs(), key)
	return ok
}
func (m *litMap3) find(_ Value, key Value) Value {
	value, ok := arrayMapLookup(m.pairs(), key)
	return findEntry(key, value, ok)
}
func (litMap3) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (litMap3) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (litMap3) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (litMap3) toNative(v Value) any        { return nativeMap(v.MapEntries()) }
func (litMap3) toJSON(v Value) (any, error) { return mapToJSONValue(v) }
func (m *litMap3) exMessage(v Value) Value {
	if msg, ok := arrayMapLookup(m.pairs(), exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (m *litMap3) count(Value) int    { return len(m.pairs()) / 2 }
func (m *litMap3) isEmpty(Value) bool { return len(m.pairs()) == 0 }
func (m *litMap3) notEmpty(v Value) Value {
	return notEmptyIf(v, len(m.pairs()) == 0)
}
func (litMap3) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (m *litMap3) conj(v Value, entries ...Value) Value {
	return litConj(v, entries...)
}

type litMap4 struct {
	defaultImpl
	kvs [8]Value
}

func (m *litMap4) pairs() []Value { return m.kvs[:] }

func (m *litMap4) hashImpl(v Value) uint64      { return mapsHash(v) }
func (m *litMap4) eq(v Value, other Value) bool { return mapsEq(v, other) }
func (litMap4) typ(Value) Value                 { return typeMap }
func (litMap4) String(v Value) string           { return mapString(v) }
func (m *litMap4) assoc(v Value, entries ...Value) Value {
	return litAssoc(v, m.pairs(), entries...)
}
func (m *litMap4) dissoc(v Value, keys ...Value) Value {
	return litDissoc(v, m.pairs(), keys...)
}
func (m *litMap4) get(_ Value, key Value, missing Value) Value {
	return litGet(m.pairs(), key, missing)
}
func (m *litMap4) contains(_ Value, key Value) bool {
	_, ok := arrayMapLookup(m.pairs(), key)
	return ok
}
func (m *litMap4) find(_ Value, key Value) Value {
	value, ok := arrayMapLookup(m.pairs(), key)
	return findEntry(key, value, ok)
}
func (litMap4) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (litMap4) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (litMap4) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (litMap4) toNative(v Value) any        { return nativeMap(v.MapEntries()) }
func (litMap4) toJSON(v Value) (any, error) { return mapToJSONValue(v) }
func (m *litMap4) exMessage(v Value) Value {
	if msg, ok := arrayMapLookup(m.pairs(), exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (m *litMap4) count(Value) int    { return len(m.pairs()) / 2 }
func (m *litMap4) isEmpty(Value) bool { return len(m.pairs()) == 0 }
func (m *litMap4) notEmpty(v Value) Value {
	return notEmptyIf(v, len(m.pairs()) == 0)
}
func (litMap4) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (m *litMap4) conj(v Value, entries ...Value) Value {
	return litConj(v, entries...)
}

type litMap5 struct {
	defaultImpl
	kvs [10]Value
}

func (m *litMap5) pairs() []Value { return m.kvs[:] }

func (m *litMap5) hashImpl(v Value) uint64      { return mapsHash(v) }
func (m *litMap5) eq(v Value, other Value) bool { return mapsEq(v, other) }
func (litMap5) typ(Value) Value                 { return typeMap }
func (litMap5) String(v Value) string           { return mapString(v) }
func (m *litMap5) assoc(v Value, entries ...Value) Value {
	return litAssoc(v, m.pairs(), entries...)
}
func (m *litMap5) dissoc(v Value, keys ...Value) Value {
	return litDissoc(v, m.pairs(), keys...)
}
func (m *litMap5) get(_ Value, key Value, missing Value) Value {
	return litGet(m.pairs(), key, missing)
}
func (m *litMap5) contains(_ Value, key Value) bool {
	_, ok := arrayMapLookup(m.pairs(), key)
	return ok
}
func (m *litMap5) find(_ Value, key Value) Value {
	value, ok := arrayMapLookup(m.pairs(), key)
	return findEntry(key, value, ok)
}
func (litMap5) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (litMap5) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (litMap5) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (litMap5) toNative(v Value) any        { return nativeMap(v.MapEntries()) }
func (litMap5) toJSON(v Value) (any, error) { return mapToJSONValue(v) }
func (m *litMap5) exMessage(v Value) Value {
	if msg, ok := arrayMapLookup(m.pairs(), exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (m *litMap5) count(Value) int    { return len(m.pairs()) / 2 }
func (m *litMap5) isEmpty(Value) bool { return len(m.pairs()) == 0 }
func (m *litMap5) notEmpty(v Value) Value {
	return notEmptyIf(v, len(m.pairs()) == 0)
}
func (litMap5) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (m *litMap5) conj(v Value, entries ...Value) Value {
	return litConj(v, entries...)
}

type litMap6 struct {
	defaultImpl
	kvs [12]Value
}

func (m *litMap6) pairs() []Value { return m.kvs[:] }

func (m *litMap6) hashImpl(v Value) uint64      { return mapsHash(v) }
func (m *litMap6) eq(v Value, other Value) bool { return mapsEq(v, other) }
func (litMap6) typ(Value) Value                 { return typeMap }
func (litMap6) String(v Value) string           { return mapString(v) }
func (m *litMap6) assoc(v Value, entries ...Value) Value {
	return litAssoc(v, m.pairs(), entries...)
}
func (m *litMap6) dissoc(v Value, keys ...Value) Value {
	return litDissoc(v, m.pairs(), keys...)
}
func (m *litMap6) get(_ Value, key Value, missing Value) Value {
	return litGet(m.pairs(), key, missing)
}
func (m *litMap6) contains(_ Value, key Value) bool {
	_, ok := arrayMapLookup(m.pairs(), key)
	return ok
}
func (m *litMap6) find(_ Value, key Value) Value {
	value, ok := arrayMapLookup(m.pairs(), key)
	return findEntry(key, value, ok)
}
func (litMap6) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (litMap6) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (litMap6) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (litMap6) toNative(v Value) any        { return nativeMap(v.MapEntries()) }
func (litMap6) toJSON(v Value) (any, error) { return mapToJSONValue(v) }
func (m *litMap6) exMessage(v Value) Value {
	if msg, ok := arrayMapLookup(m.pairs(), exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (m *litMap6) count(Value) int    { return len(m.pairs()) / 2 }
func (m *litMap6) isEmpty(Value) bool { return len(m.pairs()) == 0 }
func (m *litMap6) notEmpty(v Value) Value {
	return notEmptyIf(v, len(m.pairs()) == 0)
}
func (litMap6) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (m *litMap6) conj(v Value, entries ...Value) Value {
	return litConj(v, entries...)
}

type litMap7 struct {
	defaultImpl
	kvs [14]Value
}

func (m *litMap7) pairs() []Value { return m.kvs[:] }

func (m *litMap7) hashImpl(v Value) uint64      { return mapsHash(v) }
func (m *litMap7) eq(v Value, other Value) bool { return mapsEq(v, other) }
func (litMap7) typ(Value) Value                 { return typeMap }
func (litMap7) String(v Value) string           { return mapString(v) }
func (m *litMap7) assoc(v Value, entries ...Value) Value {
	return litAssoc(v, m.pairs(), entries...)
}
func (m *litMap7) dissoc(v Value, keys ...Value) Value {
	return litDissoc(v, m.pairs(), keys...)
}
func (m *litMap7) get(_ Value, key Value, missing Value) Value {
	return litGet(m.pairs(), key, missing)
}
func (m *litMap7) contains(_ Value, key Value) bool {
	_, ok := arrayMapLookup(m.pairs(), key)
	return ok
}
func (m *litMap7) find(_ Value, key Value) Value {
	value, ok := arrayMapLookup(m.pairs(), key)
	return findEntry(key, value, ok)
}
func (litMap7) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (litMap7) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (litMap7) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (litMap7) toNative(v Value) any        { return nativeMap(v.MapEntries()) }
func (litMap7) toJSON(v Value) (any, error) { return mapToJSONValue(v) }
func (m *litMap7) exMessage(v Value) Value {
	if msg, ok := arrayMapLookup(m.pairs(), exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (m *litMap7) count(Value) int    { return len(m.pairs()) / 2 }
func (m *litMap7) isEmpty(Value) bool { return len(m.pairs()) == 0 }
func (m *litMap7) notEmpty(v Value) Value {
	return notEmptyIf(v, len(m.pairs()) == 0)
}
func (litMap7) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (m *litMap7) conj(v Value, entries ...Value) Value {
	return litConj(v, entries...)
}

func (m *arrayMapImpl) pairs() []Value {
	return m.kvs[:m.n]
}

func isHashMap(v Value) bool {
	if _, ok := litPairs(v); ok {
		return true
	}
	return isType[*arrayMapImpl](v) || isType[*mapImpl](v) || isType[*stringMapImpl](v)
}

func isMap(v Value) bool {
	return isHashMap(v) || isType[*sortedMapImpl](v) || isType[*orderedMapImpl](v)
}

func arrayMapLookup(kvs []Value, key Value) (Value, bool) {
	i := arrayMapKeyIndex(kvs, key)
	if i < 0 {
		return Value{}, false
	}
	return kvs[i+1], true
}

func arrayMapKeysEq(k, key Value) bool {
	if _, ok := key.impl.(*symbolImpl); ok {
		return k.impl == key.impl
	}
	return valueSlotEq(k, key) || Eq(k, key)
}

func arrayMapKeyIndex(kvs []Value, key Value) int {
	for i := 0; i < len(kvs); i += 2 {
		if arrayMapKeysEq(kvs[i], key) {
			return i
		}
	}
	return -1
}

// arrayMapAssoc applies all key/value pairs on one new arrayMapImpl. If the
// result has more than arrayMapMax unique keys it becomes a HAMT.
func arrayMapAssoc(coll Value, entries []Value) Value {
	if kvs, ok := litPairs(coll); ok {
		return arrayMapAssocFrom(coll, kvs, entries)
	}
	m := asImpl[*arrayMapImpl](coll, "arrayMapAssoc expects array-map")
	return arrayMapAssocFrom(coll, m.pairs(), entries)
}

func arrayMapAssocFrom(coll Value, src []Value, entries []Value) Value {
	out := &arrayMapImpl{n: len(src)}
	copy(out.kvs[:len(src)], src)
	kvs := out.kvs[:out.n]
	extra := []Value(nil)
	changed := false
	for i := 0; i < len(entries); i += 2 {
		key, val := entries[i], entries[i+1]
		src := kvs
		if extra != nil {
			src = extra
		}
		if j := arrayMapKeyIndex(src, key); j >= 0 {
			if Eq(src[j+1], val) {
				continue
			}
			src[j+1] = val
			changed = true
			continue
		}
		if extra == nil && out.n+2 <= arrayMapSlots {
			out.kvs[out.n] = key
			out.kvs[out.n+1] = val
			out.n += 2
			kvs = out.kvs[:out.n]
			changed = true
			continue
		}
		if extra == nil {
			extra = make([]Value, out.n, out.n+len(entries))
			copy(extra, out.kvs[:out.n])
		}
		extra = append(extra, key, val)
		changed = true
	}
	if !changed {
		return coll
	}
	if extra != nil {
		if len(extra)/2 > arrayMapMax {
			return hashMapFromKVs(extra)
		}
		return newArrayMap(extra)
	}
	return Value{impl: out}
}

func (m *arrayMapImpl) hashImpl(v Value) uint64 {
	return mapsHash(v)
}

func (m *arrayMapImpl) eq(v Value, other Value) bool {
	return mapsEq(v, other)
}

func (arrayMapImpl) typ(Value) Value { return typeMap }

func (arrayMapImpl) String(v Value) string {
	return mapString(v)
}

func (m *arrayMapImpl) assoc(v Value, entries ...Value) Value {
	if len(entries) < 2 || len(entries)%2 != 0 {
		panic("assoc expects collection and key/value pairs")
	}
	return arrayMapAssoc(v, entries)
}

func (m *arrayMapImpl) dissoc(v Value, keys ...Value) Value {
	return arrayMapDissocFrom(v, m.pairs(), keys...)
}

func arrayMapDissocFrom(v Value, src []Value, keys ...Value) Value {
	out := &arrayMapImpl{}
	w := 0
	for i := 0; i < len(src); i += 2 {
		k := src[i]
		drop := false
		for _, key := range keys {
			if arrayMapKeysEq(k, key) {
				drop = true
				break
			}
		}
		if drop {
			continue
		}
		out.kvs[w] = k
		out.kvs[w+1] = src[i+1]
		w += 2
	}
	if w == len(src) {
		return v
	}
	out.n = w
	return Value{impl: out}
}

func (m *arrayMapImpl) get(_ Value, key Value, missing Value) Value {
	if value, ok := arrayMapLookup(m.pairs(), key); ok {
		return value
	}
	return missing
}

func (m *arrayMapImpl) contains(_ Value, key Value) bool {
	_, ok := arrayMapLookup(m.pairs(), key)
	return ok
}

func (m *arrayMapImpl) find(_ Value, key Value) Value {
	value, ok := arrayMapLookup(m.pairs(), key)
	return findEntry(key, value, ok)
}

func (arrayMapImpl) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (arrayMapImpl) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (arrayMapImpl) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (arrayMapImpl) toNative(v Value) any {
	return nativeMap(v.MapEntries())
}
func (arrayMapImpl) toJSON(v Value) (any, error) {
	return mapToJSONValue(v)
}
func (m *arrayMapImpl) exMessage(v Value) Value {
	if msg, ok := arrayMapLookup(m.pairs(), exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (m *arrayMapImpl) count(Value) int    { return m.n / 2 }
func (m *arrayMapImpl) isEmpty(Value) bool { return m.n == 0 }
func (m *arrayMapImpl) notEmpty(v Value) Value {
	return notEmptyIf(v, m.n == 0)
}
func (arrayMapImpl) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (m *arrayMapImpl) conj(v Value, entries ...Value) Value {
	return mapConj(v, entries...)
}

func mapConj(v Value, entries ...Value) Value {
	out := v
	for _, entry := range entries {
		if isMap(entry) {
			for _, mapEntry := range unsortedMapEntries(entry) {
				out = Assoc(out, mapEntry.Key, mapEntry.Value)
			}
			continue
		}
		key, value := conjMapEntry(entry)
		out = Assoc(out, key, value)
	}
	return out
}
