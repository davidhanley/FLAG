# Transients

Part of **[The FLAG Book](flag-book.md)** (chapter 2 companion).

Clojure transients: a mutable, single-threaded working copy of a persistent
collection. `persistent!` freezes it. FLAG supports **arrays** (`[]`),
**lists** (`'()` / `(list …)`), **vectors** (`| |`), **maps**, **sets**,
and **strings**.

```clojure
(def t (transient [1 2]))
(conj! t 3)
(persistent! t)   ;; [1 2 3]

(persistent! (conj! (transient '(1 2)) 0))  ;; (0 1 2)
(persistent! (conj! (transient | 1 2 |) 3)) ;; | 1 2 3 |

(persistent! (assoc! (transient {:a 1}) :b 2))  ;; {:a 1 :b 2}
(persistent! (conj! (transient #{1}) 2))       ;; #{1 2}
(persistent! (conj! (transient "he") "llo"))   ;; "hello"
```

Clojure has no list or string transients; FLAG does. List `conj`/`pop` are
front operations. String transients are **append-only** (`strings.Builder`):
`conj!` concatenates strings (including 1-rune strings from `seq` / `first`).
FLAG vector transients match Clojure vector transients (append / `assoc!` /
`pop!` at the end). Map and set transients match Clojure (`assoc!` /
`dissoc!` / `conj!` on maps; `conj!` / `disj!` on sets). Small maps stay
array-maps until the 9th unique key, then promote to a HAMT transient.

## API

- `(transient coll)` — array, list, vector, map, set, or string. Empty **array**
  transients start at capacity 8 and grow when `conj!` / `assoc!` would pass
  the end. **Vector** transients are a mutable 32-way trie plus a 32-slot tail
  (see [vectors.md](vectors.md)). **List** transients keep a mutable head
  pointer over the existing immutable spine. **Map** transients copy an
  array-map or wrap a HAMT session. **Set** transients wrap a HAMT session.
  **String** transients copy into a growable buffer (min 8 bytes).
- `(persistent! t)` — freeze `t` to the same kind and **invalidate** `t`.
- `(conj! t)` / `(dissoc! t)` / `(disj! t)` — identity (even after
  `persistent!`, like Clojure).
- `(conj! t x y …)` — **array/vector:** append; **list:** prepend (last arg
  ends up in front); **map:** merge 2-vectors or maps; **set:** add;
  **string:** append strings. Returns `t`.
- `(assoc! t i x)` — array/vector: replace at `i`, or append when `i` equals
  `count`. **Map:** key/value pairs. List, set, and string transients panic.
- `(dissoc! t k …)` — map transients only.
- `(disj! t x …)` — set transients only.
- `(pop! t)` — **array/vector:** drop last; **list:** drop first. Empty panics.
  Map, set, and string transients panic.

`count` works on all of them (string transients: Unicode rune count, like
persistent strings). `nth` / `get` work on array and vector transients.
`get` / `contains?` work on map and set transients. List
transients match persistent lists: `nth` panics (`use slow-nth`);
`slow-nth` walks the spine. Persistent ops (`conj`, `assoc`, `seq`, `first`,
…) do not work.

## Clojure rules FLAG matches

- The original persistent collection is never mutated.
- After `persistent!`, further `conj!` / `assoc!` / `dissoc!` / `disj!` /
  `pop!` / `count` / `persistent!` panic (`Transient used after persistent! call`).
- `(transient t)` when `t` is already transient panics.
- `nil` is not supported.
- `type-of` is `:transient-array`, `:transient-list`, `:transient-vector`,
  `:transient-map`, `:transient-set`, or `:transient-string`. Printed forms
  are `#<transient-array>` / `#<transient-list>` / `#<transient-vector>` /
  `#<transient-map>` / `#<transient-set>` / `#<transient-string>`.
- Distinct transients are never `=`; a transient equals itself.
- `into` on an array, list, vector, map, set, or string target uses transients internally.

Persistent **array** `conj` and grow-`assoc` panic (`conj on array requires a
transient`; `assoc cannot grow an array`). Grow arrays with
`(conj! (transient []) …)` / `(assoc! t (count t) x)` / `into`, or use a
vector. Spare capacity is transient-only.
Persistent **vector** `conj` / `assoc` / `pop` copy O(log₃₂ n) trie nodes (or
just the tail).

## Not yet

- None of the Clojure transient collection kinds are missing. Map transients
  that promote to HAMT stay HAMT after `dissoc!` even if they shrink below 8
  keys (same as Clojure `TransientHashMap`). FLAG extras vs Clojure: list
  transients, array transients, and append-only string transients.
