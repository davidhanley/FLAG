package runtime

import (
	"fmt"
	"math"
	"regexp"
	"time"
)

var fixedZoneRE = regexp.MustCompile(`^([+-])(\d\d):?(\d\d)$`)

// zoneName is the IANA name, or +hh:mm for fixed offsets.
func zoneName(t time.Time) string {
	name := t.Location().String()
	if name == "" {
		return t.Format("-07:00")
	}
	return name
}

// loadZone resolves "UTC", "Local", "+05:30" style offsets, or an IANA name.
func loadZone(name string) *time.Location {
	switch name {
	case "UTC", "Z":
		return time.UTC
	case "Local":
		return time.Local
	case "":
		panic("time zone name cannot be empty")
	}
	if m := fixedZoneRE.FindStringSubmatch(name); m != nil {
		var h, mi int
		fmt.Sscanf(m[2], "%d", &h)
		fmt.Sscanf(m[3], "%d", &mi)
		if h > 23 || mi > 59 {
			panic(fmt.Sprintf("unknown time zone %q", name))
		}
		secs := h*3600 + mi*60
		if m[1] == "-" {
			secs = -secs
		}
		return time.FixedZone(fmt.Sprintf("%s%02d:%02d", m[1], h, mi), secs)
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(fmt.Sprintf("unknown time zone %q", name))
	}
	return loc
}

// timeOpts parses trailing :key value pairs (an optional leading & is
// accepted). Unknown keys panic.
func timeOpts(fn string, allowed []string, opts []Value) map[string]Value {
	opts = StripLeadingAmpersand(opts)
	if len(opts)%2 != 0 {
		panic(fn + ": options expect even key/value pairs")
	}
	out := map[string]Value{}
	for i := 0; i < len(opts); i += 2 {
		name, ok := keywordName(opts[i])
		if !ok {
			panic(fmt.Sprintf("%s: option keys must be keywords, got %s", fn, opts[i].String()))
		}
		known := false
		for _, a := range allowed {
			if a == name {
				known = true
			}
		}
		if !known {
			panic(fmt.Sprintf("%s: unknown option :%s", fn, name))
		}
		out[name] = opts[i+1]
	}
	return out
}

func optZone(fn string, opts map[string]Value) *time.Location {
	z, ok := opts["zone"]
	if !ok {
		return time.UTC
	}
	if !isType[*stringImpl](z) {
		panic(fn + ": :zone expects a zone name string, got " + z.String())
	}
	return loadZone(z.StringValue())
}

func temporalArg(fn string, v Value) *DateObject {
	d, ok := v.impl.(*dateImpl)
	if !ok {
		panic(fmt.Sprintf("%s expects a date or datetime, got %s", fn, v.String()))
	}
	return d.obj
}

func stringArg(fn string, v Value) string {
	if !isType[*stringImpl](v) {
		panic(fmt.Sprintf("%s expects a string, got %s", fn, v.String()))
	}
	return v.StringValue()
}

func longArg(fn string, what string, v Value) int {
	if !isType[longImpl](v) {
		panic(fmt.Sprintf("%s expects %s to be an integer, got %s", fn, what, v.String()))
	}
	return int(v.Long())
}

// TimeNow is (dateTime/now & :zone z). UTC unless a zone is given.
func TimeNow(opts ...Value) Value {
	o := timeOpts("dateTime/now", []string{"zone"}, opts)
	return NewDateTime(time.Now().In(optZone("dateTime/now", o)))
}

// DateToday is (date/today & :zone z).
func DateToday(opts ...Value) Value {
	o := timeOpts("date/today", []string{"zone"}, opts)
	return NewDate(time.Now().In(optZone("date/today", o)))
}

var dateOfKeys = []string{"year", "month", "day"}
var dateTimeOfKeys = []string{"year", "month", "day", "hour", "minute", "second", "nano", "zone"}

