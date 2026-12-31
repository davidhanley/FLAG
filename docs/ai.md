# FLAG — coding-model card

FLAG = Clojure-like Lisp → Go. Write Clojure **except** below. Source of truth: `flag-lang.md`. This card is session-injectable.

## Never emit

`` ` `` `~` `~@` `x#` `@` `#(re)` `#:ns{:k 1}` `::kw` `while` `mapv` `filterv` `lazy-seq` `lazy-cat` `re-find` `re-seq` `defonce` `compare-and-set!` `pr` `prn` `*out*` `var` `#'` `ns`/`:require`/`:refer-clojure` Java classes `instance?` `new` protocols multimethods `proxy` `reify` `deftype` `potentials` `for` `:let`/`:when` Clojure-style (FLAG `for` is eager array comprehension). Do not pass macros (`and` `or` `when` `cond` `not=`) to `map`/`apply`. No `@deref`. `(deref a)` after importing atoms.

## Intentional ≠ Clojure

- `[1 2 3]` **array** (slice). Persistent vector is `| 1 2 3 |` / `(vector/vector 1 2 3)`. `vector?` only `| |`. Persistent array `conj` / grow-`assoc` panic; grow with `conj!`/`assoc!`/`into` or `| |`. `[]` for small literals. `vec` → array.
- Modules: **first form** `{:namespace "foo" :exports [a b] :imports ["bar.flag" ["async.lib" :as "async" :refer [go]]]}`. Private default. Bare import → `ns/name`. `(ns x)` display-only, no require.
- Concurrency **not core**: `{:imports [["async.lib" :refer [go future atom deref reset! compare-and-set! swap! make-channel channel-send channel-receive]]]}`. `future` → 0-arg fn `(f)` (or chan if `[:piped? true …]`). Atoms: no watches, no `@`. No `core.async`.
- `for` → eager **array**. `doseq` eager (`DoAll`). `dotimes` eager `0..n-1` → `nil`. No `while`; use `loop`/`recur`.
- `peek`/`pop`: list **front**; array/vector **end**. Empty `pop` panics; empty `peek` → `nil`.
- `%` = `mod` (sign of divisor). `format` = Go `fmt.Sprintf`. `type-of` not `type`. `contains?` not `contains`.
- `line-seq` / `file-to-strings` → **strings**.
- Transients: array, list, vector, map, set, **string** (Clojure has no list/string transients). `conj!` list prepends; string append-only.
- `rest`/`drop` of vector stay vector views (Clojure: seq).
- `:strs` destructure uses symbol bindings and looks up **string** keys (Clojure-style): `{:strs [k]}` binds `k` from `"k"`.
- `and`/`or`/`not=` macros (`not=` **2 args only**). `inc`/`dec` **fns** (ok in `map`/`swap!`).
- Host ns (no import): `str/` `io/` `vector/` `json/` `math/` `regex/` `date/` `dateTime/` `t/` `duration/` `character/` `long/`. Libs `burp.lib` `csv.lib` need `:imports`.
- BURP: `burp/html` and `burp/html5` support writer-first streaming arity `(burp/html w ...)` in addition to string-return arity.
- `print` no newline, returns `nil`; no `pr`. Nested strings may Go-quote.
- Errors: `throw`/`ex-info`; `try`/`catch`/`finally`. Catch: `ExceptionInfo` | `Exception`|`Throwable`|`:default`. No Java. Uncaught: FLAG file/fn/line only.
- Recur: tail of `loop`/`fn`/`defn`/`#()` including nested `if`/`let`/`do` last; **not** across `try`; not in call args.
- `defer` = Go defer (eval thunk now, run on return). `update!` only `^{:volatile true}` let locals.
- `range` Clojure: `(range n)` = `0..n-1`. `(range)` infinite from 0. Empty vacant interval → `[]`.
- Files: `.flag` `.lib` `.flaglib` (`.clj`/`.cljc` ok). Entry `main.flag` or `(defn main [args?])`. Top-level exprs run in `main` (entry module only if imports). CLI args iff `main` has params/`&`.
- Keywords interned. Ratios `5/6`. Triple-quoted `"""…"""`. Chars `\a` `\newline` `\space` `\tab`.
- `_` / `_foo` unused-ok. `comment` parser-drops.

## Macros (not Clojure)

FLAG macros are **templates**, not eval-to-form. Do **not** write `` `(if ~x …) ``. Params substitute; `& rest` splices. Use `macro-case` for arities/patterns.

```
(defmacro when [test & body] (if test (do body)))
(defmacro or [& exprs]
  (macro-case (do exprs)
    ([] nil)
    ([x] x)
    ([x y] (let [or-tmp x] (if or-tmp or-tmp y)))
    ([x y & rest] (let [or-tmp x] (if or-tmp or-tmp (or y rest))))))
```

`macro-case` clauses: `([pat] body)` (vectors ok). Nested macro calls in template re-expand. `defmacro` multi-arity same as `defn`.
Known direct `defn` calls warn for bad arity and unknown literal kwargs;
`apply` and dynamic callees are not statically checked.

## Forms you may use

Top: `def` `defn` `defmacro` `declare` `defrecord` `deftest` `do` exprs. `def`/`defn`/`defmacro` optional docstring after name.

Special: `if` `do` `let` `loop` `recur` `fn` `#(% %1 %2)` `for` `doseq` `doto` `throw` `try`/`catch`/`finally` `defer` `update!` `quote`. `(fn "doc" [args] body)` optional docstring. `(doc x)` `(source x)` `(doc-info x)` look up side tables (no call-path cost); non-local symbols are not evaluated (`(doc if)`).

