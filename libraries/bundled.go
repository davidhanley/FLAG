package libraries

import (
	"embed"
	"io/fs"
	"path"
)

// bundledFS stores language libraries that ship with the FLAG binary.
//
//go:embed async.lib db.lib http.lib interop.lib stdlib.lib compiler/*.lib
var bundledFS embed.FS

var bundledModulePaths = []string{
	"async.lib",
	"db.lib",
	"http.lib",
	"interop.lib",
	"stdlib.lib",
	"compiler/ast-source.lib",
	"compiler/build-ast.lib",
	"compiler/codegen.lib",
	"compiler/expand-macros.lib",
	"compiler/ir.lib",
	"compiler/lift.lib",
	"compiler/lower.lib",
	"compiler/parser.lib",
	"compiler/tokenizer.lib",
}

// BundledModulePaths returns all .lib files that ship in the binary.
func BundledModulePaths() []string {
	out := make([]string, len(bundledModulePaths))
	copy(out, bundledModulePaths)
	return out
}

// ReadBundledModule returns bundled .lib source for importPath (for example
// "async.lib" or "compiler/tokenizer.lib").
func ReadBundledModule(importPath string) ([]byte, bool) {
	clean := path.Clean(importPath)
	if clean == "." || clean == ".." {
		return nil, false
	}
	data, err := fs.ReadFile(bundledFS, clean)
	if err != nil {
		return nil, false
	}
	return data, true
}
