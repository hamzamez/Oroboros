package build

import (
	"strconv"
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
    io.print_int(runs(bytes(a)) * 1000000 + runs(bytes(b)))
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

// AND A LARGE ONE IS ASKED WHERE A CALLER'S CLAIM FAILS FOR IT, and not before: each such question is a proof of the whole body.
func TestRelationsAreSoughtWhereAsked(t *testing.T) {
	closing(t)
	var not strings.Builder
	for i := range 60 {
		not.WriteString(" && t[j] != " + strconv.Itoa(180+i))
	}
	long := strings.Replace(scanTwice, "t[j] < 58", "t[j] < 58"+not.String(), 1)
	unasked := strings.Replace(long, "runs(bytes(a)) * 1000000 + runs(bytes(b))", "past(bytes(a), 0) * 1000000 + past(bytes(b), 1)", 1)
	sought := func(src, want string) int {
		was, fell := eval.Bodies.Sought.Get(), eval.Bodies.Fell.Get()+eval.Bodies.Opened.Get()
		answersOn(t, src, want, "go")
		if eval.Bodies.Fell.Get()+eval.Bodies.Opened.Get() != fell {
			t.Errorf("the program does not stand with its bodies apart:\n%s", src)
		}
		return eval.Bodies.Sought.Get() - was
	}
	few, more := sought(unasked, "2000004"), sought(long, "2099003159")
	if more <= few {
		t.Errorf("%d asked where a caller needs one, and %d where none does", more, few)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRelationsSoughtFirst = true
	defer func() { eval.PlantRelationsSoughtFirst = false }()
	if n := sought(unasked, "2000004"); n <= few {
		t.Errorf("PlantRelationsSoughtFirst: %d asked, and %d without it", n, few)
	}
}

// A TABLE KNOWN BY ITS RULE IS MADE FOR NO CALL: its reader is staged beside it, as it is with nothing closed, and no table is built to be given.
func TestARuleIsMadeForNoCall(t *testing.T) {
	closing(t)
	const src = `use io
use time
fn total(t) { loop i = 0, s = 0 { i >= len(t) || s > 100000 -> s; else -> again(i + 1, s + t[i]) } }
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 12 }
    io.print_int(total(array { k * k : k ∈ 0..n-1 }) + total(array { k * 3 : k ∈ 0..n-1 }))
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

// A LENGTH NOTHING HAS REACHED IS NONE, AND NOT ANY: a body that answers what another answers is asked before the other has answered, and a length said to be any then stays so, the hull being from below.
func TestALengthNotReachedIsNone(t *testing.T) {
	closing(t)
	const src = `use io
use time
fn marks(b ∈ Array(0..255)) (r ∈ Array(0..255)) {
    var t := array { 0 : _ ∈ 0..len(b) - 1 }
    loop i = 0 invariant 0 <= i && len(t) == len(b) {
        i >= len(b) -> alloc(t)
        b[i] == 49 -> { t[i] := 1; again(i + 1) }
        else -> again(i + 1)
    }
}
fn said(s ∈ String) (r ∈ Array(0..255)) { b = utf8_encode(s); t = marks(if len(b) <= 1000 { b } else { array { 0 : _ ∈ 0..0 } }); marks(array { t[i] / 2 : i ∈ 0..len(t) - 1 }) }
export fn main() () {
    late = time.unix() < 0
    a = if late { "1" } else { "a1b22" }
    b = if late { "2" } else { "2026-12-27" }
    x = said(a)
    y = said(b)
    io.print_int(len(x) * 2^40 + len(y))
}
`
	answersOn(t, src, "5497558138890", "go")
	if s := emittedFor(t, src, "go", ""); strings.Contains(s, "big.") || !strings.Contains(s, "func XSaid(") {
		t.Error("a product of a length no more than 1000 is held exactly, or `said` has no body of its own")
	}
	if !planted.Due(t) {
		return
	}
	if s := emittedFor(t, src, "go", "ir.PlantNoLengthIsAny"); !strings.Contains(s, "big.") {
		t.Error("PlantNoLengthIsAny: the product is still in the word")
	}
}

// A BODY IS ASKED OF WHAT ITS CALLER IS DECIDED TO GIVE, which may be more than its caller as staged was found to: `at` is no further than 96 while `at + 12 <= len(f)` stands beside it, and once decided is as far as a step goes.
func TestABodyIsAskedOfWhatItsCallerIsDecidedToGive(t *testing.T) {
	closing(t)
	const src = `use io
use time
fn u32(b ∈ Array(0..255), i ∈ Nat) (0..2^32-1) where i + 4 <= len(b) { b[i] + 256 * b[i + 1] + 65536 * b[i + 2] + 16777216 * b[i + 3] }
fn walked(f ∈ Array(0..255)) (Nat) {
    loop at = 0, n = 0 invariant 0 <= at && 0 <= n && n <= at {
        at + 12 > len(f) -> n
        else -> {
            next = u32(f, at)
            again(if next == 0 { (at / 64 + 1) * 64 } else { at + next }, n + if u32(f, at + 4) == 7 { 1 } else { 0 })
        }
    }
}
export fn main() () {
    k = if time.unix() < 0 { 2 } else { 8 }
    var f := array { 0 : _ ∈ 0..12 * k + 11 }
    loop i = 0 invariant 0 <= i && len(f) == 12 * k + 12 { i > k -> (); else -> { f[12 * i] := 12; f[12 * i + 4] := 7; again(i + 1) } }
    io.print_int(walked(alloc(f)))
}
`
	opened := func() int {
		was := eval.Bodies.Fell.Get() + eval.Bodies.Opened.Get()
		answersOn(t, src, "9", "go")
		return eval.Bodies.Fell.Get() + eval.Bodies.Opened.Get() - was
	}
	if n := opened(); n != 0 {
		t.Errorf("%d bodies opened, where each stands of all it is given", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantGivenMoreOpens = true
	defer func() { eval.PlantGivenMoreOpens = false }()
	if opened() == 0 {
		t.Error("PlantGivenMoreOpens: no body is opened")
	}
}
