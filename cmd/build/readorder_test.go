package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
	"oroboros/ir/plan"
	"oroboros/planted"
)

// readOrderProgram reads a buffer, stores over what it read, and uses the value after.
const readOrderProgram = `use io

export fn main() {
    var t := array { 0 : _ ∈ 0..1 }
    t[1] := 1
    loop i = 0 {
        i >= 250 -> ()
        else -> { x = (t[0] mod 100) + (t[1] mod 100); t[0] := t[1]; t[1] := x; again(i + 1) }
    }
    io.print_line(decimal(t[0]))
}
`

// A READ IS PRINTED BEFORE THE STORE THAT FOLLOWS IT. The inliner asked that no store lie
// between a buffer's read and the statement consuming it, and moved that statement past
// one: JavaScript read t[0] after t[0] := t[1], and printed 112. A value's site is where
// its consumer is printed, taken backward over a region (ir/plan). 75 is computed here.
func TestAReadIsPrintedBeforeTheStoreThatFollowsIt(t *testing.T) {
	a, b := 0, 1
	for i := 0; i < 250; i++ {
		a, b = b, a%100+b%100
	}
	if a != 75 {
		t.Fatalf("the program's value is %d", a)
	}
	for _, target := range []string{"go", "node", "java", "windows"} {
		if out, err := runOn(t, readOrderProgram, target); err != nil || out != "75" {
			t.Errorf("%s: printed %q, %v; want 75", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	plan.PlantReadAtItsConsumer = true
	out, err := runOn(t, readOrderProgram, "node")
	plan.PlantReadAtItsConsumer = false
	if err != nil || out != "112" {
		t.Errorf("a read printed where its consumer is moved: printed %q, %v; the fault prints 112", out, err)
	}
}

const mapLengthProgram = `use io

fn size(m) { len(m) }

export fn main() {
    var m := map(10)
    m[5] := 1
    n = len(m)
    k = size(m)
    m[6] := 2
    m[7] := 2
    io.print_line(decimal(n) ++ " " ++ decimal(k) ++ " " ++ decimal(len(m)))
}
`

// A MAP'S LENGTH IS READ WHERE IT IS WRITTEN: |m ⊕ {k ↦ v}| = |dom m ∪ {k}|, so an insert
// changes it, where no store changes a table's. β moved it past the inserts and W7
// exempted it from order, so three targets printed 3 for 1. The faults: β alone, which W7
// refuses; W7's exemption with it, the wrong answer that shipped.
func TestAMapsLengthIsReadWhereItIsWritten(t *testing.T) {
	for _, target := range []string{"go", "node", "java", "windows"} {
		if out, err := runOn(t, mapLengthProgram, target); err != nil || out != "1 1 3" {
			t.Errorf("%s: printed %q, %v; want 1 1 3", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantMapLengthMoved = true
	_, err := runOn(t, mapLengthProgram, "go")
	ir.PlantMapLengthNoUse = true
	out, err2 := runOn(t, mapLengthProgram, "go")
	core.PlantMapLengthMoved, ir.PlantMapLengthNoUse = false, false
	if err == nil {
		t.Error("a map's length moved past an insert should be refused by W7")
	}
	if err2 != nil || out != "3 3 3" {
		t.Errorf("both faults: printed %q, %v; the wrong answer is 3 3 3", out, err2)
	}
}

// pascal is Pascal's triangle in place, a row written by an inner loop.
const pascal = `use io

fn row(n ∈ 1..40) {
    var c := array { 0 : _ ∈ 0..n }
    c[0] := 1
    loop i = 1 {
        i > n -> ()
        else -> {
            loop j = i {
                j < 1 -> ()
                else -> { c[j] := (c[j] + c[j - 1]) mod 1000; again(j - 1) }
            }
            again(i + 1)
        }
    }
    io.print_line(decimal(c[n / 2]))
}

export fn main() { row(20) }
`

// A NESTED LOOP KEEPS ITS BUFFER'S LENGTH: what an inner loop answers is a tuple, its
// buffer one component, as long as it was given by the law of threadLengths read on that
// projection. Without it the store in the next iteration's inner loop owes a length
// nothing states. C(20, 10) = 184756.
func TestANestedLoopKeepsItsBuffersLength(t *testing.T) {
	for _, target := range []string{"go", "node", "java", "windows"} {
		if out, err := runOn(t, pascal, target); err != nil || out != "756" {
			t.Errorf("%s: printed %q, %v; want 756", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	defer oldPath()()                                                // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantTupleNoLength, core.PlantExitsRecordWhole = true, true // with the loop's values all handed back
	_, err := runOn(t, pascal, "go")
	emit.PlantTupleNoLength, core.PlantExitsRecordWhole = false, false
	if err == nil {
		t.Error("with no length for the tuple's components the store should be refused")
	}
}

// computedThenStored takes a sum, a copy and a map's keys, then stores over what they read.
const computedThenStored = `use io

fn sum(t) { loop i = 0, a = 0 { i >= len(t) -> a; else -> again(i + 1, (a + t[i]) mod 1000) } }

export fn main() {
    var t := array { 1 : _ ∈ 0..3 }
    s = sum(t)
    c = alloc(array { t[j] : j ∈ 0..3 })
    t[0] := 100
    t[1] := 100
    var m := map(5)
    m[1] := 1
    ks = keys(m)
    m[2] := 1
    m[3] := 1
    io.print_line(decimal(s) ++ " " ++ decimal(c[0] + c[1]) ++ " " ++ decimal(len(ks)) ++ " " ++ decimal(t[0] + t[1]))
}
`

// A VALUE COMPUTED FROM A BUFFER IS BOUND WHERE IT IS WRITTEN (finding 173): a loop, a table
// made by a rule, a definition over the table and a map's keys run their reads where they
// stand, so β moves none past the store that follows. The faults: β as it was, refused by
// linearity; a buffer allocated as a rule read as a move of it.
func TestAValueComputedFromABufferIsBoundWhereItIsWritten(t *testing.T) {
	for _, target := range []string{"go", "node", "java", "windows"} {
		if out, err := runOn(t, computedThenStored, target); err != nil || out != "4 2 1 200" {
			t.Errorf("%s: printed %q, %v; want 4 2 1 200", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for name, p := range map[string]*bool{"PlantLoopReadMoved": &core.PlantLoopReadMoved, "PlantRuleMove": &emit.PlantRuleMove} {
		*p = true
		_, err := runOn(t, computedThenStored, "go")
		*p = false
		if err == nil {
			t.Errorf("%s: the program should be refused by linearity", name)
		}
	}
}

// readWhereMade reads a definition's table where the call is.
const readWhereMade = `use io

fn squares(n ∈ 1..20) {
    var t := array { 0 : _ ∈ 0..n }
    loop i = 0 { i > n -> (); else -> { t[i] := i * i; again(i + 1) } }
    t
}

fn counts(n ∈ 1..9) { var m := map(10); m[n] := 7; m }

export fn main() {
    io.print_line(decimal(squares(12)[7]) ++ " " ++ (case counts(3)[3] { 'some(x) -> decimal(x); 'none -> "none" }))
}
`

// A TABLE IS NAMED BEFORE IT IS READ (finding 174): (E i) is (let E (fn (t) (t i))), so an
// index into what a scope, a loop or a call makes owes its domain as any does. The fault
// leaves it, refused at lowering; and an index past the table's end is refused by name.
func TestATableIsNamedBeforeItIsRead(t *testing.T) {
	for _, target := range []string{"go", "node", "java", "windows"} {
		if out, err := runOn(t, readWhereMade, target); err != nil || out != "49 7" {
			t.Errorf("%s: printed %q, %v; want 49 7", target, out, err)
		}
	}
	past := strings.Replace(readWhereMade, "squares(12)[7]", "squares(12)[13]", 1)
	if _, err := runOn(t, past, "go"); err == nil || !strings.Contains(err.Error(), "is an indexing") {
		t.Errorf("an index past the table's end: %v; want it refused by name", err)
	}
	if !planted.Due(t) {
		return
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantAppliedTableLeft = true
	_, err := runOn(t, readWhereMade, "go")
	emit.PlantAppliedTableLeft = false
	if err == nil {
		t.Error("a table read where it is made, unnamed, should be refused at lowering")
	}
}
