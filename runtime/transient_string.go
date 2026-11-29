package runtime

import (
	"strings"
	"unicode/utf8"
	"unsafe"
)

const transientStringMinCap = 8

type transientStringData struct {
	b        strings.Builder
	runes    int
	editable bool
}

type transientStringImpl struct {
	defaultImpl
	data *transientStringData
}

func newTransientString(src string) Value {
	d := &transientStringData{runes: utf8.RuneCountInString(src), editable: true}
	n := len(src)
	if n < transientStringMinCap {
		n = transientStringMinCap
	}
	d.b.Grow(n)
	d.b.WriteString(src)
	return Value{impl: &transientStringImpl{data: d}}
}

func (d *transientStringData) ensureEditable() {
	if d == nil || !d.editable {
		panic("Transient used after persistent! call")
	}
}

func (d *transientStringData) conj(item Value) {
	d.ensureEditable()
	if !isType[*stringImpl](item) {
		panic("conj! on string transient expects string")
	}
	s := item.StringValue()
	d.b.WriteString(s)
	d.runes += utf8.RuneCountInString(s)
}

func (d *transientStringData) persistent() Value {
	d.ensureEditable()
	d.editable = false
	return NewString(d.b.String())
}

func (transientStringImpl) hashImpl(v Value) uint64 {
	return hashPointer(hashSeedTransient, uintptr(unsafe.Pointer(v.impl.(*transientStringImpl))))
}
func (transientStringImpl) typ(Value) Value     { return typeTransientString }
func (transientStringImpl) String(Value) string { return "#<transient-string>" }
func (t *transientStringImpl) count(Value) int {
	t.data.ensureEditable()
	return t.data.runes
}
func (t *transientStringImpl) seq(Value) Value {
	t.data.ensureEditable()
	panic("Don't know how to create seq from transient")
}
