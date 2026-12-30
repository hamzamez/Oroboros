package gen

import (
	"fmt"
	"os"
	"strings"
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
		{"too few", "fn f(S, x ∈ S, y ∈ S) (S) { x }\nexport fn g(n ∈ 0..9) (0..9) { f(n) }", "f takes 3 arguments, S among them a set, and is given 1"},
		{"two sorts for one", "fn f(S, t ∈ Array(S), u ∈ Array(S)) (Int) { len(t) + len(u) }\nexport fn g(n ∈ 0..9) (Int) { f(String, array { \"a\" }, array { n }) }", "n is Int, but String is required here"},
		{"a set where a value is", "fn f(S, x ∈ S) (Int) { S + 1 }\nexport fn g(n ∈ 0..9) (Int) { f(0..9, n) }", "0..9 is a set, a static value, and has no value at run time"},
		{"from outside", "export fn f(S, x ∈ S) (S) { x }", "its parameter S is a set, which no caller outside the program can give"},
		{"another name of nothing", "fn f(S, x ∈ Sx) (S) { x }\nexport fn g(n ∈ 0..9) (0..9) { n }", "names Sx, which is no set"},
	})
	logicPlanted(t, &eval.PlantFamilyUnmade, "the family itself", outof, "which is no set")
	logicPlanted(t, &eval.PlantMemberForgetsItsSet, "the member at ℤ", into, "")
	logicPlanted(t, &core.PlantMemberArrowUnowed, "a function's answers unowed", over, "") // the member knows what its function answers, and nobody was asked it
	logicPlanted(t, &core.PlantLambdaForgetsItsSet, "a λ's set uncaptured", inner, "names S, which is no set")
	logicPlanted(t, &core.PlantParameterIsTheFilesSet, "the file's set", file, "which is not proven here")
	logicPlanted(t, &core.PlantVariantNoValue, "a variant's name is nothing", tag, "V is not bound")
}

