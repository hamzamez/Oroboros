package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CASE OVER A RUN-TIME CHOICE OF VARIANTS IS DECIDED IN THE CHOICE'S ARMS (the book's finding 310): two laws of the
// evaluator's choice, beside L1–L3. L4: a φ of constants compared with a constant is the choice's condition, its negation,
// true or false, so a variant's tag chosen by `if n < 10` is never tested, the `case` branching on n >= 10. L5: a φ read
// where its condition is known is its arm, so the payload is n itself there. The tour's `pick` is then the code a person
// writes, `if n >= 10 { return 3*(n*n) }; return 0`, with no tag and no payload variable. L4 reads only a choice whose
// condition is a comparison of plain values: a host's error against nil is none, and `ages` lost the bound on its sum where
// a tag's test became that one. THE PLANTED FAULTS: L4 off (the tag in a variable, tested), L5 off (the payload a variable
// of its own, joined), L4 on any condition (ages refused).
func TestACaseOverAChoiceIsDecidedInItsArms(t *testing.T) {
	const src = "set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'point\n\n" +
		"fn area(s) {\n    case s {\n        'circle(r) -> 3 * (r * r)\n        'square(w) -> w * w\n        'point -> 0\n    }\n}\n\n" +
		"export fn pick(n ∈ 0..1000) (Int) { area(if n < 10 { 'point } else { 'circle(n) }) }\n"
	body := func(out string) string {
		i := strings.Index(out, "func GenPick(")
		if i < 0 {
			t.Fatalf("no pick in\n%s", out)
		}
		return out[i:]
	}
	out, err := genGo(t, src)
	if err != nil {
		t.Fatal(err)
	}
	got := body(out)
	if !strings.Contains(got, "if (v0 >= 10) {\n\t\treturn (3 * (v0 * v0))\n\t}\n\treturn 0") {
		t.Errorf("want the choice's own test and n itself:\n%s", got)
	}
	// AN ARM'S CONSTANT TAG IS COMPARED AS ONE, past the case's first arm too: 'square tested of 'point was `2 == 1` at run time
	const later = "set Shape = 'circle(Int) ∪ 'square(Int) ∪ 'point\n\n" +
		"export fn pick(n ∈ 0..1000) (Int) {\n    s = if n > 10 { 'circle(n) } else { 'point }\n" +
		"    case s { 'circle(r) -> r * r; 'square(w) -> w; 'point -> 7 }\n}\n"
	if out, err := genGo(t, later); err != nil || strings.Contains(body(out), "==") {
		t.Errorf("a constant tag is tested at run time: %v\n%s", err, out)
	}
	// L6: a payload an arm computes, read by the case in that arm; and a variant nested in another, every tag gone
	const digit = "set Maybe(T) = 'just(T) ∪ 'nothing\n\n" +
		"fn digit_of(c ∈ 0..127) { if c >= 48 && c <= 57 { 'just(c - 48) } else { 'nothing } }\n\n" +
		"export fn value(c ∈ 0..127) (0..9) { case digit_of(c) { 'just(d) -> d; 'nothing -> 0 } }\n"
	const fused = "if ((v0 >= 48) && (v0 <= 57)) {\n\t\treturn (v0 - 48)\n\t}\n\treturn 0"
	if out, err := genGo(t, digit); err != nil || !strings.Contains(out, fused) {
		t.Errorf("L6: want the payload returned in its arm, got %v\n%s", err, out)
	}
	// a choice L6 joined has several results, and a guard read off its k-th is Theorem E's on that result's yields (W6)
	shape, err := os.ReadFile("../../examples/lines/shape.oro")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := genGo(t, string(shape)); err != nil {
		t.Errorf("shape: %v", err)
	}
	ages, err := os.ReadFile("../../examples/lines/ages.oro")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := genGo(t, string(ages)); err != nil {
		t.Errorf("ages: %v", err)
	}
	// a host's result taken apart at once is a test of its error (chapter 17's `save`): the tag's φ, made again by
	// result.err_map's case in L6's fusion, is L4's there too
	const save = "use os\nuse result\n\nexport fn save(path ∈ String, data ∈ Array(0..255)) (Int) {\n" +
		"    case os.WriteFile(path, data) { result.'ok(u) -> 0; result.'err(why) -> 1 }\n}\n"
	const tested = "if (v3 == nil) {\n\t\treturn 0\n\t}\n\treturn 1"
	if out, err := genGo(t, save); err != nil || !strings.Contains(out, tested) {
		t.Errorf("save: want the error's test, got %v\n%s", err, out)
	}
	// the error's arm first: the tag compared with its second constant is ¬c, D's `!c` on a test that is no comparison, its
	// arms crossed where L6 joins the case's choice to it
	errFirst := strings.Replace(save, "result.'ok(u) -> 0; result.'err(why) -> 1", "result.'err(why) -> 1; result.'ok(u) -> 0", 1)
	if out, err := genGo(t, errFirst); err != nil || !strings.Contains(out, tested) {
		t.Errorf("save, its error's arm first: want the error's test, got %v\n%s", err, out)
	}
	// a payload read in its arm is that arm's value, and the binder a definition gives it names it there: chapter 22's
	// `ledger(src)` refused by `len(src)`, not `len(…)`
	noEnd, err := os.ReadFile("../../docs/book/code/whole/no-end.oro")
	if err != nil {
		t.Fatal(err)
	}
	const said = "i < len(src) does not follow"
	if got := genErr(t, string(noEnd), "go"); !strings.Contains(got, said) {
		t.Errorf("no-end: want %q, got %q", said, got)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name  string
		plant *bool
		shows string
	}{
		{"L4", &eval.PlantConstChoiceTested, "var v3 int"},
		{"L5", &eval.PlantPhiUnderConditionKept, "v3 = v0"},
	} {
		*c.plant = true
		out, err := genGo(t, src)
		*c.plant = false
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if !strings.Contains(body(out), c.shows) {
			t.Errorf("%s off: want %q in\n%s", c.name, c.shows, body(out))
		}
	}
	eval.PlantArmConstantTested = true
	ir.PlantProvenTestKept = true // it would take the test out again
	out, err = genGo(t, later)
	eval.PlantArmConstantTested, ir.PlantProvenTestKept = false, false
	if err != nil || !strings.Contains(body(out), "(2 == 1)") {
		t.Errorf("with the arm's constant tested the tag's test should show: %v\n%s", err, out)
	}
	eval.PlantChoicesApart = true
	out, err = genGo(t, digit)
	eval.PlantChoicesApart = false
	if err != nil || strings.Contains(out, fused) {
		t.Errorf("L6 off: want the payload a variable of its own, got %v\n%s", err, out)
	}
	ir.PlantIfResultFirst = true
	_, err = genGo(t, string(shape))
	ir.PlantIfResultFirst = false
	if err == nil || !strings.Contains(err.Error(), "Theorem E") {
		t.Errorf("shape with every result's routes read off the first yield: want W6, got %v", err)
	}
	// L4 ON A HOST'S TEST: ages' `ok?(e) && age >= 0 && age <= 150 && …` begins with Sscan's error against nil, and the
	// conjunction's guards over age, read from its cell after that test, are kept past the && (made before its arms, not before
	// its condition): under the old bound the sum is unproven
	eval.PlantJoinGuardsAtCondition = true
	_, err = genGo(t, string(ages))
	eval.PlantJoinGuardsAtCondition = false
	if err == nil || !strings.Contains(err.Error(), "cannot be proven") {
		t.Errorf("ages with the guards bounded at the condition: want its sum unproven, got %v", err)
	}
	for _, p := range []*bool{&eval.PlantFusedChoiceUnrecorded, &eval.PlantChoiceOfPlainTestOnly} {
		*p = true
		out, err := genGo(t, save)
		*p = false
		if err != nil || strings.Contains(out, tested) {
			t.Errorf("save under a planted fault: want the tag tested, got %v\n%s", err, out)
		}
	}
	eval.PlantNegationOfComparisonOnly = true
	out, err = genGo(t, errFirst)
	eval.PlantNegationOfComparisonOnly = false
	if err != nil || strings.Contains(out, tested) {
		t.Errorf("save, its error's arm first, ¬c of comparisons only: want the tag tested, got %v\n%s", err, out)
	}
	eval.PlantBoundNameOfPhiOnly = true
	got = genErr(t, string(noEnd), "go")
	eval.PlantBoundNameOfPhiOnly = false
	if strings.Contains(got, said) {
		t.Errorf("no-end with the binder naming the φ alone: want the length unnamed, got %q", got)
	}
}
