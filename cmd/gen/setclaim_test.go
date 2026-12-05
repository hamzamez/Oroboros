package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/eval"
)

// A CLAIM ACTS ON ITS SET'S COMPONENTS (core/setclaim.go): a variant's payload where its tag selects it, a tuple's components, a
// table's elements, at a parameter and at a binder, whoever reads them.
func TestAClaimActsOnItsSetsComponents(t *testing.T) {
	const f = "fn f(o ∈ Option(0..9)) (Int) { case o { 'some(x) -> x; 'none -> 0 } }\nexport fn main"
	const unread = "fn f(o ∈ Option(0..9)) (Int) { 1 }\nexport fn main"
	for _, c := range []struct {
		src, want string // "" accepted
		plant     *bool
	}{
		{f + "(n ∈ 0..1000) (Int) { f('some(n)) }", "`o'some`, declared in 0..9, requires n <= 9", &core.PlantStructuredClaimUnowed},
		{f + "(n ∈ 0..1000) (Int) { f(if n < 10 { 'some(n) } else { 'none }) }", "", nil},
		{f + "(m ∈ Map(Int, Int)) (Int) { f(m[1]) }", "`o'some`, declared in 0..9, requires", &core.PlantStructuredClaimUnowed},
		{f + "(m ∈ Map(Int, 0..9)) (Int) { f(m[1]) }", "", nil},
		{unread + "(n ∈ 0..1000) (Int) { f('some(n)) }", "`o'some`, declared in 0..9,", &core.PlantTupleMarkDropped},
		{unread + "(n ∈ 0..1000) (Int) { f(if n < 10 { 'some(n) } else { 'none }) }", "", nil},
		{"export fn main(n ∈ 0..1000) (Int) { x ∈ Option(0..9) = 'some(n); case x { 'some(v) -> v; 'none -> 0 } }",
			"the claim `x'some` ∈ 0..9 is not proven", nil},
		{"export fn main(n ∈ 0..9) (Int) { x ∈ Option(0..9) = 'some(n); case x { 'some(v) -> v; 'none -> 0 } }", "", nil},
		{"export fn main(n ∈ 0..9) (Int) { x ∈ Option(String) = 'some(n); case x { 'some(v) -> 1; 'none -> 0 } }",
			"but String is required here", nil},
		{"export fn main(n ∈ 0..1000) (Int) { x ∈ (0..9, 0..9) = (n, 1); (a, b) = x; a + b }", "the claim x.`1` ∈ 0..9 is not proven", nil},
		{"export fn main(n ∈ 0..9) (Int) { x ∈ (0..9, 0..9) = (n, 1); (a, b) = x; a + b }", "", nil},
		{"export fn main(n ∈ 0..1000) (Int) { x ∈ Array(0..9) = alloc(array { n, 1 }); x[0] }",
			"the claim x ∈ Array(0..9) is not proven", &core.PlantBinderTableUnowed},
		{"export fn main(n ∈ 0..1000) (Int) { x ∈ Array(0..9) = alloc(array { n, 1 }); 5 }",
			"the claim x ∈ Array(0..9) is not proven", &core.PlantBinderTableUnowed},
		{"export fn main(n ∈ 0..9) (Int) { x ∈ Array(0..9) = alloc(array { n, 1 }); x[0] }", "", nil},
		{"export fn main(n ∈ 0..900) (Int) { x ∈ Map(Int, 0..9) = map { 1 : n }; len(x) }",
			"the claim x ∈ a map of values in 0..9 is not proven", &core.PlantBinderTableUnowed},
	} {
		_, err := onGo(t, c.src+"\n")
		switch {
		case c.want == "" && err != nil:
			t.Errorf("refused, and its claim holds:\n%s\n%v", c.src, err)
		case c.want != "" && !says(err, c.want+"|parameter `o'some` is in 0..9, which is not proven here"): // the old's words, or the evaluator's
			t.Errorf("want it refused, %q, got %v:\n%s", c.want, err, c.src)
		}
		if c.plant == nil {
			continue
		}
		// D's fault drops the binder's mark on both paths; the option's marks are the old reducer's, the evaluator owing a
		// header's set by itself, its own fault the payload unowed
		if !useEval || c.plant == &core.PlantBinderTableUnowed {
			*c.plant = true
			_, err = onGo(t, c.src+"\n")
			*c.plant = false
			if err != nil {
				t.Errorf("as before it is refused too, so the case cannot fail: %v\n%s", err, c.src)
			}
		}
		if useEval {
			ev := &eval.PlantPayloadUnowed
			if c.plant == &core.PlantBinderTableUnowed {
				ev = &eval.PlantBinderMarkUnread
			}
			*ev = true
			_, err = onGo(t, c.src+"\n")
			*ev = false
			if err != nil {
				t.Errorf("the evaluator's fault: refused too, so the case cannot fail: %v\n%s", err, c.src)
			}
		}
	}
}

