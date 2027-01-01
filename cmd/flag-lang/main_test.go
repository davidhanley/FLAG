package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"flag-lang/internal/compiler"
	"flag-lang/internal/repl"
)

func TestRunReplWithoutMuseUsesVanillaRepl(t *testing.T) {
	dir := t.TempDir()
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)
	closedStdin(t, ":quit\n", func() {
		if err := run([]string{"repl"}); err != nil {
			t.Fatal(err)
		}
	})
}

func TestRunProjectReplBuildsAndBindsExports(t *testing.T) {
	port := reserveTCPPort(t)
	dir, _ := writeReplProject(t, port)
	closedStdin(t, ":quit\n", func() {
		if err := run([]string{"repl", filepath.Join(dir, "app.muse")}); err != nil {
			t.Fatalf("project repl: %v", err)
		}
	})
	binary := filepath.Join(dir, "app-repl")
	if st, err := os.Stat(binary); err != nil || st.IsDir() {
		t.Fatalf("project REPL binary: %v", err)
	}

	cmd := exec.Command(binary)
	cmd.Stdin = strings.NewReader("(add 2 3)\n(math/add 6 7)\n(answer 4)\nextra\n(secret 1)\n:quit\n")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run project REPL: %v\n%s", err, output)
	}
	got := string(output)
	for _, want := range []string{"5", "13", "9", "8", "error:"} {
		if !strings.Contains(got, want) {
			t.Fatalf("project REPL output missing %q:\n%s", want, got)
		}
	}
	generated, err := os.ReadFile(filepath.Join(dir, ".flag-repl-build", "project_repl_main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(generated), "StartProject") {
		t.Fatalf("project REPL unexpectedly contains a TCP listener:\n%s", generated)
	}
}

func TestRunProjectReplRequiresMuseForExplicitPath(t *testing.T) {
	dir := t.TempDir()
	if err := run([]string{"repl", dir}); err == nil || !strings.Contains(err.Error(), "expects a MUSE project") {
		t.Fatalf("expected missing muse error, got %v", err)
	}
}

func TestRunBuildStartsApplicationReplServer(t *testing.T) {
	port := reserveTCPPort(t)
	dir, musePath := writeReplProject(t, port)
	binary := filepath.Join(dir, "app")
	if err := run([]string{"build", musePath, "-o", binary}); err != nil {
		t.Fatalf("build: %v", err)
	}
	cmd := exec.Command(binary)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer func() {
		_ = cmd.Process.Kill()
		<-done
	}()

	conn, err := dialTCP(t, port)
	if err != nil {
		t.Fatalf("dial application REPL: %v\nstderr: %s", err, stderr.String())
	}
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := io.WriteString(conn, "(math/add 20 22)\n(answer 5)\n:quit\r\n"); err != nil {
		t.Fatal(err)
	}
	output, err := io.ReadAll(conn)
	_ = conn.Close()
	if err != nil {
		t.Fatal(err)
	}
	got := string(output)
	if !strings.Contains(got, "42") || !strings.Contains(got, "10") {
		t.Fatalf("application REPL output:\n%s\nstderr: %s", got, stderr.String())
	}
}

func TestRunReplConnect(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	received := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			received <- ""
			return
		}
		defer conn.Close()
		data, _ := io.ReadAll(conn)
		received <- string(data)
		_, _ = io.WriteString(conn, "connected\n")
	}()

	inR, inW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(inW, "(+ 1 2)\n:quit\n")
	_ = inW.Close()
	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldIn, oldOut := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = inR, outW
	defer func() {
		os.Stdin, os.Stdout = oldIn, oldOut
		_ = inR.Close()
		_ = outR.Close()
	}()

	if err := run([]string{"repl", "--connect", ln.Addr().String()}); err != nil {
		t.Fatal(err)
	}
	_ = outW.Close()
	output, _ := io.ReadAll(outR)
	if string(output) != "connected\n" {
		t.Fatalf("connect output: %q", output)
	}
	if got := <-received; got != "(+ 1 2)\n:quit\n" {
		t.Fatalf("server received %q", got)
	}
}

