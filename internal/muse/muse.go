// Package muse is FLAG’s build manifest: a .muse file lists git libraries to
// fetch, cache, and put on the compiler’s import path.
package muse

import (
	flaglibs "flag-lang/libraries"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"flag-lang/internal/compiler"
)

// Manifest is the FLAG map stored in a .muse file.
//
//	{:libraries ["csv" "https://github.com/acme/flag-http.git"]}
type Manifest struct {
	Path           string
	Libraries      []LibrarySpec
	ExecutableName string
	Repl           *ReplConfig
}

// LibrarySpec identifies a git-backed FLAG library.
//
// String shorthand in .muse still works:
//
//	{:libraries ["csv"]}
//
// Versioned form checks out that release branch:
//
//	{:libraries [{:name "burp" :version "0.0.2"}]}
type LibrarySpec struct {
	Name    string
	Version string
	Git     string
}

type ReplConfig struct {
	Port int
}

// Prepare parses musePath, fetches each library into the local cache, and
// materializes *.lib files under <project>/libraries so import resolution
// finds them. It returns the project directory (the .muse file’s parent).
func Prepare(musePath string) (string, error) {
	abs, err := filepath.Abs(musePath)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", musePath, err)
	}
	man, err := ParseFile(abs)
	if err != nil {
		return "", err
	}
	project := filepath.Dir(abs)
	var roots []string
	for _, lib := range man.Libraries {
		checkout, err := FetchLibrary(lib)
		if err != nil {
			return "", fmt.Errorf("library %q: %w", lib.displayName(), err)
		}
		roots = append(roots, checkout)
		if err := materialize(project, checkout, lib.localName()); err != nil {
			return "", fmt.Errorf("library %q: %w", lib.displayName(), err)
		}
	}
	if err := MaterializeBundledLibraries(project); err != nil {
		return "", err
	}
	compiler.SetExtraLibraryRoots(roots)
	return project, nil
}

// MaterializeBundledLibraries ensures bundled .lib files are present under
// <project>/libraries so module resolution works from the standalone binary.
func MaterializeBundledLibraries(projectDir string) error {
	if strings.TrimSpace(projectDir) == "" {
		return nil
	}
	if abs, err := filepath.Abs(projectDir); err == nil {
		if root, rootErr := findFlagRoot(); rootErr == nil {
			rel, relErr := filepath.Rel(root, abs)
			if relErr == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return nil
			}
		}
	}
	for _, modulePath := range flaglibs.BundledModulePaths() {
		data, ok := flaglibs.ReadBundledModule(modulePath)
		if !ok {
			continue
		}
		dest := filepath.Join(projectDir, "libraries", filepath.FromSlash(modulePath))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return fmt.Errorf("create bundled library path %s: %w", dest, err)
		}
		if current, err := os.ReadFile(dest); err == nil && string(current) == string(data) {
			continue
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return fmt.Errorf("write bundled library %s: %w", dest, err)
		}
	}
	return nil
}

// Find returns the .muse file that applies to path, if any.
// A .muse path is used as-is. A directory (or a FLAG file’s directory) may
// contain project.muse or exactly one *.muse file.
func Find(path string) (string, bool) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", false
	}
	st, err := os.Stat(abs)
	if err != nil {
		return "", false
	}
	if !st.IsDir() {
		if strings.EqualFold(filepath.Ext(abs), ".muse") {
			return abs, true
		}
		abs = filepath.Dir(abs)
	}
	return findInDir(abs)
}

