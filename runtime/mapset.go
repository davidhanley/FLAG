package runtime

import (
	"flag-lang/runtime/hamt"
	"sort"
	"strings"
)

type MapEntry struct {
	Key   Value
	Value Value
}

type mapData struct {
	items hamt.Map[Value, Value]
}

type setData struct {
	items hamt.Set[Value]
}

func valuesHamtEq(a, b Value) bool {
	return (valueHasher{}).Equal(a, b)
}

func NewMap(entries ...Value) Value {
	if len(entries)%2 != 0 {
		panic("NewMap expects key/value pairs")
	}
	kvs := compactMapKVs(entries)
	if len(kvs)/2 > arrayMapMax {
		return hashMapFromKVs(kvs)
	}
	return newArrayMap(kvs)
}

// compactMapScanMax is the largest entry slice still scanned linearly.
// Past that, an O(n²) Eq walk (group-by of many unique names) dominates.
const compactMapScanMax = arrayMapSlots * 2

func compactMapKVs(entries []Value) []Value {
	if len(entries) <= compactMapScanMax {
		return compactMapKVsScan(entries)
	}
	return compactMapKVsHashed(entries)
}

func compactMapKVsScan(entries []Value) []Value {
	out := make([]Value, 0, len(entries))
	for i := 0; i < len(entries); i += 2 {
		k, val := entries[i], entries[i+1]
		found := -1
		for j := 0; j < len(out); j += 2 {
			if valueSlotEq(out[j], k) || Eq(out[j], k) {
				found = j
				break
			}
		}
		if found >= 0 {
			out[found+1] = val
			continue
		}
		out = append(out, k, val)
	}
	return out
}

func compactMapKVsHashed(entries []Value) []Value {
	type pair struct {
		key Value
		val Value
	}
	pairs := make([]pair, 0, len(entries)/2)
	byHash := make(map[uint64][]int, len(entries)/4)
	for i := 0; i < len(entries); i += 2 {
		k, val := entries[i], entries[i+1]
		h := Hash(k)
		found := -1
		for _, gi := range byHash[h] {
			if valueSlotEq(pairs[gi].key, k) || Eq(pairs[gi].key, k) {
				found = gi
				break
			}
		}
		if found >= 0 {
			pairs[found].val = val
			continue
		}
		byHash[h] = append(byHash[h], len(pairs))
		pairs = append(pairs, pair{key: k, val: val})
	}
	out := make([]Value, len(pairs)*2)
	for i, p := range pairs {
		out[i*2] = p.key
		out[i*2+1] = p.val
	}
	return out
}

func hashMapFromKVs(kvs []Value) Value {
	tr := hamt.NewMap[Value, Value](Hash, valuesHamtEq).Transient()
	for i := 0; i < len(kvs); i += 2 {
		tr.Assoc(kvs[i], kvs[i+1])
	}
	return newMapValue(tr.Persistent())
}

func mapsHash(v Value) uint64 {
	h := hashSeedMap
	n := uint64(0)
	for _, entry := range unsortedMapEntries(v) {
		h += mix(Hash(entry.Key), Hash(entry.Value))
		n++
	}
	return mix(h, n)
}

func mapsEq(a, b Value) bool {
	if !isMap(b) || a.MapLen() != b.MapLen() {
		return false
	}
	for _, entry := range unsortedMapEntries(a) {
		if !Contains(b, entry.Key) || !Eq(Get(b, entry.Key), entry.Value) {
			return false
		}
	}
	return true
}

func mapString(v Value) string {
	entries := v.MapEntries()
	var out strings.Builder
	out.WriteByte('{')
	for i, entry := range entries {
		if i > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(inspectString(entry.Key))
		out.WriteByte(' ')
		out.WriteString(inspectString(entry.Value))
	}
	out.WriteByte('}')
	return out.String()
}

func NewSet(values ...Value) Value {
	tr := hamt.NewSet[Value](Hash, valuesHamtEq).Transient()
	for _, v := range values {
		tr.Add(v)
	}
	return newSetValue(tr.Persistent())
}

