package build

import (
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	planted.Beside(t)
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
	// (what the old compiler kept, a definition specialized to the window's slot, and the faults of that keeping went with it
	// at step 5(e1): the evaluator stages each call)
	// a table of a constant length its maker promises (nothing's `ensure len(r) == 130`) is one (a gain: the old compiler read
	// only a literal's)
	if _, err := buildIn(t, strings.Replace(slotState, "path : array { 0 : _ ∈ 0..129 }", "path : nothing(0)", 1), "windows", nil); err != nil {
		t.Errorf("a table whose maker promises its length: %v", err)
	}
	// what is refused
	for _, c := range []struct{ what, from, to, msg string }{
		{"a table of another length", "s.marks := array { -5, 300, 7 }", "s.marks := array { -5, 300 }", "len(marks)|keeps marks's table at its length, 3 (ADR 0199)"},
		{"an element out of its set", "s.marks := array { -5, 300, 7 }", "s.marks := array { -5, 301, 7 }", "-5..300"},
		{"an Option of text", "edit ∈ Option(windef.HWND)", "edit ∈ Option(String)", "a callback's state is a record of"},
		{"a read past the table's end", "p[0] + p[129]", "p[0] + p[130]", "130 < len|a table[130] is an indexing, and its index is outside it"},
	} {
		src := strings.Replace(slotState, c.from, c.to, 1)
		if c.what == "an Option of text" {
			src = strings.NewReplacer("s.edit := 'some(h)", "s.edit := 'some(\"x\")", "if e == h { 1 } else { 0 }", "len(e)").Replace(src)
		}
		if _, err := buildIn(t, src, "windows", nil); !says(err, c.msg) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.msg, err)
		}
	}
	// A HANDLE IS A LEAF OF A CALLBACK'S STATE, the host's pointer (ADR 0146): with handles refused there, as before, the window's
	// Option of a handle is refused (its witness was TinyRetroPad's Find until that program left the repository, 2026-12-21)
	if planted.Due(t) {
		emit.PlantHandleNoState = true
		_, err := buildIn(t, slotState, "windows", nil)
		emit.PlantHandleNoState = false
		if !says(err, "a callback's state is a record of") {
			t.Errorf("with no handle in a callback's state, want the window refused, got %v: the case cannot fail", err)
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
	defer func(k int) { eval.OutlineAt = k }(eval.OutlineAt)
	eval.OutlineAt = 1
	mods := map[string]string{"mm.oro": keptModule}
	const want = "1 1 0 1 1 5 6 7 8 7 1 0 1 1 1 10"
	exe, err := buildIn(t, keptMain, "windows", mods)
	if err != nil {
		t.Fatal(err)
	}
	out, err := program(exe).CombinedOutput()
	if got := strings.Join(strings.Fields(string(out)), " "); err != nil || got != want {
		t.Errorf("%q, %v; want %q", got, err, want)
	}
}
