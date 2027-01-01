package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/presburger"
)

const (
	cmpSrc = "use order\n"
	// words as freq has them: each a slice of one text, by a table of pairs
	wordSrc = "fn fold(b) { if b >= 65 && b <= 90 { b + 32 } else { b } }\n" +
		"fn word(src, sp, w) { array { fold(src[sp[w][0] + k]) : k ∈ 0..sp[w][1] - sp[w][0] - 1 } }\n" +
		"fn wcmp(src, sp, u, v) { order.compare(word(src, sp, u), word(src, sp, v)) }\n"
	wordHead = "export fn f(src ∈ Array(0..255), sp ∈ Array((Int, Int))) (Int)\n" +
		"  where len(sp) == 100 && (∀ i ∈ 0..99 : 0 <= sp[i][0] && sp[i][0] <= sp[i][1] && sp[i][1] <= len(src)) "
	sortSrc = "use sort\n"
)

// A CLAIM MAY CALL WHAT LOOPS (ADR 0231; eval/element.go): the call is run at an element of each ∀'s set, in a region of the proof's own, and what the claim has of it
// is what the definition says. The order on tables' laws, of any tables, and of words, which are formulas over one text.
func TestAClaimMayCallWhatLoops(t *testing.T) {
	planted.Beside(t)
	two := func(claim string) string {
		return cmpSrc + "export fn f(a ∈ Array(0..255), b ∈ Array(0..255), c ∈ Array(0..255)) (Int) { assert " + claim + "; 1 }"
	}
	words := func(claim string) string { return cmpSrc + wordSrc + wordHead + "{ assert " + claim + "; 1 }" }
	const anti = "∀ u ∈ 0..99 : ∀ v ∈ 0..99 : wcmp(src, sp, u, v) == -wcmp(src, sp, v, u)"
	const trans = "∀ u ∈ 0..99 : ∀ v ∈ 0..99 : ∀ w ∈ 0..99 : wcmp(src, sp, u, v) <= 0 && wcmp(src, sp, v, w) <= 0 ⇒ wcmp(src, sp, u, w) <= 0"
	logicAsk(t, []logicCase{
		{"turned round", two("order.compare(a, b) == -order.compare(b, a)"), ""},
		{"the same", two("order.compare(a, b) == order.compare(b, a)"), "`assert`"},
		{"a chain", two("order.compare(a, b) <= 0 && order.compare(b, c) <= 0 ⇒ order.compare(a, c) <= 0"), ""},
		{"a chain too strict", two("order.compare(a, b) <= 0 && order.compare(b, c) <= 0 ⇒ order.compare(a, c) < 0"), "`assert`"},
		{"words turned round", words(anti), ""},
		{"words in a chain", words(trans), ""},
		{"words too strict", words(strings.TrimSuffix(trans, "<= 0") + "< 0"), "`assert`"},
		{"a word that is not", words(strings.Replace(anti, "0..99", "0..100", 1)), "does not follow"},
	})
	// the calls are the proof's: nothing of them is printed
	out, err := surfaceGen(t, "go", map[string]string{"p.oro": two("order.compare(a, b) == -order.compare(b, a)") + "\n"})
	if err != nil || strings.Contains(out, "for ") {
		t.Errorf("a claim's calls are in what is printed: %v\n%s", err, out)
	}
	law := cmpSrc + "fn g(t ∈ Array(0..99), c ∈ order.Preorder(0..99)) (r ∈ Int) where len(t) > 2\n  ensure c(t[0], t[1]) <= 0 && c(t[1], t[2]) <= 0 ⇒ c(t[0], t[2]) <= 0 { 1 }\n" +
		wordSrc + wordHead + "{ g(array { 5, 3, 7 }, fn(u, v) { wcmp(src, sp, u, v) }) }"
	logicAsk(t, []logicCase{{"the law", law, ""}, {"no law", strings.Replace(law, "wcmp(src, sp, u, v) }) }", "wcmp(src, sp, u, v) + 1 }) }", 1), "does not hold"}})
	logicPlanted(t, &eval.PlantClaimCallsUnrun, "with a claim's calls not run", law, "a loop in a formula")
	// what is proven of a claim does not hang on what was proven before it, nor on how its values are named
	after := words(anti + "; assert " + trans)
	logicAsk(t, []logicCase{{"one after another", after, ""}})
	// (the places a ∀ is instantiated at were cut short here, and this was refused; since instances are what reads ask for, 24 hold it:
	// TestAClaimOfThirtyReadsHasItsPlaces, ir, is the rule's witness, storechain-2026-12-21)
	// A CLAIM HAS NO EFFECT: a call that prints, or writes what it is lent, is not run for it, whether it loops or not
	say := "use io\nfn say(n ∈ 0..9) (r ∈ Int) ensure r == n { loop i = 0 invariant i <= n { i >= n -> i; else -> { io.print_int(i); again(i + 1) } } }\n" +
		"export fn main() { assert say(2) == 2; io.print_int(7) }"
	up := "use io\nfn up(n ∈ 0..99 inout) (r ∈ Int) ensure r == 3 { loop i = 0 invariant i <= 3 { i >= 3 -> i; else -> { n := i; again(i + 1) } } }\n" +
		"export fn main() { var n := 50; assert up(n) == 3; io.print_int(n) }"
	logicAsk(t, []logicCase{{"that prints", say, "is not decided"}, {"that writes", up, "is not decided"}})
	// heard by the states, before anything asks whether it ends: a claim's function leaves every place as it is (docs/spec/states.md)
	logicPlanted(t, &eval.PlantClaimEffectRun, "with a claim's calls run whatever they do", say, "ends with a place changed")
	// half of a conjunction proven is a comparator that is no order accepted
	logicPlanted(t, &eval.PlantClaimHalfProven, "with φ ∧ ψ proven by ψ", strings.Replace(law, "wcmp(src, sp, u, v) }) }", "wcmp(src, sp, u, v) + 1 }) }", 1), "")
}

