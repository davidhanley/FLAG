package runtime

import (
	"fmt"
	"math"
	"time"
)

const hashSeedDuration uint64 = 0xfafafafafafafafa

type durationImpl struct {
	defaultImpl
	d time.Duration
}

// NewDuration wraps a Go time.Duration as a :duration value.
func NewDuration(d time.Duration) Value {
	return Value{impl: &durationImpl{d: d}}
}

// DurationValue returns the Go duration of a :duration value.
func (v Value) DurationValue() time.Duration {
	return asImpl[*durationImpl](v, "DurationValue called on non-duration Value").d
}

// durationEntries is the map view: whole seconds and the remaining nanos,
// both carrying the sign of the duration (Go truncating division).
func durationEntries(d time.Duration) []MapEntry {
	return []MapEntry{
		{Key: NewKeyword("seconds"), Value: NewLong(int64(d / time.Second))},
		{Key: NewKeyword("nanos"), Value: NewLong(int64(d % time.Second))},
	}
}

func durationFieldValue(d time.Duration, key Value) (Value, bool) {
	name, ok := keywordName(key)
	if !ok {
		return Value{}, false
	}
	switch name {
	case "seconds":
		return NewLong(int64(d / time.Second)), true
	case "nanos":
		return NewLong(int64(d % time.Second)), true
	case "total-nanos":
		return NewLong(int64(d)), true
	case "total-millis":
		return NewLong(int64(d / time.Millisecond)), true
	case "total-seconds":
		return NewDouble(d.Seconds()), true
	case "total-minutes":
		return NewDouble(d.Minutes()), true
	case "total-hours":
		return NewDouble(d.Hours()), true
	}
	return Value{}, false
}

func setDurationField(sec, nanos *int64, key, val Value) {
	name, ok := keywordName(key)
	if !ok {
		panic("duration field keys must be keywords, got " + key.String())
	}
	switch name {
	case "seconds", "nanos":
		if !isType[longImpl](val) {
			panic(fmt.Sprintf("duration field :%s expects an integer, got %s", name, val.String()))
		}
		if name == "seconds" {
			*sec = val.Long()
		} else {
			*nanos = val.Long()
		}
	case "total-nanos", "total-millis", "total-seconds", "total-minutes", "total-hours":
		panic("duration field :" + name + " is derived and read-only")
	default:
		panic("duration has no field :" + name)
	}
}

func durationFromParts(sec, nanos int64) Value {
	if sec > math.MaxInt64/int64(time.Second) || sec < math.MinInt64/int64(time.Second) {
		panic("duration is out of range")
	}
	base := sec * int64(time.Second)
	total := base + nanos
	if (nanos > 0 && total < base) || (nanos < 0 && total > base) {
		panic("duration is out of range")
	}
	return NewDuration(time.Duration(total))
}

func (durationImpl) assoc(v Value, kvs ...Value) Value {
	if len(kvs) < 2 || len(kvs)%2 != 0 {
		panic("assoc expects collection and key/value pairs")
	}
	d := v.DurationValue()
	sec, nanos := int64(d/time.Second), int64(d%time.Second)
	for i := 0; i < len(kvs); i += 2 {
		setDurationField(&sec, &nanos, kvs[i], kvs[i+1])
	}
	return durationFromParts(sec, nanos)
}

func (durationImpl) conj(v Value, items ...Value) Value {
	d := v.DurationValue()
	sec, nanos := int64(d/time.Second), int64(d%time.Second)
	for _, item := range items {
		if isMap(item) || isType[*durationImpl](item) {
			for _, e := range item.MapEntries() {
				setDurationField(&sec, &nanos, e.Key, e.Value)
			}
			continue
		}
		pair := item.impl.goSeq(item)
		if len(pair) != 2 {
			panic("conj on a duration expects a map or a [key value] pair")
		}
		setDurationField(&sec, &nanos, pair[0], pair[1])
	}
	return durationFromParts(sec, nanos)
}

func (durationImpl) dissoc(Value, ...Value) Value {
	panic("duration fields cannot be removed")
}

func (durationImpl) hashImpl(v Value) uint64 {
	return mix(hashSeedDuration, uint64(v.DurationValue()))
}

func (durationImpl) eq(v Value, other Value) bool {
	return isType[*durationImpl](other) && v.DurationValue() == other.DurationValue()
}

func (durationImpl) typ(Value) Value { return typeDuration }

// String is Go's duration form, e.g. 1h30m0s.
func (durationImpl) String(v Value) string { return v.DurationValue().String() }

func (durationImpl) get(v Value, key Value, missing Value) Value {
	if value, ok := durationFieldValue(v.DurationValue(), key); ok {
		return value
	}
	return missing
}

func (durationImpl) contains(v Value, key Value) bool {
	_, ok := durationFieldValue(v.DurationValue(), key)
	return ok
}

func (durationImpl) find(v Value, key Value) Value {
	value, ok := durationFieldValue(v.DurationValue(), key)
	return findEntry(key, value, ok)
}

func (durationImpl) keys(v Value) Value { return mapEntryKeys(durationEntries(v.DurationValue())) }
func (durationImpl) vals(v Value) Value { return mapEntryVals(durationEntries(v.DurationValue())) }
func (durationImpl) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(durationEntries(v.DurationValue()))
}
func (durationImpl) toAny(v Value) any    { return v.DurationValue() }
func (durationImpl) toNative(v Value) any { return v.DurationValue() }
func (durationImpl) toJSON(v Value) (any, error) {
	return v.DurationValue().String(), nil
}
func (durationImpl) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (durationImpl) count(Value) int        { return 2 }
func (durationImpl) isEmpty(Value) bool     { return false }
func (durationImpl) notEmpty(v Value) Value { return v }
