package repl

//go:generate go run flag-lang/internal/repl/symbolgen

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"flag-lang/internal/compiler"
	flagrt "flag-lang/runtime"

	"github.com/traefik/yaegi/interp"
	"github.com/traefik/yaegi/stdlib"
)

type Binding struct {
	FlagName string
	QualName string
	GoIdent  string
	Value    flagrt.Value
}

type RunOptions struct {
	Bindings []Binding
}

func Run(input io.Reader, output io.Writer) error {
	host, err := newHost(RunOptions{})
	if err != nil {
		return err
	}
	return host.runSession(input, output)
}

// RunProject runs a stdio REPL with project values bound in the same compiler
// and Yaegi instance.
func RunProject(input io.Reader, output io.Writer, opts RunOptions) error {
	host, err := newHost(opts)
	if err != nil {
		return err
	}
	return host.runSession(input, output)
}

// StartProject starts a TCP REPL server without taking over the application's
// stdin or preventing its main function from running.
func StartProject(opts RunOptions, port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("project REPL port must be between 1 and 65535")
	}
	host, err := newHost(opts)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return err
	}
	fmt.Fprintf(osStderr(), "flag-lang: application REPL listening on :%d\n", port)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_ = host.runSession(conn, conn)
			}()
		}
	}()
	return nil
}

var osStderr = func() io.Writer {
	return os.Stderr
}

type replHost struct {
	interp   *interp.Interpreter
	compiler *compiler.ReplCompiler
	counter  int
	mu       sync.Mutex
}

func newHost(opts RunOptions) (*replHost, error) {
	lineCompiler := compiler.NewReplCompiler()
	runtimeSyms := runtimeSymbols()
	exportSetups, err := bindExports(lineCompiler, runtimeSyms, opts.Bindings)
	if err != nil {
		return nil, err
	}

	i := interp.New(interp.Options{Stderr: io.Discard})
	i.Use(stdlib.Symbols)
	flagrt.RegisterGoSymbols(stdlib.Symbols)
	if err := i.Use(runtimeSyms); err != nil {
		return nil, fmt.Errorf("load runtime symbols: %w", err)
	}
	flagrt.RegisterGoSymbols(runtimeSyms)
	if _, err := i.Eval(`import flagrt "flagrt/flagrt"`); err != nil {
		return nil, fmt.Errorf("import runtime symbols: %w", err)
	}
	for _, setup := range exportSetups {
		if _, err := i.Eval(setup); err != nil {
			return nil, fmt.Errorf("bind project exports: %w", err)
		}
	}

	host := &replHost{interp: i, compiler: lineCompiler}
	if err := evalCompiled(i, io.Discard, lineCompiler.PrologueSetup(), &host.counter); err != nil {
		return nil, fmt.Errorf("load compiler prologue: %w", err)
	}
	return host, nil
}

func bindExports(lineCompiler *compiler.ReplCompiler, runtimeSyms map[string]map[string]reflect.Value, bindings []Binding) ([]string, error) {
	counts := map[string]int{}
	for _, binding := range bindings {
		counts[binding.FlagName]++
	}
	used := map[string]bool{}
	setups := []string{}
	for index, binding := range bindings {
		if binding.GoIdent == "" {
			return nil, fmt.Errorf("project binding %q has no Go identifier", binding.FlagName)
		}
		ident := fmt.Sprintf("FlagProject%d_%s", index, binding.GoIdent)
		if used[ident] {
			ident = fmt.Sprintf("%s%d", ident, index)
		}
		used[ident] = true
		hostName := fmt.Sprintf("ProjectExport%d", index)
		value := binding.Value
		runtimeSyms["flagrt/flagrt"][hostName] = reflect.ValueOf(func() flagrt.Value { return value })
		setups = append(setups, fmt.Sprintf("var %s = flagrt.%s()", ident, hostName))
		if binding.QualName != "" {
			if err := lineCompiler.BindHostName(binding.QualName, ident); err != nil {
				return nil, err
			}
		}
		if binding.FlagName != "" && counts[binding.FlagName] == 1 {
			if err := lineCompiler.BindHostName(binding.FlagName, ident); err != nil {
				return nil, err
			}
		}
	}
	return setups, nil
}

