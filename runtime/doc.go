package runtime

import (
	"reflect"
	"sort"
	"strings"
	"sync"
)

// DocInfo is documentation for a named def or a function pointer.
// It lives in side tables only, never on FunctionObject, so calls are unchanged.
type DocInfo struct {
	Name   string
	Doc    string
	File   string
	Line   int
	Source string
}

var (
	docsMu    sync.RWMutex
	namedDocs = map[string]DocInfo{}
	fnDocs    = map[uintptr]DocInfo{}
)

func fnPtr(fn func(args ...Value) Value) uintptr {
	return reflect.ValueOf(fn).Pointer()
}

func registerableName(name string) bool {
	return name != "" && name != "fn" && name != "#()"
}

func hasDocInfo(info DocInfo) bool {
	return info.Name != "" || info.Doc != "" || info.File != "" || info.Source != "" || info.Line != 0
}

func registerNamed(name string, info DocInfo) {
	if !registerableName(name) {
		return
	}
	docsMu.Lock()
	namedDocs[name] = info
	docsMu.Unlock()
}

func registerFnDoc(fn func(args ...Value) Value, info DocInfo) {
	if fn == nil || !hasDocInfo(info) {
		return
	}
	docsMu.Lock()
	fnDocs[fnPtr(fn)] = info
	docsMu.Unlock()
}

func lookupNamed(name string) (DocInfo, bool) {
	if name == "" {
		return DocInfo{}, false
	}
	docsMu.RLock()
	info, ok := namedDocs[name]
	docsMu.RUnlock()
	return info, ok
}

func lookupFnDoc(fn func(args ...Value) Value) (DocInfo, bool) {
	if fn == nil {
		return DocInfo{}, false
	}
	docsMu.RLock()
	info, ok := fnDocs[fnPtr(fn)]
	docsMu.RUnlock()
	return info, ok
}

func functionDocInfo(v Value) (DocInfo, bool) {
	f, ok := v.impl.(*functionImpl)
	if !ok {
		return DocInfo{}, false
	}
	return lookupFnDoc(f.obj.Fn)
}

func isPlainSymbol(v Value) bool {
	s, ok := v.impl.(*symbolImpl)
	return ok && !s.obj.IsKeyword
}

func docInfoOf(v Value, lookupName string) (DocInfo, bool) {
	if info, ok := functionDocInfo(v); ok {
		return info, true
	}
	if lookupName != "" {
		if info, ok := lookupNamed(lookupName); ok {
			return info, true
		}
	}
	if isPlainSymbol(v) {
		if info, ok := lookupNamed(v.SymbolObject().Name); ok {
			return info, true
		}
	}
	if _, ok := v.impl.(*recordImpl); ok {
		return recordDocInfo(v), true
	}
	return DocInfo{}, false
}

func nilOrString(s string) Value {
	if s == "" {
		return NilValue
	}
	return NewString(s)
}

func (info DocInfo) asMap() Value {
	return NewMap(
		NewKeyword("name"), NewString(info.Name),
		NewKeyword("doc"), nilOrString(info.Doc),
		NewKeyword("file"), NewString(info.File),
		NewKeyword("line"), NewLong(int64(info.Line)),
		NewKeyword("source"), nilOrString(info.Source),
	)
}

// RegisterDoc records documentation for a function pointer (when v is a
// function) and for name in the named registry. The value is returned unchanged.
func RegisterDoc(v Value, name, doc, file string, line int, source string) Value {
	info := DocInfo{Name: name, Doc: doc, File: file, Line: line, Source: source}
	if f, ok := v.impl.(*functionImpl); ok {
		registerFnDoc(f.obj.Fn, info)
	}
	registerNamed(name, info)
	return v
}

// NewFunctionWith is NewFunction plus RegisterDoc. Use NewFunction when there
// is no documentation so constructed values stay identical.
func NewFunctionWith(fn func(args ...Value) Value, name, doc, file string, line int, source string) Value {
	return RegisterDoc(NewFunction(fn), name, doc, file, line, source)
}

// DocOf returns the docstring of v, or of lookupName in the named registry.
func DocOf(v Value, lookupName string) Value {
	info, ok := docInfoOf(v, lookupName)
	if !ok || info.Doc == "" {
		return NilValue
	}
	return NewString(info.Doc)
}

// SourceOf returns stored FLAG source for v or lookupName.
func SourceOf(v Value, lookupName string) Value {
	info, ok := docInfoOf(v, lookupName)
	if !ok || info.Source == "" {
		return NilValue
	}
	return NewString(info.Source)
}

// DocInfoOf returns a map {:name :doc :file :line :source}, or nil.
func DocInfoOf(v Value, lookupName string) Value {
	info, ok := docInfoOf(v, lookupName)
	if !ok {
		return NilValue
	}
	return info.asMap()
}

func aproposNeedle(substr Value) string {
	if IsNil(substr) {
		return ""
	}
	if _, ok := substr.impl.(*stringImpl); ok {
		return strings.ToLower(substr.StringValue())
	}
	if name, ok := substr.impl.asIdent(substr); ok {
		return strings.ToLower(name)
	}
	return strings.ToLower(valueText(substr))
}

// Apropos returns a sorted array of interned names whose name or docstring
// contains substr (case-insensitive). Nil or empty substr lists every name.
func Apropos(substr Value) Value {
	needle := aproposNeedle(substr)
	docsMu.RLock()
	names := make([]string, 0, len(namedDocs))
	for name, info := range namedDocs {
		if needle == "" ||
			strings.Contains(strings.ToLower(name), needle) ||
			strings.Contains(strings.ToLower(info.Doc), needle) {
			names = append(names, name)
		}
	}
	docsMu.RUnlock()
	sort.Strings(names)
	vals := make([]Value, len(names))
	for i, name := range names {
		vals[i] = NewSymbol(name)
	}
	return NewArray(vals...)
}