func findInDir(dir string) (string, bool) {
	preferred := filepath.Join(dir, "project.muse")
	if st, err := os.Stat(preferred); err == nil && !st.IsDir() {
		return preferred, true
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*.muse"))
	if err != nil || len(matches) == 0 {
		return "", false
	}
	if len(matches) == 1 {
		return matches[0], true
	}
	return "", false
}

// ParseFile reads a .muse FLAG map.
func ParseFile(path string) (*Manifest, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	man, err := Parse(string(source))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	man.Path = path
	return man, nil
}

// Parse interprets source as a single FLAG map.
func Parse(source string) (*Manifest, error) {
	ast, err := compiler.ParseFile(source)
	if err != nil {
		return nil, err
	}
	if len(ast.Forms) == 0 {
		return nil, fmt.Errorf("empty muse file")
	}
	if len(ast.Forms) > 1 {
		return nil, fmt.Errorf("muse file must contain a single map")
	}
	m, ok := ast.Forms[0].(compiler.MapExpr)
	if !ok {
		return nil, fmt.Errorf("muse file must be a FLAG map")
	}
	if len(m.Entries)%2 != 0 {
		return nil, fmt.Errorf("muse map expects even number of forms")
	}
	man := &Manifest{}
	for i := 0; i < len(m.Entries); i += 2 {
		keyExpr := m.Entries[i]
		valExpr := m.Entries[i+1]
		key, ok := keyExpr.(compiler.KeywordExpr)
		if !ok {
			return nil, fmt.Errorf("muse keys must be keywords")
		}
		switch key.Name {
		case "libraries":
			libs, err := parseLibraries(valExpr)
			if err != nil {
				return nil, err
			}
			man.Libraries = libs
		case "executable-name":
			name, ok := valExpr.(compiler.StringExpr)
			if !ok {
				return nil, fmt.Errorf(":executable-name must be a string")
			}
			man.ExecutableName = strings.TrimSpace(name.Value)
			if man.ExecutableName == "" {
				return nil, fmt.Errorf(":executable-name cannot be empty")
			}
		case "repl":
			repl, err := parseReplConfig(valExpr)
			if err != nil {
				return nil, err
			}
			man.Repl = repl
		default:
			return nil, fmt.Errorf("unknown muse key :%s", key.Name)
		}
	}
	return man, nil
}

func parseLibraries(expr compiler.Expr) ([]LibrarySpec, error) {
	vec, ok := expr.(compiler.VectorExpr)
	if !ok {
		return nil, fmt.Errorf(":libraries must be a vector")
	}
	out := make([]LibrarySpec, 0, len(vec.Elements))
	for _, item := range vec.Elements {
		switch v := item.(type) {
		case compiler.StringExpr:
			name := strings.TrimSpace(v.Value)
			if name == "" {
				return nil, fmt.Errorf(":libraries entry cannot be empty")
			}
			out = append(out, LibrarySpec{Name: name})
		case compiler.MapExpr:
			spec, err := parseLibraryMap(v)
			if err != nil {
				return nil, err
			}
			out = append(out, spec)
		default:
			return nil, fmt.Errorf(":libraries entries must be strings or maps")
		}
	}
	return out, nil
}

var semverRE = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func parseLibraryMap(m compiler.MapExpr) (LibrarySpec, error) {
	if len(m.Entries)%2 != 0 {
		return LibrarySpec{}, fmt.Errorf(":libraries map entry expects even number of forms")
	}
	spec := LibrarySpec{}
	for i := 0; i < len(m.Entries); i += 2 {
		key, ok := m.Entries[i].(compiler.KeywordExpr)
		if !ok {
			return LibrarySpec{}, fmt.Errorf(":libraries map keys must be keywords")
		}
		switch key.Name {
		case "name":
			s, ok := m.Entries[i+1].(compiler.StringExpr)
			if !ok {
				return LibrarySpec{}, fmt.Errorf(":libraries :name must be a string")
			}
			spec.Name = strings.TrimSpace(s.Value)
		case "version":
			s, ok := m.Entries[i+1].(compiler.StringExpr)
			if !ok {
				return LibrarySpec{}, fmt.Errorf(":libraries :version must be a string")
			}
			spec.Version = strings.TrimSpace(s.Value)
			if spec.Version != "" && !semverRE.MatchString(spec.Version) {
				return LibrarySpec{}, fmt.Errorf(":libraries :version must be Major.Minor.Tweak (for example 0.0.2)")
			}
		case "git":
			s, ok := m.Entries[i+1].(compiler.StringExpr)
			if !ok {
				return LibrarySpec{}, fmt.Errorf(":libraries :git must be a string")
			}
			spec.Git = strings.TrimSpace(s.Value)
		default:
			return LibrarySpec{}, fmt.Errorf("unknown :libraries key :%s", key.Name)
		}
	}
	if spec.Name == "" {
		return LibrarySpec{}, fmt.Errorf(":libraries map entry requires :name")
	}
	return spec, nil
}

func parseReplConfig(expr compiler.Expr) (*ReplConfig, error) {
	m, ok := expr.(compiler.MapExpr)
	if !ok {
		return nil, fmt.Errorf(":repl must be a map")
	}
	if len(m.Entries)%2 != 0 {
		return nil, fmt.Errorf(":repl map expects even number of forms")
	}
	cfg := &ReplConfig{}
	for i := 0; i < len(m.Entries); i += 2 {
		key, ok := m.Entries[i].(compiler.KeywordExpr)
		if !ok {
			return nil, fmt.Errorf(":repl keys must be keywords")
		}
		switch key.Name {
		case "port":
			port, ok := m.Entries[i+1].(compiler.IntExpr)
			if !ok {
				return nil, fmt.Errorf(":repl :port must be an integer")
			}
			if port.Value < 1 || port.Value > 65535 {
				return nil, fmt.Errorf(":repl :port must be between 1 and 65535")
			}
			cfg.Port = int(port.Value)
		default:
			return nil, fmt.Errorf("unknown :repl key :%s", key.Name)
		}
	}
	return cfg, nil
}

func (l LibrarySpec) resolveSpec() string {
	if strings.TrimSpace(l.Git) != "" {
		return strings.TrimSpace(l.Git)
	}
	return strings.TrimSpace(l.Name)
}

func (l LibrarySpec) localName() string {
	if strings.TrimSpace(l.Name) != "" {
		return libraryName(l.Name)
	}
	return libraryName(l.resolveSpec())
}

func (l LibrarySpec) displayName() string {
	if strings.TrimSpace(l.Name) != "" {
		return strings.TrimSpace(l.Name)
	}
	return strings.TrimSpace(l.resolveSpec())
}

func (l LibrarySpec) cacheVersion() string {
	if strings.TrimSpace(l.Version) != "" {
		return strings.TrimSpace(l.Version)
	}
	return "_latest"
}

// Fetch is retained for compatibility with string-only callers.
func Fetch(spec string) (string, error) {
	return FetchLibrary(LibrarySpec{Name: spec})
}

// FetchLibrary clones or updates a library checkout in the local cache.
func FetchLibrary(spec LibrarySpec) (string, error) {
	lookup := spec.resolveSpec()
	url, err := ResolveGitURL(lookup)
	if err != nil {
		return "", err
	}
	name := spec.localName()
	version := strings.TrimSpace(spec.Version)
	if version != "" && isLocalPath(url) && hasLibTree(url, name) && !gitHasBranch(url, version) {
		return url, nil
	}
	if version == "" && hasLibTree(url, name) && (isLocalPath(url) || isFlagLangRepo(url) || !isGitDir(url)) {
		return url, nil
	}
	dest := filepath.Join(CacheDir(), "libs", strings.ToLower(name), spec.cacheVersion())
	if isGitDir(dest) {
		if err := git(dest, "fetch", "--quiet", "--all"); err != nil {
			return "", err
		}
		if version == "" {
			if err := git(dest, "pull", "--ff-only", "--quiet"); err != nil {
				_ = err
			}
		} else {
			if err := git(dest, "checkout", "--quiet", version); err != nil {
				return "", fmt.Errorf("checkout release branch %s: %w", version, err)
			}
			if err := git(dest, "pull", "--ff-only", "--quiet", "origin", version); err != nil {
				_ = err
			}
		}
		return dest, nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", err
	}
	args := []string{"clone", "--quiet", "--depth", "1"}
	if version != "" {
		args = append(args, "--branch", version)
	}
	args = append(args, url, dest)
	if err := git("", args...); err != nil {
		return "", fmt.Errorf("git clone %s: %w", url, err)
	}
	return dest, nil
}

// defaultGitRepos maps short library names to canonical git remotes.
var defaultGitRepos = map[string]string{
	"ace":  "https://github.com/davidhanley/ACE-FLAG.git",
	"burp": "https://github.com/davidhanley/BURP-FLAG.git",
	"csv":  "https://github.com/davidhanley/CSV.git",
}

// ResolveGitURL maps a :libraries entry to a git remote or local repo.
// Short names use $MUSE_LIB_<NAME>, then a sibling checkout, testdata,
// a known GitHub repo, or https://github.com/davidhanley/flag-<name>.git.
func ResolveGitURL(spec string) (string, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return "", fmt.Errorf("empty library spec")
	}
	if isGitSpec(spec) {
		if abs, err := filepath.Abs(spec); err == nil && isGitDir(abs) {
			return abs, nil
		}
		return spec, nil
	}
	envKey := "MUSE_LIB_" + strings.ReplaceAll(strings.ToUpper(spec), "-", "_")
	if env := strings.TrimSpace(os.Getenv(envKey)); env != "" {
		return env, nil
	}
	if root, err := findFlagRoot(); err == nil {
		if hasLibTree(root, spec) {
			return root, nil
		}
		for _, sibling := range []string{
			filepath.Join(filepath.Dir(root), spec),
			filepath.Join(filepath.Dir(root), "flag-"+spec),
		} {
			if isGitDir(sibling) || hasLibTree(sibling, spec) {
				return sibling, nil
			}
		}
		bundled := filepath.Join(root, "testdata", "flag-"+spec)
		if isGitDir(bundled) || hasLibTree(bundled, spec) {
			return bundled, nil
		}
	}
	if url, ok := defaultGitRepos[strings.ToLower(spec)]; ok {
		return url, nil
	}
	return "https://github.com/davidhanley/flag-" + spec + ".git", nil
}

