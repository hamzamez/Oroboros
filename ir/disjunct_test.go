package ir

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// lowerSrc lowers a source's one export on a target, undecided, as the
// decision first sees it.
func lowerSrc(t *testing.T, target, src string) (*emit.Target, *Func) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "w.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	tg, p, err := compilePath(t, path, target, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Funcs) != 1 {
		t.Fatalf("%d functions, want one", len(p.Funcs))
	}
	return tg, p.Funcs[0]
}

// yieldFact is the join of what the function's body yields, along its tail.
func yieldFact(t *testing.T, f *Func, fs []fact) iv {
	t.Helper()
	out := ivBot
	var walk func(r *Region)
	walk = func(r *Region) {
		switch r.T {
		case TYield:
			if len(r.Args) != 1 {
				t.Fatalf("a yield of %d values", len(r.Args))
			}
			out = joinIV(out, fs[r.Args[0]].v)
		case TBranch:
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(f.Body)
	return out
}

// runsContained runs f on each argument tuple and checks that every value the
// run defines lies in its fact: the decision's soundness on those executions.
func runsContained(t *testing.T, f *Func, fs []fact, args [][]int64) error {
	t.Helper()
	for _, a := range args {
		var cv []cval
		for _, x := range a {
			cv = append(cv, intv(x))
		}
		seen, err := runFunc(f, cv)
		if err != nil {
			t.Fatalf("%v: %v", a, err)
		}
		if err := contained(f, fs, seen); err != nil {
			return err
		}
	}
	return nil
}

// THE FAILURE OF A CONJUNCTION IS THE JOIN OF ITS DISJUNCTS (ir/interval.go,
// joinDisjuncts and arm): the second arm of a case holds P₂ ∧ ¬P₁, and ¬P₁ of
// (how ∈ {0, 1}) ∧ k < n ∧ (n − k ≥ 4 ∨ how = 1) is a disjunction. Under
// how = 0 its first disjunct is empty, applied again (Granger's local
// decreasing iteration), and the two left say n − k ≤ 0 and n − k ≤ 3 of the
// difference, the zone's entry, whose hull bounds the arm's n − k: wc's tail
// on Go (templates-2026-11-26). The facts are checked against executions too.
// THE PLANTED FAULTS: the enclosing condition applied once, where it is met,
// and no difference recorded for a guard; each leaves n − k unbounded above.
func TestAFailedConjunctionIsTheJoinOfItsDisjuncts(t *testing.T) {
	src := "export fn f(k ∈ 0..100, n ∈ 0..100, how ∈ 0..4) where k <= n {\n" +
		"    case {\n" +
		"        (how == 0 || how == 1) && k < n && (n - k >= 4 || how == 1) -> 0\n" +
		"        how == 0 -> n - k\n" +
		"        else -> 0\n" +
		"    }\n}\n"
	var args [][]int64
	for _, k := range []int64{0, 3, 50, 97, 100} {
		for _, n := range []int64{k, k + 1, k + 3} {
			if n <= 100 {
				for how := int64(0); how <= 4; how++ {
					args = append(args, []int64{k, n, how})
				}
			}
		}
	}
	for _, target := range []string{"go", "js", "java", "windows"} {
		tg, f := lowerSrc(t, target, src)
		fs := analyse(tg, f)
		if y := yieldFact(t, f, fs); !y.within(ei(0), ei(3)) {
			t.Errorf("on %s: the result is %s, want inside [0, 3]", target, show(y))
		}
		if err := runsContained(t, f, fs, args); err != nil {
			t.Errorf("on %s: %v", target, err)
		}
	}
	for _, p := range []struct {
		name  string
		plant *bool
	}{{"the enclosing condition applied once", &PlantArmConditionOnce},
		{"no difference recorded for a guard", &PlantGuardZoneUnrecorded}} {
		tg, f := lowerSrc(t, "go", src)
		*p.plant = true
		fs := analyse(tg, f)
		*p.plant = false
		if y := yieldFact(t, f, fs); y.within(ei(0), ei(3)) {
			t.Errorf("%s: the result is still %s", p.name, show(y))
		}
	}
}

// AN ARM'S VALUE IS ITS YIELD (ir/interval.go's armCond, ir/restrict.go): the
// condition m > 0 && (x < 10 || x > 20) failing is ¬(m > 0) ∨ (10 ≤ x ≤ 20), a
// disjunction, and refines m by nothing. Read through the branch's first yield
// it gave m ≤ 0, so the arm m == 1 was dead: its values ⊥, its table typed
// bytes, storing 1000 (windows printed 232 for f(1, 15), the JVM −24, Go's code
// did not compile). The execution f(1, 15) runs that arm, and each value it
// defines must lie in its fact. THE PLANTED FAULT is that reading, which the
// run sees (m = 1 there, outside ⊥).
func TestAnArmsValueIsItsYield(t *testing.T) {
	src := "export fn f(m ∈ 0..2, x ∈ 0..255) {\n" +
		"    case {\n" +
		"        m > 0 && (x < 10 || x > 20) -> 1\n" +
		"        m == 1 -> 1000\n" +
		"        else -> 2\n" +
		"    }\n}\n"
	args := [][]int64{{1, 15}, {1, 5}, {0, 15}, {2, 15}, {1, 25}}
	for _, target := range []string{"go", "js", "java", "windows"} {
		tg, f := lowerSrc(t, target, src)
		fs := analyse(tg, f)
		if err := runsContained(t, f, fs, args); err != nil {
			t.Errorf("on %s: %v", target, err)
		}
	}
	// THE WITNESS is on the shape the fault reads, an arm of the condition's `if` that ends in a branch, as the old lowering
	// staged it; the evaluator stages the inner choice as a statement and yields its value (viagen-2026-12-06), so the
	// program above no longer meets it, and its text is written here (testdata/arm-branch.ir), read as any IR is
	tg, _ := lowerSrc(t, "go", src)
	b, err := os.ReadFile(filepath.Join("testdata", "arm-branch.ir"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := Read(string(b))
	if err != nil {
		t.Fatal(err)
	}
	f := p.Funcs[0]
	if err := runsContained(t, f, analyse(tg, f), args); err != nil {
		t.Errorf("the arm ending in a branch: %v", err)
	}
	PlantYieldThroughBranch = true
	fs := analyse(tg, f)
	PlantYieldThroughBranch = false
	if err := runsContained(t, f, fs, args); err == nil {
		t.Error("the arm read through its branch's first yield: f(1, 15) runs the arm m == 1, " +
			"read as dead, and every value it defines lies outside its fact ⊥; none was seen")
	}
}

// A PROVEN INVARIANT IS ASSUMED AT ITS LOOP'S HEAD (ir/lower.go, Hoare's rule):
// 0 <= s && s <= i holds of the loop's variables wherever its body begins, so
// the zone has s − i ≤ 0 there and the exit's i − s is in [0, 100], where the
// intervals alone give [−100, 100]. THE PLANTED FAULT: the invariant lowered
// as its body alone.
func TestAProvenInvariantIsAssumedAtTheLoopsHead(t *testing.T) {
	src := "export fn f(n ∈ 0..100, t ∈ Array(0..1)) where n <= len(t) {\n" +
		"    loop i = 0, s = 0\n" +
		"        invariant 0 <= s && s <= i\n" +
		"    {\n" +
		"        i < n -> again(i + 1, if t[i] == 1 { s + 1 } else { s })\n" +
		"        else -> i - s\n" +
		"    }\n}\n"
	exitFact := func(f *Func, fs []fact) iv {
		var out iv
		found := false
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; s.Op == OSub && len(s.Res) == 1 {
					out, found = fs[s.Res[0]].v, true
				}
			}
		})
		if !found {
			t.Fatal("no i − s")
		}
		return out
	}
	for _, target := range []string{"go", "js", "java", "windows"} {
		tg, f := lowerSrc(t, target, src)
		if x := exitFact(f, analyse(tg, f)); !x.within(ei(0), ei(100)) {
			t.Errorf("on %s: i − s is %s, want inside [0, 100]", target, show(x))
		}
	}
	PlantInvariantUnassumed = true
	tg, f := lowerSrc(t, "go", src)
	PlantInvariantUnassumed = false
	if x := exitFact(f, analyse(tg, f)); x.within(ei(0), ei(100)) {
		t.Errorf("the invariant unassumed: i − s is still %s", show(x))
	}
}

// A PROVEN ASCRIPTION CONVERTS ITS OPERAND (ir/words.go): a + b under
// `where a + b <= 10` is held in U, its interval [0, 2⁶⁴ − 1], and the claim
// s ∈ 0..10, proven, says it is in S ∩ U, where the residue maps are the
// identity. THE PLANTED FAULT: no conversion, and eraseThe hands the result a
// u64, which W5 refuses.
func TestAProvenAscriptionConvertsItsOperand(t *testing.T) {
	src := "export fn g(a ∈ 0..2^63, b ∈ 0..2^63-1) (0..10) where a + b <= 10 {\n" +
		"    s ∈ 0..10 = a + b\n    s\n}\n"
	if _, err := entryOn(t, "go", src); err != nil {
		t.Errorf("s ∈ 0..10 = a + b, proven: %v", err)
	}
	// with the conjunction's propagation off too (propagate.go), which bounds a and b by a + b <= 10, and the body's a + b in S
	// and the body's a + b is not the one the premise bounds (onevalue.go), nor is a claim read of what makes its value
	PlantTheUnconverted, PlantAssumedOneAtATime, PlantEachReadItsOwn, PlantClaimNotOfItsMaker = true, true, true, true
	_, err := entryOn(t, "go", src)
	PlantTheUnconverted, PlantAssumedOneAtATime, PlantEachReadItsOwn, PlantClaimNotOfItsMaker = false, false, false, false
	if err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("the ascription unconverted: want W5 at the result, got %v", err)
	}
}

