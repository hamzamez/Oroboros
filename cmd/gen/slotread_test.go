package main

import (
	"os"
	"path/filepath"
	"testing"

	"oroboros/core"
)

// A COMPONENT OF A WINDOW'S STATE IS READ ALONE (ADR 0199): `s.n` is n's load, and `s.n := e` its store, whatever table stands beside it.
func TestAStatesComponentIsReadAlone(t *testing.T) {
	const src = `use windows/winuser
use windows/windef
use windows/minwindef
use llvm as x
set State = record { n ∈ 0..1000, path ∈ Array(0..255) }
fn step(s ∈ State inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    k = s.n
    if m == 1024 && k < 1000 { s.n := k + 1; 0 } else { winuser.DefWindowProcA(h, m, w, l) }
}
export fn main() {
    var s := record { n : 0, path : array { 0 : _ ∈ 0..259 } }
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "w" }
    ignore(winuser.RegisterClassA(wc))
}
`
	text := func() string {
		dir := t.TempDir()
		f := filepath.Join(dir, "p")
		if err := os.WriteFile(f+".oro", []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", f+".oro", "windows", f+".ll", "a", "../../lib", false, ""); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(f + ".ll")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	whole := text()
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantSlotReadWhole = true
	planted := text()
	core.PlantSlotReadWhole = false
	if len(planted) <= len(whole) {
		t.Errorf("read whole, the state's text is %d bytes and alone %d: the case cannot fail", len(planted), len(whole))
	}
}
