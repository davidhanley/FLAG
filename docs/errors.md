# Errors and stack traces

Part of **[The FLAG Book](flag-book.md)**.

FLAG compiles to Go. Generated Go includes
[`//line`](https://pkg.go.dev/cmd/compile#hdr-Compiler_Directives) directives
so frames map to `.flag` / `.lib` paths. Uncaught panics (`throw`, `/` by zero,
`nth` out of range) recover in `main` and print **FLAG file, function, and line
only** — not Go runtime frames.

## What you should see

```
panic: division by zero

foo	testex.flag:1
bar	testex.flag:2
main	testex.flag:3
```

Paths are relative to the nearest `.muse` directory when the crashing file is
inside a MUSE project, otherwise relative to the process working directory
(where you ran `flag-lang` / the binary). Absolute `//line` paths stay in
generated Go so the compiler can resolve them.

Go helpers (`math/big`, `flagrt.Div`, `main.main`, `*_variadic` trampolines)
are omitted. `stacktrace-to-strings` uses the same FLAG lines when `//line`
mapped any `.flag` / `.lib` frames; otherwise it falls back to a Go dump with
`debug.Stack` internals stripped.

`Compile` of a source string (no file path) does not emit `//line`. CLI
`compile` / `build` / `test` and `CompileProgram` do, using each module’s path.

## How it works

Lowering (`libraries/compiler/lower.lib`) records `:source-file` on the compile
context from the module `:path`. Each compiled **list** form appends a
`:raw-stmt` of the form:

```
//line /abs/path/boom.flag:3:3
```

immediately before the Go statement that uses that form’s value. Go then
attributes the following line (and nested lines until the next directive) to
that FLAG location.

Parser AST nodes already carry `:line` / `:col` from the tokenizer. The file
comes from the module path (not yet stamped on every AST node). Macro-expanded
code uses the expansion’s positions when those exist; otherwise it may fall
back to the current file without a line.

## FLAG stack traces

Caught exceptions keep the Go dump from `throw` (or recover). Helpers:

```clojure
(ex-stacktrace e)              ; stacktrace object, or nil
(stacktrace-to-strings st)     ; seq of line strings (the printable frames)
(print-stack-trace e dest)     ; write those lines to a file or channel
(stacktrace-frames st)         ; FLAG frames as maps {:name :file :line :doc :source}
```

`(print-stack-trace e dest)` **is** `stacktrace-to-strings` of `(ex-stacktrace e)`,
one line at a time: files get `line` plus a newline; channels receive each line
string. `dest` must be a file (`io/writer`) or channel.

`(stacktrace-frames st)` is the same FLAG frames as maps. `:doc` / `:source`
come from the [doc side tables](doc.md) keyed by FLAG function name. The
printable `stacktrace-to-strings` format is unchanged.

Thrown values keep identity: `(= "nope" (try (throw "nope") (catch Exception e e)))`.
Immediates (longs, bools) cannot hold a stack; `ex-stacktrace` is then `nil`.

```clojure
(let [e (try (throw "boom") (catch Exception e e))
      lines (stacktrace-to-strings (ex-stacktrace e))]
  (some (fn [s] (str/includes? s "app.flag")) lines))
```

## Tests

`internal/compiler/stacktrace_test.go` checks that generated programs contain
`//line` for the entry file, that `go run` of a panicking program includes
`boom.flag:<line>`, and that division-by-zero prints FLAG-only frames (no
`goroutine` / `math/big`).

`runtime/exception_test.go` checks capture, identity, and that
`print-stack-trace` output equals `stacktrace-to-strings`.

`tests/language_test.flag` `stack-traces` checks identity, `:stacktrace`,
and that printed file contents match `stacktrace-to-strings`. FLAG file
frames are asserted in `stacktrace_test.go` via `CompileProgram` (`flag-lang
test` of the concatenated `tests/` tree still uses `Compile` of a string,
so it has no `//line`).

`scripts/test-stacktrace.sh` (from `./test` and CI) builds real binaries and
checks cwd-relative vs MUSE-relative printed paths.
