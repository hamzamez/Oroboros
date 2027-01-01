package eval_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A QUESTION IS RUN BEFORE IT IS ASKED (runends-2027-01-01). Euclid's two cofactors rise and fall by turns, and that no number of the loop falls but the remainder is asked of the prover, which says no when it has tried all it has. One run has the values.
// So few are left to it, and the loops proven to end are the same. PLANTED: no run made.
func TestAQuestionIsRunFirst(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	dir := t.TempDir()
	sought := func(name, src string) (int, string) {
		t.Helper()
		t.Setenv("ORO_CACHE_DIR", t.TempDir()) // where no compile before this one has left what it found
		p := filepath.Join(dir, name+".oro")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		was := ir.QuestionsSought.Get()
		us, err := compileWith("go", p, "", "a", false, nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, u := range us {
			if strings.HasSuffix(u.Name, "main") {
				return ir.QuestionsSought.Get() - was, fmt.Sprintf("%d of %d", u.Leg.Halts, u.Leg.Loops)
			}
		}
		t.Fatal("no main")
		return 0, ""
	}
	const head = "use io\nuse os\nfn rest(y ∈ Nat, x ∈ 1..) (r ∈ Nat) ensure r < x { assert y / x * x <= y; y - y / x * x }\n"
	const turns = head + `fn f(a ∈ 0..1000, b ∈ 0..1000) (Int) {
    loop y = a, x = b, c = 0, d = 1 invariant 0 <= y && 0 <= x && 0 <= c && c <= 1000 && 0 <= d && d <= 1000 {
        x > 0 -> again(x, rest(y, x), d, (c * 7 + d) % 1000)
        else -> y + c
    }
}
export fn main() { n = len(os.Args()) % 1000; io.print_int(f(n, 1000 - n)) }
`
	few, ended := sought("turns", turns)
	if a, b, _ := strings.Cut(ended, " of "); a != b {
		t.Errorf("%s loops are proven to end, and all are to be", ended)
	}
	ir.PlantQuestionUnrun = true
	all, was := sought("turns", turns)
	ir.PlantQuestionUnrun = false
	if all < 2*few || was != ended {
		t.Errorf("PlantQuestionUnrun: %d sought and %d without it, %s loops and %s, and it is not seen", all, few, was, ended)
	}
}
