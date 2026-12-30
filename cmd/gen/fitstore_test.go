package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHETHER AN OPERATION FITS ITS WORD IS ASKED ONCE A MACHINE (ir/fitstore.go): the program compiled again reads the answers, those that are no among them, and is the same text. FAULT: they are asked again.
func TestAnAnswerToAFitIsStored(t *testing.T) {
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	was := ir.NoCache
	ir.NoCache = false
	defer func() { ir.NoCache = was }()
	read := func(src string) (string, int) {
		t.Helper()
		n := ir.FitsRead.Get()
		text, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return text, ir.FitsRead.Get() - n
	}
	const (
		yes = "export fn f(a ∈ 0..2^63-1, b ∈ 0..2^63-1, c ∈ 0..2^63-1) (0..1000) where a + b - c <= 1000 && a + b - c >= 0 { a - c + b }"
		no  = "export fn f(q ∈ 0..2) (Int) { (q + 1) * 10^15 * 10^15 }"
	)
	for _, src := range []string{yes, no} {
		first, n := read(src)
		again, m := read(src)
		if n != 0 || m == 0 || first != again {
			t.Errorf("read %d rounds of answers and then %d, the texts the same %v: want none, some and true\n%s", n, m, first == again, src)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantFitsForgotten = true
	defer func() { ir.PlantFitsForgotten = false }()
	read(yes)
	if _, m := read(yes); m != 0 {
		t.Errorf("forgotten, %d rounds of answers are read: the test cannot fail", m)
	}
}