// A SORT OWES AN ORDER OF ITS TABLE'S ELEMENTS, AND PROMISES THEM IN IT (ADR 0181, ADR 0231). Its body is proven once, of every order; a call proves the comparator it
// gives to be one, on the elements there are and no others.
func TestASortOwesAnOrderOfItsElements(t *testing.T) {
	planted.Beside(t)
	by := func(c, body string) string {
		return sortSrc + "export fn f(t ∈ Array(0..99)) (Int) where len(t) > 3 { r = sort.by(t, fn(u, v) { " + c + " }); " + body + " }"
	}
	words := func(n, c string) string {
		return sortSrc + cmpSrc + wordSrc + wordHead + "{ sort.by(array { k : k ∈ 0.." + n + " }, fn(u, v) { " + c + " })[0] }"
	}
	const w = "wcmp(src, sp, u, v)"
	logicAsk(t, []logicCase{
		{"in order", by("u - v", "assert r[0] <= r[3]; 1"), ""},
		{"strictly", by("u - v", "assert r[0] < r[3]; 1"), "`assert`"},
		{"downward", by("v - u", "assert r[0] >= r[3]; 1"), ""},
		{"downward read up", by("v - u", "assert r[0] <= r[3]; 1"), "`assert`"},
		{"its elements", by("u - v", "assert r[0] ∈ elems(t); 1"), ""},
		{"not another's", by("u - v", "assert 5 ∈ elems(t); 1"), "5 ∈ elems(t)"},
		{"by a digit", by("u % 10 - v % 10", "assert r[0] % 10 <= r[3] % 10; 1"), ""},
		{"no order", by("u - v + 1", "1"), "sort.by(Int) requires"},
		{"an order on them alone", by("if u > 99 { 7 } else { u - v }", "1"), ""},
		{"no order on them", by("if u > 98 { 7 } else { u - v }", "1"), "sort.by(Int) requires"},
		{"words", words("99", w), ""},
		{"a word out of order", words("99", "if u == 7 { 1 } else { "+w+" }"), "sort.by(Int) requires"},
		{"a word that is not", words("100", w), "does not follow"},
	})
	// THE FUNCTION A CALL GIVES IS THE CALL'S TO ANSWER FOR: applied off the elements it is refused, though what it reads there is in its table
	off := cmpSrc + "fn g(t ∈ Array(0..9), c ∈ order.Preorder(elems(t))) (r ∈ Int) ensure 0 <= len(t) { c(5000, 5000) }\n" +
		"export fn f(s ∈ Array(0..9), t ∈ Array(0..9)) (Int) where len(s) == 6000 { g(t, fn(u, v) { s[u] - s[v] }) }"
	logicAsk(t, []logicCase{{"off the elements", off, "takes elements of a table, and argument 1 of it here is not proven one"}})
	logicPlanted(t, &eval.PlantElemsDomainUnowed, "with its domain unowed", off, "")
	if planted.Due(t) {
		eval.PlantArgumentBelieved = true
		logicPlanted(t, &eval.PlantElemsDomainUnowed, "and believed with the body", off, "")
		eval.PlantArgumentBelieved = false
	}
}

