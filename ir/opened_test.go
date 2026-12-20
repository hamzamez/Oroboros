package ir

import (
	"testing"

	"github.com/hamzamez/Oroboros/presburger"
)

// A CLAIM'S CLOSED HYPOTHESES ARE NOT DECIDED WITH IT (opened): a hypothesis with no free symbol is a factor of its own, so it
// refutes the claim's negation only by being false itself, an inconsistent Γ, which a sound fact never is. Dropping it weakens Γ,
// so it is sound. Deciding a table's ∀ over two remainders beside a claim over a host's fact ran the Omega test past any budget
// (golibcbc-2026-12-09). The open hypothesis and the negated claim, last, stay. THE PLANTED FAULT: the closed one kept.
func TestAClosedHypothesisIsNotDecided(t *testing.T) {
	y := presburger.Var("y")
	closed := presburger.Forall("y", presburger.Or(presburger.Ge(y), presburger.Ge(y.Scale(-1))))
	open := presburger.Ge(presburger.Var("a"))
	goal := presburger.Not(presburger.Ge(presburger.Var("a").Add(presburger.Const(1), 1)))
	got := (&prover{}).opened([]*presburger.Formula{closed, open, goal})
	if len(got) != 2 || got[0] != open || got[1] != goal {
		t.Errorf("opened kept %d formulas; want the open hypothesis and the negated claim", len(got))
	}
	PlantClosedHypsDecided = true
	defer func() { PlantClosedHypsDecided = false }()
	if got := (&prover{}).opened([]*presburger.Formula{closed, open, goal}); len(got) != 3 {
		t.Errorf("planted (closed hypotheses kept): %d formulas, so this test cannot see it", len(got))
	}
}
