# FLAG compiler libraries

Part of **[The FLAG Book](flag-book.md)**.

The self-hosted compiler lives in `libraries/compiler/`. `parse-file` is:

`tokenize-file` → `build-ast-from-tokens` → `expand-macros`.

`recur` lowering tracks `:tail?`, `:recur-target?`, and `:in-try` so nested
`if` / `let` / `do` tails are legal, `fn`/`defn` bodies wrap in `for` +
`continue`, and `try` / non-tail / wrong arity are compile errors. See
**[recur.md](recur.md)**.

The Go compiler embeds those libraries as `*_flag_gen.go`. Those files stay in
git so a fresh clone can build (lowergen bootstraps from the previous embed).
GitHub hides them in PRs (`.gitattributes` `linguist-generated`). Locally,
review hand-written changes with `scripts/git-ours diff` and codegen with
`scripts/git-generated diff --stat`. Prefer a recodegen-only commit/PR when
the embed changes, so feature history is not 15k-line temp renames.

Regenerate in order after lowering changes (flattening `if`/`let`, etc.):

```
go run flag-lang/internal/compiler/tokengen
go run flag-lang/internal/compiler/astgen
go run flag-lang/internal/compiler/expandmacrosgen
go run flag-lang/internal/compiler/lowergen
```

Generators strip `//line` from `*_flag_gen.go` (parse/format would otherwise
turn those comments into blank lines inside every `for {` trampoline). User
programs still get `//line` from `CompileProgram`. Generated `main` imports
`os` only for CLI args (`main` with parameters or `& rest`) or test `os.Exit`;
a zero-arg `(defn main [])` must not import `os` (Go rejects unused imports).

`CompileProgram` (inlined imports) is what the generators run; they do not use
package-mode emit. Interned constants are prefixed per file (`flag*`,
`astflag*`, `macflag*`, `lowflag*`) so the four packages can share one Go
package. Tokenizer keeps referenced helpers (`inc`, `stdlib__second` /
`stdlib__third`), the `SourceToken` / `TokenState` / `ParseToken` records, and
renames Go-predeclared prelude names (`close` → `prologue_close`) so they do
not shadow builtins. `tokengen` drops decls already emitted in the other
`*_flag_gen.go` files (same package), so `with-open` → `prologue__close` does
not collide with `lowergen`.

## `expand-macros`

`compiler/expand-macros.lib` exports `expand-macros`, which takes a channel of AST
maps and returns a channel of expanded ASTs.

A background `go` loop:

1. Receives the next form (`nil` closes the output channel).
2. If the form is `defmacro` (or expands to one), compiles it and stores it in
   the expander’s macro table. Definitions are not forwarded.
3. Otherwise expands the form with macros defined so far and sends the result.

The Go compiler embeds this library (`expand_macros_flag_gen.go`) and runs it
after parsing: prologue and imported `defmacro` forms are seeded, then module
forms are expanded. `defmacro` is not compiled to Go; it only feeds later
expansion.

Behavior:

- Single-arity `(defmacro name "doc?" [params] body)` and multi-arity
  `(defmacro name "doc?" ([params] body...) ...)`. Extra arity body forms are
  wrapped in `do`. `& rest` parameters splice into lists, vectors, and
  pipe-vectors (not maps, sets, or quoted lists).
- `macro-case` and `macro-defrecord` run during template substitution, so
  prologue macros such as `cond`, `and`, `or`, `->`, and `defrecord` expand
  the same way.
- Expansion walks lists, vectors, maps, sets, pipe-vectors, hash-fn bodies, and
  metadata. Quoted lists are left unchanged. Depth limit is 100.
- Substituted arguments are treated as literals so names like `rest` inside
  `(mapcat rest)` are not rewritten by `->>`.
- Throws become `{:kind :error :message ...}` on the output channel.

Canned fixture tests are `examples/compiler_tokenizer/macros/*.in` vs
`*.expected`, driven by `expand_macros_test.flag`. Helpers `slurp-text`,
`expand-fixture`, and `expected-fixture` live in
`examples/compiler_tokenizer/main.flag`.

## FLAG IR (`compiler/ir.lib`)

`libraries/compiler/ir.lib` is the FLAG form of `internal/compiler/ir.go`. Nodes
are maps with a `:kind` keyword. `render-ir` / `render-ir-stmt` /
`render-ir-stmts` must match `renderIRExpr` / `renderIRStmt` on the same trees.
`lower.lib` hosts a production copy of that printer (Go does not embed `ir.lib`).

Constructors (`ir-ident`, `ir-call`, `rt-call`, `iife`, …) build those maps.
Go can ingest them with `flagValueToIRExpr` / `flagValueToIRStmt`.