func Assoc(coll Value, entries ...Value) Value {
	return coll.impl.assoc(coll, entries...)
}

func assocIndexed(coll Value, entries []Value, length func(Value) int, assocAt func(Value, int, Value) Value, appendAt func(Value, Value) Value) Value {
	if len(entries) < 2 || len(entries)%2 != 0 {
		panic("assoc expects collection and key/value pairs")
	}
	out := coll
	for i := 0; i < len(entries); i += 2 {
		index := nonNegativeCount("assoc", entries[i])
		item := entries[i+1]
		n := length(out)
		if index < n {
			out = assocAt(out, index, item)
			continue
		}
		if index == n {
			out = appendAt(out, item)
			continue
		}
		panic("assoc index out of bounds")
	}
	return out
}

func Keys(coll Value) Value {
	return coll.impl.keys(coll)
}

func Vals(coll Value) Value {
	return coll.impl.vals(coll)
}

func mapEntryKeys(entries []MapEntry) Value {
	keys := make([]Value, 0, len(entries))
	for _, entry := range entries {
		keys = append(keys, entry.Key)
	}
	return NewArray(keys...)
}

func mapEntryVals(entries []MapEntry) Value {
	vals := make([]Value, 0, len(entries))
	for _, entry := range entries {
		vals = append(vals, entry.Value)
	}
	return NewArray(vals...)
}

func Find(coll Value, key Value) Value {
	return coll.impl.find(coll, key)
}

func findEntry(key Value, value Value, ok bool) Value {
	if !ok {
		return NilValue
	}
	return NewArray(key, value)
}

func requireSet(v Value, name string) {
	if !isSet(v) {
		panic(name + " expects set arguments")
	}
}

func Union(sets ...Value) Value {
	var first Value
	i0 := -1
	for i, set := range sets {
		if IsNil(set) {
			continue
		}
		requireSet(set, "union")
		first = set
		i0 = i
		break
	}
	if i0 < 0 {
		return NewSet()
	}
	if preservesSetType(first) {
		out := first
		for _, set := range sets[i0+1:] {
			if IsNil(set) {
				continue
			}
			requireSet(set, "union")
			forEachSet(set, func(value Value) bool {
				out = Conj(out, value)
				return true
			})
		}
		return out
	}
	tr := hamt.NewSet[Value](Hash, valuesHamtEq).Transient()
	for _, set := range sets {
		if IsNil(set) {
			continue
		}
		requireSet(set, "union")
		forEachSet(set, func(value Value) bool {
			tr.Add(value)
			return true
		})
	}
	return newSetValue(tr.Persistent())
}

func Intersection(sets ...Value) Value {
	if len(sets) == 0 {
		return NewSet()
	}
	for _, set := range sets {
		if IsNil(set) {
			return NewSet()
		}
		requireSet(set, "intersection")
	}
	base := sets[0]
	if preservesSetType(base) {
		out := emptySetLike(base)
		forEachSet(base, func(value Value) bool {
			keep := true
			for i := 1; i < len(sets); i++ {
				if !Contains(sets[i], value) {
					keep = false
					break
				}
			}
			if keep {
				out = Conj(out, value)
			}
			return true
		})
		return out
	}
	tr := hamt.NewSet[Value](Hash, valuesHamtEq).Transient()
	forEachSet(base, func(value Value) bool {
		keep := true
		for i := 1; i < len(sets); i++ {
			if !Contains(sets[i], value) {
				keep = false
				break
			}
		}
		if keep {
			tr.Add(value)
		}
		return true
	})
	return newSetValue(tr.Persistent())
}

