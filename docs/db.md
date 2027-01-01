# Database layer

SQLite ships in `db.lib`. This note is the design for the included system
and the contract for that slice. It is not a chapter of the book yet.

The goal is not "a driver for every database." The goal is **one way to talk
to a database** that most FLAG programs actually use, so query code looks the
same in examples, generated code, and other people's projects.

## What has to be true

- Queries are **text with placeholders**. Not an ORM. Not a data DSL as the
  thing everyone is required to learn.
- A row is a **map** on every backend. `{:name "dave"}`, not a positional
  vector and not a Go struct.
- The FLAG calls stay stable when the backend changes. The **query text**
  changes. A Postgres `select` and a Mongo filter are different languages;
  `query` / `execute!` / a row map are not.
- Stay close to Go: pools, `context` timeouts, driver-specific clients behind
  one adapter. Do not invent a second connection manager.
- Steal the part of Clojure that won: `clojure.java.jdbc`, then `next.jdbc`.
  SQL strings in, vectors of maps out, transactions as a scope. HoneySQL,
  HugSQL, Korma, and Toucan stayed optional or lost. Monger never became the
  SQL library. Datomic is a different product.
- Unused drivers must not land in the binary. `db.lib` has no driver imports.
  `db/sqlite.lib` and `db/postgres.lib` pull in pure-Go clients (`modernc`
  SQLite, `pgx`). cgo drivers fight the small-image story.

## Shared nouns

Every alternative below is judged against the same nouns. If a design renames
them, it is a different product.

| Noun | Meaning |
|------|---------|
| source | A pool. Not one TCP connection. Mongo's client is a pool too. |
| query text | Backend language. SQL, or a filter document. Opaque to FLAG. |
| params | Placeholder values. Never interpolated. |
| row | Keyword map. SQL `NULL` is `nil`. |
| result | Zero or more rows, or a write report. |
| transaction | A source that is one borrowed connection, scoped so it cannot escape. |

`open` must not be documented as "a connection." `database/sql`'s `Open`
returns a pool. People who think they hold one connection will either open a
pool per request or share one session across goroutines. Both are already
the usual JDBC footgun.

## Alternative A — next.jdbc on a Go pool

The everyday API. Text in, maps out, the pool is the handle.

```clojure
{:namespace "app"
 :imports   ["db.lib" "db/sqlite.lib"]}

(def db (db/open :sqlite "file:app.db"))

(db/execute! db "insert into person (name) values (?)" "dave")
;; {:rows-affected 1}

(db/query db "select name from person where name = ?" "dave")
;; [{:name "dave"}]

(db/query-one db "select name from person where id = ?" 7)
;; {:name "dave"}   or nil

(db/with-transaction [tx db]
  (db/execute! tx "update person set name = ? where id = ?" "david" 7))
```

`query` is the call most programs write. It returns a seq of maps. Reducing
or exhausting it closes the underlying rows. Holding the head of a huge seq
holds a pool connection; say that in the doc the way Clojure should have.

`fetch-row` exists, but it is not the greeting. See alternative B.

Writes go through `execute!` and return a map, not a fake row. Inserted keys
are keys in that map when the backend can report them (`:id`), not a special
type.

Keyword options, not extra names: `:timeout`, `:max-rows`, `:keys`.

```clojure
(db/query db "select name from person" :timeout 2 :max-rows 100)
```

**Wins.** This is the shape people already copy from `next.jdbc` and from
every Go tutorial once you add map scan (`sqlx`). One library can be the
standard without forbidding SQL. Transactions, pools, and placeholders are
first-class, which is why the Clojure alternatives lost.

**Losses.** SQL-first. A Mongo filter is not a `select`. Alternative C tries
to hide that and becomes the API people outgrow. A does not pretend.

**Go side.** The adapter owns `*sql.DB` or `pgxpool.Pool`. FLAG code never
sees `*sql.Rows`. Postgres can use `pgx` native if `database/sql` drops a
feature we care about; the FLAG calls do not change.

