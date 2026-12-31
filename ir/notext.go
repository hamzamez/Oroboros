package ir

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TEXT IS THE LANGUAGE'S ON EVERY TARGET, AND ITS REPRESENTATION THE TARGET'S. String is a set wherever a header names it, as ∅ is, since a definition may take a text that is gone when the program is staged: a notation's
// is. What a target without texts cannot have is a value that is one, so that is asked of what is left, here, and not of the headers: of its parameters, its results and what its statements make. A constant that a dead
// program would say (`abandon`) is no value of its.

// TextsHeld refuses f where a value of it is a text and tg has none. PlantTextsAnywhere.
func TextsHeld(tg *emit.Target, name string, sig *core.Sig, f *Func) error {
	if _, ok := tg.Types["string"]; ok || f == nil || PlantTextsAnywhere {
		return nil
	}
	text := func(ty string) bool {
		for _, w := range strings.FieldsFunc(ty, func(r rune) bool { return strings.ContainsRune(" (),", r) }) {
			if w == "string" {
				return true
			}
		}
		return false
	}
	refuse := func(what string) error {
		return fmt.Errorf("%s: %s is a text, and target %s has none: a text may be read while compiling, as a notation's is, and be gone from the program", name, what, tg.Name)
	}
	for i, x := range f.Params {
		if text(f.Types[x]) {
			if sig != nil && i < len(sig.Params) && sig.Params[i].Name != "" {
				return refuse("its parameter " + core.ShowName(sig.Params[i].Name))
			}
			return refuse(fmt.Sprintf("its parameter %d", i+1))
		}
	}
	for _, ty := range f.Results {
		if text(ty) {
			return refuse("its result")
		}
	}
	var bad error
	f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			for _, v := range s.Res {
				if s.Op != OConst && text(f.Types[v]) && bad == nil {
					bad = refuse("a value it computes")
				}
			}
		}
	})
	return bad
}

// PlantTextsAnywhere lets a text through to a target that has none (TestANotationIsReadWhereNoTextIs).
var PlantTextsAnywhere bool
