# Dates, times and durations

Three value types are backed by Go's `time.Time` and `time.Duration` but
behave like persistent maps: `get`, keyword call, `assoc`, `keys`, `vals`,
`count`, `contains?`, `find`, `update`, destructuring, `=`, `hash`, `sort`.
They convert to and from Go with no wrapper.

| Type | `type-of` | Backed by | Predicate |
|------|-----------|-----------|-----------|
| calendar date | `:date` | `time.Time` (UTC midnight) | `date?` |
| instant with zone | `:datetime` | `time.Time` | `datetime?` |
| elapsed time | `:duration` | `time.Duration` | `duration?` |

`map?` is **false** for all three (`type-of` is not `:map`).

## Map view

- `:date` → `:year :month :day` (months are **1-based**, keys lowercase).
- `:datetime` → `:year :month :day :hour :minute :second :nano :zone`
  (`:zone` is an IANA name, `"UTC"`, or a fixed offset such as `"+05:30"`).
- `:duration` → `:seconds :nanos` (both carry the duration's sign).

Derived read-only keys work with `get`, keyword call, `contains?` and `find`
but are not part of `keys`, `vals`, `count` or `seq`:

- date/datetime: `:weekday` (`:monday` … `:sunday`), `:yearday` (1–366)
- duration: `:total-nanos`, `:total-millis` (longs),
  `:total-seconds`, `:total-minutes`, `:total-hours` (doubles)

```
(def d (date/of 2026 12 16))
(:weekday d)            ; :wednesday
(:yearday d)            ; 350
(assoc d :day 1)        ; 2026-12-01
(keys d)                ; [:year :month :day]
(let [{:keys [year month]} d] [year month])
```

`assoc`/`conj`/`update` rebuild through Go's `time.Date`, so out-of-range
fields **normalise**: `(assoc d :day 40)` rolls into the next month.
`dissoc` panics (`cannot be removed`); `assoc` of a derived key panics.

## Constructors

| Function | Result |
|----------|--------|
| `(date/of y m d)` / `(date/of {:year .. :month .. :day ..})` | date |
| `(date/today)` | today's date (UTC unless `:zone`) |
| `(date/from-string "2026-03-08")` | date, or `nil` if unparsable |
| `(dateTime/of y [m d h mi s nano])` / `(dateTime/of {map})` | datetime (UTC unless `:zone`) |
| `(dateTime/now [:zone z])`, `(t/now)` | current datetime |
| `(dateTime/parse s [:format f :zone z])` | datetime; panics on failure |
| `(dateTime/formatter "yyyy-MM-dd")` / `(dateTime/unparse f t)` | layout / formatted string |
| `(dateTime/from-epoch n [:unit u :zone z])`, `(dateTime/epoch t [:unit u])` | epoch conversion (`:seconds` default, `:millis`, `:nanos`) |
| `(duration/of :hours 1 :minutes 30 ...)` | duration; units `:hours :minutes :seconds :millis :micros :nanos` |
| `(duration/parse "1h30m")` | duration (Go syntax); panics on failure |

Dates have no zone: `NewDate` takes the calendar day of a Go time in its own
zone. Absent `:zone`, everything is UTC.

## Arithmetic and comparison

- `(t/plus x n [:unit u])`, `(t/minus x n [:unit u])` — `x` is a date or
  datetime, `n` an integer or a duration. Default `:unit` is `:years`
  (matches `(t/years n)`). Units: `:years :months :weeks :days`
  (calendar, via `AddDate`) and `:hours :minutes :seconds :millis :nanos`
  (exact). A date may only move by whole days or calendar units; a duration
  that is not a whole number of days panics.
- `(t/between a b [:unit u])` — without `:unit` a duration; with `:years` or
  `:months` whole calendar units; other units truncate exact elapsed time
  toward zero.
- `(t/before? a b)`, `(t/after? a b)`, `<`, `>`, `compare`, `sort`.
- `(t/in-zone dt "Asia/Tokyo")` — same instant, different zone.
- Equality and `hash` are by instant and kind (a date never equals a
  datetime). Zone does not affect equality of datetimes.
- DST gaps/overlaps follow Go's `time.Date` resolution.

## Printing and JSON

`str`/`println` give ISO forms: `2026-03-08`, RFC 3339 with nanoseconds and
the value's own offset for datetimes, and Go's `1h30m0s` for durations.
`to-json` emits the same as a JSON string. There are no reader literals.

## Go interop

`time.Time`, `*time.Time` (nil → `nil`) and `time.Duration` returned from Go
become datetimes/durations; FLAG values passed to Go parameters of those
types convert back without copying.

## Errors

Unknown options, odd keyword argument counts, non-date arguments and
out-of-range results panic with messages naming the function
(e.g. `t/plus: unknown option :bogus`).

## Not yet implemented

`start-of`, `truncate`, `in-range?`, reader literals.
