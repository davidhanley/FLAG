package runtime

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
)

var (
	sourceCwd    = os.Getwd
	findMuseRoot = findMuseDirFromFile
)

type stacktraceImpl struct {
	defaultImpl
	raw string
}

// NewStacktrace boxes a captured Go stack dump.
func NewStacktrace(raw string) Value {
	return Value{impl: &stacktraceImpl{raw: raw}}
}

func (stacktraceImpl) hashImpl(v Value) uint64 {
	return mix(hashSeedStacktrace, hashBytes([]byte(v.impl.(*stacktraceImpl).raw)))
}

func (stacktraceImpl) typ(Value) Value { return typeStacktrace }

func (stacktraceImpl) String(Value) string {
	return "#<stacktrace>"
}

func (s stacktraceImpl) eq(v Value, other Value) bool {
	o, ok := other.impl.(*stacktraceImpl)
	if !ok {
		return false
	}
	return v.impl.(*stacktraceImpl).raw == o.raw
}

func stacktraceRaw(st Value) string {
	if IsNil(st) {
		return ""
	}
	if s, ok := st.impl.(*stacktraceImpl); ok {
		return s.raw
	}
	return panicStackOf(st)
}

func splitStackLines(raw string) []string {
	raw = strings.TrimSuffix(raw, "\n")
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

func isInternalStackFrame(line string) bool {
	return strings.HasPrefix(line, "runtime/debug.Stack(") ||
		strings.Contains(line, "/runtime.captureStack(") ||
		strings.HasPrefix(line, "flag-lang/runtime.captureStack(") ||
		strings.Contains(line, "/runtime.attachPanicStack(") ||
		strings.HasPrefix(line, "flag-lang/runtime.attachPanicStack(")
}

func stacktraceLines(raw string) []string {
	if flag := FormatFLAGStack(raw); len(flag) > 0 {
		return flag
	}
	all := splitStackLines(raw)
	out := make([]string, 0, len(all))
	skipFile := false
	for _, line := range all {
		if skipFile {
			skipFile = false
			if strings.HasPrefix(line, "\t") {
				continue
			}
		}
		if isInternalStackFrame(line) {
			skipFile = true
			continue
		}
		out = append(out, line)
	}
	return out
}

type parsedFrame struct {
	goFunc string
	file   string
	line   int
}

func isFLAGSource(file string) bool {
	return strings.HasSuffix(file, ".flag") || strings.HasSuffix(file, ".lib")
}

func goFuncBase(goFunc string) string {
	if i := strings.Index(goFunc, "("); i >= 0 {
		goFunc = goFunc[:i]
	}
	if i := strings.LastIndex(goFunc, "/"); i >= 0 {
		goFunc = goFunc[i+1:]
	}
	if i := strings.LastIndex(goFunc, "."); i >= 0 {
		goFunc = goFunc[i+1:]
	}
	return goFunc
}

func flagFuncName(goFunc string) string {
	name := goFuncBase(goFunc)
	if name == "" || name == "main" || strings.HasSuffix(name, "_variadic") {
		return ""
	}
	if i := strings.LastIndex(name, "_arity_"); i >= 0 {
		name = name[:i]
	}
	if name == "flag_main" {
		return "main"
	}
	if strings.HasPrefix(name, "prologue__") {
		name = strings.TrimPrefix(name, "prologue__")
	}
	if i := strings.Index(name, "__"); i >= 0 {
		name = name[:i] + "/" + name[i+2:]
	}
	return strings.ReplaceAll(name, "_", "-")
}

func splitFileLine(s string) (file string, line int, ok bool) {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, " +"); i >= 0 {
		s = s[:i]
	}
	col := strings.LastIndex(s, ":")
	if col <= 0 {
		return "", 0, false
	}
	n, err := strconv.Atoi(s[col+1:])
	if err != nil || n <= 0 {
		return "", 0, false
	}
	return s[:col], n, true
}

func parseGoStack(raw string) []parsedFrame {
	lines := splitStackLines(raw)
	var frames []parsedFrame
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if line == "" || strings.HasPrefix(line, "goroutine ") || strings.HasPrefix(line, "created by ") {
			continue
		}
		if strings.HasPrefix(line, "\t") {
			continue
		}
		fr := parsedFrame{goFunc: line}
		if i+1 < len(lines) && strings.HasPrefix(lines[i+1], "\t") {
			if file, n, ok := splitFileLine(lines[i+1]); ok {
				fr.file = file
				fr.line = n
				i++
			}
		}
		frames = append(frames, fr)
	}
	return frames
}

// FormatFLAGStack maps a Go panic dump to FLAG function/file/line frames.
func FormatFLAGStack(raw string) []string {
	var (
		out    []string
		goMain string
	)
	for _, fr := range parseGoStack(raw) {
		if !isFLAGSource(fr.file) {
			continue
		}
		base := goFuncBase(fr.goFunc)
		loc := fmt.Sprintf("%s:%d", RelFLAGPath(fr.file), fr.line)
		if base == "main" {
			goMain = "main\t" + loc
			continue
		}
		if strings.HasSuffix(base, "_variadic") {
			continue
		}
		name := flagFuncName(fr.goFunc)
		if name == "" {
			continue
		}
		out = append(out, name+"\t"+loc)
	}
	if len(out) == 0 && goMain != "" {
		return []string{goMain}
	}
	return out
}