Expression kinds: `:ident`, `:string`, `:int`, `:selector`, `:call`, `:index`,
`:slice`, `:spread`, `:unary`, `:binary`, `:func-lit`, `:raw`. Statement kinds:
`:expr-stmt`, `:return`, `:defer`, `:go`, `:var`, `:assign`, `:define`, `:if`,
`:for`, `:block`, `:func-decl`, `:raw-stmt`. An IIFE is a `:call` of a `:func-lit` with no args.
`:binary` does not add parentheses (same as Go).

`:raw-stmt` is also used for Go `//line file:line:col` directives so panic
stacks show FLAG paths and lines. See **[errors.md](errors.md)**.

`compiler/lower.lib` exports `ast-node-to-ir`, `quoted-ast-to-ir`,
`call-to-ir`, `call-ast-to-ir`, `ctor-to-ir`, `runtime-call-to-ir`,
`fold-call-to-ir`, `eq-to-ir`, `nil-pred-to-ir`, `empty-pred-to-ir`,
`count-to-ir`, `str-to-ir`, `ex-info-to-ir`, `assoc-to-ir`, `conj-to-ir`,
`seq-to-ir`, `drop-to-ir`, `take-to-ir`, `cons-to-ir`, `get-to-ir`, `nth-to-ir`,
`not-empty-to-ir`, `type-of-to-ir`, `vec-to-ir`, `dissoc-to-ir`,
`contains-pred-to-ir`, `into-to-ir`, `concat-to-ir`, `ex-message-to-ir`,
`ex-data-to-ir`, `ex-cause-to-ir`, `println-to-ir`, `print-to-ir`, `compare-to-ir`,
`numeric-eq-to-ir`, `comparison-to-ir`, `symbol-ctor-to-ir`, `name-to-ir`,
`keyword-ctor-to-ir`, `format-to-ir`, `map-to-ir`, `sort-by-to-ir`,
`apply-to-ir`, `apply-fn-to-ir`, `pmap-to-ir`, `filter-to-ir`, `reduce-to-ir`, `doall-to-ir`,
`some-to-ir`, `set-to-ir`, `line-seq-to-ir`, `repeat-to-ir`, `rand-int-to-ir`,
`to-json-to-ir`, `from-json-to-ir`, `open-file-to-ir`, `file-to-strings-to-ir`,
`file-to-strings-path-to-ir`, `go-fn-to-ir`, `go-fn-args-to-ir`,
`symbol-to-ir`, `eval-ast-to-ir`, `if-to-ir`, `let-to-ir`,
`do-prelude-stmts`, `do-defer-to-ir`, `loop-to-ir`, `recur-to-ir`,
`defer-to-ir`, `throw-to-ir`, `future-to-ir`, `doto-to-ir`,
`update-bang-to-ir`, `catch-handler-to-ir`, `try-to-ir`, `doseq-to-ir`,
`doseq-body-to-ir`, `mapcat-binding-to-ir`, `fn-to-ir`, `ns-to-ir`,
`def-to-ir`, `defn-binding-to-ir`, `defn-to-ir`, `defn-multi-to-ir`,
`write-to-ir`, `ends-with-to-ir`, `testing-to-ir`, `is-to-ir`,
`expect-exception-to-ir`, `ast-form-source`, `hash-fn-placeholder-index`,
`map-destructure-key-ir`, `go-ident`, `bind-params-to-ir`,
`known-call-fun`, `builtin-fn-ident`, `builtin-call-fun`,
`compile-form-to-ir`, `compile-forms-to-ir`, `form-defer-result`,
`forms-have-defer?`, `list-head-name`, `catch-type-name`,
`parse-catch-clause`, `split-try-args`, `sanitize-keyword-ident`,
`intern-ir`, `intern-decls`, `intern-form-ir`,
`render-ir`, `render-ir-stmt`, `render-ir-stmts`, `render-function-def`,
`render-direct-param-types`, `render-direct-function-type`,
`render-direct-function-literal`, `render-variadic-function-literal`,
`render-multi-arity-variadic-literal`, `render-function-literal`,
`format-go-source`, `abs-path`, `cwd-path`, `path-join`, `path-dir`,
`path-ext`, `path-abs?`, `path-stat-kind`, `file-exists?`, `dir-exists?`,
`library-search-roots`, `resolve-import-path`, `module-import-paths`,
`load-program`, `prologue-path`, `implicit-prologue-spec`,
`with-implicit-prologue-import`, `program-prologue-path`,
`write-text-file`, `read-text-file`, `mkdir-all`, `go-mod-tidy`,
`file-first-line`, `find-flag-lang-root`,
`write-compiled-packages`, `write-program-packages`,
`go-package-name`, `validate-exports`, `add-go-import`,
`seed-imports`, `rename-defmacro`, `emit-flagi`, `compile-inline-modules`,
`compile-package-modules`, `emitted-var-expr`, `emitted-stmt-prelude`,
`emitted-stmt-code`, `emit-go-file`, `compile-program`,
`module-go-ident`, `exported-go-ident`, `def-go-ident`, `bind-module-name`,
`prelude-go-name?`, `can-rebind-module-name?`,
`type-hint-to-go-type`, `exported-record-field-name`,
`truncate-hint`, `const-form?`, `str-contains?`,
and `compile-module-body`.