## Alternative B — cursor and `fetch-row`

The sketch, kept as the streaming layer under A.

```clojure
(def db (db/open :postgres "postgres://localhost/app"))
(def rows (db/run-query db "select name from person where id = ?" 1))
(db/fetch-row rows)   ;; {:name "dave"}
(db/fetch-row rows)   ;; nil
```

This matches Go's `Rows.Next` / `Scan` and is the right tool for a result
that should not be realized. It is a bad everyday API: every caller manages
a cursor, and the easy bug is forgetting to close it. `with-result` would
be mandatory, at which point the user is writing the expansion of `query`.

**Wins.** Honest about large results. One code path for every backend that
can stream. Easy to teach next to `line-seq`.

**Losses.** If this is the included greeting, examples fill up with cursor
boilerplate and someone immediately writes `query` in user space. Then the
standard splits. Clojure's lazy result-sets were this mistake in the other
direction: implicit cursors that escaped.

**Use it as the implementation of A**, and export it for callers who need a
cursor. Do not make `fetch-row` the function the book teaches first.

## Alternative C — one opaque string for every backend

The "same code, different text" version taken literally, including Mongo.

```clojure
(def db (db/open :mongo "mongodb://localhost"))
(def result (db/run-query db "db.person.find({name: ?})" "dave"))
(db/fetch-row result)   ;; {:name "dave"}
```

Same three calls as SQLite. The string is none of FLAG's business.

**Wins.** Matches the hope that a program picks a backend at `open` and the
rest of the file is unchanged. Easy to generate. Easy to document in one
page. A Redis `GET` and a SQL `select` can both return a map.

**Losses.** The sameness stops at the string.

- Placeholders are not a shared language. Postgres wants `$1`, MySQL and
  SQLite want `?`, Oracle wants `:name`, Mongo wants a document. If FLAG
  does not own the placeholder, "the same code" still contains a different
  parameter syntax in every string.
- Transactions are not a shared feature. Multi-document Mongo transactions
  are a different API. Redis `MULTI` is a different API. A `with-transaction`
  that sometimes throws "unsupported" is fine. A design that omits
  transactions so Mongo fits will not be the library SQL programs keep.
- Writes are not rows. `INSERT` wants `{:rows-affected 1}`. `find` wants
  maps. One `run-query` return type hides that until the caller branches
  on backend anyway.
- Errors are not shared. SQLSTATE `23505` is the useful part of a unique
  violation. A stringified Go error is how programs start parsing text.
- Types are not shared. A Mongo datetime, a Postgres `timestamptz`, and a
  SQLite string-that-happens-to-be-a-date will not become the same FLAG
  value unless the adapter has a type map per backend. Unification by
  stringifying everything is the failure mode to refuse.

**Use the nouns, not one string type, as the standard.** Mongo can be a
later `db/mongo.lib` with `open`, `query`, `execute!`, and row maps. It
should not be allowed to delete transactions from the SQL API.

## Alternative D — DSL or named-query files as the standard

Two Clojure ideas that should stay optional libraries, not `db.lib`.

HoneySQL / Korma:

```clojure
(db/query db {:select [:name] :from :person :where [:= :id 1]})
```

HugSQL / Yesql / sqlc:

```clojure
;; person.sql
;; :name person-by-id :one
select name from person where id = :id

(db/call db :person-by-id {:id 1})
```

**Wins.** A DSL can emit `$1` or `?` and paper over a few dialect gaps.
Named files keep SQL reviewable and stop people building queries with
`str`. sqlc is the Go version of that discipline.

**Losses.** This is a second language, or a second file format, before the
user has run a query. Dialects leak anyway (`returning`, `ilike`, JSON
operators, `insert or replace`). Mongo does not fit a SQL DSL without
lying. If the included system requires either of these, a large set of
users will call `pgx` from Go or shell out, and the standard lost.

