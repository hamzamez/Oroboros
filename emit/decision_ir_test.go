package emit_test

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// WHAT THE COMPILER PROVES OF A SHAPE, pinned on the IR's decision (decideOn,
// ir.Decide). These tests were written against the term interval analysis and
// moved here when it was deleted (irstep4j): each claim is about a shape the
// language promises to prove or to refuse, not about the analysis that once
// answered it.

// GAP 1 — a read from a table whose elements are RANGED carries that range.
//
// ⟦t[i]⟧ ∈ [lo,hi] because the range over-approximates every stored value and 0
// is in it by `build`'s zero-fill, so a read returns a stored value or the zero
// fill. The source used here is a DECLARATION, which is a premise rather than
// an inference — the analysis never feeds itself.
func TestReadCarriesTheElementRange(t *testing.T) {
	t.Parallel()
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	body := " {\n    loop i = 0, acc = 0 {\n        go.`>=`(i, len(a)) -> acc\n        else -> again(go.`+`(i, 1), go.`+`(acc, go.`*`(a[i], a[i])))\n    }\n}"
	for _, c := range []struct {
		name, elem string
		want       int
	}{
		{"declared 0..255", "Array(0..255)", 3},
		{"undeclared", "Array(Int)", 1},
	} {
		src := "use go\nexport fn f(a ∈ " + c.elem + ") (Int) where go.`<`(len(a), 1024)" + body
		rep := decideSrc(t, tg, src, "") // staged by the evaluator (staged_ir_test.go)
		if rep.Proven != c.want {
			t.Errorf("%s: %d of %d operations proven, want %d — a squared byte is "+
				"at most 65025 and the analysis should say so", c.name, rep.Proven, rep.Ops, c.want)
		}
	}
}

// The whole point, end to end: a running maximum over a guarded variable is
// bounded, where before it widened to infinity.
func TestRunningMaximumIsBounded(t *testing.T) {
	t.Parallel()
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	src := "use go\nfn run(n) {\n    loop i = 0, sp = 0, mx = 0 {\n        go.`>=`(sp, 32) -> mx\n        go.`>=`(i, 100) -> mx\n        else ->\n            again(go.`+`(i, 1), if go.`>`(go.`+`(sp, 1), 4) { 0 } else { go.`+`(sp, 1) },\n                if go.`>`(go.`+`(sp, 1), mx) { go.`+`(sp, 1) } else { mx })\n    }\n}"
	rep := decideSrc(t, tg, src, "run")
	if rep.Ops != rep.Proven {
		t.Errorf("a running maximum over a guarded variable must be bounded: "+
			"%d of %d operations proven", rep.Proven, rep.Ops)
	}
}

// The premise half, with a control. A range must be BELIEVED, and the only way
// to know a test of that proves anything is to run the same program without it:
// `(go.* n n)` is 0 of 1 operations bounded with nothing declared and 1 of 1
// with the range, so the passing case and the failing case genuinely differ.
func TestScalarRangeIsAPremise(t *testing.T) {
	t.Parallel()
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what   string
		decl   string
		proven int
	}{
		{"nothing declared", "Int", 0},
		{"a declared range", "0..1000", 1},
	} {
		rep := decideSrc(t, tg, "use go\nfn sq(n ∈ "+c.decl+") (Int) { go.`*`(n, n) }\n", "sq")
		if rep.Ops != 1 {
			t.Fatalf("%s: %d operations counted, want 1", c.what, rep.Ops)
		}
		if rep.Proven != c.proven {
			t.Errorf("%s: %d of %d bounded, want %d of 1",
				c.what, rep.Proven, rep.Ops, c.proven)
		}
	}
}

