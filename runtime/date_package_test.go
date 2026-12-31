package runtime

import "testing"

func TestDatePackageFunctionsAreRegistered(t *testing.T) {
	for _, name := range []string{"date/from-string", "c/from-string"} {
		got := Call(GoFunction(name), NewString("2026-3-8"))
		if !isType[*dateImpl](got) {
			t.Fatalf("expected date result from %s, got %#v", name, got)
		}
		if got.String() != "2026-03-08" {
			t.Fatalf("unexpected date rendering from %s: %q", name, got.String())
		}
	}
}
