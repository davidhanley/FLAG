package runtime

import "strings"

// Persistent sorted maps and sets: AVL trees of Values. type-of stays :map / :set.
// Keys (map) and members (set) are ordered by compare, or by a FLAG comparator
// that returns a number (neg / 0 / pos), like Clojure sorted-map-by.

type sortedCmp struct {
	fn Value // zero Value → default Compare
}

func (c sortedCmp) order(a, b Value) int {
	if c.fn.impl == nil {
		return compareOrder(a, b)
	}
	r := Call2(c.fn, a, b)
	if _, ok := r.impl.(boolImpl); ok {
		if IsTruthy(r) {
			return -1
		}
		if IsTruthy(Call2(c.fn, b, a)) {
			return 1
		}
		return 0
	}
	return compareToZero(r)
}

func compareOrder(a, b Value) int {
	return int(Compare(a, b).Long())
}

func compareToZero(v Value) int {
	if _, ok := v.impl.(longImpl); ok {
		n := v.Long()
		if n < 0 {
			return -1
		}
		if n > 0 {
			return 1
		}
		return 0
	}
	if v.impl.isNumeric(v) {
		return compareNumeric(v, NewLong(0))
	}
	panic("sorted comparator must return a number")
}

type sortedNode struct {
	key, val    Value
	left, right *sortedNode
	h           int8
	n           int
}

func sortedH(n *sortedNode) int8 {
	if n == nil {
		return 0
	}
	return n.h
}

func sortedN(n *sortedNode) int {
	if n == nil {
		return 0
	}
	return n.n
}

func sortedMake(key, val Value, left, right *sortedNode) *sortedNode {
	lh, rh := sortedH(left), sortedH(right)
	h := lh
	if rh > h {
		h = rh
	}
	return &sortedNode{key: key, val: val, left: left, right: right, h: h + 1, n: 1 + sortedN(left) + sortedN(right)}
}

func sortedBal(n *sortedNode) int {
	if n == nil {
		return 0
	}
	return int(sortedH(n.left) - sortedH(n.right))
}

func sortedRotateR(n *sortedNode) *sortedNode {
	l := n.left
	return sortedMake(l.key, l.val, l.left, sortedMake(n.key, n.val, l.right, n.right))
}

func sortedRotateL(n *sortedNode) *sortedNode {
	r := n.right
	return sortedMake(r.key, r.val, sortedMake(n.key, n.val, n.left, r.left), r.right)
}

func sortedRebalance(n *sortedNode) *sortedNode {
	b := sortedBal(n)
	if b > 1 {
		if sortedBal(n.left) < 0 {
			n = sortedMake(n.key, n.val, sortedRotateL(n.left), n.right)
		}
		return sortedRotateR(n)
	}
	if b < -1 {
		if sortedBal(n.right) > 0 {
			n = sortedMake(n.key, n.val, n.left, sortedRotateR(n.right))
		}
		return sortedRotateL(n)
	}
	return n
}

func sortedAssoc(n *sortedNode, key, val Value, cmp func(a, b Value) int) *sortedNode {
	if n == nil {
		return sortedMake(key, val, nil, nil)
	}
	c := cmp(key, n.key)
	if c == 0 {
		if Eq(val, n.val) {
			return n
		}
		return sortedMake(key, val, n.left, n.right)
	}
	if c < 0 {
		left := sortedAssoc(n.left, key, val, cmp)
		if left == n.left {
			return n
		}
		return sortedRebalance(sortedMake(n.key, n.val, left, n.right))
	}
	right := sortedAssoc(n.right, key, val, cmp)
	if right == n.right {
		return n
	}
	return sortedRebalance(sortedMake(n.key, n.val, n.left, right))
}

func sortedMin(n *sortedNode) *sortedNode {
	for n.left != nil {
		n = n.left
	}
	return n
}

