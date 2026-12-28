package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A MAP'S CAPACITY IS A CLAIM ON ITS len (maps.md §6, hamza's B′). A map of
// capacity c is in {m ∈ Map(K, V) : len(m) <= c}, so an insert m[k ↦ v] stays
// in it when len(m) < c; S marks each insert with that claim (core/cell.go), and
// it is decided from four laws:
//   - a fresh map is empty, |dom m| = 0 at map(c);
//   - an insert adds at most one key, len(m) ≤ len(m′) ≤ len(m) + 1;
//   - Houdini's |dom m| ≤ v for a loop threading a map;
//   - a length is an atom of its subject, not split inside.
//
// THE PLANTED FAULT is the second's, ir.PlantInsertUnbounded, and the tally is refused. The other three's were the old
// compiler's and went with it; nothing plants those laws here.
//
// A program within its capacity builds and answers as on Go; one past it is
// refused on every target, where before Go grew the map and windows dropped
// the key.
func TestAMapsCapacityIsAClaimOnLen(t *testing.T) {
	planted.Beside(t)
	const tally = "use io\n\nfn look(m, k) { case m[k] { 'some(v) -> v; 'none -> 0 } }\n\n" +
		"export fn main() {\n    t = array { 3, 1, 4, 1, 5, 9, 2, 6, 5, 3, 5 }\n" +
		"    m = {\n        var m := map(16)\n        loop i = 0 {\n            i >= len(t) -> m\n" +
		"            else -> { c = look(m, t[i]); m[t[i]] := if 0 <= c && c < 1000000 { c + 1 } else { c }; again(i + 1) }\n" +
		"        }\n    }\n    io.print_int(len(m))\n    io.print_int(look(m, 5))\n}\n"
	const three = "use io\n\nexport fn main() {\n    var m := map(8)\n    m[42] := 1\n    m[7] := 2\n    m[42] := 3\n    io.print_int(len(m))\n}\n"
	for _, target := range []string{"go", "windows"} {
		for what, c := range map[string]struct{ src, want string }{"the tally": {tally, "7 3"}, "three inserts": {three, "2"}} {
			out, err := buildAndRun(t, c.src, target, "")
			if err != nil || strings.Join(strings.Fields(out), " ") != c.want {
				t.Errorf("%s, %s: %q, %v; want %s", target, what, out, err, c.want)
			}
		}
	}
	over := map[string]string{
		"nine keys into map(8)": "use io\n\nexport fn main() {\n    m = {\n        var m := map(8)\n" +
			"        loop i = 0 { i >= 9 -> m; else -> { m[i] := i; again(i + 1) } }\n    }\n    io.print_int(len(m))\n}\n",
		"a count past the capacity": "use io\n\nfn fill(n ∈ 0..100) {\n    var m := map(8)\n" +
			"    loop i = 0 { i >= n -> len(m); else -> { m[i] := i; again(i + 1) } }\n}\n\n" +
			"export fn main() {\n    loop r = 0 { r >= 20 -> (); else -> { io.print_int(fill(r)); again(r + 1) } }\n}\n",
	}
	for _, target := range []string{"go", "windows"} {
		for what, src := range over {
			_, err := buildAndRunNoExec(t, src, target)
			if err == nil || !strings.Contains(err.Error(), core.MapCapacityDef) {
				t.Errorf("%s, %s: want it refused for the map's capacity, got %v", target, what, err)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantInsertUnbounded = true
	_, err := buildAndRunNoExec(t, tally, "go")
	ir.PlantInsertUnbounded = false
	if err == nil || !strings.Contains(err.Error(), core.MapCapacityDef) {
		t.Errorf("with an insert's length bounded by nothing the tally should be refused for the map's capacity, got %v", err)
	}
}
