package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

type benchRow struct {
	name     string
	ns       int64
	checksum string
	why      string
}

var benchWhy = map[string]string{
	"loop-sum":              "tight loop/recur: (inc i) and (+ acc i) only",
	"eager-range-sum":       "int64 range cursor; each yielded long is still a boxed Value",
	"lazy-range-sum":        "infinite :range cursor; Clojure still chunks 32",
	"lazy-map-inc":          "lazy map over (range) — FRS fractions/scores path",
	"ratio-scores":          "FRS (map #(/ 5 (+ 5 %)) (range)) then * base; boxed ratios",
	"keyword-gets":          "keyword lookup on persistent maps (every FRS athlete field)",
	"nested-keyword":        "(:race-name (:header m)) nested gets",
	"assoc-scores":          "assoc of :header/:points-scored/:overall-rank (add-scores-and-rank)",
	"group-by-name":         "group-by :name (compute-sex-results); names repeat every 50",
	"group-by-unique":       "group-by (str i) over (range n): many unique string keys",
	"map-literal":           "4-key keyword literal: inlinable NewMapLit4 + KeywordGetLit4",
	"mapcat-filter":         "mapcat + filter by :sex",
	"sort-by-points":        "sort-by on maps",
	"juxt-keys":             "(juxt :name :age) distinct-athletes keys",
	"string-pipeline":       "trim + upper-case (CSV cleaning)",
	"apply-max":             "(apply max (range n)): boxed Values vs Clojure primitive LongRange",
	"frs-score-shape":       "lazy scores + assoc + group-by — FRS inner loop without I/O",
	"keyword-call":          "(sex m) bound keyword Call1 — no nth/mod",
	"nth-loop":              "(nth xs 1) in a tight loop",
	"mod-loop":              "(mod i 2) in a tight loop",
	"sorted-map-assoc":      "assoc 0..n-1 into (sorted-map) vs Clojure PersistentTreeMap",
	"sorted-set-conj":       "conj 0..n-1 into (sorted-set) vs Clojure PersistentTreeSet",
	"group-by-nested":       "group-by (:race-name (:header r)) — distinct-by-race-max-points",
	"sort-by-desc":          "sort-by :points-scored > / :total > after scoring",
	"max-key-groups":        "apply max-key :points-scored per race-name group",
	"athlete-row":           "select-keys/merge/reduce+/apply max — create-athlete-row",
	"group-by-vals":         "mapcat rest after group-by :name",
	"partition-ages":        "partition-when on sorted :age (transient arrays vs Clojure vectors)",
	"array-conj-grow":       "FLAG conj! on transient []; Clojure persistent conj on [] (vector)",
	"str-nested-maps":       "(println races) / str of nested athlete maps after load",
	"frs-sex-results":       "simplified compute-sex-results (no partition-athlete / create-row)",
	"frs-partition-athlete": "FRS partition-athlete: sort-by :age + partition-when ages-compatible?",
	"frs-distinct-race":     "FRS distinct-by-race-max-points: nested group-by + max-key + sort-by >",
	"frs-create-row":        "FRS create-athlete-row: select-keys/merge/take/reduce+/keep/max",
	"frs-add-row-ranks":     "FRS add-row-ranks: loop/assoc index+color on sorted :total",
	"frs-compute-sex":       "FRS compute-sex-results: (sex race), scores, partition, rows, vec",
	"frs-overall-12":        "make-sheets CPU: 3 categories × 4 sexes of compute-sex-results",
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "lispbench: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	root, err := repoRoot()
	if err != nil {
		return err
	}
	example := filepath.Join(root, "examples", "lispbench")
	flagBin := filepath.Join(os.TempDir(), "flag-lispbench")

	fmt.Fprintln(os.Stderr, "lispbench: building FLAG binary")
	build := exec.Command("go", "run", "./cmd/flag-lang", "build", filepath.Join(example, "main.flag"), "-o", flagBin)
	build.Dir = root
	build.Stderr = os.Stderr
	if out, err := build.Output(); err != nil {
		return fmt.Errorf("flag build: %w\n%s", err, out)
	}
	defer os.Remove(flagBin)

	fmt.Fprintln(os.Stderr, "lispbench: running FLAG")
	flagRows, err := runBenches(exec.Command(flagBin))
	if err != nil {
		return fmt.Errorf("flag run: %w", err)
	}

	clj, err := clojureCmd(example)
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "lispbench: running Clojure")
	cljRows, err := runBenches(clj)
	if err != nil {
		return fmt.Errorf("clojure run: %w", err)
	}

	printTable(flagRows, cljRows)
	return nil
}

