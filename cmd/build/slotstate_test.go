package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// buildIn builds src as a program in a directory of its own with the modules given beside it.
func buildIn(t *testing.T, src, target string, modules map[string]string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	for n, m := range modules {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(m), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(f, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "p.exe")
	return exe, run("../../targets", f, target, exe, "../../lib", false, false, "")
}

// slotState is a window whose state is an Option of a handle and two tables: what a message reads of a table is a copy, so what is
// written after it does not change it.
const slotState = `use win/print
use windows/winuser
use windows/windef
use windows/minwindef
use llvm as x

set State = record { edit ∈ Option(windef.HWND), path ∈ Array(0..255), marks ∈ Array(-5..300), dirty ∈ Bool }

fn nothing(c ∈ 0..255) (r ∈ Array(0..255)) ensure len(r) == 130 {
    var b := array { 0 : _ ∈ 0..129 }
    b[0] := c
    b[129] := 9
    b
}

fn show(s ∈ State inout, h ∈ windef.HWND) () {
    p = s.path
    q = s.marks
    s.path := nothing(98)
    ignore(print.print_int(p[0] + p[129]))
    ignore(print.print_int(if s.dirty { 1 } else { 0 }))
    ignore(print.print_int(q[0] + q[1] + q[2]))
    ignore(print.print_int(case s.edit { 'some(e) -> if e == h { 1 } else { 0 }; 'none -> -1 }))
}

fn step(s ∈ State inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    case {
        m == 32768 -> { s.path := nothing(97); s.dirty := true; s.edit := 'some(h); s.marks := array { -5, 300, 7 }; 0 }
        m == 32769 -> { show(s, h); 0 }
        m == 32770 -> { s.edit := 'none; s.marks := array { k : k ∈ 0..2 }; 0 }
        else -> winuser.DefWindowProcA(h, m, w, l)
    }
}

export fn main() {
    var s := record { edit : 'none, path : array { 0 : _ ∈ 0..129 }, marks : array { 1, 2, 3 }, dirty : false }
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "w" }
    a = winuser.RegisterClassA(wc)
    case winuser.CreateWindowExA(0, "w", "", 0, 0, 0, 0, 0, 'none, 'none, 'none, 'none) {
        'some(h) -> {
            ignore(winuser.SendMessageA(h, 32769, 0, 0))
            ignore(winuser.SendMessageA(h, 32768, 0, 0))
            ignore(winuser.SendMessageA(h, 32769, 0, 0))
            ignore(winuser.SendMessageA(h, 32770, 0, 0))
            ignore(winuser.SendMessageA(h, 32769, 0, 0))
        }
        'none -> ()
    }
}
`

// A WINDOW'S STATE HOLDS AN OPTION AND A TABLE (ADR 0199), on both triples; a component read is that component's, a table a copy; a
// definition lent the state is specialized to it and kept.
func TestAWindowKeepsATable(t *testing.T) {
	defer oldPath()() // the old compiler's keeping (ADR 0113), which the evaluator's outlining by shape replaces (step 3): it goes at 5(e1)
	const want = "0 0 6 -1 106 1 302 1 107 1 3 -1"
	for _, target := range []string{"windows", "windows32"} {
		exe, err := buildIn(t, slotState, target, nil)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		out, err := program(exe).CombinedOutput()
		if got := strings.Join(strings.Fields(string(out)), " "); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", target, got, err, want)
		}
	}
	kept := false
	for n := range ir.LastKept() {
		kept = kept || strings.HasPrefix(n, "show~at")
	}
	if !kept {
		t.Errorf("show, lent the window's state, is kept nowhere: %v", ir.LastKept())
	}
	// the faults
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantKeptTableShared = true
	exe, err := buildIn(t, slotState, "windows", nil)
	core.PlantKeptTableShared = false
	if err == nil {
		out, _ := program(exe).CombinedOutput()
		if got := strings.Join(strings.Fields(string(out)), " "); got == want {
			t.Error("with a table read as the state's own memory the answers are right: the case cannot fail")
		}
	}
	for what, p := range map[string]*bool{"no table in the state": &core.PlantSlotNoTable, "a rule left at a host's argument": &ir.PlantClaimRuleLeft} {
		*p = true
		_, err := buildIn(t, slotState, "windows", nil)
		*p = false
		if err == nil {
			t.Errorf("%s: accepted, so the case cannot fail", what)
		}
	}
	core.PlantSlotInlined = true
	_, err = buildIn(t, slotState, "windows", nil)
	core.PlantSlotInlined = false
	for n := range ir.LastKept() {
		if strings.HasPrefix(n, "show") {
			t.Errorf("with no definition specialized %s is kept: the case cannot fail", n)
		}
	}
	if err != nil {
		t.Errorf("inlined, %v", err)
	}
	// what is refused
	for _, c := range []struct{ what, from, to, msg string }{
		{"a table of another length", "s.marks := array { -5, 300, 7 }", "s.marks := array { -5, 300 }", "len(marks)"},
		{"an element out of its set", "s.marks := array { -5, 300, 7 }", "s.marks := array { -5, 301, 7 }", "-5..300"},
		{"a table of no constant length", "path : array { 0 : _ ∈ 0..129 }", "path : nothing(0)", "its length is a constant"},
		{"an Option of text", "edit ∈ Option(windef.HWND)", "edit ∈ Option(String)", "a callback's state is a record of"},
		{"a read past the table's end", "p[0] + p[129]", "p[0] + p[130]", "130 < len"},
	} {
		src := strings.Replace(slotState, c.from, c.to, 1)
		if c.what == "an Option of text" {
			src = strings.NewReplacer("s.edit := 'some(h)", "s.edit := 'some(\"x\")", "if e == h { 1 } else { 0 }", "len(e)").Replace(src)
		}
		if _, err := buildIn(t, src, "windows", nil); err == nil || !strings.Contains(err.Error(), c.msg) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.msg, err)
		}
	}
}

