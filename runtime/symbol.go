package runtime

import "sync"

type SymbolObject struct {
	Name      string
	IsKeyword bool
}

type symbolImpl struct {
	defaultImpl
	obj *SymbolObject
}

var (
	internedKeywords sync.Map // string -> Value
	internedSymbols  sync.Map
)

func internIdent(table *sync.Map, name string, keyword bool) Value {
	if existing, ok := table.Load(name); ok {
		return existing.(Value)
	}
	impl := &symbolImpl{obj: &SymbolObject{Name: name, IsKeyword: keyword}}
	v := Value{impl: impl}
	impl.hashCache = impl.hashImpl(v) | 1
	actual, _ := table.LoadOrStore(name, v)
	return actual.(Value)
}

func NewSymbol(name string) Value {
	return internIdent(&internedSymbols, name, false)
}

func NewKeyword(name string) Value {
	return internIdent(&internedKeywords, name, true)
}

// KeywordGet is (:kw coll). Direct, non-variadic map lookup for compiled
// keyword invokes. Array-maps identity-scan interned keyword impls (Clojure
// PersistentArrayMap.valAt for Keyword).
func KeywordGet(coll, kw Value) Value {
	switch coll.impl.(type) {
	case *litMap0:
		return NilValue
	case *litMap1:
		return KeywordGetLit1(coll, kw)
	case *litMap2:
		return KeywordGetLit2(coll, kw)
	case *litMap3:
		return KeywordGetLit3(coll, kw)
	case *litMap4:
		return KeywordGetLit4(coll, kw)
	case *litMap5:
		return KeywordGetLit5(coll, kw)
	case *litMap6:
		return KeywordGetLit6(coll, kw)
	case *litMap7:
		return KeywordGetLit7(coll, kw)
	case *arrayMapImpl:
		return arrayMapKeywordGet(coll.impl.(*arrayMapImpl), kw, NilValue)
	default:
		return keywordGetSlow(coll, kw, NilValue)
	}
}

// KeywordGetDefault is (:kw coll missing).
func KeywordGetDefault(coll, kw, missing Value) Value {
	switch coll.impl.(type) {
	case *litMap0:
		return missing
	case *litMap1:
		return keywordGetLit1(coll, kw, missing)
	case *litMap2:
		return keywordGetLit2(coll, kw, missing)
	case *litMap3:
		return keywordGetLit3(coll, kw, missing)
	case *litMap4:
		return keywordGetLit4(coll, kw, missing)
	case *litMap5:
		return keywordGetLit5(coll, kw, missing)
	case *litMap6:
		return keywordGetLit6(coll, kw, missing)
	case *litMap7:
		return keywordGetLit7(coll, kw, missing)
	case *arrayMapImpl:
		return arrayMapKeywordGet(coll.impl.(*arrayMapImpl), kw, missing)
	default:
		return keywordGetSlow(coll, kw, missing)
	}
}

// KeywordGetLitN is the inlinable lookup for a value just built by NewMapLitN.
// The compiler emits it only for that pair, so the type assert cannot fail on
// well-formed output. Each function stays under Go's inline budget, which is
// what lets a discarded literal stay on the stack.
func KeywordGetLit0(Value, Value) Value { return NilValue }

func KeywordGetLit1(coll, kw Value) Value {
	return keywordGetLit1(coll, kw, NilValue)
}

func KeywordGetLit2(coll, kw Value) Value {
	return keywordGetLit2(coll, kw, NilValue)
}

func KeywordGetLit3(coll, kw Value) Value {
	return keywordGetLit3(coll, kw, NilValue)
}

func KeywordGetLit4(coll, kw Value) Value {
	return keywordGetLit4(coll, kw, NilValue)
}

func KeywordGetLit5(coll, kw Value) Value {
	return keywordGetLit5(coll, kw, NilValue)
}

func KeywordGetLit6(coll, kw Value) Value {
	return keywordGetLit6(coll, kw, NilValue)
}

func KeywordGetLit7(coll, kw Value) Value {
	return keywordGetLit7(coll, kw, NilValue)
}

func KeywordGetLit8(coll, kw Value) Value {
	return arrayMapKeywordGet(coll.impl.(*arrayMapImpl), kw, NilValue)
}

func keywordGetLit1(coll, kw, missing Value) Value {
	m := coll.impl.(*litMap1)
	if m.kvs[0].impl == kw.impl {
		return m.kvs[1]
	}
	return missing
}

func keywordGetLit2(coll, kw, missing Value) Value {
	m := coll.impl.(*litMap2)
	k := kw.impl
	if m.kvs[0].impl == k {
		return m.kvs[1]
	}
	if m.kvs[2].impl == k {
		return m.kvs[3]
	}
	return missing
}

func keywordGetLit3(coll, kw, missing Value) Value {
	m := coll.impl.(*litMap3)
	k := kw.impl
	for i := 0; i < 6; i += 2 {
		if m.kvs[i].impl == k {
			return m.kvs[i+1]
		}
	}
	return missing
}