func valueText(v Value) string {
	if IsNil(v) {
		return ""
	}
	if _, ok := v.impl.(*stringImpl); ok {
		return v.StringValue()
	}
	return v.String()
}

func relUnder(root, file string) (string, bool) {
	if root == "" || file == "" {
		return "", false
	}
	rel, err := filepath.Rel(root, file)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

func dirHasMuse(dir string) bool {
	if st, err := os.Stat(filepath.Join(dir, "project.muse")); err == nil && !st.IsDir() {
		return true
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*.muse"))
	return err == nil && len(matches) == 1
}

func findMuseDirFromFile(file string) string {
	dir := filepath.Dir(file)
	for {
		if dirHasMuse(dir) {
			return dir
		}
		next := filepath.Dir(dir)
		if next == dir {
			return ""
		}
		dir = next
	}
}

// RelFLAGPath makes a FLAG source path relative to the nearest .muse
// directory, or to the process working directory (compiler/run cwd).
func RelFLAGPath(file string) string {
	if file == "" || !filepath.IsAbs(file) {
		return filepath.ToSlash(file)
	}
	if root := findMuseRoot(file); root != "" {
		if rel, ok := relUnder(root, file); ok {
			return filepath.ToSlash(rel)
		}
	}
	cwd, err := sourceCwd()
	if err == nil {
		if rel, ok := relUnder(cwd, file); ok {
			return filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(file)
}

func panicMessage(r any) string {
	switch v := r.(type) {
	case Value:
		msg := ExMessage(v)
		if !IsNil(msg) {
			return valueText(msg)
		}
		return valueText(v)
	case string:
		return v
	default:
		return fmt.Sprint(r)
	}
}

// ExitOnPanic is deferred from generated main so uncaught panics print a
// FLAG-only stack (file, function, line) instead of a Go dump.
func ExitOnPanic() {
	r := recover()
	if r == nil {
		return
	}
	fmt.Fprintf(os.Stderr, "panic: %s\n\n", panicMessage(r))
	for _, line := range FormatFLAGStack(string(debug.Stack())) {
		fmt.Fprintln(os.Stderr, line)
	}
	os.Exit(1)
}

// ExStacktrace returns the stacktrace captured for a thrown value, or nil.
func ExStacktrace(ex Value) Value {
	if IsNil(ex) {
		return NilValue
	}
	if _, ok := ex.impl.(*stacktraceImpl); ok {
		return ex
	}
	raw := panicStackOf(ex)
	if raw == "" {
		return NilValue
	}
	return NewStacktrace(raw)
}

func frameDocInfo(name string) DocInfo {
	if info, ok := lookupNamed(name); ok {
		return info
	}
	return DocInfo{}
}

// StacktraceFrames returns FLAG frames as maps {:name :file :line :doc :source}.
func StacktraceFrames(st Value) Value {
	raw := stacktraceRaw(st)
	var out []Value
	for _, fr := range parseGoStack(raw) {
		if !isFLAGSource(fr.file) {
			continue
		}
		name := flagFuncName(fr.goFunc)
		info := frameDocInfo(name)
		out = append(out, NewMap(
			NewKeyword("name"), NewString(name),
			NewKeyword("file"), NewString(RelFLAGPath(fr.file)),
			NewKeyword("line"), NewLong(int64(fr.line)),
			NewKeyword("doc"), nilOrString(info.Doc),
			NewKeyword("source"), nilOrString(info.Source),
		))
	}
	return NewArray(out...)
}

// StacktraceToStrings returns a seq of stack frame line strings.
func StacktraceToStrings(st Value) Value {
	if !IsNil(st) {
		if _, ok := st.impl.(*stacktraceImpl); !ok {
			if panicStackOf(st) == "" {
				panic("stacktrace-to-strings expects a stacktrace")
			}
		}
	}
	lines := stacktraceLines(stacktraceRaw(st))
	vals := make([]Value, len(lines))
	for i, line := range lines {
		vals[i] = NewString(line)
	}
	return NewArray(vals...)
}

func printStackLine(dest Value, line string) {
	switch dest.impl.(type) {
	case *fileImpl:
		Write(dest, line+"\n")
	case *channelImpl:
		ChannelSend(dest, NewString(line))
	default:
		panic("print-stack-trace expects a file or channel")
	}
}

// PrintStackTrace writes stacktrace-to-strings of ex to a file or channel.
func PrintStackTrace(ex, dest Value) Value {
	switch dest.impl.(type) {
	case *fileImpl, *channelImpl:
	default:
		panic("print-stack-trace expects a file or channel")
	}
	lines := StacktraceToStrings(ExStacktrace(ex))
	n := Count(lines)
	for i := 0; i < n; i++ {
		printStackLine(dest, Nth(lines, NewLong(int64(i))).StringValue())
	}
	return NilValue
}
