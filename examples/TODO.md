# FLAG TODO

Clojure-shaped leftovers plus a marketplace backlog: things that would make
FLAG a Lisp people actually ship — not a JVM guest, and not a Clojure clone.

Intentional deltas live in **Intentionally different**. Do not “fix” those to
Clojure.

---

## Done

### Maps / nested updates

- [x] Builtinize `merge`.
- [x] `assoc-in`, `dissoc-in`, `update-in`.
- [x] `merge-with`.
- [x] `assoc` on vectors (`(assoc | a b | 1 x)`).
- [x] `vals`, `find`.
- [x] `dissoc` nil / no-op edge cases.

### Sequences + collections

- [x] `nth` (including `not-found`).
- [x] `peek` / `pop` (list front; array/vector end).
- [x] `interpose`, `interleave`.
- [x] `partition`, `partition-all`, `partition-by`.
- [x] `distinct`, `flatten`.
- [x] `map-indexed`, `keep-indexed`, `reduce-kv`.
- [x] `sort` (plain comparator; `sort-by` already existed).
- [x] `take-while`, `drop-while`, `take-last`, `drop-last`, `take-nth`.
- [x] `split-at`, `split-with`.
- [x] `cycle`, `reductions`, `frequencies`, `butlast`.
- [x] `ffirst`, `nfirst`, `nnext`, `fnnext`.
- [x] `reduced` / `ensure-reduced` / `reduced?` / `unreduced`.
- [x] Vector `mapv` / `filterv` **as names** — declined. Use
      `(map f xs & :target :vector)` (and the same `:target` on `filter` and
      other builders). Fewer functions, keyword customization.

### Predicates + empty

- [x] `true?`, `false?`.
- [x] `zero?`, `pos?`, `neg?`, `number?`, `int?`, `float?`.
- [x] `string?`, `keyword?`, `symbol?`, `map?`, `vector?`, `set?`,
      `sequential?`, `coll?`.
- [x] `even?`, `odd?`.
- [x] `empty` (same-type empty collection).

### Functional combinators

- [x] `complement`, `fnil`, `every-pred`, `some-fn`.
- [x] `iterate`, `repeatedly`.
- [x] `comp` as a real function (not a unary-only macro).

### Sets

- [x] `union`, `intersection`, `difference`, `subset?`, `superset?`,
      `rename-keys` (plus `disjoint?`, `map-invert`, `select`, `project`,
      `rename` as implemented).

### State / async / control

- [x] Atoms: `atom`, `deref`, `reset!`, `compare-and-set!`, `swap!`.
- [x] `channel-some?` / `channel-every?` close the input on short-circuit.
- [x] `if-let`, `if-not`, `if-some`, `when-some`.
- [x] `cond->>`, `as->`, `condp`, `dotimes`.
- [x] `comment` (parser-drops).
- [x] `declare` (forward-declare; `.flagi` uses it for exports).
- [x] `try` / `catch` / `finally`.
- [x] `ex-message`, `ex-data` (and `ex-cause`, stack-trace helpers).

### Math

- [x] `quot`, `rem`, `mod` (`%` is `mod`).
- [x] `compare`, numeric `==`.
- [x] `rand`, `rand-nth`, `shuffle`.
- [x] `numerator` / `denominator`.
- [x] `bit-and`, `bit-or`, `bit-xor`, `bit-not`, `bit-shift-left`,
      `bit-shift-right`, `unsigned-bit-shift-right`, `bit-test`, `bit-set`,
      `bit-clear`, `bit-flip`.
- [x] `math/sqrt`, `pow`, `exp`, `log`, `log10`, `sin`/`cos`/`tan`, `floor`,
      `ceil`, `round`, `IEEE-remainder` (and `math/abs`).
- [x] `inc` / `dec` first-class functions (not macros).

### Strings

- [x] `subs`.
- [x] `str/lower-case`, `str/triml`, `str/trimr`, `str/trim-newline`.
- [x] `str/includes?`, `str/index-of`, `str/last-index-of`.
- [x] `str/replace-first`, `str/split-lines`, `str/reverse`.

### Bugs that looked like Clojure-incompatibilities