func fieldsFromMap(fn string, m Value, allowed []string) dateFields {
	f := dateFields{loc: time.UTC}
	seen := map[string]bool{}
	for _, e := range m.MapEntries() {
		name, ok := keywordName(e.Key)
		known := false
		for _, a := range allowed {
			known = known || a == name
		}
		if !ok || !known {
			panic(fmt.Sprintf("%s: unknown field %s", fn, e.Key.String()))
		}
		seen[name] = true
		switch name {
		case "year":
			f.year = longArg(fn, ":year", e.Value)
		case "month":
			f.month = longArg(fn, ":month", e.Value)
		case "day":
			f.day = longArg(fn, ":day", e.Value)
		case "hour":
			f.hour = longArg(fn, ":hour", e.Value)
		case "minute":
			f.minute = longArg(fn, ":minute", e.Value)
		case "second":
			f.second = longArg(fn, ":second", e.Value)
		case "nano":
			f.nano = longArg(fn, ":nano", e.Value)
		case "zone":
			if !isType[*stringImpl](e.Value) {
				panic(fn + ": :zone expects a zone name string, got " + e.Value.String())
			}
			f.loc = loadZone(e.Value.StringValue())
		}
	}
	for _, req := range dateOfKeys {
		if !seen[req] {
			panic(fmt.Sprintf("%s requires :year, :month and :day", fn))
		}
	}
	return f
}

func isFieldMap(v Value) bool { return isMap(v) || isType[*dateImpl](v) }

// DateOf is (date/of y m d) or (date/of {:year y :month m :day d}).
func DateOf(args ...Value) Value {
	if len(args) == 1 && isFieldMap(args[0]) {
		return fieldsFromMap("date/of", args[0], dateOfKeys).build(true)
	}
	if len(args) != 3 {
		panic("date/of expects year, month, day or a map with :year :month :day")
	}
	return dateFields{
		year:  longArg("date/of", "year", args[0]),
		month: longArg("date/of", "month", args[1]),
		day:   longArg("date/of", "day", args[2]),
	}.build(true)
}

// DateTimeOf is (dateTime/of y m d [h mi [s [nano]]]) in UTC, or a field map
// (which may also carry :zone).
func DateTimeOf(args ...Value) Value {
	if len(args) == 1 && isFieldMap(args[0]) {
		return fieldsFromMap("dateTime/of", args[0], dateTimeOfKeys).build(false)
	}
	if len(args) < 3 || len(args) > 7 {
		panic("dateTime/of expects year month day [hour minute second nano] or a field map")
	}
	f := dateFields{loc: time.UTC}
	dst := []*int{&f.year, &f.month, &f.day, &f.hour, &f.minute, &f.second, &f.nano}
	names := []string{"year", "month", "day", "hour", "minute", "second", "nano"}
	for i, a := range args {
		*dst[i] = longArg("dateTime/of", names[i], a)
	}
	return f.build(false)
}

// DateFromString parses 2006-1-2 or 2006-01-02. Unparseable input is nil.
func DateFromString(v Value) Value {
	s := stringArg("date/from-string", v)
	for _, layout := range []string{"2006-1-2", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
			return NewDate(t)
		}
	}
	return NilValue
}

var dateTimeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02T15:04",
	"2006-01-02 15:04",
	"2006-01-02",
}

// DateTimeParse is (dateTime/parse s & :format layout :zone z). Without
// :format it accepts ISO 8601 / RFC 3339 forms; :format takes the result of
// dateTime/formatter. Wall-clock input is read in :zone (default UTC); an
// explicit :zone also converts the result into that zone.
func DateTimeParse(args ...Value) Value {
	if len(args) < 1 {
		panic("dateTime/parse expects a string and optional :format / :zone")
	}
	s := stringArg("dateTime/parse", args[0])
	opts := timeOpts("dateTime/parse", []string{"format", "zone"}, args[1:])
	loc := optZone("dateTime/parse", opts)
	layouts := dateTimeLayouts
	if f, ok := opts["format"]; ok {
		layouts = []string{stringArg("dateTime/parse :format", f)}
	}
	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			if _, ok := opts["zone"]; ok {
				t = t.In(loc)
			}
			return NewDateTime(t)
		}
	}
	panic(fmt.Sprintf("dateTime/parse: cannot parse %q", s))
}

func epochUnit(fn string, opts map[string]Value) string {
	u, ok := opts["unit"]
	if !ok {
		return "seconds"
	}
	name, _ := keywordName(u)
	switch name {
	case "seconds", "millis", "nanos":
		return name
	}
	panic(fmt.Sprintf("%s: :unit must be :seconds, :millis or :nanos, got %s", fn, u.String()))
}

