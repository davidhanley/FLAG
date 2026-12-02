# Keyword arguments (`& {:keys […]}`)

Part of **[The FLAG Book](flag-book.md)** (chapter 2 companion).

FLAG rest map params are Go extra args, not a heap map:

```clojure
(defn go-map [f coll & {:keys [target buffer-size]}]
  ...)

(go-map f xs :target :vector :buffer-size 10)
```

The compiler leaves leftover args as `args[n:]` (`:k`, `v`, `:k`, `v`). Lookups
are `flagrt.KWGet` — a linear scan, last duplicate wins. No FLAG map or vector
is allocated.

## Rules

- Even number of extra args (else panic: `"keyword arguments expect even key/value pairs"`).
- Unknown keys are ignored.
- `:or {c 0}` uses the default when the key is absent.
- `:as m` **does** build a map (only if you ask).
- `& xs` is still an array (unchanged).
- `recur` arity is the **positional** count. Keyword bindings stay from the
  original call (you do not re-pass `:by` on `recur`).

```clojure
(defn kw-step [n & {:keys [by]}]
  (if (< n 3)
    (recur (+ n by))
    n))
(kw-step 0 :by 1)  ;; 3
```

Core `map` still treats extra args as more seqs. This convention is for `defn` /
`fn` rest maps.

## Go shape

```go
func foo(args ...flagrt.Value) flagrt.Value {
    flagrt.CheckKWArgs(args[2:])
    c := flagrt.KWGet(args[2:], flagKw_c, flagrt.NilValue)
    // ...
}
```
