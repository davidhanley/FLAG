package burp

import (
	"fmt"
	"html"
	"io"
	"reflect"
	"sort"
	"strings"
)

// RawHTML marks trusted HTML content that should not be escaped.
type RawHTML string

// Raw marks trusted HTML content that should not be escaped.
func Raw(s string) RawHTML { return RawHTML(s) }

// Escape escapes a string for HTML text context.
func Escape(s string) string { return html.EscapeString(s) }

// Html renders one or more hiccup-style nodes to HTML.
//
// Optional writer arity: when the first argument implements io.Writer,
// output is streamed into that writer and Html returns an empty string.
func Html(nodes ...any) string {
	if writer, rest, ok := splitWriterArity(nodes); ok {
		renderNodes(writer, rest)
		return ""
	}

	var out strings.Builder
	renderNodes(&out, nodes)
	return out.String()
}

// Html5 renders one or more nodes prefixed with <!DOCTYPE html>.
//
// Optional writer arity: when the first argument implements io.Writer,
// output is streamed into that writer and Html5 returns an empty string.
func Html5(nodes ...any) string {
	if writer, rest, ok := splitWriterArity(nodes); ok {
		writeString(writer, "<!DOCTYPE html>")
		renderHTML5Body(writer, rest)
		return ""
	}

	var out strings.Builder
	out.WriteString("<!DOCTYPE html>")
	renderHTML5Body(&out, nodes)
	return out.String()
}

func renderHTML5Body(out io.Writer, nodes []any) {
	if len(nodes) > 0 && isAttrMap(nodes[0]) {
		htmlNode := make([]any, 0, len(nodes)+1)
		htmlNode = append(htmlNode, "html", nodes[0])
		htmlNode = append(htmlNode, nodes[1:]...)
		renderNode(out, htmlNode)
		return
	}
	renderNodes(out, nodes)
}

func splitWriterArity(nodes []any) (io.Writer, []any, bool) {
	if len(nodes) == 0 {
		return nil, nil, false
	}
	writer, ok := nodes[0].(io.Writer)
	if !ok {
		return nil, nil, false
	}
	return writer, nodes[1:], true
}

func renderNodes(out io.Writer, nodes []any) {
	for _, n := range nodes {
		renderNode(out, n)
	}
}

func renderNode(out io.Writer, node any) {
	if node == nil {
		return
	}

	switch v := node.(type) {
	case RawHTML:
		writeString(out, string(v))
	case string:
		writeString(out, Escape(v))
	case fmt.Stringer:
		writeString(out, Escape(v.String()))
	case []any:
		renderElement(out, v)
	default:
		rv := reflect.ValueOf(node)
		if !rv.IsValid() {
			return
		}
		switch rv.Kind() {
		case reflect.Slice, reflect.Array:
			items := anySlice(rv)
			if len(items) == 0 {
				return
			}
			if _, ok := items[0].(string); ok {
				renderElement(out, items)
			} else {
				for _, item := range items {
					renderNode(out, item)
				}
			}
		default:
			renderReflectValue(out, rv)
		}
	}
}

