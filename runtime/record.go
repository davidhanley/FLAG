package runtime

import (
	"fmt"
	"reflect"
	"strings"
	"unsafe"
)

// RecordAccess is implemented by compiler-generated defrecord structs.
// Field lookup is a name switch, not reflection. NewRecord of a plain Go
// struct uses a reflection adapter so FFI records keep working.
type RecordAccess interface {
	RecordTypeName() string
	RecordFieldNames() []string
	RecordGoFieldNames() []string
	RecordDoc() string
	RecordGet(name string) (Value, bool)
	RecordWith(name string, v Value) (any, bool)
}

type recordBox struct {
	value any
}

func NewRecord(v any) Value {
	if v == nil {
		panic("NewRecord expects a non-nil Go struct")
	}
	if _, ok := v.(RecordAccess); ok {
		return Value{impl: &recordImpl{box: &recordBox{value: v}}}
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			panic("NewRecord expects a non-nil Go struct")
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		panic("NewRecord expects a Go struct")
	}
	return Value{impl: &recordImpl{box: &recordBox{value: v}}}
}

func (v Value) recordBox() *recordBox {
	return asImpl[*recordImpl](v, "record Value expected").box
}

func recordAccessOf(v Value) RecordAccess {
	raw := v.recordBox().value
	if a, ok := raw.(RecordAccess); ok {
		return a
	}
	return reflectedRecord{raw: raw}
}

func GoStruct[T any](v Value) T {
	rec, ok := v.recordBox().value.(T)
	if !ok {
		var zero T
		panic(fmt.Sprintf("record is %T, not %T", v.recordBox().value, zero))
	}
	return rec
}

func recordKeyName(key Value) (string, bool) {
	if !isType[*symbolImpl](key) {
		return "", false
	}
	sym := key.SymbolObject()
	if !sym.IsKeyword {
		return "", false
	}
	return sym.Name, true
}

func recordFieldFlagName(field reflect.StructField) string {
	if tag := field.Tag.Get("flag"); tag != "" {
		return tag
	}
	return field.Name
}

func derefRecordStruct(rv reflect.Value) reflect.Value {
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return reflect.Value{}
		}
		rv = rv.Elem()
	}
	return rv
}

func recordFieldHint(t reflect.Type) string {
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "int"
	case reflect.Float32, reflect.Float64:
		return "float"
	case reflect.Bool:
		return "bool"
	default:
		return ""
	}
}

func recordDeclaration(v any) string {
	rv := derefRecordStruct(reflect.ValueOf(v))
	if !rv.IsValid() || rv.Kind() != reflect.Struct {
		return "(defrecord)"
	}
	rt := rv.Type()
	name := rt.Name()
	if name == "" {
		name = "record"
	}
	var b strings.Builder
	b.WriteString("(defrecord ")
	b.WriteString(name)
	b.WriteString(" [")
	written := 0
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		if !rv.Field(i).CanInterface() {
			continue
		}
		if written > 0 {
			b.WriteByte(' ')
		}
		if hint := recordFieldHint(field.Type); hint != "" {
			b.WriteByte('^')
			b.WriteString(hint)
			b.WriteByte(' ')
		}
		b.WriteString(recordFieldFlagName(field))
		written++
	}
	b.WriteString("])")
	return b.String()
}

func recordDocInfo(v Value) DocInfo {
	access := recordAccessOf(v)
	return DocInfo{Name: access.RecordTypeName(), Doc: access.RecordDoc(), Source: access.RecordDoc()}
}

func recordFieldByName(rv reflect.Value, name string) (reflect.Value, bool) {
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		if recordFieldFlagName(rt.Field(i)) == name {
			return rv.Field(i), true
		}
	}
	return reflect.Value{}, false
}

func setRecordField(field reflect.Value, v Value) {
	if !field.IsValid() || !field.CanSet() {
		panic("cannot set record field")
	}
	switch field.Kind() {
	case reflect.String:
		field.SetString(RequireString(v))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		field.SetInt(RequireLong(v))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		n := RequireLong(v)
		if n < 0 {
			panic(fmt.Sprintf("expected non-negative integer, got %s", v.String()))
		}
		field.SetUint(uint64(n))
	case reflect.Float32, reflect.Float64:
		field.SetFloat(RequireDouble(v))
	case reflect.Bool:
		field.SetBool(RequireBool(v))
	default:
		if field.Type() == valueType {
			field.Set(reflect.ValueOf(v))
			return
		}
		panic(fmt.Sprintf("unsupported record field type %s", field.Type()))
	}
}

