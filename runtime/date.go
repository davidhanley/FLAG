package runtime

import (
	"fmt"
	"time"
	_ "time/tzdata" // zones work without system zoneinfo
)

// DateObject backs both :date (DateOnly, UTC midnight) and :datetime values.
type DateObject struct {
	Time     time.Time
	DateOnly bool
}

type dateImpl struct {
	defaultImpl
	obj *DateObject
}

var (
	typeDateTime = NewKeyword("datetime")
	typeDuration = NewKeyword("duration")
)

// NewDate builds a :date from the calendar day of t in its own zone.
func NewDate(t time.Time) Value {
	return Value{impl: &dateImpl{obj: &DateObject{Time: normalizeDateTime(t), DateOnly: true}}}
}

// NewDateTime builds a :datetime that keeps t's zone and drops any monotonic
// clock reading so equality and hashing stay stable.
func NewDateTime(t time.Time) Value {
	return Value{impl: &dateImpl{obj: &DateObject{Time: t.Round(0)}}}
}

func NewDateFromYMD(year, month, day int) Value {
	return NewDate(time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC))
}

func (v Value) DateObject() *DateObject {
	return asImpl[*dateImpl](v, "DateObject called on non-date Value").obj
}

func (v Value) DateTime() time.Time {
	return v.DateObject().Time
}

func (v Value) DateYear() int {
	return v.DateTime().Year()
}

func (v Value) DateMonth() int {
	return int(v.DateTime().Month())
}

func (v Value) DateDay() int {
	return v.DateTime().Day()
}

func normalizeDateTime(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func (o *DateObject) kindName() string {
	if o.DateOnly {
		return "date"
	}
	return "datetime"
}

// dateEntries is the map view: the settable fields in a fixed order.
func dateEntries(v Value) []MapEntry {
	o := v.DateObject()
	t := o.Time
	entries := []MapEntry{
		{Key: NewKeyword("year"), Value: NewLong(int64(t.Year()))},
		{Key: NewKeyword("month"), Value: NewLong(int64(t.Month()))},
		{Key: NewKeyword("day"), Value: NewLong(int64(t.Day()))},
	}
	if o.DateOnly {
		return entries
	}
	return append(entries,
		MapEntry{Key: NewKeyword("hour"), Value: NewLong(int64(t.Hour()))},
		MapEntry{Key: NewKeyword("minute"), Value: NewLong(int64(t.Minute()))},
		MapEntry{Key: NewKeyword("second"), Value: NewLong(int64(t.Second()))},
		MapEntry{Key: NewKeyword("nano"), Value: NewLong(int64(t.Nanosecond()))},
		MapEntry{Key: NewKeyword("zone"), Value: NewString(zoneName(t))},
	)
}

var weekdayKeywords = [...]string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}

// dateFieldValue reads a field. :weekday and :yearday are derived and read-only.
func dateFieldValue(v Value, key Value) (Value, bool) {
	name, ok := keywordName(key)
	if !ok {
		return Value{}, false
	}
	o := v.DateObject()
	t := o.Time
	switch name {
	case "year":
		return NewLong(int64(t.Year())), true
	case "month":
		return NewLong(int64(t.Month())), true
	case "day":
		return NewLong(int64(t.Day())), true
	case "weekday":
		return NewKeyword(weekdayKeywords[t.Weekday()]), true
	case "yearday":
		return NewLong(int64(t.YearDay())), true
	}
	if o.DateOnly {
		return Value{}, false
	}
	switch name {
	case "hour":
		return NewLong(int64(t.Hour())), true
	case "minute":
		return NewLong(int64(t.Minute())), true
	case "second":
		return NewLong(int64(t.Second())), true
	case "nano":
		return NewLong(int64(t.Nanosecond())), true
	case "zone":
		return NewString(zoneName(t)), true
	}
	return Value{}, false
}

func keywordName(v Value) (string, bool) {
	s, ok := v.impl.(*symbolImpl)
	if !ok || !s.obj.IsKeyword {
		return "", false
	}
	return s.obj.Name, true
}

type dateFields struct {
	year, month, day, hour, minute, second, nano int
	loc                                          *time.Location
}

func (f dateFields) build(dateOnly bool) Value {
	if dateOnly {
		return NewDate(time.Date(f.year, time.Month(f.month), f.day, 0, 0, 0, 0, time.UTC))
	}
	return NewDateTime(time.Date(f.year, time.Month(f.month), f.day, f.hour, f.minute, f.second, f.nano, f.loc))
}

func fieldsOf(o *DateObject) dateFields {
	t := o.Time
	return dateFields{t.Year(), int(t.Month()), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location()}
}

func dateFieldInt(kind, name string, v Value) int {
	if !isType[longImpl](v) {
		panic(fmt.Sprintf("%s field :%s expects an integer, got %s", kind, name, v.String()))
	}
	return int(v.Long())
}

