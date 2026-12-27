package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// heldC is some of C's library: `div` answers a struct by value, and its quotient is here a number that names a thing.
const heldC = `provides windows held {
pub set Share = host "i32"
pub set CInt = -2147483648..2147483647
pub set Shares = record { quot ∈ Share, rem ∈ CInt }
repr Shares c(quot, rem)
pub set Memory = host "void*"

pub fn div(a ∈ CInt, b ∈ CInt) (r ∈ Shares) where b > 0 { host expr call div(a, b) lib "msvcrt" }
pub fn abs(s ∈ Share) (n ∈ CInt) { host expr call abs(s) lib "msvcrt" }
pub fn malloc(n ∈ 0..2^32-1) (p ∈ Memory) ensure p ↦ _ { host expr call malloc(n) lib "msvcrt" }
pub fn free(p ∈ Memory) () where p ↦ _ { host stmt call free(p) lib "msvcrt" }
}
`

// A FUNCTION OF THE PROGRAM ANSWERS A STRUCT IN WHICH A NUMBER NAMES A THING, and those who call it read a number of that width there and no pointer (raylib's wall 20).
func TestAFunctionAnswersANumberThatNamesAThing(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use time
use held
fn shared(n ∈ 0..9) (held.Shares) {
    a = held.div(n * 80, 2)
    b = held.div(held.abs(a.quot), 1)
    held.div(held.abs(b.quot), 3)
}
export fn main() {
    n = if time.unix() > 2^40 { 1 } else { 6 }
    a = shared(n)
    b = shared(n + 1)
    ignore(io.print_int(held.abs(a.quot) * 1000 + a.rem))
    ignore(io.print_int(held.abs(b.quot) * 1000 + b.rem))
}
`
	const want = "13001\n26002"
	if got := ownedRun(t, "windows", src, heldC); got != want {
		t.Errorf("two shares are %s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantKindAnswersPointer = true
	defer func() { ir.PlantKindAnswersPointer = false }()
	if got := ownedRun(t, "windows", src, heldC); got == want {
		t.Error("PlantKindAnswersPointer: a number of a kind answered as a pointer, and clang assembles it")
	}
}

// A CHOICE ASKED AGAIN IS THE SAME CHOICE: what was asked for in one arm of it is given up where it is asked a second time, in its own words or as its negation (raylib's wall 21).
func TestAChoiceAskedAgainIsTheSame(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use time
use held
export fn main() {
    n = if time.unix() > 2^40 { 1 } else { 6 }
    m = if n > 3 { 'none } else { 'some(held.malloc(8)) }
    case m { 'some(p) -> held.free(p); 'none -> () }
    k = if n <= 3 { 'none } else { 'some(held.malloc(8)) }
    if n > 3 { io.print_line("six") } else { io.print_line("one") }
    case k { 'some(p) -> held.free(p); 'none -> () }
}
`
	if got := ownedRun(t, "windows", src, heldC); got != "one" {
		t.Errorf("memory asked for in one arm of a choice: %s", got)
	}
	leaks := strings.Replace(src, "case m { 'some(p) -> held.free(p); 'none -> () }", "if n > 2 { () } else { case m { 'some(p) -> held.free(p); 'none -> () } }", 1)
	if got := ownedRun(t, "windows", leaks, heldC); !strings.Contains(got, "is not given up on every path") {
		t.Errorf("not given up where n is 3: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []*bool{&ir.PlantSaidAgainIsAnother, &ir.PlantLedToUnknown} {
		*p = true
		got := ownedRun(t, "windows", src, heldC)
		*p = false
		if !strings.Contains(got, "is not given up on every path") {
			t.Errorf("a path that does not know its choices: %s", got)
		}
	}
}

// A PRIVATE DECLARATION IS NAMED BY THE HOST'S FUNCTION IT IS: `standard` is processenv's own, and a program's writer has never seen it (the book's finding 393).
func TestAPrivateDeclarationIsNamedByTheHosts(t *testing.T) {
	planted.Beside(t)
	const src = "use win/print\nuse windows/handleapi\nuse windows/processenv\nexport fn main() {\n    case processenv.GetStdHandle(4294967285) { 'some(out) -> print.print_int(handleapi.CloseHandle(out)); 'none -> print.print_int(0) }\n}\n"
	if got := ownedRun(t, "windows", src, ""); !strings.Contains(got, "it is what the host's GetStdHandle answers, which does not say it gives it") || strings.Contains(got, "standard") {
		t.Errorf("the console's handle given up: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPrivateNamed = true
	defer func() { ir.PlantPrivateNamed = false }()
	if got := ownedRun(t, "windows", src, ""); !strings.Contains(got, "processenv`.standard answers") {
		t.Errorf("PlantPrivateNamed: %s", got)
	}
}