// A SET A CALL LEAVES OUT IS THE WHOLE SORT of what is given (ADR 0066 item 2; eval/leftout.go), found the same whatever the prover knows, and so claims the least: what needs more is written.
func TestASetLeftOutIsTheSort(t *testing.T) {
	planted.Beside(t)
	const (
		same = "fn same(S, a ∈ S, b ∈ S) (Bool) { a == b }\n"
		put  = "fn put(S, t ∈ Array(S) inout, x ∈ S) () where len(t) > 0 { t[0] := x }\n"
		most = "use next/algebra\nfn most(S, t ∈ Array(S), m ∈ algebra.Monoid(S)) (S) { loop i = 0, a = m.unit { i >= len(t) -> a; else -> again(i + 1, m.op(a, t[i])) } }\n" +
			"up = record { unit : 0, op : fn(a, b) { if a > b { a } else { b } } }\n"
		choice   = "export fn f(k ∈ 0..9) (Int) { t = if k > 3 { array { 9 - i : i ∈ 0..k } } else { array { 8 - i : i ∈ 0..k } }; first(t) }"
		mapsKeys = "export fn f(k ∈ 0..9) (Int) { var m := map(4); m[k] := 1; t = keys(m); if len(t) > 0 { first(t) } else { 0 } }"
		two      = same + "export fn g(n ∈ 0..9) (Bool) { same(n, \"x\") }"
	)
	logicAsk(t, []logicCase{
		{"an integer", "fn f(S, x ∈ S) (S) { x }\nexport fn g(n ∈ 0..9) (0..9) { f(n) }", ""},
		{"Int, and not what fits", "fn f(S, x ∈ S) () where ∀ y ∈ S : y <= 9 { () }\nexport fn g(n ∈ 0..9) (Int) { f(n); n }", "f(Int)'s `where`"},
		{"a parameter's table", "fn first(S, t ∈ Array(S)) (S) where len(t) > 0 { t[0] }\nexport fn g(t ∈ Array(0..9)) (0..9) where len(t) > 0 { first(t) }", ""},
		{"a buffer lent on", put + "fn on(S, t ∈ Array(S) inout, x ∈ S) () where len(t) > 0 { put(t, x) }\nexport fn g(n ∈ 0..9) (r ∈ Int) ensure r == n { var t := array { 0 : _ ∈ 0..3 }; put(t, n); on(t, t[0]); t[0] }", ""},
		{"a buffer of less than its sort", put + "fn off(t ∈ Array(0..9) inout, x ∈ 0..9) () where len(t) > 0 { put(t, x + 5) }\nexport fn g(n ∈ 0..9) (Int) { var t := array { 0 : _ ∈ 0..3 }; off(t, n); t[0] }", "what it leaves in the buffer it is lent is in Array(0..9)"},
		{"a table of tables", "fn f(S, t ∈ Array(Array(S))) (Int) { len(t) }\nexport fn g(n ∈ 0..9) (Int) { f(array { array { n }, array { 1 } }) }", ""},
		{"a tuple", same + "export fn g(n ∈ 0..9) (Bool) { same((n, \"a\"), (2, \"a\")) }", ""},
		{"a record", same + "export fn g(n ∈ 0..9) (Bool) { same(record { a : n, b : \"x\" }, record { a : 1, b : \"\" }) }", ""},
		{"a variant's tags", "set Color = 'red ∪ 'green\n" + same + "export fn g() (Bool) { same('red, 'green) }", ""},
		{"a monoid, by its unit", most + "export fn g(n ∈ 0..9) (Int) { most(array { n, 3 }, record { unit : 0, op : fn(a, b) { a + b } }) }", ""},
		{"a monoid on Nat alone", most + "export fn g(n ∈ 0..9) (Int) { most(array { n, 3 }, up) }", "is at the whole sort, Int; a smaller set may be written first"},
		{"and there where it is written", most + "export fn g(n ∈ 0..9) (Int) { most(Nat, array { n, 3 }, up) }", ""},
		{"of two sorts", two, "S is left out of this call, and it is Int by a and String by b: no one set is both"},
		{"of nothing given", "fn none(S, n ∈ Nat) (Array(S)) { alloc(array { zero(S) : i ∈ 0..n }) }\nexport fn g(n ∈ 0..9) (Int) { len(none(n)) }", "nothing given says which it is: write it, none(S, …)"},
		{"of an empty choice", same + "export fn g(n ∈ 0..9) (Bool) { same('none, 'none) }", "nothing given says which it is"},
	})
	// what is given is known by what it was made of, through loops, choices and buffers
	const lists = `fn first(S, t ∈ Array(S)) (S) where len(t) > 0 { t[0] }
fn swap(S, t ∈ Array(S) inout, i ∈ Nat, j ∈ Nat) () where i < len(t) && j < len(t) { x = t[i]; t[i] := t[j]; t[j] := x }
fn rev(S, t ∈ Array(S) inout) () { n = len(t); loop i = 0 { i + i + 1 >= n -> (); else -> { swap(t, i, n - 1 - i); again(i + 1) } } }
fn same(S, a ∈ S, b ∈ S) (Bool) { a == b }
set Color = 'red ∪ 'green
`
	for _, c := range [][2]string{
		{"an entry of a table given", "export fn f(t ∈ Array(0..9)) (Bool) where len(t) > 1 { same(t[0], t[1]) }"},
		{"a choice of tables", "export fn f(k ∈ 0..9) (String) { t = if k > 3 { alloc(array { \"a\", \"b\" }) } else { alloc(array { \"c\", \"d\" }) }; first(t) }"},
		{"a buffer a loop goes round with", "export fn f(k ∈ 0..9) (Int) { var t := array { k * i : i ∈ 0..9 }; loop j = 0 { j >= 3 -> (); else -> { rev(t); again(j + 1) } }; rev(t); first(alloc(t)) }"},
		{"a buffer of zeros of texts", "export fn f(k ∈ 0..9) (String) { var t := array { \"\" : i ∈ 0..9 }; rev(t); t[k] }"},
		{"a table of records", "export fn f(k ∈ 0..9) (Int) { var t := array { record { p : i, q : \"s\" } : i ∈ 0..9 }; rev(t); r = first(alloc(t)); r.p }"},
		{"a table of pairs", "export fn f(k ∈ 0..9) (Int) { var t := array { (i, k) : i ∈ 0..9 }; r = first(t); (a, b) = r; b }"},
		{"a table of rows made by a rule", "export fn f(k ∈ 0..9) (Int) { t = alloc(array { array { i, k } : i ∈ 0..9 }); r = first(t); r[1] }"},
		{"a map's keys", mapsKeys},
		{"a part of a table", "export fn f(k ∈ 0..9) (Int) { u = array { k, 2, 3 }; first(u[1:3]) }"},
		{"a table of tags", "export fn f(k ∈ 0..9) (Int) { t = alloc(array { if i > k { 'red } else { 'green } : i ∈ 0..3 }); case first(t) { 'red -> 1; 'green -> 2 } }"},
		{"a choice of rules", choice},
		{"a choice of a rule of pairs and a literal of them", "export fn f(k ∈ 0..9) (Int) { t = if k > 3 { array { (i, \"a\") : i ∈ 0..k } } else { array { (k, \"b\"), (3, \"c\") } }; (a, b) = first(t); a }"},
	} {
		logicAsk(t, []logicCase{{c[0], lists + c[1], ""}})
	}
	logicAsk(t, []logicCase{
		{"a tag through a loop", "set Color = 'red ∪ 'green\nfn f(S, x ∈ S) (S) ensure 1 == 2 { x }\nexport fn g(k ∈ 0..9) (Int) { loop i = 0, c = 'red { i >= k -> { d = f(c); 1 }; else -> again(i + 1, 'green) } }", "f(Color): the body does not establish"},
		{"no integer, though it began as one", "fn f(S, x ∈ S) (S) { x }\nexport fn g(k ∈ 0..9) (Int) { loop i = 0, a = 0 { i >= k -> { b = f(a); if b == 2 { 1 } else { 0 } }; else -> again(i + 1, a + 0.5) } }", "a is N, but Int is required here"},
	})
	logicPlanted(t, &eval.PlantLeftOutFirstWins, "the first sort found", two, "String")
	logicPlanted(t, &eval.PlantLeftOutUnsaid, "a way out unsaid", most+"export fn g(n ∈ 0..9) (Int) { most(array { n, 3 }, up) }", "most(Int)'s `where` is false at a call")
	logicPlanted(t, &eval.PlantColumnOfNoSort, "a rule in an arm of no known sort", lists+choice, "nothing given says which it is")
	logicPlanted(t, &eval.PlantKeysOfNoSort, "a map's keys of no known sort", lists+mapsKeys, "nothing given says which it is")
}

