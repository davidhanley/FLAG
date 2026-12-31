# `doc`, `source`, `apropos`

Part of **[The FLAG Book](flag-book.md)** (chapter 2 companion).

FLAG stores documentation in **side tables**, never on `FunctionObject`. Calls,
hashing, and printing are unchanged. `(doc f)` looks up a table; calling `f`
does not.

## Forms

```clojure
(doc x)                 ; docstring string, or nil
(source x)              ; stored FLAG source, or nil
(doc-info x)            ; {:name :doc :file :line :source}, or nil
(apropos substr)        ; sorted array of interned names
(stacktrace-frames st)  ; FLAG frames as maps (see errors.md)
```

`(doc x)`, `(source x)`, and `(doc-info x)` are special forms **and** first-class
functions:

- If `x` is a non-local symbol, it is **not** evaluated: `(doc if)` and `(doc +)`
  work.
- If `x` is a local or a computed value, it is evaluated, then looked up by
  function pointer: `(doc f)`, `(describe-fn f)`, `(apply doc [f])`.
- A local that shadows a global uses the value, not the name.

`apropos` and `stacktrace-frames` are ordinary builtins (their arguments evaluate).

## What can be documented

| Form | What is stored |
|------|----------------|
| `(def name "doc" value)` | name + docstring + source |
| `(defn name "doc" [args] body)` | name + docstring + source + function pointer |
| `(fn "doc" [args] body)` | docstring + source on **that** function pointer (anonymous name is not in `apropos`) |
| builtins / special forms | registered at runtime init |
| record instance | generated `RecordDoc` / reconstructed `(defrecord Name [^hint field …])`; not in `apropos` |

Undocumented `(fn [x] x)` and `#()` have no table entry (`(doc …)` is `nil`).
`defn` / `def` always record source so `(source name)` works without a docstring.

```clojure
(defn add "adds two numbers" [a b] (+ a b))
(doc add)                          ; "adds two numbers"
(source add)                       ; the defn form
(:line (doc-info add))             ; source line
(let [f (fn "adds one" [x] (+ x 1))]
  (doc f))                         ; "adds one"
(doc if)                           ; special-form docstring
(apropos "adds two")               ; includes add
```

A helper can inspect a passed function with no REPL involved:

```clojure
(defn describe-fn [f] (doc f))
(describe-fn add)
```

## Zero call-path cost

`runtime/function.go` `FunctionObject` is still `{Fn}`. `NewFunction` does not
consult the tables. `RegisterDoc` runs at `def`/`defn` init (and runtime
`init` for builtins). Lookups happen only when you call `doc` / `source` /
`doc-info` / `apropos` / `stacktrace-frames`.

Function pointers that share a Go `func` (builtins, a `defn`’s variadic
wrapper) share one table entry. Closures each have their own pointer.

## REPL

Same forms work in `flag-lang repl`. `(doc name)` on a just-defined `defn` uses
the same tables as compiled programs.

## Tests

`runtime/doc_test.go` covers the tables, builtins, and arity panics.
`runtime/record_test.go` covers record print and reconstructed `(doc)`.

`tests/language_test.flag` `doc-source-apropos` covers named defs, lambdas,
shadowing, `apply doc`, `apropos`, and `inc` / `identity` / `if`.
