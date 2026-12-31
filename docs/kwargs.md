# Keyword arguments (`& {:keys […]}`) and mixed rest + kwargs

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
- At a direct call to a known same-compilation `defn`, FLAG checks the keyword
  sequence while compiling. An odd sequence and an unknown literal key produce
  compiler warnings; compilation continues.
- Computed keys cannot be checked by the compiler. Through `apply`, another
  dynamic callee, or otherwise unknown signatures, the compiler stays silent.
- Unknown keys are ignored by runtime `KWGet`; runtime keeps the even-length
  check.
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

Core sequence builders share mixed rest + kwargs: extra collections before
call-site `&`, then `:target` / `:buffer-size` (and `pmap` `:workers`). See
[map.md](map.md) and [seq.md](seq.md). This rest-map convention is also used
for `defn` / `fn`.

## Mixed rest + kwargs

You can combine rest and kwargs with two `&` sentinels:

```clojure
(defn mixed [a b & xs & {:keys [mode] :or {mode :default}}]
  [a b xs mode])

(mixed 1 2 3 4)                      ;; [1 2 [3 4] :default]
(mixed 1 2 3 4 & :mode :special)     ;; [1 2 [3 4] :special]
```

The `&` symbol at the call site is a self-evaluating sentinel (not a variable lookup):

```clojure
(mixed 1 2 3 4 & :mode :special)  ;; & is the AmpersandSymbol
(name &)                          ;; "&"
```

### How it works

1. At the call site, bare `&` is an interned symbol (`flagrt.AmpersandSymbol()`).
2. The callee splits extra args at the `&` sentinel via `flagrt.SplitRestKWArgs`.
3. Rest args go to the rest array; kwargs go to keyword argument bindings.
4. Without `&` at the call site, all extras go to rest, kwargs use defaults.

Existing kwargs-only callees optionally accept a leading `&`:

```clojure
(kw-add 1 2 :c 4)         ;; unchanged
(kw-add 1 2 & :c 4)       ;; also works (& stripped before kwarg check)
```

## `apply`

`apply` spreads **only the last argument before `&`**. Keyword pairs may sit
inside that sequence or after it with a call-site `&`:

```clojure
(apply map [inc [1 2 3] & :target :vector])     ;; & inside the last seq
(apply map [inc [1 2 3]] & :target :vector)     ;; & after the last seq
(apply map inc [[1 2 3]] & :target :vector)     ;; prefix args, then seq, then kwargs
(apply rest-kw [1 2 3] & :k 9)
```

`(apply map inc [1 2 3] & :target :vector)` still means `(map inc 1 2 3 …)` —
the last seq is spread into `map`'s arguments, so wrap the collection:
`(apply map inc [[1 2 3]] & :target :vector)`.

## Macros

`defmacro` uses the same mixed pattern. Call-site `&` is the `&` symbol in the
argument AST (not a name lookup). Rest forms are everything before `&`; keyword
pairs follow it. Without `&`, leftover arguments are rest (mixed) or kvs
(kwargs-only).

```clojure
(defmacro with-tag [x & forms & {:keys [tag]}]
  [x tag forms])

(with-tag 1 2 3)            ;; [1 nil 2 3]
(with-tag 1 2 3 & :tag :a)  ;; [1 :a 2 3]
```

Macro kwargs currently bind `:keys`. Missing keys are `nil`. Expansion does not
yet apply `:or` or `:as`.

The REPL compiles rest and mixed-kwargs `defn`s as a single `args ...Value`
function (not a fixed-arity helper plus wrapper), so `args[n:]` is in scope.

## Go shape

```go
func foo(args ...flagrt.Value) flagrt.Value {
    kvs := flagrt.StripLeadingAmpersand(args[2:])
    flagrt.CheckKWArgs(kvs)
    c := flagrt.KWGet(kvs, flagKw_c, flagrt.NilValue)
    // ...
}

func mixed(args ...flagrt.Value) flagrt.Value {
    restPart, kvs := flagrt.SplitRestKWArgs(args[1:])
    xs := flagrt.NewArray(restPart...)
    flagrt.CheckKWArgs(kvs)
    mode := flagrt.KWGet(kvs, flagKw_mode, flagKw_default)
    // ...
}
```

## Runtime functions

- `flagrt.AmpersandSymbol()` — returns the interned `&` symbol
- `flagrt.IsAmpersand(v)` — checks if a value is the `&` sentinel
- `flagrt.SplitRestKWArgs(extras)` — splits extras at the first `&`;
  returns `(rest, kvs)` where `kvs` is `nil` if no sentinel
- `flagrt.StripLeadingAmpersand(kvs)` — removes leading `&` if present;
  used by kwargs-only callees to tolerate optional `&`
