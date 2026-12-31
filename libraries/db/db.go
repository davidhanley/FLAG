// Package db is the SQLite host for db.lib. It is not imported from runtime,
// so a FLAG program that does not import db.lib does not link SQLite.
package db

import (
	"context"
	"database/sql"
	"fmt"
	goruntime "runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	flagrt "flag-lang/runtime"

	_ "modernc.org/sqlite"
)

const driverName = "sqlite"

var (
	kwKind         = flagrt.NewKeyword("kind")
	kwID           = flagrt.NewKeyword("id")
	kwMessage      = flagrt.NewKeyword("message")
	kwData         = flagrt.NewKeyword("data")
	kwBackend      = flagrt.NewKeyword("backend")
	kwOp           = flagrt.NewKeyword("op")
	kwSQLite       = flagrt.NewKeyword("sqlite")
	kwDB           = flagrt.NewKeyword("db")
	kwTx           = flagrt.NewKeyword("tx")
	kwRowsAffected = flagrt.NewKeyword("rows-affected")
	kwInt          = flagrt.NewKeyword("int")
	kwFloat        = flagrt.NewKeyword("float")
	kwBool         = flagrt.NewKeyword("bool")
	kwString       = flagrt.NewKeyword("string")
	kwBigInt       = flagrt.NewKeyword("bigint")
	kwArray        = flagrt.NewKeyword("array")
	kwVector       = flagrt.NewKeyword("vector")
	kwList         = flagrt.NewKeyword("list")
	kwLazy         = flagrt.NewKeyword("lazy-list")
	kwChannel      = flagrt.NewKeyword("channel")

	nextID atomic.Int64
	memSeq atomic.Int64
	conns  sync.Map // int64 -> *conn
)

type conn struct {
	db *sql.DB
	tx *sql.Tx
}

type rowsCloser struct {
	rows   *sql.Rows
	cancel context.CancelFunc
	once   sync.Once
}

func (c *rowsCloser) close() {
	if c == nil {
		return
	}
	c.once.Do(func() {
		if c.rows != nil {
			_ = c.rows.Close()
		}
		if c.cancel != nil {
			c.cancel()
		}
	})
}

func throwDB(op, message string) {
	data := flagrt.NewMap(
		kwKind, kwDB,
		kwBackend, kwSQLite,
		kwOp, flagrt.NewKeyword(op),
	)
	flagrt.Throw(flagrt.NewMap(
		kwMessage, flagrt.NewString(message),
		kwData, data,
	))
}

func throwErr(op string, err error) {
	if err == nil {
		throwDB(op, op+" failed")
	}
	throwDB(op, err.Error())
}

func putConn(c *conn) flagrt.Value {
	id := nextID.Add(1)
	conns.Store(id, c)
	kind := kwDB
	if c.tx != nil {
		kind = kwTx
	}
	return flagrt.NewMap(kwKind, kind, kwID, flagrt.NewLong(id))
}

func takeConn(v flagrt.Value, op string) *conn {
	if !flagrt.Eq(flagrt.TypeOf(v), flagrt.NewKeyword("map")) {
		throwDB(op, "expected a database handle")
	}
	idv := flagrt.Get(v, kwID)
	if flagrt.IsNil(idv) || !flagrt.Eq(flagrt.TypeOf(idv), kwInt) {
		throwDB(op, "expected a database handle")
	}
	c, ok := conns.Load(idv.Long())
	if !ok {
		throwDB(op, "database handle is closed")
	}
	return c.(*conn)
}

func normalizeDSN(spec string) (string, int) {
	s := strings.TrimSpace(spec)
	pool := 4
	switch s {
	case ":memory:", "file::memory:", "file::memory:?cache=shared":
		s = fmt.Sprintf("file:flagmem%d?mode=memory&cache=shared", memSeq.Add(1))
	default:
		low := strings.ToLower(s)
		if strings.Contains(low, "memory") && !strings.Contains(low, "cache=shared") {
			pool = 1
		}
	}
	if !strings.Contains(s, "_pragma=busy_timeout") {
		sep := "?"
		if strings.Contains(s, "?") {
			sep = "&"
		}
		s += sep + "_pragma=busy_timeout(5000)"
	}
	return s, pool
}

func openSQLite(spec string) flagrt.Value {
	dsn, pool := normalizeDSN(spec)
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		throwErr("open", err)
	}
	db.SetMaxOpenConns(pool)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		throwErr("open", err)
	}
	return putConn(&conn{db: db})
}

func queryer(c *conn) interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	ExecContext(context.Context, string, ...any) (sql.Result, error)
} {
	if c.tx != nil {
		return c.tx
	}
	return c.db
}

func callContext(timeout flagrt.Value, op string) (context.Context, context.CancelFunc) {
	if flagrt.IsNil(timeout) {
		return context.Background(), func() {}
	}
	var secs float64
	switch {
	case flagrt.Eq(flagrt.TypeOf(timeout), kwInt):
		secs = float64(timeout.Long())
	case flagrt.Eq(flagrt.TypeOf(timeout), kwFloat):
		secs = timeout.Double()
	default:
		throwDB(op, ":timeout must be a non-negative number of seconds")
	}
	if secs < 0 {
		throwDB(op, ":timeout must be a non-negative number of seconds")
	}
	if secs == 0 {
		return context.Background(), func() {}
	}
	return context.WithTimeout(context.Background(), time.Duration(secs*float64(time.Second)))
}

