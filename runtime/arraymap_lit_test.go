package runtime

import "testing"

func TestNewMapLitKeywordFastPath(t *testing.T) {
	name := NewKeyword("name")
	age := NewKeyword("age")
	sex := NewKeyword("sex")
	points := NewKeyword("points")
	got := NewMapLit(4, name, NewString("A0"), age, NewLong(3), sex, NewKeyword("male"), points, NewLong(3))
	want := NewMap(name, NewString("A0"), age, NewLong(3), sex, NewKeyword("male"), points, NewLong(3))
	if !isType[*litMap4](got) {
		t.Fatalf("4 distinct keywords should be litMap4, got %T", got.impl)
	}
	if !Eq(got, want) || got.String() != want.String() || got.MapLen() != 4 {
		t.Fatalf("lit map %s != %s", got, want)
	}
	if KeywordGet(got, name).StringValue() != "A0" || Get(got, age).Long() != 3 {
		t.Fatalf("lookup failed: %s", got)
	}
	if TypeOf(got).String() != typeMap.String() {
		t.Fatalf("type-of %s", TypeOf(got))
	}

	assoced := Assoc(got, NewKeyword("rank"), NewLong(1))
	if !isType[*arrayMapImpl](assoced) || assoced.MapLen() != 5 || KeywordGet(got, NewKeyword("rank")) != NilValue {
		t.Fatalf("assoc should promote and not mutate, got %T %s", assoced.impl, assoced)
	}
	dropped := Dissoc(got, sex)
	if dropped.MapLen() != 3 || Contains(dropped, sex) {
		t.Fatalf("dissoc %s", dropped)
	}
	tr := Transient(got)
	if PersistentBang(tr).MapLen() != 4 {
		t.Fatalf("transient round-trip failed")
	}

	dup := NewMapLit(4, name, NewLong(1), name, NewLong(2), age, NewLong(3), sex, NewLong(4))
	if dup.MapLen() != 3 || Get(dup, name).Long() != 2 {
		t.Fatalf("duplicate keywords should last-win, got %s", dup)
	}
	strKey := NewMapLit(1, NewString("a"), NewLong(1))
	if !Eq(strKey, NewMap(NewString("a"), NewLong(1))) || isType[*litMap4](strKey) {
		t.Fatalf("non-keyword key should match NewMap, got %T %s", strKey.impl, strKey)
	}
	if NewMapLit(0).MapLen() != 0 || !Eq(NewMapLit(0), NewMap()) {
		t.Fatal("empty lit map")
	}
	partial := Assoc(NewMapLit1(name, NewLong(1)), age, NewLong(2))
	if !isType[*arrayMapImpl](partial) || KeywordGet(partial, NilValue) != NilValue || KeywordGet(partial, name).Long() != 1 {
		t.Fatalf("partial array-map keyword get %T %s", partial.impl, partial)
	}
	for n := 1; n <= 7; n++ {
		args := make([]Value, 0, n*2)
		for i := 0; i < n; i++ {
			args = append(args, NewKeyword(string(rune('a'+i))), NewLong(int64(i)))
		}
		m := NewMapLit(n, args...)
		if !isLitMap(m) || m.MapLen() != n {
			t.Fatalf("n=%d got %T len=%d", n, m.impl, m.MapLen())
		}
	}
	a0 := NewString("A0")
	one := NewLong(1)
	male := NewKeyword("male")
	n := testing.AllocsPerRun(1000, func() {
		_ = NewMapLit(4, name, a0, age, one, sex, male, points, one)
	})
	if n != 1 {
		t.Fatalf("NewMapLit(4) allocated %.2f times; want 1", n)
	}
}