- [x] `(range n)` is `0 .. n-1` (Clojure), not infinite from `n`.
- [x] `recur` in tail of nested `if` / `let` / `do` (not across `try`).
- [x] `doseq` is eager.
- [x] `line-seq` / `file-to-strings` yield strings, not symbols.
- [x] Quoted lists are proper seqs.
- [x] `print` (no newline, returns `nil`).
- [x] Persistent array `conj` copies; grow in place with transients.
- [x] Map / set transients (`assoc!` / `dissoc!` / `conj!` / `disj!`).
- [x] Prelude functions compile to Go (not a slow interpreted prologue).
- [x] `flag-lang.md` builtin lists brought in line with the real surface.

---

## Open

Clojure-shaped gaps that still bite day-to-day, plus docs/tests follow-through.

### Reader / macros / metadata

FLAG macros are **templates**, not eval-to-form. Syntax-quote is therefore not
a free port — it fights the macro model (see **Intentionally different**).

- [ ] Decide and document: keep template macros forever, or add `` ` `` / `~` /
      `~@` / `x#` as a second macro style. Default: **do not add** unless we
      have a concrete failure of templates.
- [ ] Namespaced map literals (`#:user{:id 1}`) if they earn their keep.
- [ ] Metadata round-trip (`with-meta`, `meta`, `vary-meta`) **or** a FLAG
      alternative (docstrings + maps + records) so we do not grow a parallel
      object system. Clojure uses meta for `:private`, types, REPL, `^:dynamic`.
- [ ] `@` deref reader (`@a` → `(deref a)`). Easy, high Clojure-muscle-memory.
- [ ] `defonce`.
- [ ] Tagged literals / data readers (`#foo`, `#inst`, `#uuid`) as an
      extensible EDN-like layer.

### Regex / strings still thin

- [x] `re-find`, `re-seq`, match groups (beyond `re-matches` / `regex/compile`).
- [x] `re-pattern` completeness vs Java-flavored Clojure regex surprises.
- [ ] `slurp` / `spit` (or document `io/` equivalents as the FLAG names).
- [ ] `pr` / `prn` / readable FLAG-data print (distinct from `print`/`str`).
- [ ] Pretty printer (`pprint`, bounded print-length analog — without
      Clojure dynamic vars if we can avoid them).

### State

- [x] `compare-and-set!` on atoms.
- [ ] Document `update!` (`^{:volatile true}` locals) vs atoms vs channels:
      when to use which; no STM, no agents, no watches unless we reverse that.
- [ ] Decide: dynamic vars / `binding` / `*out*`. Clojure programs lean on
      these; Go programs do not. A FLAG answer (explicit ports, kwargs, or a
      small binding story) is required before people port code.

### Records / types

- [x] Fast keyword lookup on records (`RecordAccess` switch, no per-get reflection).
- [x] Typed `defrecord` constructors reject wrong field types on both
      `->Rec` and `map->Rec`.
- [x] records print as nice structs, and use doc to show their defrecord
- [x] Record `assoc` extra keys / `dissoc` of a basis field promote to maps (Clojure).
- [ ] Record equality / hash contracts vs maps.

### Sequences still missing or underspecified

- [ ] Document lazy lists vs Clojure `lazy-seq` / `lazy-cat` (substitute, not
      clone) — or add the names as thin wrappers.
- [x] Sorted maps / sorted sets (Clojure has them; FLAG HAMT is unsorted).
- [x] Insertion-ordered ma{"date": "2026-3-31", "race-name": "FFA Milwaukee 2026", "category": "Power Hour", "race-points": 50}
  ps (Python/JS expectation; Clojure `array-map` only
      until it promotes).
- [x] `walk` / `prewalk` / `postwalk`, zippers, `tree-seq`.
- [ ] `clojure.data/diff`-style structural diff.
- [ ] Transducers or compiler-fused `map`/`filter`/`reduce` pipelines (FLAG
      `:target` is the UX seed; fusion is the performance prize).

### Destructure bugs

- [x] `:strs` looks up string keys via symbol bindings (`{:strs [k]}`).
      (`:syms` already exists). This is a footgun, not a feature.

### BURP

Hiccup-as-data is **done** (`burp.lib`: `html`, `html5`, `escape`, `raw`). Do not
add a second HTML library. Remaining polish:

- [x] `docs/burp.md` (surface, escaping, `raw`, void tags, FRS-style examples).
- [x] `{:style {:color "red"}}` attr maps render as CSS (`color: red`), not
      `fmt.Sprint` of a map.
