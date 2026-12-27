package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// scanTwice calls a scan at two texts: its answer is past where it began, so the caller's loop ends, and no further than the text's end, so what it answers cuts the text; and `made` answers bytes, which the caller owes a text of.
const scanTwice = `use io
use time
fn past(t ∈ Array(0..255), i ∈ Nat) { loop j = i + 1 { j >= len(t) -> j; t[j] > 47 && t[j] < 58 -> again(j + 1); else -> j } }
fn runs(t ∈ Array(0..255)) (Int) where len(t) <= 1000 {
    loop i = 0, n = 0, s = 0 invariant 0 <= n && n <= i && i <= len(t) && 0 <= s && s <= 255 * n {
        i >= len(t) -> n * 1000 + s
        else -> { e = past(t, i); again(e, n + 1, s + t[e - 1]) }
    }
}
fn bytes(s) (r ∈ Array(0..255)) ensure len(r) <= 1000 { b = utf8_encode(s); if len(b) <= 1000 { b } else { array { 0 : _ ∈ 0..0 } } }
export fn main() () {
    late = time.unix() < 0
    a = if late { "1" } else { "a1b22" }
    b = if late { "2" } else { "2026-12-27" }
    ignore(io.print_int(runs(bytes(a)) * 1000000 + runs(bytes(b))))
}
`

// WHAT A BODY ANSWERS IS SAID AGAINST WHAT IT IS GIVEN (ir/relations.go): the callers are proven of that, with nothing opened.
func TestABodyAnswersWhatItIsGiven(t *testing.T) {
	closing(t)
	stood := func() int { return eval.Bodies.Fell.Get() + eval.Bodies.Opened.Get() }
	was := stood()
	answersOn(t, scanTwice, "2099003159", "go", "browser")
	if stood() != was {
		t.Error("the program does not stand with its bodies apart")
	}
	// a scan that may stay where it is: its caller's index is not proven, and the program is refused as it is with the body at its calls
	answersOn(t, strings.Replace(scanTwice, "loop j = i + 1", "loop j = i", 1), "!does not follow", "go")
}

// A TABLE KNOWN BY ITS RULE IS MADE FOR NO CALL: its reader is staged beside it, as it is with nothing closed, and no table is built to be given.
func TestARuleIsMadeForNoCall(t *testing.T) {
	closing(t)
	const src = `use io
use time
fn total(t) { loop i = 0, s = 0 { i >= len(t) || s > 100000 -> s; else -> again(i + 1, s + t[i]) } }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 12 }
    ignore(io.print_int(total(array { k * k : k ∈ 0..n-1 }) + total(array { k * 3 : k ∈ 0..n-1 })))
}
`
	answersOn(t, src, "704", "go", "browser")
	if s := emittedFor(t, src, "go", ""); strings.Contains(s, "make([]") {
		t.Error("a table is made to be given to a function")
	}
	if !planted.Due(t) {
		return
	}
	if s := emittedFor(t, src, "go", "eval.PlantRuleMadeForACall"); !strings.Contains(s, "make([]") {
		t.Error("PlantRuleMadeForACall: no table is made")
	}
}
