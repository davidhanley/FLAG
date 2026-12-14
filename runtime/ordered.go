package runtime

import (
	"flag-lang/runtime/hamt"
	"strings"
)

// Persistent insertion-ordered maps and sets: HAMT lookup plus a doubly linked
// key chain. type-of stays :map / :set. {} / #{} stay unordered. No transients.

type omLink struct {
	val              Value
	prev, next       Value
	hasPrev, hasNext bool
}

type orderedLinks struct {
	items      hamt.Map[Value, omLink]
	head, tail Value
	n          int
}

type orderedMapImpl struct {
	defaultImpl
	links orderedLinks
}

type orderedSetImpl struct {
	defaultImpl
	links orderedLinks
}

func emptyLinkMap() hamt.Map[Value, omLink] {
	return hamt.NewMap[Value, omLink](Hash, valuesHamtEq)
}

func emptyOrderedLinks() orderedLinks {
	return orderedLinks{items: emptyLinkMap(), head: NilValue, tail: NilValue}
}

func isOrdered(v Value) bool {
	switch v.impl.(type) {
	case *orderedMapImpl, *orderedSetImpl:
		return true
	default:
		return false
	}
}

func NewOrderedMap(entries ...Value) Value {
	return newOrderedMap(entries)
}

func newOrderedMap(entries []Value) Value {
	if len(entries)%2 != 0 {
		panic("ordered-map expects key/value pairs")
	}
	tr := emptyLinkMap().Transient()
	head, tail := NilValue, NilValue
	n := 0
	for i := 0; i < len(entries); i += 2 {
		k, val := entries[i], entries[i+1]
		if link, ok := tr.Get(k); ok {
			if Eq(link.val, val) {
				continue
			}
			link.val = val
			tr.Assoc(k, link)
			continue
		}
		link := omLink{val: val, prev: tail, hasPrev: n > 0}
		tr.Assoc(k, link)
		if n == 0 {
			head, tail = k, k
		} else {
			prev, ok := tr.Get(tail)
			if !ok {
				panic("ordered-map tail missing")
			}
			prev.next = k
			prev.hasNext = true
			tr.Assoc(tail, prev)
			tail = k
		}
		n++
	}
	return Value{impl: &orderedMapImpl{links: orderedLinks{items: tr.Persistent(), head: head, tail: tail, n: n}}}
}

func NewOrderedSet(values ...Value) Value {
	return newOrderedSet(values)
}

func emptyOrderedSet() Value {
	return Value{impl: &orderedSetImpl{links: emptyOrderedLinks()}}
}

func newOrderedSet(values []Value) Value {
	tr := emptyLinkMap().Transient()
	head, tail := NilValue, NilValue
	n := 0
	for _, v := range values {
		if _, ok := tr.Get(v); ok {
			continue
		}
		link := omLink{val: v, prev: tail, hasPrev: n > 0}
		tr.Assoc(v, link)
		if n == 0 {
			head, tail = v, v
		} else {
			prev, ok := tr.Get(tail)
			if !ok {
				panic("ordered-set tail missing")
			}
			prev.next = v
			prev.hasNext = true
			tr.Assoc(tail, prev)
			tail = v
		}
		n++
	}
	return Value{impl: &orderedSetImpl{links: orderedLinks{items: tr.Persistent(), head: head, tail: tail, n: n}}}
}

func (o orderedLinks) assoc(key, val Value) orderedLinks {
	if link, ok := o.items.Get(key); ok {
		if Eq(link.val, val) {
			return o
		}
		link.val = val
		return orderedLinks{items: o.items.Assoc(key, link), head: o.head, tail: o.tail, n: o.n}
	}
	link := omLink{val: val, prev: o.tail, hasPrev: o.n > 0}
	items := o.items.Assoc(key, link)
	if o.n == 0 {
		return orderedLinks{items: items, head: key, tail: key, n: 1}
	}
	prev, ok := items.Get(o.tail)
	if !ok {
		panic("ordered collection tail missing")
	}
	prev.next = key
	prev.hasNext = true
	items = items.Assoc(o.tail, prev)
	return orderedLinks{items: items, head: o.head, tail: key, n: o.n + 1}
}