- [x] Merge `#id.class` from the tag token with `:id` / `:class` in the attr
      map (one `id`, one `class`, classes concatenated).
- [x] HTML boolean attrs: `{:disabled true}` → `disabled`, not
      `disabled="true"`; false/nil omits the attr.
- [x] Optional writer arity: `(html w & nodes)` / `(html5 w & nodes)` stream
      to an `io.Writer` instead of building one string.

### Docs / tests process

- [ ] Language tests for every new core fn/macro, including edge cases.
- [ ] Clojure parity matrix page: implemented / partial / planned /
      intentionally different.
- [ ] Keep `flag-lang.md` + `docs/ai.md` + this file in sync when the surface
      changes.

---

## Intentionally different (do not “fix” to Clojure)

- `future` returns a callable 0-arg function (or a channel when `:piped? true`),
  not a `deref`-able IDeref.
- Atoms have no watches.
- Concurrency lives in `async.lib`, not `clojure.core` / `core.async`.
- `[1 2 3]` is an **array**; FLAG vectors are `| 1 2 3 |`.
- Modules use a header map (`:namespace` / `:exports` / `:imports`), not
  `(ns … :require …)`. Private by default.
- Macros are templates (`macro-case`), not syntax-quote evaluation.
- Prefer fewer functions with keyword customizations (`map` + `:target`) over
  extra names (`mapv`, `filterv`).
- `for` is an eager array comprehension, not a lazy seq comprehension.
- No `while`. Use `loop` / `for` / `doseq`.
- `%` is `mod`. `format` is Go `fmt.Sprintf`.
- `defer` is Go defer. `update!` is for volatile locals only.
- Transients exist for arrays, lists, vectors, maps, sets, **and strings**.
- `rest` / `drop` of a vector stay vector views.
- Host namespaces (`str/`, `io/`, `math/`, …) are compile-time Go adapters.
- No Java, no `proxy`/`reify`/`deftype`, no multimethods unless FLAG designs
  its own.
- Reader: no `` ` `` / `~` / `@` / `#:ns{}` / `::kw` until we explicitly add them.

---

## Beat Clojure

Clojure won because it was a **practical Lisp on the JVM** with immutable
data, a great REPL, and Rich Hickey’s story. It stayed niche because of
**startup time, RAM, Docker images, numeric boxing, two languages (clj/cljs),
error messages, and ops**. Babashka patched scripts; it did not patch
services.

FLAG’s bet: **Clojure’s data model and REPL, Go’s deployment and
concurrency, one language, one binary.** More successful than Clojure means
winning **ship, start, memory, hiring, and AI generation** — not cloning
`clojure.core`.

Positioning line: *a practical Lisp that compiles to Go. Millisecond start,
~10MB binaries, no VM, goroutines, and a REPL.*

### 0. Strategy (do these or the rest does not matter)

- [ ] **1.0 manifesto**: what is frozen, what may break, editions if needed
      (Rust-style) so companies can bet.
- [ ] **One-minute install** on macOS, Linux, Windows (`brew`, binaries,
      `go install`).
- [ ] **Hello-to-Docker in 10 minutes**: scratch/distroless image, no JRE.
- [ ] **Public benchmarks vs Clojure / Babashka / Go / Python**: startup RSS,
      binary size, JSON, HTTP, seq/map, numeric loops. lispbench is the seed.
- [ ] **Stability + hash/eq/print contracts** written down (Clojure’s superpower
      was “data is data”).
- [ ] **Compiled REPL ≡ compiled programs** (already a FLAG investment; never
      regress — Babashka/SCI split is a Clojure wound).
- [ ] **Don’t port the JVM.** No agents, STM, `proxy`, Java reflection APIs.
      Spend that budget on Go interop, tooling, and libraries people ship.
- [ ] **Don’t port the browser.** Skip a ClojureScript clone. Web = server HTML
      / HTMX / JSON APIs / WASM later. TypeScript already won the SPA.
- [ ] **Wedge, don’t boil the ocean.** Order: CLI + scripts → HTTP APIs →
      embed-in-Go → data jobs → WASM.

### 1. Language: better than Clojure, not a subset

- [ ] **Arity and kwargs checked at compile time** everywhere (unknown keys
      fail loudly; `apply` documented).
- [ ] **Optional gradual types** that *unbox* (the TypeScript lesson). Records
      already have fields; extend to fn args/returns. Compile-time, erase at
      runtime unless they change representation.
