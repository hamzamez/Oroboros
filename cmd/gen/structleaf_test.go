package main

import (
	"strings"
	"testing"

	"oroboros/core"
)

// A STRUCT'S FIELDS ARE IN THEIR SETS where a call encodes it (the book's finding 207): by its address, a nested one, by value, and lent to be
// written, a cell's value or one written out. A C field of fewer bits holds another number, and nothing claimed it: 2^40 at a LONG
// compiled.
func TestAStructsFieldsAreClaimed(t *testing.T) {
	src := func(use string) string {
		return `use win/print
use windows/winuser
use windows/windef
use windows/richedit
use windows/wingdi
use windows/commdlg
use llvm as x
export fn main() {
    case richedit.Create(0, "x", 0, 0, 0, 30, 20, 'none) {
        'some(e) -> {
            k = winuser.GetTextLength(richedit.window(e))
            m = if k < 0 || k > 1000 { 0 } else { k }
            ignore(m)
            ` + use + `
        }
        'none -> ()
    }
}
`
	}
	const rect = "record { left : 0, top : 0, right : 10, bottom : 10 }"
	const pd = "var pd := record { hwndOwner : 'none, hDevMode : 'none, hDevNames : 'none, hDC : 'none, Flags : FLAGS, nFromPage : 0, nToPage : 0, nMinPage : 0, nMaxPage : 0, nCopies : 1 }\n            ignore(commdlg.PrintDlgA(pd))"
	for _, c := range []struct{ what, use, yes, no string }{
		{"by its address", "ignore(richedit.ExSetSel(e, record { cpMin : V, cpMax : 0 }))", "m", "k"},
		{"a literal", "ignore(richedit.ExSetSel(e, record { cpMin : V, cpMax : 0 }))", "2^31 - 1", "2^31"},
		{"a nested record", "ignore(winuser.PtInRect(record { left : V, top : 0, right : 10, bottom : 10 }, record { x : 1, y : 1 }))", "m", "k"},
		{"by value", "ignore(winuser.PtInRect(" + rect + ", record { x : V, y : 1 }))", "m", "2^32 + 1"},
		{"a cell", "var r := record { cpMin : 0, cpMax : 0 }\n            r.cpMin := V\n            ignore(richedit.ExSetSel(e, r))", "m", "k"},
		{"lent to be written", strings.Replace(pd, "FLAGS", "V", 1), "m", "k"},
		{"another's result", "(cr, g) = richedit.ExGetSel(e)\n            ignore(richedit.ExSetSel(e, record { cpMin : V, cpMax : cr.cpMax }))", "cr.cpMin", "cr.cpMin + 1"},
	} {
		gen := func(v string) error {
			_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src(strings.Replace(c.use, "V", v, 1))})
			return err
		}
		if err := gen(c.yes); err != nil {
			t.Errorf("%s, in its set: %v", c.what, err)
		}
		if err := gen(c.no); err == nil || !strings.Contains(err.Error(), "the claim ") {
			t.Errorf("%s, outside it: want its claim refused, got %v", c.what, err)
		}
		func() {
			defer oldPath()() // the old reducer's claim on a leaf, which the evaluator owes by the field's set itself: it goes at step 5(e1)
			core.PlantStructLeafUnclaimed = true
			err := gen(c.no)
			core.PlantStructLeafUnclaimed = false
			if err != nil {
				t.Errorf("%s: unclaimed it is refused too (%v): the case cannot fail", c.what, err)
			}
		}()
	}
}