`ast-node-to-ir` lowers FLAG AST literal maps (`:int`, `:string`, `:char`,
`:bigint`, `:ratio`, `:float`, `:keyword`, `:quoted-symbol`, and symbols
`true`/`false`/`nil`) to IR maps. `rt-nil` is FLAG `nil`: a `:selector` of
the package var `flagrt.NilValue` (not a `NilValue()` call). No-arg runtime
functions still use `literal-rt-call` (e.g. `Seq()`). The Go compiler calls this from `exprToGo`
(`flagLiteralToIR`) and still hoists keywords, chars, bigints, ratios, and
quoted symbols with `internIR`. FLAG `compile-form-to-ir` hoists the same
literals (plus quoted lists as `List`) when ctx has `:constants`. Int
literals intern as `flagLong_*` (`-1` → `flagLong__1`). Negative
ratios intern as `flagRatio__1_2`, not `flagRatio_-1_2`. String
literals stay `:string` (`exprKindString`); wrapping them as Values interns
`flagrt.NewString` as `flagStr_*` (`truncate-hint` 24 chars, same sanitizing as
keywords). Constant vectors/maps/sets intern as `Vec`/`Map`/`Set`/`PipeVec`.
Form errors without ` at ` get `form-at-suffix` (`str-contains?` / `annotate-form-error` match Go). `intern-string-part` only hoists literal `:string` IR (not `(str …)`). `#()` reader fns lower with Go's `"#()"` arity panic (not `"fn"`).

`quoted-ast-to-ir` lowers quoted collections: `:quoted-list` / `:list` →
`NewList`, `:vector` → `NewArray`, `:pipe-vector` → `NewVector`, `:map` →
`NewMap`, `:set` → `NewSet`. Nested symbols become `NewSymbol` (including
`true`/`false`/`nil`). Strings and chars become `NewString`. Go
`quotedLiteralToIR` calls this; quoted lists are interned as `List` and are
ordinary seqs at runtime. Odd-length maps error.

`call-to-ir` builds `flagrt.Call1` / `Call2` / `Call3` (or variadic `Call`
for other arities) from IR maps. That is only for unknown callees (locals,
maps, sets, `apply`). Fixed-arity `CallN` avoids a variadic slice; a bound
keyword `(sex race)` uses `KeywordGet` inside `Call1`. Keyword literals
`(:name m)` / `(:name m default)` lower through `keyword-invoke-to-ir` to
`flagrt.KeywordGet` / `KeywordGetDefault`.
`known-call-fun` picks a direct Go call when the head is a known function:
same-package FLAG defns use `goName_arity_N(...)` when that arity exists
(`goName_variadic(...)` only for `& rest` or an unmatched arity). Imported
FLAG defns use `pkg.Name_arity_N` the same way. `GoBind_*` hosts use `flagrt.GoBind_X.Fn(...)`, and referred module
go-exports (e.g. async `select`) or a `def` of a function Value use
`goIdent.Fn(...)`. A `flagrt.Value` is a struct, so `translate_name(x)`
is not valid Go; `.Fn` is the direct invoke (no `FunctionObject()` hop).
Before lowering a direct call whose `defn` signature is already registered in
this compilation unit, FLAG warns about wrong positional arity, an unknown
literal keyword argument, and uneven literal kwargs. Compilation continues.
Warnings carry file/line/column and are emitted to stderr by the CLI and REPL.
Calls through locals, `apply`, computed heads, forward references, and
unknown/imported signatures retain runtime dispatch and checks.
These are not stolen by a same-named builtin. `builtin-call-fun` /
`builtin-fn-ident` map FLAG builtins onto `flagrt.FnX` pointers
(`FnMax`, `FnGet`, …) unless the name is a local or `:module` binding.
Calls become `flagrt.FnCloseFile(x)`; `(apply max xs)` becomes
`flagrt.ApplyFn(flagrt.FnMax, xs)` instead of looking up
`BuiltinFunction("max")`. Locals keep `Call` so `(f x)` still works when
`f` is a map or higher-order value. `call-ast-to-ir` lowers a `:list` whose head is not a
special form when every subform is a literal, collection, or nested generic
call; unresolved symbols and special forms (`if`, `+`, `fn`, …) error so Go
can keep those paths.

`ctor-to-ir` builds `NewArray` / `NewMap` / `NewVector` / `NewSet` (and
`(list)` / `(array)` ctors). Go still lowers each element, wraps strings,
and interns constant collections; FLAG `compile-form-to-ir` now intern
constant collections the same way.

