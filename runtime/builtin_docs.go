package runtime

type builtinDocEntry struct {
	name, doc, source string
	fn                func(...Value) Value
}

func init() {
	for _, e := range builtinDocTable {
		info := DocInfo{Name: e.name, Doc: e.doc, Source: e.source}
		registerNamed(e.name, info)
		registerFnDoc(e.fn, info)
	}
}

var builtinDocTable = []builtinDocEntry{
	{name: "doc", doc: "Return the docstring of a value or named def, or nil.", source: "(doc x)", fn: FnDoc},
	{name: "source", doc: "Return stored FLAG source for a value or named def, or nil.", source: "(source x)", fn: FnSource},
	{name: "apropos", doc: "Return interned names whose name or docstring contains substr.", source: "(apropos substr)", fn: FnApropos},
	{name: "doc-info", doc: "Return {:name :doc :file :line :source} for a value or named def, or nil.", source: "(doc-info x)", fn: FnDocInfo},
	{name: "stacktrace-frames", doc: "Return FLAG stack frames as maps with :name :file :line :doc :source.", source: "(stacktrace-frames st)", fn: FnStacktraceFrames},

	{name: "if", doc: "Evaluate test, then then-expr or else-expr (else defaults to nil).", source: "(if test then else?)"},
	{name: "do", doc: "Evaluate forms in order and return the last value.", source: "(do forms*)"},
	{name: "let", doc: "Bind names then evaluate body.", source: "(let [n v ...] body*)"},
	{name: "fn", doc: "Anonymous function. Optional docstring before the parameter vector.", source: "(fn doc? [params*] body*)"},
	{name: "def", doc: "Define a package var. Optional docstring before the value.", source: "(def name doc? value)"},
	{name: "defn", doc: "Define a function. Optional docstring after the name.", source: "(defn name doc? [params*] body*)"},
	{name: "defmacro", doc: "Define a template macro. Optional docstring after the name.", source: "(defmacro name doc? [params*] body*)"},
	{name: "loop", doc: "Establish recur bindings and evaluate body.", source: "(loop [n v ...] body*)"},
	{name: "recur", doc: "Jump to the enclosing loop/fn with new bindings. Tail position only.", source: "(recur vals*)"},
	{name: "quote", doc: "Return form unevaluated.", source: "(quote form)"},
	{name: "throw", doc: "Panic with a value. Captures a stacktrace when possible.", source: "(throw value)"},
	{name: "try", doc: "Evaluate body with catch/finally.", source: "(try body* catch-clauses* finally?)"},
	{name: "defer", doc: "Evaluate thunk now; run the zero-arg call when the enclosing function returns.", source: "(defer f)"},
	{name: "update!", doc: "Assign a new value to a ^{:volatile true} let binding.", source: "(update! name value)"},

	{name: "+", doc: "Add numbers. (+) is 0.", source: "(+ nums*)", fn: FnPlus},
	{name: "*", doc: "Multiply numbers. (*) is 1.", source: "(* nums*)", fn: FnMul},
	{name: "-", doc: "Negate or subtract numbers.", source: "(- num nums*)", fn: FnSub},
	{name: "/", doc: "Divide numbers.", source: "(/ num nums*)", fn: FnDiv},
	{name: "=", doc: "Value equality.", source: "(= x y)", fn: FnEq},
	{name: "map", doc: "Map f over collections. Keyword :target selects the result type.", source: "(map f colls* & :target t)", fn: FnMap},
	{name: "reduce", doc: "Reduce coll with f. Stops if f returns reduced.", source: "(reduce f init? coll)", fn: FnReduce},
	{name: "apply", doc: "Apply f to args, last of which is a seq of extra args.", source: "(apply f args* coll)", fn: FnApply},
	{name: "partial", doc: "Return a function that calls f with bound args then more args.", source: "(partial f args*)", fn: FnPartial},
	{name: "comp", doc: "Compose functions, rightmost applied first. (comp) is identity.", source: "(comp fns*)", fn: FnComp},
	{name: "max-key", doc: "Return the value whose (kfn x) is largest. Equal keys keep the earlier value.", source: "(max-key kfn x xs*)", fn: FnMaxKey},
	{name: "first", doc: "First element of a collection, or nil.", source: "(first coll)", fn: FnFirst},
	{name: "rest", doc: "Collection without the first element.", source: "(rest coll)", fn: FnRest},
	{name: "count", doc: "Number of items in coll.", source: "(count coll)", fn: FnCount},
	{name: "str", doc: "Concatenate arguments as a string.", source: "(str args*)"},
	{name: "identity", doc: "Return its argument.", source: "(identity x)"},
	{name: "inc", doc: "Add 1 to x.", source: "(inc x)"},
	{name: "dec", doc: "Subtract 1 from x.", source: "(dec x)"},
	{name: "sorted-map", doc: "Persistent map ordered by compare. type-of is :map.", source: "(sorted-map kvs*)", fn: FnSortedMap},
	{name: "sorted-map-by", doc: "Persistent map ordered by comparator (number or boolean pred).", source: "(sorted-map-by cmp kvs*)", fn: FnSortedMapBy},
	{name: "sorted-set", doc: "Persistent set ordered by compare. type-of is :set.", source: "(sorted-set xs*)", fn: FnSortedSet},
	{name: "sorted-set-by", doc: "Persistent set ordered by comparator (number or boolean pred).", source: "(sorted-set-by cmp xs*)", fn: FnSortedSetBy},
	{name: "sorted?", doc: "True if coll is a sorted-map or sorted-set.", source: "(sorted? coll)", fn: FnSortedQ},
	{name: "ordered-map", doc: "Persistent map in insertion order. type-of is :map.", source: "(ordered-map kvs*)", fn: FnOrderedMap},
	{name: "ordered-set", doc: "Persistent set in insertion order. type-of is :set.", source: "(ordered-set xs*)", fn: FnOrderedSet},
	{name: "memoize", doc: "Cache f by argument list. :max-size n keeps the n most recently used; :ttl ms expires entries.", source: "(memoize f & :max-size n :ttl ms)", fn: FnMemoize},
	{name: "ordered?", doc: "True if coll is an ordered-map or ordered-set.", source: "(ordered? coll)", fn: FnOrderedQ},
}
