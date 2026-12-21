package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A CALLBACK'S CLAIM READS BACK (spec/ir.md §4), a lending variant's too, whose
// name has a '#' no identifier has (ADR 0171). Found by the check on
// examples/callbacks/visitor.oro, the corpus's first λ that writes a buffer
// under a claim with a name; the fault is the text it shipped with.
func TestACallbacksClaimReadsBack(t *testing.T) {
	read := func(ty string) (string, error) {
		ts, err := core.ReadRaw(TypeText(ty))
		if err != nil {
			return "", err
		}
		return typeOf(ts[0])
	}
	const plain, lend = "callback windows/winuser.WNDENUMPROC", "callback windows/winuser.WNDENUMPROC#lend"
	for _, ty := range []string{plain, lend} {
		if back, err := read(ty); err != nil || back != ty {
			t.Errorf("%q → %s → %q (%v)", ty, TypeText(ty), back, err)
		}
	}
	PlantCallbackNameBare = true
	_, err := read(lend)
	PlantCallbackNameBare = false
	if err == nil {
		t.Error("with the name bare the lending variant's claim should not read, the fault seen")
	}
	if _, err := typeOf(core.App(core.Name("callback"), core.Name("q"))); err == nil {
		t.Error("a claim's name is a string; a bare one is refused")
	}
}