// sortedWords is a sort of words by a comparator with a loop, whose order is proven once of every order: what each part of that proof is needed by.
func sortedWords() string {
	return sortSrc + cmpSrc + wordSrc + wordHead + "{ sort.by(array { k : k ∈ 0..99 }, fn(u, v) { wcmp(src, sp, u, v) })[0] }"
}

// sortNeeds is a part of the proof taken out: the program, correct, is refused without it. Each is a compile of the whole proof, a minute of it, and so a test
// of its own, which the check runs beside the others.
func sortNeeds(t *testing.T, p *bool, what string) {
	t.Helper()
	if !planted.Due(t) {
		return
	}
	*p = true
	defer func() { *p = false }()
	if err := logicGen(t, sortedWords()); err == nil {
		t.Errorf("%s: accepted, so the rule is needed by nothing here", what)
	}
}

func TestASortsBodyIsProvenOnce(t *testing.T) {
	sortNeeds(t, &eval.PlantBodyProvenEachCall, "with the body's claims owed at each call")
}
func TestASortsProofReadsItsElements(t *testing.T) {
	sortNeeds(t, &eval.PlantElementsUnstated, "with a table's own elements not said to be")
}

// each of the prover's three, without which the body is not proven of every order
func TestASortsProofIsLazy(t *testing.T) {
	sortNeeds(t, &ir.PlantNoLazy, "with every fact asked at once")
}

// (TestASortsProofHasItsPlaces, the places cut short: since instances are what reads ask for, the sort's proof needs fewer than 24, and
// TestAClaimOfThirtyReadsHasItsPlaces, ir, is the rule's witness, storechain-2026-12-21)
func TestASortsProofSearchesDeep(t *testing.T) {
	sortNeeds(t, &presburger.PlantLazyShallow, "with a search of few choices")
}

// A LAW IS NOT ITS OWN PROOF (ir/rank.go, laws): a body proven once, of every function it may be given, promised that the function is an order. Nothing says so but the promise, which licensed the rank it was proven by, and a call with one that is always 7 was accepted (laws-2026-12-14).
func TestALawIsNotItsOwnProof(t *testing.T) {
	planted.Beside(t)
	const le, ge = "(∀ x ∈ 0..9 : ∀ y ∈ 0..9 : c(x, y) <= 0 ⇒ c(y, x) >= 0)", "(∀ x ∈ 0..9 : ∀ y ∈ 0..9 : c(x, y) >= 0 ⇒ c(y, x) <= 0)"
	const trans = "(∀ x ∈ 0..9 : ∀ y ∈ 0..9 : ∀ z ∈ 0..9 : c(x, y) <= 0 && c(y, z) <= 0 ⇒ c(x, z) <= 0)"
	src := func(where, ensure, c string) string {
		return "fn g(c ∈ fn(u ∈ 0..9, v ∈ 0..9) (Int) pure, t ∈ Array(0..9), n ∈ 0..9) (r ∈ Int) where len(t) >= 2" + where + " ensure r == n && " + ensure + " {\n    loop i = 0 invariant i <= n { i >= n -> i; else -> again(i + 1) }\n}\n" +
			"export fn f(t ∈ Array(0..9), n ∈ 0..9) (Int) where len(t) >= 2 { g(fn(u, v) { " + c + " }, t, n) }"
	}
	const all, two = le + " && " + ge + " && " + trans, "(c(t[0], t[1]) <= 0 || c(t[1], t[0]) <= 0)"
	logicAsk(t, []logicCase{
		{"the laws, promised of any function", src("", all, "7"), "does not establish its `ensure`"},
		{"what follows from them, promised before them", src("", two+" && "+all, "7"), "does not establish its `ensure`"},
		{"what follows, of a function that has them", src(" && "+all, two, "u - v"), ""},
		{"and given one that has not", src(" && "+all, two, "7"), "g requires"},
	})
	logicPlanted(t, &ir.PlantLawsAnywhere, "with a law known wherever it is stated", src("", all, "7"), "")
}

