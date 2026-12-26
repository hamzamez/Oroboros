package eval_test

import (
	"github.com/hamzamez/oroboros/planted"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/ir/llvm"
)

// THE FILE IS ITS TEXT'S PRINT (ADR 0038, the check's ir step) on the evaluator's LLVM path, where blocks are outlined into
// functions after the decision: each entry and each function it calls, written as text, read back and verified, prints the code
// the file has (an entry's here; a callee's by the check's ir step, on cmd/gen's own file). Four things the text had not said, each found turning the evaluator on by default (step 5(d)'s item 1):
//   - the numbering: an entry printed as the outlining left it (PlantUncanonical); the callees are numbered by llvm.Callees;
//   - a block whose truth value the πs after it read only through its making, outlined into a call: the πs, the identity on
//     their values once decided, erased (PlantPiKept, W6);
//   - two parameters every call gives one value, read as two in the body, W6 told by memory alone (PlantSameUnread);
//   - which functions the module keeps internal, `(internal)` (ir/newstore_test.go's round trip).
func TestTheFileIsItsTextsPrint(t *testing.T) {
	// asked with factoring off (ADR 0214 keeps the definition first, and its program reaches this rule only inlined); the check
	// had run none of eval's own tests, and the witness was lost unseen (storagecall-2026-12-07's follow-up)
	was := eval.Factor
	eval.Factor = false
	defer func() { eval.Factor = was }()
	cases := []struct {
		src   string
		plant *bool
		name  string
	}{
		{"../examples/case/calendar.oro", &eval.PlantUncanonical, "PlantUncanonical"},
		{"../examples/errors/ignore.oro", &ir.PlantPiKept, "PlantPiKept"},
		{"testdata/pass/words.oro", &ir.PlantSameUnread, "PlantSameUnread"},
	}
	// holds says every function of src's file is its text's print, or why not
	holds := func(src string) error {
		t.Helper()
		us, err := compileWith("windows", src, "", "gen", false, nil)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		tg := lastTarget
		code := map[string]string{} // the entries': the callees' print is the check's ir step's, on cmd/gen's own file
		var funcs []*ir.Func
		for _, u := range us {
			code[u.Name] = u.Code
			funcs = append(funcs, u.Func)
			_, fs, err := llvm.Callees(tg, u.Func)
			if err != nil {
				t.Fatalf("%s: %v", src, err)
			}
			funcs = append(funcs, fs...)
		}
		text := ir.Print(&ir.Program{Target: "windows", Stage: ir.StageP, Funcs: funcs})
		p, err := ir.Read(text)
		if err != nil {
			return err
		}
		// printed as the check prints it: on a target fresh from its files, given nothing but the text (ADR 0038)
		fresh, err := emit.LoadTarget(filepath.Join("..", "targets", "windows"))
		if err != nil {
			t.Fatal(err)
		}
		if err := fresh.Instances(p.Calls()); err != nil {
			return err
		}
		ir.RegisterProgram(fresh, p)
		if err := ir.Verify(fresh, p); err != nil {
			return err
		}
		for _, f := range p.Funcs {
			got, err := llvm.FromFunc(fresh, f)
			if err != nil {
				return err
			}
			if want, ok := code[f.Name]; ok && got != want {
				return errDiffer(f.Name)
			}
		}
		return nil
	}
	// what each fault breaks: W6, a π its guard does not imply, or the entries' print
	breaks := func(err error) bool {
		if err == nil {
			return false
		}
		_, differ := err.(errDiffer)
		return differ || strings.Contains(err.Error(), "W6")
	}
	for _, c := range cases {
		// what a call's truth value implies is read out of the text now, so a π kept is implied where the call shows it: asked of a verifier that reads no call, as every one did when the rule was written
		ir.PlantTextsCalleesUnread = c.plant == &ir.PlantPiKept
		// any error is a failure here, not only what a fault breaks: a name the IR's text cannot read ("$", lenafter-2026-12-04)
		// failed every case, and this test, asking only for W6 or a difference, saw nothing
		if err := holds(c.src); err != nil {
			t.Errorf("%s: %v", c.src, err)
		}
		*c.plant = true
		err := holds(c.src)
		*c.plant, ir.PlantTextsCalleesUnread = false, false
		if !breaks(err) {
			t.Errorf("%s: %s, and the file is its text's print still (%v), so this test cannot see it", c.src, c.name, err)
		}
	}
	// AN OUTLINED FUNCTION IS FINAL IN ITS TEXT (lenafter-2026-12-04): its facts are its caller's, so read back without `(final)`
	// it is finalized again without them, and words' report owes its map's counts a bound nothing gives
	if planted.Due(t) {
		ir.PlantFinalUnprinted = true
		err := holds("../examples/map/words.oro")
		ir.PlantFinalUnprinted = false
		if err == nil {
			t.Error("PlantFinalUnprinted: words.oro is its text's print still, so this test cannot see `(final)` read")
		}
	}
}

// And on Go, whose printer is given what the decision left: a pass after it that makes values numbers them as the text does (the one zero's, 2026-12-24: nine programs of the corpus
// were told apart from their texts by the check's ir step alone).
func TestAValueMadeAfterTheDecisionIsNumbered(t *testing.T) {
	same := func() bool {
		t.Helper()
		us, err := compileWith("go", "testdata/pass/onezero.oro", "", "gen", false, nil)
		if err != nil || len(us) != 1 {
			t.Fatalf("%d functions: %v", len(us), err)
		}
		p, err := ir.Read(ir.Print(&ir.Program{Target: "go", Stage: ir.StageP, Funcs: []*ir.Func{us[0].Func}}))
		if err != nil {
			t.Fatal(err)
		}
		if err := ir.Verify(lastTarget, p); err != nil {
			t.Fatal(err)
		}
		got, err := golang.Func(lastTarget, p.Funcs[0])
		if err != nil {
			t.Fatal(err)
		}
		return got == us[0].Code
	}
	if !same() {
		t.Error("the printer writes other code from the text")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantZeroUnnumbered = true
	defer func() { ir.PlantZeroUnnumbered = false }()
	if same() {
		t.Error("PlantZeroUnnumbered, and the file is its text's print still, so this test cannot see it")
	}
}

type errDiffer string

func (e errDiffer) Error() string {
	return strings.TrimSpace(string(e)) + ": the printer writes other code from the text"
}
