package runtime

import (
	"fmt"
	"math"
	"sync"
	"unsafe"
)

// AtomObject is an uncoordinated, synchronous FLAG atom. No watches.
type AtomObject struct {
	mu sync.Mutex
	v  Value
}

// Atom creates an atom. Zero args → nil; one arg is the initial value.
func Atom(args ...Value) Value {
	var init Value
	switch len(args) {
	case 0:
		init = NilValue
	case 1:
		init = args[0]
	default:
		panic("atom expects 0 or 1 arguments")
	}
	a := &AtomObject{v: init}
	return Value{impl: &atomImpl{atom: a}}
}

func (v Value) AtomObject() *AtomObject {
	a, ok := v.impl.(*atomImpl)
	if !ok {
		panic(fmt.Sprintf("expected atom, got %s", v.String()))
	}
	return a.atom
}

func valueSlotEq(a, b Value) bool {
	return a.impl == b.impl && math.Float64bits(a.d) == math.Float64bits(b.d)
}

// Deref returns the current value of atom.
func Deref(atom Value) Value {
	if !isType[*atomImpl](atom) {
		panic(fmt.Sprintf("deref expects an atom, got %s", atom.String()))
	}
	a := atom.AtomObject()
	a.mu.Lock()
	v := a.v
	a.mu.Unlock()
	return v
}

// Reset sets atom to v and returns v.
func Reset(atom, v Value) Value {
	if !isType[*atomImpl](atom) {
		panic(fmt.Sprintf("reset! expects an atom, got %s", atom.String()))
	}
	a := atom.AtomObject()
	a.mu.Lock()
	a.v = v
	a.mu.Unlock()
	return v
}

// CompareAndSet replaces the atom's value when it matches old. Values match
// using the same slot identity used by Swap's retry loop.
func CompareAndSet(atom, old, neu Value) Value {
	if !isType[*atomImpl](atom) {
		panic(fmt.Sprintf("compare-and-set! expects an atom, got %s", atom.String()))
	}
	a := atom.AtomObject()
	a.mu.Lock()
	defer a.mu.Unlock()
	if !valueSlotEq(a.v, old) {
		return FalseValue
	}
	a.v = neu
	return TrueValue
}

// Swap applies f to the current value plus extra args, CAS-retrying until it
// stores the result. Returns the new value. f may run more than once.
func Swap(args ...Value) Value {
	if len(args) < 2 {
		panic("swap! expects atom, function, and optional extra arguments")
	}
	if !isType[*atomImpl](args[0]) {
		panic(fmt.Sprintf("swap! expects an atom, got %s", args[0].String()))
	}
	a := args[0].AtomObject()
	f := args[1]
	extra := args[2:]
	for {
		a.mu.Lock()
		old := a.v
		a.mu.Unlock()
		callArgs := make([]Value, 1+len(extra))
		callArgs[0] = old
		copy(callArgs[1:], extra)
		neu := Call(f, callArgs...)
		a.mu.Lock()
		if valueSlotEq(a.v, old) {
			a.v = neu
			a.mu.Unlock()
			return neu
		}
		a.mu.Unlock()
	}
}

type atomImpl struct {
	defaultImpl
	atom *AtomObject
}

func (atomImpl) hashImpl(v Value) uint64 {
	return hashPointer(hashSeedAtom, uintptr(unsafe.Pointer(v.AtomObject())))
}
func (atomImpl) typ(Value) Value { return typeAtom }
func (atomImpl) String(Value) string {
	return "#<atom>"
}
