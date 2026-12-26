package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A TABLE HAS ONE NAME, WHOEVER ASKS FIRST. A file's name is cut out of its record three times, once to ask whether it is text, twice to make it text, and is one table by one rule. Its name was sought while another's was being found, and the guard was then of
// one table and the call under it of another: `nulfree(old)` did not follow under `if nulfree(old)`, in a search that asked Windows for its error and not in one that did not.
func TestATableHasOneNameWhoeverAsksFirst(t *testing.T) {
	files := map[string]string{"p.oro": `use llvm/str
use win/print
use windows/fileapi
fn end(t) { loop i = 0 { i >= len(t) -> i; t[i] == 0 -> i; else -> again(i + 1) } }
fn gone(from ∈ String) (Bool) where nulfree(from) { fileapi.DeleteFileA(from) != 0 }
export fn main() {
    var waiting := array { "" : _ ∈ 0..15 }
    k = loop i = 0, n = 1 { i >= n -> n; else -> {
        at = waiting[i]
        pat = "a" ++ at ++ "\\*"
        m = if !nulfree(pat) { n } else {
            (bad, r) = fileapi.search(pat, n, fn(acc, d) {
                name = d.cFileName[0:end(d.cFileName)]
                if !utf8_valid(name) { acc } else {
                    s = str.text(name)
                    old = "a" ++ at ++ s
                    case { acc < 16 && s == "x" -> { waiting[acc] := at ++ s; acc + 1 }; !nulfree(old) -> acc; gone(old) -> acc; else -> acc }
                }
            })
            if bad == 0 { r } else { n }
        }
        again(i + 1, m) } }
    print.print_int(k)
    0
}
`}
	if _, err := surfaceGen(t, "windows", files); err != nil {
		t.Errorf("what is known of a name's text is known of it: %v", err)
	}
	planting(t, []*bool{&ir.PlantCellCountedHalf, &ir.PlantTwinNamedOnce}, func() {
		if _, err := surfaceGen(t, "windows", files); err == nil {
			t.Error("with a table named by the first question, the claim still follows: this test cannot see the fault")
		}
	})
}