`runtime-call-to-ir` / `fold-call-to-ir` emit simple runtime ops. Go keeps
arity checks; FLAG emits `flagrt.First`, folded `flagrt.Add`, `BitAnd`, etc.

`eq-to-ir` is `(= a b c …)`: at least two arguments, string args wrapped
with `NewString`, adjacent values chained as `flagrt.Eq` joined with `&&`.
The result kind is `:bool` (a native Go bool). `NewBool` is applied only
when a `Value` is required (`coerce-form-value`, arguments, map/vector
entries). Production `compile-form-to-ir` uses this for `=`.
Self-calls use the same direct Go ident as production (`goName_arity_N` or
the variadic wrapper), not `flagrt.Call`.

`nil-pred-to-ir` / `empty-pred-to-ir` emit `flagrt.IsNil` / `IsEmpty` as
`:bool`. `count-to-ir` is `NewLong(int64(Count(x)))`. Each takes one
argument; string args become `NewString`. Production `compile-form-to-ir`
handles `nil?`, `empty?`, `count`, `throw` (existing `throw-to-ir` IIFE),
and `loop`/`recur` (symbol bindings, `:mutable-value` locals,
`:loop-binding-names` for arity). Nested `fn` clears loop names so `recur`
cannot escape.

`str-to-ir` is `(str …)`: `flagrt.Str` of the raw argument expressions (string
literals stay Go strings, not `NewString`). The result kind is `:string`.
`ex-info-to-ir` builds `NewMap` of `:message` (wrapped `NewString`), `:data`,
and optional `:cause`. Production `compile-form-to-ir` requires a string
message and coerces data/cause to Value. Keywords are inline `NewKeyword`
(Go still interns them when `constants` is set). `assoc-to-ir` /
`conj-to-ir` are `flagrt.Assoc` / `Conj`. `assoc` needs a collection plus
odd-length key/value pairs and rejects non-Value args (no string wrap).
`conj` needs a collection plus at least one item and wraps strings.

`seq-to-ir` is `flagrt.Seq` of one Value (strings wrapped). `drop-to-ir` /
`take-to-ir` / `cons-to-ir` are two-arg `Drop` / `Take` / `Cons` with no
string wrap. `get-to-ir` / `nth-to-ir` are `Get` / `Nth` with two or three
args and string wrapping. Compile-form mode `:seq-op` is the `seq` special
form; `:seq` still means “compile an argument list”.

`not-empty-to-ir` is strict-Value `NotEmpty`. `type-of-to-ir` / `vec-to-ir`
wrap strings like `seq`. `dissoc-to-ir` is `MapDissoc` (≥1 arg, no string
wrap). `contains-pred-to-ir` is `Contains` as `:bool` (exactly two Values).
`(list)` / `(array)` / `(hash-map)` use `ctor-to-ir` (`NewList` / `NewArray` /
`NewMap`) and wrap strings; `hash-map` needs even key/value pairs. `into-to-ir`
is two collection Values. `concat-to-ir` wraps strings. `ex-message-to-ir` /
`ex-data-to-ir` / `ex-cause-to-ir` wrap strings. `println-to-ir` is `str`
args (`Println`) with result kind `:value`. `print-to-ir` is the same for
`Print` (Clojure `print`: spaces, no newline, returns nil).

`compare-to-ir` is two-arg `Compare` (strings wrapped). `numeric-eq-to-ir` is
`NumericEq(...)` as `:bool` with no string wrap. `comparison-to-ir` chains
`Lt`/`Le`/`Gt`/`Ge` with `&&` as `:bool`. `if` / `is` tests a `:bool`
directly (`if flagrt.Eq(...)`) instead of `IsTruthy(NewBool(...))`.
Form `true` / `false` are also `:bool` (`true` / `false` Go bools). Quoted
`true` / `false` stay `NewBool` via `ast-node-to-ir`. Bool args to Value
ops (`=`, `nil?`, map entries, `str`, …) are boxed with `NewBool`. Two-arg
`if` and volatile `let` bindings also box a `:bool` so the result stays a
`Value` (`nil` else / mutable local). `symbol-ctor-to-ir` /
`name-to-ir` / `keyword-ctor-to-ir` take a string or Value (`Name` is
`:string`). `format-to-ir` is `NewString(Format(fmt, args…))` with a string
format. `map`/`sort-by`/`apply`/`pmap`/`filter`/`reduce`/`some` are Value-only
runtime calls. `doall`/`set`/`line-seq`/`rand-int` are unary strict Values.
`repeat` wraps strings. `to-json-to-ir` is unary strict with result `:string`;
`from-json-to-ir` takes a string. `open-file`/`go-fn`/`go-fn-args` pass strings
through or wrap Values with `Name`. `file-to-strings` uses `FileToStringsPath`
for strings and `FileToStrings` for Values.