// A FUNCTION OF THE LOGIC AND A THEOREM ARE OF EACH SET TOO, `sort.count(S, t, n, x)` and `sort.alike(S, a, b, n)`: one of each for every set, each asked where it is used.
func TestALawIsOfEachSet(t *testing.T) {
	planted.Beside(t)
	const (
		count = "fn count(S, t ∈ Array(S), n ∈ Nat, x ∈ S) (Int) { if n == 0 { 0 } else { count(S, t, n - 1, x) + (if t[n - 1] == x { 1 } else { 0 }) } }\n"
		alike = `fn alike(S, a ∈ Array(S), b ∈ Array(S), n ∈ Nat) () where n <= len(a) && n <= len(b) && (∀ k ∈ 0..n - 1 : a[k] == b[k]) ensure ∀ x ∈ S : count(S, a, n, x) == count(S, b, n, x) {
    if n > 0 { assert alike(S, a, b, n - 1) }
}
`
		of = "export fn f(a ∈ Array(T), b ∈ Array(T), x ∈ T) (Int) where len(a) == len(b) && (∀ k ∈ 0..len(a) - 1 : a[k] == b[k]) { assert alike(a, b, len(a)); assert count(a, len(a), x) == count(b, len(a), x); 0 }"
	)
	at := func(ty string) string { return count + alike + strings.ReplaceAll(of, "T", ty) }
	logicAsk(t, []logicCase{
		{"of integers", at("Int"), ""},
		{"of texts", at("String"), ""},
		{"with the set written", count + alike + "export fn f(a ∈ Array(0..9), x ∈ 0..9) (Int) { assert count(0..9, a, 0, x) == 0; 0 }", ""},
		{"a false one of texts", strings.Replace(at("String"), "x) == count(b, len(a), x)", "x) == count(b, len(a), x) + 1", 1), "assert"},
		{"a theorem that is false", count + strings.Replace(alike, "count(S, b, n, x) {", "count(S, b, n, x) + 1 {", 1) + strings.ReplaceAll(of, "T", "String"), "alike(String)"},
		{"a theorem of a table that is another", strings.Replace(at("Int"), " && (∀ k ∈ 0..len(a) - 1 : a[k] == b[k])", "", 1), "alike(Int)"},
		{"one that never falls", "fn c(S, t ∈ Array(S), n ∈ Nat, x ∈ S) (Int) { c(S, t, n, x) + 1 }\nexport fn f(t ∈ Array(Int)) (Int) { assert c(t, 1, 3) == 0; 0 }", "falls"},
	})
	if !planted.Due(t) {
		return
	}
	core.PlantLogicOfOneSet = true
	defer func() { core.PlantLogicOfOneSet = false }()
	if err := logicGen(t, at("Int")); err == nil {
		t.Error("a theorem of every set read as a definition that runs: proven all the same")
	}
}

