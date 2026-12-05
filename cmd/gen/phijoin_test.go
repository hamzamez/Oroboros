package main

import (
	"fmt"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// A CONDITIONAL THAT WRITES IS A JOIN (core/phi.go): what follows it is one continuation, whatever it writes, so n in a row are n
// and not 2ⁿ.
func TestAStatementThatWritesIsAJoin(t *testing.T) {
	shapes := []struct{ name, stmt string }{
		{"a cell, then an effect", "if n > %d { k := k + 1; ignore(io.print_int(k)) } else { () }"},
		{"a buffer, then an effect", "if n > %d { b[1] := n; ignore(io.print_int(n)) } else { () }"},
		{"a cell and a buffer", "if n > %d { k := k + 1; b[1] := k } else { () }"},
		{"a record and a cell", "if n > %d { r.x := n; k := k + 1 } else { r.y := k }"},
		{"a record whole, and a cell", "if n > %d { r := record { x : k, y : n }; k := n } else { r.y := 3 }"},
	}
	src := func(stmt string, n int) string {
		var b strings.Builder
		b.WriteString("use io\nexport fn f(n ∈ 0..1000) (Int) {\n    var k := 0\n    var b := array { 0 : i ∈ 0..19 }\n" +
			"    var r := record { x : 1, y : 2 }\n")
		for i := 1; i <= n; i++ {
			fmt.Fprintf(&b, "    "+stmt+"\n", i)
		}
		b.WriteString("    k + b[1] + r.x + r.y\n}\n")
		return b.String()
	}
	for _, s := range shapes {
		lines := func(n int) int {
			text, err := onGo(t, src(s.stmt, n))
			if err != nil {
				t.Fatalf("%s, %d of them: %v", s.name, n, err)
			}
			return strings.Count(text, "\n")
		}
		two, four, sixteen := lines(2), lines(4), lines(16)
		if d := four - two; sixteen-four != 6*d {
			t.Errorf("%s: 2, 4 and 16 are %d, %d and %d lines: want as many more for each", s.name, two, four, sixteen)
		}
	}
	core.PlantPhiPushed = true
	a, err := onGo(t, src(shapes[2].stmt, 2))
	b, err2 := onGo(t, src(shapes[2].stmt, 6))
	core.PlantPhiPushed = false
	if err != nil || err2 != nil || strings.Count(b, "\n") < 8*(strings.Count(a, "\n")-30) {
		t.Errorf("with the mark read as nothing six are %d lines and two are %d (%v %v): the case cannot fail",
			strings.Count(b, "\n"), strings.Count(a, "\n"), err, err2)
	}
	core.PlantIgnoreNoUnit = true
	a, err = onGo(t, src(shapes[0].stmt, 2))
	b, err2 = onGo(t, src(shapes[0].stmt, 6))
	core.PlantIgnoreNoUnit = false
	if err != nil || err2 != nil || strings.Count(b, "\n") < 8*(strings.Count(a, "\n")-30) {
		t.Errorf("with a discard that may be any value six are %d lines and two are %d (%v %v): the case cannot fail",
			strings.Count(b, "\n"), strings.Count(a, "\n"), err, err2)
	}
}

// WHAT A JOIN KNOWS is what both arms know: an index past the table in one arm is refused after it, one inside in both is not,
// and a back edge after it is an edge.
func TestAJoinKnowsWhatBothArmsKnow(t *testing.T) {
	body := func(hi int) string {
		return fmt.Sprintf(`export fn f(n ∈ 0..1000) (Int) {
    var k := 0
    var b := array { 0 : i ∈ 0..19 }
    if n > 1 { k := %d; b[0] := 1 } else { k := 2; b[1] := 2 }
    b[k]
}
`, hi)
	}
	if _, err := onGo(t, body(19)); err != nil {
		t.Errorf("19 and 2 of 20 entries: %v", err)
	}
	if _, err := onGo(t, body(20)); err == nil || !strings.Contains(err.Error(), "k < len") {
		t.Errorf("20 of 20 entries: want it refused naming k < len, got %v", err)
	}
	const edge = `export fn f(n ∈ 0..1000) (Int) {
    var b := array { 0 : i ∈ 0..19 }
    var s := 0
    loop k = 19 {
        s > 100 -> s
        else -> {
            if n > 7 { b[k] := 1; s := s + 1 } else { s := s + 2; b[k] := 2 }
            again(k - 1)
        }
    }
}
`
	if _, err := onGo(t, edge); err == nil || !strings.Contains(err.Error(), "0 <= k") {
		t.Errorf("a back edge after a join that drives k below 0: want it refused naming 0 <= k, got %v", err)
	}
}

// A MAP WRITTEN IN BOTH ARMS HAS A SIZE (emit/mapsize.go): between the least and the greatest of the arms'.
func TestAMapWrittenInBothArmsHasASize(t *testing.T) {
	src := func(capacity int, more string) string {
		return fmt.Sprintf(`export fn f(n ∈ 0..1000) (Int) {
    var m := map(%d)
    if n > 1 { m[1] := 2 } else { m[2] := 3%s }
    m[3] := 4
    len(m)
}
`, capacity, more)
	}
	if _, err := onGo(t, src(2, "")); err != nil {
		t.Errorf("one insert in each arm, then one, in a map of two: %v", err)
	}
	if _, err := onGo(t, src(3, "; m[4] := 5")); err != nil {
		t.Errorf("one and two, then one, in a map of three: %v", err)
	}
	if _, err := onGo(t, src(2, "; m[4] := 5")); err == nil || !strings.Contains(err.Error(), "a map's capacity requires") {
		t.Errorf("one and two, then one, in a map of two: want it refused for its capacity, got %v", err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantMapJoinOneArm = true
	_, err := onGo(t, src(2, "; m[4] := 5"))
	emit.PlantMapJoinOneArm = false
	if err != nil {
		t.Errorf("with the first arm's size it is refused too, so the case cannot fail: %v", err)
	}
	emit.PlantMapJoinUnsized = true
	_, err = onGo(t, src(2, ""))
	emit.PlantMapJoinUnsized = false
	if err == nil {
		t.Error("with no size at a join the program is accepted: the case cannot fail")
	}
}

// A RECORD'S CELL IS HANDED BACK BY A LOOP BESIDE IT (the book's finding 196), and an option's.
func TestARecordsCellIsHandedBackByALoop(t *testing.T) {
	const src = `export fn f(k ∈ 0..9) (Int) {
    var t := array { i : i ∈ 0..9 }
    var r := record { x : k, y : 2 }
    var o := if k > 7 { 'some(3) } else { 'none }
    n = loop i = 0, s = 0 { i >= 10 -> s; else -> { r.y := i; again(i + 1, s + t[i]) } }
    n + r.x + r.y + (case o { 'some(v) -> v; 'none -> 1 })
}
`
	if _, err := onGo(t, src); err != nil {
		t.Error(err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantExitsRecordWhole = true
	_, err := onGo(t, src)
	core.PlantExitsRecordWhole = false
	if err == nil {
		t.Error("with a record one of a loop's values the program is accepted: the case cannot fail")
	}
}

// A STORE AFTER A LOOP THAT FILLS THE BUFFER: the loop stands where its buffer is read, and has its length.
func TestAStoreAfterALoopThatFills(t *testing.T) {
	src := func(at string) string {
		return `export fn f(n ∈ 1..100, v ∈ 0..9) (Int) {
    var b := array { 5 : k ∈ 0..n }
    loop i = 0 { i >= n -> (); else -> { b[i] := v; again(i + 1) } }
    b[` + at + `] := 3
    b[0]
}
`
	}
	if _, err := onGo(t, src("n")); err != nil {
		t.Error(err)
	}
	if _, err := onGo(t, src("n + 1")); !says(err, "does not follow| is false here") { // open, or refuted
		t.Errorf("one past its end: want it refused, got %v", err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantTermsTableUnmeasured = true
	_, err := onGo(t, src("n"))
	emit.PlantTermsTableUnmeasured = false
	if err == nil {
		t.Error("with its length unread the program is accepted: the case cannot fail")
	}
}

// A JUMP AFTER A JOIN IS ITS ARMS' (ir/sink.go), where what stands between reads nothing of the join.
func TestAJumpIsItsArms(t *testing.T) {
	src := func(step string) string {
		return `export fn f(n ∈ 0..1000) (Int) {
    var a := 0
    var b := 0
    loop i = 0 {
        i >= n || a > 10^6 || b > 10^6 -> a + b
        else -> {
            if i mod 3 == 0 { a := a + i; b := b + 1 } else { b := b + 2 }
            again(i + ` + step + `)
        }
    }
}
`
	}
	joins := func(step string) int {
		text, err := onGo(t, src(step))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(text, "continue")
	}
	if n := joins("1"); n != 2 {
		t.Errorf("an arm each: want two jumps, got %d", n)
	}
	if n := joins("(if a > 5 { 1 } else { 2 })"); n != 1 {
		t.Errorf("a step that reads what the arms wrote: want one jump, got %d", n)
	}
	ir.PlantSinkNothing = true
	n := joins("1")
	ir.PlantSinkNothing = false
	if n != 1 {
		t.Errorf("with the join left there are %d jumps: the case cannot fail", n)
	}
	ir.PlantSinkReads = true
	_, err := onGo(t, src("(if a > 5 { 1 } else { 2 })"))
	ir.PlantSinkReads = false
	if err == nil {
		t.Error("a jump sunk past what reads the join is accepted: the case cannot fail")
	}
}