func writeReplProject(t *testing.T, port int) (string, string) {
	t.Helper()
	dir := t.TempDir()
	museBody := "{:libraries []"
	if port > 0 {
		museBody += fmt.Sprintf(" :repl {:port %d}", port)
	}
	museBody += "}\n"
	musePath := filepath.Join(dir, "app.muse")
	if err := os.WriteFile(musePath, []byte(museBody), 0o644); err != nil {
		t.Fatal(err)
	}
	math := `{:namespace "math"
 :exports [add]}
(defn add [a b] (+ a b))
(defn secret [x] (* x 100))
`
	if err := os.WriteFile(filepath.Join(dir, "math.flag"), []byte(math), 0o644); err != nil {
		t.Fatal(err)
	}
	main := `{:namespace "main"
 :imports ["math.flag" ["async.lib" :refer [sleep]]]
 :exports [answer]}
(defn answer [x] (math/add x 5))
(def extra 8)
(println "application-started")
(sleep 10000)
`
	if err := os.WriteFile(filepath.Join(dir, "main.flag"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, musePath
}

func closedStdin(t *testing.T, input string, fn func()) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(w, input); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	old := os.Stdin
	os.Stdin = r
	defer func() {
		os.Stdin = old
		_ = r.Close()
	}()
	fn()
}

func reserveTCPPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func dialTCP(t *testing.T, port int) (net.Conn, error) {
	t.Helper()
	var last error
	// StartProject builds a Yaegi host before it listens. That is well under
	// a second locally and several seconds on a loaded CI runner.
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 200*time.Millisecond)
		if err == nil {
			return conn, nil
		}
		last = err
		time.Sleep(50 * time.Millisecond)
	}
	return nil, last
}

func TestRunCompileAcceptsOutputFlagAfterInput(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "hello.flag")
	outputDir := filepath.Join(dir, "out")

	source := `(ns hello.core)
(println "Hello from FLAG")
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile input: %v", err)
	}

	if err := run([]string{"compile", inputPath, "-o", outputDir}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	assertPackageEmit(t, outputDir, `fmt.Println(flagrt.Str("Hello from FLAG"))`)
}

func TestRunCompileHelloWorldDoesNotInlineIncDec(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "hello.flag")
	staleGo := filepath.Join(dir, "hello.go")
	source := `{:namespace "hello"}
(println "Hello from FLAG")
(println (inc 1))
(println (dec 2))
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile input: %v", err)
	}
	stale := "func prologue__inc_arity_1(x flagrt.Value) flagrt.Value { return x }\n" +
		"func prologue__dec_arity_1(x flagrt.Value) flagrt.Value { return x }\n"
	if err := os.WriteFile(staleGo, []byte(stale), 0o644); err != nil {
		t.Fatalf("WriteFile stale: %v", err)
	}

	if err := run([]string{"compile", inputPath, "-o", staleGo}); err != nil {
		t.Fatalf("compile: %v", err)
	}

	if data, err := os.ReadFile(staleGo); err == nil {
		t.Fatalf("compile -o hello.go left inlined Go; inc/dec must not be in this file:\n%s", data)
	}
	inspect := filepath.Join(dir, ".flag-build")
	assertPackageEmit(t, inspect, "flagrt.Inc")
	main, err := os.ReadFile(filepath.Join(inspect, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(main)
	for _, refuse := range []string{"prologue__inc", "prologue__dec", "func inc_arity", "func dec_arity"} {
		if strings.Contains(got, refuse) {
			t.Fatalf("main.go inlined prologue %q:\n%s", refuse, got)
		}
	}
	if !strings.Contains(got, "flagrt.Dec") {
		t.Fatalf("main.go missing flagrt.Dec:\n%s", got)
	}
}

func TestRunCompileWritesDefaultGoFile(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "hello.flag")
	defaultOutput := filepath.Join(dir, ".flag-build")

	source := `{:namespace "hello"}
(println (inc 41))
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile input: %v", err)
	}

	if err := run([]string{"compile", inputPath}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	assertPackageEmit(t, defaultOutput, "flagrt.Inc")
	if _, err := os.Stat(filepath.Join(dir, "hello.go")); err == nil {
		t.Fatalf("did not expect sidecar %s", filepath.Join(dir, "hello.go"))
	}
}

func assertPackageEmit(t *testing.T, dir, mainWant string) {
	t.Helper()
	mainPath := filepath.Join(dir, "main.go")
	generated, err := os.ReadFile(mainPath)
	if err != nil {
		t.Fatalf("ReadFile %s: %v", mainPath, err)
	}
	got := string(generated)
	if !strings.Contains(got, mainWant) {
		t.Fatalf("unexpected main.go:\n%s", got)
	}
	for _, refuse := range []string{"var Inc =", "var Dec =", "prologue__inc", "prologue__dec", "func inc_arity", "func dec_arity"} {
		if strings.Contains(got, refuse) {
			t.Fatalf("main inlined prologue %q:\n%s", refuse, got)
		}
	}
	prologuePath := filepath.Join(dir, "prologue", "prologue.go")
	prologue, err := os.ReadFile(prologuePath)
	if err != nil {
		t.Fatalf("ReadFile %s: %v", prologuePath, err)
	}
	if !strings.Contains(string(prologue), "package prologue") || !strings.Contains(string(prologue), "var Inc =") {
		t.Fatalf("prologue:\n%s", prologue)
	}
}

func TestRunBuildCreatesRunnableBinary(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "fib.flag")
	outputPath := filepath.Join(dir, "fibbin")

	source := `(defn fib [x] (if (< x 3) 1 (+ (fib (- x 1)) (fib (- x 2)))))
(println (fib 7))
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile input: %v", err)
	}

	if err := run([]string{"build", inputPath, "-o", outputPath}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("built binary failed: %v\n%s", err, string(result))
	}
	if strings.TrimSpace(string(result)) != "13" {
		t.Fatalf("unexpected output from built binary: %q", result)
	}

	inspect := filepath.Join(dir, ".flag-build")
	assertPackageEmit(t, inspect, "func fib_")
	if _, err := os.Stat(filepath.Join(dir, "fib.go")); err == nil {
		t.Fatalf("did not expect sidecar %s", filepath.Join(dir, "fib.go"))
	}
}