func Difference(sets ...Value) Value {
	if len(sets) == 0 {
		return NewSet()
	}
	first := sets[0]
	if IsNil(first) {
		return NewSet()
	}
	requireSet(first, "difference")
	if preservesSetType(first) {
		out := emptySetLike(first)
		forEachSet(first, func(value Value) bool {
			keep := true
			for _, set := range sets[1:] {
				if IsNil(set) {
					continue
				}
				requireSet(set, "difference")
				if Contains(set, value) {
					keep = false
					break
				}
			}
			if keep {
				out = Conj(out, value)
			}
			return true
		})
		return out
	}
	tr := first.setPointer().items.Transient()
	for _, set := range sets[1:] {
		if IsNil(set) {
			continue
		}
		requireSet(set, "difference")
		forEachSet(set, func(value Value) bool {
			tr.Delete(value)
			return true
		})
	}
	return newSetValue(tr.Persistent())
}

func Subset(set1 Value, set2 Value) bool {
	if IsNil(set1) {
		return true
	}
	requireSet(set1, "subset?")
	if IsNil(set2) {
		return set1.SetLen() == 0
	}
	requireSet(set2, "subset?")
	ok := true
	forEachSet(set1, func(value Value) bool {
		if !Contains(set2, value) {
			ok = false
			return false
		}
		return true
	})
	return ok
}

func Superset(set1 Value, set2 Value) bool {
	return Subset(set2, set1)
}

func Disjoint(set1 Value, set2 Value) bool {
	if IsNil(set1) || IsNil(set2) {
		return true
	}
	requireSet(set1, "disjoint?")
	requireSet(set2, "disjoint?")
	left := set1
	right := set2
	if right.SetLen() < left.SetLen() {
		left, right = right, left
	}
	ok := true
	forEachSet(left, func(value Value) bool {
		if Contains(right, value) {
			ok = false
			return false
		}
		return true
	})
	return ok
}

func RenameKeys(coll Value, keyMap Value) Value {
	if IsNil(coll) {
		return NilValue
	}
	if !isMap(coll) {
		panic("rename-keys expects map and key-map")
	}
	if IsNil(keyMap) {
		return coll
	}
	if !isMap(keyMap) {
		panic("rename-keys expects map and key-map")
	}
	out := coll
	for _, entry := range keyMap.MapEntries() {
		oldKey := entry.Key
		newKey := entry.Value
		if !Contains(out, oldKey) {
			continue
		}
		value := Get(out, oldKey)
		out = MapDissoc(out, oldKey)
		out = MapAssoc(out, newKey, value)
	}
	return out
}

func MapInvert(coll Value) Value {
	if IsNil(coll) {
		return NilValue
	}
	if !isMap(coll) {
		panic("map-invert expects map")
	}
	out := NewMap()
	for _, entry := range coll.MapEntries() {
		out = MapAssoc(out, entry.Value, entry.Key)
	}
	return out
}

func SetSelect(pred Value, set Value) Value {
	if IsNil(set) {
		return NewSet()
	}
	if !isSet(set) {
		panic("select expects predicate and set")
	}
	if preservesSetType(set) {
		out := emptySetLike(set)
		forEachSet(set, func(value Value) bool {
			if IsTruthy(Call1(pred, value)) {
				out = Conj(out, value)
			}
			return true
		})
		return out
	}
	tr := hamt.NewSet[Value](Hash, valuesHamtEq).Transient()
	forEachSet(set, func(value Value) bool {
		if IsTruthy(Call1(pred, value)) {
			tr.Add(value)
		}
		return true
	})
	return newSetValue(tr.Persistent())
}

func SetProject(rel Value, keys Value) Value {
	if IsNil(rel) {
		return NewSet()
	}
	if !isType[*setImpl](rel) {
		panic("project expects relation set and key sequence")
	}
	keyCursor := newSeqCursor(keys)
	keyList := make([]Value, 0)
	for {
		key, ok := keyCursor.nextOrDone()
		if !ok {
			break
		}
		keyList = append(keyList, key)
	}

	tr := hamt.NewSet[Value](Hash, valuesHamtEq).Transient()
	rel.setPointer().items.Range(func(row Value) bool {
		tr.Add(projectRow(row, keyList))
		return true
	})
	return newSetValue(tr.Persistent())
}

