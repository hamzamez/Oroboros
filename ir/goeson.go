package ir

import "github.com/hamzamez/oroboros/tally"

// AN INNER LOOP GOES ON FROM WHERE IT WAS (ADR 0294, step 1; loops-2026-12-25).
//
// A loop's invariant is found by climbing: from its first values, round after round, widened, until a round gives nothing new. Each round evaluates the body, and a loop in it climbed from nothing each time, so d loops one in another cost about R^d evaluations of the innermost: 389,340
// at six deep. But the outer loop's rounds only grow, and what the inner loop found in one is most of what it finds in the next. So while an outer loop climbs, an inner one starts from its first values joined with where it stood in the outer's last round (Amato and Scozzari, Localizing
// widening and narrowing, SAS 2013), and once the outer's climb is over, each inner loop is searched from nothing again, as it always was.
//
// WHY IT IS RIGHT. Let R(y) = init ⊔ F(y) be a loop's round in one state of what is outside it, f the program's own step, f(γ(y)) ⊆ γ(R(y)). A climb ends only at a y with R(y) ⊑ y, whatever it started from, and then f(γ(y)) ⊆ γ(y), so γ(y) holds every value the loop's variables take (Tarski 1955). Nothing is
// asked of the start, nor of F that it be monotone; what is asked is the round that gives nothing new, made here and now: a place where the loop stood is an invariant of that state and not of this one. PlantGoesOnBelieved takes it for one.
//
// WHY IT SAYS AS MUCH. After the outer's climb nothing is left of where the inner loops stood. So the body's facts are the function of the outer's invariant that they were, and only that invariant could be another: where the outer's climb ends, widening being neither monotone nor blind to the order of its steps. Two things keep it. An inner
// loop does all it did, in each round: it descends, and its trips bound its variables. Where it did not, in a first form, that saved half the evaluations again, a variable that an outer arm hands on unchanged kept an end that no descent takes back (PlantClimbsRoughly). And it goes on from the end of its descent, not from the
// climb's, so an end it had passed and come back from is not where it starts. That no fact is then wider is no theorem: every fact of the corpus was compared (TestAnInnerLoopGoesOn compares some).
//
// WHAT IT COSTS. A climb is as long as its chain, over all the outer's rounds together, and what remains is the evaluations past the climb, one or two of each loop. Two things would undo it: evaluating again a body that stands evaluated under the same facts, which the table of bodies answers elsewhere and `eval` here, since a body
// with loops in it is a function of where they stood too and is not tabulated during a climb; and asking the invariants the last decision found (heads.go), each of another state.

// PlantInnerFromNothing has an inner loop climb from its first values in each round of the outer's, as before (TestLoopsInsideLoopsAreNotAPower).
var PlantInnerFromNothing bool

// PlantGoesOnBelieved takes where an inner loop stood for its invariant, with no round that asks it (TestAnInnerLoopsLastPlaceIsAsked).
var PlantGoesOnBelieved bool

// PlantClimbsRoughly has an inner loop neither descend nor bound its variables by its trips while the outer climbs, the first form (TestAnInnerLoopDescendsInAClimb).
var PlantClimbsRoughly bool

// BodiesMade counts the evaluations of loops' bodies, for a test.
var BodiesMade tally.N

// climb notes that a loop is about to climb, unless its invariant is found, and gives whether one outside it is climbing. The outermost to climb forgets where the loops inside it stood, so that what it finds is a function of what it is given.
func (a *intervals) climb(found bool) bool {
	outer := a.climbing
	if !outer && !found && !PlantInnerFromNothing {
		a.climbing, a.stood = true, map[*Stmt][]fact{}
	}
	return outer
}

// goesOnFrom is where s starts when it has been climbed before in the climb outside it, nil when it has not.
func (a *intervals) goesOnFrom(s *Stmt, init []fact) []fact {
	was := a.stood[s]
	if !a.climbing || was == nil {
		return nil
	}
	return joinAll(append([]fact(nil), init...), true, was)
}

// standsAt notes where s ended.
func (a *intervals) standsAt(s *Stmt, cur []fact) {
	if a.climbing {
		a.stood[s] = append([]fact(nil), cur...)
	}
}