// A BUFFER OF ZEROS HOLDS INTEGERS UNTIL A STORE SAYS OTHERWISE (eval/leftout.go): a claim of it with its set left out is asked before its loop's first store. One a store puts a half in is of no such set.
func TestABufferOfZerosHoldsIntegers(t *testing.T) {
	planted.Beside(t)
	const of = `use sort
export fn f(a ∈ Array(0..999)) (Int) {
    n = len(a)
    var b := array { 0 : _ ∈ 0..n - 1 }
    loop v = 0 invariant len(b) == n && (∀ x ∈ 0..999 : sort.count(b, 0, x) == 0) {
        v > 9 -> 0
        else -> { if n > 3 { b[2] := v }; again(v + 1) }
    }
}`
	const left = "set S is left out"
	logicAsk(t, []logicCase{
		{"before the first round and after", of, ""},
		{"a half put in", strings.Replace(of, "b[2] := v", "b[2] := 0.5", 1), left},
	})
	logicPlanted(t, &eval.PlantZerosOfNoSort, "no sort for zeros", of, left)
}

// A FUNCTION OF THE LOGIC IS ASKED ITS SORTS (eval/leftout.go, rightSorts): how often 1 is in a table of texts was a claim like another.
func TestAFunctionOfTheLogicIsAskedItsSorts(t *testing.T) {
	planted.Beside(t)
	const texts = `use sort
export fn f(a ∈ Array(0..999), s ∈ String) (Int) { b = alloc(array { s : _ ∈ 0..len(a) - 1 }); assert sort.count(Int, b, 0, 1) == 0; 0 }`
	const value = `fn many(t ∈ Array(Int), n ∈ Nat, x ∈ Int) (Int) { if n == 0 { 0 } else { many(t, n - 1, x) + (if t[n - 1] == x { 1 } else { 0 }) } }
export fn f(a ∈ Array(0..999), s ∈ String) (Int) { assert many(a, 0, s) == 0; 0 }`
	logicAsk(t, []logicCase{
		{"a table of texts", texts, "Array(String), but Array(Int) is required here"},
		{"a text", value, "s is String, but Int is required here"},
		{"an integer", strings.Replace(value, "0, s)", "0, 7)", 1), ""},
	})
	if !planted.Due(t) {
		return
	}
	eval.PlantLogicSortUnasked = true
	defer func() { eval.PlantLogicSortUnasked = false }()
	if err := logicGen(t, value); err != nil {
		t.Errorf("its sorts unasked: %v; want it taken, as before", err)
	}
}