// A CLAIM UNDER A PREMISE IS ITS CALL'S WHERE THE ARGUMENTS PROVE IT (componentEnsures):
// DecodeRune's 1 <= size of a table that is not empty, over the segment b[k:n] of a guard
// that says k < n, so wc-nested's decoding loop moves by at least 1 and is proven to stop.
// THE PLANTED FAULTS: the premise unread, and its difference hi − lo by its ends alone.
func TestAClaimUnderAPremiseHoldsWhereItDoes(t *testing.T) {
	size := func() iv {
		tg, p := compile(t, "examples/os/wc-nested.oro", "go")
		out, found := ivBot, false
		for _, f := range p.Funcs {
			fs := analyse(tg, f)
			f.Walk(func(r *Region) {
				for i := range r.Stmts {
					if s := &r.Stmts[i]; s.Op == OCall && strings.HasSuffix(s.Name, "DecodeRune#seg0") && len(s.Res) == 2 {
						out, found = joinIV(out, fs[s.Res[1]].v), true
					}
				}
			})
		}
		if !found {
			t.Fatal("no DecodeRune of a segment in wc-nested")
		}
		return out
	}
	if n := size(); !n.within(ei(1), ei(4)) {
		t.Errorf("the size is %s, want inside [1, 4]", show(n))
	}
	for name, plant := range map[string]*bool{"the premise": &PlantEnsurePremiseUnread, "its difference": &PlantEnsureDifferenceUnread} {
		*plant = true
		n := size()
		*plant = false
		if n.within(ei(1), ei(4)) {
			t.Errorf("%s unread: the size is still %s", name, show(n))
		}
	}
}

// AN ENSURE'S AFFINE TERM BOUNDS ITS RESULT: File.Read's count over a segment, n ≤ hi − lo, is a host's word the
// evaluator assumes after the call (eval/logic.go), + and − being ℤ's, so wc's read after a tail of t ∈ [0, 3] bytes into a
// buffer of 65536 has n ≤ 65536, and its loop's invariant, k <= n, is kept: wc compiles. THE PLANTED FAULT: each conjunct
// over an affine term assumed as nothing, and wc is refused at that invariant.
func TestAnEnsuresAffineTermBoundsItsResult(t *testing.T) {
	path := filepath.Join("..", "examples", "os", "wc.oro")
	if _, err := compiledAt(t, "go", path); err != nil {
		t.Fatalf("wc: %v", err)
	}
	PlantEnsureAffineUnread = true
	defer func() { PlantEnsureAffineUnread = false }()
	if _, err := compiledAt(t, "go", path); err == nil || !strings.Contains(err.Error(), "invariant") {
		t.Errorf("the affine term read as nothing: want wc refused at its loop's invariant, got %v", err)
	}
}