func TestRunProfileWritesProfiles(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "spin.flag")
	outputDir := filepath.Join(dir, "profiles")
	source := `(defn spin [n total]
  (if (= n 0)
    total
    (recur (- n 1) (+ total 1))))
(println "profile-output")
(println (spin 2000000 0))
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	output := captureStdout(t, func() {
		if err := run([]string{"profile", "-o", outputDir, "--top", "5", "--timeout", "30s", inputPath}); err != nil {
			t.Fatalf("profile: %v", err)
		}
	})
	if !strings.Contains(output, "profile-output") {
		t.Fatalf("program output was not streamed:\n%s", output)
	}
	lower := strings.ToLower(output)
	if !strings.Contains(lower, "cpu") && !strings.Contains(lower, "pprof") {
		t.Fatalf("profile summary missing cpu/pprof output:\n%s", output)
	}
	for _, name := range []string{"cpu.pprof", "heap.pprof"} {
		data, err := os.ReadFile(filepath.Join(outputDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if len(data) < 2 || data[0] != 0x1f || data[1] != 0x8b {
			t.Fatalf("%s is not gzip-encoded", name)
		}
	}
}

func TestRunProfileRejectsUnknownFlag(t *testing.T) {
	err := run([]string{"profile", "--definitely-unknown"})
	if err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("expected unknown flag error, got %v", err)
	}
}

func TestRunTestRaceFlag(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "smoke.flag")
	testPath := filepath.Join(dir, "smoke_test.flag")
	if err := os.WriteFile(sourcePath, []byte("(defn twice [x] (* x 2))\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(testPath, []byte("(deftest twice-test (is (= (twice 3) 6)))\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"test", "-race", sourcePath}); err != nil {
		t.Fatalf("test -race: %v", err)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = write
	defer func() {
		os.Stdout = oldStdout
		_ = read.Close()
	}()

	fn()
	_ = write.Close()
	output, err := io.ReadAll(read)
	if err != nil {
		t.Fatal(err)
	}
	return string(output)
}

func TestRunBuildDefaultsToCurrentDirectoryAndUsesMuse(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	cache := t.TempDir()
	t.Setenv("MUSE_CACHE", cache)

	libRepo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(libRepo, "libraries"), 0o755); err != nil {
		t.Fatal(err)
	}
	libSrc := `{:namespace "demo"
 :exports   [ping]}
(defn ping [] "pong")
`
	if err := os.WriteFile(filepath.Join(libRepo, "libraries", "demo.lib"), []byte(libSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"git", "init", "-q"},
		{"git", "config", "user.email", "muse@example.com"},
		{"git", "config", "user.name", "muse"},
		{"git", "add", "."},
		{"git", "commit", "-qm", "demo lib"},
	} {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = libRepo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}

	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "app.muse"), []byte("{:libraries [\""+libRepo+"\"]}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "main.flag"), []byte(`{:namespace "main"
 :imports   ["demo.lib"]}