func RequireString(v Value) string {
	if !isType[*stringImpl](v) {
		panic(fmt.Sprintf("expected string, got %s", v.String()))
	}
	return v.StringValue()
}

func RequireLong(v Value) int64 {
	if !isType[longImpl](v) {
		panic(fmt.Sprintf("expected integer, got %s", v.String()))
	}
	return v.Long()
}

func RequireDouble(v Value) float64 {
	if !isType[doubleImpl](v) {
		panic(fmt.Sprintf("expected double, got %s", v.String()))
	}
	return v.Double()
}

func RequireBool(v Value) bool {
	if !isType[boolImpl](v) {
		panic(fmt.Sprintf("expected boolean, got %s", v.String()))
	}
	return v.Bool()
}

func goValueToRecordField(field reflect.Value) Value {
	if !field.IsValid() {
		return NilValue
	}
	switch field.Kind() {
	case reflect.String:
		return NewString(field.String())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return NewLong(field.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return NewLong(int64(field.Uint()))
	case reflect.Float32, reflect.Float64:
		return NewDouble(field.Float())
	case reflect.Bool:
		return NewBool(field.Bool())
	default:
		if field.Type() == valueType {
			return field.Interface().(Value)
		}
		if field.CanInterface() {
			return NewRecord(field.Interface())
		}
		return NilValue
	}
}

func recordToMap(r RecordAccess) Value {
	names := r.RecordFieldNames()
	kvs := make([]Value, 0, len(names)*2)
	for _, name := range names {
		val, _ := r.RecordGet(name)
		kvs = append(kvs, NewKeyword(name), val)
	}
	return NewMap(kvs...)
}

func recordMapEntries(r RecordAccess) []MapEntry {
	names := r.RecordFieldNames()
	out := make([]MapEntry, len(names))
	for i, name := range names {
		val, _ := r.RecordGet(name)
		out[i] = MapEntry{Key: NewKeyword(name), Value: val}
	}
	return out
}

func formatRecordAccess(r RecordAccess) string {
	names := r.RecordFieldNames()
	goNames := r.RecordGoFieldNames()
	n := len(names)
	if len(goNames) < n {
		n = len(goNames)
	}
	var b strings.Builder
	b.WriteByte('{')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(goNames[i])
		b.WriteByte(':')
		val, ok := r.RecordGet(names[i])
		if !ok {
			b.WriteString("nil")
			continue
		}
		b.WriteString(val.String())
	}
	b.WriteByte('}')
	return b.String()
}

type recordImpl struct {
	defaultImpl
	box *recordBox
}