// CacheDir is $MUSE_CACHE, else ~/.flag.
func CacheDir() string {
	if d := strings.TrimSpace(os.Getenv("MUSE_CACHE")); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), ".flag")
	}
	return filepath.Join(home, ".flag")
}

func materialize(projectDir, checkout, name string) error {
	src, err := findLibFile(checkout, name)
	if err != nil {
		return err
	}
	destDir := filepath.Join(projectDir, "libraries")
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	dest := filepath.Join(destDir, filepath.Base(src))
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

func findLibFile(checkout, name string) (string, error) {
	candidates := []string{
		filepath.Join(checkout, "libraries", name+".lib"),
		filepath.Join(checkout, name+".lib"),
		filepath.Join(checkout, "libraries", name+".flaglib"),
		filepath.Join(checkout, name+".flag"),
	}
	var tried []string
	for _, c := range candidates {
		tried = append(tried, c)
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c, nil
		}
	}
	for _, pattern := range []string{
		filepath.Join(checkout, "libraries", "*.lib"),
		filepath.Join(checkout, "*.lib"),
	} {
		matches, _ := filepath.Glob(pattern)
		tried = append(tried, pattern)
		if len(matches) == 1 {
			return matches[0], nil
		}
	}
	return "", fmt.Errorf("no %s.lib in checkout (tried %s)", name, strings.Join(tried, ", "))
}

