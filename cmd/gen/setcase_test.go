package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A DEFINITION IS BY THE CASES OF ITS SET (ADR 0317, core/setcase.go, eval/setcase.go): `case S { … }` has an arm for each way a set is made, and the member at a set is that arm with the set's parts put in. Each claim below holds of
// one arm alone, and of the fields in one order.
func TestADefinitionIsByTheCasesOfItsSet(t *testing.T) {
	planted.Beside(t)
	const kind = `set P = record { a ∈ Int, b ∈ Bool }
set C = 'red ∪ 'held(Int)
fn k(S, x ∈ S) (Int) {
    case S {
        0..9             -> 1
        Int              -> 2
        String           -> 3
        ()               -> 4
        A × B            -> { (a, b) = x; 10 * k(A, a) + k(B, b) }
        Option(T)        -> 5
        Array(T)         -> 6
        record { l ∈ T } -> { t = array { k(T, x.l) : l }; 10 * t[0] + t[1] }
        'c(T)            -> case x { 'c -> 7; 'c(y) -> k(T, y) }
        else             -> 8
    }
}
`
	is := func(given, want string) string {
		return kind + "export fn g(n ∈ 0..9) (Int) { r = k(" + given + "); assert r == " + want + "; r }"
	}
	by := func(body, given string) string {
		return "fn f(S, x ∈ S) (Int) { " + body + " }\nexport fn g(n ∈ 0..9) (Int) { f(" + given + ") }"
	}
	logicAsk(t, []logicCase{
		{"a range the first arm is of", is("0..5, 3", "1"), ""},
		{"a wider one", is("0..99, n", "2"), ""},
		{"a text", is(`"a"`, "3"), ""},
		{"nothing", is("()", "4"), ""},
		{"numbers with places", strings.Replace(is("D(2, 0..9), 1.5", "29"), "Int              ->", "D(k, T) -> k * 10 + sup(T)\n        Int              ->", 1), ""},
		{"a grid of no whole number", by("1", "D(1.5, 0..9), 1"), "a number known while compiling"},
		{"a grid of no range", by("1", "D(1, String), 1"), "is a range"},
		{"a pair, by its parts", is(`(n, "a")`, "23"), ""},
		{"an Option", is("Option(Int), 'none", "5"), ""},
		{"a table", is("array { n }", "6"), ""},
		{"a record, its fields by their names", is(`record { b : "x", a : n }`, "23"), ""},
		{"a constructor alone", is("C, 'red", "7"), ""},
		{"and one that holds", is("C, 'held(n)", "2"), ""},
		{"of no arm but the last", is("true", "8"), ""},
		{"a set no arm is of", by("case S { Int -> 1; Array(T) -> 2 }", `"a"`), "its `case` on a set has no arm for String"},
		{"a part no arm is of", by("case S { Int -> 1; A × B -> { (a, b) = x; f(B, b) } }", "(1, true)"), "no arm for Bool"},
		{"a field's name outside", by("case S { Int -> 1; record { l ∈ T } -> x.l }", "n"), "l is said here of no field"},
		{"a constructor's outside", by("case S { Int -> 1; 'c(T) -> len(c) }", "n"), "c is said here of no constructor"},
		{"no arm", by("case S { }", "n"), "case"},
		{"one arm after the last", by("case S { else -> 1; Int -> 2 }", "n"), "else"},
		{"a set that has no such name", by("case S { Row -> 1; else -> 2 }", "n"), "Row is no set here"},
		{"itself at its own set", by("case S { Int -> 1; Array(T) -> f(S, x) }", "array { n }"), "is a function of the logic defined by itself"},
		{"a promise its cases keep", "fn f(S, x ∈ S) (r ∈ Int) ensure r >= 1 { case S { Int -> 1; Array(T) -> 2 } }\nexport fn g(n ∈ 0..9) (Int) { f(array { n }) }", ""},
		{"and one they do not", "fn f(S, x ∈ S) (r ∈ Int) ensure r >= 1 { case S { Int -> 1; Array(T) -> 0 } }\nexport fn g(n ∈ 0..9) (Int) { f(array { n }) }", "does not establish its `ensure`"},
		{"an element of the set given", "fn f(S, n ∈ Int) (Bool) { case S { Int -> n ∈ S; else -> false } }\nexport fn g(n ∈ 0..9) (Bool) { r = f(0..5, 7); assert !r; f(0..5, n) }", ""},
	})
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant           *bool
		what, src, want string
	}{
		{&eval.PlantFirstArmTaken, "the first arm whatever the set", is("0..99, n", "1"), ""},
		{&eval.PlantPartsReversed, "the fields from the last", is(`record { b : "x", a : n }`, "32"), ""},
		{&core.PlantPartNamedAnywhere, "a field's name anywhere", by("case S { Int -> 1; record { l ∈ T } -> x.l }", "n"), "l is not bound"},
	} {
		*c.plant = true
		err := logicGen(t, c.src)
		*c.plant = false
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("with %s: %v; want %q", c.what, err, c.want)
		}
	}
	// ONE THAT CALLS ITSELF AT ITS OWN SET is a recursion, and taken for a part's it is made of itself with no end but the evaluator's own.
	core.PlantAnyCallOfItself = true
	defer func() { core.PlantAnyCallOfItself = false }()
	if err := logicGen(t, by("case S { Int -> 1; Array(T) -> f(S, x) }", "array { n }")); err == nil || strings.Contains(err.Error(), "defined by itself") {
		t.Errorf("taken for a call at a part: %v; want no end of it", err)
	}
}