- [ ] **Type hints that lower to native Go**: `^long`/`^double`-style hints
      should compile to unboxed loops/calls in generated Go, not boxed `Value`
      paths.
- [ ] **Numeric fast path**: unboxed `int64`/`float64` loops; ratios/bigints
      only when written. Clojure boxed everything and paid for it forever.
- [ ] **Primitive arrays** (`int64`/`byte`/`float64`) without `Value` boxing,
      with a safe FLAG API.
- [ ] **Exhaustive `case` on keywords** / closed unions (compiler warning).
- [ ] **Pattern matching** beyond destructure (`core.match` quality, FLAG
      syntax).
- [ ] **No truthiness landmines** documented in one page (only `nil`/`false`
      falsey — same as Clojure, but *teach it*).
- [ ] **Errors**: keep `ex-info` maps; add a `result`/`ok` convention for FFI
      boundaries so Go programmers don’t hate us. Stack traces already use
      `//line` — make them the best in any Lisp.
- [ ] **Go-style error interop**: ergonomic mapping for `(T, error)` returns
      (destructure or throw policy) so stdlib/client wrappers feel native.
- [ ] **Cancellation**: `context` as a first-class value (Go’s actual
      concurrency model), timeouts as kwargs on HTTP/IO/select.
- [ ] **Time**: instants, durations, zones via Go `time` — not `java.util.Date`
      ghosts. ISO-8601 literals.
- [ ] **UUID / URL / path** as typed values, not strings with folklore.
- [ ] **Money / units** using ratios (FLAG already has them; Clojure rarely
      made this easy).
- [ ] **EDN-equivalent FLAG data** as the interchange format (read/write
      round-trip, tagged literals).
- [x] **Hiccup-like HTML** — this is **BURP** (`burp/html`, `html5`, `escape`,
      `raw`). Tags as data (`[:div#id.class {:href url} children…]`), used in
      FRS. String output is the API; streaming `io.Writer` is optional polish,
      not a second library.
- [ ] **Table tests** as a language/library feature (Go’s best testing habit +
      Clojure `is`).
- [ ] **Docstrings everywhere**, `doc` / `source` / `apropos` in the REPL.
- [x] **Private by default** stays. Public API = `:exports`. This is already
      better than Clojure.
- [ ] **Single module header** stays. Never grow `ns` soup (`:refer-clojure`,
      `:gen-class`, `:import` Java).
- [x] **Keyword-args-on-builders** stays (`:target`, `:workers`, `:buffer-size`).
      Resist `mapv`-style name explosion as the stdlib grows.
- [ ] **Transducers-or-fusion**: one composition story that compiles to a
      `for` loop. This is how FLAG *beats* Clojure on seqs, not copies it.
- [ ] **Protocols as Go interfaces** (or a thin FLAG layer over them) instead
      of Clojure protocol dispatch + Java classes.
- [ ] **Implement Go interfaces from FLAG values** (`io.Reader`,
      `http.Handler`, etc.) so FLAG code can plug into Go APIs directly.
- [ ] **Skip multimethods** until a real case (open taxonomies). Expression
      problem solutions should map to Go types.
- [ ] **Skip dynamic vars** unless REPL/`*out*` forces a tiny version.
- [ ] **Reader policy**: small, frozen reader. No user reader macros. Tagged
      literals yes, reader macros no (that’s how Clojure stayed readable).
- [ ] **Editions / `flag-lang` version in the module header** so we can evolve
      without silent breakage.

### 2. Compiler & runtime (ops is the product)

- [ ] **Compile time** competitive with `go build` for small projects; cache
      aggressively.
- [ ] **Startup budget**: script-mode CLI cold start in tens of milliseconds
      (track and publish), including `#!/usr/bin/env flag` paths.
- [ ] **Incremental compile** / per-module rebuild.
- [ ] **Cross-compile** `GOOS`/`GOARCH` from `flag build` (linux/amd64,
      linux/arm64, darwin, windows).
- [ ] **Binary size budget**: hello-world in the low single-digit MB class;
      `flag size` report.
- [ ] **Readable generated Go** (`flag compile --pretty`) so people trust the
      compiler and debug without magic.
- [ ] **Inlining** of small FLAG fns; already-direct calls must remain the
      default (no name lookup on hot paths).