// A TABLE LENT TO A DEFINITION IS A TABLE IN ITS OWN PROOF, so what it says by a theorem with its set left out is decided there and a false one named there, and not at each of its calls.
func TestALentTableIsATableInItsOwnProof(t *testing.T) {
	planted.Beside(t)
	const of = `use sort
fn keep(h ∈ Array(Nat) inout, i ∈ Nat, n ∈ Nat) () where i < n && n <= len(h) ensure ∀ x ∈ Int : sort.count(h', n, x) == sort.count(h, n, x) {
    was = alloc(array { h[k] : k ∈ 0..len(h) - 1 })
    assert sort.alike(was, h, n)
    h[i] := h[i]
    assert sort.alike(was, h, n)
    ()
}
export fn f(k ∈ 0..9) (Int) { var b := array { k, 2, 3 }; keep(b, 1, 3); keep(b, 0, 2); b[0] }`
	bad := strings.Replace(of, "h[i] := h[i]\n    assert sort.alike(was, h, n)", "h[i] := h[i] + 1", 1)
	const ensure, call = "keep, line 6: the body does not establish its `ensure`", "0 <= k" // k is f's, and only a proof at a call knows of it
	logicAsk(t, []logicCase{{"what is so", of, ""}})
	if err := logicGen(t, bad); err == nil || !strings.Contains(err.Error(), ensure) || strings.Contains(err.Error(), call) {
		t.Errorf("what is not: %v; want it refused in keep's own proof", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantLentTableIsItsElement = true
	defer func() { eval.PlantLentTableIsItsElement = false }()
	if err := logicGen(t, bad); err == nil || !strings.Contains(err.Error(), call) {
		t.Errorf("a lent table read as its element: %v; want it refused at a call", err)
	}
}

// A QUANTIFIER OVER Bool IS ITS TWO CASES (eval/logic.go, overFew): nothing was said of its variable, which was then any number, and three truth values all different were proven to be (wrong-answers, 2026-12-29).
func TestAQuantifierOverBoolIsItsTwoCases(t *testing.T) {
	planted.Beside(t)
	of := func(claim string) string {
		return "set Odd = set { x ∈ Bool : x }\nset Two = record { a ∈ Bool }\nexport fn f(n ∈ Nat) (Int) { assert " + claim + "; 0 }"
	}
	const three = "∃ x ∈ Bool : ∃ y ∈ Bool : ∃ w ∈ Bool : x != y && y != w && x != w"
	taken := "fn g(n ∈ Nat) (r ∈ Nat) where %s ensure r == 3 { n }\nexport fn f(n ∈ Nat) (Int) { g(n) }"
	logicAsk(t, []logicCase{
		{"three, all different", of(three), "is false"},
		{"of three, two alike", of("∀ x ∈ Bool : ∀ y ∈ Bool : ∀ w ∈ Bool : x == y || y == w || x == w"), ""},
		{"each has another", of("∀ x ∈ Bool : ∃ y ∈ Bool : x != y"), ""},
		{"one or its denial", of("∀ x ∈ Bool : x || !x"), ""},
		{"each is so", of("∀ x ∈ Bool : x"), "is false"},
		{"each that is so", of("∀ x ∈ Odd : x"), ""},
		{"two that are so", of("∃ x ∈ Odd : ∃ y ∈ Odd : x != y"), "is false"},
		{"what is so of two is no contradiction", strings.Replace(taken, "%s", "∀ x ∈ Bool : ∀ y ∈ Bool : ∀ w ∈ Bool : x == y || y == w || x == w", 1), "does not establish its `ensure`"},
	})
	logicPlanted(t, &eval.PlantBoolAnyNumber, "any number", of(three), "")
}

// A PROOF AT TEXTS IS OF NO NUMBER OF THEM (eval/family.go, saysHowMany): that some three elements are all different is so of texts and not of a row of one truth value.
func TestAProofAtTextsIsOfNoNumber(t *testing.T) {
	planted.Beside(t)
	const three = `set Two = record { a ∈ Bool }
fn f(S, z ∈ S, n ∈ Nat) (r ∈ Nat) ensure ∃ x ∈ S : ∃ y ∈ S : ∃ w ∈ S : x != y && y != w && x != w { n }
export fn g(n ∈ 0..9) (Int) { f(Two, record { a : true }, n) }`
	const sorts = `use sort
set Two = record { a ∈ Bool }
fn at(x ∈ Two) (0..1) { if x.a { 1 } else { 0 } }
export fn g(p ∈ Bool, q ∈ Bool) (Bool) { r = sort.by(array { record { a : p }, record { a : q } }, fn(x, y) { at(x) - at(y) }); r[0].a }`
	const few = "a quantifier over record { a ∈ Bool }, which has few elements"
	logicAsk(t, []logicCase{
		{"three of two", three, few},
		{"three of the texts", strings.NewReplacer("a ∈ Bool", "a ∈ String", "a : true", `a : "x"`).Replace(three), ""},
		{"a sort of two", sorts, ""},
	})
	logicPlanted(t, &eval.PlantFiniteSetFree, "a finite set proven at texts", three, "")
}

// A CLAIM FORGETS WHAT IT FORGOT (eval.go, scratch): the sort of a table by a rule is found by reading an entry of it, whose code is thrown away; the claim it was asked in had named the entry's index, a value of
// no function then, and the compiler stopped on windows.
func TestAClaimForgetsWhatItForgot(t *testing.T) {
	planted.Beside(t)
	src, err := os.ReadFile("../../examples/logic/linkrev.oro")
	if err != nil {
		t.Fatal(err)
	}
	list := strings.Replace(string(src), "export fn main", "export fn turned", 1)
	of := func() (err error) {
		defer func() {
			if x := recover(); x != nil {
				err = fmt.Errorf("stopped: %v", x)
			}
		}()
		_, err = genWin(t, list)
		return err
	}
	if err := of(); err != nil {
		t.Errorf("a list turned round: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantScratchOperandKept = true
	defer func() { eval.PlantScratchOperandKept = false }()
	if err := of(); err == nil || !strings.HasPrefix(err.Error(), "stopped:") {
		t.Errorf("the operand kept: %v; want the compiler stopped", err)
	}
}
