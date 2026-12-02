package runtime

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