- [ ] **Escape analysis / stack allocation** for ephemeral seq intermediates
      (stated README goal — make it real and measurable).
- [ ] **Specialize `reduce`/`map`/`filter`** on arrays and vectors (no seq
      boxing in the inner loop).
- [ ] **Record field get/set as Go struct fields** (see Open / records).
- [ ] **Dead-code elimination** of unused `:exports` / libraries.
- [ ] **WASM target** (`GOOS=js GOARCH=wasm` or WASI) for edge/CLI-in-browser
      playground.
- [ ] **`//line` completeness**: macros, inlined calls, generated helpers.
- [x] **pprof / trace / race detector** wrapped as `flag test -race`,
      `flag profile`.
- [ ] **Go fuzz** exposed as `flag fuzz`.
- [ ] `flag test -fuzz` parity with Go fuzz workflow (seed corpus, reproduce,
      minimize failing input).
- [ ] `flag test -bench` / `defbench` integration that emits Go-like benchmark
      output and supports `-benchmem`.
- [ ] **Deterministic builds** (for a given Go toolchain).
- [ ] **Compiler warnings** that feel like `clj-kondo` (unused, wrong arity,
      unknown kwarg, unreachable `recur`).
- [x] Compile-time wrong-arity and unknown-literal-kwarg warnings for known
      direct `defn` calls (dynamic/apply calls remain runtime-checked).
- [ ] **Never let Yaegi be the production semantics.** Vanilla REPL can stay
      for tiny snippets; projects compile.

### 3. Tooling (this is why TypeScript and Go won)

Clojure’s accidental killer app was **clj-kondo + Calva/CIDER**. FLAG needs
the same on day one of “serious.”

- [ ] `flag fmt` — one style, no config (gofmt lesson).
- [ ] `flag lint` — arity, unused, private leaks, Clojure-footgun imports.
- [ ] **LSP**: jump to def, hover docs, completions, diagnostics, rename.
- [ ] **Tree-sitter grammar** + GitHub Linguist so GitHub highlights `.flag`.
- [ ] VS Code / Cursor extension (Calva-level: REPL, inline eval, tests).
- [ ] JetBrains plugin (or excellent LSP there).
- [ ] Emacs / vim / helix / zed via LSP + paredit/parinfer story.
- [ ] **Debugger**: Delve on generated Go with FLAG names/lines.
- [ ] REPL: `*1` `*2` `*3` `*e`, history, autocomplete, color, `doc`.
- [ ] Editor eval of form / top-level / test-at-point (nREPL or a FLAG
      protocol — don’t blindly copy nREPL if TCP REPL is enough).
- [ ] `flag test --watch`, coverage HTML, fail-fast.
- [ ] `flag doc` site generator from docstrings + `docs/`.
- [ ] `flag new` scaffolding (bin, lib, http, muse).
- [ ] `flag add csv` / `flag outdated` / `flag tree` / `flag vendor`.
- [ ] GitHub Action `setup-flag`.
- [ ] Devcontainer / Codespaces.
- [ ] Pre-commit hook for `fmt` + tests.
- [ ] Playground website (go.dev/play analog) + “show me the Go.”
- [ ] Data inspector (Portal/Reveal/REBL analog) — `tap>` or REPL views.
- [ ] Notebook or Clerk-like reactive docs (later; playground first).
- [ ] Binary/size/explorer for generated packages.

### 4. Package system (MUSE → ecosystem)

Languages win when `add library` is boring.

- [ ] Lockfile + content hashes (Go `sumdb` lesson; supply chain).
- [ ] Semver for language + official libs.
- [ ] Registry website (even if backing store is git, like Go).
- [ ] `flag publish` path for `.flaglib` repos.
- [ ] Standard layout: `libraries/foo.lib`, tests, docs, license.
- [ ] MUSE short-names beyond `csv`; documented naming.
- [ ] Reproducible CI cache for MUSE.
- [ ] License scan / SBOM / `flag audit` later.
- [ ] Core team quality bar: a lib is not “official” without tests + docs.

### 5. Standard library people need to ship

Have: maps/seqs/vectors, JSON, HTTP start, CSV (MUSE), async, math, strings,
IO start, dates start, regex start, testing.

Must-have before “viable vs Clojure + Go”:

- [ ] **CLI**: args/flags/env/exit codes (Babashka.cli / cobra class). Hashbang
      `#!/usr/bin/env flag`. `flag run` / `flag eval`.
