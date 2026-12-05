package runtime

var ampersandSymbol Value

func init() {
	ampersandSymbol = NewSymbol("&")
}

// AmpersandSymbol returns the interned '&' symbol used as a call-site sentinel
// for mixed rest + kwargs binding.
func AmpersandSymbol() Value {
	return ampersandSymbol
}

// IsAmpersand checks if a value is the '&' sentinel symbol.
func IsAmpersand(v Value) bool {
	s, ok := v.impl.(*symbolImpl)
	return ok && s.obj != nil && !s.obj.IsKeyword && s.obj.Name == "&"
}

// SplitRestKWArgs splits extras on the first '&' symbol sentinel.
// No sentinel: rest=extras, kvs=nil.
// Sentinel present: rest=before, kvs=after (caller must CheckKWArgs on kvs).
// Second '&' panics.
func SplitRestKWArgs(extras []Value) (rest []Value, kvs []Value) {
	if len(extras) == 0 {
		return extras, nil
	}

	ampCount := 0
	splitIdx := -1

	for i, v := range extras {
		if IsAmpersand(v) {
			ampCount++
			if ampCount > 1 {
				panic("keyword arguments expect only one & sentinel")
			}
			splitIdx = i
		}
	}

	if splitIdx == -1 {
		return extras, nil
	}

	return extras[:splitIdx], extras[splitIdx+1:]
}

// StripLeadingAmpersand removes a leading '&' sentinel from kvs if present.
// Used by kwargs-only callees that optionally accept & at call site.
func StripLeadingAmpersand(kvs []Value) []Value {
	if len(kvs) > 0 && IsAmpersand(kvs[0]) {
		return kvs[1:]
	}
	return kvs
}

// CheckKWArgs panics if kvs is not even-length :key value pairs.
func CheckKWArgs(kvs []Value) {
	if len(kvs)%2 != 0 {
		panic("keyword arguments expect even key/value pairs")
	}
}

// KWGet looks up key in a Go extra-args slice of :k v :k v (last duplicate
// wins). No FLAG map or vector is allocated.
func KWGet(kvs []Value, key Value, missing Value) Value {
	CheckKWArgs(kvs)
	for i := len(kvs) - 2; i >= 0; i -= 2 {
		k := kvs[i]
		if valueSlotEq(k, key) || Eq(k, key) {
			return kvs[i+1]
		}
	}
	return missing
}
