# `Value` and `impl`

Part of **[The FLAG Book](flag-book.md)**.

Runtime `Value` is `{d, impl}`. There is no tag and no `unsafe.Pointer`.
Heap payload lives on that impl (for example `*stringImpl.value`).
`d` still holds longs, doubles, bools, and packed collection lengths.

```go
type impl interface {
    hashImpl(v Value) uint64
    typ(v Value) Value   // type-of keyword (`type` is reserved in Go)
    String(v Value) string
    assoc(v Value, entries ...Value) Value
    dissoc(v Value, keys ...Value) Value
    get(v Value, key Value, missing Value) Value
    contains(v Value, key Value) bool
    find(v Value, key Value) Value
    keys(v Value) Value
    vals(v Value) Value
    first(v Value) Value
    rest(v Value) Value
    next(v Value) Value
    last(v Value) Value
    conj(v Value, entries ...Value) Value
    count(v Value) int
    isEmpty(v Value) bool
    notEmpty(v Value) Value
    seq(v Value) Value
    nth(v Value, i int, missing Value, hasMissing bool) Value
    slowNth(v Value, i int, missing Value, hasMissing bool) Value
    drop(v Value, n int) Value
    cons(v Value, item Value) Value
    seqQ(v Value) bool
    seqCursor(v Value) seqCursor
    eq(v Value, other Value) bool
    isTruthy(v Value) bool
    isNil(v Value) bool
    compare(v Value, other Value) Value
    toAny(v Value) any
    toNative(v Value) any
    asString(v Value) string
    asIdent(v Value) (string, bool)
    apply(v Value, args ...Value) Value
    asIndex(v Value) (int, bool)
    asCount(v Value, name string) int
    toJSON(v Value) (any, error)
    name(v Value) string
    exMessage(v Value) Value
    goSeq(v Value) []Value
    isNumeric(v Value) bool
    add(v, other Value) Value
    sub(v, other Value) Value
    mul(v, other Value) Value
    div(v, other Value) Value
    quot(v, other Value) Value
    cmpNum(v, other Value) int
    abs(v Value) Value
    toDouble(v Value) Value
    numerator(v Value) Value
    denominator(v Value) Value
    toFloat64(v Value) float64
    toRat(v Value) *big.Rat
    toBigInt(v Value) *big.Int
    bitLong(v Value, name string) int64
    addLong(v Value, n int64) Value
    addDouble(v Value, n float64) Value
    addRatio(v Value, n *big.Rat) Value
    addBigInt(v Value, n *big.Int) Value
    // sub/mul/div/quot/cmp + Long/Double/Ratio/BigInt similarly
}

type Value struct {
    d    float64
    impl impl
}
```

