package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT IS GIVEN OF AN OBJECT IS TAKEN WITH IT, GlobalLock(h) and GlobalUnlock(h, p), and the two go through a loop together. Asked apart, where the object came from and where the address did, one value made in every round
// was one object, and the address of the round before was given back with the handle of this one, on the four targets' compilers since 2026-12-22. And a right program whose handle has two origins was refused.
func TestAKeyIsGivenBackWithItsOwn(t *testing.T) {
	planted.Beside(t)
	const (
		head = `use windows/winbase
use windows/minwindef
fn pick(i, h ∈ minwindef.HGLOBAL, g ∈ minwindef.HGLOBAL) { if i % 2 == 0 { h } else { g } }
fn shut(h ∈ minwindef.HGLOBAL, k) () { case k { 'none -> (); 'some(p) -> ignore(winbase.GlobalUnlock(h, p)) } }
export fn f(h ∈ minwindef.HGLOBAL, g ∈ minwindef.HGLOBAL, n ∈ 0..9) (Int) {
`
		why = "its own h is not known to be the same one"
	)
	before := head + "    loop i = 0, k = 'none { else -> { b = pick(i, h, g); shut(b, k); if i >= 5 { 0 } else { again(i + 1, winbase.GlobalLock(b)) } } }\n}\n"
	carried := head + "    loop i = 0, b = h, k = 'none { i >= 5 -> { shut(b, k); 0 }; else -> { c = pick(i, h, g); shut(b, k); again(i + 1, c, winbase.GlobalLock(c)) } }\n}\n"
	cases := []struct{ what, src, why string }{
		{"the address of the round before, this round's handle", before, why},
		{"each carried with its own", carried, ""},
		{"the handle carried, and its address with the next", head + "    loop i = 0, b = h, k = 'none { i >= 5 -> { shut(b, k); 0 }; else -> { c = pick(i, h, g); shut(c, k); again(i + 1, c, winbase.GlobalLock(c)) } }\n}\n", why},
		{"one handle in every round", head + "    loop i = 0, k = 'none { i >= 5 -> { shut(h, k); 0 }; else -> { shut(h, k); again(i + 1, winbase.GlobalLock(h)) } }\n}\n", ""},
		{"one of two, the same both times", head + "    b = pick(n, h, g); shut(b, winbase.GlobalLock(b)); 0\n}\n", ""},
		{"one of two, chosen twice", head + "    shut(pick(n, h, g), winbase.GlobalLock(pick(n + 1, h, g))); 0\n}\n", why},
		{"in a pattern over two", head + "    a = if n > 3 { 'some(h) } else { 'none }\n    b = if n > 5 { 'some(g) } else { 'none }\n    case (a, b) { ('some(x), 'some(_)) -> { shut(x, winbase.GlobalLock(x)); 1 }; else -> 2 }\n}\n", ""},
	}
	for _, c := range cases {
		if _, err := genWin(t, c.src); c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.why, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPairOfAnotherRound = true
	_, err := genWin(t, before)
	ir.PlantPairOfAnotherRound = false
	if err != nil {
		t.Errorf("PlantPairOfAnotherRound: %v, so the test cannot see the rule", err)
	}
	ir.PlantPairApart = true
	_, err = genWin(t, carried)
	ir.PlantPairApart = false
	if err == nil {
		t.Error("PlantPairApart: what is carried with its own is accepted all the same")
	}
}

// WHAT A WINDOW KEEPS OF AN ADDRESS SAYS NOT WHAT IT IS THE ADDRESS OF: kept in one message and given up in another with some handle, it was accepted with any.
func TestAKeyKeptInAStateIsOfNoKnownObject(t *testing.T) {
	planted.Beside(t)
	window := func(stop string) string {
		return `use windows/winuser
use windows/windef
use windows/minwindef
use windows/winbase
use windows/libloaderapi
set S = record { at ∈ Option(winbase.Locked) }
fn loaded(r ∈ minwindef.HRSRC) (Option(minwindef.HGLOBAL)) { libloaderapi.LoadResource('none, r) }
fn step(s ∈ S inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) where winuser.message(m, w, l) {
    case winbase.FindResourceA('none, "ONE", "TEXT") {
        'none -> winuser.DefWindowProcA(h, m, w, l)
        'some(r) -> case loaded(r) {
            'none -> 0
            'some(b) -> case {
                m == 957 -> { ` + stop + `; 0 }
                else -> case winbase.GlobalLock(b) {
                    'none -> 0
                    'some(p) -> { case s.at { 'some(_) -> ignore(winbase.GlobalUnlock(b, p)); 'none -> { s.at := 'some(p) } }; 0 }
                }
            }
        }
    }
}
export fn main() {
    var s := record { at : 'none }
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroPairs" }
    ignore(winuser.RegisterClassA(wc))
}
`
	}
	wrong := window("case s.at { 'some(p) -> { s.at := 'none; ignore(winbase.GlobalUnlock(b, p)) }; 'none -> () }")
	if _, err := genWin(t, wrong); err == nil || !strings.Contains(err.Error(), "which the program's state had") {
		t.Errorf("another handle than its own: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantKeptKeyIsAnys = true
	_, err := genWin(t, wrong)
	ir.PlantKeptKeyIsAnys = false
	if err != nil {
		t.Errorf("PlantKeptKeyIsAnys: %v, so the test cannot see the rule", err)
	}
}