- [ ] **slurp/spit**, glob, walk, temp files, copy, chmod, subprocess
      (`os/exec`) with streaming.
- [ ] **HTTP**: Ring-like `(fn [req] resp)` maps, middleware, routing, static
      files, websockets, SSE, timeouts, TLS. http.lib is the seed.
- [ ] **SQL**: PostgreSQL + SQLite, parameterized queries, transactions,
      connection pools. (next.jdbc lesson, Go `database/sql` host.)
      Design is `docs/db.md`. SQLite slice is `db.lib`: `with-open-db`,
      lazy seq of maps, `:into`, `?` placeholders, `with-transaction`. Postgres next.
- [ ] **Migrations** story.
- [ ] **Redis**, **NATS** or **SQS**-class queue via Go clients.
- [ ] **gRPC / protobuf** (Go’s home turf).
- [ ] **Logging**: structured JSON logs, levels, no `*out*` required.
- [ ] **OpenTelemetry** traces/metrics.
- [ ] **Config**: file + env + flags, no dynamic global soup (aero-like data).
- [ ] **YAML / TOML**.
- [ ] **Compression**, hex/base64, SHA-256, HMAC, crypto-rand.
- [ ] **UUID**, URL, MIME, cookies.
- [ ] **Templates**: HTML (hiccup) + maybe Go `text/template` escape hatch.
- [ ] **Testing**: fixtures, property tests (`test.check` analog), snapshots,
      benchmarks (`defbench`), Go fuzz.
- [ ] **Time** completeness (parse/format/add/truncate/zones).
- [ ] **Regex** (`re-find` / `re-seq` / groups).
- [ ] **FS watch**, **cron/ticker**, **retry/backoff**, **rate limit**,
      **errgroup**, **singleflight**.
- [ ] **KV**: SQLite or Pebble/Badger wrapper for local-first apps.
- [ ] **Arrow/Parquet** later for data; don’t fight pandas on day one.

Explicitly *later / maybe never*: GUI, mobile, ML training, Excel, PDF, email
servers. Wrap Go if a user needs them; don’t pretend it’s core.

### 6. Interop & embedding (FLAG’s moat)

Clojure’s moat was Java. FLAG’s moat is **Go + C ABI + embeddable Lisp**.

- [ ] Import a Go package with **generated adapters**, not hand-written
      wrappers, for a blessed subset of types.
- [ ] Documented Value ↔ Go type mapping table (already started in ffi/go-libraries).
- [ ] Call FLAG from Go as a library (scripting inside a Go service — Lua’s
      market). This may matter more than “FLAG as the whole app.”
- [ ] `cgo` / C ABI escape hatch; Rust via C.
- [ ] Plugin `.so` / WASI plugins.
- [ ] Blessed wrappers: `net/http`, `database/sql`, `pgx`, `modernc/sqlite`,
      `gorilla` or std mux, `cobra` skip if FLAG CLI exists, `gonum`.
- [ ] Zero-copy bytes/strings where possible.
- [ ] Don’t require users to write Go to be productive; do make the FFI so
      good that wrapping a Go lib is a weekend.

### 7. Deploy & platforms (Clojure’s open wound)

- [ ] Cross-compiled releases on GitHub for every tag.
- [ ] Scratch Docker example on the README hero path.
- [ ] Lambda / Cloud Functions / Fly / systemd tutorials with **cold-start
      numbers**.
- [ ] k8s Job + Deployment examples.
- [ ] Nix flake / Homebrew tap / scoop / asdf.
- [ ] `flag` version manager or just static binaries (Go model).
- [ ] Windows as a first-class CI target, not a footnote.
- [ ] Raspberry Pi / arm64 cross-compile (IoT Lisp nobody asked for, but
      Clojure never could).
- [ ] Tiny image competition: publish MB and RSS vs uberjar vs Python.

### 8. Wedge products (languages win by shipping things)

Pick 2–3 and make them famous:

- [ ] **CLI tools** that start in 20ms (steal Babashka *and* Python).
- [ ] **JSON/HTTP microservices** that look like Ring and deploy like Go.
- [ ] **`flag` as jq-with-types**: one-liners over JSON/CSV/EDN.
- [ ] **FRS / CSV / ratios** — FLAG as the programmable-spreadsheet Lisp
      (already in-tree energy; finish the story).
