package build

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE OF ZEROS IS GIVEN TO BE FILLED (the book's finding 418): `0.0` by a rule is the host's zeroed memory with no store, and was held to numbers a second time, after the host had written there. What the host
// left is still read by the one door.
func TestATableOfZerosIsGivenToBeFilled(t *testing.T) {
	planted.Beside(t)
	const zeros = "var a := array { 0.0 : _ ∈ 0..2 }\nheld.thirds(a, 3)\ncase num.numbers(num.F32, a) { 'some(b) -> { io.print_line(double.decimal(b[0])); io.print_line(double.decimal(b[2])) }; 'none -> io.print_line(\"none\") }"
	for _, target := range []string{"windows", "windows32"} {
		if got := ctableRun(t, target, "", zeros); got != "-0.25\n0.25" {
			t.Errorf("%s: want -0.25 and 0.25, got\n%s", target, got)
		}
	}
	const read = "var a := array { 0.0 : _ ∈ 0..2 }\nheld.thirds(a, 3)\nif a[1] < 0.5 { io.print_int(1) } else { io.print_int(2) }"
	if got := ctableRun(t, "windows", "", read); !strings.HasPrefix(got, "refused") || !strings.Contains(got, "is no number until it is read as one") {
		t.Errorf("read as a number: want a refusal, got\n%s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantZerosClaimedTwice = true
	if got := ctableRun(t, "windows", "", zeros); !strings.HasPrefix(got, "refused") {
		t.Errorf("PlantZerosClaimedTwice: want the refusal as before, got\n%s", got)
	}
	ir.PlantZerosClaimedTwice = false
}

// WHAT A TABLE FOR C IS REFUSED FOR IS SAID WITH WHAT TO WRITE (the book's findings 419 to 421), and what it says to write is taken.
func TestWhatATableForCIsToldToWrite(t *testing.T) {
	planted.Beside(t)
	asked := []struct {
		body, says, untold string
		plant              *bool
		mended, prints     string
	}{
		{"var a := array { 0 : _ ∈ 0..2 }\nheld.thirds(a, 3)\nio.print_line(double.decimal(a[2]))", "which may be NaN or an infinity and is no number until it is read as one", "F64 is required here", &ir.PlantHostEntrySaidByKind,
			"var a := array { 0 : _ ∈ 0..2 }\nheld.thirds(a, 3)\nshow(a[2])", "0.25"},
		{"show(held.weigh(array { 0.1, 0, 0 }, 3))", "or `round(num.F32, 0.1)` in a table given where the host reads llvm.float", "round it, `round(F64, 0.1)`", &ir.PlantTenthToldOneWay,
			"show(held.weigh(array { round(num.F32, 0.1), 0, 0 }, 3))", "0.10000000149011612"},
		{"var a := array { 0.0 : _ ∈ 0..2 }\nheld.thirds(a, 3)\nif a[1] < 2 { io.print_int(1) } else { io.print_int(2) }", "each a number once `num.of_double` has read it", "is Array(Int), but Array(llvm.float) is required here", &ir.PlantWholeTableUntold,
			"var a := array { 0.0 : _ ∈ 0..2 }\nheld.thirds(a, 3)\ncase num.of_double(a[1]) { 'some(x) -> { if x < 2 { io.print_int(1) } else { io.print_int(2) } }; 'none -> io.print_int(3) }", "1"},
		{"var m := array { 0 : _ ∈ 0..2 }\nm[k mod 3] := 5\nshow(held.weigh(m, 3))", "`array { round(num.F32, m[i]) : i ∈ 0..len(m) - 1 }`", "is Array(Int), but Array(llvm.float) is required here", &ir.PlantWholeTableUntold,
			"var m := array { 0 : _ ∈ 0..2 }\nm[k mod 3] := 5\nshow(held.weigh(array { round(num.F32, m[i]) : i ∈ 0..len(m) - 1 }, 3))", "10"},
	}
	for _, c := range asked {
		got := ctableRun(t, "windows", "", c.body)
		if strings.Contains(got, "thirds(") { // by its name, and not by the call that wrote it
			t.Errorf("%s\nnames the table by the call: %s", c.body, got)
		}
		if !strings.HasPrefix(got, "refused") || !strings.Contains(got, c.says) || !strings.Contains(got, "line ") || strings.Contains(got, "does not verify") {
			t.Errorf("%s\nwant a refusal with a line that says %q, got\n%s", c.body, c.says, got)
		}
		if got := ctableRun(t, "windows", "", c.mended); got != c.prints {
			t.Errorf("as it was told:\n%s\nwant %s, got\n%s", c.mended, c.prints, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range asked {
		*c.plant = true
		if got := ctableRun(t, "windows", "", c.body); strings.Contains(got, c.says) || !strings.Contains(got, c.untold) {
			t.Errorf("%s\nwith the fault, want %q and not the advice, got\n%s", c.body, c.untold, got)
		}
		*c.plant = false
	}
}

// WHAT IS SAID OF A TABLE THE HOST FILLED IS SAID ONCE, BY THE TABLE'S NAME: the call that wrote it named it, and what the verifier found of the function left without what was refused was said after the refusal
// (the book's finding 419).
func TestATableTheHostFilledIsSaidOfOnce(t *testing.T) {
	planted.Beside(t)
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "held"), 0o755)
	os.WriteFile(filepath.Join(dir, "held", "windows.oro"), []byte(strings.NewReplacer("TARGET", "windows", "MORE", "").Replace(ctableHeld)), 0o644)
	src := filepath.Join(dir, "p.oro")
	os.WriteFile(src, []byte("use held\nuse io\nuse double\nexport fn main() () {\nvar a := array { 0.0 : _ ∈ 0..2 }\nheld.thirds(a, 3)\nio.print_line(double.decimal(a[2]))\n}\n"), 0o644)
	said := func() []string {
		err := gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: src, Target: "windows", Name: "p", Package: "gauntlet", Out: filepath.Join(dir, "p.ll")})
		var r *eval.Refused
		if !errors.As(err, &r) {
			t.Fatalf("want a refusal, got %v", err)
		}
		return append([]string{err.Error()}, r.Others()...)
	}
	if got := said(); len(got) != 1 || !strings.Contains(got[0], "a[2] is the host's llvm.float") {
		t.Errorf("want one refusal, of a[2], got\n%s", strings.Join(got, "\n"))
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantVerifierAmongOthers = true
	if got := said(); len(got) != 2 || !strings.Contains(got[1], "does not verify") {
		t.Errorf("PlantVerifierAmongOthers: want the verifier's words too, got\n%s", strings.Join(got, "\n"))
	}
	eval.PlantVerifierAmongOthers = false
	eval.PlantTableNamedByItsCall = true
	if got := said(); !strings.Contains(got[0], "thirds(") {
		t.Errorf("PlantTableNamedByItsCall: want the call's name, got\n%s", got[0])
	}
	eval.PlantTableNamedByItsCall = false
}
