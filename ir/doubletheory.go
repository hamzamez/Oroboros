package ir

import (
	"fmt"

	"oroboros/core"
	"oroboros/emit"
)

// THE DOUBLE WORD'S THEORY AS PROGRAM FUNCTIONS (iota-research §3.1): each operation of emit/double.oro an instance on the
// target, lowered, decided under its digits' set and taken through the stages an entry takes after its rung, as K(ℕ*)'s are
// (natCallee). Inside an instance E's kernel, the product of two digits read back by a shift, is the printer's.

// doublePrefix names the theory's instances among a program's functions.
const doublePrefix = "dbl."

// DoubleCallee is the theory's operation fn as a program function on tg, built and registered once: its name.
func DoubleCallee(tg *emit.Target, fn string) (string, error) {
	name := doublePrefix + fn
	k := calleeKey{name, false}
	reg := regOf(tg)
	calleeMu.Lock()
	defer calleeMu.Unlock()
	if _, ok := reg.callees[k]; ok {
		return name, nil
	}
	if err := reg.calleeEr[k]; err != nil {
		return "", err
	}
	f, err := buildDoubleCallee(tg, fn, name)
	if err != nil {
		reg.calleeEr[k] = err
		return "", err
	}
	reg.callees[k] = f
	registerProgramFunc(tg, f)
	return name, nil
}

// doubleCallee is the built instance, for a test.
func doubleCallee(tg *emit.Target, fn string) (*Func, error) {
	name, err := DoubleCallee(tg, fn)
	if err != nil {
		return nil, err
	}
	calleeMu.Lock()
	defer calleeMu.Unlock()
	return regOf(tg).callees[calleeKey{name, false}], nil
}

// StageEntry stages the definition name of a resolved module as an entry point, the IR function irName: the evaluator's
// (docs/spec/eval.md), which registers it, since ir cannot import it. Unset, a theory's instance is the old reducer's.
var StageEntry func(tg *emit.Target, r *core.Resolved, name, irName string) (*Func, error)

// PlantTheoryByReducer builds a theory's instance by the old reducer though the evaluator is registered.
var PlantTheoryByReducer bool

// theoryEntry is the name an instance's entry point is given in its module.
const theoryEntry = "#instance"

func buildDoubleCallee(tg *emit.Target, fn, name string) (*Func, error) {
	var f *Func
	var sig *core.Sig
	var err error
	if StageEntry != nil && !PlantTheoryByReducer {
		// AN INSTANCE IS ITS THEORY MODULE'S ENTRY POINT (step 5(e2)): the evaluator stages λx̄. fn pre x̄ under its digits' sets,
		// its results' sets decided as claims, the constants its static arguments
		r, t, s, e := emit.DoubleEntry(tg, fn)
		if e != nil {
			return nil, e
		}
		r.Defs[theoryEntry], r.Sigs[theoryEntry], sig = t, s, s
		if f, err = StageEntry(tg, r, theoryEntry, name); err != nil {
			return nil, fmt.Errorf("the double word's %s as a function: %v", fn, err)
		}
		// its lines' claims (ADR 0204), the results' sets among them, decided under the digits' sets and erased, as Complete
		// has them: CheckAgainstSig's work on the old path
		if err = decideClaims(tg, f, false); err != nil {
			return nil, fmt.Errorf("the double word's %s does not check: %v", fn, err)
		}
	} else {
		inst, e := emit.DoubleFunc(tg, fn)
		if e != nil {
			return nil, e
		}
		if f, err = Lower(tg, name, inst.Sig, inst.Term, Options{Decided: true}); err != nil {
			return nil, fmt.Errorf("the double word's %s as a function: %v", fn, err)
		}
		sig = inst.Sig
	}
	// FUSION (ADR 0082 item 3), as an entry has it before its decision: every `mod B` of the theory is U's residue map
	Fuse(tg, f)
	leg := DecideExpanded(tg, f, false)
	if leg, err = afterRung(tg, f, name, sig, false, leg, func(Note) {}); err != nil {
		return nil, err
	}
	if err := leg.Refusal(name, tg); err != nil {
		return nil, fmt.Errorf("the double word's %s is not decided under its digits' set: %v", fn, err)
	}
	return f, nil
}

// DoubleInstance is the theory's operation fn on tg as built, for the evaluator's test that its staging agrees with the
// old reducer's.
func DoubleInstance(tg *emit.Target, fn string) (*Func, error) { return doubleCallee(tg, fn) }
