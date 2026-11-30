package emit_test

import (
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/ir"
)

// λ IS DECIDED AS ν IS (ADR 0163). `s != ""` is λ(s), λ : Σ* → (𝔹, ∨,
// false) the homomorphism true on every generator, decided on the argument's
// term: a literal by its length, `a ++ b` by either side, `string_of(c)`
// always, `if` by both arms, a literal table's read by each entry, and
// anything else only by a guard `if s != ""` on its arm.
func TestANonEmptyStringIsDecidedByItsHomomorphism(t *testing.T) {
	const g = `fn g(s ∈ String) (Int) where s != "" { 1 }` + "\n"
	accepted := map[string]string{
		"a literal":               `export fn h(n ∈ 0..9) (Int) { g("a") + n }`,
		"one side of a ++":        `export fn h(s ∈ String) (Int) { g(s ++ "a") }`,
		"a scalar":                `export fn h(n ∈ 0..9) (Int) { g(string_of(n)) }`,
		"both arms":               `export fn h(n ∈ 0..9) (Int) { g(if n > 4 { "a" } else { "bc" }) }`,
		"a literal table":         `export fn h(i ∈ 0..1) (Int) { t = array { "a", "bc" }; x = t[i]; g(x) }`,
		"the empty string first":  `export fn h(s ∈ String) (Int) { if "" != s { g(s) } else { 0 } }`,
		"an equation's other arm": `export fn h(s ∈ String) (Int) { if s == "" { 0 } else { g(s) } }`,
		"a guard":                 `export fn h(s ∈ String) (Int) { if s != "" { g(s) } else { 0 } }`,
	}
	for what, src := range accepted {
		if err := legalGo(t, g+src); err != nil {
			t.Errorf("%s: want it accepted, got %v", what, err)
		}
	}
	refused := map[string]string{
		"the empty literal":     `export fn h(n ∈ 0..9) (Int) { g("") + n }`,
		"empty on both sides":   `export fn h(n ∈ 0..9) (Int) { g("" ++ "") + n }`,
		"an unknown string":     `export fn h(s ∈ String) (Int) { g(s) }`,
		"one arm empty":         `export fn h(n ∈ 0..9) (Int) { g(if n > 4 { "a" } else { "" }) }`,
		"a table holding empty": `export fn h(i ∈ 0..1) (Int) { t = array { "a", "" }; x = t[i]; g(x) }`,
		"the guard's other arm": `export fn h(s ∈ String) (Int) { if s != "" { 0 } else { g(s) } }`,
	}
	for what, src := range refused {
		err := legalGo(t, g+src)
		if err == nil || !strings.Contains(err.Error(), `!= ""`) {
			t.Errorf("%s: want it refused naming its claim, got %v", what, err)
		}
	}
	// THE PLANTED FAULT: λ is the equation's negation and nothing reads it so, and a
	// literal's own text is then no reason
	emit.PlantNotEmptyUnread = true
	if err := legalGo(t, g+accepted["one side of a ++"]); err == nil {
		t.Errorf("with `s != \"\"` read as no homomorphism `s ++ \"a\"` is still proven non-empty: the case cannot fail")
	}
	emit.PlantNotEmptyUnread = false
	// THE PLANTED FAULT: a name's finitely many values forgotten, so the
	// literal table's read is unknown
	emit.PlantChoicesUnread = true
	defer func() { emit.PlantChoicesUnread = false }()
	if err := legalGo(t, g+accepted["a literal table"]); err == nil {
		t.Errorf("with the table's entries unread its read is still proven non-empty: the case cannot fail")
	}
}

// A PARAMETER'S SORT IS ITS DECLARED SET'S (the book's finding 186). `==` is Δ_S of one sort S
// (ADR 0186) and an entry point's parameter has one, its header's, whether or not anything else
// uses it: read by use alone, `s == ""` was an operand of no sort, then an integer, and refused.
func TestEqualityTypesWhatItCompares(t *testing.T) {
	programs := []string{
		`export fn h(s ∈ String) (Int) { if s == "" { 1 } else { 0 } }`,
		`export fn h(s ∈ String) (Int) { if "a" != s { 1 } else { 0 } }`,
		`export fn h(s ∈ Bool) (Int) { if s == true { 1 } else { 0 } }`,
		`export fn h(s ∈ Array(0..9)) (Int) { if s == array { 1, 2 } { 1 } else { 0 } }`,
	}
	for _, src := range programs {
		if err := legalGo(t, src); err != nil {
			t.Errorf("%s: want it accepted, got %v", src, err)
		}
	}
	ir.PlantParamSortFromUse = true
	defer func() { ir.PlantParamSortFromUse = false }()
	for _, src := range programs {
		if err := legalGo(t, src); err == nil || !strings.Contains(err.Error(), "Δ_S") {
			t.Errorf("%s: with a parameter typed by its uses alone, want it refused by its sort, got %v: the case cannot fail", src, err)
		}
	}
}

// alloc(t) IS t, EXTENSIONALLY (ADR 0115; the book's finding 132): a literal's length and entries are the
// allocated table's, and a store into it makes another version, whose entries are not.
func TestAllocIsItsArgument(t *testing.T) {
	const f = "fn f(p ∈ Array(0..255)) (Int) where ∃ i ∈ 0..len(p) - 1 : p[i] == 0 { len(p) }\n"
	ok := f + "export fn h() (Int) { f(alloc(array { 116, 120, 0 })) }\n"
	if err := legalGo(t, ok); err != nil {
		t.Errorf("a 0 among the allocated literal's entries: %v", err)
	}
	for what, src := range map[string]string{
		"no 0":           f + "export fn h() (Int) { f(alloc(array { 116, 120, 1 })) }\n",
		"the 0 replaced": f + "export fn h() (Int) { var b := alloc(array { 116, 120, 0 }); b[2] := 5; f(b) }\n",
	} {
		if err := legalGo(t, src); err == nil || !strings.Contains(err.Error(), "f requires ∃") {
			t.Errorf("%s: want it refused by f's `where`, got %v", what, err)
		}
	}
	emit.PlantAllocOpaque = true
	defer func() { emit.PlantAllocOpaque = false }()
	if err := legalGo(t, ok); err == nil || !strings.Contains(err.Error(), "f requires ∃") {
		t.Errorf("with alloc opaque, want it refused by f's `where`, got %v: the case cannot fail", err)
	}
}
