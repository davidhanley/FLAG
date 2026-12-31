package compiler

import (
	"fmt"
	"strings"
	"testing"
)

func TestCompilePrintProgram(t *testing.T) {
	output, err := Compile(`
(ns hello.core)
(println "Hello")
(print 42)
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"package main",
		`flagrt "flag-lang/runtime"`,
		`fmt.Println(flagrt.Str("Hello"))`,
		"flagrt.Print(flagLong_42)",
		"// Source namespace: hello.core",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileTokensPrintProgram(t *testing.T) {
	output, err := CompileTokens(TokenizeSourceToChannel(`
(ns hello.core)
(println "Hello")
(print 42)
`))
	if err != nil {
		t.Fatalf("CompileTokens returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"package main",
		`fmt.Println(flagrt.Str("Hello"))`,
		"flagrt.Print(flagLong_42)",
		"// Source namespace: hello.core",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileDocstringsArePreservedAsComments(t *testing.T) {
	output, err := Compile(`
(defn greet "Say hi" [name] name)
(def msg "A greeting" 42)
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"// Say hi",
		"// A greeting",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileKeywordArgsUseKWGetNotMap(t *testing.T) {
	output, err := Compile(`
(defn kw-add [a b & {:keys [c] :or {c 0}}]
  (+ a b c))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	// Check that CheckKWArgs and KWGet are called, possibly on a local kvs variable
	if !strings.Contains(got, "flagrt.CheckKWArgs(") {
		t.Fatalf("generated Go did not contain CheckKWArgs call:\n%s", got)
	}
	if !strings.Contains(got, "flagrt.KWGet(") {
		t.Fatalf("generated Go did not contain KWGet call:\n%s", got)
	}
	if strings.Contains(got, "flagrt.NewMap(args[2:]...)") {
		t.Fatalf("kwargs rest allocated a map:\n%s", got)
	}
	if !strings.Contains(got, "flagrt.StripLeadingAmpersand(") {
		t.Fatalf("generated Go did not strip optional & for kwargs-only:\n%s", got)
	}
}

func TestCompileMixedRestKeywordArgs(t *testing.T) {
	output, err := Compile(`
(defn rest-kw [a & xs & {:keys [k] :or {k 0}}]
  [a xs k])
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	for _, want := range []string{
		"flagrt.SplitRestKWArgs(",
		"flagrt.CheckKWArgs(",
		"flagrt.KWGet(",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "flagrt.NewMap(") && strings.Contains(got, "SplitRestKWArgs") {
		// :or / keys should not allocate a kwargs map
	}
	if strings.Contains(got, "flagrt.NewMap(args[") {
		t.Fatalf("mixed kwargs allocated a map from args:\n%s", got)
	}
}

func TestCompileChecksKnownCallSignatures(t *testing.T) {
	failures := []struct {
		name string
		src  string
		want string
	}{
		{
			"fixed arity",
			`(defn add2 [a b] (+ a b))
(add2 1)`,
			"expects exactly 2 arguments",
		},
		{
			"multiple arities",
			`(defn pick ([x] x) ([x y] y))
(pick 1 2 3)`,
			"expects 1 or 2 arguments",
		},
		{
			"rest minimum",
			`(defn rest-call [a b & xs] xs)
(rest-call 1)`,
			"expects at least 2 arguments",
		},
		{
			"kwargs minimum",
			`(defn kwargs-call [a b & {:keys [c]}] c)
(kwargs-call 1)`,
			"expects at least 2 arguments",
		},
		{
			"unknown literal keyword",
			`(defn kwargs-call [a & {:keys [known]}] known)
(kwargs-call 1 :other 2)`,
			"kwargs-call unknown keyword argument :other",
		},
		{
			"odd kwargs",
			`(defn kwargs-call [a & {:keys [known]}] known)
(kwargs-call 1 :known)`,
			"keyword arguments expect even key/value pairs",
		},
		{
			"mixed unknown keyword",
			`(defn mixed-call [a & xs & {:keys [known]}] known)
(mixed-call 1 2 & :other 3)`,
			"mixed-call unknown keyword argument :other",
		},
		{
			"mixed odd kwargs",
			`(defn mixed-call [a & xs & {:keys [known]}] known)
(mixed-call 1 2 & :known)`,
			"keyword arguments expect even key/value pairs",
		},
	}
	for _, tc := range failures {
		t.Run(tc.name, func(t *testing.T) {
			_, warnings, err := CompileWithWarnings(tc.src)
			if err != nil {
				t.Fatalf("Compile returned error for warning: %v", err)
			}
			joined := strings.Join(warnings, "\n")
			if !strings.Contains(joined, tc.want) {
				t.Fatalf("warnings %q did not contain %q", joined, tc.want)
			}
		})
	}
}

func TestCompileKnownCallSignatureHappyPaths(t *testing.T) {
	src := `(defn add2 [a b] (+ a b))
(defn kwargs-call [a & {:keys [known]}] known)
(defn mixed-call [a & xs & {:keys [known]}] [xs known])
(declare later)
(defn forward-caller [] (later 1 2 3))
(defn later [a] a)
(add2 1 2)
(kwargs-call 1 :known 2)
(kwargs-call 1 (keyword "computed") 2)
(kwargs-call 1 & :known 2)
(mixed-call 1 2 3 :trailing 4)
(mixed-call 1 2 3 & :known 4)
(apply kwargs-call [1 :ignored 2])
(let [kwargs-call (fn [& xs] xs)]
  (kwargs-call :unchecked 1))`
	_, warnings, err := CompileWithWarnings(src)
	if err != nil {
		t.Fatalf("Compile returned error for valid or dynamic calls: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}
}

func TestCompileThreadLastEmptyCall(t *testing.T) {
	output, err := Compile(`
(defn drop-heads [groups]
  (->> groups
       (mapcat rest)
       (map identity)
       (vec)))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	if !strings.Contains(got, "Vec(") && !strings.Contains(got, "vec") {
		t.Fatalf("generated Go did not contain vec expansion:\n%s", got)
	}
}

func TestCompileDocstringDefmacroStillExpands(t *testing.T) {
	output, err := Compile(`
(defmacro identity "Return the argument unchanged" [x] x)
(println (identity 7))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	if !strings.Contains(got, `fmt.Println(flagrt.Str(flagLong_7))`) {
		t.Fatalf("generated Go did not contain expected macro expansion:\n%s", got)
	}
}

func TestCompileMultiArityDefmacro(t *testing.T) {
	output, err := Compile(`
(defmacro pick
  ([x] x)
  ([_ y] y))
(println (pick 1))
(println (pick 1 2))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		`fmt.Println(flagrt.Str(flagLong_1))`,
		`fmt.Println(flagrt.Str(flagLong_2))`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileMultiArityDefn(t *testing.T) {
	output, err := Compile(`
(defn add-m
  ([x] x)
  ([x y] (+ x y)))
(println (add-m 1))
(println (add-m 1 2))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"func add_m_arity_1(",
		"func add_m_arity_2(",
		"func add_m_variadic(args ...flagrt.Value)",
		"len(args) == 1",
		"len(args) == 2",
		"add-m expects 1 or 2 arguments",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileUnusedBindingsAreDiscarded(t *testing.T) {
	output, err := Compile(`
(defn drop-second [x _y] x)
(println (drop-second 1 2))
(println ((fn [a _b _] a) 3 4 5))
(println (let [_k 9] 1))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"_ = _y",
		"_ = _b",
		"_ = args[",
		"var _k =",
		"_ = _k",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileDeftestAndAssertions(t *testing.T) {
	output, err := Compile(`
(deftest sample-test
  (testing "inner"
    (let [x 1]
      (is (= x 1))
      (is (= x 2) "x should be 2"))))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"func sample_test() flagrt.Value {",
		"func runFlagTestCase(tc flagTestCase) (passed bool) {",
		`panic("at 5:7: (= x 1)")`,
		`panic("at 6:7: x should be 2")`,
		"return flagrt.NilValue",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileMainDefnBecomesProgramEntryPoint(t *testing.T) {
	output, err := Compile(`
(defn main [& _args]
  (println "running"))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"func flag_main_variadic(args ...flagrt.Value) flagrt.Value {",
		`args := make([]flagrt.Value, 0, len(os.Args)-1)`,
		`_ = flagrt.Call(flag_main, args...)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileGoWithoutAsyncImportFails(t *testing.T) {
	_, err := Compile(`
{:namespace "x"}
(go (println "nope"))
`)
	if err == nil {
		t.Fatal("expected unknown symbol without async import")
	}
}

func TestCompileModuleMainIsProgramEntryPoint(t *testing.T) {
	output, err := Compile(`
{:namespace "app"}
(defn main [& _args]
  (println "running"))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	for _, want := range []string{
		"func app__flag_main_variadic",
		`_ = flagrt.Call(app__flag_main, args...)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileDefnDashRejected(t *testing.T) {
	_, err := Compile(`
(defn- hidden-helper [x] (+ x 1))
`)
	if err == nil {
		t.Fatal("expected defn- to be rejected")
	}
	if !strings.Contains(err.Error(), "defn- is not supported") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCompileLetOrDefaultAndListDestructure(t *testing.T) {
	output, err := Compile(`
(defn use-or []
  (let [{:keys [a] :or {a (+ 1 2)}} {}]
    a))
(defn use-list []
  (let [(a b) [1 2]]
    (+ a b)))
`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	got := string(output)
	for _, want := range []string{
		"flagrt.Get(",
		"flagrt.Add(flagLong_1, flagLong_2)",
		"flagrt.SeqFirst(",
		"flagrt.SeqRest(",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in:\n%s", want, got)
		}
	}
}

func TestCompileDeclareThenDefn(t *testing.T) {
	out, err := Compile(`
(declare later)
(defn later [] 7)
(println (later))
`)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	got := string(out)
	if !strings.Contains(got, "func later_arity_0") {
		t.Fatalf("missing later fn:\n%s", got)
	}
}

func TestCompileDeclareRejectsNonSymbol(t *testing.T) {
	_, err := Compile(`(declare 1)`)
	if err == nil || !strings.Contains(err.Error(), "declare expects symbols") {
		t.Fatalf("expected symbol error, got %v", err)
	}
}

func TestCompileDeclareRejectsEmpty(t *testing.T) {
	_, err := Compile(`(declare)`)
	if err == nil || !strings.Contains(err.Error(), "declare expects one or more names") {
		t.Fatalf("expected empty declare error, got %v", err)
	}
}

func TestCompilePrintProgramWithMixedWhitespace(t *testing.T) {
	output, err := Compile(`
		(ns   hello.core)
		(println
			"Hello")
		(print   42)
	`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		`fmt.Println(flagrt.Str("Hello"))`,
		"flagrt.Print(flagLong_42)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileRejectsUnsupportedForms(t *testing.T) {
	_, err := Compile("(monitor-enter 1)")
	if err == nil {
		t.Fatal("Compile succeeded for unsupported form")
	}
}

func TestCompileTryCatchGeneratesRecover(t *testing.T) {
	output, err := Compile(`
(println
  (try
    (throw "nope")
    (catch Exception e e)
    (finally 1)))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	for _, want := range []string{
		"recover()",
		`flagrt.CatchMatches("Exception", __flag_thrown)`,
		"flagrt.PanicValue(r)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileCatchOutsideTryFails(t *testing.T) {
	_, err := Compile("(catch Exception e e)")
	if err == nil {
		t.Fatal("Compile succeeded for catch outside try")
	}
	if !strings.Contains(err.Error(), "catch used outside try") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCompileUnknownCatchTypeFails(t *testing.T) {
	_, err := Compile("(try (throw 1) (catch ArithmeticException e e))")
	if err == nil {
		t.Fatal("Compile succeeded for unknown catch type")
	}
	if !strings.Contains(err.Error(), "unknown catch type") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCompileCatchAfterFinallyFails(t *testing.T) {
	_, err := Compile("(try 1 (finally 2) (catch Exception e e))")
	if err == nil {
		t.Fatal("Compile succeeded for catch after finally")
	}
	if !strings.Contains(err.Error(), "catch and finally") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCompileLoopRecurGeneratesIterativeCode(t *testing.T) {
	output, err := Compile(`
(println
  (loop [n 3 acc 0]
    (if (= n 0)
      acc
      (recur (- n 1) (+ acc n)))))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"for {",
		"continue",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "UnwrapRecur") || strings.Contains(got, "NewRecur") {
		t.Fatalf("compiled loop still boxes recur:\n%s", got)
	}
}

func TestCompileIncDecInternsLongs(t *testing.T) {
	output, err := Compile(`(println (inc 0) (dec 1))`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	for _, want := range []string{
		"flagrt.Inc(",
		"flagrt.Dec(",
		"flagLong_0",
		"flagLong_1",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "Inc_arity_1") {
		t.Fatalf("inc still used prologue:\n%s", got)
	}
}

func TestCompileRejectsRecurOutsideLoop(t *testing.T) {
	_, err := Compile(`(recur 1)`)
	if err == nil {
		t.Fatal("expected recur outside loop to fail")
	}
	if !strings.Contains(err.Error(), "recur can only be used within loop or fn") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCompileRejectsNonTailRecur(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"outside", `(recur 1)`, "within loop or fn"},
		{"do-not-last", `(println (loop [x 1] (do (recur 2) x)))`, "tail position"},
		{"if-test", `(println (loop [x 1] (if (recur 2) 1 2)))`, "tail position"},
		{"let-binding", `(println (loop [x 1] (let [y (recur 2)] y)))`, "tail position"},
		{"call-arg", `(println (loop [x 1] (+ (recur 2) 1)))`, "tail position"},
		{"vector", `(println (loop [x 1] [(recur 2)]))`, "tail position"},
		{"when-not-last", `(println (loop [n 0] (when (< n 3) (recur (inc n))) n))`, "tail position"},
		{"try-body", `(println (loop [x 1] (try (recur 2) (catch Exception e e))))`, "across try"},
		{"catch", `(println (loop [x 1] (try 1 (catch Exception e (recur 2)))))`, "across try"},
		{"finally", `(println (loop [x 1] (try 1 (finally (recur 2)))))`, "across try"},
		{"arity-loop", `(println (loop [x 1] (recur 1 2)))`, "expects 1"},
		{"arity-inner-loop", `(println (loop [x 1] (loop [y 1] (recur 1 2))))`, "expects 1"},
		{"arity-fn", `(defn f [x] (recur))`, "expects 1"},
		{"arity-zero-fn", `(println ((fn [] (recur 1))))`, "expects 0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Compile(tc.src)
			if err == nil {
				t.Fatalf("expected compile error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestCompileFnRecurGeneratesIterativeCode(t *testing.T) {
	output, err := Compile(`
(defn countdown [n]
  (if (= n 0)
    n
    (recur (- n 1))))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	for _, want := range []string{
		"for {",
		"continue",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "UnwrapRecur") || strings.Contains(got, "NewRecur") {
		t.Fatalf("compiled fn still boxes recur:\n%s", got)
	}
}

func TestCompileRestRecurKeepsRestOutsideLoop(t *testing.T) {
	output, err := Compile(`
(defn rest-len [n & xs]
  (if (seq xs)
    (recur (inc n) (next xs))
    n))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	fnStart := strings.Index(got, "func rest_len_variadic")
	if fnStart < 0 {
		t.Fatalf("missing rest_len_variadic:\n%s", got)
	}
	fn := got[fnStart:]
	if i := strings.Index(fn, "\nfunc "); i > 0 {
		fn = fn[:i]
	}
	restIdx := strings.Index(fn, "flagrt.NewArray(")
	forIdx := strings.Index(fn, "for {")
	if restIdx < 0 || forIdx < 0 || restIdx > forIdx {
		t.Fatalf("expected rest NewArray before for loop:\n%s", fn)
	}
	if !strings.Contains(fn, "continue") {
		t.Fatalf("expected continue in rest recur:\n%s", fn)
	}
}

func TestCompileLoopInsideTryAllowsRecur(t *testing.T) {
	_, err := Compile(`
(defn f []
  (try
    (loop [n 0]
      (if (= n 3) n (recur (inc n))))
    (catch Exception e e)))
`)
	if err != nil {
		t.Fatalf("loop inside try should allow recur: %v", err)
	}
}

func TestCompileVariadicSelfReferenceUsesFunctionSymbol(t *testing.T) {
	output, err := Compile(`
(defn walkself [x & more]
  (if x
    (apply walkself more)
    0))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	if !strings.Contains(got, "flagrt.Apply(flagrt.NewFunction(walkself_variadic),") {
		t.Fatalf("expected self function value reference to use walkself_variadic:\n%s", got)
	}
	if strings.Contains(got, "flagrt.Apply(walkself,") {
		t.Fatalf("expected no self value var reference in variadic recursion path:\n%s", got)
	}
}

func TestCompileVariadicSelfCallUsesDirectVariadicFunction(t *testing.T) {
	output, err := Compile(`
(defn countdown [n & more]
  (if (= n 0)
    0
    (countdown (- n 1))))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	if !strings.Contains(got, "countdown_variadic(flagrt.Sub(n, flagLong_1))") {
		t.Fatalf("expected direct variadic self-call lowering:\n%s", got)
	}
	if strings.Contains(got, "flagrt.Call(countdown,") {
		t.Fatalf("expected no runtime self-call through value var:\n%s", got)
	}
}

func TestCompileRestPreludeCallsUseVariadic(t *testing.T) {
	output, err := Compile(`
(defn use-rest [xs]
  (mapcat rest xs))
(println (interleave [1] [2]))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	for _, want := range []string{
		"flagrt.FnMapCat(",
		"flagrt.FnInterleave(",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing builtin rest call %q:\n%s", want, got)
		}
	}
	for _, refuse := range []string{
		"mapcat_variadic(",
		"interleave_variadic(",
		"mapcat_arity_2(",
		"interleave_arity_2(",
	} {
		if strings.Contains(got, refuse) {
			t.Fatalf("prologue rest fn leaked into compile %q:\n%s", refuse, got)
		}
	}
}

func TestCompileIfUsesResultVarNotIIFE(t *testing.T) {
	output, err := Compile(`
(defn choose [x]
  (if x 1 2))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	if !strings.Contains(got, "var if_result_1 flagrt.Value") {
		t.Fatalf("expected if result var:\n%s", got)
	}
	if !strings.Contains(got, "if flagrt.IsTruthy(x)") {
		t.Fatalf("expected Go if:\n%s", got)
	}
	arityStart := strings.Index(got, "func choose_arity_1")
	if arityStart < 0 {
		t.Fatalf("missing arity function:\n%s", got)
	}
	arity := got[arityStart:]
	if end := strings.Index(arity[1:], "\nfunc "); end >= 0 {
		arity = arity[:end+1]
	}
	if strings.Contains(arity, "func() flagrt.Value") {
		t.Fatalf("if still compiled as IIFE:\n%s", arity)
	}
}

func TestCompilePrintMultipleArguments(t *testing.T) {
	output, err := Compile(`(print "hello" "world")`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	if !strings.Contains(got, `flagrt.Print("hello", "world")`) {
		t.Fatalf("generated Go did not contain multi-arg print:\n%s", got)
	}
	if strings.Contains(got, "fmt.Print") {
		t.Fatalf("print should not use fmt.Print:\n%s", got)
	}
}

func TestCompileMapLiteralBoxesBool(t *testing.T) {
	output, err := Compile("(println {:a (< 1 2)})")
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	if !strings.Contains(got, "flagrt.NewBool(flagrt.Lt(") {
		t.Fatalf("map bool not boxed:\n%s", got)
	}
}

func TestCompileMapLiteralErrorIncludesLocation(t *testing.T) {
	_, err := Compile("(println {:a (defer (fn [] 1))})")
	if err == nil {
		t.Fatal("Compile succeeded for invalid map literal")
	}
	if !strings.Contains(err.Error(), "map literal entries must evaluate to Value at 1:") {
		t.Fatalf("expected location in error, got: %v", err)
	}
}

func TestCompileOrExpandsToLetIf(t *testing.T) {
	output, err := Compile(`
(defn choose [x y]
  (or x y))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	arityStart := strings.Index(got, "func choose_arity_2")
	if arityStart < 0 {
		t.Fatalf("missing arity function:\n%s", got)
	}
	arity := got[arityStart:]
	if end := strings.Index(arity[1:], "\nfunc "); end >= 0 {
		arity = arity[:end+1]
	}
	if !strings.Contains(arity, "or_tmp") {
		t.Fatalf("expected or macro to bind or-tmp:\n%s", arity)
	}
	if !strings.Contains(arity, "if flagrt.IsTruthy(or_tmp)") {
		t.Fatalf("expected or macro to expand to if:\n%s", arity)
	}
	if !strings.Contains(arity, "var let_result_") {
		t.Fatalf("expected flattened let result var:\n%s", arity)
	}
	if strings.Contains(arity, "func() flagrt.Value") {
		t.Fatalf("or/let still compiled as IIFE:\n%s", arity)
	}
}

func TestCompileAndExpandsToLetIf(t *testing.T) {
	output, err := Compile(`
(defn choose [x y]
  (and x y))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	arityStart := strings.Index(got, "func choose_arity_2")
	if arityStart < 0 {
		t.Fatalf("missing arity function:\n%s", got)
	}
	arity := got[arityStart:]
	if end := strings.Index(arity[1:], "\nfunc "); end >= 0 {
		arity = arity[:end+1]
	}
	if !strings.Contains(arity, "and_tmp") {
		t.Fatalf("expected and macro to bind and-tmp:\n%s", arity)
	}
	if !strings.Contains(arity, "if flagrt.IsTruthy(and_tmp)") {
		t.Fatalf("expected and macro to expand to if:\n%s", arity)
	}
	if strings.Contains(arity, "func() flagrt.Value") {
		t.Fatalf("and/let still compiled as IIFE:\n%s", arity)
	}
}

func TestCompileLetUsesResultVarNotIIFE(t *testing.T) {
	output, err := Compile(`
(defn wrap [x]
  (let [y x]
    y))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	arityStart := strings.Index(got, "func wrap_arity_1")
	if arityStart < 0 {
		t.Fatalf("missing arity function:\n%s", got)
	}
	arity := got[arityStart:]
	if end := strings.Index(arity[1:], "\nfunc "); end >= 0 {
		arity = arity[:end+1]
	}
	if !strings.Contains(arity, "var let_result_") {
		t.Fatalf("expected let result var:\n%s", arity)
	}
	if strings.Contains(arity, "func() flagrt.Value") {
		t.Fatalf("let still compiled as IIFE:\n%s", arity)
	}
}

func TestCompileLetShadowsParam(t *testing.T) {
	output, err := Compile(`
(defn shadow [x]
  (let [x 1]
    x))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	arityStart := strings.Index(got, "func shadow_arity_1")
	if arityStart < 0 {
		t.Fatalf("missing arity function:\n%s", got)
	}
	arity := got[arityStart:]
	if end := strings.Index(arity[1:], "\nfunc "); end >= 0 {
		arity = arity[:end+1]
	}
	if !strings.Contains(arity, "{\n") {
		t.Fatalf("expected Go block so let can shadow the parameter:\n%s", arity)
	}
	if strings.Contains(arity, "func() flagrt.Value") {
		t.Fatalf("shadowing let still compiled as IIFE:\n%s", arity)
	}
}

func TestCompileForBodyLetStmtsStayInCallback(t *testing.T) {
	output, err := Compile(`
(defn cells [xs]
  (for [cell xs]
    (or cell "")))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	bindAt := strings.Index(got, "cell := args[0]")
	if bindAt < 0 {
		t.Fatalf("missing for binding:\n%s", got)
	}
	useAt := strings.Index(got[bindAt:], "or_tmp = cell")
	if useAt < 0 {
		useAt = strings.Index(got[bindAt:], "var or_tmp = cell")
	}
	if useAt < 0 {
		t.Fatalf("expected or/let to use cell inside the for callback:\n%s", got)
	}
	if strings.Contains(got[:bindAt], "or_tmp = cell") || strings.Contains(got[:bindAt], "var or_tmp = cell") {
		t.Fatalf("for body let stmts leaked out of the MapCat callback:\n%s", got)
	}
}

func TestCompileLetWithDeferStillIIFE(t *testing.T) {
	output, err := Compile(`
(defn work []
  (let [x 1]
    (defer (fn [] x))
    x))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	if !strings.Contains(got, "defer flagrt.Call(") {
		t.Fatalf("expected defer in generated Go:\n%s", got)
	}
	arityStart := strings.Index(got, "func work_arity_0")
	if arityStart < 0 {
		t.Fatalf("missing arity function:\n%s", got)
	}
	arity := got[arityStart:]
	if end := strings.Index(arity[1:], "\nfunc "); end >= 0 {
		arity = arity[:end+1]
	}
	if !strings.Contains(arity, "func() flagrt.Value") {
		t.Fatalf("let containing defer should still compile as IIFE so the thunk runs when let returns:\n%s", arity)
	}
}

func TestCompileDoWithDeferStillIIFE(t *testing.T) {
	output, err := Compile(`
(defn work []
  (let [x (do (defer (fn [] 1)) 2)]
    x))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	if !strings.Contains(got, "defer flagrt.Call(") {
		t.Fatalf("expected defer in generated Go:\n%s", got)
	}
	if !strings.Contains(got, "func() flagrt.Value") {
		t.Fatalf("do containing defer should still compile as IIFE so the thunk runs when do returns:\n%s", got)
	}
}

func TestCompileIfInsideEqualityEmitsResultVar(t *testing.T) {
	output, err := Compile(`
(defn work [x]
  (= (if x 1 2) 1))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	arityStart := strings.Index(got, "func work_arity_1")
	if arityStart < 0 {
		t.Fatalf("missing work arity function:\n%s", got)
	}
	arity := got[arityStart:]
	if end := strings.Index(arity[1:], "\nfunc "); end >= 0 {
		arity = arity[:end+1]
	}
	if !strings.Contains(arity, "var if_result_") {
		t.Fatalf("expected if result var before equality:\n%s", arity)
	}
	if !strings.Contains(arity, "flagrt.Eq(if_result_") {
		t.Fatalf("expected equality to use if result var:\n%s", arity)
	}
}

func TestCompileDeferEmitsGoDefer(t *testing.T) {
	output, err := Compile(`
(defn work [chan]
  (defer (fn [] chan))
  1)
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"defer flagrt.Call(",
		"return flagLong_1",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileDeferRejectsWrongArity(t *testing.T) {
	_, err := Compile(`(defer)`)
	if err == nil {
		t.Fatal("expected (defer) to fail")
	}
	if !strings.Contains(err.Error(), "defer expects a zero-argument function") {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = Compile(`(defer (fn [] 1) (fn [] 2))`)
	if err == nil {
		t.Fatal("expected extra defer arguments to fail")
	}
	if !strings.Contains(err.Error(), "defer expects a zero-argument function") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCompileWithOpenEmitsDefer(t *testing.T) {
	output, err := Compile(`
(with-open [rdr (open-file "sample.txt")]
  (first (file-to-strings rdr)))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"defer flagrt.Call(",
		"close_arity_1(rdr)",
		"flagrt.OpenFile(\"sample.txt\")",
		"flagrt.First(flagrt.FileToStrings(rdr))",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileWithChannelEmitsDefer(t *testing.T) {
	output, err := Compile(`
(defn use-ch [x]
  (with-channel [ch x]
    ch))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"defer flagrt.Call(",
		"close_arity_1(ch)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileClosePrimitivesUseBuiltins(t *testing.T) {
	output, err := Compile(`
(defn wrap [x]
  (close-file x)
  (close-channel x)
  (close x))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		`flagrt.FnCloseFile(x)`,
		`flagrt.FnCloseChannel(x)`,
		"close_arity_1(x)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "flagrt.Close(") {
		t.Fatalf("generated Go still special-cased flagrt.Close:\n%s", got)
	}
}

func TestCompileDoallAndStringPredicates(t *testing.T) {
	output, err := Compile(`
(doall (remove str/blank? (map str/upper-case [" a " "" "b"])))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		`flagrt.DoAll(`,
		`flagrt.GoBind_packages_StringBlank`,
		`flagrt.GoBind_packages_StringUpperCase`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileLineSeqAndIOReader(t *testing.T) {
	output, err := Compile(`
(line-seq (io/reader "sample.txt"))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	for _, want := range []string{
		`flagrt.LineSeq(`,
		`flagrt.GoBind_runtime_OpenFile`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileUnknownSymbolIncludesLineNumber(t *testing.T) {
	_, err := Compile(`
(println nope)
`)
	if err == nil {
		t.Fatal("Compile succeeded unexpectedly")
	}
	if !strings.Contains(err.Error(), `unknown symbol "nope"`) || !strings.Contains(err.Error(), "at 2:") {
		t.Fatalf("expected line-numbered unknown symbol error, got: %v", err)
	}
}

func TestCompileDefnArityErrorIncludesLineNumber(t *testing.T) {
	_, err := Compile(`
(defn broken [x])
`)
	if err == nil {
		t.Fatal("Compile succeeded unexpectedly")
	}
	if !strings.Contains(err.Error(), "defn expects name, optional docstring, vector params, and body") || !strings.Contains(err.Error(), "at 2:") {
		t.Fatalf("expected line-numbered defn error, got: %v", err)
	}
}

func TestCompileUpdateBangRejectsNonMutableBinding(t *testing.T) {
	_, err := Compile(`
(let [seen {}]
  (update! seen (assoc seen :a 1)))
`)
	if err == nil {
		t.Fatal("Compile succeeded unexpectedly")
	}
	if !strings.Contains(err.Error(), "update! first argument must be a mutable let binding") || !strings.Contains(err.Error(), "at 3:") {
		t.Fatalf("expected line-numbered update! mutability error, got: %v", err)
	}
}

func TestCompileGoFunctionInteropForms(t *testing.T) {
	output, err := Compile(`
(def f (go-fn "fmt.Sprintf"))
(f "dave is %d years old" 23)
(println (go-fn-args "fmt.Sprintf"))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		`var f = flagrt.RegisterDoc(flagrt.GoFunction("fmt.Sprintf")`,
		`_ = f.Fn(flagStr_dave_is__d_years_old, flagLong_23)`,
		`fmt.Println(flagrt.Str(flagrt.GoFunctionArgs("fmt.Sprintf")))`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileSlashQualifiedGoFunctions(t *testing.T) {
	output, err := Compile(`
(println (string/trim "  hello  "))
(println (string/replace "hello world" "world" "FLAG"))
(println (str/join "-" ["male" "18-34" "overall"]))
(println (str/capitalize "hELLO"))
(println (character/toUppercase "hello"))
(println (long/parse "42"))
(println (math/abs -42))
(println (math/sqrt 4))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		`flagrt.GoBind_packages_StringTrim.Fn(flagStr___hello__)`,
		`flagrt.GoBind_packages_StringReplace.Fn(flagStr_hello_world, flagStr_world, flagStr_FLAG)`,
		`flagrt.GoBind_packages_StringJoin.Fn(flagStr__, flagVec)`,
		`flagrt.GoBind_packages_StringCapitalize.Fn(flagStr_hELLO)`,
		`flagrt.GoBind_packages_ToUppercase.Fn(flagStr_hello)`,
		`flagrt.GoBind_packages_LongParse.Fn(flagStr_42)`,
		`flagrt.GoBind_runtime_Abs.Fn(flagLong__42)`,
		`flagrt.GoBind_runtime_Sqrt.Fn(flagLong_4)`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}

	// Statically bound calls must not fall back to the runtime reflection bridge.
	if strings.Contains(got, "GoFunction(") {
		t.Fatalf("expected no runtime GoFunction lookup for namespaced calls:\n%s", got)
	}
}

func TestCompileUnknownGoFunctionIsCompileError(t *testing.T) {
	_, err := Compile(`(defn oops [s] (str/trmi s))`)
	if err == nil {
		t.Fatal("expected a compile error for an unknown go function, got nil")
	}
	if !strings.Contains(err.Error(), `unknown symbol "str/trmi"`) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAnnotateExprErrorAddsPosition(t *testing.T) {
	err := annotateExprError(ListExpr{Line: 335, Col: 10}, fmt.Errorf("mapcat expects function and one collection"))
	if err == nil {
		t.Fatal("expected annotated error")
	}
	got := err.Error()
	if got != "mapcat expects function and one collection at 335:10" {
		t.Fatalf("unexpected annotated error: %q", got)
	}
}

func TestCompilePMapFunction(t *testing.T) {
	output, err := Compile(`
(println (pmap (fn [x] (* x x)) [1 2 3]))
(defn add2 [a b] (+ a b))
(println (pmap add2 [1 2 3] [10 20 30]))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		`fmt.Println(flagrt.Str(flagrt.PMap(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {`,
		`fmt.Println(flagrt.Str(flagrt.PMap(add2, flagVec, flagVec_1)))`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileOpenFileAndFileToStrings(t *testing.T) {
	output, err := Compile(`(println (first (file-to-strings (open-file "sample.txt"))))`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		`flagrt.OpenFile("sample.txt")`,
		`flagrt.FileToStrings(`,
		`flagrt.First(`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileTopLevelExpressionExecutesInMain(t *testing.T) {
	output, err := Compile(`
(defn fib [x] (if (< x 3) 1 (+ (fib (- x 1)) (fib (- x 2)))))
(fib 7)
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	want := "_ = fib_arity_1(flagLong_7)"
	if !strings.Contains(got, want) {
		t.Fatalf("generated Go did not contain expected top-level execution statement %q:\n%s", want, got)
	}
}

func TestCompileExpression(t *testing.T) {
	got, err := CompileExpression(`(+ 1 2 2.0)`)
	if err != nil {
		t.Fatalf("CompileExpression returned error: %v", err)
	}

	want := "flagrt.ValueToAny(flagrt.Add(flagrt.Add(flagrt.NewLong(1), flagrt.NewLong(2)), flagrt.NewDouble(2.0)))"
	if got != want {
		t.Fatalf("unexpected expression:\nwant: %s\ngot:  %s", want, got)
	}
}

func TestCompilePeekPopAliases(t *testing.T) {
	got, err := CompileExpression(`(peek (list 1 2))`)
	if err != nil {
		t.Fatalf("CompileExpression peek returned error: %v", err)
	}
	if !strings.Contains(got, "flagrt.Peek(") {
		t.Fatalf("expected peek to call runtime Peek, got %s", got)
	}

	got, err = CompileExpression(`(pop (list 1 2))`)
	if err != nil {
		t.Fatalf("CompileExpression pop returned error: %v", err)
	}
	if !strings.Contains(got, "flagrt.Pop(") {
		t.Fatalf("expected pop to call runtime Pop, got %s", got)
	}
}

func TestCompileListAndArrayConstructors(t *testing.T) {
	got, err := CompileExpression(`(list 1 (+ 1 1))`)
	if err != nil {
		t.Fatalf("CompileExpression list returned error: %v", err)
	}
	want := "flagrt.ValueToAny(flagrt.NewList(flagrt.NewLong(1), flagrt.Add(flagrt.NewLong(1), flagrt.NewLong(1))))"
	if got != want {
		t.Fatalf("unexpected list expression:\nwant: %s\ngot:  %s", want, got)
	}

	got, err = CompileExpression(`(array 1 2)`)
	if err != nil {
		t.Fatalf("CompileExpression array returned error: %v", err)
	}
	want = "flagrt.ValueToAny(flagrt.NewArray(flagrt.NewLong(1), flagrt.NewLong(2)))"
	if got != want {
		t.Fatalf("unexpected array expression:\nwant: %s\ngot:  %s", want, got)
	}
}

func TestCompileDefrecordGoStruct(t *testing.T) {
	output, err := Compile(`
(defrecord SourceToken [^string token ^long line ^long offset])
(println (:token (->SourceToken "x" 1 2)))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	for _, want := range []string{
		"type SourceToken struct {",
		"`flag:\"token\"`",
		"`flag:\"line\"`",
		"`flag:\"offset\"`",
		"Line   int64",
		"flagrt.NewRecord(SourceToken{",
		"flagrt.RequireString(token)",
		"flagrt.RequireLong(line)",
		"flagrt.RequireLong(offset)",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileGoInterface(t *testing.T) {
	output, err := Compile(`
(defn square [x] (* x x))
(go-interface square double [double])
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}

	got := string(output)
	for _, want := range []string{
		"func square_go(p1 float64) float64 {",
		"args := make([]flagrt.Value, 0, 1)",
		"args = append(args, flagrt.NewDouble(p1))",
		"result := flagrt.Call(",
		"return result.Double()",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("generated Go did not contain %q:\n%s", want, got)
		}
	}
}

func TestCompileExpressionStr(t *testing.T) {
	got, err := CompileExpression(`(str 1 2 (/ 3 2))`)
	if err != nil {
		t.Fatalf("CompileExpression returned error: %v", err)
	}

	want := "flagrt.Str(flagrt.NewLong(1), flagrt.NewLong(2), flagrt.Div(flagrt.NewLong(3), flagrt.NewLong(2)))"
	if got != want {
		t.Fatalf("unexpected expression:\nwant: %s\ngot:  %s", want, got)
	}
}

func TestReplCompilerDefBinding(t *testing.T) {
	c := NewReplCompiler()

	first, err := c.CompileLine(`(def x 1)`)
	if err != nil {
		t.Fatalf("CompileLine def returned error: %v", err)
	}
	if first.Setup != `var x flagrt.Value;;x = flagrt.RegisterDoc(flagrt.NewLong(1), "x", "", "", 1, "(def x 1)")` {
		t.Fatalf("unexpected setup for first def: %s", first.Setup)
	}
	if first.ResultExpr != "flagrt.ValueToAny(x)" {
		t.Fatalf("unexpected result expr for first def: %s", first.ResultExpr)
	}

	second, err := c.CompileLine(`(def x 2)`)
	if err != nil {
		t.Fatalf("CompileLine redef returned error: %v", err)
	}
	if second.Setup != `x = flagrt.RegisterDoc(flagrt.NewLong(2), "x", "", "", 1, "(def x 2)")` {
		t.Fatalf("unexpected setup for redef: %s", second.Setup)
	}

	expr, err := c.CompileLine(`(+ x 3)`)
	if err != nil {
		t.Fatalf("CompileLine expr returned error: %v", err)
	}
	wantExpr := "flagrt.ValueToAny(flagrt.Add(x, flagrt.NewLong(3)))"
	if expr.ResultExpr != wantExpr {
		t.Fatalf("unexpected result expr:\nwant: %s\ngot:  %s", wantExpr, expr.ResultExpr)
	}
}

func TestReplCompilerDefnBinding(t *testing.T) {
	c := NewReplCompiler()

	defn, err := c.CompileLine(`(defn sq [x] (* x x))`)
	if err != nil {
		t.Fatalf("CompileLine defn returned error: %v", err)
	}
	for _, want := range []string{
		"var sq_arity_1 func(flagrt.Value) flagrt.Value",
		"sq_arity_1 = func(x flagrt.Value) flagrt.Value {",
		"var sq_variadic func(args ...flagrt.Value) flagrt.Value",
		"sq_variadic = func(args ...flagrt.Value) flagrt.Value {",
		"var sq flagrt.Value",
		"if len(args) != 1 {",
		`panic("sq expects exactly 1 arguments")`,
		"return sq_arity_1(args[0])",
		"return flagrt.Mul(x, x)",
		"sq = flagrt.RegisterDoc(flagrt.NewFunction(sq_variadic)",
	} {
		if !strings.Contains(defn.Setup, want) {
			t.Fatalf("defn setup did not contain %q:\n%s", want, defn.Setup)
		}
	}
	if defn.ResultExpr != `"sq"` {
		t.Fatalf("unexpected defn result expr: %s", defn.ResultExpr)
	}

	call, err := c.CompileLine(`(sq 4)`)
	if err != nil {
		t.Fatalf("CompileLine function call returned error: %v", err)
	}
	if call.ResultExpr != "flagrt.ValueToAny(sq_arity_1(flagrt.NewLong(4)))" {
		t.Fatalf("unexpected function call expression: %s", call.ResultExpr)
	}
}

func TestReplCompilerDefnRedef(t *testing.T) {
	c := NewReplCompiler()

	if _, err := c.CompileLine(`(defn sq [x] (* x x))`); err != nil {
		t.Fatalf("CompileLine defn returned error: %v", err)
	}
	redef, err := c.CompileLine(`(defn sq [x] (+ x x))`)
	if err != nil {
		t.Fatalf("CompileLine defn redef returned error: %v", err)
	}
	if strings.Contains(redef.Setup, "var sq_arity_1") {
		t.Fatalf("redef should not redeclare sq_arity_1:\n%s", redef.Setup)
	}
	if !strings.Contains(redef.Setup, "return flagrt.Add(x, x)") {
		t.Fatalf("redef setup missing new body:\n%s", redef.Setup)
	}

	call, err := c.CompileLine(`(sq 4)`)
	if err != nil {
		t.Fatalf("CompileLine function call returned error: %v", err)
	}
	if call.ResultExpr != "flagrt.ValueToAny(sq_arity_1(flagrt.NewLong(4)))" {
		t.Fatalf("unexpected function call expression: %s", call.ResultExpr)
	}
}

func TestReplCompilerDefnRestAndKwargs(t *testing.T) {
	c := NewReplCompiler()
	defn, err := c.CompileLine(`(defn mapv [a b & c & {:keys [x y z]}] (list (+ a b) c [x y z]))`)
	if err != nil {
		t.Fatalf("CompileLine mixed kwargs: %v", err)
	}
	for _, want := range []string{
		"var mapv_variadic func(args ...flagrt.Value) flagrt.Value",
		"mapv_variadic = func(args ...flagrt.Value) flagrt.Value {",
		"flagrt.SplitRestKWArgs(args[2:])",
		"if len(args) < 2 {",
	} {
		if !strings.Contains(defn.Setup, want) {
			t.Fatalf("rest kwargs setup missing %q:\n%s", want, defn.Setup)
		}
	}
	for _, refuse := range []string{
		"func(a flagrt.Value, b flagrt.Value)",
		"expects exactly 2 arguments",
	} {
		if strings.Contains(defn.Setup, refuse) {
			t.Fatalf("rest kwargs setup contained %q:\n%s", refuse, defn.Setup)
		}
	}

	call, err := c.CompileLine(`(mapv 1 2 3 & :x 9)`)
	if err != nil {
		t.Fatalf("CompileLine mapv call: %v", err)
	}
	if !strings.Contains(call.ResultExpr, "mapv_variadic(") {
		t.Fatalf("mixed kwargs call should use variadic:\n%s", call.ResultExpr)
	}
}

func TestCompileDefFunctionValueUsesFn(t *testing.T) {
	output, err := Compile(`
(def translate-name (fn [name] name))
(println (translate-name "Ada"))
`)
	if err != nil {
		t.Fatalf("Compile returned error: %v", err)
	}
	got := string(output)
	if !strings.Contains(got, "translate_name.Fn(") {
		t.Fatalf("expected Value.Fn call:\n%s", got)
	}
	if strings.Contains(got, "FunctionObject()") {
		t.Fatalf("FunctionObject hop still present:\n%s", got)
	}
}

func TestReplCompilerDefLambdaBinding(t *testing.T) {
	c := NewReplCompiler()

	def, err := c.CompileLine(`(def triple #(* % 3))`)
	if err != nil {
		t.Fatalf("CompileLine def lambda returned error: %v", err)
	}
	if !strings.Contains(def.Setup, "var triple flagrt.Value;;triple = flagrt.RegisterDoc(flagrt.NewFunction(func(args ...flagrt.Value) flagrt.Value {") {
		t.Fatalf("unexpected lambda setup: %s", def.Setup)
	}
	if def.ResultExpr != "flagrt.ValueToAny(triple)" {
		t.Fatalf("unexpected lambda result expr: %s", def.ResultExpr)
	}

	call, err := c.CompileLine(`(triple 4)`)
	if err != nil {
		t.Fatalf("CompileLine lambda call returned error: %v", err)
	}
	if call.ResultExpr != "flagrt.ValueToAny(triple.Fn(flagrt.NewLong(4)))" {
		t.Fatalf("unexpected lambda call expression: %s", call.ResultExpr)
	}
}

func TestReplCompilerDefrecordBinding(t *testing.T) {
	c := NewReplCompiler()

	rec, err := c.CompileLine(`(defrecord Food [weight calories])`)
	if err != nil {
		t.Fatalf("CompileLine defrecord returned error: %v", err)
	}
	for _, want := range []string{
		"type Food struct {",
		"`flag:\"weight\"`",
		"`flag:\"calories\"`",
		"flagrt.NewRecord(Food{",
		"var __gtFood_arity_2 func(flagrt.Value, flagrt.Value) flagrt.Value",
		"__gtFood = flagrt.RegisterDoc(flagrt.NewFunction(__gtFood_variadic)",
	} {
		if !strings.Contains(rec.Setup, want) {
			t.Fatalf("defrecord setup did not contain %q:\n%s", want, rec.Setup)
		}
	}

	lookup, err := c.CompileLine(`(:weight (->Food 10 200))`)
	if err != nil {
		t.Fatalf("CompileLine record lookup returned error: %v", err)
	}
	if !strings.Contains(lookup.ResultExpr, "__gtFood_arity_2(flagrt.NewLong(10), flagrt.NewLong(200))") {
		t.Fatalf("unexpected record lookup expression: %s", lookup.ResultExpr)
	}
}
