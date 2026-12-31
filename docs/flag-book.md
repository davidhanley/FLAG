# The FLAG Book

A guided path through the FLAG language documentation. Each chapter is a standalone
doc; this file is the table of contents and suggested reading order.

FLAG is a Clojure-inspired Lisp that **compiles to Go** and ships as small native
binaries—not a JVM image with an always-on evaluator.

---

## How to use this book

| Goal | Start here |
|------|------------|
| Install / run something | [Chapter 1 — Introduction](#1-introduction) |
| Language reference | [Chapter 2 — Language manual](#2-language-manual) |
| Math (`math/sqrt`, `round`, …) | [math.md](math.md) |
| Sequences (`range`) | [range.md](range.md) |
| Runtime `Value` / `impl` | [value.md](value.md) |
| HAMT maps and sets | [hamt.md](hamt.md) |
| Sorted maps and sets (`sorted-map`, `sorted-set`) | [sorted.md](sorted.md) |
| Insertion-ordered maps and sets (`ordered-map`, `ordered-set`) | [ordered.md](ordered.md) |
| Function caching (`memoize`, `:max-size`, `:ttl`) | [memoize.md](memoize.md) |
| Dates, times, durations (`date/of`, `dateTime/of`, `t/plus`, `duration/of`) | [datetime.md](datetime.md) |
| Persistent vectors (`\| \|`) | [vectors.md](vectors.md) |
| Sequence extras (`take-while`, `cycle`, `reduced`, `peek`/`pop`, …) | [seq.md](seq.md) |
| Regex (`re-find`, `re-seq`, groups, RE2 differences) | [regex.md](regex.md) |
| Printing (`print`) | [print.md](print.md) |
| Transients (`transient`, `conj!`, `persistent!`) | [transients.md](transients.md) |
| Errors and FLAG stack traces (`//line`) | [errors.md](errors.md) |
| `loop` / `fn` / `recur` tail position | [recur.md](recur.md) |
| File lines (`line-seq`) | [io.md](io.md) |
| HTML rendering (BURP) | [burp.md](burp.md) |
| Write and run tests | [Testing guide](#testing-guide) |
| Profile CPU, memory, blocking, mutex, or traces | [Profiling guide](#profiling-guide) |
| Interactive workflow | [REPL guide](#repl-guide) |
| Multi-file programs & imports | [Chapter 3 — Modules](#3-modules) |
| Wrapping Go packages | [Chapter 4 — Go libraries](#4-go-libraries) |
| HTTP client/server basics | [Chapter 5 — HTTP](#5-http) |
| Goroutines, futures, channels | [Chapter 6 — Async](#6-async) |
| Exposing FLAG to native Go | [Chapter 7 — Go FFI](#7-go-ffi) |
| Worked examples | [Appendices](#appendices--examples) |

---

## Chapters

### 1. Introduction

**[README.md](../README.md)**

Project goals, current state, and quick start (`repl`, `compile`, `build`, `test`).

Themes that run through the rest of the book:

- Fast startup, low memory, small standalone binaries (~10MB or less for small executables)
- No VM in the deploy artifact
- Expressiveness of Lisp with Go’s ecosystem

---

### 2. Language manual

**[flag-lang.md](../flag-lang.md)**

What is implemented **today**: CLI commands, core syntax, special forms, data
literals, destructuring, builtins, functional combinators (`comp`, `complement`,
`fnil`, `every-pred`, `some-fn`, `iterate`, `repeatedly`), control macros
(`as->`, `condp`, `dotimes`), numerics (`quot` / `rem` / `mod` / `compare` / `==` / `rand` / `numerator` / `denominator` / `bit-*` / `math/…`), sequences,
testing, strings (`subs`, `str/lower-case`, `str/index-of`, …), and pointers into modules / async / libraries.

Read this for day-to-day “how do I write FLAG?”

Coding-model card (Clojure deltas, paste into a session): **[ai.md](ai.md)**.

Companion: **[math.md](math.md)** — `math/sqrt`, `pow`, `exp`, `log`, `log10`,
`sin`/`cos`/`tan`, `floor`, `ceil`, `round`, `IEEE-remainder`, and core `bit-*`.

Companion: **[kwargs.md](kwargs.md)** — `& {:keys […]}` is Go extra-args `:k v` pairs (`KWGet`), not a heap map.

Companion: **[map.md](map.md)** — `(map f colls… & :target …)` into array, vector, list, lazy-list, or channel.

Companion: **[errors.md](errors.md)** — uncaught panics show FLAG file/line via
Go `//line` directives; `(ex-stacktrace)`, `(stacktrace-to-strings)`,
`(print-stack-trace)`, `(stacktrace-frames)`.

Companion: **[burp.md](burp.md)** — Hiccup-style HTML rendering (`burp/html`,
`burp/html5`, escaping/raw HTML, style/class/id merge rules, writer arity).

Companion: **[doc.md](doc.md)** — `(doc)` / `(source)` / `(doc-info)` / `(apropos)`
on functions and values (side tables, zero call-path cost).

Companion: **[types.md](types.md)** — `^int` / `^string` / … on let, args,
loop/recur, `update!`, and records; mismatch panics.

---

## Testing guide

**[testing.md](testing.md)**

How the **Smoke** testing system works:

- run tests with `flag-lang test`
- pair source files with `*_test.flag`
- use `deftest`, `testing`, and `is`
- understand how modular test files are loaded

---

## Profiling guide

**[profile.md](profile.md)**

Use `flag-lang profile` for Go CPU and heap profiles, allocation/block/mutex
profiles, execution traces, and race-enabled profile builds. See the guide for
timeouts, pprof web views, and live HTTP profiling.

---

## REPL guide

**[repl.md](repl.md)**

Interactive usage, including:

- evaluating forms in a live session
- `:import` for libraries and modules
- `:load` for loading code from files

---

### 3. Modules

**[modules.md](modules.md)**

File-based modules (not Clojure classpath `ns` soup):

- Header map: `:namespace`, `:exports`, `:imports`
- Qualified imports by default; `:as` and `:refer`
- Private by default; exports are an allowlist
- Macro exports and `libraries/*.lib`
- Build / import graph vs legacy file merge
- Git libraries via **[MUSE](muse.md)** (`.muse` `:libraries`)

---

### 4. Go libraries

**[go-libraries.md](go-libraries.md)**

How FLAG wraps native Go without open host interop:

- Three layers: pure Go → adapter (box/unbox) → `.lib` surface
- No `any` kitchen-sink APIs in pure packages
- `:go-exports` and static adapters
- CSV as the reference library; options maps (e.g. `:fields-per-record`)

---

### 5. HTTP

**[http.md](http.md)**

Thin `net/http` wrapper with request maps, headers, body helpers, and simple
GET/POST helpers.

---

### 6. Async

**[async.md](async.md)**

Concurrency as a **library**, not core:

- Import `async.lib` (`:refer` or `async/…`)
- `go`, `future` (macros)
- `sleep`, channels, `select`
- Design notes (callable futures, non-blocking select, small core)

---

### 7. Go FFI

**[ffi.md](ffi.md)**

Exposing FLAG functions to native Go code:

- The `go-interface` form
- Wrapping compute functions with native type signatures
- Performance considerations and use cases
- Comparing FFI to boxed calls and `:go-exports`

---

## Appendices — examples

| Example | Doc | What it shows |
|---------|-----|----------------|
| Hello | [examples/hello](../examples/hello) | Minimal program |
| Modules | [examples/modules/README.md](../examples/modules/README.md) | Multi-file import, `:as`, `:refer` |
| Concurrency | [examples/concurrency/README.md](../examples/concurrency/README.md) | `async.lib` end-to-end + tests |
| HTTP | [examples/http/README.md](../examples/http/README.md) | Local server, routing, GET/POST client calls |
| FRS | [examples/FRS](../examples/FRS) | Larger real app (CSV, HTML, scoring) |
| Lispbench | [lispbench.md](lispbench.md) | FLAG vs Clojure microbenches (FRS-shaped) |
| Compiler libs | [compiler.md](compiler.md) | FLAG tokenizer / AST / macros / IR pipeline |

Run examples with:

```bash
go run ./cmd/flag-lang build path/to/main.flag -o /tmp/app
go run ./cmd/flag-lang test path/to/example   # when tests exist
```

---

## Related (not chapters)

| File | Role |
|------|------|
| [AGENTS.md](../AGENTS.md) | Instructions for coding agents working in this repo |
| [LICENSE](../LICENSE) | License |

---

## Suggested paths

**New to FLAG (half day)**  
1 → 2 (skim) → hello example → 3 (header + import) → modules example.

**Shipping a tool that uses CSV / HTML**  
2 → 3 → 4 → FRS or a thin app with `csv.lib` / `burp.lib`.

**Concurrent services**  
2 → 3 → 5 → concurrency example → 4 if you wrap more Go libs (e.g. Kafka).

**Contributing to the compiler / runtime**  
All chapters, then the tree under `internal/compiler` and `runtime/`.

---

## Status

This book tracks the **current** repo. FLAG is evolving; when behavior and docs
diverge, prefer the implementation and update the chapter.

Last structure update: chapters linked to existing docs as of the async / modules
library work.