// DateTimeFromEpoch is (dateTime/from-epoch n & :unit u :zone z).
func DateTimeFromEpoch(args ...Value) Value {
	if len(args) < 1 {
		panic("dateTime/from-epoch expects an integer and optional :unit / :zone")
	}
	n := int64(longArg("dateTime/from-epoch", "the epoch value", args[0]))
	opts := timeOpts("dateTime/from-epoch", []string{"unit", "zone"}, args[1:])
	var t time.Time
	switch epochUnit("dateTime/from-epoch", opts) {
	case "seconds":
		t = time.Unix(n, 0)
	case "millis":
		t = time.UnixMilli(n)
	default:
		t = time.Unix(0, n)
	}
	return NewDateTime(t.In(optZone("dateTime/from-epoch", opts)))
}

// DateTimeEpoch is (dateTime/epoch dt & :unit u); seconds by default.
func DateTimeEpoch(args ...Value) Value {
	if len(args) < 1 {
		panic("dateTime/epoch expects a date or datetime and optional :unit")
	}
	t := temporalArg("dateTime/epoch", args[0]).Time
	opts := timeOpts("dateTime/epoch", []string{"unit"}, args[1:])
	switch epochUnit("dateTime/epoch", opts) {
	case "seconds":
		return NewLong(t.Unix())
	case "millis":
		return NewLong(t.UnixMilli())
	default:
		return NewLong(t.UnixNano())
	}
}

var durationUnits = map[string]time.Duration{
	"hours":   time.Hour,
	"minutes": time.Minute,
	"seconds": time.Second,
	"millis":  time.Millisecond,
	"nanos":   time.Nanosecond,
}

func mulDuration(fn string, n int64, unit time.Duration) time.Duration {
	if n != 0 && (n > math.MaxInt64/int64(unit) || n < math.MinInt64/int64(unit)) {
		panic(fn + ": duration is out of range")
	}
	return time.Duration(n) * unit
}

func addDuration(fn string, a, b time.Duration) time.Duration {
	sum := a + b
	if (b > 0 && sum < a) || (b < 0 && sum > a) {
		panic(fn + ": duration is out of range")
	}
	return sum
}

// DurationOf is (duration/of & :hours h :minutes m :seconds s :millis ms :nanos n).
// Numbers may be fractional; the total is truncated to whole nanoseconds.
func DurationOf(opts ...Value) Value {
	opts = StripLeadingAmpersand(opts)
	o := timeOpts("duration/of", []string{"hours", "minutes", "seconds", "millis", "nanos"}, opts)
	var total time.Duration
	for name, v := range o {
		unit := durationUnits[name]
		switch {
		case isType[longImpl](v):
			total = addDuration("duration/of", total, mulDuration("duration/of", v.Long(), unit))
		case isType[doubleImpl](v):
			f := v.Double() * float64(unit)
			if math.IsNaN(f) || f >= math.MaxInt64 || f <= math.MinInt64 {
				panic("duration/of: duration is out of range")
			}
			total = addDuration("duration/of", total, time.Duration(f))
		default:
			panic(fmt.Sprintf("duration/of: :%s expects a number, got %s", name, v.String()))
		}
	}
	return NewDuration(total)
}

// DurationParse is (duration/parse "1h30m") using Go's duration syntax.
func DurationParse(v Value) Value {
	s := stringArg("duration/parse", v)
	d, err := time.ParseDuration(s)
	if err != nil {
		panic(fmt.Sprintf("duration/parse: cannot parse %q", s))
	}
	return NewDuration(d)
}

func timeUnit(fn string, opts map[string]Value, def string) string {
	u, ok := opts["unit"]
	if !ok {
		return def
	}
	name, _ := keywordName(u)
	switch name {
	case "years", "months", "weeks", "days", "hours", "minutes", "seconds", "millis", "nanos":
		return name
	}
	panic(fmt.Sprintf("%s: unknown :unit %s", fn, u.String()))
}

