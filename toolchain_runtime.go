package flaglang

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

// runtimeModuleFS is the minimal source tree needed by generated FLAG builds
// when no local flag-lang checkout exists.
//
//go:embed go.mod go.sum runtime/*.go runtime/hamt/*.go runtime/packages/*.go libraries/burp/*.go libraries/http/*.go
var runtimeModuleFS embed.FS

// MaterializeRuntimeModule writes an on-disk flag-lang module at destRoot.
// The result can be used in a go.mod replace directive: `replace flag-lang => <destRoot>`.
func MaterializeRuntimeModule(destRoot string) error {
	if err := os.MkdirAll(destRoot, 0o755); err != nil {
		return err
	}
	return fs.WalkDir(runtimeModuleFS, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == "." {
			return nil
		}
		target := filepath.Join(destRoot, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := runtimeModuleFS.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