// A CALL HAS A SORT'S PROMISE and not the steps of its proof, which are what a body proven whole keeps to itself.
func TestACallHasASortsPromise(t *testing.T) {
	src := sortSrc + "export fn f(t ∈ Array(0..99)) (Int) where len(t) > 3 { r = sort.by(t, fn(u, v) { u - v }); assert r[0] <= r[3]; 1 }"
	count := func() (n int) {
		ir.ProveHook = func(_ *emit.Target, f *ir.Func) {
			if strings.HasPrefix(f.Name, "claim-") {
				return
			}
			f.Walk(func(r *ir.Region) {
				for i := range r.Stmts {
					if s := &r.Stmts[i]; s.Op == ir.ORequire && s.Claim != nil && s.Claim.P != nil && ir.Quantified(s.Claim.P) {
						n++
					}
				}
			})
		}
		defer func() { ir.ProveHook = nil }()
		if err := logicGen(t, src); err != nil {
			t.Error(err)
		}
		return n
	}
	few := count()
	if planted.Due(t) {
		eval.PlantBelievedWhole = true
		all := count()
		eval.PlantBelievedWhole = false
		if few == 0 || all <= few {
			t.Errorf("%d claims of every element at the call, and %d with the proof's steps stated there again: want fewer, and some", few, all)
		}
		// and the promise is a fact of pairs, which the invariants' search is not asked (a claim is)
		ir.PlantPairsSearched = true
		defer func() { ir.PlantPairsSearched = false }()
		if err := logicGen(t, src); err != nil {
			t.Errorf("with pairs searched the program is slower and no less right: %v", err)
		}
	}
}

// A SORT IS OF A LITERAL TABLE too: the part of its promise the logic has no name for there, whose elements they are, is no reason to lose the rest.
func TestASortIsOfALiteralTable(t *testing.T) {
	src := sortSrc + "export fn main() (Int) { r = sort.by(array { 503, 87, 512, 61 }, fn(u, v) { u - v }); assert ∀ p ∈ 0..len(r) - 1 : ∀ q ∈ 0..len(r) - 1 : p <= q ⇒ r[p] <= r[q]; 1 }"
	logicAsk(t, []logicCase{{"a literal", src, ""}})
	// of a definition that says no count of its table: where one does, as the sort (ADR 0233), the literal is a table with a name, and the whole promise has a formula
	pick := `use order
fn pick(t ∈ Array(Int), c ∈ order.Preorder(elems(t))) (r ∈ Array(Int)) where len(t) > 0 ensure r[0] ∈ elems(t) && len(r) == len(t) && c(r[0], t[0]) <= 0 {
    var b := array { t[k] : k ∈ 0..len(t) - 1 }
    loop i = 1 invariant 1 <= i && b[0] ∈ elems(t) && c(b[0], t[0]) <= 0 { i >= len(b) -> (); else -> { b[i] := t[i]; again(i + 1) } }
    b
}
export fn main() (Int) { r = pick(array { 503, 87, 512, 61 }, fn(u, v) { u - v }); assert r[0] <= 503; 1 }
`
	logicAsk(t, []logicCase{{"a literal, its elements unnamed", pick, ""}})
	if planted.Due(t) { // asked at each exit the claim needs no promise
		ir.PlantExitsUnasked = true
		eval.PlantLiteralElemsLost = true // its elements have a formula since litspec-2026-12-19, and the part that has none is made one here: the rest is kept
		logicAsk(t, []logicCase{{"a literal, its elements of no formula", pick, ""}})
		logicPlanted(t, &eval.PlantPromiseWhole, "with a promise given whole or not at all", pick, "does not follow")
		eval.PlantLiteralElemsLost = false
		ir.PlantExitsUnasked = false
	}
	// AN ELEMENT OF A LITERAL IS ONE OF ITS VALUES, one variable and n conditions on it: read by its index it is a choice of n, and an order's law of three n³
	of := func(bad string) string {
		return sortSrc + "export fn main() (Int) { sort.by(array { 3, 9, 27, 81, 243, 729, 187, 561, 683, 49 }, fn(x, y) { if x == " + bad + " { 1 } else { x % 10 - y % 10 } })[0] }"
	}
	logicAsk(t, []logicCase{{"out of order at a value there", of("27"), "sort.by(Int) requires"}, {"out of order at one that is not", of("28"), ""}})
	choices := func() (n int) {
		ir.ProveHook = func(_ *emit.Target, f *ir.Func) {
			if !strings.HasPrefix(f.Name, "claim-") {
				n += strings.Count(ir.Print(&ir.Program{Target: "go", Stage: ir.StageA, Funcs: []*ir.Func{f}}), "(ite ")
			}
		}
		defer func() { ir.ProveHook = nil }()
		// asked by a definition that says nothing else of its table: a count of t is of a table, so the sort's t is read by its index (ADR 0233), where the law is one ∀ of reads
		logicGen(t, "use order\nfn first(t ∈ Array(Int), c ∈ order.Preorder(elems(t))) (Int) where len(t) > 0 { if c(t[0], t[0]) == 0 { t[0] } else { 1 } }\n"+
			"export fn main() (Int) { first(array { 3, 9, 27, 81, 243, 729, 187, 561, 683, 49 }, fn(x, y) { x % 10 - y % 10 }) }")
		return n
	}
	eval.PlantLawUncounted = true // a closed law is its cases since ADR 0298, and asks nothing of the prover: its terms are looked at here
	defer func() { eval.PlantLawUncounted = false }()
	few := choices()
	eval.PlantLiteralByIndex = true
	defer func() { eval.PlantLiteralByIndex = false }()
	if all := choices(); all < few+20 {
		t.Errorf("the claims of a literal of ten have %d choices, and %d where it is read by its index: want many more", few, all)
	}
}