func clojureCmd(example string) (*exec.Cmd, error) {
	script := filepath.Join(example, "lispbench.clj")
	if _, err := exec.LookPath("clojure"); err == nil {
		return exec.Command("clojure", "-M", "-i", script), nil
	}
	if _, err := exec.LookPath("clj"); err == nil {
		return exec.Command("clj", "-M", "-i", script), nil
	}
	return nil, fmt.Errorf("clojure/clj not on PATH")
}

func runBenches(cmd *exec.Cmd) (map[string]benchRow, error) {
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%w\n%s", err, strings.TrimSpace(string(out)))
	}
	rows := map[string]benchRow{}
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "BENCH ") {
			continue
		}
		fields := strings.SplitN(line, " ", 4)
		if len(fields) != 4 {
			return nil, fmt.Errorf("bad BENCH line: %q", line)
		}
		ns, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("bad ns in %q: %w", line, err)
		}
		name := fields[1]
		rows[name] = benchRow{name: name, ns: ns, checksum: fields[3], why: benchWhy[name]}
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("no BENCH lines in output:\n%s", out)
	}
	return rows, nil
}

func benchRatio(flagNs, cljNs int64) float64 {
	if cljNs <= 0 {
		return 0
	}
	return float64(flagNs) / float64(cljNs)
}

func printTable(flagRows, cljRows map[string]benchRow) {
	names := make([]string, 0, len(flagRows))
	for name := range flagRows {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		ri := benchRatio(flagRows[names[i]].ns, cljRows[names[i]].ns)
		rj := benchRatio(flagRows[names[j]].ns, cljRows[names[j]].ns)
		if ri != rj {
			return ri > rj
		}
		return names[i] < names[j]
	})

	fmt.Printf("%-22s %10s %10s %9s  %s\n", "bench", "flag_ms", "clj_ms", "flag/clj", "why (FRS-related)")
	fmt.Println(strings.Repeat("-", 110))
	var flagSum, cljSum float64
	for _, name := range names {
		fr, ok := flagRows[name]
		if !ok {
			fmt.Printf("%-22s missing FLAG row\n", name)
			continue
		}
		cr, ok := cljRows[name]
		if !ok {
			fmt.Printf("%-22s missing Clojure row\n", name)
			continue
		}
		if fr.checksum != cr.checksum {
			fmt.Printf("%-22s checksum mismatch flag=%s clj=%s\n", name, fr.checksum, cr.checksum)
		}
		flagMs := float64(fr.ns) / 1e6
		cljMs := float64(cr.ns) / 1e6
		flagSum += flagMs
		cljSum += cljMs
		ratio := 0.0
		if cljMs > 0 {
			ratio = flagMs / cljMs
		}
		fmt.Printf("%-22s %10.1f %10.1f %8.1fx  %s\n", name, flagMs, cljMs, ratio, fr.why)
	}
	ratio := 0.0
	if cljSum > 0 {
		ratio = flagSum / cljSum
	}
	fmt.Println(strings.Repeat("-", 110))
	fmt.Printf("%-22s %10.1f %10.1f %8.1fx  total (same work, in-process; JVM startup excluded)\n",
		"TOTAL", flagSum, cljSum, ratio)
}

func repoRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		wd, err := os.Getwd()
		return wd, err
	}
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found from %s", file)
		}
		dir = parent
	}
}
