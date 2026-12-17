# Insertion-ordered maps and sets

Part of **[The FLAG Book](flag-book.md)**.

`(ordered-map)` / `(ordered-set)` are persistent **linked HAMTs**
(`runtime/ordered.go`): a FLAG-owned 32-way bitmap HAMT for lookup
(`docs/hamt.md`) plus a doubly linked insertion chain of keys. They are not
the AVL trees used by `(sorted-map)` (`docs/sorted.md`). `type-of` is still
`:map` / `:set`. `(ordered? coll)` is true only for these collections.

`=` / `hash` match a hash-map or hash-set with the same entries. Seq, `keys`,
`vals`, and print follow **first-insertion** order. Replacing a key keeps its
position; a new key is appended. Duplicate constructor keys keep the first
position and the last value.

There are no transients. `(into (ordered-map) pairs)` / `(into (ordered-set) xs)`
use persistent `conj`. `{}` / `#{}` stay unordered (array-map then HAMT).
`(ordered? {})` is false even though small array-maps happen to print in
insertion order.

Do not wrap mutable Go libraries (`wk8/go-ordered-map`,
`elliotchance/orderedmap`). Those are not persistent. FLAG owns this structure
the same way it owns HAMT.

Get / contains are O(log₃₂ n). Assoc of a new key, assoc of an existing key,
and dissoc are O(log₃₂ n) HAMT updates (neighbors of a removed key are
relinked). Seq walks the chain.

## Constructors

| Form | Meaning |
|------|---------|
| `(ordered-map k v …)` | Empty or populated map; last value wins on a key |
| `(ordered-set x …)` | Set; duplicates collapse, first insertion kept |
| `(ordered? coll)` | True for ordered-map / ordered-set |

```clojure
(ordered-map :b 2 :a 1)           ;; {:b 2 :a 1}
(keys (ordered-map :b 2 :a 1))    ;; [:b :a]
(= (ordered-map :a 1) {:a 1})     ;; true
(keys (assoc (ordered-map :a 1 :b 2) :a 9))  ;; [:a :b]
(vec (ordered-set 3 1 2))         ;; [3 1 2]
(union (ordered-set 1 2) #{2 3})  ;; ordered-set, vec [1 2 3]
```

Odd `ordered-map` args panic.

## Ops

`assoc` / `dissoc` / `get` / `contains?` / `find` / `keys` / `vals` / `conj` /
map-as-function stay ordered. `conj` on a set appends new members. Set algebra
(`union`, `intersection`, `difference`, `subset?`, `disjoint?`, `select`)
accepts mixed hash, sorted, and ordered sets. If the **first** set is ordered,
the result is ordered (insertion order of that first set, then new members from
later sets in the order they are visited).

`(transient (ordered-map))` panics — same as sorted maps.