// AN ARROW'S SETS ARE SETS (ADR 0073): `fn(u ∈ Digitz) (Int)` took anything, its domain owed nowhere.
func TestAnArrowsSetsAreSets(t *testing.T) {
	planted.Beside(t)
	src := func(s string) string {
		return "fn g(t ∈ Array(0..9), c ∈ fn(u ∈ " + s + ") (Int) pure) (Int) { c(200) }\nexport fn f(t ∈ Array(0..9)) (Int) { g(t, fn(x) { x }) }"
	}
	logicAsk(t, []logicCase{
		{"a set that is none", src("Digitz"), "names Digitz, which is no set"},
		{"of a table that is none", src("elems(s)"), "which is no set"},
		{"a range", src("0..9"), "a call passes 200"},
	})
	logicPlanted(t, &emit.PlantArrowSetUnasked, "with an arrow's sets not asked", src("Digitz"), "")
	logicAsk(t, []logicCase{{"in a computation", "export fn f(t ∈ Array(0..9)) (Int) { x = elems(t); 1 }", "in a computation a set has no representation"}})
}

// A FACT OF EVERY ROW IS OF A ROW (ir/content.go, matching): a table of pairs is read at 2·x and 2·x + 1, and a fact about every x is one about the x a read solves for.
func TestAFactOfEveryRowIsOfARow(t *testing.T) {
	planted.Beside(t)
	src := func(c string) string {
		return "export fn f(sp ∈ Array((Int, Int)), u ∈ 0..99) (Int) where len(sp) == 100 && (∀ i ∈ 0..99 : sp[i][0] <= sp[i][1]) { assert " + c + "; 1 }"
	}
	logicAsk(t, []logicCase{{"a row", src("sp[u][0] <= sp[u][1]"), ""}, {"too strict", src("sp[u][0] < sp[u][1]"), "`assert`"}, {"across rows", src("sp[0][0] <= sp[u][1]"), "`assert`"}})
	logicPlanted(t, &ir.PlantStrideUninstantiated, "with an index that is a multiple matched by nothing", src("sp[u][0] <= sp[u][1]"), "`assert`")
}

