package runtime

import "time"

// Sleep pauses the current goroutine for the given number of milliseconds
// (truncated toward zero if a float is passed). Returns nil.
func Sleep(ms Value) Value {
	if !ms.impl.isNumeric(ms) {
		panic("sleep expects milliseconds as a number")
	}
	n := ms.Long()
	if n < 0 {
		panic("sleep expects non-negative milliseconds")
	}
	time.Sleep(time.Duration(n) * time.Millisecond)
	return NilValue
}

// TimeNanoTime is wall time in nanoseconds (like Clojure System/nanoTime).
func TimeNanoTime() Value {
	return NewLong(time.Now().UnixNano())
}

func TimeYears(v Value) Value {
	if !v.impl.isNumeric(v) {
		panic("t/years expects a numeric Value")
	}
	return NewLong(int64(v.Long()))
}
