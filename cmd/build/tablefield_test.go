package build

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/llvm"
)

// A TABLE FIELD IS COPIED WITH ITS STRUCT (ADR 0136 item 1): MENUITEMINFOA's
// dwTypeData is a table and its cch the table's length, determined. The call
// passes a fresh copy of the table, typed by its field as C's char *, and
// GetMenuItemInfoA writes the item's text into the copy, which comes back with
// the struct, of the length it went with: 'O' 'n' at 0 and 3, the NUL at 4,
// 64 long, and the program's own table still 0. Each fault must fail it: the
// table passed uncopied (the program's table changes), its copy laid out at
// the word (refused by W11: given back at another size), the length unwritten (no
// text copied), and then the table read through the pointer the host left in
// the field (another region), its length forgotten at the read (refused).
func TestATableFieldIsCopiedWithItsStruct(t *testing.T) {
	const src = `use win/print
use windows/winuser
use llvm

export fn main() {
    expect 'some(m) = winuser.CreateMenu() else "no menu"
    ignore(winuser.AppendMenuA(m, 0, 7, "Open"))
    buf = alloc(array { 0 : k ∈ 0..63 })
    var mii := record { fMask : 64, fType : 0, fState : 0, wID : 0, hSubMenu : 'none, hbmpChecked : 'none,
        hbmpUnchecked : 'none, dwItemData : 0, dwTypeData : buf, hbmpItem : 'none }
    r = winuser.GetMenuItemInfoA(m, 7, 0, mii)
    t = mii.dwTypeData
    ignore(print.print_int(r))
    ignore(print.print_int(t[0]))
    ignore(print.print_int(t[3]))
    ignore(print.print_int(t[4]))
    ignore(print.print_int(buf[0]))
    ignore(print.print_int(len(t)))
}
`
	want := []int64{1, 'O', 'n', 0, 0, 64}
	same := func(n []int64) bool {
		for i := range want {
			if n[i] != want[i] {
				return false
			}
		}
		return true
	}
	for _, target := range []string{"windows", "windows32"} {
		if n := numbers(t, src, target, 6); !same(n) {
			t.Errorf("%s: GetMenuItemInfoA's text read back as %v, want %v", target, n, want)
		}
	}
	// Small numbers in a field of C's ints: typed by what they are, the copy would be of bytes. (Of bytes themselves the fault no longer shows: the copy's numbers give their width.)
	ints := func() string {
		return fieldTableRun(t, "windows", "io.print_int(held.ints(record { p : array { i + k : i ∈ 0..3 }, n : 4 }))")
	}
	if got := ints(); got != "30" {
		t.Errorf("1·1 + 2·2 + 3·3 + 4·4: %s", got)
	}
	ir.PlantTableFieldWide = true
	defer func() { ir.PlantTableFieldWide = false }()
	got := ints()
	ir.PlantTableFieldWide = false
	if got == "30" {
		t.Error("a field's table typed by its numbers and not by the field: C reads it all the same")
	}
	// cch unwritten is 0: no text is copied, and GetMenuItemInfoA rewrites
	// dwTypeData, so a table read back through the field's pointer is the
	// host's region, not the copy: a crash, or text that is no copy's
	llvm.PlantNoDeterminedLength = true
	defer func() { llvm.PlantNoDeterminedLength = false }()
	n := numbers(t, src, "windows", 6)
	if n[1] == 'O' || n[5] != 64 {
		t.Errorf("with cch unwritten the text still came back (%v): the case cannot fail", n)
	}
	llvm.PlantTableFieldPointerRead = true
	defer func() { llvm.PlantTableFieldPointerRead = false }()
	exe, err := buildAndRunNoExec(t, src, "windows")
	llvm.PlantTableFieldPointerRead = false
	llvm.PlantNoDeterminedLength = false
	if err != nil {
		t.Fatalf("with the table read through the field's pointer: %v", err)
	}
	if out, err := program(exe).CombinedOutput(); err == nil &&
		strings.Join(strings.Fields(string(out)), " ") == fmt.Sprint(n[0], " ", n[1], " ", n[2], " ", n[3], " ", n[4], " ", n[5]) {
		t.Errorf("with the table read through the field's pointer the program still answers %q: the case cannot fail", out)
	}
}