func keywordGetLit4(coll, kw, missing Value) Value {
	m := coll.impl.(*litMap4)
	k := kw.impl
	for i := 0; i < 8; i += 2 {
		if m.kvs[i].impl == k {
			return m.kvs[i+1]
		}
	}
	return missing
}

func keywordGetLit5(coll, kw, missing Value) Value {
	m := coll.impl.(*litMap5)
	k := kw.impl
	for i := 0; i < 10; i += 2 {
		if m.kvs[i].impl == k {
			return m.kvs[i+1]
		}
	}
	return missing
}

func keywordGetLit6(coll, kw, missing Value) Value {
	m := coll.impl.(*litMap6)
	k := kw.impl
	for i := 0; i < 12; i += 2 {
		if m.kvs[i].impl == k {
			return m.kvs[i+1]
		}
	}
	return missing
}

func keywordGetLit7(coll, kw, missing Value) Value {
	m := coll.impl.(*litMap7)
	k := kw.impl
	for i := 0; i < 14; i += 2 {
		if m.kvs[i].impl == k {
			return m.kvs[i+1]
		}
	}
	return missing
}

//go:noinline
func keywordGetSlow(coll, kw, missing Value) Value {
	if kvs, ok := litPairs(coll); ok {
		return keywordGetPairs(kvs, kw, missing)
	}
	if m, ok := coll.impl.(*arrayMapImpl); ok {
		return arrayMapKeywordGet(m, kw, missing)
	}
	return fastGet(coll, kw, missing)
}

func arrayMapKeywordGet(m *arrayMapImpl, kw, missing Value) Value {
	kwImpl := kw.impl
	n := m.n
	for i := 0; i < n; i += 2 {
		if m.kvs[i].impl == kwImpl {
			return m.kvs[i+1]
		}
	}
	return missing
}

func (v Value) SymbolObject() *SymbolObject {
	return asImpl[*symbolImpl](v, "SymbolObject called on non-symbol Value").obj
}

func Symbol(arg any) Value {
	switch value := arg.(type) {
	case string:
		return NewSymbol(value)
	case Value:
		if s, ok := value.impl.asIdent(value); ok {
			return NewSymbol(s)
		}
		panic("symbol expects string or symbol")
	default:
		panic("symbol expects string or symbol")
	}
}

func Keyword(arg any) Value {
	switch value := arg.(type) {
	case string:
		return NewKeyword(value)
	case Value:
		if s, ok := value.impl.asIdent(value); ok {
			return NewKeyword(s)
		}
		panic("keyword expects string, symbol, or keyword")
	default:
		panic("keyword expects string, symbol, or keyword")
	}
}

func Name(arg any) string {
	switch value := arg.(type) {
	case string:
		return value
	case Value:
		return value.impl.name(value)
	case *SymbolObject:
		if value == nil {
			panic("name expects symbol or keyword")
		}
		return value.Name
	default:
		panic("name expects symbol or keyword")
	}
}

func (symbolImpl) hashImpl(v Value) uint64 {
	symbol := v.SymbolObject()
	seed := hashSeedSymbol
	if symbol.IsKeyword {
		seed = hashSeedKeyword
	}
	return mix(seed, hashBytes([]byte(symbol.Name)))
}
func (symbolImpl) eq(v Value, other Value) bool {
	if v.impl == other.impl {
		return true
	}
	if !isType[*symbolImpl](other) {
		return false
	}
	a := v.SymbolObject()
	b := other.SymbolObject()
	return a.IsKeyword == b.IsKeyword && a.Name == b.Name
}
func (symbolImpl) typ(v Value) Value {
	if v.SymbolObject().IsKeyword {
		return typeKeyword
	}
	return typeSymbol
}
func (symbolImpl) String(v Value) string {
	symbol := v.SymbolObject()
	if symbol.IsKeyword {
		return ":" + symbol.Name
	}
	return symbol.Name
}
func (symbolImpl) asString(v Value) string {
	return v.SymbolObject().Name
}
func (symbolImpl) asIdent(v Value) (string, bool) {
	return v.SymbolObject().Name, true
}
func (symbolImpl) name(v Value) string {
	return v.SymbolObject().Name
}
func (symbolImpl) toNative(v Value) any {
	symbol := v.SymbolObject()
	if symbol.IsKeyword {
		return ":" + symbol.Name
	}
	return symbol.Name
}
func (symbolImpl) toJSON(v Value) (any, error) {
	return symbolImpl{}.toNative(v), nil
}
func (symbolImpl) apply(v Value, args ...Value) Value {
	if !v.SymbolObject().IsKeyword {
		panic("call expects function, map, set, or keyword Value")
	}
	if len(args) != 1 && len(args) != 2 {
		panic("keyword invocation expects map and optional default")
	}
	if len(args) == 1 {
		return KeywordGet(args[0], v)
	}
	return KeywordGetDefault(args[0], v, args[1])
}
