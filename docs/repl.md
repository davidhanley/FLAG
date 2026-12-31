# REPL (`flag-lang repl`)

The REPL is the fastest way to try FLAG forms without building a binary.

Start the vanilla REPL with:

```bash
go run ./cmd/flag-lang repl
```

When the current directory, or the supplied file/directory, belongs to a MUSE
project, this command compiles a project REPL and runs it:

```bash
flag-lang repl
flag-lang repl path/to/app.muse
flag-lang repl path/to/project/
flag-lang repl path/to/project/main.flag
```

The executable is written beside the MUSE file as `<project-name>-repl`
(`app.muse` produces `app-repl`). It is stdio-only and does not run the
application's top-level entry forms.

Bound names:

- every non-macro `:exports` value from imported modules
- every top-level `def` / `defn` in the **entry** file, even without `:exports`

Names are unqualified when unique, and always as `namespace/name`, for example
`(add 2 3)`, `(math/add 2 3)`, `(fractions)`, `(frs/fractions)`. Private defs
in imported modules stay unbound (they are not Go-exported).

If no `.muse` applies, an explicit path is an error. With no path, the command
keeps using the vanilla Yaegi REPL.

## REPL in an application

Set a port in the MUSE file:

```clojure
{:libraries []
 :repl {:port 12345}}
```

`flag-lang build app.muse` still creates and runs the normal application. In
addition, the application starts an in-process REPL server on port 12345. All
TCP sessions share one interpreter and compiler with the application's public
project values; `:quit` closes only that TCP connection.

Use `nc` for a raw TCP connection:

```bash
nc localhost 12345
```

or connect through the CLI:

```bash
flag-lang repl --connect localhost:12345
```

Telnet also sends control bytes, but FLAG strips carriage returns so basic
telnet input generally works. `nc` is preferred.

At the prompt, ordinary FLAG forms are compiled and evaluated in a live session,
so `def`, `defn`, and `defmacro` stay available for later input.

`(doc x)`, `(source x)`, `(doc-info x)`, and `(apropos substr)` work here and in
compiled programs (see [doc.md](doc.md)). `(doc if)` does not evaluate `if`.

## Commands

### `:import`

Import a library or module into the current REPL session using the same import
spec syntax as module headers:

```clojure
:import "async.lib"
:import ["async.lib" :refer [future sleep]]
:import ["chess.flag" :as "ch" :refer [move]]
```

- String imports register qualified names like `async/future`
- `:refer` brings selected names into the local REPL scope
- `:as` changes the qualified prefix

### `:load`

Load and evaluate FLAG code from a file:

```clojure
:load "examples/concurrency/main.flag"
```

Loaded files run in the current REPL session, so their defs and functions remain
available after the command finishes.

If the file has a module header with `:imports`, those imports are resolved and
loaded first.

### `:help`, `:quit`, `:exit`

- `:help` prints the REPL commands
- `:quit` and `:exit` leave the REPL

## Example

```clojure
:import ["async.lib" :refer [future sleep]]
(def f (future (do (sleep 10) 42)))
(f)
```

You can also load code from disk and call what it defines:

```clojure
:load "path/to/file.flag"
(my-function)
```

## Compiled code vs Yaegi

The REPL compiles FLAG with the same lowering as `flag-lang build`, then evaluates
the generated Go in [Yaegi](https://github.com/traefik/yaegi). Yaegi only sees
runtime identifiers that are registered as `flagrt` symbols.

Those symbols are generated from every exported `runtime` func, var, and type
(`internal/repl/runtime_symbols_gen.go`), except generic functions that cannot
be registered with `reflect.ValueOf`. After adding a runtime API that the
compiler may emit as `flagrt.Name`, regenerate:

```bash
go generate ./internal/repl
```

That keeps forms such as `doseq` / `for` (`flagrt.MapCat`) and bit ops
(`flagrt.BitAnd`, …) working in the REPL without a hand-maintained allowlist.