(println (demo/ping))
`), 0o644); err != nil {
		t.Fatal(err)
	}

	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(project); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	bin := filepath.Join(project, "app")
	if err := run([]string{"build", "-o", bin}); err != nil {
		t.Fatalf("build default cwd: %v", err)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("run bin: %v\n%s", err, out)
	}
	if strings.TrimSpace(string(out)) != "pong" {
		t.Fatalf("output: %q", out)
	}
}

func TestRunBuildDefaultOutputNameFromMuse(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "frs.muse"), []byte("{:libraries []}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.flag"), []byte(`(println "ok")`), 0o644); err != nil {
		t.Fatal(err)
	}

	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	if err := run([]string{"build"}); err != nil {
		t.Fatalf("build default output from muse filename: %v", err)
	}
	if st, err := os.Stat(filepath.Join(dir, "frs")); err != nil || st.IsDir() {
		t.Fatalf("expected binary %s: %v", filepath.Join(dir, "frs"), err)
	}
}

func TestRunBuildDefaultOutputNameFromMuseOverride(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "frs.muse"), []byte("{:libraries [] :executable-name \"tower-results\"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.flag"), []byte(`(println "ok")`), 0o644); err != nil {
		t.Fatal(err)
	}

	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	if err := run([]string{"build"}); err != nil {
		t.Fatalf("build default output from muse executable-name: %v", err)
	}
	if st, err := os.Stat(filepath.Join(dir, "tower-results")); err != nil || st.IsDir() {
		t.Fatalf("expected binary %s: %v", filepath.Join(dir, "tower-results"), err)
	}
	if _, err := os.Stat(filepath.Join(dir, "frs")); err == nil {
		t.Fatalf("unexpected binary %s", filepath.Join(dir, "frs"))
	}
}

func TestRestKwargsReplMatchesBuild(t *testing.T) {
	defs := `(defn rest-kw [a & xs & {:keys [k] :or {k 0}}]
  [a xs k])
(defn kw-add [a b & {:keys [c] :or {c 0}}]
  (+ a b c))
`
	exprs := []string{
		`(rest-kw 1 2 3 & :k 9)`,
		`(kw-add 1 2 & :c 4)`,
		`(apply rest-kw [1 2 3 & :k 9])`,
		`(apply rest-kw [1 2 3] & :k 9)`,
		`(map inc [1 2 3] & :target :vector)`,
		`(apply map [inc [1 2 3] & :target :vector])`,
		`(apply map [inc [1 2 3]] & :target :vector)`,
		`(apply map inc [[1 2 3]] & :target :vector)`,
		`(name &)`,
		`(rest-kw 1)`,
		`(rest-kw 1 & :k 9)`,
	}
	var compiled strings.Builder
	compiled.WriteString(defs)
	for _, expr := range exprs {
		compiled.WriteString("(println ")
		compiled.WriteString(expr)
		compiled.WriteString(")\n")
	}

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "kwargs.flag")
	bin := filepath.Join(dir, "kwargsbin")
	if err := os.WriteFile(inputPath, []byte(compiled.String()), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := run([]string{"build", inputPath, "-o", bin}); err != nil {
		t.Fatalf("build: %v", err)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("binary failed: %v\n%s", err, out)
	}
	built := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(built) != len(exprs) {
		t.Fatalf("compiled printed %d lines, want %d:\n%q", len(built), len(exprs), built)
	}

	replForms := []string{
		`(defn rest-kw [a & xs & {:keys [k] :or {k 0}}] [a xs k])`,
		`(defn kw-add [a b & {:keys [c] :or {c 0}}] (+ a b c))`,
	}
	replForms = append(replForms, exprs...)
	got := replEvalPrinted(t, replForms...)
	if len(got) != len(replForms) {
		t.Fatalf("REPL printed %d results, want %d:\n%q", len(got), len(replForms), got)
	}
	replVals := got[2:]
	for i, want := range built {
		if replVals[i] != want {
			t.Fatalf("expr %s:\n compiled %q\n    repl %q", exprs[i], want, replVals[i])
		}
	}
}

func replEvalPrinted(t *testing.T, forms ...string) []string {
	t.Helper()
	input := strings.NewReader(strings.Join(append(append([]string{}, forms...), ":quit"), "\n") + "\n")
	var output bytes.Buffer
	if err := repl.Run(input, &output); err != nil {
		t.Fatalf("repl.Run: %v", err)
	}
	got := output.String()
	if strings.Contains(got, "error:") {
		t.Fatalf("REPL error:\n%s", got)
	}
	parts := strings.Split(got, "flag> ")
	if len(parts) > 0 && parts[0] == "" {
		parts = parts[1:]
	}
	if len(parts) > 0 && strings.TrimSpace(parts[len(parts)-1]) == "" {
		parts = parts[:len(parts)-1]
	}
	results := make([]string, 0, len(parts))
	for _, part := range parts {
		results = append(results, strings.TrimSuffix(part, "\n"))
	}
	return results
}

func TestRunBuildDirectoryCreatesRunnableBinary(t *testing.T) {
	dir := t.TempDir()
	sourceDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(sourceDir, 0o755); err != nil {
		t.Fatalf("MkdirAll sourceDir: %v", err)
	}

	file1 := filepath.Join(sourceDir, "a.flag")
	file2 := filepath.Join(sourceDir, "b.clj")
	file3 := filepath.Join(sourceDir, "ignore.txt")
	outputPath := filepath.Join(dir, "appbin")

	if err := os.WriteFile(file1, []byte("(defn sq [x] (* x x))\n"), 0o644); err != nil {
		t.Fatalf("WriteFile %s: %v", file1, err)
	}
	if err := os.WriteFile(file2, []byte("(println (sq 7))\n"), 0o644); err != nil {
		t.Fatalf("WriteFile %s: %v", file2, err)
	}
	if err := os.WriteFile(file3, []byte("not code"), 0o644); err != nil {
		t.Fatalf("WriteFile %s: %v", file3, err)
	}

	if err := run([]string{"build", sourceDir, "-o", outputPath}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("built binary failed: %v\n%s", err, string(result))
	}
	if strings.TrimSpace(string(result)) != "49" {
		t.Fatalf("unexpected output from built binary: %q", result)
	}
}

func TestRunBuildExampleProjectDirectory(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "hello"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}

	outputPath := filepath.Join(t.TempDir(), "hello-bin")
	if err := run([]string{"build", exampleDir, "-o", outputPath}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("built example binary failed: %v\n%s", err, string(result))
	}
	if strings.TrimSpace(string(result)) != "Hello from FLAG" {
		t.Fatalf("unexpected output from example binary: %q", result)
	}
}

func TestRunBuildGoFormRunsAsync(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "async.flag")
	outputPath := filepath.Join(dir, "async-bin")
	// Requires libraries/async.lib on the search path (repo root / go.mod walk).
	source := `
{:namespace "demo"
 :imports [["async.lib" :refer [go sleep]]]}
