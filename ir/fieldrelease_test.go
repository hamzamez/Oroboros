package ir

import (
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

// menuSrc lends a struct with a table field to GetMenuItemInfoA and reads the
// field back: the field's copy, made for the call (ADR 0136 item 1), and the
// table read back are one storage.
const menuSrc = `use windows/winuser

export fn f(n ∈ 0..100) (Int) {
    m = winuser.CreateMenu()
    ignore(winuser.AppendMenuA(m, 0, 7, "Open"))
    var item := record { fMask : 64, fType : 0, fState : 0, wID : 0, hSubMenu : 'none,
        hbmpChecked : 'none, hbmpUnchecked : 'none, dwItemData : 0,
        dwTypeData : alloc(array { 0 : k ∈ 0..15 }), hbmpItem : 'none }
    ok = winuser.GetMenuItemInfoA(m, 7, 0, item)
    got = item.dwTypeData
    len(got) + got[0] + ok
}
`

// A STRUCT'S TABLE FIELD IS MOVED INTO ITS CELL AND OUT AT ITS READ (ADR 0136
// item 1): the copy the call is lent is released after the last use of the
// table read back, one free more than with the copy escaping, as before
// (THE PLANTED FAULT, PlantFieldCopyEscapes), W11 accepting it. And the read is
// the copy's one owner only where it is the cell's one read of that leaf: a
// cell read twice gives no move, and with the condition planted away
// (PlantFieldReadTwice) the second read would own a storage the first still
// reads, its release freeing what the first reads after.
func TestATableFieldsCopyIsReleased(t *testing.T) {
	// the heap's releases are counted: the frame's regions are the return's (ADR 0241)
	PlantNoFrames = true
	defer func() { PlantNoFrames = false }()
	frees, err := releaseEntry(t, menuSrc)
	if err != nil {
		t.Fatal(err)
	}
	PlantFieldCopyEscapes = true
	leaked, err := releaseEntry(t, menuSrc)
	PlantFieldCopyEscapes = false
	if err != nil {
		t.Fatal(err)
	}
	// counted in the text, a release on each arm it dies on (the kept lang.release, viagen-2026-12-06): more, not one more
	if frees <= leaked {
		t.Errorf("want the copy released, more frees than with it escaping: %d against %d", frees, leaked)
	}

	tg, err := emit.LoadTargetLayers("windows", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	const st = "windows/winuser.MENUITEMINFOA"
	f := &Func{Types: []string{"int", "array (int 0 255)", "cell " + st, "array (int 0 255)", "array (int 0 255)", "int"}}
	ref := Stmt{Op: OCellRef, Type: st, Args: []V{0, 1}, Res: []V{2}}
	call := Stmt{Op: OCall, Name: "windows/winuser.GetMenuItemInfoA", Args: []V{2}, Res: []V{5}}
	read := func(res V) Stmt { return Stmt{Op: OCellGet, Lit: core.Int(1), Args: []V{2}, Res: []V{res}} }
	once := &Region{Stmts: []Stmt{ref, call, read(3)}, T: TYield}
	twice := &Region{Stmts: []Stmt{ref, call, read(3), read(4)}, T: TYield}
	c := &relCtx{tg: tg, f: f}
	if g, ok := c.fieldRead(once, 0, 1); !ok || g != 3 {
		t.Errorf("the one read of the field: want it the copy's owner, got %v %v", g, ok)
	}
	if _, ok := c.fieldRead(twice, 0, 1); ok {
		t.Error("a field read twice: want no move, its two reads one storage")
	}
	PlantFieldReadTwice = true
	_, ok := c.fieldRead(twice, 0, 1)
	PlantFieldReadTwice = false
	if !ok {
		t.Error("with the condition planted away the twice-read field should move, so the condition is what refuses it")
	}
	yielded := &Region{Stmts: []Stmt{ref, call, read(3)}, T: TYield, Args: []V{2}}
	if _, ok := c.fieldRead(yielded, 0, 1); ok {
		t.Error("a cell yielded on: want no move, the cell reaching past the region")
	}
}
