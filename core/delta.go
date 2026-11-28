package core

import (
	"fmt"
	"hash/fnv"
)

// AN UNFOLDING IS A FUNCTION OF ITS DEFINITION (delta-2026-11-28). δ replaces a
// definition's name by its body, and reduction takes the body to normal form
// where it finds the name, before any argument is known: nf(Defs[f]). A
// definition is closed, so that normal form reads no binder of the place it is
// unfolded at. It reads the environment, which one Normalize does not change but
// by additions that are functions of a term (a lifted λ named by its text, an
// instance by its sets), and one dynamic bit, noClaims, under which a call marks
// no claim of its own. So within one Normalize
//
//	nf(Defs[f]) = N(f, noClaims > 0)
//
// is tabulated. Before it, it was computed at every occurrence of the name, and a
// definition's own unfoldings again inside each: a definition n deep in calls,
// each callee named twice, was reduced 2ⁿ times. pe's 3,047 repeated unfoldings
// cost it 568,582 steps where 145,138 suffice.
//
// A HIT IS A COPY. Reducing again built a new term at every place, and the analyses
// key what they know of a place on its term (ir/require.go's marks, the checker's
// maps). A mark at two places is decided for both at once, so one shared term
// accepts nothing false that is known; the copy keeps what the consumers were
// written for, one term a place.

type deltaKey struct {
	name     string
	noClaims bool
}

// PlantDeltaUnshared unfolds afresh at every occurrence, as before.
var PlantDeltaUnshared bool

// PlantDeltaChecked reduces afresh at a hit too, and counts a normal form that
// differs from the table's (TestAnUnfoldingIsAFunctionOfItsDefinition).
var PlantDeltaChecked bool

// PlantDeltaNoClaims keys a definition without noClaims: a body reduced for a
// claim's copy, its calls unmarked, then stands for the program's
// (TestAnUnfoldingIsAFunctionOfItsDefinition).
var PlantDeltaNoClaims bool

// PlantDeltaShared returns the table's own term at a hit, one term at two places
// (TestAnUnfoldingIsACopy).
var PlantDeltaShared bool

var deltaHits, deltaDiffer int

// mostSteps is the most steps one Normalize has taken since MostSteps was asked.
var mostSteps int

// MostSteps is the most steps one Normalize has taken since the last call, for a
// test of what a reduction costs.
func MostSteps() int {
	n := mostSteps
	mostSteps = 0
	return n
}

// DeltaStats are the table's hits and, in the checked mode, those whose normal
// form differs, since the last call.
func DeltaStats() (hits, differ int) {
	hits, differ = deltaHits, deltaDiffer
	deltaHits, deltaDiffer = 0, 0
	return
}

// unfold is δ at name: its definition's normal form.
func (e *Env) unfold(name string, fuel *int) (*Term, error) {
	if PlantDeltaUnshared || e.delta == nil {
		return normalize(e.Defs[name], e, fuel)
	}
	k := deltaKey{name, e.noClaims > 0 && !PlantDeltaNoClaims}
	if nf, ok := e.delta[k]; ok {
		deltaHits++
		if PlantDeltaChecked {
			free := 1 << 40 // the comparison's steps are not the program's
			again, err := normalize(e.Defs[name], e, &free)
			if err != nil || alphaHash(again) != alphaHash(nf) {
				deltaDiffer++
			}
		}
		if PlantDeltaShared {
			return nf, nil
		}
		return rebuilt(nf), nil
	}
	nf, err := normalize(e.Defs[name], e, fuel)
	if err != nil {
		return nil, err
	}
	e.delta[k] = nf
	return rebuilt(nf), nil
}

// rebuilt is t with every application and abstraction a new term, as reduction
// builds them.
func rebuilt(t *Term) *Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	c := *t
	c.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		c.Kids[i] = rebuilt(k)
	}
	return &c
}

// alphaHash hashes t up to its binders' names and the names reduction invents.
func alphaHash(t *Term) uint64 {
	h := fnv.New64a()
	seen := map[string]int{}
	var walk func(t *Term)
	walk = func(t *Term) {
		if t == nil {
			return
		}
		fmt.Fprintf(h, "(%d ", t.Kind)
		switch t.Kind {
		case KName:
			if n := len(t.Name); n > 1 && t.Name[0] == '#' && t.Name[n-1] >= '0' && t.Name[n-1] <= '9' {
				if _, ok := seen[t.Name]; !ok {
					seen[t.Name] = len(seen)
				}
				fmt.Fprintf(h, "#%d", seen[t.Name])
			} else {
				h.Write([]byte(t.Name))
			}
		case KFn:
			fmt.Fprintf(h, "%d", len(t.Params))
		case KApp:
		default:
			h.Write([]byte(t.String()))
		}
		for _, k := range t.Kids {
			walk(k)
		}
		h.Write([]byte(")"))
	}
	walk(t)
	return h.Sum64()
}
