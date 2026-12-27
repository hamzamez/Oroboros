package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// zeroAnswered answers a table on some calls and 'none on the others, by a function that is called.
const zeroAnswered = `use io
use time


fn squares(n ∈ 0..1000, most ∈ 0..1000) (Option(Array(0..2^40))) {
    var t := array { 0 : _ ∈ 0..1000 }
    m = loop i = 0, k = 0 invariant 0 <= k && k <= i {
        i >= n -> k
        else -> { t[k] := i * i; again(i + 1, if i % 3 == 0 { k + 1 } else { k }) }
    }
    if m > most { 'none } else { 'some(array { t[j] : j ∈ 0..m - 1 }) }
}

export fn main() {
    z = if time.unix() < 0 { 1 } else { 0 }
    s = loop i = 0, s = 0 invariant 0 <= i && 0 <= s && s <= i * 1000 {
        i >= 300 -> s
        else -> {
            case squares(i + z, 50 + z) {
                'some(a) -> again(i + 1, s + len(a))
                'none -> again(i + 1, s + 1000)
            }
        }
    }
    io.print_line(decimal(s))
}
`

// A SLOT NO TAG SELECTS IS NOBODY'S (ir/share.go, shared). A function that answers 'none answers beside the tag the zero table, which lies in the program's image, and its caller gave it back to the heap as a table made there:
// `next/rules` asked of more facts than it had room for broke the heap of a Windows program, 0xc0000374. It is given back by the release that asks whose it is, as a literal is.
func TestAnAnsweredZeroIsNobodys(t *testing.T) {
	closing(t)
	answersOn(t, zeroAnswered, "152825", "go", "windows", "windows32")
	if !planted.Due(t) {
		return
	}
	defer func() { ir.PlantZeroGivenBack = false }()
	was := eval.Bodies.Opened.Get()
	answersOn(t, zeroAnswered, "152825", "windows")
	sound := eval.Bodies.Opened.Get() - was
	ir.PlantZeroGivenBack = true
	if answersOn(t, zeroAnswered, "152825", "windows"); eval.Bodies.Opened.Get()-was <= 2*sound {
		t.Error("the zero given back as made is refused by nobody, and W11 is to refuse the bodies apart, which are then opened in their callers")
	}
}