func (recordImpl) hashImpl(v Value) uint64 {
	return hashPointer(hashSeedRecord, uintptr(unsafe.Pointer(v.recordBox())))
}
func (recordImpl) typ(Value) Value { return typeRecord }
func (recordImpl) String(v Value) string {
	return formatRecordAccess(recordAccessOf(v))
}
func (recordImpl) assoc(v Value, entries ...Value) Value {
	if len(entries)%2 != 0 {
		panic("assoc expects key/value pairs")
	}
	raw := v.recordBox().value
	cur := recordAccessOf(v)
	for i := 0; i < len(entries); i += 2 {
		name, ok := recordKeyName(entries[i])
		if ok {
			next, found := cur.RecordWith(name, entries[i+1])
			if found {
				raw = next
				if a, ok := next.(RecordAccess); ok {
					cur = a
				} else {
					cur = reflectedRecord{raw: next}
				}
				continue
			}
		}
		return Assoc(recordToMap(cur), entries[i:]...)
	}
	return NewRecord(raw)
}
func (recordImpl) dissoc(v Value, keys ...Value) Value {
	cur := recordAccessOf(v)
	for _, key := range keys {
		name, ok := recordKeyName(key)
		if !ok {
			continue
		}
		if _, found := cur.RecordGet(name); found {
			return Dissoc(recordToMap(cur), keys...)
		}
	}
	return v
}
func (recordImpl) get(v Value, key Value, missing Value) Value {
	name, ok := recordKeyName(key)
	if !ok {
		return missing
	}
	if value, found := recordAccessOf(v).RecordGet(name); found {
		return value
	}
	return missing
}
func (recordImpl) contains(v Value, key Value) bool {
	name, ok := recordKeyName(key)
	if !ok {
		return false
	}
	_, found := recordAccessOf(v).RecordGet(name)
	return found
}
func (recordImpl) find(v Value, key Value) Value {
	name, ok := recordKeyName(key)
	if !ok {
		return findEntry(key, NilValue, false)
	}
	value, found := recordAccessOf(v).RecordGet(name)
	return findEntry(key, value, found)
}
func (recordImpl) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
func (recordImpl) keys(v Value) Value {
	return mapEntryKeys(recordMapEntries(recordAccessOf(v)))
}
func (recordImpl) vals(v Value) Value {
	return mapEntryVals(recordMapEntries(recordAccessOf(v)))
}
func (recordImpl) count(v Value) int {
	return len(recordAccessOf(v).RecordFieldNames())
}
func (recordImpl) isEmpty(v Value) bool {
	return len(recordAccessOf(v).RecordFieldNames()) == 0
}
func (recordImpl) notEmpty(v Value) Value {
	return notEmptyIf(v, len(recordAccessOf(v).RecordFieldNames()) == 0)
}
func (recordImpl) seq(v Value) Value {
	if len(recordAccessOf(v).RecordFieldNames()) == 0 {
		return NilValue
	}
	return Seq(recordToMap(recordAccessOf(v)))
}
func (recordImpl) seqCursor(v Value) seqCursor {
	return mapEntriesSeqCursor(recordMapEntries(recordAccessOf(v)))
}
func (recordImpl) conj(v Value, entries ...Value) Value {
	cur := v
	for _, entry := range entries {
		if isMap(entry) {
			pairs := unsortedMapEntries(entry)
			kvs := make([]Value, 0, len(pairs)*2)
			for _, e := range pairs {
				kvs = append(kvs, e.Key, e.Value)
			}
			cur = Assoc(cur, kvs...)
			continue
		}
		key, val := conjMapEntry(entry)
		cur = Assoc(cur, key, val)
	}
	return cur
}

type reflectedRecord struct {
	raw any
}

func (r reflectedRecord) structValue() reflect.Value {
	return derefRecordStruct(reflect.ValueOf(r.raw))
}

func (r reflectedRecord) RecordTypeName() string {
	rv := r.structValue()
	if !rv.IsValid() {
		return ""
	}
	name := rv.Type().Name()
	if name == "" {
		return "record"
	}
	return name
}

func (r reflectedRecord) RecordFieldNames() []string {
	rv := r.structValue()
	if !rv.IsValid() || rv.Kind() != reflect.Struct {
		return nil
	}
	rt := rv.Type()
	out := make([]string, 0, rt.NumField())
	for i := 0; i < rt.NumField(); i++ {
		if !rv.Field(i).CanInterface() {
			continue
		}
		out = append(out, recordFieldFlagName(rt.Field(i)))
	}
	return out
}

func (r reflectedRecord) RecordGoFieldNames() []string {
	rv := r.structValue()
	if !rv.IsValid() || rv.Kind() != reflect.Struct {
		return nil
	}
	rt := rv.Type()
	out := make([]string, 0, rt.NumField())
	for i := 0; i < rt.NumField(); i++ {
		if !rv.Field(i).CanInterface() {
			continue
		}
		out = append(out, rt.Field(i).Name)
	}
	return out
}

func (r reflectedRecord) RecordDoc() string {
	return recordDeclaration(r.raw)
}

func (r reflectedRecord) RecordGet(name string) (Value, bool) {
	rv := r.structValue()
	if !rv.IsValid() || rv.Kind() != reflect.Struct {
		return NilValue, false
	}
	field, found := recordFieldByName(rv, name)
	if !found {
		return NilValue, false
	}
	return goValueToRecordField(field), true
}

func (r reflectedRecord) RecordWith(name string, v Value) (any, bool) {
	src := reflect.ValueOf(r.raw)
	wasPtr := false
	if src.Kind() == reflect.Pointer {
		if src.IsNil() {
			panic("assoc expects a non-nil record")
		}
		wasPtr = true
		src = src.Elem()
	}
	if src.Kind() != reflect.Struct {
		panic("assoc expects a record")
	}
	dstPtr := reflect.New(src.Type())
	dst := dstPtr.Elem()
	dst.Set(src)
	field, found := recordFieldByName(dst, name)
	if !found {
		return r.raw, false
	}
	setRecordField(field, v)
	if wasPtr {
		return dstPtr.Interface(), true
	}
	return dst.Interface(), true
}