`hash` / `typ` / `String` / `assoc` / `dissoc` / `get` / `contains` take the
`Value` so longs and bools can still read `d`. Constructors return
`Value{d, impl}` directly (`NewLong` uses `longImpl{}`; `NewString` uses
`&stringImpl{value: s}`). `TypeOf` calls `v.impl` directly. `(hash x)` is `flagrt.Hash`, a direct
function (not on `impl`): if `hashCache` is 0 it calls `hashImpl` and stores
`computed | 1`. Heap impls cache on `defaultImpl`; immediates skip the cache
because they share a value impl.
Equal numbers share a hash (`1`, `1.0`, `1N`, `2/2`). Ordered collections mix
element hashes; maps/sets mix keys and values commutatively. Printing is
`v.String()` → `v.impl.String(v)` (`fmt.Stringer`). There
is no `ValueToString`. Records print `{Name:"dave", Age:3}` (no Go type, no
`flag:` tags); `(doc rec)` reconstructs the `defrecord` form. `Assoc` is `v.impl.assoc(v, entries...)`. Map, array, vector, and
record override `assoc` (record copies the struct and `Require*`s typed fields). Array-maps store up to 8 pairs in `arrayMapImpl.kvs [16]Value` (one heap object,
no backing slice). They are not vectors. Compiled `{k v ...}` of 0–8 pairs is
`NewMapLit(n, k, v, ...)`. `n` is the pair count. Distinct keyword keys are
copied into an exact-size array-map (the variadic slice is not retained).
When the compiler can see those keys are distinct keyword constants it emits
inlinable `NewMapLit0`–`NewMapLit8` instead, and `(:kw {lit})` becomes
`KeywordGetLitN`, so a discarded literal can stay on the stack. Other keys, or
a repeated keyword, fall back to `NewMap` so last-wins still holds. `assoc` of any number of pairs copies that array once
(last-wins if a key repeats), then promotes to HAMT if the result has more than
8 unique keys. A no-op (same keys and `=` values) returns the original map.
Keyword and symbol keys are interned, so assoc/get identity-scan `impl` pointers
(Clojure `PersistentArrayMap.indexOf` for `Keyword`); other keys still use
`valueSlotEq` then `Eq` (so `{1 :a}` assoc/get with `1.0` matches). `Dissoc` and `MapDissoc` are `v.impl.dissoc(v, keys...)`;
map and nil override `dissoc`. `Get` is `v.impl.get(v, key, missing)` after arity
checks; map, set, array, vector, string, date, record, and nil override `get`.
`Contains` is `v.impl.contains(v, key)`; map, set, date, record, and nil override
`contains` (`nil` is `false`). `Find` is `v.impl.find(v, key)`; map, date, record,
and nil override `find` (`nil` is `nil`). `Keys` / `Vals` are `v.impl.keys(v)` and
`v.impl.vals(v)`; map, date, record, and nil override them (`nil` is `nil`). Other types
inherit `defaultImpl`, which panics. `First` is `v.impl.first(v)`; nil, list, array,
vector, lazy-list, range, set, and string override it. `Rest` is `v.impl.rest(v)` on the
same types including nil (`nil`, cheaper than allocating `()`). `Next` is
`v.impl.next(v)` (nil is `nil`; empty rest is `nil`). `Last` is `v.impl.last(v)`
on nil, list, array, vector, lazy-list, and range (`last` of nil/`[]` is `nil`).
`Conj` is `v.impl.conj(v, entries...)` after
the arity check; nil (as empty list), list, vector, set, map, and record override it.
Persistent array `conj` panics (use a transient or vector).
`Count` /
`IsEmpty` / `NotEmpty` / `Seq` dispatch the same way. Nil counts as 0 and is
empty; string `seq` is `vec` of runes. `Nth` / `SlowNth` / `Drop` / `Cons` /
`seq?` dispatch the same way (`seq?` is true for list, array, vector, lazy-list, range;
`drop` of nil with `n>0` is `()`, `drop 0` is identity).
`newSeqCursor` is `v.impl.seqCursor(v)`. `Eq` /
`IsTruthy` / `IsNil` / `Compare` dispatch through `impl`. Numeric `=` uses
`isNumeric` then `cmpNum`. FFI conversion is the same: `ValueToAny` is
`toAny`, Go/native unbox is `toNative`, JSON is `toJSON`, `name` is `name`,
`ex-message` is `exMessage`, and string/symbol names use `asIdent`/`asString`.
Array `toAny` is `[]any`; file `toNative` is the host `*os.File`.
`Call` is `fn.impl.apply(fn, args...)` for unknown callees. A keyword
literal compiles to `flagrt.KeywordGet(coll, kw)` (`KeywordGetDefault` with a
default): `(:name person)` is `(get person :name)` without `Call`. On an
array-map this identity-scans interned keyword `impl` pointers (no `Eq`), like
Clojure `PersistentArrayMap.valAt` for `Keyword`. Keywords and
symbols are interned in `NewKeyword` / `NewSymbol` (same name is the same
`Value`, hash precomputed). Map lookup has an `*arrayMapImpl` then `*mapImpl`
fast path. Maps of at most 8 unique keys are array-maps (linear scan, compact
heap); the 9th unique key promotes to a FLAG-owned 32-way bitmap HAMT
(`docs/hamt.md`). `(sorted-map)` is a separate AVL tree (`docs/sorted.md`).
`(ordered-map)` is a HAMT plus an insertion chain (`docs/ordered.md`).
`type-of` is `:map` for array-map, HAMT, string-keyed `group-by` maps,
sorted-map, and ordered-map, and
`=` / `hash` match across representations. Dissoc does not demote HAMT back to
array-map. HAMT burst updates (multi-key `assoc`, `NewMap` of many pairs) copy
each node once per transient session then freeze. Maps, dates,
and records used as functions still `Call` and look up the argument in themselves
(`({:a 1} :a)`). Sets return the member or the optional default. Functions run
`Fn`. `asIndex` / `asCount` unbox non-negative integers without a type switch.

Longs, doubles, and bools reuse one `impl` iface each (`longType` / `doubleType` /
`boolType`), so `NewLong` / `NewDouble` / `NewBool` do not allocate. `true` /
`false` are interned `TrueValue` / `FalseValue`.

Binary math is double-dispatch, not a tag switch. `(+ a b)` is `flagrt.Add(a, b)`.
Two longs take `addLongs` directly (no vtable). Otherwise if `a` is a long it
unboxes and calls `b.impl.addLong(b, a.Long())` (same pattern for double/ratio/bigint and for
`-` `*` `/` `quot` `cmpNum`). `(inc x)` / `(dec x)` are `flagrt.Inc` / `Dec`:
longs use `addLongs`; other types `x.impl.addLong(x, 1)` / `addLong(x, -1)`. Long-long
`<` / `>=` in `compareOrdered` also skip the numeric vtable. Variadic `(+ 1 2 3)` and `(apply + xs)` fold that
binary `Add`; the two-arg path is not itself variadic. `(< a b c d)` is chained
binary compares, like Clojure. A `Value` with a nil `impl` is uninitialized and
those calls panic.

`value_impl.go` holds `defaultImpl` (panic stubs for optional ops). Required
methods (`hashImpl`, `typ`, `String`) live on each type’s file (`nil.go`,
`string.go`, `long.go`, `double.go`, …). Type-specific overrides such as `assoc`/`dissoc`
stay in that same file. Remaining Go type checks use `isType[T]` or a solitary
`asImpl[T]` assertion. Avoid switching on `v.impl`.

Do not put every FLAG function on `impl` yet. When types are known at compile
time, `(+ a b)` can skip the first hop (`b.addLong(a.longValue)`) or become a
native add.