(go (do (sleep 30) (println "from-go")))
(println "from-main")
(sleep 100)
`
	if err := os.WriteFile(inputPath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := run([]string{"build", inputPath, "-o", outputPath}); err != nil {
		t.Fatalf("build: %v", err)
	}
	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("run: %v\n%s", err, result)
	}
	out := string(result)
	if !strings.Contains(out, "from-main") {
		t.Fatalf("expected from-main in output:\n%s", out)
	}
	if !strings.Contains(out, "from-go") {
		t.Fatalf("expected from-go in output:\n%s", out)
	}
}

func TestRunBuildCompilerTokenizerLibrary(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "main.flag")
	sourcePath := filepath.Join(dir, "sample.flag")
	outputPath := filepath.Join(dir, "tokenizer-bin")

	source := "(+ x 10)\nfoo[bar]\n"
	if err := os.WriteFile(sourcePath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile source: %v", err)
	}

	program := `
{:namespace "main"
 :imports [["compiler/tokenizer.lib" :as "c"]
           ["async.lib" :refer [channel-receive]]]}
(defn drain [ch]
  (let [token (channel-receive ch)]
    (if (nil? token)
      nil
      (do
        (println (:token token) ":" (:line token) ":" (:offset token))
        (drain ch)))))
(defn main [& _args]
  (drain (c/tokenize-file "` + strings.ReplaceAll(sourcePath, "\\", "\\\\") + `")))
`

	if err := os.WriteFile(inputPath, []byte(program), 0o644); err != nil {
		t.Fatalf("WriteFile program: %v", err)
	}

	if err := run([]string{"build", inputPath, "-o", outputPath}); err != nil {
		t.Fatalf("build: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("tokenizer binary failed: %v\n%s", err, result)
	}
	out := string(result)
	for _, want := range []string{
		"(:1:1",
		"+:1:2",
		"x:1:4",
		"10:1:6",
		"):1:8",
		"foo:2:1",
		"[:2:4",
		"bar:2:5",
		"]:2:8",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in output:\n%s", want, out)
		}
	}
}

func TestRunBuildCompilerTokenizerMatchesGoTokenizer(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "compiler_tokenizer"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}

	fixtures, err := filepath.Glob(filepath.Join(exampleDir, "*.txt"))
	if err != nil {
		t.Fatalf("Glob fixtures: %v", err)
	}
	sort.Strings(fixtures)
	if len(fixtures) == 0 {
		t.Fatal("no compiler_tokenizer fixtures found")
	}

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "tokenizer_parity.flag")
	outputPath := filepath.Join(dir, "tokenizer-parity-bin")
	program := `
{:namespace "main"
 :imports [["compiler/tokenizer.lib" :as "c"]
           ["async.lib" :refer [channel-receive]]]}
(defn drain [ch]
  (let [token (channel-receive ch)]
    (if (nil? token)
      nil
      (do
        (println (format "%q|%d|%d"
                         (:token token)
                         (:line token)
                         (:offset token)))
        (drain ch)))))
