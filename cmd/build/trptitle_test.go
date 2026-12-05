package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

// trpTitle sets a hidden window's caption to the titles of three paths and reads it back: its length and a hash of its bytes.
const trpTitle = `use windows/winuser
use windows/windef
use llvm as x
use win/print
use title

fn show(w ∈ windef.HWND, path ∈ Array(0..255)) (Int) where len(path) <= 65536 {
    ignore(title.apply_title(w, path))
    var t := array { 0 : _ ∈ 0..63 }
    n = winuser.GetWindowTextA(w, t)
    loop i = 0, s = 0 {
        i >= n || i >= 63 -> { ignore(print.print_int(n)); ignore(print.print_int(s)); n }
        else -> again(i + 1, (s * 7 + t[i]) mod 1000003)
    }
}

export fn main() {
    case winuser.CreateWindowExA(0, "STATIC", "", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(w) -> {
            // c:\\a\\bc.txt and a 0, then what is past it; the empty path; one with no 0
            ignore(show(w, array { 99, 58, 92, 97, 92, 98, 99, 46, 116, 120, 116, 0, 92, 120 }))
            ignore(show(w, array { 0, 5 }))
            ignore(show(w, array { 120, 121 }))
            ignore(winuser.DestroyWindow(w))
        }
        'none -> ignore(print.print_int(0))
    }
}
`

// TINYRETROPAD'S TITLE IN J (examples/trp/title.oro): "bc.txt - Notepad", "Untitled - Notepad", "xy - Notepad", each hash computed
// apart. On both triples.
func TestTinyRetroPadsTitle(t *testing.T) {
	for _, target := range []string{"windows", "windows32"} {
		exe, err := besideTRP(t, trpTitle, target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		out, err := program(exe).CombinedOutput()
		if got := strings.Join(strings.Fields(string(out)), " "); err != nil || got != "16 552175 18 454730 12 341621" {
			t.Errorf("%s: %q, %v; want 16 552175 18 454730 12 341621", target, got, err)
		}
	}
	// what the module's claims need: its parameter's set a premise of its ensure, a join's component its arms' values, the length of a
	// table that is a term, and where a table was stored
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for name, p := range map[string]*bool{"PlantParamSetNoPremise": &emit.PlantParamSetNoPremise, "PlantJoinsValueUnread": &emit.PlantJoinsValueUnread,
		"PlantTermsLengthOpaque": &emit.PlantTermsLengthOpaque, "PlantStoreNoWitness": &emit.PlantStoreNoWitness} {
		*p = true
		_, err := besideTRP(t, trpTitle, "windows")
		*p = false
		if err == nil {
			t.Errorf("%s: the module is accepted, so the case cannot fail", name)
		}
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantUnwrittenCellHandedBack = true
	_, err := besideTRP(t, trpTitle, "windows")
	core.PlantUnwrittenCellHandedBack = false
	if err == nil {
		t.Error("with a cell a loop does not write a value of its own the module is accepted: the case cannot fail")
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantArgumentsEnsureForgotten = true
	_, err = besideTRP(t, trpTitle, "windows")
	core.PlantArgumentsEnsureForgotten = false
	if err == nil {
		t.Error("with the ensure of a call that is an argument forgotten the module is accepted: the case cannot fail")
	}
	for _, c := range []struct{ from, to string }{
		{"b[n + 10] := 0", "b[n + 10] := 7"}, // no 0 is stored, and the claim says there is one
		{"b[n + 10] := 0", "b[n + 11] := 0"}, // past the table
		{"n := e - s", "n := e - s + 9"},
	} {
		src := strings.Replace(trpTitle, "use title\n", "use title\n", 1)
		if _, err := besideTRPWith(t, src, "windows", c.from, c.to); err == nil {
			t.Errorf("%s for %s is accepted", c.to, c.from)
		}
	}
}