// A VAR BEGINS AS ITS RULE: `var a := array { t[k] : … }` gives a[i] == t[i], the loop that fills it being the compiler's own.
func TestAVarBeginsAsItsRule(t *testing.T) {
	planted.Beside(t)
	src := func(e, c string) string {
		return "export fn f(t ∈ Array(0..9)) (Int) { var a := array { " + e + " : k ∈ 0..len(t) - 1 }; assert ∀ i ∈ 0..len(t) - 1 : " + c + "; 1 }"
	}
	logicAsk(t, []logicCase{
		{"a copy", src("t[k]", "a[i] == t[i]"), ""},
		{"a term", src("2 * t[k] + 1", "a[i] == 2 * t[i] + 1"), ""},
		{"another", src("t[k]", "a[i] == t[i] + 1"), "`assert`"},
		{"not once written", "export fn f(t ∈ Array(0..9)) (Int) where len(t) > 0 { var a := array { t[k] : k ∈ 0..len(t) - 1 }; a[0] := 77; assert ∀ i ∈ 0..len(t) - 1 : a[i] == t[i]; 1 }", "`assert`"},
	})
	logicPlanted(t, &eval.PlantFillUnstated, "with what the loop leaves unsaid", src("t[k]", "a[i] == t[i]"), "`assert`")
}

// A LOOP'S INVARIANT IS PROVEN ONCE, where its definition is, and a call does not owe it again.
func TestALoopsInvariantIsProvenOnce(t *testing.T) {
	src := "fn up(n ∈ 0..1000) (r ∈ Int) ensure r == n { loop i = 0 invariant i <= n { i >= n -> i; else -> again(i + 1) } }\n" +
		"export fn f(a ∈ 0..9, b ∈ 0..99) (Int) { up(a) + up(b) }"
	owed := func() (n int) {
		ir.ProveHook = func(_ *emit.Target, f *ir.Func) {
			if strings.HasPrefix(f.Name, "claim-") {
				return
			}
			f.Walk(func(r *ir.Region) {
				for i := range r.Stmts {
					if s := &r.Stmts[i]; s.Op == ir.ORequire && s.Claim != nil && !s.Claim.Assumed && s.Claim.Of == core.LoopInvariantDef {
						n++
					}
				}
			})
		}
		defer func() { ir.ProveHook = nil }()
		if err := logicGen(t, src); err != nil {
			t.Error(err)
		}
		return n
	}
	if n := owed(); n != 0 {
		t.Errorf("%d of the loop's invariants are owed at the calls, want none", n)
	}
	// a definition called twice is proven once too, its invariants with it (eval/shared.go), and at the hull of its calls (ir/copies.go), so those are
	// off beside it
	eval.PlantInvariantEachCall, eval.PlantProvenEachCopy, ir.PlantHullUnasked = true, true, true
	defer func() {
		eval.PlantInvariantEachCall, eval.PlantProvenEachCopy, ir.PlantHullUnasked = false, false, false
	}()
	if n := owed(); n == 0 {
		t.Error("with the rule off the calls owe nothing either: the witness cannot fail")
	}
}

// A STORED THEOREM IS ITS TEXT'S (ir/theorem.go): an edit proves again, and keyed by its name alone a definition is proven by what it was.
func TestAStoredTheoremIsItsTexts(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	src := func(ensure string) string {
		return "fn up(n ∈ 0..1000) (r ∈ Int) ensure " + ensure + " { loop i = 0 invariant i <= n { i >= n -> i; else -> again(i + 1) } }\nexport fn f(a ∈ 0..9) (Int) { up(a) }"
	}
	ask := func() (first, again, edited error) {
		first = logicGen(t, src("r == n"))
		h := ir.CacheStats.Hits.Get()
		again = logicGen(t, src("r == n"))
		if ir.CacheStats.Hits.Get() == h && again == nil {
			t.Error("the second compile proved it again")
		}
		return first, again, logicGen(t, src("r == n + 1"))
	}
	if a, b, c := ask(); a != nil || b != nil || c == nil || !strings.Contains(c.Error(), "does not establish") {
		t.Errorf("as it is, again and edited: %v, %v, %v", a, b, c)
	}
	ir.PlantTheoremKeyedByName = true
	defer func() { ir.PlantTheoremKeyedByName = false }()
	if _, _, c := ask(); c != nil {
		t.Errorf("keyed by its name, the edited definition should be taken for proven: %v", c)
	}
}

