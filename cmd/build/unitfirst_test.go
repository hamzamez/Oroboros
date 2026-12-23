package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// THE UNIT IS DISJOINT WHICHEVER ARM IS FIRST (the book's finding 344): a join is commutative, and with () first the parts of a tuple were
// asked of no other arm, so `if n > 0 { () } else { n + 1 }` answered (), its other arm's value dropped, where the arms the other way round
// are refused. A case over a host's Option met it, its 'none first. As a statement, a choice's value is discarded and either order stands.
func TestTheUnitIsDisjointWhicheverArmIsFirst(t *testing.T) {
	planted.Beside(t)
	const want = "no set holds both"
	choice := func(arms string) string {
		return "use go/os as gos\n\nfn f(n ∈ Int) () {\n    " + arms + "\n}\n\nexport fn main() { f(len(gos.Args())) }\n"
	}
	for _, arms := range []string{"if n > 0 { () } else { n + 1 }", "if n > 0 { n + 1 } else { () }",
		"x = case (if n > 3 { 'some(n) } else { 'none }) { 'none -> (); 'some(b) -> b + 1 }\n    x"} {
		if _, err := buildOnly(t, choice(arms), "go"); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v; want %q", arms, err, want)
		}
	}
	for _, arms := range []string{"if n > 0 { () } else { n + 1 }\n    ()", "if n > 0 { n + 1 } else { () }\n    ()"} {
		if _, err := buildOnly(t, choice(arms), "go"); err != nil {
			t.Errorf("%s, a statement: %v", arms, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantUnitFirstJoined, eval.PlantTwoKindsTogether = true, true // the relation of two sets, asked first since 2026-12-23, refuses it too
	defer func() { eval.PlantUnitFirstJoined, eval.PlantTwoKindsTogether = false, false }()
	if _, err := buildOnly(t, choice("if n > 0 { () } else { n + 1 }"), "go"); err != nil {
		t.Errorf("with no arm's shape asked, the unit first is refused: %v; the test cannot see the fault", err)
	}
}

// A HOST CALL DECLARED () ANSWERS (): as a value of no sort it was no unit, so a definition declared () whose body is one was refused,
// "`go/flag`.Parse() is , but () is required here", and a choice of it and () was refused as two sorts once the join asked every arm
// (examples/page/counter.oro's set_textContent).
func TestAHostCallDeclaredUnitIsTheUnit(t *testing.T) {
	planted.Beside(t)
	const src = "use go/flag\nuse go/os as gos\n\nfn s(n ∈ Int) () {\n    flag.Parse()\n}\n\nfn c(n ∈ Int) () {\n" +
		"    if n > 1 { () } else { flag.Parse() }\n}\n\nexport fn main() { s(1); c(len(gos.Args())) }\n"
	if _, err := buildOnly(t, src, "go"); err != nil {
		t.Errorf("a host call declared () as a () body and as an arm beside (): %v", err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantUnitCallAValue = true
	defer func() { eval.PlantUnitCallAValue = false }()
	if _, err := buildOnly(t, src, "go"); err == nil || !strings.Contains(err.Error(), "`go/flag`.Parse() is ") {
		t.Errorf("with the call a value of no sort: %v; the test cannot see the fault", err)
	}
}
