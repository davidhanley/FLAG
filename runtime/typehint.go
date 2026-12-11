package runtime

import "fmt"

// CheckHint panics if v does not match a declared FLAG type hint.
// Empty hint is a no-op. Callers should omit this on untyped bindings.
func CheckHint(v Value, hint string) Value {
	switch hint {
	case "", "value":
		return v
	case "int", "long":
		RequireLong(v)
	case "float", "double":
		RequireDouble(v)
	case "string":
		RequireString(v)
	case "bool", "boolean":
		RequireBool(v)
	default:
		panic(fmt.Sprintf("unsupported type hint %s", hint))
	}
	return v
}
