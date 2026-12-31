# MUSE

Part of **[The FLAG Book](flag-book.md)**.

MUSE is FLAG’s build file. A `.muse` file is a FLAG map containing project
libraries and optional application REPL configuration.

```clojure
{:libraries [{:name "csv" :version "0.0.1"}
             {:name "burp" :version "0.0.2"}]
 :executable-name "frs"
 :repl {:port 12345}}
```

`flag-lang compile`, `build`, and `test` accept a `.muse` path the same way they
accept a directory. A FLAG file or directory next to a `.muse` file also
triggers a fetch.

## Project REPL

`:repl {:port N}` enables an in-process TCP REPL in the normal application
built by `flag-lang build`. The application's usual top-level forms still run.
The REPL shares public project values and listens on the requested port until
the process exits. The port must be between 1 and 65535. Omitting `:repl` or
using `:repl {}` disables the listener.

## Default executable name

When `flag-lang build` runs in a MUSE project without `-o`, it names the
binary from the `.muse` filename (for example `frs.muse` -> `frs`).

Set `:executable-name` to override that default:

```clojure
{:libraries [{:name "csv" :version "0.0.1"}]
 :executable-name "tower-results"}
```

Running `flag-lang repl` in a MUSE project instead builds a stdio-only
`<project-name>-repl` executable in the directory containing the `.muse` file.
For `app.muse`, that executable is `app-repl`. This executable does not start
a TCP listener. The REPL binds imported `:exports` plus all `def`/`defn`s in
the entry module.

## Libraries

Each `:libraries` entry is either:

- a string (`"csv"`, `https://…`, `git@…`, local path) for latest/default branch
- a map with version pinning:

  ```clojure
  {:name "burp" :version "0.0.2"}
  {:name "async" :version "0.0.1"}
  {:name "csv" :version "0.0.1" :git "https://github.com/davidhanley/CSV.git"}
  ```

`:version` must be `Major.Minor.Tweak` and corresponds to a git branch name
that MUSE checks out (`0.0.2`, `0.0.1`, etc.).

MUSE clones into `$MUSE_CACHE` (default `~/.flag`) and copies the
library’s `.lib` file into `<project>/libraries/` so `:imports ["csv.lib"]`
resolves without shipping the library inside flag-lang.

A library repo should contain `libraries/<name>.lib` (or `<name>.lib` at the
root).

## Example

```text
examples/FRS/frs.muse     {:libraries [{:name "csv" :version "0.0.1"}
                                       {:name "burp" :version "0.0.2"}]}
examples/FRS/frs.flag     {:imports ["csv.lib" "burp.lib"]}
```

```bash
go run ./cmd/flag-lang test examples/FRS
go run ./cmd/flag-lang test examples/FRS/frs.muse
```

`burp.lib` and `csv.lib` are both fetched through MUSE.