func sqlArg(v flagrt.Value, op string) any {
	if flagrt.IsNil(v) {
		return nil
	}
	switch {
	case flagrt.Eq(flagrt.TypeOf(v), kwInt):
		return v.Long()
	case flagrt.Eq(flagrt.TypeOf(v), kwFloat):
		return v.Double()
	case flagrt.Eq(flagrt.TypeOf(v), kwBool):
		return v.Bool()
	case flagrt.Eq(flagrt.TypeOf(v), kwString):
		return v.StringValue()
	case flagrt.Eq(flagrt.TypeOf(v), kwBigInt):
		n := v.BigInt()
		if !n.IsInt64() {
			throwDB(op, "bigint parameter does not fit a 64-bit integer")
		}
		return n.Int64()
	default:
		throwDB(op, "cannot use "+flagrt.TypeOf(v).String()+" as a query parameter")
	}
	return nil
}

func paramsOf(v flagrt.Value, op string) []any {
	if flagrt.IsNil(v) {
		return nil
	}
	n := flagrt.Count(v)
	out := make([]any, n)
	for i := 0; i < n; i++ {
		out[i] = sqlArg(flagrt.Nth(v, flagrt.NewLong(int64(i))), op)
	}
	return out
}

func columnKeyword(name string) flagrt.Value {
	name = strings.TrimSpace(name)
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[i+1:]
	}
	return flagrt.NewKeyword(strings.ToLower(name))
}

func boolColumn(name string) bool {
	switch strings.ToUpper(strings.TrimSpace(name)) {
	case "BOOL", "BOOLEAN":
		return true
	default:
		return false
	}
}

func flagCell(v any, asBool bool) flagrt.Value {
	switch x := v.(type) {
	case nil:
		return flagrt.NilValue
	case int64:
		if asBool {
			return flagrt.NewBool(x != 0)
		}
		return flagrt.NewLong(x)
	case int32:
		return flagrt.NewLong(int64(x))
	case float64:
		return flagrt.NewDouble(x)
	case bool:
		return flagrt.NewBool(x)
	case string:
		return flagrt.NewString(x)
	case []byte:
		return flagrt.NewString(string(x))
	case time.Time:
		return flagrt.NewDateTime(x)
	default:
		throwDB("query", fmt.Sprintf("unsupported SQL value %T", v))
	}
	return flagrt.NilValue
}

func scanRow(rows *sql.Rows, cols []string, boolish []bool) (flagrt.Value, error) {
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return flagrt.Value{}, err
	}
	pairs := make([]flagrt.Value, 0, len(cols)*2)
	for i, name := range cols {
		pairs = append(pairs, columnKeyword(name), flagCell(vals[i], boolish[i]))
	}
	return flagrt.NewMap(pairs...), nil
}

func checkedInto(into flagrt.Value, op string) flagrt.Value {
	if flagrt.IsNil(into) {
		return flagrt.NilValue
	}
	if flagrt.Eq(into, kwArray) || flagrt.Eq(into, kwVector) || flagrt.Eq(into, kwList) || flagrt.Eq(into, kwLazy) || flagrt.Eq(into, kwChannel) {
		return into
	}
	throwDB(op, ":into must be :array, :vector, :list, :lazy-list, or :channel")
	return flagrt.NilValue
}

func scanProducer(closer *rowsCloser, cols []string, boolish []bool) func() (flagrt.Value, bool) {
	done := false
	return func() (flagrt.Value, bool) {
		if done {
			return flagrt.Value{}, false
		}
		if !closer.rows.Next() {
			done = true
			err := closer.rows.Err()
			closer.close()
			if err != nil {
				throwErr("query", err)
			}
			return flagrt.Value{}, false
		}
		row, err := scanRow(closer.rows, cols, boolish)
		if err != nil {
			done = true
			closer.close()
			throwErr("query", err)
		}
		return row, true
	}
}

func runQuery(handle, text, params, timeout, into flagrt.Value) flagrt.Value {
	c := takeConn(handle, "query")
	sqlText := requireString(text, "query")
	target := checkedInto(into, "query")
	ctx, cancel := callContext(timeout, "query")
	rows, err := queryer(c).QueryContext(ctx, sqlText, paramsOf(params, "query")...)
	if err != nil {
		cancel()
		throwErr("query", err)
	}
	cols, err := rows.Columns()
	if err != nil {
		_ = rows.Close()
		cancel()
		throwErr("query", err)
	}
	types, _ := rows.ColumnTypes()
	boolish := make([]bool, len(cols))
	for i := range cols {
		if i < len(types) && types[i] != nil {
			boolish[i] = boolColumn(types[i].DatabaseTypeName())
		}
	}
	closer := &rowsCloser{rows: rows, cancel: cancel}
	goruntime.SetFinalizer(closer, func(c *rowsCloser) { c.close() })
	return flagrt.EmitSeq(scanProducer(closer, cols, boolish), target)
}

