package ir

import (
	"fmt"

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

func buildDoubleCallee(tg *emit.Target, fn, name string) (*Func, error) {
	inst, err := emit.DoubleFunc(tg, fn)
	if err != nil {
		return nil, err
	}
	f, err := Lower(tg, name, inst.Sig, inst.Term, Options{Decided: true})
	if err != nil {
		return nil, fmt.Errorf("the double word's %s as a function: %v", fn, err)
	}
	// FUSION (ADR 0082 item 3), as an entry has it before its decision: every `mod B` of the theory is U's residue map
	Fuse(tg, f)
	leg := DecideExpanded(tg, f, false)
	if leg, err = afterRung(tg, f, name, inst.Sig, false, leg, func(Note) {}); err != nil {
		return nil, err
	}
	if err := leg.Refusal(name, tg); err != nil {
		return nil, fmt.Errorf("the double word's %s is not decided under its digits' set: %v", fn, err)
	}
	return f, nil
}
