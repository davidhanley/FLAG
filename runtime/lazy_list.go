package runtime

import (
	"sync"
	"unsafe"
)

type lazyNextFn func() (Value, bool)

// lazyChunkSize matches Clojure's chunk-first batch. Realizing one cell at a
// time dominated vec/map pipelines (FRS scoring).
const lazyChunkSize = 32

type lazyChunk struct {
	vals []Value
	next *lazyChunk
}

type lazyListState struct {
	mu   sync.Mutex
	next lazyNextFn
	head *lazyChunk
	tail *lazyChunk
	done bool
}

// lazyListView is one position in a shared lazy list.
// init=false is the start (head not yet bound). init=true and chunk=nil is empty.
type lazyListView struct {
	state  *lazyListState
	chunk  *lazyChunk
	offset int
	init   bool
	index  int
}

func NewLazyList(next lazyNextFn) Value {
	if next == nil {
		panic("NewLazyList expects non-nil producer")
	}
	return newLazyListValue(&lazyListState{next: next}, -1, 0)
}

func newLazyListValue(state *lazyListState, remaining int64, index int) Value {
	if state == nil {
		panic("lazy list expects non-nil state")
	}
	view := &lazyListView{state: state, index: index}
	return Value{d: packLong(remaining), impl: &lazyListImpl{view: view}}
}

func (v Value) lazyListViewPointer() *lazyListView {
	return asImpl[*lazyListImpl](v, "lazyListViewPointer called on non-lazy-list Value").view
}

func (v Value) lazyListPointer() *lazyListState {
	return v.lazyListViewPointer().state
}

func (v Value) lazyListIndex() int {
	return v.lazyListViewPointer().index
}

func (v Value) lazyListRemainingHint() int64 {
	if !isType[*lazyListImpl](v) {
		panic("lazyListRemainingHint called on non-lazy-list Value")
	}
	return v.Long()
}

func lazyPeek(list Value) (Value, bool) {
	view := list.lazyListViewPointer()
	s := view.state
	s.mu.Lock()
	defer s.mu.Unlock()
	chunk, offset, ok := s.realize(view)
	if !ok {
		return Value{}, false
	}
	return chunk.vals[offset], true
}

func lazyTail(list Value) Value {
	view := list.lazyListViewPointer()
	s := view.state
	s.mu.Lock()
	chunk, offset, ok := s.realize(view)
	var next *lazyChunk
	nextOffset := 0
	if ok {
		next, nextOffset = s.step(chunk, offset)
	}
	remaining := int64(-1)
	if hint := list.lazyListRemainingHint(); hint >= 0 {
		if hint > 0 {
			remaining = hint - 1
		} else {
			remaining = 0
		}
	}
	s.mu.Unlock()
	out := newLazyListValue(s, remaining, view.index+1)
	outView := out.lazyListViewPointer()
	outView.init = true
	outView.chunk = next
	outView.offset = nextOffset
	return out
}

func (s *lazyListState) realize(view *lazyListView) (*lazyChunk, int, bool) {
	if view.init {
		if view.chunk == nil || view.offset >= len(view.chunk.vals) {
			return nil, 0, false
		}
		return view.chunk, view.offset, true
	}
	if s.head == nil && !s.produceChunk() {
		view.init = true
		view.chunk = nil
		return nil, 0, false
	}
	view.init = true
	view.chunk = s.head
	view.offset = 0
	return view.chunk, 0, true
}

// step advances one element. Caller holds s.mu.
func (s *lazyListState) step(chunk *lazyChunk, offset int) (*lazyChunk, int) {
	if offset+1 < len(chunk.vals) {
		return chunk, offset + 1
	}
	if chunk.next == nil && !s.done {
		s.produceChunk()
	}
	return chunk.next, 0
}

func (s *lazyListState) produceChunk() bool {
	if s.done {
		return false
	}
	vals := make([]Value, 0, lazyChunkSize)
	for len(vals) < lazyChunkSize {
		next, ok := s.next()
		if !ok {
			s.done = true
			break
		}
		vals = append(vals, next)
	}
	if len(vals) == 0 {
		return false
	}
	chunk := &lazyChunk{vals: vals}
	if s.head == nil {
		s.head = chunk
		s.tail = chunk
		return true
	}
	s.tail.next = chunk
	s.tail = chunk
	return true
}

type lazyListImpl struct {
	defaultImpl
	view *lazyListView
}

func (lazyListImpl) hashImpl(v Value) uint64 {
	return hashPointer(hashSeedLazy, uintptr(unsafe.Pointer(v.lazyListPointer())))
}
func (lazyListImpl) typ(Value) Value { return typeLazyList }
func (lazyListImpl) String(Value) string {
	return "#<lazy-list>"
}
func (lazyListImpl) first(v Value) Value {
	next, ok := lazyPeek(v)
	if !ok {
		return NilValue
	}
	return next
}
func (lazyListImpl) rest(v Value) Value {
	return lazyTail(v)
}
func (lazyListImpl) next(v Value) Value {
	rest := lazyTail(v)
	_, ok := lazyPeek(rest)
	return nextIfEmpty(rest, !ok)
}
func (lazyListImpl) last(v Value) Value {
	cursor := newSeqCursor(v)
	last := NilValue
	for {
		next, ok := cursor.nextOrDone()
		if !ok {
			return last
		}
		last = next
	}
}
func (lazyListImpl) count(v Value) int {
	if hint := v.lazyListRemainingHint(); hint >= 0 {
		return int(hint)
	}
	cursor := newSeqCursor(v)
	count := 0
	for {
		_, ok := cursor.nextOrDone()
		if !ok {
			break
		}
		count++
	}
	return count
}
func (lazyListImpl) isEmpty(v Value) bool {
	_, ok := lazyPeek(v)
	return !ok
}
func (lazyListImpl) notEmpty(v Value) Value {
	_, ok := lazyPeek(v)
	return notEmptyIf(v, !ok)
}
func (lazyListImpl) nth(Value, int, Value, bool) Value {
	panic("nth does not support list or lazy-list; use slow-nth")
}
func (lazyListImpl) slowNth(v Value, i int, missing Value, hasMissing bool) Value {
	return slowNthWalk(v, i, missing, hasMissing)
}
func (lazyListImpl) drop(v Value, n int) Value {
	out := v
	for i := 0; i < n; i++ {
		if got := First(out); IsNil(got) {
			return out
		}
		out = lazyTail(out)
	}
	return out
}
func (lazyListImpl) seqQ(Value) bool { return true }
func (lazyListImpl) toNative(v Value) any {
	return nativeLazySeq(v)
}
func (lazyListImpl) toJSON(Value) (any, error) {
	return "#<lazy-list>", nil
}
func (lazyListImpl) seqCursor(v Value) seqCursor {
	remaining := v.lazyListRemainingHint()
	hasLength := remaining >= 0
	length := 0
	if hasLength {
		length = int(remaining)
	}
	return lazySeqCursor(v, length, hasLength)
}