`symbol-to-ir` takes the FLAG name, Go ident (from `toGoIdentifier`), and a
context map (`:locals`, `:globals`, `:functions`, `:module`, `:go-fns`,
`:self-function-name`, `:self-variadic-name`). It matches Go resolution:
locals, self `NewFunction(variadic)`, module/globals/functions as the
already-built `Value` var (`prologue.Identity`, not
`NewFunction(prologue.Identity)`), `flagrt.NewFunction(flagrt.FnX)` for
builtins, then Go bindings.
`eval-ast-to-ir` uses that context to
lower literals, evaluated collections, runtime ops, and generic calls.

`if-to-ir` emits a result variable plus a Go `if` that assigns each branch:
`var name T; if cond { name = then } else { name = else }`. Nested branch
statements go inside the corresponding arm; condition statements run first.
Production `ifExprToGo` uses this instead of a value IIFE, so nested `if`
forms no longer wrap each other in `func() T { ... }()`. Result-var
statements travel with the expression (`goExpr.stmts`) and are emitted
before the use site (including `=`, `is`, and `expect-exception`). `do`
flattens to prelude + last expression unless it contains `defer`, which
still wraps in an IIFE so the thunk runs when `do` returns.

`let-to-ir` emits a result variable plus a Go `{ }` block that holds
bindings, body prelude statements, and `name = body-expr`. Production
`letExprToGo` uses this instead of a value IIFE, so nested `let` (and
`and`/`or`, which expand to `let`) no longer wrap in `func() T { ... }()`.
The block scopes bindings so they can shadow parameters and outer lets
without renaming. `let` still wraps in an IIFE when the body contains
`defer` (Go `defer` is function-scoped; `with-open` relies on that).
`for` / `doseq` MapCat callbacks now run the rest expression's statements
inside the binding function, so a body like `(or cell "")` (a flattened
`let`) cannot mention `cell` before it is bound.

`do-prelude-stmts` turns compiled `do` forms into flatten prelude: earlier
forms become discarded statements, the last form's statements stay with the
result expression. Production `doExprToGo` uses this unless a form is
`defer`. `do-defer-to-ir` wraps the same forms in an IIFE so Go `defer`
runs when that thunk returns (`with-open`). Empty `(do)` is still
`flagrt.NilValue` in Go.

`loop-to-ir` emits a value IIFE: init statements, `var` bindings, then
`for { body-stmts; return body-expr }`. `recur` compiles to temps for every
argument, assigns the loop bindings, then `continue` (no `NewRecur` /
`UnwrapRecur` in compiled loops). Helper `recur-to-ir` still builds
`flagrt.NewRecur` for IR tests. FLAG requires `recur` inside `loop` with
matching arity. `(inc x)` / `(dec x)` lower to `flagrt.Inc` / `Dec`
(`addLong` ±1); `inc` as a function value still uses the prologue.

`defer-to-ir` is `defer flagrt.Call(thunk)`. Production `compile-form-to-ir`
compiles the zero-arg function (strings wrapped), sets `:defer?` / `:stmt`,
and keeps thunk statements on the form. A `do` / `:forms` body that contains
`defer` wraps with `do-defer-to-ir` so the thunk runs when that IIFE returns.
`throw-to-ir` wraps `flagrt.Throw` plus `return NilValue` in a value IIFE so
`throw` is an expression. `future-to-ir` is
`flagrt.NewFuture(func() flagrt.Value { body })`.

`doto-to-ir` binds `__doto` and `Call`s each step on it. Production compiles
the target and each step to Value. `update-bang-to-ir` assigns then returns
the mutable binding. `try-to-ir` / `catch-handler-to-ir` emit the
recover/`CatchMatches` IIFE. Production parses `catch` types
(`ExceptionInfo`, `Exception`, `Throwable`, `:default`), compiles bodies, and
skips the IIFE when there is no `catch`/`finally`. `doseq-to-ir` wraps
`DoAll`; `mapcat-binding-to-ir` is the `for`/`doseq` MapCat callback.
Production `doseq`/`for` take a binding vector of symbol/collection pairs
(strings wrapped); empty `for` bindings are `NewArray(body)` and empty
`doseq` bindings discard the body then `DoAll`. `fn-to-ir` wraps `NewFunction` around a
variadic `func(args ...flagrt.Value)`: arity panic (`exactly` vs rest
`at least`), `p := args[i]` or `_ = args[i]`, init/body statements, then
`return`. `#()` rewrites `%` / `%N` placeholders (nested `#()` kept
intact) to `__pN` and lowers as `fn`. `.write` is `flagrt.Write` (file
Value, stringish content). `.endsWith` is `strings.HasSuffix` with
result kind `:bool`. Other `.Foo` methods stay unhandled. `testing`
discards its body in a `NilValue` IIFE. `is` panics unless the test is
truthy (optional string message; default is `ast-form-source`).
`expect-exception` recovers in a deferred thunk and optionally
`strings.Contains` the panic text.