// A SORT IS TWO BUFFERS: the tables its proof keeps are erased before a table has storage, whose release would read them.
func TestASortIsTwoBuffers(t *testing.T) {
	src := sortSrc + "export fn f(t ∈ Array(0..99)) (Int) where len(t) > 0 && len(t) <= 8 { sort.by(t, fn(u, v) { u - v })[0] }\n"
	tables := func() int {
		out, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return makingsIn(out)
	}
	two := tables()
	ir.PlantGhostsAfterStorage, ir.PlantCounterGhostKept = true, true // the counters' erasure takes them sooner still
	defer func() { ir.PlantGhostsAfterStorage, ir.PlantCounterGhostKept = false, false }()
	if all := tables(); all <= two {
		t.Errorf("with the proof's tables looked for once they have storage there are %d allocations, and %d without: want more", all, two)
	}
}

// EVERY CONSTANT IS TRIED (ir/content.go, matching; consttables-research): a table of constants is read at each of its indices, so one that holds a 0 in its midst is
// seen to. TinyRetroPad's path, which the rule was made for, has its 0 last, and an ∃ is tried at its ends since (TestAnExistentialIsTriedAtItsEnds).
func TestEveryConstantIsTried(t *testing.T) {
	planted.Beside(t)
	const g = "fn g(p ∈ Array(0..255)) (Int) where (∃ i ∈ 0..len(p) - 1 : p[i] == 0) { 1 }\n"
	for _, c := range []logicCase{
		{"in its midst", g + "export fn main() (Int) { x = alloc(array { 65, 66, 0, 67 }); g(x) }", ""},
		{"in one of two", g + "export fn f(c ∈ 0..1) (Int) { x = if c == 1 { array { 65, 66, 0, 67 } } else { array { 70, 0, 66 } }; g(x) }", ""},
		{"in neither", g + "export fn f(c ∈ 0..1) (Int) { x = if c == 1 { array { 65, 66, 0, 67 } } else { array { 70, 1, 66 } }; g(x) }", "does not follow"},
	} {
		logicAsk(t, []logicCase{c})
		if c.want == "" {
			logicPlanted(t, &ir.PlantConstantIndicesUnread, c.what+", its indices not tried", c.src, "does not follow")
		}
	}
}

// A CLAIM KNOWN IS KNOWN: what a value's set says of it in so many words it says again at the next call, without being taken apart and put together.
func TestAClaimKnownIsKnown(t *testing.T) {
	planted.Beside(t)
	const of = "fn at(n ∈ 0..8, k ∈ 0..8) (0..80) { if n < 5 { 9 * n + k } else { 9 * k + n } }\n" +
		"set Full = set { b ∈ Array(0..9) : len(b) == 81 && (∀ n ∈ 0..8 : ∀ d ∈ 1..9 : ∃ k ∈ 0..8 : b[at(n, k)] == d) }\n"
	same := of + "fn g(b ∈ Full) (Int) { 1 }\nexport fn f(b ∈ Array(0..9)) (Int) where b ∈ Full { g(b) }"
	same = strings.Replace(same, "where b ∈ Full", "where len(b) == 81 && (∀ m ∈ 0..8 : ∀ e ∈ 1..9 : ∃ i ∈ 0..8 : b[at(m, i)] == e)", 1)
	logicAsk(t, []logicCase{
		{"word for word", same, ""},
		{"of another digit", strings.Replace(same, "∀ e ∈ 1..9", "∀ e ∈ 1..8", 1), "does not follow"},
	})
	logicPlanted(t, &ir.PlantClaimUnnamed, "with no claim named", same, "does not follow")
	// and said from the other side: a set's ends are 0 <= x where it is written and x >= 0 where it is given
	turned := strings.Replace(same, "b[at(m, i)] == e", "(b[at(m, i)] >= e && e >= b[at(m, i)])", 1)
	turned = strings.Replace(turned, "b[at(n, k)] == d", "(d <= b[at(n, k)] && b[at(n, k)] <= d)", 1)
	logicAsk(t, []logicCase{{"from the other side", turned, ""}})
	logicPlanted(t, &ir.PlantWordedAsWritten, "each side a sentence of its own", turned, "does not follow")
}

