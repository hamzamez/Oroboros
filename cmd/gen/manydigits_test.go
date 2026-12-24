package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A BOUND OF MANY DIGITS IS SAID BY ITS SIZE, and a process by its name (the book's finding 362): the product of a hundred factors of 10⁹ was refused with an end of nine hundred digits, twice over, of
// `gen-worker`, a name nobody wrote.
func TestABoundOfManyDigits(t *testing.T) {
	const src = `use io
set Job = 'add(0..100) ∪ 'stop
fn worker(to ∈ Address(Int)) () receive Job {
    loop {
        receive {
            'add(k) -> { n = loop i = k, s = 1 { i == 0 -> s; else -> again(i - 1, s * 1000000007) }; send(to, n); again() }
            'stop -> ()
        }
    }
}
export fn main() () receive Int { w = start(worker(self)); send(w, 'add(9)); receive { n -> ignore(io.print_int(n)) } }
`
	said := func() string {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err == nil {
			t.Fatal("want it refused: the product is past every word")
		}
		return err.Error()
	}
	if got := said(); !strings.Contains(got, "about 2^") || !strings.Contains(got, "worker: 1 of 2") || strings.Contains(got, "-worker") {
		t.Errorf("%.400s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantEndInFull = true
	got := said()
	ir.PlantEndInFull = false
	if strings.Contains(got, "about 2^") {
		t.Error("PlantEndInFull: the end is said by its size all the same")
	}
	eval.PlantExportsNamesAlone = true
	got = said()
	eval.PlantExportsNamesAlone = false
	if !strings.Contains(got, "-worker") {
		t.Errorf("PlantExportsNamesAlone: %.200s", got)
	}
}