- [ ] **Embed FLAG in Go** for rules engines, config, game logic, pricing.
- [ ] **LLM tool servers / MCP**: homoiconic tools, small binaries, fast start.
- [ ] **Buildware**: FLAG already self-hosts tokenizer/AST/macros — dogfood a
      compiler-writer’s Lisp (Racket’s market, with Go output).
- [ ] **ETL jobs** on cron/k8s: CSV/JSON/SQL, one binary.
- [ ] Advent of Code + 4clojure-style problem set solved in FLAG (teaching +
      SEO + AI training data).

#### Rewrite targets (Clojure apps people already run)

Skip anything that already ships a Graal or Babashka binary. Those users
already have the non-JVM story, and the code is full of Java interop. No JDBC
or Java interop yet, so database-backed apps are not easy ports.

Start here:

- [ ] **antq** (and depot / ancient). People run `clojure -M:outdated`; almost
      all of the wait is JVM startup. Parse `deps.edn` / `project.clj`, HTTP
      to Clojars or Maven, print a table. FLAG already has HTTP, JSON, and
      files. A static `flag-antq` is something Clojure users will run without
      writing FLAG.
- [ ] **Small Ring / Compojure JSON services.** Not one famous repo, but the
      common company app: a webhook or JSON API in a Temurin image of a few
      hundred MB, slow to start. `http.lib` plus `json/` covers it. Publish
      one before/after image size; that is the adoption demo.
- [ ] **Batch reports like FRS.** `lein run` over files, maps, and CSV, then
      write output. Internal tools, not GitHub stars, but the users feel it
      every night.

Named, but not the first port:

- [ ] **Riemann.** Ops people still run it, and a static binary on a
      monitoring box is a real pitch. The core is streams of maps. The edges
      are Netty, protobuf, and Java. Second wave.
- [ ] **Metabase.** Proof the pitch works: BI users, a large Docker image,
      slow start, and they do not care that it is Clojure. Not a starter.
      JDBC, viz, and Java.

Do not start here:

- [ ] clj-kondo, clojure-lsp, Babashka, and jet — already native.
- [ ] Logseq and Penpot’s UI — ClojureScript, not a JVM distribution problem.
- [ ] Formatters and linters that need a real Clojure reader. FLAG is not that.

### 9. AI-native (2026’s language war)

Clojure is awkward for LLMs (reader macros, macros-as-code, two hosts). FLAG
already has `docs/ai.md`. Lean in.

- [ ] Keep the **coding-model card** current; ship it as `flag ai-card`.
- [ ] **Canonical fmt** so generated code matches training/docs.
- [ ] Errors a model can fix: file, line, expected arity, example.
- [ ] `flag check` (compile + lint, no binary) as the AI inner loop.
- [ ] Tests-first generation: every public fn has `deftest` templates.
- [ ] Docs structured for RAG (`docs/` + docstrings).
- [ ] MCP server: eval, test, docs search.
- [ ] Prompt pack: “write FLAG, not Clojure, not Go.”
- [ ] Small, stable core so models don’t hallucinate `mapv` / `ns` / `@`.
- [ ] Generate **Go when FLAG cannot** via FFI, not by abandoning the
      language.
- [ ] Publish lots of **idiomatic public FLAG** (the missing Clojure corpus
      is why models suck at it).

### 10. Web strategy (deliberate)

- [ ] Server-rendered HTML via **BURP** (already) + layouts/HTMX/SSE around it.
      BURP polish lives under **Open → BURP**; do not add another Hiccup.
- [ ] JSON API kit (OpenAPI from FLAG fns / records).
- [ ] Cookies, sessions, JWT as libraries, not core.
- [ ] **No cljs.** WASM playground later.
- [ ] Reverse-proxy / static / TLS via Go stdlib, not a FLAG nginx.

### 11. Concurrency (steal Go, don’t steal core.async)

- [ ] Document the model in one page: goroutines, channels, atoms, `select`,
      `defer`, context. No STM.
- [x] `compare-and-set!`.
- [ ] Structured concurrency / errgroup / cancellation helpers in `async.lib`.
- [ ] `pmap` cancellation and error propagation.
- [ ] Timeouts on channel ops as kwargs.
- [ ] Add **blocking select** in `async.lib` (wait-until-ready semantics with
      timeout/default forms), distinct from today’s non-blocking poll-style
      `select`.
