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

func TestRecordAssocPromotesUnknownField(t *testing.T) {
	rec := NewRecord(testSourceToken{Token: "foo", Line: 3, Offset: 7})
	got := Assoc(rec, NewKeyword("missing"), NewLong(1))
	if !Eq(TypeOf(got), typeMap) {
		t.Fatalf("type-of promoted: %s", TypeOf(got))
	}
	if Get(got, NewKeyword("token")).StringValue() != "foo" {
		t.Fatalf("token: %s", Get(got, NewKeyword("token")))
	}
	if Get(got, NewKeyword("missing")).Long() != 1 {
		t.Fatalf("missing: %s", Get(got, NewKeyword("missing")))
	}
	if !Eq(TypeOf(rec), typeRecord) {
		t.Fatalf("original type: %s", TypeOf(rec))
	}
}

func TestRecordDissocBasisFieldPromotes(t *testing.T) {
	rec := NewRecord(testSourceToken{Token: "foo", Line: 3, Offset: 7})
	got := Dissoc(rec, NewKeyword("token"))
	if !Eq(TypeOf(got), typeMap) {
		t.Fatalf("type-of dissoc: %s", TypeOf(got))
	}
	if Get(got, NewKeyword("line")).Long() != 3 {
		t.Fatalf("line: %s", Get(got, NewKeyword("line")))
	}
	if !IsNil(Get(got, NewKeyword("token"))) {
		t.Fatalf("token still present: %s", Get(got, NewKeyword("token")))
	}
}

func TestRecordDissocUnknownKeepsRecord(t *testing.T) {
	rec := NewRecord(testSourceToken{Token: "foo", Line: 3, Offset: 7})
	got := Dissoc(rec, NewKeyword("nope"))
	if !Eq(TypeOf(got), typeRecord) {
		t.Fatalf("type-of: %s", TypeOf(got))
	}
	if Get(got, NewKeyword("token")).StringValue() != "foo" {
		t.Fatalf("token: %s", Get(got, NewKeyword("token")))
	}
}

type switchPerson struct {
	Name string `flag:"name"`
	Age  int64  `flag:"age"`
}

func (p switchPerson) RecordTypeName() string { return "person" }
func (p switchPerson) RecordFieldNames() []string {
	return []string{"name", "age"}
}
func (p switchPerson) RecordGoFieldNames() []string {
	return []string{"Name", "Age"}
}
func (p switchPerson) RecordDoc() string {
	return `(defrecord person [^string name ^int age])`
}
func (p switchPerson) RecordGet(name string) (Value, bool) {
	switch name {
	case "name":
		return NewString(p.Name), true
	case "age":
		return NewLong(p.Age), true
	default:
		return NilValue, false
	}
}
func (p switchPerson) RecordWith(name string, v Value) (any, bool) {
	switch name {
	case "name":
		p.Name = RequireString(v)
		return p, true
	case "age":
		p.Age = RequireLong(v)
		return p, true
	default:
		return p, false
	}
}

func TestGeneratedRecordAccessSwitch(t *testing.T) {
	rec := NewRecord(switchPerson{Name: "dave", Age: 3})
	if Get(rec, NewKeyword("name")).StringValue() != "dave" {
		t.Fatalf("get: %s", Get(rec, NewKeyword("name")))
	}
	native := GoStruct[switchPerson](rec)
	if native.Name != "dave" || native.Age != 3 {
		t.Fatalf("GoStruct: %+v", native)
	}
	updated := Assoc(rec, NewKeyword("age"), NewLong(9))
	if !Eq(TypeOf(updated), typeRecord) {
		t.Fatalf("assoc existing: %s", TypeOf(updated))
	}
	if Get(updated, NewKeyword("age")).Long() != 9 {
		t.Fatalf("age: %s", Get(updated, NewKeyword("age")))
	}
	if GoStruct[switchPerson](updated).Age != 9 {
		t.Fatalf("GoStruct after assoc: %+v", GoStruct[switchPerson](updated))
	}
	promoted := Assoc(rec, NewKeyword("extra"), NewLong(1))
	if !Eq(TypeOf(promoted), typeMap) {
		t.Fatalf("assoc extra: %s", TypeOf(promoted))
	}
	if Get(promoted, NewKeyword("name")).StringValue() != "dave" {
		t.Fatalf("promoted name: %s", Get(promoted, NewKeyword("name")))
	}
	if rec.String() != `{Name:"dave", Age:3}` {
		t.Fatalf("String: %q", rec.String())
	}
	if DocOf(rec, "").StringValue() != `(defrecord person [^string name ^int age])` {
		t.Fatalf("doc: %q", DocOf(rec, "").StringValue())
	}
	if Count(rec) != 2 {
		t.Fatalf("count: %d", Count(rec))
	}
}
