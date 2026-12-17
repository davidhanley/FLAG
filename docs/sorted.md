# Sorted maps and sets

Part of **[The FLAG Book](flag-book.md)**.

`(sorted-map)` / `(sorted-set)` are persistent **AVL trees** of `Value`s
(`runtime/sorted.go`). They are not HAMTs (`docs/hamt.md`). `type-of` is still
`:map` / `:set`. `(sorted? coll)` is true only for these trees.

Order is FLAG `compare` (numbers, strings, keywords, symbols of the same kind).
`=` / `hash` match a hash-map or hash-set with the same entries. Seq, `keys`,
`vals`, and print follow comparator order, not hash-map string sort.

There are no transients. `(into (sorted-map) pairs)` / `(into (sorted-set) xs)`
use persistent `conj`. Clojure’s `PersistentTreeMap` is the same.

## Constructors

| Form | Meaning |
|------|---------|
| `(sorted-map k v …)` | Empty or populated map; last value wins on a key |
| `(sorted-map-by cmp k v …)` | Same, ordered by `cmp` |
| `(sorted-set x …)` | Set; duplicates collapse |
| `(sorted-set-by cmp x …)` | Same, ordered by `cmp` |
| `(sorted? coll)` | True for sorted-map / sorted-set |

`cmp` is a two-arg FLAG function. A **number** (neg / 0 / pos) is a Java-style
comparator. A **boolean** predicate (`>`) uses Clojure `AFunction.compare`:
true → −1, else the swapped call, else 0.

`-by` is a separate name because a `:comparator` keyword would be a legal map
key.

```clojure
(sorted-map :b 2 :a 1)           ;; {:a 1 :b 2}
(keys (sorted-map :b 2 :a 1))    ;; [:a :b]
(= (sorted-map :a 1) {:a 1})     ;; true
(sorted-map-by > 1 :a 2 :b)      ;; {2 :b, 1 :a}
(vec (sorted-set 3 1 2))         ;; [1 2 3]
(union (sorted-set 1 2) #{2 3})  ;; sorted-set #{1 2 3}
```

Odd `sorted-map` args panic. Zero-arg `sorted-map-by` / `sorted-set-by` panics.

## Ops

`assoc` / `dissoc` / `get` / `contains?` / `find` / `keys` / `vals` / `conj` /
map-as-function stay on the same tree (and the same comparator). `conj` on a
set adds members. Set algebra (`union`, `intersection`, `difference`,
`subset?`, `disjoint?`, `select`) accepts mixed hash and sorted sets. If the
**first** set is sorted, the result is sorted with that comparator (Clojure).

`(transient (sorted-map))` panics — same as Clojure tree maps.

## `compare`

Default order uses `compare`. Keywords compare by name, symbols by name.
Mixed kinds (keyword vs long, keyword vs symbol) panic.

## Lispbench

`sorted-map-assoc` and `sorted-set-conj` in `examples/lispbench` grow `n`
integer keys vs Clojure `PersistentTreeMap` / `PersistentTreeSet`.
See [lispbench.md](lispbench.md).