func renderReflectValue(out io.Writer, rv reflect.Value) {
	switch rv.Kind() {
	case reflect.String:
		writeString(out, Escape(rv.String()))
	case reflect.Bool:
		if rv.Bool() {
			writeString(out, "true")
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		writeString(out, fmt.Sprintf("%d", rv.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		writeString(out, fmt.Sprintf("%d", rv.Uint()))
	case reflect.Float32, reflect.Float64:
		writeString(out, fmt.Sprintf("%v", rv.Float()))
	case reflect.Map:
		writeString(out, Escape(fmt.Sprint(rv.Interface())))
	default:
		writeString(out, Escape(fmt.Sprint(rv.Interface())))
	}
}

type tagSpec struct {
	name    string
	id      string
	classes []string
}

func parseTag(token string) tagSpec {
	spec := tagSpec{name: "div"}
	if token == "" {
		return spec
	}
	token = strings.TrimPrefix(token, ":")
	if token == "" {
		return spec
	}
	if token[0] == '#' || token[0] == '.' {
		parseTagSuffix(token, &spec)
		return spec
	}
	first := strings.IndexAny(token, "#.")
	if first == -1 {
		spec.name = token
		return spec
	}
	spec.name = token[:first]
	parseTagSuffix(token[first:], &spec)
	return spec
}

func parseTagSuffix(s string, spec *tagSpec) {
	i := 0
	for i < len(s) {
		switch s[i] {
		case '#':
			j := i + 1
			for j < len(s) && s[j] != '#' && s[j] != '.' {
				j++
			}
			if j > i+1 {
				spec.id = s[i+1 : j]
			}
			i = j
		case '.':
			j := i + 1
			for j < len(s) && s[j] != '#' && s[j] != '.' {
				j++
			}
			if j > i+1 {
				spec.classes = append(spec.classes, s[i+1:j])
			}
			i = j
		default:
			i++
		}
	}
}

func renderElement(out io.Writer, items []any) {
	if len(items) == 0 {
		return
	}
	tag, ok := items[0].(string)
	if !ok {
		for _, it := range items {
			renderNode(out, it)
		}
		return
	}

	spec := parseTag(tag)
	start := 1

	var attrs map[string]any
	if start < len(items) && isAttrMap(items[start]) {
		attrs = normalizedAttrMap(items[start])
		start++
	} else {
		attrs = map[string]any{}
	}

	if id, ok := attrs["id"]; ok {
		if idText, ok := attrValueText(id); ok {
			spec.id = idText
		} else {
			spec.id = ""
		}
		delete(attrs, "id")
	}

	classes := make([]string, 0, len(spec.classes)+2)
	classes = append(classes, spec.classes...)
	if classAttr, ok := attrs["class"]; ok {
		classes = append(classes, classList(classAttr)...)
		delete(attrs, "class")
	}

	writeString(out, "<")
	writeString(out, spec.name)

	if spec.id != "" {
		writeString(out, ` id="`)
		writeString(out, Escape(spec.id))
		writeString(out, `"`)
	}
	if len(classes) > 0 {
		writeString(out, ` class="`)
		writeString(out, Escape(strings.Join(classes, " ")))
		writeString(out, `"`)
	}
	renderAttrs(out, attrs)

	if isVoidTag(spec.name) {
		writeString(out, ">")
		return
	}

	writeString(out, ">")
	for i := start; i < len(items); i++ {
		renderNode(out, items[i])
	}
	writeString(out, "</")
	writeString(out, spec.name)
	writeString(out, ">")
}

func isAttrMap(v any) bool {
	if v == nil {
		return false
	}
	switch v.(type) {
	case map[string]any, map[any]any:
		return true
	}
	rv := reflect.ValueOf(v)
	return rv.IsValid() && rv.Kind() == reflect.Map
}

func normalizedAttrMap(raw any) map[string]any {
	out := map[string]any{}
	if raw == nil {
		return out
	}
	switch m := raw.(type) {
	case map[string]any:
		for k, v := range m {
			out[normalizeAttrName(k)] = v
		}
		return out
	case map[any]any:
		for k, v := range m {
			out[normalizeAttrName(fmt.Sprint(k))] = v
		}
		return out
	}

	rv := reflect.ValueOf(raw)
	if !rv.IsValid() || rv.Kind() != reflect.Map {
		return out
	}
	iter := rv.MapRange()
	for iter.Next() {
		out[normalizeAttrName(fmt.Sprint(iter.Key().Interface()))] = iter.Value().Interface()
	}
	return out
}

func normalizeAttrName(raw string) string {
	key := strings.TrimSpace(raw)
	if strings.HasPrefix(key, ":") {
		key = key[1:]
	}
	return key
}

func classList(v any) []string {
	text, ok := attrValueText(v)
	if !ok {
		return nil
	}
	parts := strings.Fields(text)
	if len(parts) == 0 {
		return nil
	}
	return parts
}

func attrValueText(v any) (string, bool) {
	if v == nil {
		return "", false
	}
	switch value := v.(type) {
	case string:
		return value, true
	case fmt.Stringer:
		return value.String(), true
	case bool:
		if value {
			return "true", true
		}
		return "", false
	case []string:
		return strings.Join(value, " "), true
	case []any:
		parts := make([]string, 0, len(value))
		for _, item := range value {
			if item == nil {
				continue
			}
			parts = append(parts, fmt.Sprint(item))
		}
		if len(parts) == 0 {
			return "", false
		}
		return strings.Join(parts, " "), true
	}

	rv := reflect.ValueOf(v)
	if !rv.IsValid() {
		return "", false
	}
	if rv.Kind() == reflect.Bool {
		if rv.Bool() {
			return "true", true
		}
		return "", false
	}
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		parts := make([]string, 0, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			item := rv.Index(i)
			if item.IsValid() && item.Kind() == reflect.Interface && !item.IsNil() {
				item = item.Elem()
			}
			if !item.IsValid() {
				continue
			}
			parts = append(parts, fmt.Sprint(item.Interface()))
		}
		if len(parts) == 0 {
			return "", false
		}
		return strings.Join(parts, " "), true
	}

	return fmt.Sprint(v), true
}

func styleText(v any) (string, bool) {
	if v == nil {
		return "", false
	}
	m := normalizedAttrMap(v)
	if len(m) == 0 {
		return "", false
	}
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		value := m[key]
		if value == nil {
			continue
		}
		if b, ok := value.(bool); ok && !b {
			continue
		}
		text, ok := attrValueText(value)
		if !ok || text == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s: %s", key, text))
	}
	if len(parts) == 0 {
		return "", false
	}
	return strings.Join(parts, "; "), true
}

func renderAttrs(out io.Writer, attrs map[string]any) {
	if len(attrs) == 0 {
		return
	}

	keys := make([]string, 0, len(attrs))
	for key := range attrs {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		value := attrs[key]
		if value == nil {
			continue
		}
		if b, ok := value.(bool); ok {
			if b {
				writeString(out, " ")
				writeString(out, key)
			}
			continue
		}
		if key == "style" {
			if style, ok := styleText(value); ok {
				writeAttr(out, key, style)
			}
			continue
		}
		text, ok := attrValueText(value)
		if !ok {
			continue
		}
		writeAttr(out, key, text)
	}
}

func writeAttr(out io.Writer, key, value string) {
	writeString(out, " ")
	writeString(out, key)
	writeString(out, `="`)
	writeString(out, Escape(value))
	writeString(out, `"`)
}

func writeString(out io.Writer, value string) {
	_, _ = io.WriteString(out, value)
}

func anySlice(rv reflect.Value) []any {
	n := rv.Len()
	out := make([]any, n)
	for i := 0; i < n; i++ {
		out[i] = rv.Index(i).Interface()
	}
	return out
}

func isVoidTag(tag string) bool {
	switch strings.ToLower(tag) {
	case "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr":
		return true
	default:
		return false
	}
}
