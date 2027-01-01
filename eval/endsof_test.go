package eval_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A DEFINITION'S LOOPS END WHERE ITS CLAIM IS PROVEN (onceends-2027-01-01), and so do their copies. Union-find's `find` rests on claims that a copy of it is staged without, so it ended where it is proven and in no program. And what a definition calls is not its
// own: `low` gives `walk` the one argument from which it ends, and a program that gives it another is told that it may not. PLANTED: each copy asked by itself; the loops of what is called kept with the caller's; a copy asked again what its definition did not prove.
func TestALoopEndsOnce(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	dir := t.TempDir()
	loops := func(name, src string) string {
		t.Helper()
		p := filepath.Join(dir, name+".oro")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		us, err := compileWith("go", p, "", "a", false, nil)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, u := range us {
			if strings.HasSuffix(u.Name, "main") {
				return fmt.Sprintf("%d of %d", u.Leg.Halts, u.Leg.Loops)
			}
		}
		t.Fatal("no main")
		return ""
	}
	const find = `use io
use os
use next/union
export fn main() {
    net = union.new(300)
    loop i = 0 invariant net.ok() { i >= 200 -> (); else -> { ignore(net.join(i, i + 1)); again(i + 1) } }
    io.print_int(net.find(len(os.Args()) mod 300))
}
`
	const other = `use io
use os
fn walk(a ∈ 0..100) (r ∈ 0..100) { loop x = a invariant 0 <= x && x <= 100 { x == 50 -> x; x > 50 -> again(x - 1); else -> again(if x == 7 { 7 } else { x + 1 }) } }
fn low(a ∈ 0..100) (r ∈ 0..100) { y = walk(50 + a % 2); loop i = 0, s = y invariant 0 <= s && s <= 100 { i >= a -> s; else -> again(i + 1, s * 7 % 100) } }
export fn main() { n = len(os.Args()) % 100; io.print_int(low(n) + walk(n)) }
`
	found, both := loops("find", find), loops("other", other)
	if a, b, _ := strings.Cut(found, " of "); a != b {
		t.Errorf("union-find's: %s loops are proven to end, and all are to be", found)
	}
	if a, b, _ := strings.Cut(both, " of "); a == b {
		t.Errorf("a walk that stays at 7 for ever: %s loops are proven to end", both)
	}
	eval.PlantEndsOfEachCopy = true
	if got := loops("find", find); got == found {
		t.Errorf("PlantEndsOfEachCopy: %s, and it is not seen", got)
	}
	eval.PlantEndsOfEachCopy = false
	eval.PlantEndsOfThoseItCalls = true
	if got := loops("other", other); got == both {
		t.Errorf("PlantEndsOfThoseItCalls: %s, and it is not seen", got)
	}
	eval.PlantEndsOfThoseItCalls = false
	sought := func() int {
		t.Setenv("ORO_CACHE_DIR", t.TempDir()) // where no compile before this one has left what it found
		was := ir.EndsSought.Get()
		loops("other", other)
		return ir.EndsSought.Get() - was
	}
	once := sought()
	eval.PlantEndsAskedOfACopyToo = true
	if again := sought(); once == 0 || again <= once {
		t.Errorf("PlantEndsAskedOfACopyToo: %d loops asked and %d with it, and it is not seen", once, again)
	}
	eval.PlantEndsAskedOfACopyToo = false
}