(defn main [& argv]
  (drain (c/tokenize-file (first argv))))
`
	if err := os.WriteFile(inputPath, []byte(program), 0o644); err != nil {
		t.Fatalf("WriteFile parity program: %v", err)
	}

	if err := run([]string{"build", inputPath, "-o", outputPath}); err != nil {
		t.Fatalf("build parity tokenizer binary: %v", err)
	}

	for _, fixture := range fixtures {
		fixture := fixture
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			source, err := os.ReadFile(fixture)
			if err != nil {
				t.Fatalf("ReadFile fixture: %v", err)
			}

			want := goTokenizerOutput(string(source))
			got := runFlagTokenizerOutput(t, outputPath, fixture)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("tokenizer mismatch for %s\nwant: %#v\ngot:  %#v", fixture, want, got)
			}
		})
	}
}

func goTokenizerOutput(source string) []compiler.SourceToken {
	tokens := make([]compiler.SourceToken, 0, 32)
	for tok := range compiler.TokenizeSourceToChannel(source) {
		tokens = append(tokens, tok)
	}
	return tokens
}

func runFlagTokenizerOutput(t *testing.T, binaryPath, sourcePath string) []compiler.SourceToken {
	t.Helper()

	result, err := exec.Command(binaryPath, sourcePath).CombinedOutput()
	if err != nil {
		t.Fatalf("flag tokenizer binary failed for %s: %v\n%s", sourcePath, err, result)
	}
	out := strings.TrimSuffix(string(result), "\n")
	if out == "" {
		return []compiler.SourceToken{}
	}

	lines := strings.Split(out, "\n")
	tokens := make([]compiler.SourceToken, 0, len(lines))
	for _, line := range lines {
		token, err := parseFlagTokenizerLine(line)
		if err != nil {
			t.Fatalf("parse tokenizer line %q: %v", line, err)
		}
		tokens = append(tokens, token)
	}
	return tokens
}

func parseFlagTokenizerLine(line string) (compiler.SourceToken, error) {
	var (
		tokenText string
		lineNum   int
		offset    int
	)
	n, err := fmt.Sscanf(line, "%q|%d|%d", &tokenText, &lineNum, &offset)
	if err != nil {
		return compiler.SourceToken{}, fmt.Errorf("scan token line: %w", err)
	}
	if n != 3 {
		return compiler.SourceToken{}, fmt.Errorf("expected 3 parsed fields, got %d", n)
	}
	return compiler.SourceToken{
		Token:  tokenText,
		Line:   int64(lineNum),
		Offset: int64(offset),
	}, nil
}

// Acceptance: FLAG tests for ->> hygiene with (mapcat rest) then map.
func TestAcceptanceThreadingFlagTests(t *testing.T) {
	chdirRepoRoot(t)
	testsDir, err := filepath.Abs(filepath.Join("tests"))
	if err != nil {
		t.Fatalf("Abs testsDir: %v", err)
	}
	cleanup := func() {
		_ = os.Remove(filepath.Join(testsDir, "tests.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", testsDir}); err != nil {
		t.Fatalf("flag-lang test tests: %v", err)
	}
}

// Acceptance: examples/compiler_tokenizer FLAG tests for tokenizer behavior.
func TestAcceptanceCompilerTokenizerFlagTests(t *testing.T) {
	chdirRepoRoot(t)
	exampleDir, err := filepath.Abs(filepath.Join("examples", "compiler_tokenizer"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "compiler_tokenizer.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", exampleDir}); err != nil {
		t.Fatalf("flag-lang test examples/compiler_tokenizer: %v", err)
	}
}

// Acceptance: examples/FRS FLAG tests (modular imports, ratios, CSV/JSON, prologue).
func TestAcceptanceFRSFlagTests(t *testing.T) {
	chdirRepoRoot(t)
	exampleDir, err := filepath.Abs(filepath.Join("examples", "FRS"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "FRS.go"))
		_ = os.RemoveAll(filepath.Join(exampleDir, ".flag-build"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", exampleDir}); err != nil {
		t.Fatalf("flag-lang test examples/FRS: %v", err)
	}
}

// Acceptance: lispbench work functions (FRS-shaped seq/map/ratio kernels).
func TestAcceptanceLispBenchFlagTests(t *testing.T) {
	chdirRepoRoot(t)
	workPath, err := filepath.Abs(filepath.Join("examples", "lispbench", "work.flag"))
	if err != nil {
		t.Fatalf("Abs workPath: %v", err)
	}
	cleanup := func() {
		_ = os.RemoveAll(filepath.Join(filepath.Dir(workPath), ".flag-build"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", workPath}); err != nil {
		t.Fatalf("flag-lang test examples/lispbench/work.flag: %v", err)
	}
}

// Acceptance: `flag-lang build` of FRS must typecheck (function Values are not
// wrapped in NewFunction).
func TestAcceptanceFRSBuild(t *testing.T) {
	chdirRepoRoot(t)
	exampleDir, err := filepath.Abs(filepath.Join("examples", "FRS"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	entry := filepath.Join(exampleDir, "frs.flag")
	outputPath := filepath.Join(t.TempDir(), "frs-bin")
	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "FRS.go"))
		_ = os.Remove(filepath.Join(exampleDir, "frs.go"))
		_ = os.RemoveAll(filepath.Join(exampleDir, ".flag-build"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"build", entry, "-o", outputPath}); err != nil {
		t.Fatalf("flag-lang build examples/FRS/frs.flag: %v", err)
	}
}

// Acceptance: examples/concurrency FLAG tests (sleep, go, fib) via `flag-lang test`.
func TestAcceptanceConcurrencyFlagTests(t *testing.T) {
	chdirRepoRoot(t)
	exampleDir, err := filepath.Abs(filepath.Join("examples", "concurrency"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "concurrency.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", exampleDir}); err != nil {
		t.Fatalf("flag-lang test examples/concurrency: %v", err)
	}
}

// Acceptance: build and run the concurrency demo binary.
func TestAcceptanceConcurrencyDemo(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "concurrency"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	entry := filepath.Join(exampleDir, "main.flag")
	outputPath := filepath.Join(t.TempDir(), "concurrency-bin")

	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "concurrency.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"build", entry, "-o", outputPath}); err != nil {
		t.Fatalf("build concurrency example: %v", err)
	}
	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("concurrency binary failed: %v\n%s", err, result)
	}
	out := string(result)
	for _, want := range []string{
		"main: start",
		"go: computing fib(28)...",
		"go: fib(28) = 317811",
		"go: later task done",
		"future: computing fib(20)...",
		"main: future started (not waiting yet)",
		"main: future result = 6765",
		"main: future again = 6765",
		"channel: sending 7",
		"channel: received 7",
		"select: processed 2 channels, sum = 30",
		"main: kicked off work",
		"main: end",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in output:\n%s", want, out)
		}
	}
}

// Acceptance: examples/db FLAG tests for the SQLite slice.
func TestAcceptanceDBFlagTests(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "db"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	if err := run([]string{"test", exampleDir}); err != nil {
		t.Fatalf("flag-lang test examples/db: %v", err)
	}
}

// Acceptance: examples/http FLAG tests for local server routing and client calls.
func TestAcceptanceHTTPFlagTests(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "http"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "http.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"test", exampleDir}); err != nil {
		t.Fatalf("flag-lang test examples/http: %v", err)
	}
}

// Acceptance: build and run the HTTP demo binary.
func TestAcceptanceHTTPDemo(t *testing.T) {
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "http"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	entry := filepath.Join(exampleDir, "main.flag")
	outputPath := filepath.Join(t.TempDir(), "http-bin")

	cleanup := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "http.go"))
	}
	cleanup()
	t.Cleanup(cleanup)

	if err := run([]string{"build", entry, "-o", outputPath}); err != nil {
		t.Fatalf("build http example: %v", err)
	}
	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("http binary failed: %v\n%s", err, result)
	}
	out := string(result)
	for _, want := range []string{
		"server: 127.0.0.1:",
		"GET / -> 200 home",
		"GET /hello/:name -> 200 hello flag from FLAG",
		"POST /echo -> 201 echo payload method=POST",
		"GET /static/*path -> 200 static css/site.css",
		"DELETE /echo -> 405 method not allowed",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in output:\n%s", want, out)
		}
	}
}

func TestRunBuildExampleModules(t *testing.T) {
	// Multi-file module graph: math -> greeter -> main (qualified, :as, :refer).
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "modules"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	entry := filepath.Join(exampleDir, "main.flag")
	outputPath := filepath.Join(t.TempDir(), "modules-bin")

	// Remove any inspection .go artifacts so this directory is never a Go package.
	cleanupModulesGo := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "modules.go"))
	}
	cleanupModulesGo()
	t.Cleanup(cleanupModulesGo)

	if err := run([]string{"build", entry, "-o", outputPath}); err != nil {
		t.Fatalf("build modules entry: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("modules binary failed: %v\n%s", err, string(result))
	}
	want := "5\nHello, world x2 = 10\nHI FLAG"
	if strings.TrimSpace(string(result)) != want {
		t.Fatalf("unexpected modules output:\n got: %q\nwant: %q", result, want)
	}
}

func TestRunBuildExampleModulesDirectory(t *testing.T) {
	// Directory build should pick up main.flag as the modular entry.
	exampleDir, err := filepath.Abs(filepath.Join("..", "..", "examples", "modules"))
	if err != nil {
		t.Fatalf("Abs exampleDir: %v", err)
	}
	outputPath := filepath.Join(t.TempDir(), "modules-dir-bin")

	cleanupModulesGo := func() {
		_ = os.Remove(filepath.Join(exampleDir, "main.go"))
		_ = os.Remove(filepath.Join(exampleDir, "modules.go"))
	}
	cleanupModulesGo()
	t.Cleanup(cleanupModulesGo)

	if err := run([]string{"build", exampleDir, "-o", outputPath}); err != nil {
		t.Fatalf("build modules directory: %v", err)
	}

	result, err := exec.Command(outputPath).CombinedOutput()
	if err != nil {
		t.Fatalf("modules directory binary failed: %v\n%s", err, string(result))
	}
	want := "5\nHello, world x2 = 10\nHI FLAG"
	if strings.TrimSpace(string(result)) != want {
		t.Fatalf("unexpected modules directory output:\n got: %q\nwant: %q", result, want)
	}
}

func TestRunTestRunsAssociatedTests(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "math.flag")
	testPath := filepath.Join(dir, "math_test.flag")

	source := `(ns math.core)
