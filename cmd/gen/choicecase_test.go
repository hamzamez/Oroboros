package main

import (
	"os"
	"strings"
	"testing"

	"oroboros/eval"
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
	ages, err := os.ReadFile("../../examples/lines/ages.oro")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := genGo(t, string(ages)); err != nil {
		t.Errorf("ages: %v", err)
	}
	eval.PlantChoiceOfAnyTest = true
	_, err = genGo(t, string(ages))
	eval.PlantChoiceOfAnyTest = false
	if err == nil || !strings.Contains(err.Error(), "cannot be proven") {
		t.Errorf("ages with L4 on a host's test: want its sum unproven, got %v", err)
	}
}