func sortedDissoc(n *sortedNode, key Value, cmp func(a, b Value) int) *sortedNode {
	if n == nil {
		return nil
	}
	c := cmp(key, n.key)
	if c < 0 {
		left := sortedDissoc(n.left, key, cmp)
		if left == n.left {
			return n
		}
		return sortedRebalance(sortedMake(n.key, n.val, left, n.right))
	}
	if c > 0 {
		right := sortedDissoc(n.right, key, cmp)
		if right == n.right {
			return n
		}
		return sortedRebalance(sortedMake(n.key, n.val, n.left, right))
	}
	if n.left == nil {
		return n.right
	}
	if n.right == nil {
		return n.left
	}
	succ := sortedMin(n.right)
	return sortedRebalance(sortedMake(succ.key, succ.val, n.left, sortedDissoc(n.right, succ.key, cmp)))
}

func sortedGet(n *sortedNode, key Value, cmp func(a, b Value) int) (Value, bool) {
	for n != nil {
		c := cmp(key, n.key)
		if c == 0 {
			return n.val, true
		}
		if c < 0 {
			n = n.left
		} else {
			n = n.right
		}
	}
	return Value{}, false
}

func sortedInorder(n *sortedNode, visit func(*sortedNode) bool) bool {
	if n == nil {
		return true
	}
	if !sortedInorder(n.left, visit) {
		return false
	}
	if !visit(n) {
		return false
	}
	return sortedInorder(n.right, visit)
}

func sortedMapEntries(n *sortedNode) []MapEntry {
	entries := make([]MapEntry, 0, sortedN(n))
	sortedInorder(n, func(node *sortedNode) bool {
		entries = append(entries, MapEntry{Key: node.key, Value: node.val})
		return true
	})
	return entries
}

func sortedSetValues(n *sortedNode) []Value {
	values := make([]Value, 0, sortedN(n))
	sortedInorder(n, func(node *sortedNode) bool {
		values = append(values, node.key)
		return true
	})
	return values
}

type sortedMapImpl struct {
	defaultImpl
	root *sortedNode
	cmp  sortedCmp
}

type sortedSetImpl struct {
	defaultImpl
	root *sortedNode
	cmp  sortedCmp
}

func isSorted(v Value) bool {
	switch v.impl.(type) {
	case *sortedMapImpl, *sortedSetImpl:
		return true
	default:
		return false
	}
}

func isSet(v Value) bool {
	switch v.impl.(type) {
	case *setImpl, *sortedSetImpl, *orderedSetImpl:
		return true
	default:
		return false
	}
}

func preservesSetType(v Value) bool {
	switch v.impl.(type) {
	case *sortedSetImpl, *orderedSetImpl:
		return true
	default:
		return false
	}
}

func emptySetLike(set Value) Value {
	if s, ok := set.impl.(*sortedSetImpl); ok {
		return Value{impl: &sortedSetImpl{cmp: s.cmp}}
	}
	if _, ok := set.impl.(*orderedSetImpl); ok {
		return emptyOrderedSet()
	}
	return NewSet()
}

func forEachSet(set Value, f func(Value) bool) {
	switch impl := set.impl.(type) {
	case *setImpl:
		impl.data.items.Range(func(value Value) bool {
			return f(value)
		})
	case *sortedSetImpl:
		sortedInorder(impl.root, func(n *sortedNode) bool {
			return f(n.key)
		})
	case *orderedSetImpl:
		impl.links.forEach(func(key Value, _ omLink) bool {
			return f(key)
		})
	default:
		panic("forEachSet called on non-set Value")
	}
}

func setsHash(v Value) uint64 {
	h := hashSeedSet
	n := uint64(0)
	forEachSet(v, func(value Value) bool {
		h += Hash(value)
		n++
		return true
	})
	return mix(h, n)
}

func setsEq(a, b Value) bool {
	if !isSet(b) || a.SetLen() != b.SetLen() {
		return false
	}
	eq := true
	forEachSet(a, func(value Value) bool {
		if !Contains(b, value) {
			eq = false
			return false
		}
		return true
	})
	return eq
}