(defn add1 [x] (+ x 1))
`
	tests := `(ns math.core-test)
(deftest add1-test
  (is (= (add1 2) 3)))
`
	if err := os.WriteFile(sourcePath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile source: %v", err)
	}
	if err := os.WriteFile(testPath, []byte(tests), 0o644); err != nil {
		t.Fatalf("WriteFile test: %v", err)
	}

	if err := run([]string{"test", dir}); err != nil {
		t.Fatalf("run returned error: %v", err)
	}
}

func TestRunTestRemapsTestFileErrors(t *testing.T) {
	dir := t.TempDir()
	sourcePath := filepath.Join(dir, "math.flag")
	testPath := filepath.Join(dir, "math_test.flag")

	source := `(ns math.core)
(defn add1 [x] (+ x 1))
`
	tests := `(ns math.core-test)
(deftest bad-test
	  (println {:a (defer (fn [] 1))}))
`
	if err := os.WriteFile(sourcePath, []byte(source), 0o644); err != nil {
		t.Fatalf("WriteFile source: %v", err)
	}
	if err := os.WriteFile(testPath, []byte(tests), 0o644); err != nil {
		t.Fatalf("WriteFile test: %v", err)
	}

	err := run([]string{"test", dir})
	if err == nil {
		t.Fatal("run succeeded unexpectedly")
	}
	if !strings.Contains(err.Error(), "at 3:") {
		t.Fatalf("expected remapped line number in error, got: %v", err)
	}
}

func TestRunBuildMuseFetchesGitLibrary(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	cache := t.TempDir()
	t.Setenv("MUSE_CACHE", cache)

	libRepo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(libRepo, "libraries"), 0o755); err != nil {
		t.Fatal(err)
	}
	libSrc := `{:namespace "demo"
 :exports   [ping]}
