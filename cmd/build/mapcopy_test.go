package build

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// The four programs of ADR 0216: a map of integers copied and written, its source unchanged; a map carried through a loop,
// each round's copy written; a map keyed by strings copied, its keys the copy's own; a copy of a map a definition is given.
const copyIntsSrc = `use io

export fn main() {
    m = { var m := map(16); m[1] := 10; m }
    var c := m
    c[1] := 11
    c[2] := 22
    io.print_int((case m[1] { 'some(v) -> v; 'none -> 0 }) * 100 + (case c[1] { 'some(v) -> v; 'none -> 0 }) + len(c) * 1000 + len(m) * 10000)
}
`

const copyLoopSrc = `use io

export fn main() {
    m = loop i = 0, acc = { var e := map(16); e } {
        i >= 5 -> acc
        else -> again(i + 1, { var n := acc; n[i % 3] := ((case n[i % 3] { 'some(v) -> v; 'none -> 0 }) + 1) % 1000; n })
    }
    io.print_int((case m[0] { 'some(v) -> v; 'none -> 0 }) * 100 + (case m[1] { 'some(v) -> v; 'none -> 0 }) * 10 + len(m))
}
`

const copyStringsSrc = `use io

export fn main() {
    m = { var m := map(16); m["a"] := 1; m["bb"] := 2; m }
    var c := m
    c["a"] := 10
    c["ccc"] := 3
    io.print_int((case m["a"] { 'some(v) -> v; 'none -> 0 }) * 1000 + (case c["a"] { 'some(v) -> v; 'none -> 0 }) * 10 + len(c) + len(m) * 100000)
}
`

const copyParamSrc = `use io

fn more(m ∈ Map(Int, Int)) (Int) {
    var c := m
    c[7] := 70
    len(c) * 100 + (case m[7] { 'some(v) -> v; 'none -> 0 })
}

export fn main() {
    m = { var m := map(16); m[1] := 10; m[2] := 20; m }
    io.print_int(more(m) * 10 + len(m))
}
`

// heldTableSrc copies a table a name still reads into a var lent to a definition that stores: the copy is the var's, and the
// name reads the table as it was (mapvalue-2026-12-07's finding, a correct program P3 had refused).
const heldTableSrc = `use io

fn make() { var t := array { 0 : _ ∈ 0..3 }; t[1] := 5; t }
fn put(b ∈ Array(0..100) inout, i ∈ 0..3) { b[i] := 7 }

export fn main() {
    before = make()
    var after := before
    put(after, 2)
    io.print_int(before[2] * 100 + after[2] * 10 + after[1])
}
`

// heldDirectSrc begins a var with a table a name still reads and stores into the var itself.
const heldDirectSrc = `use io

fn make() { var t := array { 0 : _ ∈ 0..3 }; t[1] := 5; t }

export fn main() {
    before = make()
    var after := before
    after[2] := 7
    io.print_int(before[2] * 100 + after[2] * 10 + before[1])
}
`

// heldAwaySrc takes a held table by other ways than the name written after the `:=`: handed back by a definition, a record's part, a name read once in a function called twice, and in a loop's round. Each but the third was refused by P3, its table moved.
const heldAwaySrc = `use io
use os

fn made(n ∈ 1..9) (r ∈ Array(0..100)) { var u := array { 0 : _ ∈ 0..n - 1 }; u[0] := n; u }
fn id(t) { t }
fn of(t ∈ Array(0..100)) (0..100) { if len(t) > 0 { t[0] } else { 0 } }

export fn main() {
    n = len(os.Args()) % 2 + 1
    y = made(n)
    var u := id(y)
    if len(u) > 0 { u[0] := 5 } else { () }
    p = record { t : made(n) }
    var v := array { 7 : _ ∈ 0..n }
    v := p.t
    if len(v) > 0 { v[0] := 6 } else { () }
    z = made(n)
    f = fn(k ∈ 0..9) { var w := z; if len(w) > 0 { w[0] := of(w) + k; w[0] } else { 0 } }
    a = f(1)
    b = f(2)
    q = made(n)
    var s := 0
    loop k = 0 { k > 1 -> (); else -> { var w := q; if len(w) > 0 { w[0] := (of(w) + k) % 9; s := s % 50 + w[0] } else { () }; again(k + 1) } }
    io.print_int(of(y) * 10000000 + of(u) * 1000000 + of(p.t) * 100000 + of(v) * 10000 + a * 1000 + b * 100 + s)
}
`