Either can sit **on top of A** later. A named-query helper is the more
likely second step, because it keeps the "text with placeholders" rule.
A DSL is a different product.

## Comparison

| | A. maps + text | B. cursor first | C. one string | D. DSL / named files |
|--|--|--|--|--|
| Everyday call | `query` → seq of maps | `fetch-row` | `run-query` + `fetch-row` | `call` or a data form |
| Same calls, different text | SQL dialects yes | yes | SQL and Mongo, on paper | SQL dialects only |
| Placeholders | FLAG-owned, rewritten | same | only if FLAG owns them | DSL hides them; files use names |
| Transactions | scope macro | caller's job | awkward | files do not help |
| Large results | lazy seq, cursor escape hatch | natural | natural if cursor | usually realized |
| Becomes the one library | likely | splits immediately | SQL users leave | many users skip it |
| First backends | SQLite, Postgres | same | plus Mongo, Redis | SQL only |

## Recommendation

Ship **A**, with **B** as the cursor underneath it. Do not ship C as the
only API. Do not ship D as the included system.

The included greeting is:

```clojure
(db/with-open-db [conn backend spec] body)
(db/query conn text & params-and-opts)
(db/query-one conn text & params-and-opts)
(db/execute! conn text & params-and-opts)
(db/with-transaction [tx conn] body)
```

`with-open-db` is the greeting. It expands to `open`, then `defer` of `close`,
so the pool closes when the block returns or throws. `open` and `close`
stay exported because that expansion runs in the caller.

That is few functions, keyword options, text queries, map rows. It is enough
that a SQLite script and a Postgres service share a page of documentation.
A Mongo adapter can implement the same names later without the SQL adapter
giving up transactions to make the page shorter.

`fetch-row` is not in the included API. A result is a sequence of maps.
`map`, `filter`, and `reduce` are the way to walk it. Realizing every row
up front is the wrong default: a result can be larger than RAM, and a
caller may only take a few rows.

```clojure
(db/query db "select name from person")
;; lazy seq of maps. (first) still pulls a 32-row chunk, like any lazy list.

(reduce (fn [n row] (+ n 1)) 0 (db/query db "select name from person"))

(db/query db "select name from person" :into :array)
;; realized. :vector, :list, :channel, and :lazy-list are the other targets.
```

Holding the head of an unconsumed seq holds a pool connection until the seq
is exhausted or collected. `count`, `vec`, and `filter` without
`:target :lazy-list` realize. A seq opened on a transaction must be
consumed before `with-transaction` returns; commit ends that connection.

### Placeholder rule

FLAG owns the placeholder. Drivers do not. Otherwise "the same code" is a
lie as soon as Postgres is next to SQLite.

Recommend **positional `?`**, rewritten to `$1`, `$2`, … for Postgres.
`?` inside a quoted SQL string must not be rewritten; `??` is the escape
for a literal question mark in dialects that use it.

Named params are a keyword option, not a second query function:

```clojure
(db/query db "select name from person where id = :id" :params {:id 7})
```

The adapter still rewrites `:id` to the driver placeholder. Named form is
how a long query stays readable. It is not required for v1 if it delays
SQLite. Positional `?` is required for v1.

Never show `(str "select ... " name)` in docs or examples.

### Row rule

Keys are keywords, lower-case, unqualified: `:name`, not `:person/name`.
`:keys :string` leaves them as strings for a backend whose names are not
identifiers. `:keys :qualified` is a later option for joins, not the
default. Duplicate names: last wins, and it is specified, not accidental.

| Backend value | FLAG |
|---------------|------|
| NULL | `nil` |
| integer | long |
| float | double |
| text | string |
| boolean | bool |
| timestamp / timestamptz | a `datetime` value |
| blob | bytes |
| numeric / decimal | not a float. Open: ratio when exact, otherwise a decimal string. Do not pick float to look done. |
| JSON | string in v1. Parsing is the caller's `json/` call, so a JSON column and a text column do not diverge by surprise. |
| blob | string in the SQLite slice. There is no bytes value yet. |