`go-ident` maps FLAG names to Go identifiers (`-` → `_`, `?` → `_q`,
`!` → `_bang`, `>` → `_gt`, `<` → `_lt`, `main` → `flag_main`, keywords
get a trailing `_`). `bind-params-to-ir` binds `fn`/`defn` parameter
vectors: symbols, unused `_`, `& rest` (`NewArray`, or `NewMap` for a
map rest pattern), sequential destructure (`SeqFirst` / `SeqRest` for
vectors, lists, and sets), and map destructure (`Get` with `:as` / `:or`
/ `:keys` / `:syms` / `:strs`). `:or` defaults compile via
`compile-form-to-ir` (must be Value, same as Go `exprToGo`); last `:or`
entry for a name wins. `map-destructure-key-ir` uses `NewKeyword`, not
interned idents. `let` uses the same patterns.

`compile-form-to-ir` / `compile-forms-to-ir` lower a form or `do` body:
literals, collections, symbols (including `pkg/name` via the module
table), `if`, `let` (with `^{:volatile true}` and vector/map
destructure), `fn`, `#()`, `update!`, `=`,
`nil?`, `empty?`, `count`, `throw`, `loop`/`recur`, `str`, `ex-info`,
`assoc`, `conj`, `seq`, `drop`/`take`/`cons`, `get`/`nth`, `not-empty`,
`type-of`, `vec`, `dissoc`, `contains?`, `list`/`array`/`hash-map`, `into`,
`concat`, `ex-message`/`ex-data`/`ex-cause`, `println`, `compare`/`==`/`<`/`>` ,
`symbol`/`name`/`keyword`, `format`, `map`/`filter`/`reduce`/`apply`/`pmap`/
`sort-by`/`some`/`set`/`doall`, `line-seq`/`repeat`/`rand-int`, `to-json`/
`from-json`, `open-file`/`file-to-strings`/`go-fn`/`go-fn-args`, `defer`,
`doto`, `try`/`catch`/`finally`, `doseq`, `for`, `.write` / `.endsWith`,
`testing` / `is` / `expect-exception`, folded `+ - * /`, and other
runtime ops already in FLAG.
Unknown `.method` calls throw `unsupported symbol ".Foo"` (same as Go).
Comparisons `<` `<=` `>` `>=`, `=`, `==`, `nil?`, `empty?`, `contains?`,
and `true`/`false` are `:bool` (native Go bool, no `NewBool` wrap).
`if` / `is` use that bool directly. Map/vector/set entries wrap strings
and box bools with `NewBool`; other kinds error with `at line:col`.
`fn` and `let` restore outer `:locals` / `:loop-binding-names` so a sibling `recur` after `(fn …)` still sees the enclosing `loop`.
`list-head-name`, `catch-type-name`, `parse-catch-clause`, and `split-try-args`
parse `try` clauses; `form-defer-result` / `forms-have-defer?` mark `defer`
forms so `:forms` can wrap them.
Production `compileDefn` / `compileLambda` / `bindLambdaParamStmts` try
FLAG first and fall back to Go on those errors. FLAG preserves
`:mutable-value` locals across nested `fn` parameter binding so `update!`
still sees volatile lets.

`ns-to-ir` is the `// Source namespace:` comment. `def-to-ir` is a
top-level `var name = expr`. `defn-to-ir` emits named `:func-decl`s: the
typed `goName_arity_N` function plus a variadic wrapper, or one rest
variadic. `defn-multi-to-ir` emits each arity function and a `len(args)`
dispatch. `defn-binding-to-ir` is `var name = NewFunction(variadic)`.
`deftest` uses FLAG `compile-module-body`. `go-interface` emits an unmangled
wrapper (`name_go`) with a native Go signature and boxing/`flagrt.Call` body.

`def-go-ident` matches production `defGoIdent`: inlined modules use
`module-go-ident` (`ns__local`, dots in the namespace become `_`); empty
namespace keeps the bare `go-ident`. Package mode capitalizes
`exported-go-ident` for `:exports` and otherwise uses `go-ident`.
`bind-module-name` records bare and `ns/local` names in `:module`, allowing
a package-mode local to replace an import (`pkg.Name`).