// keptModule is a module whose definitions are kept: one tested, of an argument with an effect; one that answers the unit in an arm; one
// whose `where` is a constant's value; one that gives its byte table to a host and reads none of it.
const keptModule = `use win/print
use windows/winuser
use windows/windef
pub cap = 128
pub fn next(e ∈ 0..100, what ∈ Array(0..255)) (Bool) where len(what) == cap {
    ignore(print.print_int(what[e % 128]))
    ignore(print.print_int(what[127]))
    ignore(print.print_int(what[e % 5]))
    ignore(print.print_int(what[e % 4]))
    e > 3
}
pub fn titled(h ∈ windef.HWND, text ∈ Array(0..255)) (Bool) where ∃ i ∈ 0..len(text) - 1 : text[i] == 0 {
    a = winuser.SetWindowTextA(h, text)
    b = winuser.SetWindowTextA(h, text)
    a + b > 0
}
pub fn filled(t ∈ Array(0..255), c ∈ 0..255) (Array(0..255)) where len(t) == cap {
    var b := array { t[k] : k ∈ 0..len(t) - 1 }
    b[cap - 1] := c
    b
}
pub fn said(n ∈ 0..100) () {
    ignore(print.print_int(n))
    ignore(print.print_int(n + 1))
    ignore(print.print_int(n + 2))
    ignore(print.print_int(n + 3))
}
pub fn all(e ∈ 0..100, what ∈ Array(0..255)) (0..10000) where len(what) == cap {
    if next(e, what) { said(e) } else { () }
    if next({ ignore(print.print_int(7)); e }, what) { 1 } else { 2 }
}
`

const keptMain = `use win/print
use windows/winuser
use windows/windef
use mm
use llvm as x
export fn main() {
    t = {
        var b := array { 1 : _ ∈ 0..127 }
        b[127] := 0
        b
    }
    case winuser.CreateWindowExA(0, "STATIC", "x", 0, 0, 0, 30, 20, 'none, 'none, 'none, 'none) {
        'some(h) -> ignore(print.print_int(if mm.titled(h, t) { 1 } else { 0 }))
        'none -> ()
    }
    ignore(print.print_int(mm.all(5, t)))
    u = mm.filled(t, 9)
    ignore(print.print_int(u[127] + u[0]))
}
`

// A KEPT CALL IS TESTED (the book's finding 211): one with a `where` in a condition has a normal form, the call under its mark, marked
// once; an argument with an effect is bound; a unit in an arm is the unit; a formula's constant is its value; a parameter's sort chooses
// a C string's variant. Each was a definition inlined, and the first the whole program.
func TestAKeptCallIsTested(t *testing.T) {
	defer oldPath()() // the old compiler's keeping (ADR 0113), which the evaluator's outlining by shape replaces (step 3): it goes at 5(e1)
	defer func(k int) { ir.KeepThreshold = k }(ir.KeepThreshold)
	ir.KeepThreshold = 1
	mods := map[string]string{"mm.oro": keptModule}
	const want = "1 1 0 1 1 5 6 7 8 7 1 0 1 1 1 10"
	exe, err := buildIn(t, keptMain, "windows", mods)
	if err != nil {
		t.Fatal(err)
	}
	kept := ir.LastKept()
	for _, n := range []string{"mm.next", "mm.titled", "mm.said", "mm.all", "mm.filled"} {
		if !kept[n] {
			t.Errorf("%s is not kept: %v", n, kept)
		}
	}
	out, err := program(exe).CombinedOutput()
	if got := strings.Join(strings.Fields(string(out)), " "); err != nil || got != want {
		t.Errorf("%q, %v; want %q", got, err, want)
	}
	for what, c := range map[string]struct {
		plant *bool
		drops string
	}{
		"a call marked each time": {&core.PlantKeptMarkedAgain, "mm.all"},
		"an effect in place":      {&core.PlantKeptImpureRefused, "mm.all"},
		"a unit as zero":          {&emit.PlantKeptUnitIsZero, "mm.all"},
		"a constant's name":       {&ir.PlantKeptConstantUnread, "mm.filled"},
		"a parameter by its uses": {&emit.PlantCStrParamUnread, "mm.titled"},
	} {
		*c.plant = true
		_, err := buildIn(t, keptMain, "windows", mods)
		*c.plant = false
		if ir.LastKept()[c.drops] {
			t.Errorf("%s: %s is kept (%v), so the case cannot fail", what, c.drops, err)
		}
	}
}
