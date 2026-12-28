package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// lawCase is a program and what its refusal says, "" where it is accepted.
type lawCase struct{ name, src, says string }

// asked is what is wrong with the answer to c, "" where nothing is.
func (c lawCase) asked(t *testing.T) string {
	t.Helper()
	_, err := genGo(t, c.src)
	return c.wrong(err)
}

func (c lawCase) onWindows(t *testing.T) string {
	t.Helper()
	_, err := genWin(t, c.src)
	return c.wrong(err)
}

func (c lawCase) wrong(err error) string {
	switch {
	case c.says == "" && err != nil:
		return c.name + " is refused: " + err.Error()
	case c.says != "" && (err == nil || !strings.Contains(err.Error(), c.says)):
		return c.name + ": want a refusal that says " + c.says + "; got " + errText(err)
	}
	return ""
}

func errText(err error) string {
	if err == nil {
		return "no refusal"
	}
	return err.Error()
}

// A QUANTIFIER BINDS SEVERAL NAMES (j.md §2.10): ∀ a, b ∈ S, c ∈ T : φ is ∀ a ∈ S : ∀ b ∈ S : ∀ c ∈ T : φ, and a later set may name an earlier binder. The one set of several names names
// none of them: read as the nested form, `∀ i, j ∈ 0..i` would range j below the new i, and i below another.
func TestAQuantifierBindsSeveralNames(t *testing.T) {
	planted.Beside(t)
	of := func(phi string) string {
		return "export fn f(n ∈ 0..9, i ∈ 0..9) (Int) { assert " + phi + "; n }\n"
	}
	own := lawCase{"the set of two names one of them", of("∀ i, j ∈ 0..i : j <= i"), "the one set of i, j names i"}
	for _, c := range []lawCase{
		{"two of one set", of("∀ a, b ∈ 0..n : a + b <= 2 * n"), ""},
		{"and false", of("∀ a, b ∈ 0..n : a + b <= n"), "an `assert`"},
		{"two sets", of("∀ a ∈ 0..n, b ∈ 0..a : b <= n"), ""},
		{"a later set names an earlier name", of("∀ a, b ∈ 0..n, c ∈ a..b : a <= c && c <= n"), ""},
		{"there are two", of("∃ a, b ∈ 0..18 : a + b == n + i"), ""},
		{"one name twice", of("∀ a, a ∈ 0..n : a <= n"), "binds a twice"},
		{"one name twice, of two sets", of("∀ a ∈ 0..n, a ∈ 0..n : a <= n"), "binds a twice"},
		{"no set", of("∀ a, b : a <= n"), "`∀ a, b ∈ S : φ`"},
		own,
	} {
		if no := c.asked(t); no != "" {
			t.Error(no)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantOneSetNamesItsNames = true
	defer func() { core.PlantOneSetNamesItsNames = false }()
	if own.asked(t) == "" {
		t.Error("with the set naming its own binders let through, nothing here fails")
	}
}

const evens = "set Even = set { x ∈ 0..8 : x mod 2 == 0 }\n"

// onlyOfEvens commutes on the even numbers below 9 and nowhere else: 1 with 2 is 0, and 2 with 1 is 3.
const onlyOfEvens = "fn(a, b) { if a mod 2 == 0 { a + b } else { 0 } }"

func lawAt(set, op string) string {
	return "use next/algebra\n" + evens + "set Two = 0..3 ∪ 6..8\nfn g(x ∈ 0..9) (Int) where algebra.commuting(" + set + ", " + op + ") { x }\nexport fn f(x ∈ 0..9) (Int) { g(x) }\n"
}

// A LAW IS SAID ONCE (ADR 0308 item 4), a function of the logic whose parameter is a set, and a set of records names it: `set { m ∈ Monoid(S) : commuting(S, m.op) }`. The set given is any set of
// whole numbers, one with a condition too, and the law's name is its module's wherever the set is used.
func TestALawIsSaidOnce(t *testing.T) {
	planted.Beside(t)
	if f := func(a, b int) int {
		if a%2 == 0 {
			return a + b
		}
		return 0
	}; f(1, 2) == f(2, 1) || f(2, 4) != f(4, 2) {
		t.Fatal("the operation does not tell the even numbers from the others, and the cases say nothing")
	}
	way := func(set, op string) string {
		return "use next/algebra\nset Loose(S) = set { m ∈ algebra.Way(S) : algebra.commuting(S, m.op) }\nfn g(m ∈ " + set + ", x ∈ 0..3) (Int) { m.op(x, x) }\n" +
			"export fn f(x ∈ 0..3) (Int) { g(record { unit : 0, op : fn(a, b) { " + op + " } }, x) }\n"
	}
	overRange := lawCase{"a law over a range", lawAt("0..8", "fn(a, b) { a + b }"), ""}
	overEven := lawCase{"a law over a set with a condition", lawAt("Even", onlyOfEvens), ""}
	imported := lawCase{"a set of another module's", way("algebra.Commutative(Int)", "a + b"), ""}
	broken := lawCase{"a law broken, and where", way("algebra.Commutative(0..8)", "if a == 0 { b } else if b == 0 { a } else { 8 - a }"),
		"`next/algebra`.associative(0..8, m.op): m.op(m.op(1, 1), 1) == m.op(1, m.op(1, 1)), which is false"}
	for _, c := range []lawCase{
		overRange, overEven, imported, broken,
		{"false over a range", lawAt("0..8", onlyOfEvens), "`next/algebra`.commuting(0..8, "},
		{"over a union", lawAt("Two", "fn(a, b) { if a == 5 { 1 } else { a + b } }"), ""},
		{"false over a union", lawAt("Two", "fn(a, b) { if a == 6 { 1 } else { a + b } }"), "`next/algebra`.commuting(set { "},
		{"false over a set with a condition", lawAt("set { x ∈ 0..8 : x mod 3 != 1 }", onlyOfEvens), "`next/algebra`.commuting(set { x ∈ 0..8 : x mod 3 != 1 }, "},
		{"a set of the program's, by the library's law", way("Loose(Int)", "a * b"), ""},
		{"and false of it", way("Loose(Int)", "a * 2 + b"), "`next/algebra`.commuting(Int, m.op), which does not hold"},
		{"a set of another module's, false", way("algebra.Commutative(Int)", "if a == 0 { b } else { a }"), "`next/algebra`.commuting(Int, m.op), which does not hold"},
		{"a range where a number is taken", "fn half(x ∈ Int) (Int) { x / 2 }\nfn g(x ∈ 0..9) (Int) where half(0..9) == 4 { x }\nexport fn f(x ∈ 0..9) (Int) { g(x) }\n", "a pair, or a range, stands where a number does"},
		{"a set in a computation", evens + "fn h(s) { 3 }\nfn k(s) { s }\nexport fn f() (Int) { h(k(Even)) }\n", "a set has no representation"},
	} {
		if no := c.asked(t); no != "" {
			t.Error(no)
		}
	}
	if !planted.Due(t) {
		return
	}
	fails := func(p *bool, name string, c lawCase) {
		*p = true
		defer func() { *p = false }()
		if c.asked(t) == "" {
			t.Errorf("with %s, %s fails nothing", name, c.name)
		}
	}
	fails(&core.PlantLawTakesNoRange, "a range refused in a claim", overRange)
	fails(&core.PlantLawLostWithItsSet, "a law's name left as its module writes it", imported)
	fails(&core.PlantConditionUngiven, "a set with a condition given as its text", overEven)
	fails(&eval.PlantLawNotReadThrough, "a broken law said by its name alone", broken)
	fails(&eval.PlantConditionUnread, "a set with a condition taken for its base", overEven)
}

// TWO ABSENCES ARE ONE IN A CLAIM (ADR 0186): a sum's elements are compared by their tags, and by what is beside a tag only where it selects it. A table's 'none has a slot beside it that nothing
// says anything of, and `either(a, 'none) == a` did not follow of an a read from one.
func TestTwoAbsencesAreOneInAClaim(t *testing.T) {
	planted.Beside(t)
	const either = "fn either(a, b) { case a { 'none -> b; 'some(x) -> 'some(x) } }\n"
	of := func(claim string) string {
		return either + "fn val(a) { case a { 'none -> 0; 'some(x) -> x } }\nexport fn f(n ∈ 0..9) (Int) {\n    var b := array { 'none : _ ∈ 0..3 }\n" +
			"    loop i = 0 { i >= n -> (); else -> { b[i mod 4] := 'some(i); again(i + 1) } }\n    a = b[0]\n    c = b[1]\n    assert " + claim + "\n    val(a) + val(c)\n}\n"
	}
	one := lawCase{"one beside nothing", of("either(a, 'none) == a"), ""}
	choice := lawCase{"a choice of two", of("either(either(a, c), 'none) == either(a, either('none, c))"), ""}
	for _, c := range []lawCase{
		one, choice,
		{"the other way", of("either('none, a) == a"), ""},
		{"the first of two is not the last", of("either(a, c) == either(c, a)"), "an `assert`"},
		{"the values are compared where there are two", of("a == c"), "an `assert`"},
	} {
		if no := c.asked(t); no != "" {
			t.Error(no)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []*bool{&eval.PlantAbsenceComparedInAClaim, &eval.PlantChoiceOfNoVariant} {
		*p = true
		if one.asked(t) == "" && choice.asked(t) == "" {
			t.Error("a fault of the comparison fails nothing here")
		}
		*p = false
	}
}