(defn ping [] "pong")
`
	if err := os.WriteFile(filepath.Join(libRepo, "libraries", "demo.lib"), []byte(libSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"git", "init", "-q"},
		{"git", "config", "user.email", "muse@example.com"},
		{"git", "config", "user.name", "muse"},
		{"git", "add", "."},
		{"git", "commit", "-qm", "demo lib"},
	} {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = libRepo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}

	project := t.TempDir()
	musePath := filepath.Join(project, "app.muse")
	if err := os.WriteFile(musePath, []byte("{:libraries [\""+libRepo+"\"]}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mainPath := filepath.Join(project, "main.flag")
	if err := os.WriteFile(mainPath, []byte(`{:namespace "main"
 :imports   ["demo.lib"]}
(println (demo/ping))
`), 0o644); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(project, "app")
	if err := run([]string{"build", musePath, "-o", bin}); err != nil {
		t.Fatalf("build muse: %v", err)
	}
	out, err := exec.Command(bin).CombinedOutput()
	if err != nil {
		t.Fatalf("run bin: %v\n%s", err, out)
	}
	if strings.TrimSpace(string(out)) != "pong" {
		t.Fatalf("output: %q", out)
	}
}

func chdirRepoRoot(t *testing.T) {
	t.Helper()
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("Abs repoRoot: %v", err)
	}
	prevWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(repoRoot); err != nil {
		t.Fatalf("Chdir repoRoot: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(prevWD)
	})
}