// setDateField applies one assoc pair. Out-of-range fields normalise the way
// time.Date does (day 31 in February rolls into March).
func setDateField(o *DateObject, f *dateFields, key, val Value) {
	kind := o.kindName()
	name, ok := keywordName(key)
	if !ok {
		panic(fmt.Sprintf("%s field keys must be keywords, got %s", kind, key.String()))
	}
	switch name {
	case "year":
		f.year = dateFieldInt(kind, name, val)
		return
	case "month":
		f.month = dateFieldInt(kind, name, val)
		return
	case "day":
		f.day = dateFieldInt(kind, name, val)
		return
	case "weekday", "yearday":
		panic(fmt.Sprintf("%s field :%s is derived and read-only", kind, name))
	}
	if !o.DateOnly {
		switch name {
		case "hour":
			f.hour = dateFieldInt(kind, name, val)
			return
		case "minute":
			f.minute = dateFieldInt(kind, name, val)
			return
		case "second":
			f.second = dateFieldInt(kind, name, val)
			return
		case "nano":
			f.nano = dateFieldInt(kind, name, val)
			return
		case "zone":
			if !isType[*stringImpl](val) {
				panic("datetime field :zone expects a zone name string, got " + val.String())
			}
			f.loc = loadZone(val.StringValue())
			return
		}
	}
	panic(fmt.Sprintf("%s has no field :%s", kind, name))
}

func (dateImpl) assoc(v Value, kvs ...Value) Value {
	if len(kvs) < 2 || len(kvs)%2 != 0 {
		panic("assoc expects collection and key/value pairs")
	}
	o := v.DateObject()
	f := fieldsOf(o)
	for i := 0; i < len(kvs); i += 2 {
		setDateField(o, &f, kvs[i], kvs[i+1])
	}
	return f.build(o.DateOnly)
}

func (dateImpl) conj(v Value, items ...Value) Value {
	o := v.DateObject()
	f := fieldsOf(o)
	for _, item := range items {
		if isMap(item) || isType[*dateImpl](item) {
			for _, e := range item.MapEntries() {
				setDateField(o, &f, e.Key, e.Value)
			}
			continue
		}
		pair := item.impl.goSeq(item)
		if len(pair) != 2 {
			panic("conj on a " + o.kindName() + " expects a map or a [key value] pair")
		}
		setDateField(o, &f, pair[0], pair[1])
	}
	return f.build(o.DateOnly)
}

func (dateImpl) dissoc(v Value, _ ...Value) Value {
	panic(v.DateObject().kindName() + " fields cannot be removed")
}

func (dateImpl) hashImpl(v Value) uint64 {
	o := v.DateObject()
	h := mix(hashSeedDate, uint64(o.Time.UnixNano()))
	h = mix(h, uint64(o.Time.Unix()))
	if o.DateOnly {
		h = mix(h, 1)
	}
	return h
}

func (dateImpl) eq(v Value, other Value) bool {
	if !isType[*dateImpl](other) {
		return false
	}
	a, b := v.DateObject(), other.DateObject()
	return a.DateOnly == b.DateOnly && a.Time.Equal(b.Time)
}

func (dateImpl) typ(v Value) Value {
	if v.DateObject().DateOnly {
		return typeDate
	}
	return typeDateTime
}

// String is the ISO form: 2026-03-08 or RFC 3339 with the value's own offset.
func (dateImpl) String(v Value) string {
	o := v.DateObject()
	if o.DateOnly {
		return o.Time.Format("2006-01-02")
	}
	return o.Time.Format(time.RFC3339Nano)
}

func (dateImpl) get(v Value, key Value, missing Value) Value {
	if value, ok := dateFieldValue(v, key); ok {
		return value
	}
	return missing
}

func (dateImpl) contains(v Value, key Value) bool {
	_, ok := dateFieldValue(v, key)
	return ok
}

func (dateImpl) find(v Value, key Value) Value {
	value, ok := dateFieldValue(v, key)
	return findEntry(key, value, ok)
}

func (dateImpl) keys(v Value) Value { return mapEntryKeys(dateEntries(v)) }
func (dateImpl) vals(v Value) Value { return mapEntryVals(dateEntries(v)) }
func (dateImpl) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(dateEntries(v))
}
func (dateImpl) toAny(v Value) any    { return v.DateTime() }
func (dateImpl) toNative(v Value) any { return v.DateTime() }
func (dateImpl) toJSON(v Value) (any, error) {
	return v.impl.String(v), nil
}
func (dateImpl) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (dateImpl) count(v Value) int      { return len(dateEntries(v)) }
func (dateImpl) isEmpty(v Value) bool   { return false }
func (dateImpl) notEmpty(v Value) Value { return v }
