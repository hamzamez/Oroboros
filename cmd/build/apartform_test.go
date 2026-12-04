package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/planted"
)

// THREE FORMS A PROGRAM WRITES AND THE STATE TRANSLATION REFUSED (the book's findings 183,
// 184 and 185), each an equation of the core: a tuple applied to what takes it apart is its
// bindings; the unit is the product of no factors, and no closure over a buffer; and a
// call's one result, a sum or a pair, taken apart where the call is made is that result
// bound and taken apart.
func TestATupleIsTakenApartWhereItIsWritten(t *testing.T) {
	const src = `use io
fn swap(b ∈ Array(0..99) linear, i ∈ 0..len(b)-1, j ∈ 0..len(b)-1) {
    (x, y) = (b[i], b[j])
    b[i] := y
    b[j] := x
}
export fn main() {
    var t := array { 5, 4, 3, 2, 1, 0 }
    (p, q) = (t[0], t[1])
    t[0] := 9
    swap(t, 2, 3)
    io.print_int(p * 10 + q)
    loop i = 0 { i >= 6 -> (); else -> { io.print_int(t[i]); again(i + 1) } }
}
`
	everyTarget(t, src, "54 9 4 2 3 1 0")
	planting(t, &core.PlantTupleRedexKept, src, "is mentioned by a function")
	planting(t, &emit.PlantUnitIsAClosure, src, "this one is a function term")
}

func TestABlockWithABufferEndsInALoop(t *testing.T) {
	const src = `use io
export fn main() {
    var t := array { 5, 4 }
    t[0] := 7
    loop i = 0 { i >= 2 -> (); else -> { io.print_int(t[i]); again(i + 1) } }
}
`
	everyTarget(t, src, "7 4")
	planting(t, &emit.PlantUnitIsAClosure, src, "this one is a function term")
}

func TestACallsResultIsTakenApartWhereItIsMade(t *testing.T) {
	const cell = `use go/encoding/json
use io
use result
export fn main() {
    var n := 0
    case json.Unmarshal(utf8_encode("42"), n) {
        result.'ok(u) -> io.print_int(n)
        result.'err(e) -> io.print_int(0)
    }
}
`
	if out, err := runOn(t, cell, "go"); err != nil || out != "42" {
		t.Errorf("a call that fills a cell: %q, %v", out, err)
	}
	const lent = `use io
use os
use result
export fn main() {
    var b := array { 46 : _ ∈ 0..15 }
    (k, r) = os.ReadAt("no such file", 0, b)
    case r { result.'ok(u) -> io.print_int(1); result.'err(e) -> io.print_int(2) }
    io.print_int(k + b[0])
}
`
	everyTarget(t, lent, "2 46")
	planting(t, &core.PlantOneResultUnbound, cell, "and the λ it is applied to takes 3")
	planting(t, &core.PlantOneResultUnbound, lent, "the λ it is applied to takes 2")
}

func everyTarget(t *testing.T, src, want string) {
	t.Helper()
	for _, target := range []string{"go", "node", "java", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != want {
			t.Errorf("%s: %q, %v; want %q", target, out, err, want)
		}
	}
}

// planting is the program refused with the fault, where the planted faults run.
func planting(t *testing.T, fault *bool, src, why string) {
	t.Helper()
	if !planted.Due(t) {
		return
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	*fault = true
	_, err := runOnMayFail(t, src, "go")
	*fault = false
	if err == nil || !strings.Contains(err.Error(), why) {
		t.Errorf("with the fault, want refused with %q, got %v", why, err)
	}
}