// A DETERMINED LENGTH IS CLAIMED IN ITS FIELD'S C TYPE (ADR 0136 item 1): the
// encoding is defined only where len(t) is a UINT, so a table that may be
// longer, 2·GetLastError() + 1 bytes, is refused at its claim; unclaimed, it
// builds and would hand the host a truncated capacity.
func TestADeterminedLengthIsClaimed(t *testing.T) {
	t.Parallel()
	const src = `use win/print
use windows/winuser
use windows/errhandlingapi
use llvm

export fn main() {
    expect 'some(m) = winuser.CreateMenu() else "no menu"
    n = errhandlingapi.GetLastError() * 2
    var mii := record { fMask : 64, fType : 0, fState : 0, wID : 0, hSubMenu : 'none, hbmpChecked : 'none,
        hbmpUnchecked : 'none, dwItemData : 0, dwTypeData : alloc(array { 0 : k ∈ 0..n }), hbmpItem : 'none }
    ignore(print.print_int(winuser.GetMenuItemInfoA(m, 7, 0, mii)))
}
`
	if _, err := buildAndRunNoExec(t, src, "windows"); err == nil || !strings.Contains(err.Error(), "len(dwTypeData)") {
		t.Errorf("a table whose length may pass a UINT: %v, want a refusal naming len(dwTypeData)", err)
	}
}

// OPENFILENAMEA IS THE HOST'S (ADR 0136 item 1): lpstrFile a table field,
// nMaxFile its length, lStructSize the layout's size, pack(1) on i686. With
// OFN_ENABLETEMPLATEHANDLE and no template GetOpenFileNameA fails before it
// shows a dialog, past the size check: CDERR_LOCKRESFAILURE, 8, where a wrong
// lStructSize answers CDERR_STRUCTSIZE, 1; and the buffer comes back 260 long.
// The dialog itself needs a person.
func TestOpenFileNameIsTheHosts(t *testing.T) {
	const src = `use win/print
use windows/commdlg
use llvm

export fn main() {
    var o := record { hwndOwner : 'none, lpstrInitialDir : 'none, lpstrTitle : 'none, lpstrDefExt : 'none, lpstrFilter : array { ("All Files", "*.*") }, nFilterIndex : 0, lpstrFile : alloc(array { 0 : k ∈ 0..259 }),
        Flags : 128, nFileOffset : 0, nFileExtension : 0, FlagsEx : 0 }
    r = commdlg.GetOpenFileNameA(o)
    ignore(print.print_int(r))
    ignore(print.print_int(commdlg.CommDlgExtendedError()))
    ignore(print.print_int(len(o.lpstrFile)))
}
`
	for _, target := range []string{"windows", "windows32"} {
		if n := numbers(t, src, target, 3); n[0] != 0 || n[1] != 8 || n[2] != 260 {
			t.Errorf("%s: GetOpenFileNameA answered %d, error %d, a buffer of %d", target, n[0], n[1], n[2])
		}
	}
	// On ILP32 OPENFILENAMEA's natural layout is its packed one, 76 bytes, its
	// two WORDs filling one word, so the size is the witness here
	llvm.PlantNoDeterminedSize = true
	defer func() { llvm.PlantNoDeterminedSize = false }()
	n := numbers(t, src, "windows32", 3)
	llvm.PlantNoDeterminedSize = false
	if n[1] != 1 {
		t.Errorf("with lStructSize unwritten the error is %d, not CDERR_STRUCTSIZE: the case cannot fail", n[1])
	}
}