`compile-module-body` walks expanded module forms: `defn` (docstring,
single and multi-arity, `& rest` on single-arity, recursive self-names),
`def` (optional docstring, Value, IIFE-flattened stmts), `deftest`
(0-arg `arity-name` = Go name plus `testing-to-ir` body), `defmacro`
(skip), `do` (splice), and `declare` (binds names, no emit). Bare
`catch`/`finally` error with `used outside try`. `ns` and `defn-` error
like Go. `go-interface` looks up the target in `:module` and emits `name_go` with
`:go-signature` / `:body-source`. `defrecord` / `defrecord*` emit a Go
struct (`exported-record-field-name`, `eof` → `EOF`, reserved param `_`
suffix) plus `RecordAccess` methods (`RecordGet` / `RecordWith` switch on
FLAG names), `->Name` / `map->Name` ctors, and interned field keywords.
Top-level `println` is `fmt.Println(flagrt.Str(...))` with `needs-fmt`;
`print` is variadic `flagrt.Print(...)` (no `fmt` import). Other
top-level exprs compile via `compile-form-to-ir` and require
`:allow-top-level`. Production tries FLAG
first after `:go-exports`. FLAG `deftest` bodies use the same comparison
and collection rules as Go, so `{:a (< 1 2)}` is still a positioned error.
Single-arity `defn` also returns `:body-expr` / `:body-stmts` / `:init-stmts`
so REPL `renderDirectFunctionLiteral` gets a Value `return`, not a bare `return`.

`intern-ir` is the FLAG `constantInterner`: given `constants` (or `nil`), a
hint, and rendered constructor code, it returns `{:name :constants}`. `nil`
constants leave the code inline (REPL). Otherwise the first use of each code
string becomes `flag`+hint (`flagKw_foo_1` on collision) and later uses reuse
that var. `intern-decls` is the `{:name :code}` list in first-seen order.
`sanitize-keyword-ident` keeps letters, digits, and `_`. Go `internIR` renders
the IR expr, calls `intern-ir`, and returns `IRIdent` when hoisted.
`intern-form-ir` does the same from an IR map (intern key via FLAG
`render-ir`, matching Go `renderIRExpr`). Production
`compile-form-to-ir` hoists `:char`, `:bigint`, `:ratio`, `:keyword`,
`:quoted-symbol`, and `:quoted-list` when `:constants` is set, and writes the
updated table back onto ctx so Go `decls()` can emit the vars.
`compile-module-body` copies `:constants` (and `:if-temps`) from each compiled
form onto the outer module ctx after `defn`/`def`/`deftest`.

`render-ir` / `render-ir-stmt` / `render-ir-stmts` print IR maps the same way
Go `renderIRExpr` / `renderIRStmt` / `renderIRStmts` print structs. Production
function printers are FLAG-only (`renderFunctionDef`,
`renderDirectFunctionType`, `renderDirectFunctionLiteral`,
`renderVariadicFunctionLiteral`, `renderMultiArityVariadicLiteral`,
`renderFunctionLiteral`).
`render-function-def` covers: custom `:go-signature`
(using `:body` or `:body-source`), `:ir-decls`, multi-arity switch dispatch,
`& rest` variadic, or arity plus variadic wrapper. REPL yaegi setups use
`render-direct-function-type` / `render-direct-function-literal` /
`render-variadic-function-literal` / `render-multi-arity-variadic-literal`
(func literals, not `func name(...)` decls). `compile-module-body` stores
`render-function-def` as `:source`.
`emit-go-file` / `compile-program` print a compile-result map: package clause,
imports (`fmt` / `strings` / `os` / extras / `flagrt`), namespace code, type
decls, function sources (plus doc comments), interned `var`s, the test runner
when tests are present, and `main` (entry `flag_main`/`main`, or top-level
stmts). Library emit (`include-main` false) omits `main` and `strings`/`os`.
`compile-program` runs `format-go-source` (`go/format` via runtime
`compiler/format-go-source`). `resolve-import-path` / `library-search-roots` /
`load-program` walk the import graph (runtime path helpers; parse of
`:imports` via `compiler/module-import-paths`). `prologue-path` locates
`internal/compiler/prologue.flag` (`compiler/prologue-path`). `load-program`
prepends that file as the first module unless it is the entry.
`with-implicit-prologue-import` adds `{:path pro :as "" :refer :all
:skip-go-import true}` so every other module sees prelude names unqualified
without a `flagbuild/prologue` import unless generated code references
`prologue.`. `seed-imports` takes compiled
`:fn-info` (FLAG name → arity map) as its sixth argument and registers
qualified `pkg.Name_arity_N` / `_variadic` call targets for imported
defs. It also binds imported defs/macros (`:as` / `:refer`, package-mode
`pkg.Name` plus `flagbuild/` imports). Later `:refer` of `second`/`third`
overwrites implicit prelude bindings (`prelude-go-name?` /
`can-rebind-module-name?`). `compile-inline-modules` is the inlined
`compileProgram` loop (expand via `compiler/expand-forms`, `:go-exports`
via `compiler/go-bind-ident`, then `compile-module-body`).
`compile-package-modules` emits per-module Go + `.flagi` (`emit-flagi`,
`go-package-name`). Package-mode vars/stmts still have IR `:expr` /
`:prelude-stmts`; `emitted-var-expr` / `emitted-stmt-*` render those maps
(or pass through already-stringified Go from `compileResultToFLAG`).
`result-refs-package?` searches that rendered source so `prologue.` refs
add `flagbuild/prologue`. Production `compileProgram` /
`CompileProgramPackages` / `seedImports` / `validateExports` /
`compileModuleBody` / `exprToGo` / `goPackageName` /
`WriteProgramPackages` are FLAG-only (no Go form-lowering fallback).
`write-program-packages` writes `go.mod` (`module flagbuild`, replace
`flag-lang`), copies `go.sum`, emits `main.go` / `<pkg>/<pkg>.go` /
`.flagi`, then `go mod tidy` (runtime `compiler/write-text-file`,
`mkdir-all`, `read-text-file`, `go-mod-tidy`). `find-flag-lang-root`
walks from the entry path and cwd for `module flag-lang`.
REPL/`CompileExpression` still inline the prelude via `loadStandardPrologue`.
REPL `CompileLine` / `LoadFile` share `compileModuleBody` with batch compile
(`allow-redefine` for REPL). Yaegi emit (`ReplCompiled` Setup/ResultExpr)
stays Go. `ensure-unique-fn` honors `:allow-redefine`. Remaining Go is
CLI/REPL host glue, parser/tokenizer, and leftover `*Go` compile goldens.