func SetRename(rel Value, keyMap Value) Value {
	if IsNil(rel) {
		return NewSet()
	}
	if !isType[*setImpl](rel) {
		panic("rename expects relation set and key-map")
	}
	tr := hamt.NewSet[Value](Hash, valuesHamtEq).Transient()
	rel.setPointer().items.Range(func(row Value) bool {
		tr.Add(RenameKeys(row, keyMap))
		return true
	})
	return newSetValue(tr.Persistent())
}

func projectRow(row Value, keys []Value) Value {
	if !isMap(row) && !isType[*dateImpl](row) && !isType[*recordImpl](row) {
		panic("project expects set of map-like values")
	}
	out := NewMap()
	for _, key := range keys {
		if Contains(row, key) {
			out = MapAssoc(out, key, Get(row, key))
		}
	}
	return out
}

func MapAssoc(coll Value, entries ...Value) Value {
	return coll.impl.assoc(coll, entries...)
}

func hashMapAssoc(coll Value, entries ...Value) Value {
	if len(entries) < 2 || len(entries)%2 != 0 {
		panic("assoc expects collection and key/value pairs")
	}
	items := coll.mapPointer().items
	if len(entries) == 2 {
		return newMapValue(items.Assoc(entries[0], entries[1]))
	}
	tr := items.Transient()
	for i := 0; i < len(entries); i += 2 {
		tr.Assoc(entries[i], entries[i+1])
	}
	return newMapValue(tr.Persistent())
}

func Dissoc(coll Value, keys ...Value) Value {
	return coll.impl.dissoc(coll, keys...)
}

func Get(coll Value, key Value, notFound ...Value) Value {
	missing := NilValue
	if len(notFound) > 1 {
		panic("get expects map, key, and optional default")
	}
	if len(notFound) == 1 {
		missing = notFound[0]
	}
	return fastGet(coll, key, missing)
}

func fastGet(coll, key, missing Value) Value {
	if kvs, ok := litPairs(coll); ok {
		if value, found := arrayMapLookup(kvs, key); found {
			return value
		}
		return missing
	}
	if m, ok := coll.impl.(*arrayMapImpl); ok {
		if value, found := arrayMapLookup(m.pairs(), key); found {
			return value
		}
		return missing
	}
	if m, ok := coll.impl.(*mapImpl); ok {
		if value, found := m.data.items.Get(key); found {
			return value
		}
		return missing
	}
	if m, ok := coll.impl.(*stringMapImpl); ok {
		return stringMapGet(m, key, missing)
	}
	return coll.impl.get(coll, key, missing)
}

func associativeIndex(key Value) (int, bool) {
	return key.impl.asIndex(key)
}

func Contains(coll Value, key Value) bool {
	return coll.impl.contains(coll, key)
}

func MapDissoc(coll Value, keys ...Value) Value {
	return Dissoc(coll, keys...)
}

func (v Value) MapLen() int {
	if kvs, ok := litPairs(v); ok {
		return len(kvs) / 2
	}
	if isType[*arrayMapImpl](v) {
		return asImpl[*arrayMapImpl](v, "MapLen").n / 2
	}
	if isType[*mapImpl](v) {
		return v.mapPointer().items.Len()
	}
	if m, ok := v.impl.(*stringMapImpl); ok {
		return len(m.data.items)
	}
	if sm, ok := v.impl.(*sortedMapImpl); ok {
		return sortedN(sm.root)
	}
	if om, ok := v.impl.(*orderedMapImpl); ok {
		return om.links.n
	}
	if isType[*dateImpl](v) {
		return len(dateEntries(v))
	}
	panic("MapLen called on non-map Value")
}

func pairsToEntries(kvs []Value) []MapEntry {
	entries := make([]MapEntry, len(kvs)/2)
	for i := 0; i < len(kvs); i += 2 {
		entries[i/2] = MapEntry{Key: kvs[i], Value: kvs[i+1]}
	}
	return entries
}