func NewSortedMap(entries ...Value) Value {
	return newSortedMap(sortedCmp{}, entries)
}

func NewSortedMapBy(cmpFn Value, entries ...Value) Value {
	if cmpFn.impl == nil {
		panic("sorted-map-by expects a comparator")
	}
	return newSortedMap(sortedCmp{fn: cmpFn}, entries)
}

func newSortedMap(cmp sortedCmp, entries []Value) Value {
	if len(entries)%2 != 0 {
		panic("sorted-map expects key/value pairs")
	}
	var root *sortedNode
	order := cmp.order
	for i := 0; i < len(entries); i += 2 {
		root = sortedAssoc(root, entries[i], entries[i+1], order)
	}
	return Value{impl: &sortedMapImpl{root: root, cmp: cmp}}
}

func NewSortedSet(values ...Value) Value {
	return newSortedSet(sortedCmp{}, values)
}

func NewSortedSetBy(cmpFn Value, values ...Value) Value {
	if cmpFn.impl == nil {
		panic("sorted-set-by expects a comparator")
	}
	return newSortedSet(sortedCmp{fn: cmpFn}, values)
}

func newSortedSet(cmp sortedCmp, values []Value) Value {
	var root *sortedNode
	order := cmp.order
	for _, v := range values {
		root = sortedAssoc(root, v, v, order)
	}
	return Value{impl: &sortedSetImpl{root: root, cmp: cmp}}
}