Later, a row may still present as a map but store an array of values plus
one column-name-to-index map shared by every row in the result. That is an
optimization for a million identical rows. v1 builds a real keyword map
per row. Do not add `fetch-row` to get there.

### Errors

Throw `ex-info`, do not return `{:error ...}` from `query`.

```clojure
{:kind :db :backend :postgres :sqlstate "23505" :message "..."}
```

Do not put parameter values in the message. Queries sometimes contain
secrets; parameters more often do.

`:timeout` on `open` and on each call maps to `context.WithTimeout`.
A timed-out query must cancel the in-flight driver call, not only abandon
the FLAG seq.

### What is out of v1

- Mongo, Redis, MySQL. Same nouns when they arrive. Not allowed to reshape
  `query` / `execute!` / `with-transaction`.
- A query DSL.
- Named query files. Reasonable v2, on top of A.
- An ORM, migrations-as-framework, read replicas, and a query builder.
- Migrations matter, but they are a second design (`db/migrate` or a
  directory of SQL files applied in order). Do not block `query` on them,
  and do not let each app invent a runner if we want one standard. Phase 2
  of this same library, not a third-party project.

## Open choices

These are the decisions still worth arguing. The alternatives above are not.

1. **Realized vector vs lazy seq.** Decided: lazy seq of maps is the
   default. `:into` realizes (`:array`, `:vector`, `:list`, `:channel`).
   No `fetch-row`.
2. **Decimal.** Ratio, a dedicated decimal, or a string. Not float.
3. **Postgres client.** `database/sql` plus `pgx/stdlib` keeps one Go
   interface for SQLite and Postgres. Native `pgxpool` is better Postgres
   and a second adapter. The FLAG surface can hide this. Prefer starting
   on `database/sql` so SQLite and Postgres share the scan path; leave
   native `pgx` as an adapter swap if COPY, listen/notify, or arrays force
   it.
4. **Whether `open`'s first argument is a keyword** (`:sqlite`) **or the
   import is the choice** and `open` only takes a spec. The keyword matches
   the sketch and reads well. The import is what actually links the driver.
   Do both: the import links it, the keyword selects it, and a missing
   import is an error that names the library to add.

## First slice

SQLite, in `db.lib`. Importing it links `modernc.org/sqlite`. There is no
separate `db/sqlite.lib` until a second driver exists; an unused extra
import would fail the Go build.

```clojure
{:namespace "app"
 :imports   ["db.lib"]}

(db/with-open-db [conn :sqlite ":memory:"]
  (db/execute! conn "create table person (name text)")
  (db/execute! conn "insert into person (name) values (?)" "dave")
  (db/query conn "select name from person where name = ?" "dave"))
;; lazy seq of {:name "dave"}

(db/with-open-db [conn :sqlite ":memory:"]
  (db/query-one conn "select name from person where name = ?" "missing"))
;; nil
```

Do not bind the handle to the name `db`. The import alias is also `db`, and a local with that name hides `db/query` in the generated Go.

`:memory:` is rewritten to a private `cache=shared` memory DSN so the pool
is one database. A memory DSN without shared cache uses one connection.

`with-open-db` takes `:sqlite` and a DSN. Any other backend throws and names
`db.lib` as the only linked driver. `?` is passed through; Postgres will
rewrite it later. `:timeout` is seconds and cancels the driver call.
`execute!` returns `{:rows-affected n :id ...}` when SQLite reports an id.
Errors are `ex-info` maps (`:message`, `:data {:kind :db :backend :sqlite :op ...}`).
Parameter values are not put in the message.

Postgres is the second driver, not a new API. Mongo is not in the slice.