func shiftTime(fn string, x, amount Value, optVals []Value, sign int) Value {
	o := temporalArg(fn, x)
	opts := timeOpts(fn, []string{"unit"}, optVals)
	t := o.Time

	if isType[*durationImpl](amount) {
		if _, ok := opts["unit"]; ok {
			panic(fn + ": :unit is not allowed with a duration")
		}
		d := amount.DurationValue()
		if sign < 0 {
			d = -d
		}
		if o.DateOnly {
			if d%(24*time.Hour) != 0 {
				panic(fn + ": a date can only move by whole days")
			}
			return NewDate(t.AddDate(0, 0, int(d/(24*time.Hour))))
		}
		return NewDateTime(t.Add(d))
	}
	if !isType[longImpl](amount) {
		panic(fmt.Sprintf("%s expects a duration or an integer amount, got %s", fn, amount.String()))
	}
	n := amount.Long() * int64(sign)
	unit := timeUnit(fn, opts, "years")
	switch unit {
	case "years":
		t = t.AddDate(int(n), 0, 0)
	case "months":
		t = t.AddDate(0, int(n), 0)
	case "weeks":
		t = t.AddDate(0, 0, int(n)*7)
	case "days":
		t = t.AddDate(0, 0, int(n))
	default:
		if o.DateOnly {
			panic(fmt.Sprintf("%s: a date has no :%s", fn, unit))
		}
		t = t.Add(mulDuration(fn, n, durationUnits[unit]))
	}
	if o.DateOnly {
		return NewDate(t)
	}
	return NewDateTime(t)
}

// TimePlus is (t/plus x amount & :unit u). amount is a duration or an
// integer count of :unit (default :years).
func TimePlus(args ...Value) Value {
	if len(args) < 2 {
		panic("t/plus expects a date or datetime, an amount, and optional :unit")
	}
	return shiftTime("t/plus", args[0], args[1], args[2:], 1)
}

// TimeMinus is (t/minus x amount & :unit u), the inverse of t/plus.
func TimeMinus(args ...Value) Value {
	if len(args) < 2 {
		panic("t/minus expects a date or datetime, an amount, and optional :unit")
	}
	return shiftTime("t/minus", args[0], args[1], args[2:], -1)
}

// TimeBetween is (t/between a b & :unit u): b - a as a duration, or as whole
// units (truncated toward zero) when :unit is given. Years and months count
// whole calendar months; the other units divide the exact elapsed time.
func TimeBetween(args ...Value) Value {
	if len(args) < 2 {
		panic("t/between expects two dates or datetimes and optional :unit")
	}
	a := temporalArg("t/between", args[0]).Time
	b := temporalArg("t/between", args[1]).Time
	opts := timeOpts("t/between", []string{"unit"}, args[2:])
	if _, ok := opts["unit"]; !ok {
		return NewDuration(b.Sub(a))
	}
	unit := timeUnit("t/between", opts, "")
	switch unit {
	case "years", "months":
		b = b.In(a.Location())
		months := (b.Year()-a.Year())*12 + int(b.Month()) - int(a.Month())
		shifted := a.AddDate(0, months, 0)
		if months > 0 && shifted.After(b) {
			months--
		} else if months < 0 && shifted.Before(b) {
			months++
		}
		if unit == "years" {
			return NewLong(int64(months / 12))
		}
		return NewLong(int64(months))
	case "weeks":
		return NewLong(int64(b.Sub(a) / (7 * 24 * time.Hour)))
	case "days":
		return NewLong(int64(b.Sub(a) / (24 * time.Hour)))
	}
	return NewLong(int64(b.Sub(a) / durationUnits[unit]))
}

// TimeAfter is (t/after? a b).
func TimeAfter(left Value, right Value) Value {
	return NewBool(temporalArg("t/after?", left).Time.After(temporalArg("t/after?", right).Time))
}

// TimeBefore is (t/before? a b).
func TimeBefore(left Value, right Value) Value {
	return NewBool(temporalArg("t/before?", left).Time.Before(temporalArg("t/before?", right).Time))
}

// TimeInZone is (t/in-zone dt zone): same instant, fields shown in zone.
func TimeInZone(dt Value, zone Value) Value {
	o := temporalArg("t/in-zone", dt)
	if o.DateOnly {
		panic("t/in-zone expects a datetime; a date has no zone")
	}
	return NewDateTime(o.Time.In(loadZone(stringArg("t/in-zone", zone))))
}

func compareTemporal(a, b Value) (int, bool) {
	if da, ok := a.impl.(*dateImpl); ok {
		if db, ok := b.impl.(*dateImpl); ok {
			if da.obj.DateOnly != db.obj.DateOnly {
				panic("comparison cannot mix a date and a datetime")
			}
			return da.obj.Time.Compare(db.obj.Time), true
		}
	}
	if da, ok := a.impl.(*durationImpl); ok {
		if db, ok := b.impl.(*durationImpl); ok {
			switch {
			case da.d < db.d:
				return -1, true
			case da.d > db.d:
				return 1, true
			}
			return 0, true
		}
	}
	return 0, false
}