func unsortedMapEntries(v Value) []MapEntry {
	if kvs, ok := litPairs(v); ok {
		return pairsToEntries(kvs)
	}
	if am, ok := v.impl.(*arrayMapImpl); ok {
		entries := make([]MapEntry, 0, am.n/2)
		for i := 0; i < am.n; i += 2 {
			entries = append(entries, MapEntry{Key: am.kvs[i], Value: am.kvs[i+1]})
		}
		return entries
	}
	if sm, ok := v.impl.(*sortedMapImpl); ok {
		return sortedMapEntries(sm.root)
	}
	if om, ok := v.impl.(*orderedMapImpl); ok {
		return om.links.entries()
	}
	if m, ok := v.impl.(*stringMapImpl); ok {
		entries := make([]MapEntry, 0, len(m.data.items))
		for _, entry := range m.data.items {
			entries = append(entries, MapEntry{Key: entry.key, Value: entry.val})
		}
		return entries
	}
	entries := make([]MapEntry, 0, v.MapLen())
	v.mapPointer().items.Range(func(key, value Value) bool {
		entries = append(entries, MapEntry{Key: key, Value: value})
		return true
	})
	return entries
}

func (v Value) MapEntries() []MapEntry {
	if isType[*dateImpl](v) {
		return dateEntries(v)
	}
	if isType[*sortedMapImpl](v) || isType[*orderedMapImpl](v) {
		return unsortedMapEntries(v)
	}
	if m, ok := v.impl.(*stringMapImpl); ok {
		return stringMapSortedEntries(m)
	}
	entries := unsortedMapEntries(v)
	sort.Slice(entries, func(i, j int) bool {
		return valueLess(entries[i].Key, entries[j].Key)
	})
	return entries
}

