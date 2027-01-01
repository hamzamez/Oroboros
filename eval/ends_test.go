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

// A LOOP'S END IS A CLAIM (ends-2027-01-01): where the intervals see no number of a loop fall, the prover is asked, with what the program claims. Euclid's remainder written as his division gives it, two numbers of which each falls where the other stays, and a
// number that falls by a remainder less where another rises. And three loops that do not end, or not for a reason anyone gives, are still not proven to. PLANTED: nobody asked; a number that rises on another edge taken; one with no least value taken.
func TestALoopsEndIsAClaim(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	dir := t.TempDir()
	loops := func(body string) string {
		t.Helper()
		p := filepath.Join(dir, "p.oro")
		src := "use io\nuse os\nfn rest(y ∈ Nat, x ∈ 1..) (r ∈ Nat) ensure r < x { assert y / x * x <= y; y - y / x * x }\nfn f(a ∈ Nat, b ∈ Nat) (Int) {\n    " + body +
			"\n}\nexport fn main() { n = len(os.Args()); io.print_int(f(n * 77, n * 35)) }\n"
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		us, err := compileWith("go", p, "", "a", false, nil)
		if err != nil {
			t.Fatalf("%s: %v", body, err)
		}
		for _, u := range us {
			if strings.HasSuffix(u.Name, "main") {
				return fmt.Sprintf("%d of %d", u.Leg.Halts, u.Leg.Loops)
			}
		}
		t.Fatal("no main")
		return ""
	}
	const (
		euclid = "loop x = a, y = b invariant 0 <= x && 0 <= y { x <= 0 -> y; else -> again(rest(y, x), x) }"
		two    = "loop x = a, y = b invariant 0 <= x && 0 <= y { x == 0 || y == 0 -> x + y; x > y -> again(rest(x, y), y); else -> again(x, rest(y, x)) }"
		lex    = "loop x = a, y = 0 invariant 0 <= x && 0 <= y && y <= 1000 { x <= 0 -> y; y > 0 -> again(x, rest(a, y)); else -> again(rest(b, x), 1000) }"
		turns  = "loop x = a, y = b invariant 0 <= x && 0 <= y { x == 7 && y == 7 -> y; x > 9 -> again(rest(b, x), y + 5); y > 0 -> again(x + 5, rest(a, y)); else -> x }" // each falls where the other rises
		down   = "loop x = a, y = b invariant 0 <= y && x <= a { x == 7 -> y; else -> again(x - 1 - rest(y, 3), y) }"                                                      // no least value: past 7 it goes on
		rising = "loop x = 0, y = b invariant 0 <= x && x <= 100 && 0 <= y { x >= 100 -> y; else -> again(100 - rest(y, 100 - x), y) }"
		above  = "loop x = 0, y = b invariant 0 <= x && 0 <= y { x == 7 -> y; else -> again(x + 1 + rest(y, 3), y) }"                           // it rises past 7 and has no end
		equal  = "loop x = a, y = b invariant 0 <= x && 0 <= y { x == 7 -> y; else -> again(rest(x, x + 1) + (if y > 3 { 0 } else { 0 }), y) }" // rest(x, x + 1) is x
	)
	for _, c := range []struct{ body, want string }{{euclid, "1 of 1"}, {two, "1 of 1"}, {lex, "1 of 1"}, {turns, "0 of 1"}, {down, "0 of 1"}, {equal, "0 of 1"}, {rising, "1 of 1"}, {above, "0 of 1"}} {
		if got := loops(c.body); got != c.want {
			t.Errorf("%s: %s loops are proven to end, and are to be %s", c.body, got, c.want)
		}
	}
	for _, c := range []struct {
		name  string
		p     *bool
		body  string
		wrong string
	}{{"PlantEndsUnasked", &ir.PlantEndsUnasked, euclid, "0 of 1"}, {"PlantRiseForgotten", &ir.PlantRiseForgotten, turns, "1 of 1"}, {"PlantFloorUnasked", &ir.PlantFloorUnasked, down, "1 of 1"},
		{"PlantRisingUnasked", &ir.PlantRisingUnasked, rising, "0 of 1"}, {"PlantCeilingUnread", &ir.PlantCeilingUnread, above, "1 of 1"}} {
		*c.p = true
		if got := loops(c.body); got != c.wrong {
			t.Errorf("%s: %s, and it is not seen", c.name, got)
		}
		*c.p = false
	}
}
