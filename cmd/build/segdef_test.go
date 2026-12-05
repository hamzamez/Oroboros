package main

import (
	"path/filepath"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/eval"
	"oroboros/planted"
)

// A SEGMENT IS LENT TO A DEFINITION (ADR 0190 item 1): f|ᵢ is f with b[lo:hi] for its lent
// parameter, so a store is the segment's, a read and a length too, and a segment handed on
// composes, (b[lo:hi])[l:h] = b[lo + l:lo + h]. The rest of b is untouched. One answer on
// every target.
const lentSegments = `use io
fn fill(b ∈ Array(0..255) linear, v ∈ 0..255) (0..255) {
    loop i = 0 { i >= len(b) -> (); else -> { b[i] := v + b[i] mod 1; again(i + 1) } }
    len(b) mod 256
}
fn both(b ∈ Array(0..255) linear) {
    k = len(b) / 2
    x = fill(b[0:k], 65)
    y = fill(b[k:len(b)], 66)
    ignore(x + y)
}
fn all(b ∈ Array(0..255) linear) { both(b) }
export fn main() {
    var b := array { 46 : _ ∈ 0..15 }
    n = fill(b[4:9], 88)
    all(b[10:14])
    io.print_int(n)
    io.print_line(ascii(b, 0, 16))
}
`