// AN ARROW'S DOMAIN IS OWED WHERE IT IS APPLIED: id_T ∘ f ∘ id_S.
func TestAnArrowsDomainIsOwedWhereItIsApplied(t *testing.T) {
	const bad = `fn f(g ∈ fn(x ∈ 0..9) (Int)) (Int) { g(500) }
export fn main(n ∈ 0..1000) (Int) { f(fn(x) { x + n }) }
`
	if _, err := onGo(t, bad); err == nil || !strings.Contains(err.Error(), "declared in 0..9, and a call passes 500") {
		t.Errorf("g(500) at g ∈ fn(x ∈ 0..9): want it refused, got %v", err)
	}
	// a λ that writes a cell, expanded before the state translation
	const cell = `fn each(f ∈ fn(x ∈ 0..9) ()) () { f(500) }
export fn main(n ∈ 0..1000) (Int) {
    var c := n
    each(fn(x) { c := c + x })
    c
}
`
	if _, err := onGo(t, cell); err == nil || !strings.Contains(err.Error(), "declared in 0..9, and a call passes 500") {
		t.Errorf("f(500) at f ∈ fn(x ∈ 0..9) with a λ that writes a cell: want it refused, got %v", err)
	}
	plant := &core.PlantArrowDomainUnowed // each path's own fault: the old's rewriting, the evaluator's λ
	if useEval {
		plant = &eval.PlantArrowDomainUnread
	}
	*plant = true
	_, err1 := onGo(t, bad)
	_, err2 := onGo(t, cell)
	*plant = false
	if err1 != nil || err2 != nil {
		t.Errorf("with no domain owed they are refused too, so the cases cannot fail: %v %v", err1, err2)
	}
	const good = `fn each(t ∈ Array(0..9), f ∈ fn(x ∈ 0..9) ()) () {
    loop i = 0 { i >= len(t) -> (); else -> { f(t[i]); again(i + 1) } }
}
export fn main(t ∈ Array(0..9)) (Int) {
    var c := 0
    each(t, fn(x) { c := if c < 100 { c + x } else { c } })
    c
}
`
	if _, err := onGo(t, good); err != nil {
		t.Errorf("a table's elements, in the table's set: %v", err)
	}
}

// x mod n IS IN [0, n) whatever x is (lang's fact mod_divisor_pos): a table of ten is read at it, and one of nine is not.
func TestAModIsInItsDivisor(t *testing.T) {
	src := func(n, where string) string {
		return "export fn f(x ∈ Int, n ∈ Int, p ∈ Array(Int)) (Int) where len(p) == " + n + where + " { p[x mod 10] }\n"
	}
	if _, err := onGo(t, src("10", "")); err != nil {
		t.Error(err)
	}
	if _, err := onGo(t, src("9", "")); err == nil || !strings.Contains(err.Error(), "x mod 10 < len(p) does not follow") {
		t.Errorf("a table of nine: want it refused, got %v", err)
	}
	const byN = "export fn f(x ∈ -1000..1000, n ∈ 0..100, p ∈ Array(0..5)) (Int) where n >= %s && len(p) == n { p[x mod n] }\n"
	if _, err := onGo(t, strings.Replace(byN, "%s", "1", 1)); err != nil {
		t.Error(err)
	}
	if _, err := onGo(t, strings.Replace(byN, "%s", "0", 1)); err == nil {
		t.Error("a divisor that may be 0 is accepted")
	}
}

