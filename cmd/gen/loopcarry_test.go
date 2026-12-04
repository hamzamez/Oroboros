package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// A LOOP CARRIES A PRODUCT BY ITS COMPONENTS, a sum's tag and slots among them, and what its arms hand on is what the linearity
// check and the widening read. Each program is refused under its fault, and each control, false, is refused without.
func TestALoopCarriesAnOption(t *testing.T) {
	cases := []struct {
		what, src string
		plant     *bool
		also      *bool // a second fault the first needs to be seen (ADR 0210: a rule read only by the decision after ρ)
	}{
		{"an option cell in a loop", `export fn f(n ∈ 0..9) (Int) {
    var o := if n > 7 { 'some(6) } else { 'none }
    loop i = 0 {
        i >= 10 -> ()
        else -> {
            case o { 'some(v) -> { o := if v > 3 { 'some(v - 1) } else { 'none } }; 'none -> { if i > n { o := 'some(i) } else { () } } }
            again(i + 1)
        }
    }
    case o { 'some(v) -> v; 'none -> 0 }
}
`, &core.PlantLoopTupleWhole, nil},
		{"an option handed on by a conditional that writes another cell", `export fn f(n ∈ 0..9) (Int) {
    var b := 1
    var r := record { x : 3, y : 4 }
    var o := 'none
    if n > 8 { o := 'some(1) } else { () }
    if n == 2 { if n > b { r.y := 0; if r.x <= b { o := 'none } } }
    b + r.x + r.y + (case o { 'some(v) -> v; 'none -> 0 })
}
`, &core.PlantLetTupleKept, nil},
		{"an option handed whole to a loop", `export fn f(n ∈ 0..9) (Int) {
    var o := 'none
    if n > 8 { o := 'some(1) } else { () }
    w = loop i = 0, p = if n <= 2 { record { x : 4, y : 1 } } else { record { x : 5, y : n } } {
        i >= 10 -> p.x + p.y
        else -> { o := 'none; again(i + 1, record { x : p.y, y : 1 }) }
    }
    w + (case o { 'some(v) -> v; 'none -> 0 })
}
`, &core.PlantLetTupleKept, nil},
		{"an option read by nothing after an arm that prints", `use io
export fn f(n ∈ 0..9) (Int) {
    var o := 'none
    if n == 4 {
        o := 'some(1)
        ignore(io.print_int(case o { 'some(v) -> v; 'none -> 4 }))
    } else { () }
    o := 'none
    case o { 'some(v) -> v; 'none -> 0 }
}
`, &core.PlantLetTupleKept, nil},
		{"a join whose arms each run a loop before they hand the buffer on", `export fn f(n ∈ 0..9) (Int) {
    var b := 1
    var t := array { (k * 7) mod 97 : k ∈ 0..9 }
    var r := record { x : 3, y : 4 }
    var o := 'none
    loop i = 0 {
        i >= 10 -> ()
        else -> {
            case o {
                'some(v) -> {
                    w = loop j = 0, z = 1 { j >= 10 -> z; else -> { r.x := t[j] mod 97; again(j + 1, (z * 3 + t[j]) mod 97) } }
                    b := (b + v) mod 97
                }
                'none -> {
                    w = loop j = 0, z = 1 { j >= 10 -> z; else -> { o := 'some(b mod 97); again(j + 1, (z * 3 + t[j]) mod 97) } }
                    if n <= 0 { t[n] := t[i] } else { () }
                }
            }
            if i < 6 { t[n] := b mod 97 } else { () }
            again(i + 1)
        }
    }
    t[n] + r.x + (case o { 'some(v) -> v; 'none -> 0 })
}
`, &emit.PlantPatternNoBuffer, nil},
		{"a loop's initial value read from the buffer it is handed", `export fn f(n ∈ 0..9) (Int) {
    var t := array { k : k ∈ 0..9 }
    loop i = 0, p = t[n] { i >= 10 -> p; else -> { t[i] := 1; again(i + 1, t[n]) } }
}
`, &emit.PlantInitsInOrder, nil},
		{"a record and an option, the option written by a loop inside", `export fn f(n ∈ 0..9) (Int) {
    var b := 1
    var r := record { x : 3, y : 4 }
    var o := if n > 8 { 'some(1) } else { 'none }
    loop i = 0 {
        i >= 10 -> ()
        else -> {
            case o { 'some(v) -> { b := 2 }; 'none -> { r.y := 1 } }
            loop j = 0 { j >= 10 -> (); else -> { o := 'none; again(j + 1) } }
            again(i + 1)
        }
    }
    b * 100 + r.x * 3 + r.y * 5 + (case o { 'some(v) -> v; 'none -> 0 })
}
`, &core.PlantAgainCaptured, nil},
		{"a remainder in one arm, the variable itself in the other", `export fn f(n ∈ 0..9) (Int) {
    loop i = 0, a = 0 { i >= 10 -> a + 9; else -> again(i + 1, if n > 0 { ((if n < a { 3 } else { 11 }) + i) mod 97 } else { a }) }
}
`, &ir.PlantAscriptionNoThreshold, &ir.PlantRepresentationRedecided},
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for _, c := range cases {
		if _, err := onGo(t, c.src); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		*c.plant = true
		if c.also != nil {
			*c.also = true
		}
		_, err := onGo(t, c.src)
		*c.plant = false
		if c.also != nil {
			*c.also = false
		}
		if err == nil {
			t.Errorf("%s: accepted under its fault, so the case cannot fail", c.what)
		}
	}
	// a store into what one arm took from a frozen table, a read of the buffer after its store beside it, a claim the option's payload is not in
	for _, c := range []struct{ src, msg string }{
		{`export fn f(n ∈ 0..9, s ∈ Array(0..9)) (Int) where len(s) == 10 {
    var b := 1
    (w, t2) = if n > 3 { loop j = 0, z = 1 { j >= 10 -> (z, s); else -> again(j + 1, (z * 3 + s[j]) mod 97) } } else { (1, s) }
    t2[0] := 5
    w + t2[0]
}
`, "frozen table"},
		{`export fn f(n ∈ 0..9) (0..5) {
    var o := 'none
    loop i = 0 { i >= 10 -> (); else -> { o := 'some(i); again(i + 1) } }
    case o { 'some(v) -> v; 'none -> 0 }
}
`, "result <= 5"},
	} {
		if _, err := onGo(t, c.src); err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("want a refusal saying %q, got %v of\n%s", c.msg, err, c.src)
		}
	}
}

