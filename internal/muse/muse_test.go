package muse

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseLibraries(t *testing.T) {
	man, err := Parse(`{:libraries ["csv" "http"]}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(man.Libraries) != 2 || man.Libraries[0].Name != "csv" || man.Libraries[1].Name != "http" {
		t.Fatalf("libraries: %#v", man.Libraries)
	}
}

func TestParseLibrariesVersionedEntries(t *testing.T) {
	man, err := Parse(`{:libraries [{:name "burp" :version "0.0.2"}
	                          {:name "async" :version "0.0.1" :git "git@github.com:davidhanley/ASYNC.git"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	if len(man.Libraries) != 2 {
		t.Fatalf("libraries: %#v", man.Libraries)
	}
	if got := man.Libraries[0]; got.Name != "burp" || got.Version != "0.0.2" || got.Git != "" {
		t.Fatalf("library[0]: %#v", got)
	}
	if got := man.Libraries[1]; got.Name != "async" || got.Version != "0.0.1" || got.Git != "git@github.com:davidhanley/ASYNC.git" {
		t.Fatalf("library[1]: %#v", got)
	}
}

func TestParseLibrariesRejectsInvalidVersion(t *testing.T) {
	_, err := Parse(`{:libraries [{:name "burp" :version "v0.0.2"}]}`)
	if err == nil || !strings.Contains(err.Error(), "Major.Minor.Tweak") {
		t.Fatalf("expected semver format error, got %v", err)
	}
}

func TestParseRejectsUnknownKey(t *testing.T) {
	_, err := Parse(`{:libraries ["csv"] :wat 1}`)
	if err == nil || !strings.Contains(err.Error(), "unknown muse key") {
		t.Fatalf("expected unknown key, got %v", err)
	}
}

func TestParseReplConfig(t *testing.T) {
	man, err := Parse(`{:libraries [] :repl {:port 12345}}`)
	if err != nil {
		t.Fatal(err)
	}
	if man.Repl == nil || man.Repl.Port != 12345 {
		t.Fatalf("repl config: %#v", man.Repl)
	}
}

func TestParseExecutableName(t *testing.T) {
	man, err := Parse(`{:libraries [] :executable-name "frs"}`)
	if err != nil {
		t.Fatal(err)
	}
	if man.ExecutableName != "frs" {
		t.Fatalf("executable name: %q", man.ExecutableName)
	}
}

func TestParseRejectsInvalidExecutableName(t *testing.T) {
	tests := []string{
		`{:libraries [] :executable-name 123}`,
		`{:libraries [] :executable-name ""}`,
		`{:libraries [] :executable-name "   "}`,
	}
	for _, source := range tests {
		if _, err := Parse(source); err == nil {
			t.Errorf("Parse(%s) succeeded", source)
		}
	}
}

func TestParseReplOmittedOrEmpty(t *testing.T) {
	omitted, err := Parse(`{:libraries []}`)
	if err != nil {
		t.Fatal(err)
	}
	if omitted.Repl != nil {
		t.Fatalf("omitted repl config: %#v", omitted.Repl)
	}
	empty, err := Parse(`{:libraries [] :repl {}}`)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Repl == nil || empty.Repl.Port != 0 {
		t.Fatalf("empty repl config: %#v", empty.Repl)
	}
}

func TestParseRejectsInvalidReplConfig(t *testing.T) {
	tests := []string{
		`{:repl {:port 0}}`,
		`{:repl {:port -1}}`,
		`{:repl {:port 65536}}`,
		`{:repl {:port "123"}}`,
		`{:repl {:wat 123}}`,
		`{:repl 123}`,
	}
	for _, source := range tests {
		if _, err := Parse(source); err == nil {
			t.Errorf("Parse(%s) succeeded", source)
		}
	}
}

func TestParseRejectsNonMap(t *testing.T) {
	_, err := Parse(`["csv"]`)
	if err == nil || !strings.Contains(err.Error(), "FLAG map") {
		t.Fatalf("expected map error, got %v", err)
	}
}

func TestDefaultCSVRepo(t *testing.T) {
	if got := defaultGitRepos["csv"]; got != "https://github.com/davidhanley/CSV.git" {
		t.Fatalf("csv remote: %q", got)
	}
}

func TestDefaultLibraryRepos(t *testing.T) {
	cases := map[string]string{
		"ace":  "https://github.com/davidhanley/ACE-FLAG.git",
		"burp": "https://github.com/davidhanley/BURP-FLAG.git",
	}
	for k, want := range cases {
		if got := defaultGitRepos[k]; got != want {
			t.Fatalf("%s remote: %q", k, got)
		}
	}
}

func TestLibraryName(t *testing.T) {
	cases := map[string]string{
		"csv": "csv",
		"https://github.com/davidhanley/flag-csv.git": "csv",
		"https://github.com/davidhanley/CSV.git":      "CSV",
		"/tmp/flag-http":                              "http",
	}
	for in, want := range cases {
		if got := libraryName(in); got != want {
			t.Errorf("libraryName(%q)=%q want %q", in, got, want)
		}
	}
}

func TestPrepareFetchesGitLibrary(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	cache := t.TempDir()
	t.Setenv("MUSE_CACHE", cache)

	libRepo := t.TempDir()
	libFile := filepath.Join(libRepo, "libraries")
	if err := os.MkdirAll(libFile, 0o755); err != nil {
		t.Fatal(err)
	}
	src := `{:namespace "demo"
 :exports   [ping]}
(defn ping [] :ok)
`
	if err := os.WriteFile(filepath.Join(libFile, "demo.lib"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	initGitRepo(t, libRepo)

	project := t.TempDir()
	musePath := filepath.Join(project, "project.muse")
	body := `{:libraries ["` + libRepo + `"]}
`
	if err := os.WriteFile(musePath, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	dir, err := Prepare(musePath)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if dir != project {
		t.Fatalf("project dir: got %q want %q", dir, project)
	}
	got, err := os.ReadFile(filepath.Join(project, "libraries", "demo.lib"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), `:namespace "demo"`) {
		t.Fatalf("materialized lib:\n%s", got)
	}
}

func TestPrepareFetchesVersionedBranch(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	cache := t.TempDir()
	t.Setenv("MUSE_CACHE", cache)

	libRepo := t.TempDir()
	libFile := filepath.Join(libRepo, "libraries")
	if err := os.MkdirAll(libFile, 0o755); err != nil {
		t.Fatal(err)
	}
	mainSrc := `{:namespace "demo"
 :exports   [ping]}
(defn ping [] :main)
`
	if err := os.WriteFile(filepath.Join(libFile, "demo.lib"), []byte(mainSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	initGitRepo(t, libRepo)
	runGit(t, libRepo, "checkout", "-qb", "0.0.1")
	versionSrc := `{:namespace "demo"
 :exports   [ping]}
(defn ping [] :v001)
`
	if err := os.WriteFile(filepath.Join(libFile, "demo.lib"), []byte(versionSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, libRepo, "add", ".")
	runGit(t, libRepo, "commit", "-qm", "v0.0.1")
	runGit(t, libRepo, "checkout", "-q", "main")

	project := t.TempDir()
	musePath := filepath.Join(project, "project.muse")
	body := `{:libraries [{:name "demo" :version "0.0.1" :git "` + libRepo + `"}]}
`
	if err := os.WriteFile(musePath, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Prepare(musePath); err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(project, "libraries", "demo.lib"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), ":v001") {
		t.Fatalf("materialized versioned lib:\n%s", got)
	}
}

func TestFindMuseFileAndDir(t *testing.T) {
	dir := t.TempDir()
	musePath := filepath.Join(dir, "app.muse")
	if err := os.WriteFile(musePath, []byte(`{:libraries []}`), 0o644); err != nil {
		t.Fatal(err)
	}
	flagPath := filepath.Join(dir, "main.flag")
	if err := os.WriteFile(flagPath, []byte(`{:namespace "main"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if p, ok := Find(musePath); !ok || p != musePath {
		t.Fatalf("Find muse file: %q %v", p, ok)
	}
	if p, ok := Find(dir); !ok || p != musePath {
		t.Fatalf("Find dir: %q %v", p, ok)
	}
	if p, ok := Find(flagPath); !ok || p != musePath {
		t.Fatalf("Find flag file: %q %v", p, ok)
	}
}

func TestMaterializeBundledLibraries(t *testing.T) {
	dir := t.TempDir()
	if err := MaterializeBundledLibraries(dir); err != nil {
		t.Fatalf("MaterializeBundledLibraries: %v", err)
	}
	for _, path := range []string{
		filepath.Join(dir, "libraries", "async.lib"),
		filepath.Join(dir, "libraries", "compiler", "lower.lib"),
	} {
		if st, err := os.Stat(path); err != nil || st.IsDir() {
			t.Fatalf("expected bundled lib file %s", path)
		}
	}
}

func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "muse@example.com")
	runGit(t, dir, "config", "user.name", "muse")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-qm", "lib")
	// CI runners default to master; versioned fetches check out main.
	runGit(t, dir, "branch", "-M", "main")
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}
