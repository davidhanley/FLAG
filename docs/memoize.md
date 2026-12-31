# memoize

`(memoize f & :max-size n :ttl ms)` returns a function that caches `f`'s
results by argument list (runtime/memoize.go). Arguments are compared with
FLAG `=`/`hash`, so `[1 2]`, `{:a 1}` and `nil` work as arguments. Each
`memoize` call owns its own cache; the cache is mutex-protected and safe from
goroutines (two racing first calls may both run `f`).

```clojure
(def slow-square (fn [x] (* x x)))
(def fast (memoize slow-square))
(fast 7)   ;; computed
(fast 7)   ;; cached
```

## Options (FLAG extension)

| Option | Meaning |
|--------|---------|
| `:max-size n` | Keep at most `n` entries; the least recently used is evicted. `n` must be a positive whole number. |
| `:ttl ms` | Entries expire `ms` milliseconds after being computed (same unit as `async/sleep`). `ms` is a positive number. |

Options combine. The optional `&` sentinel is accepted
([kwargs](kwargs.md)): `(memoize f & :ttl 500)`.

```clojure
(memoize f :max-size 1000)
(memoize f :ttl 60000 :max-size 100)
```

## Behaviour

- `nil` and `false` results are cached.
- If `f` panics, nothing is cached; the next call retries.
- Zero-arg and variadic functions work; argument count is part of the key.
- A hit refreshes recency; an expired entry is dropped and recomputed.
- Bad options (`:max-size 0`, `:ttl -1`, unknown or non-keyword keys, odd
  pairs) panic at `memoize` time.
- A `def` cannot memoize itself recursively (the Go init cycle); memoize a
  helper instead.

Tests: `memoize-*` in `tests/language_test.flag`.