// A VARIABLE EVERY `again` PASSES ON UNCHANGED IS ITS INITIAL VALUE (core/loopconst.go): a cell whose write is folded away.
func TestALoopsConstantVariableIsItsValue(t *testing.T) {
	src := func(step string) string {
		return `export fn f(n ∈ 0..9, c ∈ 0..50) (Int) {
    loop i = 0, k = c, s = 0 {
        i >= n -> s + k
        s > 40 -> again(i + 1, k, 0)
        else -> again(i + 1, ` + step + `, s + k)
    }
}
`
	}
	params := func(step string) int {
		text, err := onGo(t, src(step))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(text, "\tvar ")
	}
	same, changed := params("k"), params("k / 2")
	if same != changed-1 {
		t.Errorf("with k passed on by both %d variables, with one halving it %d: want one fewer", same, changed)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantConstantVariable = true
	kept := params("k")
	core.PlantConstantVariable = false
	if kept != changed {
		t.Errorf("with the law off %d variables, want %d: the case cannot fail", kept, changed)
	}
	core.PlantConstantVariableFirst = true
	lost := params("k / 2")
	core.PlantConstantVariableFirst = false
	if lost == changed {
		t.Error("with the first `again` alone read the variable is still a loop's: the case cannot fail")
	}
}

// A LOOP'S TAILS AGREE (emit/check.go, componentTypes): the types of a product's components are found in one walk, and where two
// tails differ the program is refused as each projection's walk refuses it.
func TestALoopsTailsAgree(t *testing.T) {
	const src = `use io
export fn f(n ∈ 0..9) (Int) {
    (a, s) = loop i = 0 { i >= 10 -> (i, "x"); i > n -> (i, 3); else -> again(i + 1) }
    io.print_line(s)
    a
}
`
	if _, err := onGo(t, src); err == nil || !strings.Contains(err.Error(), "String") {
		t.Errorf("a string and an integer in one component: want it refused naming String, got %v", err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantTailTypesFirst = true
	_, err := onGo(t, src)
	emit.PlantTailTypesFirst = false
	if err != nil && strings.Contains(err.Error(), "branches of a conditional") {
		t.Errorf("with the first tail's types the types still disagree: the case cannot fail (%v)", err)
	}
	const frozen = `use go
use go/encoding/hex
use io
fn framed(src ∈ Array(0..255)) where len(src) == 3 {
    var b := array { 45 : _ ∈ 0..9 }
    n = hex.Encode(b[2:8], src)
    (b, n)
}
export fn main() {
    (b, n) = framed(array { 1, 171, 255 })
    ignore(io.print_int(n))
    ignore(io.print_line(go.text(go.string_of_bytes(b))))
}
`
	if _, err := onGo(t, frozen); err != nil {
		t.Error(err)
	}
	emit.PlantTailNotFrozen = true
	_, err = onGo(t, frozen)
	emit.PlantTailNotFrozen = false
	if err == nil {
		t.Error("with a scope's component unfrozen the program is accepted: the case cannot fail")
	}
}