// THE THEOREM, STATED AS A TEST: a range and the `where` it means are the same
// declaration. `(n (int LO HI))` and `(n int) (where (and (<= LO n) (<= n HI)))`
// have the same denotation — γ(int LO HI) = {k | LO ≤ k ≤ HI} is exactly the
// satisfying set of that conjunct — so every analysis must reach the same
// answer, not merely a good enough one.
//
// Checked on a program where the declaration does work in three separate
// places: the multiply is bounded only if the range is believed, the loop
// terminates only if its bound is finite, and the buffer's element range comes
// out of the stores.
func TestScalarRangeAndWhereAgree(t *testing.T) {
	t.Parallel()
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	body := " { loop i = 0, s = 0 { go.`>=`(i, n) -> s; else -> again(go.`+`(i, 1), go.`+`(s, go.`*`(i, 3))) } }\n"
	src := func(header string) string { return "use go\nfn sq" + header + body }

	a := decideSrc(t, tg, src("(n ∈ 0..1000) (Int)"), "sq")
	b := decideSrc(t, tg, src("(n ∈ Int) (Int) where 0 <= n && n <= 1000"), "sq")

	if a.Ops == 0 || a.Loops == 0 {
		t.Fatal("nothing was counted, so this test proves nothing")
	}
	if a.Proven != b.Proven || a.Ops != b.Ops {
		t.Errorf("range says %d of %d bounded, `where` says %d of %d — a range "+
			"and the `where` it means must be the same declaration",
			a.Proven, a.Ops, b.Proven, b.Ops)
	}
	if a.Terminates != b.Terminates {
		t.Errorf("range proves %d of %d loops, `where` proves %d of %d",
			a.Terminates, a.Loops, b.Terminates, b.Loops)
	}
	// The control: without either, the same program must do WORSE. A test whose
	// two sides agree because neither learned anything proves nothing.
	c := decideSrc(t, tg, src("(n ∈ Int) (Int)"), "sq")
	if c.Proven == a.Proven && c.Terminates == a.Terminates {
		t.Errorf("the undeclared program is as provable as the declared one "+
			"(%d of %d, %d of %d loops), so this test is vacuous",
			c.Proven, c.Ops, c.Terminates, c.Loops)
	}
}

// AND A DECLARED RESULT RANGE IS READ BY THE INTERVAL LAYER.
//
// The other half of the same problem, and it was measured on two independent
// ecosystems before it was built: `emit/interval.go` returned ⊤ for an
// application of any primitive it did not structurally recognise, so ADR 0019's
// bounded-by-default refused arithmetic on EVERY host result in EVERY ecosystem
// and `-checked` was the only way through (gostdlib §4b, win32 §5).
//
// A primitive has no body, so a declaration is the only source there can be —
// the same reason `ensures` belongs on a `prim` and is redundant on an internal
// definition.
func TestADeclaredResultRangeIsRead(t *testing.T) {
	t.Parallel()
	tg, err := emit.LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	// Two primitives, identical but for the declared result.
	// named in a module the program uses, `go`, as J reads a qualified name
	wide := emit.Prim{Name: "go.hwide", Args: []string{"int"}, Result: "int", Kind: "expr", Form: "h(%s)"}
	narrow := emit.Prim{Name: "go.hnarrow", Args: []string{"int"}, Result: "int 0 64", Kind: "expr", Form: "h(%s)"}
	tg.SetPrim(wide.Name, wide)
	tg.SetPrim(narrow.Name, narrow)
	tg.Names = append(tg.Names, wide.Name, narrow.Name)

	for _, c := range []struct {
		name  string
		bound bool
	}{{"go.hwide", false}, {"go.hnarrow", true}} {
		rep := decideSrc(t, tg, "use go\nfn sq(n ∈ Int) { go.`+`("+c.name+"(n), 1) }\n", "sq")
		got := rep.Proven == rep.Ops && rep.Ops > 0
		if got != c.bound {
			t.Errorf("%s: %d of %d operations bounded; want bounded=%v.\n"+
				"  A declared result range is the only fact a primitive can offer,\n"+
				"  and without it every host call in every ecosystem is unprovable.",
				c.name, rep.Proven, rep.Ops, c.bound)
		}
	}
}

// THE INTERVAL ANALYSIS SEES THE BACK EDGE. `x` is incremented only inside
// Add64's continuation. Missing that edge, the fixpoint kept x at 0: the product
// was "proven" and a loop that diverges for a negative n was reported to
// terminate — both emitted, before collectAgain walked the continuation.
func TestABackEdgeInAHostContinuationIsSeen(t *testing.T) {
	t.Parallel()
	const hidden = `use go/math/bits as b
export fn f(n ∈ Int) (Int) {
    r = loop x = 0 { x == n -> x; else -> { (s, c) = b.Add64(5, 6, 0); again(x + 1) } }
    r * 3037000500
}`
	rep := decideSrc(t, goNative(t), hidden, "")
	if rep.Proven == rep.Ops {
		t.Errorf("x grows without bound, so nothing about it is proven: %d of %d proven", rep.Proven, rep.Ops)
	}
	if rep.Terminates != 0 {
		t.Errorf("the loop diverges for a negative n and must not be proven to terminate")
	}
	// The same loop with the `again` bare, which every walker always saw, is the
	// answer the continuation must give.
	bareSrc := strings.Replace(hidden, "{ (s, c) = b.Add64(5, 6, 0); again(x + 1) }", "again(x + 1)", 1)
	if bareSrc == hidden {
		t.Fatal("the bare control is the same source")
	}
	bare := decideSrc(t, goNative(t), bareSrc, "")
	if bare.Proven != rep.Proven || bare.Ops != rep.Ops || bare.Terminates != rep.Terminates {
		t.Errorf("under a continuation %d/%d ops, %d terminating; bare %d/%d, %d",
			rep.Proven, rep.Ops, rep.Terminates, bare.Proven, bare.Ops, bare.Terminates)
	}
}

