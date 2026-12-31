package runtime

import (
	"regexp"
	"sync"

	runtimepackages "flag-lang/runtime/packages"
)

var regexMatcherRegistry sync.Map // map[*FunctionObject]*regexp.Regexp

func RegexCompile(pattern any, options ...any) Value {
	if len(options) > 1 {
		panic("regex/compile expects pattern and optional flags or value")
	}
	if len(options) == 1 {
		if flags, ok := regexFlags(options[0]); ok {
			re := runtimepackages.CompileRegexExpr(regexPattern(pattern), flags)
			return regexMatcherValue(re)
		}
		return NewBool(RegexMatches(pattern, regexValue(options[0])))
	}
	re := runtimepackages.CompileRegexExpr(regexPattern(pattern))
	return regexMatcherValue(re)
}

func regexMatcherValue(re *regexp.Regexp) Value {
	fn := NewFunction(func(args ...Value) Value {
		if len(args) != 1 {
			panic("regex matcher expects exactly one argument")
		}
		return NewBool(re.MatchString(valueAsString(args[0])))
	})
	regexMatcherRegistry.Store(fn.FunctionObject(), re)
	return fn
}

func regexPattern(pattern any) string {
	switch compiled := pattern.(type) {
	case Value:
		if !isType[*stringImpl](compiled) {
			panic("regex/compile expects string pattern")
		}
		return compiled.StringValue()
	case string:
		return compiled
	default:
		panic("regex/compile expects string pattern")
	}
}

func regexFlags(raw any) (int64, bool) {
	switch v := raw.(type) {
	case int:
		return int64(v), true
	case int8:
		return int64(v), true
	case int16:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case uint:
		return int64(v), true
	case uint8:
		return int64(v), true
	case uint16:
		return int64(v), true
	case uint32:
		return int64(v), true
	case Value:
		if !isType[longImpl](v) {
			return 0, false
		}
		return v.Long(), true
	default:
		return 0, false
	}
}

func regexValue(raw any) string {
	switch v := raw.(type) {
	case string:
		return v
	case Value:
		return valueAsString(v)
	default:
		panic("regex/compile expects string match value")
	}
}

func RegexMatches(pattern any, value string) bool {
	switch compiled := pattern.(type) {
	case Value:
		if isType[*stringImpl](compiled) {
			return runtimepackages.MatchesRegex(runtimepackages.CompileRegex(compiled.StringValue()), value)
		}
		if !isType[*functionImpl](compiled) {
			panic("re-matches expects a function or pattern")
		}
		if re, ok := regexMatcher(compiled); ok {
			return re.MatchString(value)
		}
		return IsTruthy(Call(compiled, NewString(value)))
	case string:
		return runtimepackages.MatchesRegex(runtimepackages.CompileRegex(compiled), value)
	default:
		panic("re-matches expects a function or pattern")
	}
}

func RegexFind(pattern any, value string) Value {
	re := regexFromPattern("re-find", pattern)
	indices := re.FindStringSubmatchIndex(value)
	if indices == nil {
		return NilValue
	}
	return submatchResult(value, indices)
}

func RegexSeq(pattern any, value string) Value {
	re := regexFromPattern("re-seq", pattern)
	matches := re.FindAllStringSubmatchIndex(value, -1)
	if len(matches) == 0 {
		return NilValue
	}
	items := make([]Value, 0, len(matches))
	for _, indices := range matches {
		items = append(items, submatchResult(value, indices))
	}
	return NewArray(items...)
}

func regexFromPattern(name string, pattern any) *regexp.Regexp {
	switch compiled := pattern.(type) {
	case string:
		return runtimepackages.CompileRegexExpr(compiled)
	case Value:
		if isType[*stringImpl](compiled) {
			return runtimepackages.CompileRegexExpr(compiled.StringValue())
		}
		if isType[*functionImpl](compiled) {
			if re, ok := regexMatcher(compiled); ok {
				return re
			}
		}
		panic(name + " expects a regex function from re-pattern/regex/compile or a string pattern")
	default:
		panic(name + " expects a regex function from re-pattern/regex/compile or a string pattern")
	}
}

func regexMatcher(v Value) (*regexp.Regexp, bool) {
	re, ok := regexMatcherRegistry.Load(v.FunctionObject())
	if !ok {
		return nil, false
	}
	typed, ok := re.(*regexp.Regexp)
	return typed, ok
}

func submatchResult(input string, indices []int) Value {
	groupCount := len(indices) / 2
	if groupCount <= 1 {
		return NewString(input[indices[0]:indices[1]])
	}

	items := make([]Value, 0, groupCount)
	for i := 0; i < groupCount; i++ {
		start := indices[i*2]
		end := indices[i*2+1]
		if start < 0 || end < 0 {
			items = append(items, NilValue)
			continue
		}
		items = append(items, NewString(input[start:end]))
	}
	return NewArray(items...)
}

func valueAsString(v Value) string {
	return v.impl.asString(v)
}
