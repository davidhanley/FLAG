package runtime

import (
	"sync"
	"testing"
)

func TestAtomDerefReset(t *testing.T) {
	a := Atom()
	if !IsNil(Deref(a)) {
		t.Fatalf("empty atom: got %v", Deref(a).String())
	}
	a = Atom(NewLong(7))
	if got := Deref(a); !isType[longImpl](got) || got.Long() != 7 {
		t.Fatalf("deref init: got %v", got.String())
	}
	if got := Reset(a, NewString("ok")); !isType[*stringImpl](got) || got.StringValue() != "ok" {
		t.Fatalf("reset! return: got %v", got.String())
	}
	if got := Deref(a); !isType[*stringImpl](got) || got.StringValue() != "ok" {
		t.Fatalf("deref after reset: got %v", got.String())
	}
}

func TestAtomSwap(t *testing.T) {
	a := Atom(NewLong(1))
	inc := NewFunction(func(args ...Value) Value {
		return Add(args[0], NewLong(1))
	})
	if got := Swap(a, inc); !isType[longImpl](got) || got.Long() != 2 {
		t.Fatalf("swap! inc: got %v", got.String())
	}
	if got := Swap(a, BuiltinFunction("+"), NewLong(3)); got.Long() != 5 {
		t.Fatalf("swap! + 3: got %v", got.String())
	}
}

func TestAtomCompareAndSet(t *testing.T) {
	a := Atom(NewLong(7))
	if got := CompareAndSet(a, NewLong(7), NewLong(9)); !IsTruthy(got) {
		t.Fatalf("compare-and-set! should succeed: got %v", got.String())
	}
	if got := Deref(a); !isType[longImpl](got) || got.Long() != 9 {
		t.Fatalf("value after successful compare-and-set!: got %v", got.String())
	}
	if got := CompareAndSet(a, NewLong(7), NewLong(11)); IsTruthy(got) {
		t.Fatalf("compare-and-set! should fail on mismatch: got %v", got.String())
	}
	if got := Deref(a); !isType[longImpl](got) || got.Long() != 9 {
		t.Fatalf("value after failed compare-and-set!: got %v", got.String())
	}
	if got := CompareAndSet(a, NewDouble(9), NewLong(11)); IsTruthy(got) {
		t.Fatalf("compare-and-set! should distinguish immediate value types")
	}

	initial := NewString("same")
	a = Atom(initial)
	if got := CompareAndSet(a, NewString("same"), NewString("different")); IsTruthy(got) {
		t.Fatalf("compare-and-set! should compare references by identity")
	}
	if got := CompareAndSet(a, initial, NewString("changed")); !IsTruthy(got) {
		t.Fatalf("compare-and-set! should succeed for the same reference")
	}
}

func TestAtomSwapConcurrent(t *testing.T) {
	a := Atom(NewLong(0))
	inc := NewFunction(func(args ...Value) Value {
		return Add(args[0], NewLong(1))
	})
	const n = 100
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_ = Swap(a, inc)
		}()
	}
	wg.Wait()
	if got := Deref(a); !isType[longImpl](got) || got.Long() != n {
		t.Fatalf("expected %d, got %v", n, got.String())
	}
}

func TestAtomCompareAndSetConcurrent(t *testing.T) {
	a := Atom(NewLong(0))
	const n = 100
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			for {
				old := Deref(a)
				if IsTruthy(CompareAndSet(a, old, Add(old, NewLong(1)))) {
					return
				}
			}
		}()
	}
	wg.Wait()
	if got := Deref(a); !isType[longImpl](got) || got.Long() != n {
		t.Fatalf("expected %d, got %v", n, got.String())
	}
}

func TestAtomTypeOf(t *testing.T) {
	if got := TypeOf(Atom()).String(); got != ":atom" {
		t.Fatalf("type-of atom: %s", got)
	}
}

func TestAtomRejectsNonAtom(t *testing.T) {
	assertPanics(t, func() { _ = Deref(NewLong(1)) })
	assertPanics(t, func() { _ = Reset(NewLong(1), NewLong(2)) })
	assertPanics(t, func() { _ = CompareAndSet(NewLong(1), NewLong(1), NewLong(2)) })
	assertPanics(t, func() { _ = Swap(NewLong(1), BuiltinFunction("+")) })
	assertPanics(t, func() { _ = Atom(NewLong(1), NewLong(2)) })
}
