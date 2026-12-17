package runtime

import (
	"fmt"
	"sync"
	"time"
)

type memoEntry struct {
	key        Value
	val        Value
	hash       uint64
	expires    int64 // unix nanos; 0 = never
	prev, next *memoEntry
}

type memoCache struct {
	mu      sync.Mutex
	byHash  map[uint64][]*memoEntry
	head    *memoEntry // most recently used
	tail    *memoEntry // least recently used
	n       int
	maxSize int           // 0 = unbounded
	ttl     time.Duration // 0 = never expires
}

func (c *memoCache) unlink(e *memoEntry) {
	if e.prev != nil {
		e.prev.next = e.next
	} else {
		c.head = e.next
	}
	if e.next != nil {
		e.next.prev = e.prev
	} else {
		c.tail = e.prev
	}
	e.prev, e.next = nil, nil
}

func (c *memoCache) pushFront(e *memoEntry) {
	e.next = c.head
	if c.head != nil {
		c.head.prev = e
	}
	c.head = e
	if c.tail == nil {
		c.tail = e
	}
}

func (c *memoCache) remove(e *memoEntry) {
	c.unlink(e)
	bucket := c.byHash[e.hash]
	for i, x := range bucket {
		if x == e {
			bucket = append(bucket[:i], bucket[i+1:]...)
			break
		}
	}
	if len(bucket) == 0 {
		delete(c.byHash, e.hash)
	} else {
		c.byHash[e.hash] = bucket
	}
	c.n--
}

func (c *memoCache) find(h uint64, key Value) *memoEntry {
	for _, e := range c.byHash[h] {
		if Eq(e.key, key) {
			return e
		}
	}
	return nil
}

func (c *memoCache) get(h uint64, key Value) (Value, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.find(h, key)
	if e == nil {
		return NilValue, false
	}
	if e.expires != 0 && time.Now().UnixNano() >= e.expires {
		c.remove(e)
		return NilValue, false
	}
	c.unlink(e)
	c.pushFront(e)
	return e.val, true
}

func (c *memoCache) put(h uint64, key, val Value) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var exp int64
	if c.ttl > 0 {
		exp = time.Now().Add(c.ttl).UnixNano()
	}
	if e := c.find(h, key); e != nil {
		e.val, e.expires = val, exp
		c.unlink(e)
		c.pushFront(e)
		return
	}
	e := &memoEntry{key: key, val: val, hash: h, expires: exp}
	c.byHash[h] = append(c.byHash[h], e)
	c.pushFront(e)
	c.n++
	for c.maxSize > 0 && c.n > c.maxSize {
		c.remove(c.tail)
	}
}

func memoPositive(name string, v Value) float64 {
	var f float64
	switch {
	case isType[longImpl](v):
		f = float64(v.Long())
	case isType[doubleImpl](v):
		f = v.Double()
	default:
		panic(fmt.Sprintf("memoize %s expects a positive number, got %s", name, v.String()))
	}
	if !(f > 0) {
		panic(fmt.Sprintf("memoize %s expects a positive number, got %s", name, v.String()))
	}
	return f
}

// Memoize returns a caching wrapper of f keyed by the argument list.
// opts are :max-size n (LRU bound) and :ttl ms (entry lifetime) pairs.
// Panics in f are not cached; nil results are.
func Memoize(f Value, opts []Value) Value {
	CheckKWArgs(opts)
	c := &memoCache{byHash: map[uint64][]*memoEntry{}}
	for i := 0; i < len(opts); i += 2 {
		k := opts[i]
		s, ok := k.impl.(*symbolImpl)
		if !ok || !s.obj.IsKeyword {
			panic("memoize options must be keywords, got " + k.String())
		}
		switch s.obj.Name {
		case "max-size":
			n := memoPositive("max-size", opts[i+1])
			if n != float64(int64(n)) {
				panic("memoize max-size expects a whole number, got " + opts[i+1].String())
			}
			c.maxSize = int(n)
		case "ttl":
			ms := memoPositive("ttl", opts[i+1])
			c.ttl = time.Duration(ms * float64(time.Millisecond))
			if c.ttl <= 0 {
				c.ttl = 1
			}
		default:
			panic("memoize: unknown option :" + s.obj.Name)
		}
	}
	return NewFunction(func(args ...Value) Value {
		key := NewArray(append([]Value(nil), args...)...)
		h := Hash(key)
		if v, ok := c.get(h, key); ok {
			return v
		}
		v := Call(f, args...)
		c.put(h, key, v)
		return v
	})
}

// FnMemoize implements builtin memoize.
func FnMemoize(args ...Value) Value {
	if len(args) < 1 {
		panic("memoize expects a function and optional :max-size / :ttl")
	}
	return Memoize(args[0], StripLeadingAmpersand(args[1:]))
}
