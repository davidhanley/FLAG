package runtime

// Statically bound adapters for the date/time functions. Unlike most of
// gobind_gen.go these take keyword options, so they receive the raw argument
// slice and check arity themselves.

var (
	GoBind_runtime_DateOf         = NewFunction(DateOf)
	GoBind_runtime_DateToday      = NewFunction(DateToday)
	GoBind_runtime_DateFromString = NewFunction(func(args ...Value) Value {
		goArgArityExact("date/from-string", args, 1)
		return DateFromString(args[0])
	})
	GoBind_runtime_DateTimeOf        = NewFunction(DateTimeOf)
	GoBind_runtime_DateTimeParse     = NewFunction(DateTimeParse)
	GoBind_runtime_DateTimeFromEpoch = NewFunction(DateTimeFromEpoch)
	GoBind_runtime_DateTimeEpoch     = NewFunction(DateTimeEpoch)
	GoBind_runtime_DurationOf        = NewFunction(DurationOf)
	GoBind_runtime_DurationParse     = NewFunction(func(args ...Value) Value {
		goArgArityExact("duration/parse", args, 1)
		return DurationParse(args[0])
	})
	GoBind_runtime_TimePlus    = NewFunction(TimePlus)
	GoBind_runtime_TimeBetween = NewFunction(TimeBetween)
	GoBind_runtime_TimeBefore  = NewFunction(func(args ...Value) Value {
		goArgArityExact("t/before?", args, 2)
		return TimeBefore(args[0], args[1])
	})
	GoBind_runtime_TimeInZone = NewFunction(func(args ...Value) Value {
		goArgArityExact("t/in-zone", args, 2)
		return TimeInZone(args[0], args[1])
	})
)
