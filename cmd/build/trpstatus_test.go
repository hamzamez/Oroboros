package main

import (
	"fmt"
	"strings"
	"testing"

	"oroboros/emit"
)

// trpStatus shows a caret's line and column in another window's text.
const trpStatus = `use win/print
use windows/winuser
use windows/windef
use windows/richedit
use windows/libloaderapi
use status
use llvm as x
fn bit(b) { if b { 1 } else { 0 } }
export fn main() {
    ignore(bit(case libloaderapi.LoadLibraryA("Msftedit.dll") { 'some(m) -> true; 'none -> false }))
    case richedit.Create(0, "", 4, 0, 0, 300, 200, 'none) {
        'some(e) -> case winuser.CreateWindowExA(0, "STATIC", "", 0, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
            'some(bar) -> {
                ignore(winuser.SetWindowTextA(richedit.window(e), "ab\r\ncde\r\nf"))
                ignore(richedit.ExSetSel(e, record { cpMin : 5, cpMax : 5 }))
                ignore(print.print_int(bit(status.update_status(e, bar, false))))
                ignore(print.print_int(bit(status.update_status(e, bar, true))))
                var t := array { 0 : _ ∈ 0..63 }
                n = winuser.GetWindowTextA(bar, t)
                loop i = 0 { i >= n || i >= 63 -> (); else -> { ignore(print.print_int(t[i])); again(i + 1) } }
            }
            'none -> ()
        }
        'none -> ignore(print.print_int(0))
    }
}
`

// TINYRETROPAD'S STATUS LINE IN J (examples/trp/status.oro), on both triples: the caret after "ab", a line's end and "cd" is at line 2, column 3.
func TestTinyRetroPadsStatusLine(t *testing.T) {
	for _, target := range []string{"windows", "windows32"} {
		exe, err := besideTRP(t, trpStatus, target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		out, err := program(exe).CombinedOutput()
		text := ""
		f := strings.Fields(string(out))
		for i, c := range f {
			var n int
			fmt.Sscan(c, &n)
			if i >= 2 {
				text += string(rune(n))
			}
		}
		if err != nil || len(f) < 2 || f[0] != "1" || f[1] != "1" || text != "Ln 2, Col 3" {
			t.Errorf("%s: %q, %v (%q); want Ln 2, Col 3", target, f, err, text)
		}
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	emit.PlantNumeralOpaque = true
	_, err := besideTRP(t, trpStatus, "windows")
	emit.PlantNumeralOpaque = false
	if err == nil {
		t.Error("with a numeral known nothing of the module is accepted: the case cannot fail")
	}
	for _, c := range []struct{ from, to string }{
		{`decimal(l) ++ ", Col "`, "decimal(l) ++ string_of(0)"}, // a NUL in the text
		{"if l < 0 || l > 2^31 - 2", "if l > 2^31 - 2"},          // a line no message has
		{"cr.cpMax - first + 1 }", "cr.cpMax - first - 1 }"},     // a column below 1, and the claim says there is none
	} {
		if _, err := besideTRPWith(t, trpStatus, "windows", c.from, c.to); err == nil {
			t.Errorf("%q for %q is accepted", c.to, c.from)
		}
	}
}
