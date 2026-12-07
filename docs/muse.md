# MUSE

Part of **[The FLAG Book](flag-book.md)**.

MUSE is FLAG’s build file. A `.muse` file is a FLAG map containing project
libraries and optional application REPL configuration.

```clojure
{:libraries ["csv"]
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

Running `flag-lang repl` in a MUSE project instead builds a stdio-only
`<project-name>-repl` executable in the directory containing the `.muse` file.
For `app.muse`, that executable is `app-repl`. This executable does not start
a TCP listener. The REPL binds imported `:exports` plus all `def`/`defn`s in
the entry module.

## Libraries

Each `:libraries` entry is:

- a short name (`csv`) — resolved to `$MUSE_LIB_CSV`, then a sibling
  checkout, then [github.com/davidhanley/CSV](https://github.com/davidhanley/CSV)
- a git URL (`https://…`, `git@…`, `file://…`)
- a local git repository path

MUSE clones into `$MUSE_CACHE` (default `~/.cache/flag-muse`) and copies the
library’s `.lib` file into `<project>/libraries/` so `:imports ["csv.lib"]`
resolves without shipping the library inside flag-lang.

A library repo should contain `libraries/<name>.lib` (or `<name>.lib` at the
root).

## Example

```text
examples/FRS/frs.muse     {:libraries ["csv"]}
examples/FRS/frs.flag     {:imports ["csv.lib" "burp.lib"]}
```

```bash
go run ./cmd/flag-lang test examples/FRS
go run ./cmd/flag-lang test examples/FRS/frs.muse
```

`burp.lib` is still an in-tree language library. CSV is not.