- [ ] Evaluate **lock-free atom internals** (`atomic.Pointer`/CAS loop) versus
      mutex-backed atoms; keep semantics identical.
- [ ] Concurrency wrappers for `sync.Map` / `sync.Pool` where they beat plain
      maps/allocations, with clear “when to use” docs.
- [ ] Benchmarks vs Clojure agents/core.async and vs raw Go.
- [ ] Explicitly **no** core.async go-macro state machines.

### 12. Correctness, spec, and “grown-up” programs

- [ ] Optional contracts/spec (Malli-shaped maps, compile-checked where
      possible).
- [ ] Generative testing.
- [ ] Schema → JSON Schema / OpenAPI.
- [ ] `nil` punning policy documented (Clojure loves it; Go hates it).
- [ ] Immutability story one-pager: persistent data + transients + volatile
      locals + Go mutability behind FFI.
- [ ] Component/lifecycle (Integrant-class) as a *library*: start/stop
      systems without global state.
- [ ] Feature flags / build tags only if Go’s are insufficient.

### 13. Education, brand, community (how Clojure actually spread)

- [ ] **The FLAG Book** as the manual (exists) — add a 10-minute tutorial and
      “Effective FLAG.”
- [ ] Comparison pages: vs Go, vs Clojure, vs Babashka, vs Python, vs Rust.
- [ ] Koans + exercism-style track.
- [ ] Cookbook of 50 problems (files, HTTP, SQL, CSV, concurrent fetch).
- [ ] Style guide that `flag fmt` implements.
- [ ] Public RFCs for language changes.
- [ ] Changelog, roadmap (this file, curated), “State of FLAG.”
- [ ] Discord or Zulip; GitHub Discussions.
- [ ] Talks: “Lisp you can Docker,” “Clojure without the JVM,” “Go without
      the ceremony.”
- [ ] Production postmortems once something real ships.
- [ ] Contributor ladder so the compiler is not a single-person artifact.
- [ ] Code of conduct, security policy, `SECURITY.md`.
- [ ] Awesome-FLAG, logo, `flag-lang.org` (or similar), playground.
- [ ] University/workshop materials later; examples first.

### 14. 1.0 bar (ship a language, not a hobby)

A credible 1.0 is more important than another `clojure.core` fn.

- [ ] Spec of reader, values, eq/hash, modules, macros, numeric tower.
- [ ] `fmt` + `test` + `build` + `repl` (compiled) + `run` on three OSes.
- [ ] HTTP + JSON + CLI + SQLite or Postgres + files + async.
- [ ] LSP-lite or at least `lint` + editor highlight.
- [ ] MUSE lockfile.
- [ ] Compatibility promise.
- [ ] No known collection eq/hash bugs; no REPL/compile splits.
- [ ] Book chapters match reality.
- [ ] Install in one minute; Docker in ten; first HTTP server in thirty.

### 15. Anti-goals (Clojure traps FLAG should not fall into)

- [ ] Host split (clj vs cljs vs bb vs sci).
- [ ] Three build tools (lein/boot/deps).
- [ ] Public-by-default namespaces.
- [ ] Reflection on the hot path.
- [ ] Dynamic var spaghetti.
- [ ] Incomplete numeric performance with a shrug.
- [ ] “It’s a hosted language” as an excuse for bad errors or slow start.
- [ ] Infinite stdlib aliases (`mapv`/`filterv`/`vec`/`into []` …).
- [ ] Breaking the REPL/compiler pact.
- [ ] Chasing academic Lisp (continuations, condition systems, user reader
      macros) before `flag fmt` and SQL exist.

---

## Suggested attack order

Not another Clojure-parity sweep. Sequence for *market*:

1. **Fix footguns still in Open** (`:strs`, record lookup, regex seqs,
   `compare-and-set!`, print/read of FLAG data).
2. **`flag fmt` + `flag run` + hashbang + CLI flags + slurp/spit/exec.**
3. **HTTP handler kit + JSON + timeouts** (ship a 10MB API).
4. **SQL (SQLite then Postgres).**
5. **LSP-lite / VS Code eval.**
6. **Benchmarks + Docker story on the homepage.**
7. **MUSE lockfile + second/third public library.**
8. **Types/unboxing and seq fusion** (performance narrative).
9. **Embed FLAG in Go** (second market).
10. **1.0 freeze.**
