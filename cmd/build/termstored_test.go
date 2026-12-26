package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TestATermReadBackBringsItsOwn: a storage term's function is kept on the disk, and names the terms it calls: a map's growth makes storage. A process that read it back had built none of them, and a program with a map was
// refused, "term.lang.allocate is not a primitive of target windows" (modular-2026-12-26).
func TestATermReadBackBringsItsOwn(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	const src = "use io\n\nfn run(n ∈ 0..16) {\n    m = map { 1 : (2, 3), 4 : (5, 6) }\n" +
		"    case m[n] { 'some(p) -> { (a, b) = p; a * b }; 'none -> 0 }\n}\n\n" +
		"export fn main() { loop i = 0 { i >= 6 -> (); else -> { io.print_int(run(i)); again(i + 1) } } }\n"
	for _, how := range []string{"built", "read back"} {
		if got, ok := answeredOn(t, src, "0 6 0 0 30 0", "windows"); !ok {
			t.Errorf("%s: %s", how, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTermCalledUnbuilt = true
	defer func() { ir.PlantTermCalledUnbuilt = false }()
	_, _ = answeredOn(t, src, "", "windows") // kept under the fault's own key, and read back by the next
	if got, ok := answeredOn(t, src, "!is not a primitive", "windows"); !ok {
		t.Errorf("with the terms a term calls left unbuilt: %s", strings.TrimSpace(got))
	}
}
