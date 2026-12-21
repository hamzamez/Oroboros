package build

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A STRUCT THE HOST KEEPS (ADR 0191, core/keptstruct.go). FindTextA keeps &fr past the call: the cell is main's own block's,
// its slot in Windows' layout, and the program reads in the window procedure what the dialog wrote.
func TestAStructTheHostKeeps(t *testing.T) {
	text, err := os.ReadFile("../../examples/native/find-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	find := string(text)
	for _, target := range []string{"windows", "windows32"} {
		if got, err := runOn(t, find, target); err != nil || got != "7 1 621 64" {
			t.Errorf("%s: %q, %v; want 7 1 621 64", target, got, err)
		}
	}
	// its constants unwritten, the host refuses the struct: CDERR_STRUCTSIZE
	emit.PlantKeptStructUninit = true
	got, err := runOn(t, find, "windows")
	emit.PlantKeptStructUninit = false
	if err != nil || got != "1" {
		t.Errorf("with its size unwritten: %q, %v; want CDERR_STRUCTSIZE, 1: the case cannot fail", got, err)
	}
	// A FIELD IS READ AS A VALUE AND WRITTEN ALONE. The host keeps fr (never called here, and the compiler does
	// not know it): the table read before the buffer is written again is what it was.
	src := func(body string) string {
		return `use win/print
use windows/winuser
use windows/commdlg
use llvm

fn show(fr ∈ commdlg.FINDREPLACEA inout) { ignore(commdlg.FindTextA(fr)) }

export fn main() {
    var fr := record { hwndOwner : 'none, Flags : 5, lpstrFindWhat : alloc(array { k + 1 : k ∈ 0..7 }),
        lpstrReplaceWith : alloc(array { 9 : k ∈ 0..4 }) }
` + body + `
    if winuser.RegisterWindowMessageA("oro kept") == 0 { show(fr) } else { () }
}
`
	}
	const reads = `    t = fr.lpstrFindWhat
    fr.lpstrFindWhat := alloc(array { 50 + k : k ∈ 0..7 })
    u = fr.lpstrFindWhat
    fr.Flags := 8
    ignore(print.print_int(t[0] * 1000 + u[7]))
    ignore(print.print_int(fr.Flags))
    r = fr.lpstrReplaceWith
    ignore(print.print_int(r[4] * 100 + len(r)))
    case fr.hwndOwner { 'some(h) -> ignore(print.print_int(1)); 'none -> ignore(print.print_int(0)) }`
	// OWED (step 5(e1), the old compiler's pin lifted): the evaluator refuses this correct program, the struct given to the
	// host in one arm, its slot made there and the join meeting two storages ("a choice gives two places' storage"), where
	// the old compiler answered 1057 8 905 0. Built, this states its answer.
	for _, target := range []string{"windows", "windows32"} {
		if got, err := runOnMayFail(t, src(reads), target); err == nil {
			t.Errorf("%s: it compiles now (%q): state its answer, 1057 8 905 0, and record the gap closed", target, got)
		}
	}
	for what, c := range map[string]struct{ src, reason string }{
		"a definition's cell": {`use windows/commdlg
fn f() { var fr := record { hwndOwner : 'none, Flags : 5, lpstrFindWhat : alloc(array { 0 : k ∈ 0..7 }), lpstrReplaceWith : alloc(array { 0 : k ∈ 0..7 }) }
    ignore(commdlg.FindTextA(fr)) }
export fn main() { f() }
`, "is of a scope that runs more than once, or is not the entry point's"},
		"a value": {`use windows/commdlg
export fn main() {
    ignore(commdlg.FindTextA(record { hwndOwner : 'none, Flags : 5, lpstrFindWhat : alloc(array { 0 : k ∈ 0..7 }), lpstrReplaceWith : alloc(array { 0 : k ∈ 0..7 }) }))
}
`, "keeps the address of the struct it is given here|is a struct the host keeps, and takes a cell; a record is none"},
		// (refused first by the gap owed above, the struct given in one arm: each reason stated once that is closed)
		"a buffer of another length": {src(`    fr.lpstrFindWhat := alloc(array { 1 : k ∈ 0..8 })`), "len(lpstrFindWhat)|a host keeps the address of the struct"},
		"a buffer whose length is data": {strings.Replace(src(""), "alloc(array { k + 1 : k ∈ 0..7 })",
			"alloc(array { 1 : k ∈ 0..winuser.RegisterWindowMessageA(\"q\") })", 1), "its length is a constant|a host keeps the address of the struct"},
	} {
		if _, err := buildAndRunNoExec(t, c.src, "windows"); !says(err, c.reason) {
			t.Errorf("%s: want it refused as %q, got %v", what, c.reason, err)
		}
	}
}
