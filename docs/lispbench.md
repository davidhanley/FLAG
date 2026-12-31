# FLAG vs Clojure lispbench

Part of **[The FLAG Book](flag-book.md)**.

FRS is a lispy scoring pipeline (lazy `range`, ratios, keyword maps, `group-by`,
`assoc`). The full FRS program is often ~4× Clojure (I/O dilutes CPU). These
kernels drop I/O so the runtime gap shows up. After lazy `range`, CPU totals
are close; the pause after `races-considered.html` is `compute-sex-results`
(3 categories × 4 sexes) plus constructs below. Huge **ratio** sums can
favor FLAG. Persistent `(conj [] …)` is now an error (use `conj!` on a
transient array, or a vector). Bound-keyword **Call** `(sex race)` was ~6× before `Call1` (now `KeywordGet`).

## Run

```bash
go run ./cmd/lispbench
```

Requires `clojure` or `clj` on `PATH`. The harness builds
`examples/lispbench/main.flag`, runs it, runs `examples/lispbench/lispbench.clj`,
and prints `flag_ms`, `clj_ms`, and `flag/clj`, sorted by ratio
(highest first — FLAG slowest vs Clojure). Timing is **in-process**
(`time/nano-time` vs `System/nanoTime`); JVM startup is excluded.

Correctness of the work functions (small *n*):

```bash
go run ./cmd/flag-lang test examples/lispbench/work.flag
```

Do not `flag test` the whole directory: `main.flag` is the timed driver.

## `time/nano-time`

`(time/nano-time)` → long nanoseconds (wall clock). Use for elapsed time:

```clojure
(let [t0 (time/nano-time)
      _ (do-work)
      t1 (time/nano-time)]
  (- t1 t0))
```

No-arg; not a date. Prefer this over `t/now` for benchmarks.

## Why FRS is slow (what the rows highlight)

| Bench | FRS analog | Likely FLAG cost |
|-------|------------|------------------|
| `loop-sum` | baseline `loop`/`recur` | `(inc i)` / `(+ acc i)` only — no seqs, nth, or keyword lookup. |
| `lazy-range-sum`, `lazy-map-inc` | `(def fractions (map #(/ 5 …) (range)))` | `(range)` is an int64 cursor seq. Clojure still **chunks 32**. |
| `ratio-scores`, `frs-score-shape` | `get-scores-list` | Boxed `Value` + ratio objects vs Clojure ratios after JIT. |
| `eager-range-sum`, `apply-max` | `reduce +`, `(apply max …)` | Every yielded long is still a boxed `Value`; `+` is polymorphic. Clojure `LongRange` + primitive combine. |
| `keyword-gets`, `nested-keyword` | `(:name athlete)`, `(:race-name (:header r))` | Compiled `KeywordGet` into interned keyword keys; small maps are array-maps (≤8 pairs), then FLAG HAMT. |
| `assoc-scores` | `add-scores-and-rank` | `assoc` of several keys per athlete. |
| `group-by-name`, `juxt-keys` | `group-by :name`, `(juxt :name :age)` | `group-by` is Go `GroupBy`; keyword `juxt` is two `KeywordGet`s into an array. Names repeat every 50, so this row does not stress unique keys. |
| `group-by-unique` | many distinct names | `(group-by (fn [i] (str i)) (range n))`. Unique string keys; the old finish path was quadratic `compactMapKVs`. |
| `map-literal` | athlete `{:name :age :sex :points}` | Fixed-size literal. Not a vector: distinct keyword constants emit inlinable `NewMapLitN` + `KeywordGetLitN` (exact array-map, stack-allocatable when discarded). Other fixed maps use checked `NewMapLit(n, ...)`. |
| `mapcat-filter`, `sort-by-points` | `compute-sex-results` | Extra seq copies; no chunking. |
| `keyword-call` | `(sex race)` | Bound kw via `Call1` only (`(sex m)`). |
| `nth-loop` | `nth` | Isolated `(nth xs 1)` vs Clojure. |
| `mod-loop` | `mod` | Isolated `(mod i 2)`; long/long `mod` is Go `%` (Clojure-style sign of divisor). |
| `sorted-map-assoc` | tree map grow | `(assoc (sorted-map) i i)` × n vs Clojure `PersistentTreeMap`. |
| `sorted-set-conj` | tree set grow | `(conj (sorted-set) i)` × n vs Clojure `PersistentTreeSet`. |
| `group-by-nested`, `max-key-groups` | `distinct-by-race-max-points` | Nested `(:race-name (:header r))`, `apply max-key`. |
| `sort-by-desc` | `(sort-by :total >)` | Descending comparator after scoring. |
| `athlete-row` | `create-athlete-row` | `select-keys` / `merge` / `reduce +` / `apply max`. |
| `group-by-vals` | `(mapcat rest (group-by :name …))` | Groups as seq of seqs. |
| `partition-ages`, `array-conj-grow` | `partition-when` | FRS and `partition-ages` grow **transient arrays**; `array-conj-grow` is FLAG `conj!` vs Clojure persistent `[]` (vector). |
| `str-nested-maps` | `(println races)` after load | Printing nested maps; FLAG `String` of HAMT/array-maps. |
| `frs-sex-results` | simplified `compute-sex-results` | add-scores / group-by / max-key / sort-by, no partition or rows. |
| `frs-partition-athlete` | `partition-athlete` | `sort-by :age` then `partition-when` with `ages-compatible?` (nil ages). |
| `frs-distinct-race` | `distinct-by-race-max-points` | Nested `(:race-name (:header r))`, `max-key`, `sort-by >`. |
| `frs-create-row` | `create-athlete-row` | `select-keys` / `merge` / `take` / `reduce +` / `keep` / `apply max`. |
| `frs-add-row-ranks` | `add-row-ranks` | Index via `(rest (range))`, `cons`/`reverse`, tie `assoc`. |
| `frs-compute-sex` | `compute-sex-results` | Exact pipeline: `(sex race)`, scores, `mapcat rest`, partition, rows, `vec`. |
| `frs-overall-12` | `make-sheets` compute | 3 categories × 4 sexes (the pause after `races-considered.html`). |
| `string-pipeline` | CSV `trim` / `upper-case` | Usually closer to Clojure; not the FRS 4× by itself. |

Compiled `loop`/`recur` is a Go `for` with binding assigns and `continue`.
`(inc x)` is `flagrt.Inc`. Int literals intern like keywords.

`(range)` is a Go int64 cursor (`:range`), not a lazy list. `group-by-unique`
is the many-distinct-name row. `group-by` no longer finishes through a
quadratic key scan. Older ratios in this file (including `group-by-vals`)
predate that change; re-run `go run ./cmd/lispbench` for current numbers.
`group-by-name` still builds the athlete maps, so it is not a pure grouping
measurement.
