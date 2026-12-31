package runtime

import (
	"reflect"
	"sync"
	"unsafe"
)

func functionMatches(v Value, fn func(...Value) Value) bool {
	f, ok := v.impl.(*functionImpl)
	if !ok || f.obj == nil || f.obj.Fn == nil {
		return false
	}
	return reflect.ValueOf(f.obj.Fn).Pointer() == reflect.ValueOf(fn).Pointer()
}

func FnIdentity(args ...Value) Value {
	if len(args) != 1 {
		panic("identity expects exactly 1 argument")
	}
	return args[0]
}

var compIdentityFn = NewFunction(FnIdentity)

// FnPartial implements builtin partial. (partial apply f args) does not build
// the concat seq that the prologue version allocated on every call.
func FnPartial(args ...Value) Value {
	if len(args) == 0 {
		panic("partial expects a function")
	}
	f := args[0]
	bound := append([]Value(nil), args[1:]...)
	if functionMatches(f, FnApply) {
		if len(bound) > 0 && functionMatches(bound[0], FnMaxKey) {
			fixed := append([]Value(nil), bound[1:]...)
			return internCombo(append([]Value{f, bound[0]}, fixed...), func() Value {
				return NewFunction(func(more ...Value) Value {
					return applyMaxKey(fixed, more)
				})
			})
		}
		return NewFunction(func(more ...Value) Value {
			all := make([]Value, 0, len(bound)+len(more))
			all = append(all, bound...)
			all = append(all, more...)
			if len(all) == 0 {
				panic("apply expects a function and at least one argument sequence")
			}
			return Apply(all[0], all[1:]...)
		})
	}
	return NewFunction(func(more ...Value) Value {
		if len(more) == 0 {
			return Call(f, bound...)
		}
		if len(bound) == 0 {
			return Call(f, more...)
		}
		call := make([]Value, len(bound)+len(more))
		copy(call, bound)
		copy(call[len(bound):], more)
		return Call(f, call...)
	})
}

// FnComp implements builtin comp. The rightmost function receives the args.
func FnComp(args ...Value) Value {
	if len(args) == 0 {
		return compIdentityFn
	}
	if len(args) == 1 {
		return args[0]
	}
	fs := append([]Value(nil), args...)
	return internCombo(fs, func() Value {
		return NewFunction(func(xs ...Value) Value {
			v := Call(fs[len(fs)-1], xs...)
			for i := len(fs) - 2; i >= 0; i-- {
				v = Call(fs[i], v)
			}
			return v
		})
	})
}

// FnMaxKey implements builtin max-key. Equal keys keep the earlier value.
func FnMaxKey(args ...Value) Value {
	if len(args) < 2 {
		panic("max-key expects a key function and at least one value")
	}
	kfn := args[0]
	best := args[1]
	if len(args) == 2 {
		return best
	}
	bestKey := Call(kfn, best)
	for _, cand := range args[2:] {
		ck := Call(kfn, cand)
		if Gt(ck, bestKey) {
			best = cand
			bestKey = ck
		}
	}
	return best
}

func applyMaxKey(fixed, more []Value) Value {
	n := len(fixed) + len(more)
	if n < 1 {
		panic("apply expects a function and at least one argument sequence")
	}
	if len(more) == 1 && len(fixed) >= 1 {
		return maxKeyExplicit(fixed, more[0])
	}
	if len(more) == 0 {
		return maxKeyExplicit(fixed[:len(fixed)-1], fixed[len(fixed)-1])
	}
	all := make([]Value, 0, n)
	all = append(all, fixed...)
	all = append(all, more...)
	return maxKeyExplicit(all[:len(all)-1], all[len(all)-1])
}

func maxKeyExplicit(explicit []Value, tail Value) Value {
	if len(explicit) == 0 {
		cursor := newSeqCursor(tail)
		kfn, ok := cursor.nextOrDone()
		if !ok {
			panic("max-key expects a key function and at least one value")
		}
		return maxKeyCursor(kfn, nil, cursor)
	}
	return maxKeyCursor(explicit[0], explicit[1:], newSeqCursor(tail))
}

func maxKeyCursor(kfn Value, prespread []Value, cursor seqCursor) Value {
	var best Value
	if len(prespread) > 0 {
		best = prespread[0]
		prespread = prespread[1:]
	} else {
		item, ok := cursor.nextOrDone()
		if !ok {
			panic("max-key expects a key function and at least one value")
		}
		best = item
	}
	if len(prespread) == 0 {
		item, ok := cursor.nextOrDone()
		if !ok {
			return best
		}
		bestKey := Call(kfn, best)
		best, bestKey = considerMaxKey(kfn, best, bestKey, item)
		for {
			item, ok = cursor.nextOrDone()
			if !ok {
				return best
			}
			best, bestKey = considerMaxKey(kfn, best, bestKey, item)
		}
	}
	bestKey := Call(kfn, best)
	for _, cand := range prespread {
		best, bestKey = considerMaxKey(kfn, best, bestKey, cand)
	}
	for {
		item, ok := cursor.nextOrDone()
		if !ok {
			return best
		}
		best, bestKey = considerMaxKey(kfn, best, bestKey, item)
	}
}

func considerMaxKey(kfn, best, bestKey, cand Value) (Value, Value) {
	ck := Call(kfn, cand)
	if Gt(ck, bestKey) {
		return cand, ck
	}
	return best, bestKey
}

type comboKey struct {
	n      int
	p0, p1 uintptr
	p2, p3 uintptr
	p4, p5 uintptr
	p6, p7 uintptr
}

var comboIntern sync.Map

func internCombo(args []Value, build func() Value) Value {
	key, ok := comboIdentity(args)
	if !ok {
		return build()
	}
	if existing, ok := comboIntern.Load(key); ok {
		return existing.(Value)
	}
	built := build()
	actual, _ := comboIntern.LoadOrStore(key, built)
	return actual.(Value)
}

func comboIdentity(args []Value) (comboKey, bool) {
	if len(args) == 0 || len(args) > 8 {
		return comboKey{}, false
	}
	var key comboKey
	key.n = len(args)
	ptrs := []*uintptr{&key.p0, &key.p1, &key.p2, &key.p3, &key.p4, &key.p5, &key.p6, &key.p7}
	for i, arg := range args {
		p, ok := stableIdentity(arg)
		if !ok {
			return comboKey{}, false
		}
		*ptrs[i] = p
	}
	return key, true
}

func stableIdentity(v Value) (uintptr, bool) {
	switch impl := v.impl.(type) {
	case *functionImpl:
		if impl.obj == nil {
			return 0, false
		}
		return uintptr(unsafe.Pointer(impl.obj)), true
	case *symbolImpl:
		if impl.obj == nil {
			return 0, false
		}
		return uintptr(unsafe.Pointer(impl.obj)), true
	default:
		return 0, false
	}
}
