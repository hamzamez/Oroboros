package build

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const foldsWritten = `use io
use next/fold
use next/algebra
export fn main() {
    t = array { 3, 1, 4, 1, 5, 9, 2, 6 }
    io.print_int(fold.over(t, fold.sum()))
    io.print_int(fold.over(t, fold.of(algebra.sum)))
    io.print_int(fold.over(t, fold.of(algebra.greatest(0))))
    io.print_int(fold.over(t, fold.mapping(fn(x) { 2 * x })(fold.sum())))
    io.print_int(fold.over(t, fold.keeping(fn(x) { x mod 2 == 0 })(fold.count())))
    io.print_int(fold.over(array { 7, 8 }, fold.sum()))
}
`

// A TABLE WRITTEN OUT IS FOLDED AS ANY OTHER, the first program one writes with next/fold: refused until 2026-12-27, where the same table given to a function was proven. And what is false of it is refused still.
func TestAFoldOfATableWrittenOut(t *testing.T) {
	planted.Beside(t)
	answersOn(t, foldsWritten, "31 31 9 62 3 15", "go", "browser", "windows")
	said := func(n string) string {
		return "use io\nuse next/fold\nfn f(i ∈ 0..3) (r ∈ Int) ensure r == fold.total(array { array { 3, 1, 4, 1 }[k] : k ∈ 0..3 }, i) {\n    t = array { " + n + " }\n" +
			"    loop j = 0, a = 0 invariant 0 <= j && j <= i && a == fold.total(array { t[k] : k ∈ 0..3 }, j) { j >= i -> a; else -> again(j + 1, a + t[j]) }\n}\n" +
			"export fn main() { io.print_int(f(2) + f(3)) }\n"
	}
	answersOn(t, said("3, 1, 4, 1"), "12", "go")
	answersOn(t, said("3, 1, 5, 1"), "!does not establish", "go") // another table, and its sums others
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantConstantsHaveAPlace, foldsWritten, "31 31 9 62 3 15", "go")
}
