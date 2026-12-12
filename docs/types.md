# Declared type checks

Part of **[The FLAG Book](flag-book.md)**.

`^int`, `^long`, `^float`, `^double`, `^string`, `^bool`, and `^boolean` on
bindings are **runtime checks**, not Go unboxing. Locals stay `flagrt.Value`.
An incompatible value panics (`expected integer`, `expected double`,
`expected string`, `expected boolean`). Untyped bindings are unchanged and
pay no check.

| Hint | Accepted `Value` |
|------|------------------|
| `int` / `long` | 64-bit integer (`NewLong`) |
| `float` / `double` | float64 (`NewDouble`) |
| `string` | string |
| `bool` / `boolean` | boolean |

Unknown hints (`^foo`) are compile errors. Nested `^int ^{:volatile true} n`
is allowed. Type hints on destructuring patterns are not supported.

Checked at:

- `let` bindings
- `fn` / `defn` parameters
- `loop` init and `recur` arguments
- `update!` of a typed volatile local
- `defrecord` constructors (`Require*` unbox) and `(assoc rec :field v)`

```clojure
(let [^int a 1] a)                 ; 1
(let [^int a "x"] a)               ; panic: expected integer
(defn typed-inc [^int n] (+ n 1))
(assoc (->nutrients 1 2 3) :c 9)   ; new record
(assoc rec :c "x")                 ; panic: expected integer
```

`(assoc record :field v)` of a basis field stays a record (and still
`Require*`s typed fields). `(assoc record :unknown v)` promotes to a map
with the record fields plus the extra key, like Clojure. `(dissoc record
:field)` of a basis field also becomes a map; `dissoc` of a missing key
keeps the record. Original records are not mutated.

Each `defrecord` struct implements `flagrt.RecordAccess` with a `switch` on
FLAG field names for `get` / `assoc` (no reflection). `NewRecord` of a
plain Go struct still uses a reflection adapter.

Records print as `{Field:value, ...}` using the exported Go field names, with
quoted strings and no Go type or `flag:` tags:

```clojure
(defrecord person [^string name ^int age])
(str (->person "dave" 3))   ; {Name:"dave", Age:3}
(doc (->person "dave" 3))   ; (defrecord person [^string name ^int age])
```

`(doc)` / `(source)` of a record instance reconstruct that declaration from the
struct (FLAG field names from tags, `^int`/`^string`/`^float`/`^bool` from Go
types). Constructors still keep the original `defrecord` form in the doc tables.

Checks are `flagrt.CheckHint` inserted only where a hint is present.