func TestASegmentIsLentToADefinition(t *testing.T) {
	const want = "5 ....XXXXX.AABB.."
	for _, target := range []string{"go", "node", "java", "windows"} {
		if out, err := runOn(t, lentSegments, target); err != nil || out != want {
			t.Errorf("%s: %q, %v; want %q", target, out, err, want)
		}
	}
	// what its header states is owed of the segment: its length by the `where`, its elements
	// by the set, and its ends by their being a segment's
	const decl = "use io\nfn f(b ∈ Array(0..9) linear) (r ∈ Int) where len(b) > 1 ensure r <= 9 && r >= 0 { b[1] }\n" +
		"export fn main() {\n    var t := array { VALUE : _ ∈ 0..3 }\n    h = alloc(array { k : k ∈ 0..9 })\n" +
		"    n = f(t[LO:HI])\n    io.print_int(h[n])\n}\n"
	prog := func(v, lo, hi string) string {
		return strings.NewReplacer("VALUE", v, "LO", lo, "HI", hi).Replace(decl)
	}
	if out, err := runOn(t, prog("5", "1", "3"), "go"); err != nil || out != "5" {
		t.Errorf("two elements of nines at most: %q, %v", out, err)
	}
	for _, c := range []struct{ v, lo, hi, why string }{
		{"5", "2", "3", "f's `where` is false at a call"},
		{"5", "3", "5", "f requires 5 <= len(t1) at a call|t[3:5] is a segment, a part of its table, and 5 <= len(t) is false here"},
		{"500", "1", "3", "f takes a table in Array(0..9), and an element of|f's parameter b is in buffer(0..9), which is not proven here"},
	} {
		if !refusedFor(t, prog(c.v, c.lo, c.hi), "go", c.why) {
			_, err := runOnMayFail(t, prog(c.v, c.lo, c.hi), "go")
			t.Errorf("%s, [%s:%s]: want refused with %q, got %v", c.v, c.lo, c.hi, c.why, err)
		}
	}
	if useEval { // the evaluator's: a segment owed nothing of its ends, refused only at a read inside the callee
		eval.PlantSegmentUnowed = true
		_, err := runOnMayFail(t, prog("5", "3", "5"), "go")
		eval.PlantSegmentUnowed = false
		if err != nil && strings.Contains(err.Error(), "is a segment") {
			t.Errorf("eval.PlantSegmentUnowed: still said of the segment, so this test cannot see it: %v", err)
		}
	}
	// what it ensures of b' is its caller's of the segment after, and of nothing beside it
	const fill = "use io\nfn fill(b ∈ Array(0..9) linear, v ∈ 0..9) () ensure ∀ i ∈ 0..len(b) - 1 : b'[i] == v {\n" +
		"    loop k = 0 invariant 0 <= k && k <= len(b) && (∀ i ∈ 0..k - 1 : b[i] == v) {\n" +
		"        k >= len(b) -> ()\n        else -> { b[k] := v; again(k + 1) }\n    }\n}\n" +
		"export fn main() {\n    var b := array { 0 : _ ∈ 0..4 }\n    fill(b[1:3], 7)\n    assert b[AT] == 7\n    io.print_int(b[AT])\n}\n"
	for at, holds := range map[string]bool{"0": false, "1": true, "2": true, "3": false} {
		src := strings.ReplaceAll(fill, "AT", at)
		out, err := runOnMayFail(t, src, "go")
		if holds && (err != nil || out != "7") {
			t.Errorf("b[%s] == 7 after fill(b[1:3], 7): %q, %v", at, out, err)
		}
		if !holds && (err == nil || !strings.Contains(err.Error(), "an `assert` does not follow")) {
			t.Errorf("b[%s] == 7 should not follow: %q, %v", at, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantSegmentDefUnrestricted = true
	_, err := runOnMayFail(t, lentSegments, "go")
	core.PlantSegmentDefUnrestricted = false
	if err == nil || !strings.Contains(err.Error(), "is a segment, and") {
		t.Errorf("with no definition restricted the segment should be refused where it is written: %v", err)
	}
	core.PlantSegmentStoreAtStart = true
	out, _ := runOnMayFail(t, lentSegments, "go")
	core.PlantSegmentStoreAtStart = false
	if out == want {
		t.Error("with a store at p's own index the buffer should be another")
	}
	core.PlantSegmentDefUnowed = true
	_, err = runOnMayFail(t, prog("500", "1", "3"), "go")
	core.PlantSegmentDefUnowed = false
	if err == nil || strings.Contains(err.Error(), "f takes a table in") {
		t.Errorf("with the premises unowed the read past h should compile and fail: %v", err)
	}
	defer oldPath()()                                                // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantMarkEndsChain, core.PlantExitsRecordWhole = true, true // with the loop's values all handed back
	_, err = runOnMayFail(t, lentSegments, "go")
	emit.PlantMarkEndsChain, core.PlantExitsRecordWhole = false, false
	if err == nil || !strings.Contains(err.Error(), "takes apart a `build` or a `loop`") {
		t.Errorf("a mark read as a loop's exit should refuse the pattern over it: %v", err)
	}
}

// A SEGMENT AT A HOST THAT WRITES IT (ADR 0190 item 1): Go's `b[lo:hi:hi]`, JavaScript's
// `subarray`, C's address and count, and on the JVM, which has no part of an array, the
// declaration's own call over one. `os.ReadAt` into a part of a buffer is one answer on four
// hosts, and what is outside the part is as it was. A host that hands back storage of its
// own, or a JVM declaration that states no such call, refuses one, where it is written.
func TestASegmentAtAHostThatWritesIt(t *testing.T) {
	path := filepath.ToSlash(filepath.Join(t.TempDir(), "seg.txt"))
	src := `use os
use io
use result
fn at(path, off) {
    var b := array { 46 : _ ∈ 0..15 }
    read = os.ReadAt(path, off, b[4:9])
    (n, r) = read
    (b, n, case r { result.'ok(u) -> 1; result.'err(e) -> 0 })
}
fn show(path, off) {
    (t, n, ok) = at(path, off)
    io.print_line(decimal(n) ++ "," ++ decimal(ok) ++ "," ++ os.text_of(t))
}
export fn main() {
    ignore(os.WriteFile("PATH", utf8_encode("hello, world")))
    show("PATH", 1)
    show("PATH", 10)
    show("PATH-none", 0)
}
`
	src = strings.ReplaceAll(src, "PATH", path)
	const want = "5,1,....ello,....... 2,1,....ld.......... 0,0,................"
	for _, target := range []string{"go", "node", "java", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != want {
			t.Errorf("%s: %q, %v; want %q", target, out, err, want)
		}
	}
	const sorted = `use go/sort
use io
export fn main() {
    var t := array { 5, 4, 3, 2, 1, 0 }
    sort.Ints(t[1:4])
    loop i = 0 { i >= 6 -> (); else -> { io.print_int(t[i]); again(i + 1) } }
    io.print_line("")
}
`
	if out, err := runOn(t, sorted, "go"); err != nil || out != "5 2 3 4 1 0" {
		t.Errorf("sort.Ints of a part: %q, %v", out, err)
	}
	const appended = `use go/strconv
use io
export fn main() {
    var b := array { 46 : _ ∈ 0..15 }
    c = strconv.AppendBool(b[4:10], true)
    io.print_int(len(c))
}
`
	// the old's words, or the evaluator's: the window b[4:10] lent, which the answer would be written into as a value
	const why = "is a segment, and `go/strconv`.AppendBool writes what it is lent there|a part of a buffer is written by its elements, and here by a value"
	if !refusedFor(t, appended, "go", why) {
		t.Error("an append hands back storage of its own, and takes no segment")
	}
	// what a fallible host claims of the buffer it hands back it claims of the segment, and
	// the buffer is as long as it was
	const decoded = `use go/encoding/hex
use go/os as gos
use result
use io
export fn main() {
    var b := array { 46 : _ ∈ 0..15 }
    k = len(gos.Args())
    (n, r) = hex.Decode(b[4:9], array { 49, 49 })
    ignore(r)
    h = alloc(array { j : j ∈ 0..9 })
    io.print_int(h[if k > 0 { AT } else { 0 }] + len(b) + b[15])
}
`
	if out, err := runOn(t, strings.Replace(decoded, "AT", "9", 1), "go"); err != nil || out != "71" {
		t.Errorf("9 + 16 + 46: %q, %v", out, err)
	}
	past := strings.Replace(decoded, "AT", "5000", 1)
	if !refusedFor(t, past, "go", "is an indexing") {
		t.Error("nothing false follows from a segment decoded into, and 5000 is past h")
	}
	if !planted.Due(t) {
		return
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantNoHostSegment = true
	refused := refusedFor(t, sorted, "go", "writes what it is lent there")
	emit.PlantNoHostSegment = false
	if !refused {
		t.Error("with no call over a segment derived, sort.Ints should refuse one")
	}
	emit.PlantSegmentBackByResults = true
	_, err := runOnMayFail(t, past, "go")
	emit.PlantSegmentBackByResults = false
	if err == nil || strings.Contains(err.Error(), "is an indexing") {
		t.Errorf("with the whole buffer as long as its segment, the read past h should compile and fail: %v", err)
	}
	core.PlantLentSegmentUnnamed = true
	unnamed := refusedFor(t, appended, "go", why)
	core.PlantLentSegmentUnnamed = false
	if unnamed {
		t.Error("unnamed, the segment should reach the residual, and another refusal")
	}
}