// stringMapSortedEntries sorts raw Go strings. valueLess would quote each
// key on every comparison, which dominated group-by consumption.
func stringMapSortedEntries(m *stringMapImpl) []MapEntry {
	keys := make([]string, 0, len(m.data.items))
	for k := range m.data.items {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	entries := make([]MapEntry, len(keys))
	for i, k := range keys {
		entry := m.data.items[k]
		entries[i] = MapEntry{Key: entry.key, Value: entry.val}
	}
	return entries
}

func (v Value) SetLen() int {
	if s, ok := v.impl.(*sortedSetImpl); ok {
		return sortedN(s.root)
	}
	if s, ok := v.impl.(*orderedSetImpl); ok {
		return s.links.n
	}
	if !isType[*setImpl](v) {
		panic("SetLen called on non-set Value")
	}
	return v.setPointer().items.Len()
}

func (v Value) SetValues() []Value {
	if s, ok := v.impl.(*sortedSetImpl); ok {
		return sortedSetValues(s.root)
	}
	if s, ok := v.impl.(*orderedSetImpl); ok {
		return s.links.keys()
	}
	if !isType[*setImpl](v) {
		panic("SetValues called on non-set Value")
	}
	values := make([]Value, 0, v.SetLen())
	v.setPointer().items.Range(func(value Value) bool {
		values = append(values, value)
		return true
	})
	sort.Slice(values, func(i, j int) bool {
		return valueLess(values[i], values[j])
	})
	return values
}

func newMapValue(items hamt.Map[Value, Value]) Value {
	return Value{impl: &mapImpl{data: &mapData{items: items}}}
}

// stringMapImpl is a hash map whose keys are all strings. group-by of many
// unique names builds this instead of a Value HAMT. Mutation converts to HAMT.
type stringMapEntry struct {
	key Value
	val Value
}

type stringMapData struct {
	items map[string]stringMapEntry
}

type stringMapImpl struct {
	defaultImpl
	data *stringMapData
}

func newStringMap(items map[string]stringMapEntry) Value {
	return Value{impl: &stringMapImpl{data: &stringMapData{items: items}}}
}

func stringMapGet(m *stringMapImpl, key, missing Value) Value {
	s, ok := key.impl.(*stringImpl)
	if !ok {
		return missing
	}
	entry, found := m.data.items[s.value]
	if !found {
		return missing
	}
	return entry.val
}

func stringMapToHAMT(v Value) Value {
	data := asImpl[*stringMapImpl](v, "string map").data
	tr := hamt.NewMap[Value, Value](Hash, valuesHamtEq).Transient()
	for _, entry := range data.items {
		tr.Assoc(entry.key, entry.val)
	}
	return newMapValue(tr.Persistent())
}

func (stringMapImpl) hashImpl(v Value) uint64 { return mapsHash(v) }
func (stringMapImpl) eq(v Value, other Value) bool {
	return mapsEq(v, other)
}
func (stringMapImpl) typ(Value) Value { return typeMap }
func (stringMapImpl) String(v Value) string {
	return mapString(v)
}
func (stringMapImpl) assoc(v Value, entries ...Value) Value {
	return hashMapAssoc(stringMapToHAMT(v), entries...)
}
func (stringMapImpl) dissoc(v Value, keys ...Value) Value {
	hamtMap := stringMapToHAMT(v)
	return hamtMap.impl.dissoc(hamtMap, keys...)
}
func (stringMapImpl) get(v Value, key Value, missing Value) Value {
	return stringMapGet(asImpl[*stringMapImpl](v, "string map"), key, missing)
}
func (stringMapImpl) contains(v Value, key Value) bool {
	return stringMapHas(v, key)
}
func (stringMapImpl) find(v Value, key Value) Value {
	m := asImpl[*stringMapImpl](v, "string map")
	s, ok := key.impl.(*stringImpl)
	if !ok {
		return findEntry(key, Value{}, false)
	}
	entry, found := m.data.items[s.value]
	return findEntry(key, entry.val, found)
}
func (stringMapImpl) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (stringMapImpl) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (stringMapImpl) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (stringMapImpl) toNative(v Value) any { return nativeMap(v.MapEntries()) }
func (stringMapImpl) toJSON(v Value) (any, error) {
	return mapToJSONValue(v)
}
func (stringMapImpl) exMessage(v Value) Value {
	if msg, ok := mapLookup(v, exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (stringMapImpl) count(v Value) int      { return v.MapLen() }
func (stringMapImpl) isEmpty(v Value) bool   { return v.MapLen() == 0 }
func (stringMapImpl) notEmpty(v Value) Value { return notEmptyIf(v, v.MapLen() == 0) }
func (stringMapImpl) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (stringMapImpl) conj(v Value, entries ...Value) Value {
	hamtMap := stringMapToHAMT(v)
	return hamtMap.impl.conj(hamtMap, entries...)
}

func stringMapHas(v, key Value) bool {
	m := asImpl[*stringMapImpl](v, "string map")
	s, ok := key.impl.(*stringImpl)
	if !ok {
		return false
	}
	_, found := m.data.items[s.value]
	return found
}

func newSetValue(items hamt.Set[Value]) Value {
	return Value{impl: &setImpl{data: &setData{items: items}}}
}

func (v Value) mapPointer() *mapData {
	return asImpl[*mapImpl](v, "mapPointer called on non-map Value").data
}

func (v Value) setPointer() *setData {
	return asImpl[*setImpl](v, "setPointer called on non-set Value").data
}

type mapImpl struct {
	defaultImpl
	data *mapData
}

func (mapImpl) hashImpl(v Value) uint64 {
	return mapsHash(v)
}
func (mapImpl) eq(v Value, other Value) bool {
	return mapsEq(v, other)
}
func (mapImpl) typ(Value) Value { return typeMap }
func (mapImpl) String(v Value) string {
	return mapString(v)
}
func (mapImpl) assoc(v Value, entries ...Value) Value {
	return hashMapAssoc(v, entries...)
}
func (mapImpl) dissoc(v Value, keys ...Value) Value {
	items := v.mapPointer().items
	if len(keys) == 1 {
		return newMapValue(items.Dissoc(keys[0]))
	}
	tr := items.Transient()
	for _, key := range keys {
		tr.Dissoc(key)
	}
	return newMapValue(tr.Persistent())
}
func (mapImpl) get(v Value, key Value, missing Value) Value {
	value, ok := v.mapPointer().items.Get(key)
	if !ok {
		return missing
	}
	return value
}
func (mapImpl) contains(v Value, key Value) bool {
	_, ok := v.mapPointer().items.Get(key)
	return ok
}
func (mapImpl) find(v Value, key Value) Value {
	value, ok := v.mapPointer().items.Get(key)
	return findEntry(key, value, ok)
}
func (mapImpl) keys(v Value) Value { return mapEntryKeys(v.MapEntries()) }
func (mapImpl) vals(v Value) Value { return mapEntryVals(v.MapEntries()) }
func (mapImpl) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(v.MapEntries())
}
func (mapImpl) toNative(v Value) any {
	return nativeMap(v.MapEntries())
}
func (mapImpl) toJSON(v Value) (any, error) {
	return mapToJSONValue(v)
}
func (mapImpl) exMessage(v Value) Value {
	if msg, ok := mapLookup(v, exMessageKey); ok {
		return msg
	}
	return NilValue
}
func (mapImpl) count(v Value) int      { return v.MapLen() }
func (mapImpl) isEmpty(v Value) bool   { return v.MapLen() == 0 }
func (mapImpl) notEmpty(v Value) Value { return notEmptyIf(v, v.MapLen() == 0) }
func (mapImpl) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (mapImpl) conj(v Value, entries ...Value) Value {
	tr := v.mapPointer().items.Transient()
	for _, entry := range entries {
		if isMap(entry) {
			for _, mapEntry := range unsortedMapEntries(entry) {
				tr.Assoc(mapEntry.Key, mapEntry.Value)
			}
			continue
		}
		key, value := conjMapEntry(entry)
		tr.Assoc(key, value)
	}
	return newMapValue(tr.Persistent())
}

type setImpl struct {
	defaultImpl
	data *setData
}

func (setImpl) hashImpl(v Value) uint64 {
	return setsHash(v)
}
func (setImpl) eq(v Value, other Value) bool {
	return setsEq(v, other)
}
func (setImpl) typ(Value) Value { return typeSet }
func (setImpl) String(v Value) string {
	values := v.SetValues()
	var out strings.Builder
	out.WriteString("#{")
	for i, value := range values {
		if i > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(inspectString(value))
	}
	out.WriteByte('}')
	return out.String()
}
func (setImpl) get(v Value, key Value, missing Value) Value {
	if v.setPointer().items.Has(key) {
		return key
	}
	return missing
}
func (setImpl) contains(v Value, key Value) bool {
	return v.setPointer().items.Has(key)
}
func (setImpl) first(v Value) Value {
	values := v.SetValues()
	if len(values) == 0 {
		return NilValue
	}
	return values[0]
}
func (setImpl) rest(v Value) Value {
	values := v.SetValues()
	if len(values) <= 1 {
		return NewArray()
	}
	return NewArray(values[1:]...)
}
func (setImpl) next(v Value) Value {
	rest := Rest(v)
	return nextIfEmpty(rest, rest.ArrayLen() == 0)
}
func (setImpl) seqCursor(v Value) seqCursor {
	return arraySeqCursor(v.SetValues())
}
func (setImpl) toNative(v Value) any {
	return nativeSeq(v.SetValues())
}
func (setImpl) toJSON(v Value) (any, error) {
	return arrayToJSONValue(v.SetValues())
}
func (setImpl) count(v Value) int      { return v.SetLen() }
func (setImpl) isEmpty(v Value) bool   { return v.SetLen() == 0 }
func (setImpl) notEmpty(v Value) Value { return notEmptyIf(v, v.SetLen() == 0) }
func (setImpl) conj(v Value, entries ...Value) Value {
	tr := v.setPointer().items.Transient()
	for _, item := range entries {
		tr.Add(item)
	}
	return newSetValue(tr.Persistent())
}
func (setImpl) apply(v Value, args ...Value) Value {
	if len(args) != 1 && len(args) != 2 {
		panic("set invocation expects value and optional default")
	}
	if Contains(v, args[0]) {
		return args[0]
	}
	if len(args) == 2 {
		return args[1]
	}
	return NilValue
}
