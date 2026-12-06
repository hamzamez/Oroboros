package emit

import (
	"strings"
	"testing"

	"oroboros/core"
)

// A SCALAR RANGE IS A TYPE, AND IT HAS THREE EFFECTS THAT MUST STAY APART.
//
// `(sig sq ((n (int 0 1000))) int)` parses today and is then REFUSED — "n is
// int 0 1000, but int is required here" — because `core.ValueType`, which says
// what a range MEANS as opposed to how it is stored, was called at exactly one
// site: the table-read path. So the range language worked on array elements and
// nowhere else, and a scalar's range had to be spelled as a `where`.
// ADR 0019 names closing that as owed, and owed whichever option wins.
//
// The three effects, because conflating any two of them is a real bug shape:
//
//	(1) TYPE. `(int LO HI)` IS `int`. Nothing about the range changes what
//	    operations accept the value, so a declared range must be normalised
//	    wherever a declared type becomes a DEMAND on a term.
//
//	(2) PREMISE. `n : (int LO HI)` means `LO ≤ n ≤ HI`, which is exactly the
//	    conjunct `(and (<= LO n) (<= n HI))`. Since `where` is already read by
//	    the refinement layer, the interval layer and termination, the range
//	    becomes that conjunct and no analysis learns a new thing exists.
//
//	(3) REPRESENTATION. Which rung of ADR 0003's ladder the value is stored on.
//	    That is ADR 0019's and is NOT this change: a scalar is the host's word
//	    at every finite range, and only a table's element slot consults a width.
//
// Effect (1) without (2) would make the declaration decorative. Effect (1)
// bleeding into (3) is the one `ValueType` was written to prevent — a byte-
// ranged parameter must not narrow a counter that reads it, or the counter
// overflows at 255 while the language says integers do not.

// A RANGE IN THE RESULT POSITION IS THE DUAL, a guarantee: its test is
// TestARangedResultIsChecked in ensures_ir_test.go, where the IR decides it.

// sigOf reads a one-parameter signature THROUGH THE READER, which is the only
// producer of a signature with named parameters and therefore the only place a
// range's premise half can be desugared. Building a `core.Sig` literal here
// would test a path no program takes.
// AN EMPTY RANGE IS NOT A TYPE. `100..0` denotes ∅: no value inhabits it,
// so a parameter declared with one can never be called. It is a transposition
// typo, and it used to flow on as the string "int 100 0" and surface much later
// as "n is int 100 0, but int is required here" — a type mismatch reported
// against the wrong thing, at the wrong place, for the wrong reason.
func TestAnEmptyRangeIsRefusedWhereItIsWritten(t *testing.T) {
	if _, err := core.Read("fn f(n ∈ 100..0) (Int) { n }"); err == nil {
		t.Error("an empty range was accepted as a type")
	} else if !strings.Contains(err.Error(), "the set 100..0 is empty") {
		t.Errorf("the error does not name the range that is wrong: %v", err)
	}
	// The control: a single-point range is legal and must stay legal, or the
	// refusal above could be implemented as "lo must be less than hi".
	if _, err := core.Read("fn f(n ∈ 5..5) (Int) { n }"); err != nil {
		t.Errorf("a single-point range was refused: %v", err)
	}
}

func resultSigOf(t *testing.T, param, result string) *core.Sig {
	t.Helper()
	src := "fn sq(n ∈ " + param + ") (" + result + ") { n }"
	forms, err := core.Read(src)
	if err != nil {
		t.Fatalf("read sig %s -> %s: %v", param, result, err)
	}
	for _, f := range forms {
		if f.Sig != nil && f.Name == "sq" {
			return f.Sig
		}
	}
	t.Fatalf("read %s: no claim", src)
	return nil
}

func sigOf(t *testing.T, decl string) *core.Sig {
	t.Helper()
	src := "fn sq(n ∈ " + decl + ") (Int) { n }"
	forms, err := core.Read(src)
	if err != nil {
		t.Fatalf("read sig %s: %v", decl, err)
	}
	for _, f := range forms {
		if f.Sig != nil && f.Name == "sq" {
			return f.Sig
		}
	}
	t.Fatalf("read %s: no claim", src)
	return nil
}
