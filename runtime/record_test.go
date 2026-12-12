package runtime

import (
	"strings"
	"testing"
)

type testSourceToken struct {
	Token  string `flag:"token"`
	Line   int64  `flag:"line"`
	Offset int64  `flag:"offset"`
}

func TestRecordKeywordLookup(t *testing.T) {
	rec := NewRecord(testSourceToken{Token: "foo", Line: 3, Offset: 7})
	got := Get(rec, NewKeyword("token"))
	if got.StringValue() != "foo" {
		t.Fatalf("token: %q", got.StringValue())
	}
	if Get(rec, NewKeyword("line")).Long() != 3 {
		t.Fatalf("line: %d", Get(rec, NewKeyword("line")).Long())
	}
	native := GoStruct[testSourceToken](rec)
	if native.Token != "foo" || native.Offset != 7 {
		t.Fatalf("GoStruct: %+v", native)
	}
}

func TestRecordAssocCopiesAndTypeChecks(t *testing.T) {
	rec := NewRecord(testSourceToken{Token: "foo", Line: 3, Offset: 7})
	updated := Assoc(rec, NewKeyword("token"), NewString("bar"), NewKeyword("line"), NewLong(9))
	if Get(updated, NewKeyword("token")).StringValue() != "bar" {
		t.Fatalf("token: %s", Get(updated, NewKeyword("token")))
	}
	if Get(updated, NewKeyword("line")).Long() != 9 {
		t.Fatalf("line: %d", Get(updated, NewKeyword("line")).Long())
	}
	if Get(rec, NewKeyword("token")).StringValue() != "foo" {
		t.Fatal("original record should be unchanged")
	}
}

func TestRecordAssocRejectsWrongFieldType(t *testing.T) {
	rec := NewRecord(testSourceToken{Token: "foo", Line: 3, Offset: 7})
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic")
		}
		msg, ok := r.(string)
		if !ok || !strings.Contains(msg, "expected integer") {
			t.Fatalf("got %v", r)
		}
	}()
	Assoc(rec, NewKeyword("line"), NewString("nope"))
}

func TestRecordStringOmitsGoTypeAndFlagTags(t *testing.T) {
	rec := NewRecord(testSourceToken{Token: "foo", Line: 3, Offset: 7})
	got := rec.String()
	if got != `{Token:"foo", Line:3, Offset:7}` {
		t.Fatalf("String: %q", got)
	}
	if strings.Contains(got, "struct") || strings.Contains(got, "flag:") {
		t.Fatalf("printed Go type or flag tags: %q", got)
	}
}

type printPerson struct {
	Name string `flag:"name"`
	Age  int64  `flag:"age"`
}

func TestRecordStringMatchesUserExample(t *testing.T) {
	got := NewRecord(printPerson{Name: "dave", Age: 3}).String()
	if got != `{Name:"dave", Age:3}` {
		t.Fatalf("String: %q", got)
	}
}

func TestRecordStringQuotesAndEscapes(t *testing.T) {
	got := NewRecord(printPerson{Name: `da"ve`, Age: 0}).String()
	if got != `{Name:"da\"ve", Age:0}` {
		t.Fatalf("String: %q", got)
	}
}

func TestRecordStringEmptyStruct(t *testing.T) {
	got := NewRecord(struct{}{}).String()
	if got != `{}` {
		t.Fatalf("String: %q", got)
	}
}

func TestRecordDocIsDeclaration(t *testing.T) {
	rec := NewRecord(printPerson{Name: "dave", Age: 3})
	want := `(defrecord printPerson [^string name ^int age])`
	if got := DocOf(rec, ""); got.StringValue() != want {
		t.Fatalf("doc: %q", got.StringValue())
	}
	if got := SourceOf(rec, ""); got.StringValue() != want {
		t.Fatalf("source: %q", got.StringValue())
	}
	info := DocInfoOf(rec, "")
	if Get(info, NewKeyword("name")).StringValue() != "printPerson" {
		t.Fatalf("name: %s", info)
	}
}

func TestRecordAssocRejectsUnknownField(t *testing.T) {
	rec := NewRecord(testSourceToken{Token: "foo", Line: 3, Offset: 7})
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected panic")
		}
		msg, ok := r.(string)
		if !ok || !strings.Contains(msg, "unknown record field") {
			t.Fatalf("got %v", r)
		}
	}()
	Assoc(rec, NewKeyword("missing"), NewLong(1))
}
