package build

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT IS COMPUTED IN A WORD IS WIDENED WHERE IT JOINS A NUMBER OF ANY SIZE (ir/big.go): an arm `2 * k` beside a natural x was staged in the naturals and computed in the word, and the word was given to the join as it was. Go's compiler refused what was printed, and a page's program would have mixed its two kinds of number.
func TestAWordInAWideSet(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use int
set M = 'a(Nat) ∪ 'b(0..9)
fn sends(to ∈ Address(M)) () { send(to, 'a(2^90)); send(to, 'b(3)); send(to, 'b(5)); send(to, 'a(1)) }
export fn main() () receive M {
    ignore(start(sends(self)))
    w = receive { 'a(n) -> n; 'b(n) -> 2 * n }
    x = receive { 'a(n) -> n; 'b(n) -> 2 * n }
    y = receive { 'a(n) -> n; 'b(n) -> if n > 4 { n & 6 } else { n / 2 } }
    z = receive { 'a(n) -> n; 'b(n) -> n - 1 }
    ignore(io.print_line(int.decimal(w - 2^90)))
    ignore(io.print_line(int.decimal(x + y * 100 + z * 1000)))
}
`
	const want = "0 1406"
	answersOn(t, src, want, "go", "browser", "windows")
	if !planted.Due(t) {
		return
	}
	ir.PlantWordOfAWideSet = true
	notWithout(t, src, want, "go")
	ir.PlantWordOfAWideSet = false
}