func (h *replHost) runSession(input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)
	var bufferedSource strings.Builder
	for {
		fmt.Fprint(output, "flag> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return err
			}
			return nil
		}

		raw := strings.TrimSuffix(scanner.Text(), "\r")
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if bufferedSource.Len() == 0 && strings.HasPrefix(line, ":") {
			h.mu.Lock()
			handled, err := runCommand(h.compiler, h.interp, output, raw, &h.counter)
			h.mu.Unlock()
			if err != nil {
				fmt.Fprintf(output, "error: %v\n", err)
			}
			if handled {
				if line == ":quit" || line == ":exit" {
					return nil
				}
				continue
			}
		}

		if bufferedSource.Len() > 0 {
			bufferedSource.WriteByte('\n')
		}
		bufferedSource.WriteString(raw)

		complete, err := replInputComplete(bufferedSource.String())
		if err != nil {
			fmt.Fprintf(output, "error: %v\n", err)
			bufferedSource.Reset()
			continue
		}
		if !complete {
			continue
		}

		source := bufferedSource.String()
		bufferedSource.Reset()

		h.mu.Lock()
		compiled, err := h.compiler.CompileLine(strings.TrimSpace(source))
		if err != nil {
			h.mu.Unlock()
			fmt.Fprintf(output, "error: %v\n", err)
			continue
		}
		if compiled.Setup == "" && compiled.ResultExpr == "" {
			h.mu.Unlock()
			continue
		}
		if err := evalCompiled(h.interp, output, compiled, &h.counter); err != nil {
			h.mu.Unlock()
			fmt.Fprintf(output, "error: %v\n", err)
			continue
		}
		h.mu.Unlock()
	}
}

func runCommand(lineCompiler *compiler.ReplCompiler, i *interp.Interpreter, output io.Writer, rawLine string, counter *int) (bool, error) {
	line := strings.TrimSpace(rawLine)
	switch {
	case line == ":quit" || line == ":exit":
		return true, nil
	case line == ":help":
		fmt.Fprintln(output, ":import <spec>  import a module or library into the REPL")
		fmt.Fprintln(output, ":load <path>    load and evaluate FLAG code from a file")
		fmt.Fprintln(output, ":quit           exit the REPL")
		return true, nil
	case strings.HasPrefix(line, ":import "):
		compiled, err := lineCompiler.ImportSpec(strings.TrimSpace(rawLine[len(":import "):]), "")
		if err != nil {
			return true, err
		}
		executeCompiledBatch(i, output, compiled, counter)
		return true, nil
	case line == ":import":
		return true, fmt.Errorf(":import expects a module spec")
	case strings.HasPrefix(line, ":load "):
		path, err := parseLoadPath(strings.TrimSpace(rawLine[len(":load "):]))
		if err != nil {
			return true, err
		}
		compiled, err := lineCompiler.LoadFile(path)
		if err != nil {
			return true, err
		}
		executeCompiledBatch(i, output, compiled, counter)
		return true, nil
	case line == ":load":
		return true, fmt.Errorf(":load expects a file path")
	default:
		return false, nil
	}
}

func executeCompiledBatch(i *interp.Interpreter, output io.Writer, compiled []compiler.ReplCompiled, counter *int) bool {
	for _, step := range compiled {
		if err := evalCompiled(i, output, step, counter); err != nil {
			fmt.Fprintf(output, "error: %v\n", err)
			return false
		}
	}
	return true
}

func evalCompiled(i *interp.Interpreter, output io.Writer, compiled compiler.ReplCompiled, counter *int) error {
	if compiled.Setup != "" {
		setupParts := strings.Split(compiled.Setup, ";;")
		for _, setupPart := range setupParts {
			setupPart = strings.TrimSpace(setupPart)
			if setupPart == "" {
				continue
			}
			if _, err := i.Eval(setupPart); err != nil {
				return err
			}
		}
	}
	if compiled.ResultExpr == "" {
		return nil
	}

	fnName := fmt.Sprintf("__flagEval%d", *counter)
	*counter = *counter + 1
	if _, err := i.Eval(fmt.Sprintf("func %s() any { return %s }", fnName, compiled.ResultExpr)); err != nil {
		return err
	}

	result, err := i.Eval(fnName + "()")
	if err != nil {
		return err
	}
	fmt.Fprintln(output, flagrt.Str(result.Interface()))
	return nil
}

func parseLoadPath(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("empty load path")
	}
	if !strings.HasPrefix(raw, "\"") {
		return raw, nil
	}
	unquoted, err := strconv.Unquote(raw)
	if err != nil {
		return "", err
	}
	return unquoted, nil
}

func replInputComplete(source string) (bool, error) {
	_, err := compiler.ParseFile(source)
	if err == nil {
		return true, nil
	}

	msg := err.Error()
	switch {
	case strings.Contains(msg, "missing closing"),
		strings.Contains(msg, "unterminated string literal"),
		strings.Contains(msg, "unexpected end of input"),
		strings.Contains(msg, "unexpected end after quote"),
		strings.Contains(msg, "unexpected end after #"):
		return false, nil
	default:
		return false, err
	}
}

func runtimeSymbols() map[string]map[string]reflect.Value {
	return map[string]map[string]reflect.Value{
		"flagrt/flagrt": generatedRuntimeSymbols(),
	}
}
