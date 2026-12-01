package compiler

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratedGoFile(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"", false},
		{"gen.go", false},
		{"_gen.go", false},
		{"foo_gen.go", true},
		{"internal/compiler/lower_flag_gen.go", true},
		{"internal/repl/runtime_symbols_gen.go", true},
		{"runtime/gobind_gen.go", true},
		{"foo_gen.go.bak", false},
		{"compiler.go", false},
		{"foo_GEN.go", false},
	}
	for _, tt := range tests {
		if got := GeneratedGoFile(tt.path); got != tt.want {
			t.Errorf("GeneratedGoFile(%q)=%v want %v", tt.path, got, tt.want)
		}
	}
}

func TestCommittedGenFilesAreLinguistGenerated(t *testing.T) {
	rootb, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Skip("not a git checkout")
	}
	root := strings.TrimSpace(string(rootb))
	out, err := exec.Command("git", "-C", root, "ls-files").Output()
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, rel := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if GeneratedGoFile(rel) {
			files = append(files, rel)
		}
	}
	if len(files) == 0 {
		t.Fatal("no tracked *_gen.go files")
	}
	for _, rel := range files {
		if !GeneratedGoFile(rel) {
			t.Errorf("%s tracked but GeneratedGoFile is false", rel)
		}
		attr, err := exec.Command("git", "-C", root, "check-attr", "linguist-generated", "--", rel).Output()
		if err != nil {
			t.Fatal(err)
		}
		got := strings.TrimSpace(string(attr))
		if !strings.HasSuffix(got, "linguist-generated: true") {
			t.Errorf("%s: %s (commit .gitattributes with *_gen.go linguist-generated=true)", rel, got)
		}
		abs := filepath.Join(root, rel)
		if !GeneratedGoFile(abs) {
			t.Errorf("GeneratedGoFile(%q)=false", abs)
		}
	}
}

func TestStripGoLineDirectivesRemovesLineComments(t *testing.T) {
	src := []byte("func f() {\n\tfor {\n//line /tmp/a.flag:3:1\n\t\treturn x\n\t}\n}\n")
	got := StripGoLineDirectives(src)
	if bytes.Contains(got, []byte("//line ")) {
		t.Fatalf("still has //line:\n%s", got)
	}
	if bytes.Contains(got, []byte("for {\n\n")) {
		t.Fatalf("left a blank line after for:\n%s", got)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "t.go", append([]byte("package p\n"), got...), 0)
	if err != nil {
		t.Fatal(err)
	}
	var buf strings.Builder
	if err := format.Node(&buf, fset, file); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "for {\n\n") {
		t.Fatalf("format kept blank line in for:\n%s", buf.String())
	}
}

func TestRewriteGoPredeclaredShadowsRenamesClose(t *testing.T) {
	src := `package compiler
func close_arity_1(x int) int { return x }
var close = close_arity_1
func use() { close(1); _ = other.close }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "t.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	RewriteGoPredeclaredShadows(file)

	var buf strings.Builder
	if err := format.Node(&buf, fset, file); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if strings.Contains(got, "var close ") {
		t.Fatalf("close still a package name:\n%s", got)
	}
	if !strings.Contains(got, "prologue_close") {
		t.Fatalf("missing prologue_close:\n%s", got)
	}
	if !strings.Contains(got, "other.close") {
		t.Fatalf("rewrote selector:\n%s", got)
	}
}

func TestRewriteGoPredeclaredShadowsNoOpWithoutCollision(t *testing.T) {
	src := `package compiler
func inc(x int) int { return x + len(nil) }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "t.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	RewriteGoPredeclaredShadows(file)
	ast.Inspect(file, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if ok && (id.Name == "prologue_len" || id.Name == "prologue_inc") {
			t.Fatalf("unexpected rename %s", id.Name)
		}
		return true
	})
}
