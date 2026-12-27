package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TEXT OF A TABLE MADE IN A ROUND, KEPT IN A TABLE THAT OUTLIVES THE ROUND (ir/segtab.go, textOutlived; wintext-2026-12-27): windows held the table as places in the round's text, so a word kept from an earlier
// round was read in the text of the present one, and one read after the loop was refused by W11. Go, the browser and windows answer alike.
func TestAWordOfARoundsTextIsKept(t *testing.T) {
	planted.Beside(t)
	const head = "use io\nuse time\nexport fn main() {\n    n = if time.unix() > 1000 { 1 } else { 7 }\n    var line := array { \"\" : _ ∈ 0..9 }\n"
	const kept = "line[i] := ascii(array { 65 + i + k : k ∈ 0..3 }, 0, 4)"
	after := head + "    loop i = 0 { i < 10 -> { " + kept + "; again(i + 1) }; else -> () }\n    io.print_line(line[n])\n}\n"
	within := head + "    loop i = 0 { i < 10 -> { " + kept + "; if i > n { ignore(io.print_line(line[i - n])) } else { () }; again(i + 1) }; else -> () }\n}\n"
	for _, c := range []struct{ src, want string }{{after, "BCDE"}, {within, "BCDE CDEF DEFG EFGH FGHI GHIJ HIJK IJKL"}} {
		for _, target := range []string{"go", "browser", "windows"} {
			if got, err := runOn(t, c.src, target); err != nil || got != c.want {
				t.Errorf("%s: %q, %v, want %q", target, got, err, c.want)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantSegmentTextOutlived = true
	defer func() { ir.PlantSegmentTextOutlived = false }()
	if got, err := runOn(t, within, "windows"); err != nil || got == "BCDE CDEF DEFG EFGH FGHI GHIJ HIJK IJKL" {
		t.Errorf("PlantSegmentTextOutlived: a word is read in its own text, %q, %v", got, err)
	}
	if _, err := runOn(t, after, "windows"); err == nil || !strings.Contains(err.Error(), "W11") {
		t.Errorf("PlantSegmentTextOutlived: read after the loop, want W11's refusal, got %v", err)
	}
}
