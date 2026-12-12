package runtime

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unsafe"
)

type recordBox struct {
	value any
}

func NewRecord(v any) Value {
	if v == nil {
		panic("NewRecord expects a non-nil Go struct")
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
	box := &recordBox{value: v}
	return Value{impl: &recordImpl{box: box}}
}

func (v Value) recordBox() *recordBox {
	return asImpl[*recordImpl](v, "record Value expected").box
}

func GoStruct[T any](v Value) T {
	rec, ok := v.recordBox().value.(T)
	if !ok {
		var zero T
		panic(fmt.Sprintf("record is %T, not %T", v.recordBox().value, zero))
	}
	return rec
}

func recordFieldValue(coll Value, key Value) (Value, bool) {
	name, ok := recordKeyName(key)
	if !ok {
		return NilValue, false
	}
	rv := reflect.ValueOf(coll.recordBox().value)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return NilValue, false
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return NilValue, false
	}
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		field := rt.Field(i)
		if recordFieldFlagName(field) != name {
			continue
		}
		return goValueToRecordField(rv.Field(i)), true
	}
	return NilValue, false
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

func formatRecordStruct(rv reflect.Value) string {
	rv = derefRecordStruct(rv)
	if !rv.IsValid() || rv.Kind() != reflect.Struct {
		return "{}"
	}
	rt := rv.Type()
	var b strings.Builder
	b.WriteByte('{')
	written := 0
	for i := 0; i < rt.NumField(); i++ {
		fv := rv.Field(i)
		if !fv.CanInterface() {
			continue
		}
		if written > 0 {
			b.WriteString(", ")
		}
		b.WriteString(rt.Field(i).Name)
		b.WriteByte(':')
		b.WriteString(formatRecordField(fv))
		written++
	}
	b.WriteByte('}')
	return b.String()
}

func formatRecordField(fv reflect.Value) string {
	if fv.IsValid() && fv.Type() == valueType {
		return fv.Interface().(Value).String()
	}
	switch fv.Kind() {
	case reflect.String:
		return strconv.Quote(fv.String())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(fv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(fv.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(fv.Float(), 'g', -1, 64)
	case reflect.Bool:
		return strconv.FormatBool(fv.Bool())
	case reflect.Struct:
		return formatRecordStruct(fv)
	case reflect.Pointer:
		if fv.IsNil() {
			return "nil"
		}
		if fv.Elem().Kind() == reflect.Struct {
			return formatRecordStruct(fv)
		}
	}
	if fv.IsValid() && fv.Type() == valueType {
		return fv.Interface().(Value).String()
	}
	if fv.CanInterface() {
		return fmt.Sprint(fv.Interface())
	}
	return ""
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
	box := v.recordBox()
	decl := recordDeclaration(box.value)
	name := ""
	if rv := derefRecordStruct(reflect.ValueOf(box.value)); rv.IsValid() {
		name = rv.Type().Name()
	}
	return DocInfo{Name: name, Doc: decl, Source: decl}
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

type recordImpl struct {
	defaultImpl
	box *recordBox
}

func (recordImpl) hashImpl(v Value) uint64 {
	return hashPointer(hashSeedRecord, uintptr(unsafe.Pointer(v.recordBox())))
}
func (recordImpl) typ(Value) Value { return typeRecord }
func (recordImpl) String(v Value) string {
	return formatRecordStruct(reflect.ValueOf(v.recordBox().value))
}
func (recordImpl) assoc(v Value, entries ...Value) Value {
	if len(entries)%2 != 0 {
		panic("assoc expects key/value pairs")
	}
	src := reflect.ValueOf(v.recordBox().value)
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
	for i := 0; i < len(entries); i += 2 {
		name, ok := recordKeyName(entries[i])
		if !ok {
			panic("record assoc expects keyword keys")
		}
		field, found := recordFieldByName(dst, name)
		if !found {
			panic(fmt.Sprintf("unknown record field :%s", name))
		}
		setRecordField(field, entries[i+1])
	}
	if wasPtr {
		return NewRecord(dstPtr.Interface())
	}
	return NewRecord(dst.Interface())
}
func (recordImpl) get(v Value, key Value, missing Value) Value {
	if value, ok := recordFieldValue(v, key); ok {
		return value
	}
	return missing
}
func (recordImpl) contains(v Value, key Value) bool {
	_, ok := recordFieldValue(v, key)
	return ok
}
func (recordImpl) find(v Value, key Value) Value {
	value, ok := recordFieldValue(v, key)
	return findEntry(key, value, ok)
}
func (recordImpl) apply(v Value, args ...Value) Value {
	return lookupApply(v, args, "map")
}
