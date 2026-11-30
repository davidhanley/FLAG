package runtime

import (
	"fmt"
	"reflect"
	"runtime/debug"
)

var (
	exMessageKey = NewKeyword("message")
	exDataKey    = NewKeyword("data")
	exCauseKey   = NewKeyword("cause")
)

type panicStackHolder interface {
	setPanicStack(string)
	getPanicStack() string
}

func captureStack() string {
	return string(debug.Stack())
}

func attachPanicStack(v Value, raw string) {
	if raw == "" {
		return
	}
	if h, ok := v.impl.(panicStackHolder); ok {
		h.setPanicStack(raw)
	}
}

func panicStackOf(v Value) string {
	if h, ok := v.impl.(panicStackHolder); ok {
		return h.getPanicStack()
	}
	return ""
}

// Throw panics v from native Go so compiled and Yaegi-interpreted try/catch
// both recover the original FLAG value. Heap values keep the Go stack for
// ex-stacktrace without changing identity or =.
func Throw(v Value) {
	attachPanicStack(v, captureStack())
	panic(v)
}

// PanicValue converts a recovered panic into a FLAG value.
// Thrown FLAG values are returned as-is; other panics become strings.
func PanicValue(r any) Value {
	if r == nil {
		return NilValue
	}
	switch v := r.(type) {
	case Value:
		attachPanicStack(v, captureStack())
		return v
	case *Value:
		if v != nil {
			attachPanicStack(*v, captureStack())
			return *v
		}
		return NilValue
	case reflect.Value:
		if v.IsValid() && v.CanInterface() {
			return PanicValue(v.Interface())
		}
	}
	s := NewString(fmt.Sprint(r))
	attachPanicStack(s, captureStack())
	return s
}

// IsExInfo reports whether v is an ExceptionInfo map from ex-info.
func IsExInfo(v Value) bool {
	if !isMap(v) {
		return false
	}
	return Contains(v, exMessageKey) && Contains(v, exDataKey)
}

// CatchMatches implements Clojure-style catch type tests.
// ExceptionInfo matches only ex-info maps; Exception, Throwable, and :default match any panic.
func CatchMatches(class string, thrown Value) bool {
	switch class {
	case "ExceptionInfo":
		return IsExInfo(thrown)
	case "Exception", "Throwable", ":default":
		return true
	default:
		return false
	}
}

// ExMessage returns the message of an exception, a thrown string, or nil.
func ExMessage(v Value) Value {
	return v.impl.exMessage(v)
}

// ExData returns the data map of an ExceptionInfo value, or nil.
func ExData(v Value) Value {
	if !isMap(v) {
		return NilValue
	}
	if data, ok := mapLookup(v, exDataKey); ok {
		return data
	}
	return NilValue
}

// ExCause returns the cause of an ExceptionInfo value, or nil.
func ExCause(v Value) Value {
	if !isMap(v) {
		return NilValue
	}
	if cause, ok := mapLookup(v, exCauseKey); ok {
		return cause
	}
	return NilValue
}

func mapLookup(v Value, key Value) (Value, bool) {
	if !isMap(v) {
		return NilValue, false
	}
	if !Contains(v, key) {
		return NilValue, false
	}
	return Get(v, key), true
}