func (o orderedLinks) dissoc(key Value) orderedLinks {
	link, ok := o.items.Get(key)
	if !ok {
		return o
	}
	items := o.items.Dissoc(key)
	head, tail := o.head, o.tail
	if link.hasPrev {
		p, ok := items.Get(link.prev)
		if !ok {
			panic("ordered collection prev missing")
		}
		p.next = link.next
		p.hasNext = link.hasNext
		items = items.Assoc(link.prev, p)
	} else if link.hasNext {
		head = link.next
	}
	if link.hasNext {
		nx, ok := items.Get(link.next)
		if !ok {
			panic("ordered collection next missing")
		}
		nx.prev = link.prev
		nx.hasPrev = link.hasPrev
		items = items.Assoc(link.next, nx)
	} else if link.hasPrev {
		tail = link.prev
	}
	n := o.n - 1
	if n == 0 {
		return orderedLinks{items: items, head: NilValue, tail: NilValue, n: 0}
	}
	return orderedLinks{items: items, head: head, tail: tail, n: n}
}

func (o orderedLinks) forEach(f func(key Value, link omLink) bool) {
	if o.n == 0 {
		return
	}
	k := o.head
	for i := 0; i < o.n; i++ {
		link, ok := o.items.Get(k)
		if !ok {
			panic("ordered collection key missing")
		}
		if !f(k, link) {
			return
		}
		if !link.hasNext {
			return
		}
		k = link.next
	}
}

func (o orderedLinks) entries() []MapEntry {
	entries := make([]MapEntry, 0, o.n)
	o.forEach(func(key Value, link omLink) bool {
		entries = append(entries, MapEntry{Key: key, Value: link.val})
		return true
	})
	return entries
}

func (o orderedLinks) keys() []Value {
	keys := make([]Value, 0, o.n)
	o.forEach(func(key Value, _ omLink) bool {
		keys = append(keys, key)
		return true
	})
	return keys
}