`and` / `or` are prologue macros, not compiler special forms. They expand
to `let` plus `if` so each clause is evaluated at most once and later
clauses short-circuit: `(or a b)` becomes `(let [or-tmp a] (if or-tmp
or-tmp b))`. Empty `(or)` is `nil`; empty `(and)` is `true`. Two-argument
clauses are explicit so `(or nil [])` keeps `[]` (a lone `& rest` splice
would turn the empty vector into `(or)` → `nil`). Flattened `let` means
those expansions are also result-var / block, not IIFEs.

`compiler/codegen.lib` already lowers its toy `+ - * /` subset to IR maps, then
renders (wrapping binaries in `()` because FLAG arithmetic needs grouping).

Golden tests live in `examples/compiler_tokenizer/main_test.flag` next to the
Go tests in `internal/compiler/ir_test.go`.

## Go lowering IR

After expansion, FLAG (`compiler/lower.lib`) lowers forms to IR maps; the Go
host converts those maps to structs (`ir.go`) and renders them. There is no
Go form-lowering fallback for unhandled lists.

`IRExpr` nodes today: ident, string, int, `pkg.Name` selector, call, index,
slice, spread (`expr...`), unary `!(x)`, binary `left op right`, anonymous
`func` literals (optional parameter list), and `IRRaw`. An IIFE is a call of a
func literal with no arguments. `IRStmt` covers `_ = expr`, `return`, `defer`,
`go`, `var`/`:=`/`=`, `if`, `for`, `{ }` blocks, and preformatted raw lines.
`renderIRExpr` / `renderIRStmt` are the only Go-string printers.

Expression lowering is on IR: literals, calls, collections, `if`/`do`/`let`/
`loop`/`recur`/`try`/`throw`/`defer`/`go`/`doto`/`update!`, `for`/`doseq` MapCat
IIFEs, destructure bindings, and `future`. `if`/`let`/`do`/`loop`/`recur`/`defer`/`throw`/`future`/`doto`/`update!`/
`try`/`doseq`/`for` MapCat assembly is FLAG, as are `go-interface`,
`defrecord` type/ctor emit, intern-on-compile-form, leftover `.method`
errors, top-level `println`/`print`, and function printing
(`render-function-def` and the REPL func-literal printers; no Go fallback).
The package file printer is FLAG
`emit-go-file`. Inline and package compile loops are FLAG
(`compile-inline-modules` / `compile-package-modules`). REPL
`compileModuleBody` and `exprToGo` are FLAG-only; remaining Go is CLI/REPL host glue.

## Package emit (`flag-lang compile` / `build` / `test`)

`flag-lang compile`, `build`, and `test` use `CompileProgramPackages` /
`WriteProgramPackages` (tests: `WriteProgramPackagesWithTests`): one Go
package per FLAG module, entry as `package main`, libraries imported as
`flagbuild/<pkg>`. Exported names are capitalized (`add` → `math.Add`). The
prelude is `flagbuild/prologue` (`inc` → `prologue.Inc`), not copied into
importers. Inspect output is `.flag-build/` (dotted so `go test ./...`
ignores it). `CompileProgram` still inlines the import graph into one
`package main` for the REPL and code generators. Each library package also
emits a `.flagi` (header, exported macros, `(declare …)`). See
[modules.md](modules.md).