func runQueryOne(handle, text, params, timeout flagrt.Value) flagrt.Value {
	seq := runQuery(handle, text, params, timeout, kwArray)
	if flagrt.Count(seq) == 0 {
		return flagrt.NilValue
	}
	return flagrt.Nth(seq, flagrt.NewLong(0))
}

func runExecute(handle, text, params, timeout flagrt.Value) flagrt.Value {
	c := takeConn(handle, "execute")
	sqlText := requireString(text, "execute")
	ctx, cancel := callContext(timeout, "execute")
	defer cancel()
	res, err := queryer(c).ExecContext(ctx, sqlText, paramsOf(params, "execute")...)
	if err != nil {
		throwErr("execute", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		n = 0
	}
	pairs := []flagrt.Value{kwRowsAffected, flagrt.NewLong(n)}
	if id, err := res.LastInsertId(); err == nil && id != 0 {
		pairs = append(pairs, kwID, flagrt.NewLong(id))
	}
	return flagrt.NewMap(pairs...)
}

func requireString(v flagrt.Value, op string) string {
	if !flagrt.Eq(flagrt.TypeOf(v), kwString) {
		throwDB(op, "expected a string")
	}
	return v.StringValue()
}

func adaptOpen(args ...flagrt.Value) flagrt.Value {
	if len(args) != 2 {
		throwDB("open", fmt.Sprintf("db/open expects 2 arguments, got %d", len(args)))
	}
	if !flagrt.Eq(args[0], kwSQLite) {
		throwDB("open", "only :sqlite is linked; import db.lib")
	}
	return openSQLite(requireString(args[1], "open"))
}

func adaptClose(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		throwDB("close", fmt.Sprintf("db/close expects 1 argument, got %d", len(args)))
	}
	c := takeConn(args[0], "close")
	id := flagrt.Get(args[0], kwID).Long()
	conns.Delete(id)
	if c.tx != nil {
		_ = c.tx.Rollback()
		return flagrt.NilValue
	}
	if c.db != nil {
		if err := c.db.Close(); err != nil {
			throwErr("close", err)
		}
	}
	return flagrt.NilValue
}

func adaptQuery(args ...flagrt.Value) flagrt.Value {
	if len(args) != 5 {
		throwDB("query", fmt.Sprintf("db/query expects 5 arguments, got %d", len(args)))
	}
	return runQuery(args[0], args[1], args[2], args[3], args[4])
}

func adaptQueryOne(args ...flagrt.Value) flagrt.Value {
	if len(args) != 4 {
		throwDB("query-one", fmt.Sprintf("db/query-one expects 4 arguments, got %d", len(args)))
	}
	return runQueryOne(args[0], args[1], args[2], args[3])
}

func adaptExecute(args ...flagrt.Value) flagrt.Value {
	if len(args) != 4 {
		throwDB("execute", fmt.Sprintf("db/execute expects 4 arguments, got %d", len(args)))
	}
	return runExecute(args[0], args[1], args[2], args[3])
}

func adaptBegin(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		throwDB("begin", fmt.Sprintf("db/begin expects 1 argument, got %d", len(args)))
	}
	c := takeConn(args[0], "begin")
	if c.tx != nil {
		throwDB("begin", "nested transactions are not supported")
	}
	tx, err := c.db.Begin()
	if err != nil {
		throwErr("begin", err)
	}
	return putConn(&conn{db: c.db, tx: tx})
}

func adaptCommit(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		throwDB("commit", fmt.Sprintf("db/commit expects 1 argument, got %d", len(args)))
	}
	c := takeConn(args[0], "commit")
	if c.tx == nil {
		throwDB("commit", "expected a transaction")
	}
	id := flagrt.Get(args[0], kwID).Long()
	conns.Delete(id)
	if err := c.tx.Commit(); err != nil {
		throwErr("commit", err)
	}
	return flagrt.NilValue
}

func adaptRollback(args ...flagrt.Value) flagrt.Value {
	if len(args) != 1 {
		throwDB("rollback", fmt.Sprintf("db/rollback expects 1 argument, got %d", len(args)))
	}
	c := takeConn(args[0], "rollback")
	if c.tx == nil {
		throwDB("rollback", "expected a transaction")
	}
	id := flagrt.Get(args[0], kwID).Long()
	conns.Delete(id)
	if err := c.tx.Rollback(); err != nil {
		throwErr("rollback", err)
	}
	return flagrt.NilValue
}

var (
	GoBind_db_Open     = flagrt.NewFunction(adaptOpen)
	GoBind_db_Close    = flagrt.NewFunction(adaptClose)
	GoBind_db_Query    = flagrt.NewFunction(adaptQuery)
	GoBind_db_QueryOne = flagrt.NewFunction(adaptQueryOne)
	GoBind_db_Execute  = flagrt.NewFunction(adaptExecute)
	GoBind_db_Begin    = flagrt.NewFunction(adaptBegin)
	GoBind_db_Commit   = flagrt.NewFunction(adaptCommit)
	GoBind_db_Rollback = flagrt.NewFunction(adaptRollback)
)