// A CLAIM CALLS WHAT ENDS (ADR 0231; ir/prove.go): what a function says of its result is proven of every end it has, so of one with none it is anything. Where a program runs the call
// it is harmless, nothing after it being reached; a claim's is not run, and would believe it.
func TestAClaimCallsWhatEnds(t *testing.T) {
	planted.Beside(t)
	// i is even in every round, so the loop has no end and nothing the compiler sees says so; its promise is proven of none
	const bad = "fn bad(n ∈ Int) (r ∈ Int) ensure r <= 100 && n < r - 1000 {\n" +
		"    loop i = 0, h = 0 invariant i == 2 * h && 0 <= h && h <= 50 { i % 2 == 1 -> i; h >= 50 -> again(0, 0); else -> again(i + 2, h + 1) }\n}\n"
	const stops = "fn small(n ∈ Int) (r ∈ Int) ensure r == 1 { if n > 5 { abandon(\"no\") } else { loop i = 0 invariant i <= 1 { i >= 1 -> i; else -> again(i + 1) } } }\n"
	claim := bad + "export fn f(n ∈ 0..9) (Int) { assert bad(n) <= 100 && n < 0; 1 }"
	logicAsk(t, []logicCase{
		{"one with no end", claim, "a loop that is not proven to end"},
		{"its run", bad + "export fn f(t ∈ Array(0..9), n ∈ 0..9) (Int) { z = bad(n); t[n] }", ""}, // nothing is reached after it
		{"one that stops the program", stops + "export fn f(n ∈ 0..9) (Int) { assert small(n) == 1 && n <= 5; 1 }", "is not decided"},
		{"a comparison with no end", sortSrc + bad + "export fn f(t ∈ Array(0..9)) (Int) where len(t) == 1 { sort.by(t, fn(u, v) { z = bad(u); u - v + 1 + z - z })[0] }", "a loop that is not proven to end"},
	})
	logicPlanted(t, &ir.PlantEndlessInClaim, "with the promise of one with no end believed", claim, "")
	// and one whose end the intervals do not see and the prover does may be called (ends-2027-01-01)
	const euclid = "fn common(a ∈ Nat, b ∈ Nat) (r ∈ Nat) { loop x = a, y = b invariant 0 <= x && 0 <= y { x <= 0 -> y; else -> { assert y / x * x <= y; again(y - y / x * x, x) } } }\n" +
		"export fn f(n ∈ 0..9) (Int) { assert common(n, 6) >= 0; 1 }"
	logicAsk(t, []logicCase{{"one that ends by a remainder", euclid, ""}})
	logicPlanted(t, &ir.PlantEndsUnasked, "with the prover asked of no end", euclid, "a loop that is not proven to end")
}

// AN INDUCTION OVER AN ORDER (the containers' sixth finding): each step's comparison with the hypothesis gives the next by the order's own transitivity, c(0, n − 1) <= 0 and c(n − 1, n) <= 0. The hypothesis shares no value with the goal, and was not asked of; with a premise it does not need, `0 <= n ⇒`, it was.
func TestAnInductionOverAnOrder(t *testing.T) {
	planted.Beside(t)
	of := func(ensure, premise string) string {
		return "use order\nfn up(n ∈ Nat, c ∈ order.Preorder(Int)) () where ∀ k ∈ Nat : " + premise + " ensure " + ensure + " { if n > 0 { up(n - 1, c) } }\nexport fn f(n ∈ 5..6) (Int) { n }\n"
	}
	const steps, all = "c(k, k + 1) <= 0", "c(0, n) <= 0"
	logicAsk(t, []logicCase{
		{"as it is said", of(all, steps), ""},
		{"with a premise it does not need", of("0 <= n ⇒ "+all, steps), ""},
		{"the other way round", of("c(n, 0) >= 0", steps), ""},
		{"of steps that do not follow each other", of(all, "c(k, k + 2) <= 0"), "does not establish its `ensure`, " + all},
		{"strictly, which 0 steps are not", of("c(0, n) < 0", "c(k, k + 1) < 0"), "does not establish its `ensure`, c(0, n) < 0"},
	})
	logicPlanted(t, &ir.PlantComparisonByValue, "a comparison touched by its value alone", of(all, steps), "does not establish its `ensure`")
}
