package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/planted"
)

// A SEGMENT A HOST READS IS ITS VIEW (ADR 0074, 0190): a host that is done with what it read
// when it returns, an observer or one that gives it back, is given the host's own part of
// the buffer. One whose result may be a part of it (TrimSpace) is given the segment's
// extension, so what it answered is read after the store. And where the call stands it
// reads: bound to a name before a store, it is not moved past it.
func TestASegmentAHostReadsIsItsView(t *testing.T) {
	const src = `use go/bytes
use io
fn n(t ∈ Array(0..255)) (Int) { bytes.Count(t, array { 97 }) }
export fn main() {
    var b := array { 97 : _ ∈ 0..15 }
    b[3] := 98
    k = bytes.Count(b[2:10], array { 97 })
    t = bytes.TrimSpace(b[2:5])
    b[4] := 32
    b[2] := 32
    io.print_int(k)
    io.print_int(n(b[0:4]))
    io.print_int(n(b))
    io.print_int(if len(t) > 0 { t[0] * 1000 + len(t) } else { 0 })
}
`
	const want = "7 2 13 97003"
	run := func() (string, error) { return runOnMayFail(t, src, "go") }
	if out, err := run(); err != nil || out != want {
		t.Errorf("%q, %v; want %q", out, err, want)
	}
	const once = `use go/bytes
use io
export fn main() {
    var b := array { 97 : _ ∈ 0..15 }
    t = bytes.TrimSpace(b[2:5])
    b[4] := 32
    io.print_int(len(t))
}
`
	if out, err := runOnMayFail(t, once, "go"); err != nil || out != "3" {
		t.Errorf("a read bound before a store: %q, %v", out, err)
	}
	// Σ: a table of one byte is a rune's beginning, and the premise of `1 <= size` is
	// the guard's difference
	const decode = `use go/unicode/utf8
use io
fn width(t ∈ Array(0..255), i ∈ 0..len(t)) (Int) {
    if i < len(t) {
        (r, sz) = utf8.DecodeRune(t[i:len(t)])
        w ∈ 1..4 = sz
        w
    } else { 0 }
}
export fn main() { io.print_int(width(array { 195, 169, 33 }, 0)) }
`
	if out, err := runOnMayFail(t, decode, "go"); err != nil || out != "2" {
		t.Errorf("é is two bytes: %q, %v", out, err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantSegmentReadKept = true
	out, _ := run()
	emit.PlantSegmentReadKept = false
	if out == want {
		t.Error("a view given to a host whose answer is a part of it should read what was stored after")
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantHostRuleMoved = true
	_, err := runOnMayFail(t, once, "go")
	core.PlantHostRuleMoved = false
	if err == nil || !strings.Contains(err.Error(), "after it has already been handed on") {
		t.Errorf("a call of a rule moved past the store should be refused: %v", err)
	}
}
