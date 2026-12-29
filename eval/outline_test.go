package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// called is the program functions an entry point calls whose names begin with a definition's.
func called(us []eval.Unit, def string) map[string]bool {
	out := map[string]bool{}
	for _, u := range us {
		u.Func.Walk(func(r *ir.Region) {
			for _, s := range r.Stmts {
				if s.Op == ir.OCall && strings.HasPrefix(s.Name, def+"~") {
					out[s.Name] = true
				}
			}
		})
	}
	return out
}

// Two calls of one definition at two constants are one function (anti-unification), and the planted fault that makes a function of
// every block makes two. The factoring pass (ADR 0214) keeps such a definition first, as `widen#kept`, so the outliner is asked
// with it off: the check had run none of eval's own tests (assessment-2026-12-07's follow-up), and this one still read the names
// of before ADR 0214.
func TestOneShapeIsOneFunction(t *testing.T) {
	// blocks.oro's widen over constants is the shape, so it stays code (ADR 0250's run off)
	ir.ClosedLoopsRun = false
	defer func() { ir.ClosedLoopsRun = true }()
	was := eval.Factor
	eval.Factor = false
	defer func() { eval.Factor = was }()
	us, err := compileWith("windows", "testdata/blocks.oro", "", "a", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if fs := called(us, "widen"); len(fs) != 1 {
		t.Fatalf("widen is %d functions: %v", len(fs), fs)
	}
	ir.PlantNoBlockShare = true
	defer func() { ir.PlantNoBlockShare = false }()
	us, err = compileWith("windows", "testdata/blocks.oro", "", "a", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if fs := called(us, "widen"); len(fs) != 2 {
		t.Fatalf("under the planted fault widen is %d functions: %v", len(fs), fs)
	}
}

// A program the generalized code is refused and the specialized one is not compiles (the size dial never changes a verdict): the
// ledger's num.decimal(x, 2), whose places fix a number's grid. Its power of ten is a table's entry, known since f64text-2026-12-23, so
// the table is made as before for the general code to be refused. The planted fault keeps the refusal.
func TestTheSizeDialKeepsTheVerdict(t *testing.T) {
	ir.ClosedLoopsRun = false // its calls of constants are the witness's subject, so code
	eval.PlantStaticWordNarrowest, eval.PlantEntryIsCode = true, true
	defer func() { ir.ClosedLoopsRun, eval.PlantStaticWordNarrowest, eval.PlantEntryIsCode = true, false, false }()
	if _, err := compileWith("windows", "../examples/num/ledger.oro", "", "a", false, nil); err != nil {
		t.Fatal(err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantGeneralVerdict, ir.PlantChosenConstantOfN = true, true // and a chosen constant is of N, as it was: the general code is right without it (f32ints-2026-12-29)
	defer func() { eval.PlantGeneralVerdict, ir.PlantChosenConstantOfN = false, false }()
	_, err := compileWith("windows", "../examples/num/ledger.oro", "", "a", false, nil)
	if err == nil || !strings.Contains(err.Error(), "a number of N in a table, a map or a cell") && !strings.Contains(err.Error(), "a value is N, but Int is required here") {
		t.Fatalf("under the planted fault: %v", err)
	}
}

// A buffer the evaluator makes is released at its death, moved on each path once (ir/release.go's oneJoin): the JSON tree's
// tables were never released, and a call leaked them (569 MB where the old compiler's took 7.8). Under the planted fault, none is.
func TestTheEvaluatorsBuffersAreReleased(t *testing.T) {
	t.Setenv("ORO_NOBLOCKS", "1")
	frees := func() int {
		us, err := compileWith("windows", "../examples/json/tree.oro", "", "a", false, nil)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, u := range us {
			n += strings.Count(u.Code, "@HeapFree(") + strings.Count(u.Code, "@term.lang.release(")
		}
		return n
	}
	n := frees()
	ir.PlantNewUnreleased = true
	defer func() { ir.PlantNewUnreleased = false }()
	if m := frees(); m >= n {
		t.Fatalf("%d releases, and as many or more (%d) under the planted fault: the buffers are not released", n, m)
	}
}

// A TABLE OF CONSTANTS IS MADE WHERE IT IS READ, once per run of that point: in the arm that reads it, and once in front of a loop
// that reads it (7e59053e had made every one at its function's top, so TinyRetroPad's window procedure built every command's
// tables at every message). The fault puts them back at the top.
func TestAConstantTableIsMadeWhereItIsRead(t *testing.T) {
	ir.ClosedLoopsRun = false // its calls of constants are the witness's subject, so code
	defer func() { ir.ClosedLoopsRun = true }()
	where := func() (topPick, inLoop, beforeLoop int) {
		us, err := compileWith("go", "testdata/consttable.oro", "", "a", false, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range us {
			body := u.Func.Body
			switch {
			case strings.HasSuffix(u.Func.Name, "pick"):
				for _, s := range body.Stmts {
					if s.Op == ir.OArray || s.Op == ir.OGlobal {
						topPick++
					}
				}
			case strings.HasSuffix(u.Func.Name, "sum"):
				for _, s := range body.Stmts {
					if s.Op == ir.OArray || s.Op == ir.OGlobal {
						beforeLoop++
					}
					if s.Op == ir.OLoop {
						var walk func(r *ir.Region)
						walk = func(r *ir.Region) {
							for _, x := range r.Stmts {
								if x.Op == ir.OArray || x.Op == ir.OGlobal {
									inLoop++
								}
								for _, sub := range x.Sub {
									walk(sub)
								}
							}
							if r.T == ir.TBranch {
								walk(r.Then)
								walk(r.Else)
							}
						}
						walk(s.Sub[0])
					}
				}
			}
		}
		return
	}
	if top, in, before := where(); top != 0 || in != 0 || before != 1 {
		t.Errorf("pick's table at its top %d time(s), want 0; sum's in its loop %d, want 0, and before it %d, want 1", top, in, before)
	}
	eval.PlantConstTableAtTop = true
	defer func() { eval.PlantConstTableAtTop = false }()
	if top, _, _ := where(); top == 0 {
		t.Error("PlantConstTableAtTop leaves pick's table in its arm: the test cannot see the fault")
	}
}

// A LEAF IS WRITTEN BACK ONLY WHERE IT CHANGED (set ∘ get is the identity, the lens law GetPut), or where a host call between its
// read and its write could have changed it: so a function lent a callback's state writes what it changed, and TinyRetroPad's
// commands no longer copy the window's eight leaves out and back. The premise is the stamp: blind to host calls, the state read
// before a posted message and written back whole after it is not written, and what the call changed would stay.
func TestALeafIsWrittenBackOnlyWhereItChanged(t *testing.T) {
	// the callback's IR_A, which the evaluator writes where ORO_IRA says (keep.go)
	at := filepath.Join(t.TempDir(), "getput")
	t.Setenv("ORO_IRA", at)
	sets := func() (a, b int) {
		if _, err := compileWith("windows", "testdata/getput.oro", "", "a", false, nil); err != nil {
			t.Fatal(err)
		}
		text, err := os.ReadFile(at + ".cb")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(text), "PostMessageA") {
			t.Fatalf("the callback's text is not the step's: %s", text)
		}
		return strings.Count(string(text), "slot1~0~set"), strings.Count(string(text), "slot1~1~set")
	}
	if a, b := sets(); a != 2 || b != 1 {
		t.Errorf("in the callback, leaf a written %d time(s), want 2 (after the call, and its 7); leaf b %d, want 1 (after the call)", a, b)
	}
	eval.PlantStampBlindToHosts = true
	defer func() { eval.PlantStampBlindToHosts = false }()
	if a, b := sets(); a != 1 || b != 0 {
		t.Errorf("PlantStampBlindToHosts writes a %d and b %d time(s), want 1 and 0: the test cannot see the fault", a, b)
	}
}

// A TABLE OF CONSTANTS IS STATIC DATA (consttables-research): the program's one copy, read where it is read, made never and released
// never. The book's `claims/max.oro` reads its literal table in a loop whose invariant states its elements; the table is a global,
// nothing makes an `array`, and the proof stands, the global's facts its literal's. With only its declared type's facts (the
// fault), the invariant is not proven and the program is refused.
func TestATableOfConstantsIsStaticData(t *testing.T) {
	everyLoopCode(t)
	for _, target := range []string{"go", "windows"} {
		us, err := compileWith(target, "../docs/book/code/claims/max.oro", "", "a", false, nil)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		globals, arrays := 0, 0
		for _, u := range us {
			var walk func(r *ir.Region)
			walk = func(r *ir.Region) {
				for _, s := range r.Stmts {
					switch {
					case s.Op == ir.OGlobal:
						globals++
					case s.Op == ir.OArray && strings.Contains(u.Func.Types[s.Res[0]], "int"): // a host's variadic list is no table of integers
						arrays++
					}
					for _, sub := range s.Sub {
						walk(sub)
					}
				}
				if r.T == ir.TBranch {
					walk(r.Then)
					walk(r.Else)
				}
			}
			walk(u.Func.Body)
		}
		if globals == 0 || arrays != 0 {
			t.Errorf("%s: %d global table read(s), want some; %d tables made, want none", target, globals, arrays)
		}
	}
	ir.PlantGlobalFactsDeclared = true
	defer func() { ir.PlantGlobalFactsDeclared = false }()
	// what a call owes of a literal table: its body's own claims are proven where the definition is (ADR 0231), as max.oro's are
	if _, err := compileWith("go", "../examples/logic/sum.oro", "", "a", false, nil); err == nil {
		t.Error("PlantGlobalFactsDeclared: sum.oro is still proven, so this test cannot see the fault")
	}
}

// A TABLE READ IS LIFTED LIKE A CONSTANT (ADR 0209): blocks that differ only in which table of constants they read are one
// function with the table its parameter, as blocks that differ in an integer constant are. The JSON tree parses four documents,
// module constants reaching `parse` through `report`; kept inside each block, `parse` was four functions and the tree 1.18× the old
// compiler's on windows where it was 1.10. Lifted, `run`'s four are two (and `measure`'s, which takes its document, one).
func TestATableReadIsLiftedLikeAConstant(t *testing.T) {
	everyLoopCode(t) // tree's four documents are closed, and the rule is of a parse that is code
	n := func() int {
		us, err := compileWith("windows", "../examples/json/tree.oro", "", "a", false, nil)
		if err != nil {
			t.Fatal(err)
		}
		defs := map[string]bool{} // each function an entry calls, at any depth, named by `parse~`
		for _, u := range us {
			for _, g := range ir.Callees(lastTarget, u.Func) {
				if strings.HasPrefix(g.Name, "parse~") {
					defs[g.Name] = true
				}
			}
		}
		return len(defs)
	}
	lifted := n()
	ir.PlantGlobalNotLifted = true
	defer func() { ir.PlantGlobalNotLifted = false }()
	if apart := n(); lifted >= apart {
		t.Errorf("parse is %d functions lifted and %d with each table kept inside its block: the lift shares none", lifted, apart)
	}
}

// everyLoopCode stages every loop as code for the test (ADR 0217's fuel 0) and leaves it so after the decision (ADR 0250's run
// off): a witness whose program's loops read only literals, and whose subject is what the decision does with such a loop, would
// otherwise see it run by staging or by the IR's interpreter.
func everyLoopCode(t *testing.T) {
	t.Helper()
	was := eval.StaticLoopFuel
	eval.StaticLoopFuel = 0
	ir.ClosedLoopsRun = false
	t.Cleanup(func() { eval.StaticLoopFuel = was; ir.ClosedLoopsRun = true })
}