// A LOOP VARIABLE THAT SHADOWS A PARAMETER gives the parameter back when its
// scope ends. `(loop ((h h)) …)` keeps the spelling — a parameter is not among
// the names the pass has bound — and the loop's exit DELETED h from the
// environment, taking the parameter's premise with it (u128-2026-09-23). Two
// witnesses: after the loop the parameter still bounds `(* h h)`; and a U
// parameter walked down by a loop of the same name keeps its representation,
// where the next sweep had read it as ⊤ and left `(= h 0)` to be refused by type.
func TestAShadowingLoopGivesTheParameterBack(t *testing.T) {
	tg := goNative(t)
	src := `export fn f(h ∈ 0..100) (Int) { loop h = h { h == 0 -> 1; else -> again(h / 10) } + h * h }`
	if rep := decideSrc(t, tg, src, ""); rep.Proven != rep.Ops {
		t.Errorf("h ∈ [0, 100] after a loop that shadowed it: %d of %d proven, unproven %v",
			rep.Proven, rep.Ops, rep.Unproven)
	}
	// Compiled whole, where it was met: the claim is checked on the definition after the representation is chosen
	if _, err := compileOn(t, "go", `export fn f(h ∈ 0..2^64-1) (Int) { loop h = h { h == 0 -> 1; else -> again(h / 10) } }`); err != nil {
		t.Errorf("a U parameter shadowed by its loop must stay in U: %v", err)
	}
}

// THE COMPONENT LAW, WITNESSED SOUND (ADR 0031 §3). The two components of one
// tuple have different ranges, and each name must get its OWN: `a` ≤ 11, so
// a·10¹⁵ is inside int64; `b` ≤ 1.1·10¹³, so b·10⁶ is not. Exactly that one
// operation is unproven (the `%` keeps it out of the sum). Binding every name to
// the first component's facts proves the overflow; binding none loses a·10¹⁵.
//
// The back edge is a `let` whose body jumps, which is what a clause chain looks
// like after reduction, and the join over the exits must see that it yields no
// value (prodfacts.go, noValue) or it loses the exit it does have.
func TestEachComponentHasItsOwnFacts(t *testing.T) {
	t.Parallel()
	src := `export fn f(n ∈ 0..10) (Int) {
    (a, b) = loop i = 0, s = 0 {
        i >= n -> (i, i * 1000000000000)
        else -> { j = if i < 5 { i + 1 } else { i + 2 }; again(j, j) }
    }
    a * 1000000000000000 + b * 1000000 % 7
}`
	rep := reportGo(t, src)
	if rep.Proven != 5 || rep.Ops != 6 || len(rep.Unproven) != 1 ||
		!strings.Contains(rep.Unproven[0], " in b * 1000000") {
		t.Errorf("%d of %d proven, unproven %v; want 5 of 6, only b·10⁶", rep.Proven, rep.Ops, rep.Unproven)
	}
}

func printed(f *ir.Func) string {
	return ir.Print(&ir.Program{Target: "go", Stage: ir.StageA, Funcs: []*ir.Func{f}})
}

const signedProgram = `export fn f(n ∈ 0..10) (0 - pow(2, 200)..2^200) { 0 - (2^200) + n }`

const naturalProgram = `export fn f(n ∈ 0..10) (0..2^200) { (2^200) - n }`

// THE ENFORCED SET HAS A SIGN (ADR 0029): the host's bignum checks a signed
// program with big-fit-signed and a non-negative one with big-fit; the limb
// rung holds a non-negative one on V_n and a signed one on Z(V_n), the group
// completion over it (ADR 0098). Both are limb tables; the values are
// TestASignedSumIsTheGroupCompletions' (cmd/build) and the differential's.
func TestTheLimbsHoldASignedSetByTheGroupCompletion(t *testing.T) {
	// the host's bignum's fits at a claim are the rule ADR 0179 removed (realgap's and irtext's census); the limbs' half stands
	for _, src := range []string{signedProgram, naturalProgram} {
		fs, err := compileOn(t, "windows", src)
		if err != nil || len(fs) == 0 || !strings.Contains(printed(fs[0]), "(results (array int))") {
			t.Errorf("windows takes a range above the word on fixed limbs, a limb table: %v", err)
		}
	}
}