func (sortedMapImpl) hashImpl(v Value) uint64 { return mapsHash(v) }
func (sortedMapImpl) eq(v Value, other Value) bool {
	return mapsEq(v, other)
}
func (sortedMapImpl) typ(Value) Value { return typeMap }
func (sortedMapImpl) String(v Value) string {
	return mapString(v)
}
func (sortedMapImpl) assoc(v Value, entries ...Value) Value {
	if len(entries) < 2 || len(entries)%2 != 0 {
		panic("assoc expects collection and key/value pairs")
	}
	impl := asImpl[*sortedMapImpl](v, "sorted-map assoc")
	root := impl.root
	order := impl.cmp.order
	for i := 0; i < len(entries); i += 2 {
		root = sortedAssoc(root, entries[i], entries[i+1], order)
	}
	if root == impl.root {
		return v
	}
	return Value{impl: &sortedMapImpl{root: root, cmp: impl.cmp}}
}
func (sortedMapImpl) dissoc(v Value, keys ...Value) Value {
	impl := asImpl[*sortedMapImpl](v, "sorted-map dissoc")
	root := impl.root
	order := impl.cmp.order
	for _, key := range keys {
		root = sortedDissoc(root, key, order)
	}
	if root == impl.root {
		return v
	}
	return Value{impl: &sortedMapImpl{root: root, cmp: impl.cmp}}
}
func (sortedMapImpl) get(v Value, key Value, missing Value) Value {
	impl := asImpl[*sortedMapImpl](v, "sorted-map get")
	value, ok := sortedGet(impl.root, key, impl.cmp.order)
	if !ok {
		return missing
	}
	return value
}
func (sortedMapImpl) contains(v Value, key Value) bool {
	impl := asImpl[*sortedMapImpl](v, "sorted-map contains")
	_, ok := sortedGet(impl.root, key, impl.cmp.order)
	return ok
}
func (sortedMapImpl) find(v Value, key Value) Value {
	impl := asImpl[*sortedMapImpl](v, "sorted-map find")
	value, ok := sortedGet(impl.root, key, impl.cmp.order)
	return findEntry(key, value, ok)
}
func (sortedMapImpl) keys(v Value) Value {
	return mapEntryKeys(sortedMapEntries(asImpl[*sortedMapImpl](v, "sorted-map keys").root))
}
func (sortedMapImpl) vals(v Value) Value {
	return mapEntryVals(sortedMapEntries(asImpl[*sortedMapImpl](v, "sorted-map vals").root))
}
func (sortedMapImpl) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(sortedMapEntries(asImpl[*sortedMapImpl](v, "sorted-map seq").root))
}
func (sortedMapImpl) toNative(v Value) any {
	return nativeMap(sortedMapEntries(asImpl[*sortedMapImpl](v, "sorted-map toNative").root))
}
func (sortedMapImpl) toJSON(v Value) (any, error) {
	return mapToJSONValue(v)
}
func (sortedMapImpl) count(v Value) int {
	return sortedN(asImpl[*sortedMapImpl](v, "sorted-map count").root)
}
func (sortedMapImpl) isEmpty(v Value) bool {
	return sortedN(asImpl[*sortedMapImpl](v, "sorted-map empty?").root) == 0
}
func (sortedMapImpl) notEmpty(v Value) Value {
	return notEmptyIf(v, sortedN(asImpl[*sortedMapImpl](v, "sorted-map not-empty").root) == 0)
}
func (sortedMapImpl) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (sortedMapImpl) conj(v Value, entries ...Value) Value {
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

func (sortedSetImpl) hashImpl(v Value) uint64 { return setsHash(v) }
func (sortedSetImpl) eq(v Value, other Value) bool {
	return setsEq(v, other)
}
func (sortedSetImpl) typ(Value) Value { return typeSet }
func (sortedSetImpl) String(v Value) string {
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
func (sortedSetImpl) get(v Value, key Value, missing Value) Value {
	impl := asImpl[*sortedSetImpl](v, "sorted-set get")
	if _, ok := sortedGet(impl.root, key, impl.cmp.order); ok {
		return key
	}
	return missing
}
func (sortedSetImpl) contains(v Value, key Value) bool {
	impl := asImpl[*sortedSetImpl](v, "sorted-set contains")
	_, ok := sortedGet(impl.root, key, impl.cmp.order)
	return ok
}
func (sortedSetImpl) first(v Value) Value {
	values := v.SetValues()
	if len(values) == 0 {
		return NilValue
	}
	return values[0]
}
func (sortedSetImpl) rest(v Value) Value {
	values := v.SetValues()
	if len(values) <= 1 {
		return NewArray()
	}
	return NewArray(values[1:]...)
}
func (sortedSetImpl) next(v Value) Value {
	rest := Rest(v)
	return nextIfEmpty(rest, rest.ArrayLen() == 0)
}
func (sortedSetImpl) seqCursor(v Value) seqCursor {
	return arraySeqCursor(v.SetValues())
}
func (sortedSetImpl) toNative(v Value) any {
	return nativeSeq(v.SetValues())
}
func (sortedSetImpl) toJSON(v Value) (any, error) {
	return arrayToJSONValue(v.SetValues())
}
func (sortedSetImpl) count(v Value) int {
	return sortedN(asImpl[*sortedSetImpl](v, "sorted-set count").root)
}
func (sortedSetImpl) isEmpty(v Value) bool {
	return sortedN(asImpl[*sortedSetImpl](v, "sorted-set empty?").root) == 0
}
func (sortedSetImpl) notEmpty(v Value) Value {
	return notEmptyIf(v, sortedN(asImpl[*sortedSetImpl](v, "sorted-set not-empty").root) == 0)
}
func (sortedSetImpl) conj(v Value, entries ...Value) Value {
	impl := asImpl[*sortedSetImpl](v, "sorted-set conj")
	root := impl.root
	order := impl.cmp.order
	for _, item := range entries {
		root = sortedAssoc(root, item, item, order)
	}
	if root == impl.root {
		return v
	}
	return Value{impl: &sortedSetImpl{root: root, cmp: impl.cmp}}
}
func (sortedSetImpl) apply(v Value, args ...Value) Value {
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