func (orderedMapImpl) hashImpl(v Value) uint64 { return mapsHash(v) }
func (orderedMapImpl) eq(v Value, other Value) bool {
	return mapsEq(v, other)
}
func (orderedMapImpl) typ(Value) Value { return typeMap }
func (orderedMapImpl) String(v Value) string {
	return mapString(v)
}
func (orderedMapImpl) assoc(v Value, entries ...Value) Value {
	if len(entries) < 2 || len(entries)%2 != 0 {
		panic("assoc expects collection and key/value pairs")
	}
	impl := asImpl[*orderedMapImpl](v, "ordered-map assoc")
	links := impl.links
	for i := 0; i < len(entries); i += 2 {
		links = links.assoc(entries[i], entries[i+1])
	}
	return Value{impl: &orderedMapImpl{links: links}}
}
func (orderedMapImpl) dissoc(v Value, keys ...Value) Value {
	impl := asImpl[*orderedMapImpl](v, "ordered-map dissoc")
	links := impl.links
	for _, key := range keys {
		links = links.dissoc(key)
	}
	return Value{impl: &orderedMapImpl{links: links}}
}
func (orderedMapImpl) get(v Value, key Value, missing Value) Value {
	impl := asImpl[*orderedMapImpl](v, "ordered-map get")
	link, ok := impl.links.items.Get(key)
	if !ok {
		return missing
	}
	return link.val
}
func (orderedMapImpl) contains(v Value, key Value) bool {
	impl := asImpl[*orderedMapImpl](v, "ordered-map contains")
	_, ok := impl.links.items.Get(key)
	return ok
}
func (orderedMapImpl) find(v Value, key Value) Value {
	impl := asImpl[*orderedMapImpl](v, "ordered-map find")
	link, ok := impl.links.items.Get(key)
	if !ok {
		return findEntry(key, Value{}, false)
	}
	return findEntry(key, link.val, true)
}
func (orderedMapImpl) keys(v Value) Value {
	return mapEntryKeys(asImpl[*orderedMapImpl](v, "ordered-map keys").links.entries())
}
func (orderedMapImpl) vals(v Value) Value {
	return mapEntryVals(asImpl[*orderedMapImpl](v, "ordered-map vals").links.entries())
}
func (orderedMapImpl) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(asImpl[*orderedMapImpl](v, "ordered-map seq").links.entries())
}
func (orderedMapImpl) toNative(v Value) any {
	return nativeMap(asImpl[*orderedMapImpl](v, "ordered-map toNative").links.entries())
}
func (orderedMapImpl) toJSON(v Value) (any, error) {
	return mapToJSONValue(v)
}
func (orderedMapImpl) count(v Value) int {
	return asImpl[*orderedMapImpl](v, "ordered-map count").links.n
}
func (orderedMapImpl) isEmpty(v Value) bool {
	return asImpl[*orderedMapImpl](v, "ordered-map empty?").links.n == 0
}
func (orderedMapImpl) notEmpty(v Value) Value {
	return notEmptyIf(v, asImpl[*orderedMapImpl](v, "ordered-map not-empty").links.n == 0)
}
func (orderedMapImpl) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (orderedMapImpl) conj(v Value, entries ...Value) Value {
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

func (orderedSetImpl) hashImpl(v Value) uint64 { return setsHash(v) }
func (orderedSetImpl) eq(v Value, other Value) bool {
	return setsEq(v, other)
}
func (orderedSetImpl) typ(Value) Value { return typeSet }
func (orderedSetImpl) String(v Value) string {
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
func (orderedSetImpl) get(v Value, key Value, missing Value) Value {
	impl := asImpl[*orderedSetImpl](v, "ordered-set get")
	if _, ok := impl.links.items.Get(key); ok {
		return key
	}
	return missing
}
func (orderedSetImpl) contains(v Value, key Value) bool {
	impl := asImpl[*orderedSetImpl](v, "ordered-set contains")
	_, ok := impl.links.items.Get(key)
	return ok
}
func (orderedSetImpl) first(v Value) Value {
	impl := asImpl[*orderedSetImpl](v, "ordered-set first")
	if impl.links.n == 0 {
		return NilValue
	}
	return impl.links.head
}
func (orderedSetImpl) rest(v Value) Value {
	values := v.SetValues()
	if len(values) <= 1 {
		return NewArray()
	}
	return NewArray(values[1:]...)
}
func (orderedSetImpl) next(v Value) Value {
	rest := Rest(v)
	return nextIfEmpty(rest, rest.ArrayLen() == 0)
}
func (orderedSetImpl) seqCursor(v Value) seqCursor {
	return arraySeqCursor(v.SetValues())
}
func (orderedSetImpl) toNative(v Value) any {
	return nativeSeq(v.SetValues())
}
func (orderedSetImpl) toJSON(v Value) (any, error) {
	return arrayToJSONValue(v.SetValues())
}
func (orderedSetImpl) count(v Value) int {
	return asImpl[*orderedSetImpl](v, "ordered-set count").links.n
}
func (orderedSetImpl) isEmpty(v Value) bool {
	return asImpl[*orderedSetImpl](v, "ordered-set empty?").links.n == 0
}
func (orderedSetImpl) notEmpty(v Value) Value {
	return notEmptyIf(v, asImpl[*orderedSetImpl](v, "ordered-set not-empty").links.n == 0)
}
func (orderedSetImpl) conj(v Value, entries ...Value) Value {
	impl := asImpl[*orderedSetImpl](v, "ordered-set conj")
	links := impl.links
	for _, item := range entries {
		links = links.assoc(item, item)
	}
	return Value{impl: &orderedSetImpl{links: links}}
}
func (orderedSetImpl) apply(v Value, args ...Value) Value {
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