// AN OPERATION THE FIXED LIMBS LACK MOVES THE PROGRAM TO K(ℕ*) on a target
// with no bignum (ADR 0099), so windows accepts it; kept on the fixed limbs
// (ir.PlantNoNatFallback), it is refused by name, saying what they do have.
func TestAnUnsupportedLimbOperationIsRefusedByName(t *testing.T) {
	tg := winTarget(t)
	if tg.HasBig() {
		t.Fatal("windows declares a host bignum; restate this test")
	}
	prog := func(body string) string {
		// a run-time part to each operand, or the evaluator computes the operation exactly (ADR 0156) and none is left
		return "use io\nuse windows/errhandlingapi\nfn f(a ∈ 0..2^200, b ∈ 1..2^200) (0..2^200) { " + body + " }\n" +
			"export fn main() { k = errhandlingapi.GetLastError() % 7; io.print_line(decimal(f(2^150 + k, 2^90 + k))) }\n"
	}
	for _, body := range []string{"a % b", "a / b"} {
		src := prog(body)
		if _, err := compileOn(t, "windows", src); err != nil {
			t.Errorf("%s: windows does not move it to K(ℕ*): %v", body, err)
		}
	}
	if planted.Due(t) {
		ir.PlantNoNatFallback = true
		defer func() { ir.PlantNoNatFallback = false }()
		for _, c := range []struct{ body, want string }{
			{"a % b", "the remainder by another arbitrary-precision value"},
			{"a / b", "division by another arbitrary-precision value"},
		} {
			src := prog(c.body)
			_, err := compileOn(t, "windows", src)
			if err == nil {
				t.Errorf("%s was accepted on windows, which cannot do it", c.body)
				continue
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: refusal does not name the operation (want %q):\n%s", c.body, c.want, err)
			}
			if !strings.Contains(err.Error(), "remainder by a machine") {
				t.Errorf("%s: refusal does not say what the library does have:\n%s", c.body, err)
			}
		}
	}
}

// THE MAGNITUDE OF A PRODUCT ALONG A LOOP IS DERIVED (Theorem 3, ADR 0179). This
// test was "without the declaration the magnitude is not derivable", and said
// that if the analysis could derive it, it had done its job: it can. acc starts
// in [7, 57] and is multiplied by 999983 at most six times, so it is at most
// 57 · 999983⁶ ≈ 2¹²⁶, a finite fact past the word, the multiply still
// unproven in it. Under PlantNoProductBound it is unbounded above, as before.
func TestTheMagnitudeOfAProductAlongALoopIsDerived(t *testing.T) {
	tg := goNative(t)
	src := `export fn run(n ∈ 0..50) (Int) {
    loop acc = n + 7, i = 0 { i >= 6 -> acc; else -> again(acc * 999983, i + 1) } % 100000000
}
`
	rep := decideSrc(t, tg, src, "")
	if rep.Proven == rep.Ops {
		t.Fatal("the multiply was proven in the word; 57 · 999983⁶ is past it")
	}
	un := strings.Join(rep.Unproven, "\n")
	if strings.Contains(un, ", +inf]") || !strings.Contains(un, "56994186247089399251409969410281841433]") {
		t.Errorf("expected the multiply bounded by 57 · 999983⁶, got %v", rep.Unproven)
	}
	ir.PlantNoProductBound = true
	rep = decideSrc(t, tg, src, "")
	ir.PlantNoProductBound = false
	if !strings.Contains(strings.Join(rep.Unproven, "\n"), ", +inf]") {
		t.Errorf("with no product bound, the multiply should be unbounded above: %v", rep.Unproven)
	}
}

// A BIGNUM MAY NOT SILENTLY BECOME AN `int`, which is unbounded-rung.md §3: the
// promotion is a WIDENING and not a refinement, so the narrowing direction is
// refused and that refusal is the surface where a programmer finds out a value
// left the machine word.
//
// `int ⊆ big` is the decidable half of subtyping type-algebra.md already keeps,
// run in the other direction.
func TestABignumIsRefusedWhereAWordIsRequired(t *testing.T) {
	src := "use go\nexport fn narrow(n ∈ 0..) (-2^63..2^63-1) { n + 1 }\n"
	_, err := compileOn(t, "go", src)
	if err == nil {
		t.Fatal("a value above the portable window was accepted as an `int`")
	}
	if !strings.Contains(err.Error(), "does not establish") {
		t.Errorf("the refusal does not say what kind of mismatch this is: %v", err)
	}
}
