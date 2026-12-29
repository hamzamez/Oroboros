package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A HEADER NAMES A SET IT IS GIVEN (core/family.go; docs/setparam-research.md): `fn push(S, t ∈ Array(S) inout, …, x ∈ S)` is a function for each set, what it asks and promises said at that set, and
// is proven at each it is called at.
func TestAHeaderNamesASetItIsGiven(t *testing.T) {
	planted.Beside(t)
	const (
		push = `fn push(S, t ∈ Array(S) inout, n ∈ Nat inout, x ∈ S) () where n < len(t) ensure n' == n + 1 && t'[n] == x && (∀ k ∈ 0..n - 1 : t'[k] == t[k]) { t[n] := x; n := n + 1 }
`
		into   = push + "export fn f(x ∈ 0..12) (r ∈ 0..12) { var t := array { 0 : k ∈ 0..3 }; var n := 0; push(0..9, t, n, x); t[0] }"
		outof  = "fn f(S, x ∈ S) (S) { x + 1 }\nexport fn g(n ∈ 0..9) (Int) { f(0..9, n) }"
		inner  = "fn f(S, n ∈ 0..9, d ∈ S) (S) { k = fn(x ∈ S) (S) { x }; k(d) }\nexport fn g(n ∈ 0..9) (0..9) { f(0..9, n, n) }"
		over   = "fn a(S, T, x ∈ S, f ∈ fn(x ∈ S) (T) pure) (T) { f(x) }\nexport fn g(n ∈ 0..9) (0..9) { a(0..9, 0..9, n, fn(x) { x + 1 }) }"
		file   = "set S = 0..3\nfn f(S, x ∈ S) (S) { x }\nexport fn g(n ∈ 0..9) (0..9) { f(0..9, n) }"
		monoid = `set Monoid(S) = set { m ∈ record { unit ∈ S, op ∈ fn(a ∈ S, b ∈ S) (S) pure } :
    (∀ a ∈ S : m.op(m.unit, a) == a && m.op(a, m.unit) == a) && (∀ a, b, c ∈ S : m.op(m.op(a, b), c) == m.op(a, m.op(b, c))) }
most = record { unit : 0, op : fn(a, b) { if a > b { a } else { b } } }
fn combine(S, t ∈ Array(S), m ∈ Monoid(S)) (S) { loop i = 0, a = m.unit { i >= len(t) -> a; else -> again(i + 1, m.op(a, t[i])) } }
`
		tag = "set V = 'red ∪ 'green\nfn f(S, x ∈ S) (S) { x }\nexport fn g(n ∈ 0..9) (Int) { case f(V, if n > 3 { 'red } else { 'green }) { 'red -> 1; 'green -> 2 } }"
	)
	logicAsk(t, []logicCase{
		{"what is put there", push + "export fn f(x ∈ 0..9) (r ∈ 0..9) ensure r == x { var t := array { 0 : k ∈ 0..3 }; var n := 0; push(0..9, t, n, x); t[0] }", ""},
		{"a text", push + "export fn f(x ∈ String) (r ∈ Bool) ensure r == true { var t := array { \"\" : k ∈ 0..3 }; var n := 0; push(String, t, n, x); push(String, t, n, \"b\"); t[0] == x }", ""},
		{"out of the set", into, "push(0..9)'s parameter x is in 0..9, which is not proven here"},
		{"a result out of it", outof, "f(0..9), line 1: the body does not establish 0 <= result && result <= 9"},
		{"at a set that holds it", "fn f(S, x ∈ S) (Int) { x + 1 }\nexport fn g(n ∈ 0..9) (Int) { f(0..9, n) + f(Nat, n) }", ""},
		{"of itself in another", "fn a(S, x ∈ S) (S) { x }\nfn b(S, x ∈ S) (S) { a(S, a(S, x)) }\nexport fn g(n ∈ 0..9) (r ∈ 0..9) ensure r == n { b(0..9, n) }", ""},
		{"of two sets", "fn a(S, T, x ∈ S, f ∈ fn(x ∈ S) (T) pure) (T) { f(x) }\nexport fn g(n ∈ 0..9) (0..10) { a(0..9, 0..10, n, fn(x) { x + 1 }) }", ""},
		{"a function out of its set", over, "a(0..9, 0..9)'s `where` is false at a call"},
		{"a set the file names", "set Row = Array(0..9)\nfn f(S, x ∈ S) (S) { x }\nexport fn g(n ∈ 0..9) (Int) { r = f(Row, array { n, 2 }); r[1] }", ""},
		{"a record", "set P = record { a ∈ 0..9, b ∈ String }\nfn f(S, x ∈ S) (S) { x }\nexport fn g(n ∈ 0..9) (r ∈ 0..9) ensure r == n { p = f(P, record { a : n, b : \"x\" }); p.a }", ""},
		{"a variant", tag, ""},
		{"a claimed function in it", inner, ""},
		{"the file's set of its name", file, ""},
		{"of every one of the set", "fn f(S, x ∈ S) () where ∀ y ∈ S : y <= x { () }\nexport fn g(n ∈ 0..9) (Int) { f(0..9, 9); n }", ""},
		{"and not of a greater", "fn f(S, x ∈ S) () where ∀ y ∈ S : y <= x { () }\nexport fn g(n ∈ 0..9) (Int) { f(0..19, 9); n }", "f(0..19)'s `where`"},
		{"a monoid of it", monoid + "export fn g(n ∈ 0..9) (Nat) { combine(Nat, array { n, 3 }, most) }", ""},
		{"no monoid of it", monoid + "export fn g(n ∈ 0..9) (Int) { combine(Int, array { n, 3 }, most) }", "combine(Int)'s `where` is false at a call"},
		// what is no call of it
		{"no set", "fn f(S, x ∈ S) (S) { x }\nexport fn g(n ∈ 0..9) (0..9) { f(3, n) }", "f's parameter S is a set, which its header names, and it is given an integer"},
		{"the set left out", "fn f(S, x ∈ S) (S) { x }\nexport fn g(n ∈ 0..9) (0..9) { f(n) }", "f takes 2 arguments, S among them a set, and is given 1"},
		{"two sorts for one", "fn f(S, t ∈ Array(S), u ∈ Array(S)) (Int) { len(t) + len(u) }\nexport fn g(n ∈ 0..9) (Int) { f(String, array { \"a\" }, array { n }) }", "n is Int, but String is required here"},
		{"a set where a value is", "fn f(S, x ∈ S) (Int) { S + 1 }\nexport fn g(n ∈ 0..9) (Int) { f(0..9, n) }", "0..9 is a set, a static value, and has no value at run time"},
		{"from outside", "export fn f(S, x ∈ S) (S) { x }", "its parameter S is a set, which no caller outside the program can give"},
		{"another name of nothing", "fn f(S, x ∈ Sx) (S) { x }\nexport fn g(n ∈ 0..9) (0..9) { n }", "names Sx, which is no set"},
	})
	logicPlanted(t, &eval.PlantFamilyUnmade, "the family itself", outof, "which is no set")
	logicPlanted(t, &eval.PlantMemberForgetsItsSet, "the member at ℤ", into, "")
	logicPlanted(t, &core.PlantMemberArrowUnowed, "a function's answers unowed", over, "0 <= result && result <= 9")
	logicPlanted(t, &core.PlantLambdaForgetsItsSet, "a λ's set uncaptured", inner, "names S, which is no set")
	logicPlanted(t, &core.PlantParameterIsTheFilesSet, "the file's set", file, "which is not proven here")
	logicPlanted(t, &core.PlantVariantNoValue, "a variant's name is nothing", tag, "V is not bound")
}