// A RECORD OF ONE FIELD IS ITS FIELD (data.md §3.6, a product of one factor), and a literal table's record is read by its label.
func TestARecordOfOneFieldIsItsField(t *testing.T) {
	progs := []string{
		"export fn f(n ∈ 0..9) (record { x ∈ 0..9 }) { record { x : n } }\n",
		`fn g(n ∈ 0..9) (record { x ∈ 0..9 }) { if n > 4 { record { x : n } } else { record { x : 1 } } }
export fn f(n ∈ 0..9) (Int) { g(n).x }
`,
		`export fn f(n ∈ 0..9) (Int) {
    r = loop i = 0, r = record { x : n } { i > 3 -> r; else -> again(i + 1, record { x : r.x }) }
    r.x
}
`,
		`export fn f(n ∈ 0..9) (Int) {
    var t := array { record { x : 0 } : k ∈ 0..9 }
    t[n] := record { x : 4 }
    t[n].x
}
`,
	}
	for _, p := range progs {
		if _, err := onGo(t, p); err != nil {
			t.Errorf("%v:\n%s", err, p)
		}
	}
	const literal = `export fn f(n ∈ 0..9) (Int) {
    t = array { record { x : n, y : 1 }, record { x : 2, y : 2 } }
    t[n mod 2].x
}
`
	if _, err := onGo(t, literal); err != nil {
		t.Error(err)
	}
	if useEval { // the evaluator's: a one-field record stored whole in a table of its field
		eval.PlantRecordOfOneWhole = true
		_, err := onGo(t, progs[3])
		eval.PlantRecordOfOneWhole = false
		if err == nil {
			t.Error("eval.PlantRecordOfOneWhole: the store accepted, so the case cannot fail")
		}
	}
	defer oldPath()() // the old reducer's faults, its shapes and its products of one: they go at step 5(e1)
	core.PlantLiteralUnshaped = true
	_, err := onGo(t, literal)
	core.PlantLiteralUnshaped = false
	if err == nil {
		t.Error("with a literal's records unread it is accepted: the case cannot fail")
	}
	core.PlantProductOfOne = true
	defer func() { core.PlantProductOfOne = false }()
	for _, p := range progs[:2] {
		if _, err := onGo(t, p); err == nil {
			t.Errorf("with a product of one a tuple it is accepted, so the case cannot fail:\n%s", p)
		}
	}
}

// A CALL WRITTEN AS AN ARGUMENT HAS ITS DEFINITION'S `ensure` (core/ensured.go): f(g(a)) is let x = g(a) in f(x).
func TestACallsEnsureIsItsArguments(t *testing.T) {
	src := func(v string) string {
		return `fn holds(t ∈ Array(0..255)) (Int) where ∃ i ∈ 0..len(t) - 1 : t[i] == 0 { len(t) }
fn made(n ∈ 1..100, v ∈ 0..9) (r ∈ Array(0..255)) ensure ∃ i ∈ 0..len(r) - 1 : r[i] == ` + v + ` {
    var b := array { 5 : k ∈ 0..n }
    b[0] := v
    b[n] := ` + v + `
    b
}
export fn f(n ∈ 1..100, v ∈ 0..9) (Int) { holds(made(n, v)) }
`
	}
	if _, err := onGo(t, src("0")); err != nil {
		t.Error(err)
	}
	if _, err := onGo(t, src("7")); err == nil || !strings.Contains(err.Error(), "holds requires ∃") {
		t.Errorf("a table known to hold a 7: want it refused, got %v", err)
	}
}
