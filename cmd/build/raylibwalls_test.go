package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION C CALLS MAY ANSWER NOTHING, C's `void (*)(int, int, LPARAM)` (the raylib session's wall 39): gdi32's LineDDA calls one at each point of a line but its last, and nothing is drawn.
func TestACallbackThatAnswersNothing(t *testing.T) {
	planted.Beside(t)
	const held = `provides TARGET held {
    pub set Point = fn(x ∈ -2^31..2^31-1, y ∈ -2^31..2^31-1) () ordered
    repr Point c(x, y, ctx) stdcall
    pub fn line(x ∈ -2^31..2^31-1, y ∈ -2^31..2^31-1, a ∈ -2^31..2^31-1, b ∈ -2^31..2^31-1, f ∈ Point) (r ∈ -2^31..2^31-1) ensure f' ↦ _ {
        host expr call LineDDA(x, y, a, b, f, ctx(f)) stdcall lib "gdi32"
    }
}
`
	const src = `use held
use win/print
export fn main() {
    var n := 0
    var s := 0
    ok = held.line(1, 1, 6, 6, fn(x, y) { n := (n + 1) mod 1000; s := (s + 10 * x + y) mod 1000 })
    print.print_int(ok)
    print.print_int(n)
    print.print_int(s)
}
`
	on := func(target string) string {
		return strings.Join(strings.Fields(ownedRun(t, target, src, strings.ReplaceAll(oneAddress, "TARGET", target))), " ")
	}
	const want = "1 5 165" // 11, 22, 33, 44, 55
	for _, target := range []string{"windows", "windows32"} {
		if got := on(target); got != want {
			t.Errorf("%s: %s", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantCallbackAnswersSomething = true
	if got := on("windows"); got == want {
		t.Error("PlantCallbackAnswersSomething: it is given all the same")
	}
	ir.PlantCallbackAnswersSomething = false
}

// A MODULE OF A TARGET DEFINES A SET ONCE (the raylib session's wall 45): of two, the last was taken and nobody was told.
func TestASetIsDefinedOnce(t *testing.T) {
	planted.Beside(t)
	const held = "provides windows held {\n    pub set Few = 0..9\n    pub set Few = 0..99\n    pub fn same(x ∈ Few) (Int) { x }\n}\n"
	const src = "use held\nuse win/print\nexport fn main() { print.print_int(held.same(50)) }\n"
	if got := ownedRun(t, "windows", src, held); !strings.Contains(got, "line 3: set Few is declared twice in one module, as `Few = 0 .. 9` and as `Few = 0 .. 99`") {
		t.Errorf("two sets of one name: %s", got)
	}
	if got := ownedRun(t, "windows", src, strings.Replace(held, "    pub set Few = 0..9\n", "", 1)); got != "50" {
		t.Errorf("one: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantHostSetTwice = true
	if got := ownedRun(t, "windows", src, held); got != "50" {
		t.Errorf("PlantHostSetTwice: %s", got)
	}
	core.PlantHostSetTwice = false
}

// oneAddress is a module that writes the address of a function given to C into eight bytes.
const oneAddress = `provides TARGET held {
    pub set Callback = fn(n ∈ -2^31..2^31-1) (r ∈ -2^31..2^31-1)
    repr Callback c(n)
    pub set Hook = record { callback ∈ Callback }
    repr Hook c(callback)
    pub fn Address(dst ∈ Array(0..255) inout, hook ∈ Hook, n ∈ 0..2^32-1) () where n <= 8 && len(dst) >= 8 ensure dst' ↦ _ {
        host stmt call RtlMoveMemory(dst, &hook, n) stdcall lib "kernel32"
    }
}
`

// A DEFINITION GIVEN TO C TWICE HAS ONE ADDRESS (the raylib session's wall 44), as in C: "take this one out again" compares addresses. Another definition has another, and so has a λ at each place.
func TestADefinitionGivenTwiceHasOneAddress(t *testing.T) {
	planted.Beside(t)
	const src = `use held
use win/print
fn heard(n ∈ -2^31..2^31-1) (-2^31..2^31-1) { 0 }
fn other(n ∈ -2^31..2^31-1) (-2^31..2^31-1) { 1 }
fn address() (Array(0..255)) { var b := array { 0 : _ ∈ 0..7 }; held.Address(b, record { callback : heard }, SIZE); b }
fn another() (Array(0..255)) { var b := array { 0 : _ ∈ 0..7 }; held.Address(b, record { callback : other }, SIZE); b }
export fn main() {
    print.print_int(if address() == address() { 1 } else { 2 })
    print.print_int(if address() == another() { 1 } else { 2 })
}
`
	on := func(target, size string) string {
		return strings.Join(strings.Fields(ownedRun(t, target, strings.ReplaceAll(src, "SIZE", size), strings.ReplaceAll(oneAddress, "TARGET", target))), " ")
	}
	for target, size := range map[string]string{"windows": "8", "windows32": "4"} {
		if got := on(target, size); got != "1 2" {
			t.Errorf("%s: %s", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantKeptAtEachPlace = true
	if got := on("windows", "8"); got != "2 2" {
		t.Errorf("PlantKeptAtEachPlace: %s", got)
	}
	eval.PlantKeptAtEachPlace = false
}

// A λ OF ONE VARIABLE GIVEN TO C TWICE HAS ONE ADDRESS (the raylib session's wall 52), also one that touches a `var`: it is one text over one environment. Written twice, it is two functions, and so is one a maker answers at two arguments.
func TestALambdaOfOneVariableHasOneAddress(t *testing.T) {
	planted.Beside(t)
	const src = `use held
use win/print
fn always(k) { fn(n) { k } }
export fn main() {
    var heard := 0
    var a := array { 0 : _ ∈ 0..7 }
    var b := array { 0 : _ ∈ 0..7 }
    var c := array { 0 : _ ∈ 0..7 }
    hook = record { callback : fn(n) { heard := 1; 0 } }
    held.Address(a, hook, SIZE)
    held.Address(b, hook, SIZE)
    held.Address(c, record { callback : fn(n) { heard := 1; 0 } }, SIZE)
    print.print_int(if a == b { 1 } else { 2 })
    print.print_int(if a == c { 1 } else { 2 })
    one = always(1)
    two = always(2)
    held.Address(a, record { callback : one }, SIZE)
    held.Address(b, record { callback : two }, SIZE)
    held.Address(c, record { callback : one }, SIZE)
    print.print_int(if a == b { 1 } else { 2 })
    print.print_int(if a == c { 1 } else { 2 })
}
`
	on := func(target, size string) string {
		return strings.Join(strings.Fields(ownedRun(t, target, strings.ReplaceAll(src, "SIZE", size), strings.ReplaceAll(oneAddress, "TARGET", target))), " ")
	}
	for target, size := range map[string]string{"windows": "8", "windows32": "4"} {
		if got := on(target, size); got != "1 2 2 1" {
			t.Errorf("%s: %s", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantKeptAtEachGift = true
	if got := on("windows", "8"); got != "2 2 2 2" {
		t.Errorf("PlantKeptAtEachGift: %s", got)
	}
	eval.PlantKeptAtEachGift = false
}