// A TABLE A NAME STILL HOLDS IS COPIED, NEVER MOVED: a binder used elsewhere in its scope keeps its value, so a var begun with
// it, or a cell lent to a definition that writes it, holds a copy (heldBy, by the reader's count of the binder's uses, eval/syn.go).
// THE PLANTED FAULTS: the held table moved, and the borrow lending the frozen table as it is; each refused.
func TestATableANameHoldsIsCopied(t *testing.T) {
	planted.Beside(t)
	for _, target := range []string{"go", "windows"} {
		if got, err := runOn(t, heldTableSrc, target); err != nil || got != "75" {
			t.Errorf("%s: %q, %v; want 75", target, got, err)
		}
	}
	for _, target := range []string{"go", "windows"} {
		if got, err := runOn(t, heldDirectSrc, target); err != nil || got != "75" {
			t.Errorf("%s, the var written itself: %q, %v; want 75", target, got, err)
		}
		if got, err := runOn(t, heldAwaySrc, target); err != nil || got != "25263405" {
			t.Errorf("%s, taken by another way: %q, %v; want 25263405", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name  string
		plant *bool
		src   string
	}{{"moved", &eval.PlantAdoptHeldMoved, heldDirectSrc}, {"moved by another way", &eval.PlantAdoptHeldMoved, heldAwaySrc}, {"lent unowned", &eval.PlantBorrowUnowned, heldTableSrc}} {
		*c.plant, eval.PlantValueStored = true, true                    // a store into a table that is a value goes into its copy too (ADR 0216), which would hide either
		eval.PlantWriteUnforeseen = c.plant == &eval.PlantBorrowUnowned // and one that is written later is copied before it is lent
		got, err := runOnMayFail(t, c.src, "go")
		*c.plant, eval.PlantValueStored, eval.PlantWriteUnforeseen = false, false, false
		if err == nil && (got == "75" || got == "25263405") {
			t.Errorf("the held table %s: Go still printed %q", c.name, got)
		}
	}
}

// A MAP VALUE INTO A VAR IS A COPY (ADR 0216, hamza 2026-12-07: "if passed linear you can modify it, if not you can't and it
// will be copied"): on every target the copy's writes leave its source as it was, the hosts' clones and windows' copy of the
// table of cells, a string key copied with it. And the book's chapter 16 example, a map value lent to a definition that
// inserts, its copy made at the write. THE PLANTED FAULTS: the copy sharing its source, and the answers change; on windows
// the copy's table left frozen as its term answers it, and a live map's table typed as an array, each refused by W7.
func TestAMapValueIntoAVarIsACopy(t *testing.T) {
	want := map[string]string{copyIntsSrc: "13011", copyLoopSrc: "223", copyStringsSrc: "201103", copyParamSrc: "3002"}
	targets := []string{"go", "windows"}
	if _, err := exec.LookPath("node"); err == nil {
		targets = append(targets, "js")
	}
	if _, err := exec.LookPath("javac"); err == nil {
		targets = append(targets, "java")
	}
	for _, target := range targets {
		for src, w := range want {
			if got, err := runOn(t, src, target); err != nil || got != w {
				t.Errorf("%s: %q, %v; want %s", target, got, err, w)
			}
		}
	}
	book, err := os.ReadFile("../../docs/book/code/state/map-value.oro")
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"go", "windows"} {
		if got, err := runOn(t, string(book), target); err != nil || got != "2 3 3 4" {
			t.Errorf("chapter 16's map value on %s: %q, %v; want 2 3 3 4", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantMapCopyShares = true
	got, err := runOnMayFail(t, copyIntsSrc, "go")
	eval.PlantMapCopyShares = false
	if err == nil && got == "13011" {
		t.Errorf("a copy sharing its source: Go still printed %q", got)
	}
	ir.PlantMapCopyFrozen = true
	_, err = runOnMayFail(t, copyLoopSrc, "windows")
	ir.PlantMapCopyFrozen = false
	if err == nil || !strings.Contains(err.Error(), "W7") {
		t.Errorf("the copy's table frozen: want W7's refusal, got %v", err)
	}
	ir.PlantLiveMapArrayTyped = true
	_, err = runOnMayFail(t, string(book), "windows")
	ir.PlantLiveMapArrayTyped = false
	if err == nil || !strings.Contains(err.Error(), "W7") {
		t.Errorf("a live map typed as an array: want W7's refusal, got %v", err)
	}
}
