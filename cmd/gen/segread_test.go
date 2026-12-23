package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// THE VIEW IS THE HOST'S TEXT, and no copy is made: the planted copy is the text as it was.
func TestASegmentAHostReadsIsNoCopy(t *testing.T) {
	planted.Beside(t)
	const src = `use go/bytes
export fn n(t ∈ Array(0..255)) (Int) where len(t) >= 10 { bytes.Count(t[2:10], array { 97 }) }
`
	text := func() string {
		out, err := onGo(t, src)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if out := text(); !strings.Contains(out, "[2:10]") {
		t.Errorf("the part is Go's slice:\n%s", out)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantSegmentReadCopied = true
	out := text()
	emit.PlantSegmentReadCopied = false
	if strings.Contains(out, "[2:10]") || !strings.Contains(out, "make(") {
		t.Errorf("copied, the part is a table made here:\n%s", out)
	}
}