func libraryName(spec string) string {
	s := strings.TrimSpace(spec)
	s = strings.TrimSuffix(s, ".git")
	s = strings.ReplaceAll(s, "\\", "/")
	if i := strings.LastIndex(s, "/"); i >= 0 {
		s = s[i+1:]
	}
	s = strings.TrimPrefix(s, "flag-")
	if s == "" {
		return "lib"
	}
	return s
}

func isGitSpec(spec string) bool {
	switch {
	case strings.Contains(spec, "://"),
		strings.HasPrefix(spec, "git@"),
		strings.HasSuffix(spec, ".git"):
		return true
	}
	if filepath.IsAbs(spec) || strings.HasPrefix(spec, ".") || strings.ContainsAny(spec, "/\\") {
		return true
	}
	return false
}

func isGitDir(path string) bool {
	st, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil && (st.IsDir() || st.Mode().IsRegular())
}

func isLocalPath(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

func isFlagLangRepo(path string) bool {
	data, err := os.ReadFile(filepath.Join(path, "go.mod"))
	if err != nil {
		return false
	}
	first := strings.TrimSpace(strings.SplitN(string(data), "\n", 2)[0])
	return first == "module flag-lang"
}

func hasLibTree(dir, name string) bool {
	_, err := findLibFile(dir, name)
	return err == nil
}

func git(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

func gitHasBranch(dir, branch string) bool {
	if strings.TrimSpace(dir) == "" || strings.TrimSpace(branch) == "" {
		return false
	}
	checks := [][]string{
		{"show-ref", "--verify", "--quiet", "refs/heads/" + branch},
		{"show-ref", "--verify", "--quiet", "refs/remotes/origin/" + branch},
	}
	for _, args := range checks {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if err := cmd.Run(); err == nil {
			return true
		}
	}
	return false
}

func findFlagRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := cwd
	for {
		gomod := filepath.Join(dir, "go.mod")
		data, err := os.ReadFile(gomod)
		if err == nil {
			first := strings.TrimSpace(strings.SplitN(string(data), "\n", 2)[0])
			if first == "module flag-lang" {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("flag-lang root not found")
		}
		dir = parent
	}
}