// A CONSTRUCTOR IS MADE BY ITS NAME (ADR 0317's variant's arm, read the other way): in `'c(T) -> case w { 'c -> 'c; 'c(U) -> 'c(e); else -> f }` w is a text, the arms are the constructors of the set given, each chosen by its
// name, and `else` a text that names none.
func TestAConstructorIsMadeByItsName(t *testing.T) {
	planted.Beside(t)
	const made = `set C = 'red ∪ 'held(0..9) ∪ 'pair(0..9, Bool)
fn of(S, w ∈ String) (Option(S)) {
    case S { 'c(T) -> case w { 'c -> 'some('c); 'c(U) -> 'some('c(least(U))); else -> 'none }; else -> 'none }
}
fn least(S) (S) { case S { Int -> inf(S); Bool -> false; A × B -> (least(A), least(B)) } }
fn known(x ∈ Option(C)) (Int) { case x { 'none -> 0; 'some(y) -> case y { 'red -> 1; 'held(n) -> 2 + n; 'pair(n, b) -> if b { 20 } else { 10 + n } } } }
`
	is := func(w, want string) string {
		return made + "export fn g(n ∈ 0..9) (Int) { r = known(of(C, " + w + ")); assert r == " + want + "; r }"
	}
	by := func(arms string) string {
		return "set C = 'red ∪ 'held(0..9)\nfn f(S, w ∈ String, d ∈ S) (S) { case S { 'c(T) -> case w { " + arms + " }; else -> d } }\nexport fn g(n ∈ 0..9) (Int) { case f(C, if n == 3 { \"red\" } else { \"held\" }, 'red) { 'red -> 1; 'held(m) -> m } }"
	}
	logicAsk(t, []logicCase{
		{"one that holds nothing", is(`"red"`, "1"), ""},
		{"one that holds a number", is(`"held"`, "2"), ""},
		{"one that holds two", is(`"pair"`, "10"), ""},
		{"a text that names none", is(`"blue"`, "0"), ""},
		{"a text not known", by("'c -> 'c; 'c(U) -> 'c(inf(U)); else -> d"), ""},
		{"and no `else`", by("'c -> 'c; 'c(U) -> 'c(inf(U))"), "with an `else` for one that names none"},
		{"the set it holds by the arm's own name", by("'c -> 'c; 'c(T) -> 'c(inf(T)); else -> d"), ""},
		{"a value it may not hold", by("'c -> 'c; 'c(U) -> 'c(sup(U) + 1); else -> d"), "does not establish that its result is in C"},
		{"the arms in another order", by("'c(U) -> 'c(inf(U)); 'c -> 'c; else -> d"), ""},
		{"a value and its constructor", "set C = 'red ∪ 'held(0..9)\nfn same(S, x ∈ S) (S) { case S { 'c(T) -> case x { 'c -> 'c; 'c(y) -> 'c(y) }; else -> x } }\nexport fn g(n ∈ 0..9) (Int) { case same(C, 'held(n)) { 'red -> 0; 'held(m) -> { assert m == n; m } } }", ""},
		{"one arm of the two", by("'c -> 'c; else -> d"), "this case has two arms"},
		{"an arm after the last", by("'c -> 'c; 'c(U) -> 'c(inf(U)); else -> d; 'c -> 'c"), "an arm after `else`"},
		{"a set there is", by("'c -> 'c; 'c(Int) -> 'c(0); else -> d"), "`Int` is a set already"},
		{"a constructor outside", "fn f(S, x ∈ S) (S) { case S { 'c(T) -> 'c; else -> x } }\nexport fn g(n ∈ 0..9) (Int) { f(0..9, n) }", "c is said here of no constructor"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &eval.PlantFirstTagNamed, "any text taken for the first's name", is(`"held"`, "1"), "")
}