Prologue macros: `when` `when-not` `when-let` `if-let` `if-not` `if-some` `when-some` `cond` `case` `condp` `->` `->>` `some->` `some->>` `cond->` `cond->>` `as->` `dotimes` `with-open` `with-channel` `not=` `not`? `not` is fn. `or` `and`.

`defrecord Name [fields]` → `->Name` `map->Name`. Generated structs implement `RecordAccess` with a field-name `switch` (no reflection on FLAG records). `(assoc rec :extra v)` / `(dissoc rec :basis)` promote to maps like Clojure. Print is `{Name:"dave", Age:3}` (no Go type/`flag:` tags); `(doc rec)` is the declaration. `^int`/`^string`/… on let, fn args, loop/recur, `update!`, and record fields/assoc are runtime checks (`docs/types.md`); mismatch panics.

Destructure `let`/`fn`/`defn`: seq `[a b & r :as all]`; map `{:keys [a] :syms [x] :strs [k] :or {a 1} :as m}` + nested. Rest kwargs: `[a & {:keys [target] :or {target :array}}]` → Go `args[n:]` k/v pairs, no map. `recur` positionals only; kwargs persist. Core `map` colls then `& :target` (`:array` `:vector` `:list` `:channel` `:lazy-list`) and optional `:buffer-size`.

## Call / seq / coll (ok)

Nums: `+ - * / % quot rem mod max min inc dec compare == = < > <= >= rand rand-int rand-nth shuffle double numerator denominator bit-* math/{abs,sqrt,pow,exp,log,log10,sin,cos,tan,floor,ceil,round,IEEE-remainder}` `zero? pos? neg? even? odd? number? int? float?`.

Seq: `first rest next last reverse cons peek pop nth slow-nth take drop take-while drop-while split-at split-with cycle reductions frequencies butlast take-last drop-last take-nth map filter reduce reduced reduced? ensure-reduced unreduced apply concat some keep mapcat map-indexed keep-indexed reduce-kv distinct flatten interpose interleave partition partition-all partition-by iterate repeatedly remove every? not-any? sort sort-by pmap doall dorun range repeat seq seq? empty? not-empty not-empty? empty count ffirst nfirst nnext fnnext second…tenth val`. Builders `map`/`filter`/`take`/`take-while`/`remove`/`keep`/`map-indexed`/`keep-indexed`/`distinct`/`flatten`/`interpose`/`interleave`/`mapcat`/`concat`/`partition*`/`pmap` take `& :target` (`:array :vector :list :lazy-list :channel`) and optional `:buffer-size` (channel) / `pmap :workers`.

Coll: `list array hash-map set vec conj into get assoc dissoc update get-in assoc-in dissoc-in update-in keys vals find contains? merge merge-with zipmap group-by select-keys max-key transient persistent! conj! assoc! pop! dissoc! disj!`. Sets: `union intersection difference subset? superset? disjoint? rename-keys map-invert select project rename`.

Preds: `nil? some? true? false? boolean string? symbol? keyword? map? vector? set? sequential? coll?`.

Dates (docs/datetime.md): `date/of dateTime/of dateTime/parse t/plus t/minus t/between t/in-zone duration/of date? datetime? duration?`.
Fn: `identity constantly partial memoize juxt comp complement fnil every-pred some-fn`.

Str: `str subs name symbol keyword format print println` + `str/{trim,triml,trimr,trim-newline,replace,replace-first,escape,split,split-lines,join,blank?,includes?,index-of,last-index-of,starts-with?,ends-with?,upper-case,lower-case,capitalize,reverse}`. Regex: `re-pattern re-matches re-find re-seq` (`regex/compile`; RE2 semantics, not Java lookbehind/backrefs).

IO: `open-file close-file close-channel close file-to-strings line-seq io/{reader,writer,readline,scan-directory}` `(.write f s)`.

JSON: `to-json from-json json/read json/read-str`.

Other: `type-of hash ex-info ex-message ex-data ex-cause ex-stacktrace stacktrace-to-strings print-stack-trace stacktrace-frames doc source doc-info apropos`.

`map` lazy iff **all** inputs lazy. Else eager array. `(map f xs & :target :vector)` / `:array` / `:list` / `:lazy-list` / `:channel` (`:buffer-size n`).

## Tests (Smoke)

Files `*_test.flag`. Forms: `(deftest name …)` `(testing "lbl" …)` `(is expr)` `(is expr "msg")` `(expect-exception body…)`. Modular tests: **no** own `:imports`; appended to entry (see privates). Run: `go run ./cmd/flag-lang test path`. Repo: `./test`. New public fn → tests + `docs/` note.

## Program shape

```
{:namespace "app" :exports [main] :imports [["async.lib" :refer [atom deref compare-and-set! swap!]]]}
(defn main [] (println "hi"))
```

Single-file ok without header. `(defn main [args] …)` gets CLI. Build: `go run ./cmd/flag-lang build dir -o bin`. REPL: `go run ./cmd/flag-lang repl`.

Local mutate: `(let [^{:volatile true} n 0] (update! n (inc n)) n)`. Else persistent.

Grow coll: `(persistent! (conj! (transient acc) x))` or `into`.

## In-repo impl (if editing FLAG itself)

Add user fns in `internal/compiler/prologue.flag` (export it) unless hot path → `runtime/` builtin + `builtins.go`. After `lower.lib`: `go run ./internal/compiler/lowergen`. Runtime exports: `go generate ./internal/repl`. Do not hand-edit `*_gen.go`. Review: `scripts/git-ours diff`. Do not commit binaries / `.flag-build` / `.flag-test-*`.
