//go:build windows

package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A GUARD IS NO READ OF A TABLE (outlinedlen-2027-01-01, a wrong answer): the arguments are given back once their number is taken, and `m < 9` is asked of that number in a loop after. What the guard shows is a fact about the table, by its name; the loop's function took the
// table for that name alone, and read its length out of memory given back. PLANTED: a fact counts as a read again, which W11, asked after the blocks leave their functions, refuses; and without that question too, the rows are wrong.
func TestAGuardIsNoReadOfATable(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	const src = `use io
use os
fn row(a ∈ Array(0..2^62), y ∈ 0..2^62, n ∈ 0..10) () where n <= len(a) {
    var o := array { 0 : j ∈ 0..9 }
    c = loop i = 0, k = 0 {
        i >= n -> k
        else -> { t = a[i] * y + o[i] + k; io.print_int(i); o[i] := t & (2^64 - 1); again(i + 1, t >> 64) }
    }
    loop i = 0 { i >= n -> (); else -> { io.print_line(decimal(o[i])); again(i + 1) } }
    io.print_line(decimal(c))
}
export fn main() {
    t = array { 5, 4611686018427387904, 7, 1, 3, 4611686018427387903, 0, 1, 1, 12 }
    m = len(os.Args())
    a = array { if m < 9 { t[i] } else { 0 } : i ∈ 0..9 }
    loop n = 0 { n >= 3 -> (); else -> { row(a, n * 2000000000000000000 + n, 8 + n); again(n + 1) } }
}
`
	const want = "0 1 2 3 4 5 6 7 0 0 0 0 0 0 0 0 0 0 1 2 3 4 5 6 7 8 10000000000000000005 4611686018427387904 14500000000000000007 2000000000000000001 6000000000000000003 2611686018427387903 500000000000000000 2000000000000000001 2000000000000000001 0 0 1 2 3 4 5 6 7 8 9 1553255926290448394 9223372036854775809 10553255926290448398 4000000000000000003 12000000000000000006 5223372036854775806 1000000000000000000 4000000000000000002 4000000000000000002 11106511852580896792 2"
	for _, target := range bothWindows {
		got, err := ran(t, target, src, "", "")
		if err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %v\n%q\nand it is to be\n%q", target, err, got, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPiReadsStorage = true
	defer func() { ir.PlantPiReadsStorage = false }()
	// a build compiles a second way where the first is refused, so the first is asked alone
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := gen.Run(gen.Options{Target: "windows", Name: "t", Package: "main", Out: filepath.Join(t.TempDir(), "t.ll"), Targets: "../../targets", Path: "../../lib", Src: p}); err == nil || !strings.Contains(err.Error(), "is used after it is released") {
		t.Errorf("planted: a table read after its release, and %v", err)
	}
	ir.PlantReleasesUnasked = true
	defer func() { ir.PlantReleasesUnasked = false }()
	if got, err := ran(t, "windows", src, "", ""); err != nil || strings.Join(strings.Fields(got), " ") == want {
		t.Errorf("planted, and not asked: %v, %q is right", err, got)
	}
}
