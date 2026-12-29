package build

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT BOTH ARMS KNOW OF A VALUE IS KNOWN PAST THE CONDITIONAL (ir/pastarms.go), and nothing of a loop's round is of the next. The other two faults are ir's TestWhatBothArmsKnowIsTrue.
func TestWhatBothArmsKnowStays(t *testing.T) {
	planted.Beside(t)
	// the size of a table that grows, by a name: how large it is had to be known on Windows, where a table's bytes are counted in the word
	const named = `use io
use os
export fn main() () {
    var t := array { 0 : _ ∈ 0..15 }
    var s := 0
    a = len(os.Args()) + 40
    loop more = true { !more -> (); else -> {
        m = s
        if m >= len(t) {
            if m > 2^29 { abandon("many") } else { () }
            var longer := array { if i < m { t[i] } else { 0 } : i ∈ 0..2 * m + 15 }
            t := longer
        } else { () }
        t[m] := 7
        s := m + 1
        again(len(t) < a) } }
    io.print_int(len(alloc(array { t[k] : k ∈ 0..s - 1 })))
}
`
	const guard = `use io
use os
export fn main() () {
    n = len(os.Args()) * 50
    if n > 30 { io.print_line("large"); abandon("large") } else { () }
    io.print_int(n)
}
`
	const two = `use io
use os
export fn main() () {
    n = len(os.Args())
    var w := 0
    if n >= 10 { if n > 2^20 { abandon("many") } else { () }; w := 1 } else { () }
    if n < 10 { io.print_line("few") } else { io.print_line("some") }
    io.print_int(w)
}
`
	// the borrow of a subtraction is 0 in the first round
	const borrow = `use io
use os
fn pow(n ∈ 0..1000) (Int) { loop i = 0, r = 1 { i >= n -> r; else -> again(i + 1, r * 2) } }
export fn main() () { io.print_int(pow(len(os.Args()) % 8 + 168) - 1) }
`
	const less1 = "748288838313422294120286634350736906063837462003711"
	answersOn(t, named, "17", "windows", "go")
	answersOn(t, guard, "!exit status", "windows", "go")
	answersOn(t, two, "few 0", "windows", "go")
	answersOn(t, borrow, less1, "windows")

	if !planted.Due(t) {
		return
	}
	ir.PlantArmsForgotten = true
	defer func() { ir.PlantArmsForgotten = false }()
	if got, ok := answeredOn(t, named, "!is outside target windows's signed word", "windows"); !ok {
		t.Errorf("with what an arm knows forgotten, the size is to be past the word: %s", got)
	}
}
