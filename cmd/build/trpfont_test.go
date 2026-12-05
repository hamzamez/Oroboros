package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// trpFont gives a control's text a font and asks for it back; the dialog is not opened.
const trpFont = `use win/print
use windows/winuser
use windows/windef
use windows/wingdi
use windows/richedit
use windows/libloaderapi
use font
use llvm as x
fn bit(b) { if b { 1 } else { 0 } }
fn courier() (r ∈ Array(0..255)) ensure len(r) == 32 {
    var f := array { 0 : _ ∈ 0..31 }
    f[0] := 67
    f[1] := 111
    f[2] := 117
    f[3] := 114
    f[4] := 105
    f[5] := 101
    f[6] := 114
    f
}
export fn main() {
    ignore(bit(case libloaderapi.LoadLibraryA("Msftedit.dll") { 'some(m) -> true; 'none -> false }))
    case richedit.Create(0, "text", 4, 0, 0, 100, 200, 'none) {
        'some(e) -> {
            lf = record { lfHeight : 0, lfWidth : 0, lfEscapement : 0, lfOrientation : 0, lfWeight : 700, lfItalic : 1, lfUnderline : 0, lfStrikeOut : 0,
                lfCharSet : 0, lfOutPrecision : 0, lfClipPrecision : 0, lfQuality : 0, lfPitchAndFamily : 0, lfFaceName : courier() }
            ignore(print.print_int(bit(font.set_font(e, lf, 155))))
            ignore(print.print_int(bit(font.set_font(e, lf, -1))))
            (cf, m) = richedit.GetCharFormat(e, 1)
            ignore(print.print_int(cf.yHeight))
            ignore(print.print_int(cf.dwEffects & 3))
            ignore(print.print_int(cf.szFaceName[0]))
            ignore(print.print_int(cf.szFaceName[6]))
            ignore(print.print_int(cf.szFaceName[7]))
        }
        'none -> ignore(print.print_int(0))
    }
}
`

// trpPrinting measures a control's pages on the screen's device; no printer is asked.
const trpPrinting = `use win/print
use windows/winuser
use windows/richedit
use windows/libloaderapi
use printing
use llvm as x
fn bit(b) { if b { 1 } else { 0 } }
export fn main() {
    ignore(bit(case libloaderapi.LoadLibraryA("Msftedit.dll") { 'some(m) -> true; 'none -> false }))
    case richedit.Create(0, "a\nb\nc\nd\ne\nf\ng\nh\ni\nj\nk\nl", 4, 0, 0, 300, 200, 'none) {
        'some(e) -> case winuser.GetDC('none) {
            'some(dc) -> {
                (w, h) = printing.page(dc)
                ignore(print.print_int(bit(w > 1000 && h > 1000)))
                n = winuser.GetTextLength(richedit.window(e))
                m = if n < 0 || n > 2^30 { 0 } else { n }
                ignore(print.print_int(printing.pages(e, dc, w, h, m, false)))
                k = printing.pages(e, dc, w, 1440, m, false)
                ignore(print.print_int(bit(k > 1 && k <= 12)))
                ignore(print.print_int(printing.pages(e, dc, 0, 0, m, false)))
                ignore(print.print_int(printing.pages(e, dc, w, h, 0, false)))
                ignore(winuser.ReleaseDC('none, dc))
            }
            'none -> ignore(print.print_int(0))
        }
        'none -> ignore(print.print_int(0))
    }
}
`

// TINYRETROPAD'S FONT IN J (examples/trp/font.oro), on both triples: Courier, bold and slanted, 15.5 points, and a size no font has refused.
func TestTinyRetroPadsFont(t *testing.T) {
	trpModule(t, trpFont, "1 0 310 3 67 114 0", &core.PlantProductsMarkKept, []struct{ from, to string }{
		{"where len(lf.lfFaceName) == 32 {\n    heavy", "where len(lf.lfFaceName) == 33 {\n    heavy"}, // the control's face is 32 bytes
		{"if points < 0 || points > 2^30 - 1", "if points > 2^30 - 1"},                                 // a size below 0
	})
}

// TINYRETROPAD'S PRINTING IN J (examples/trp/printing.oro), on both triples: the pages of twelve lines, on a page of an inch, on none, and of no
// text.
func TestTinyRetroPadsPrinting(t *testing.T) {
	trpModule(t, trpPrinting, "1 2 1 0 0", nil, []struct{ from, to string }{
		{"if r <= k { n } else if r > n { n } else { r }", "r"},                  // an index no page has
		{"if pixels <= 0 || per_inch <= 0 || pixels > 2^20", "if pixels > 2^20"}, // a division by 0
	})
}

// trpMenus gives a window its menu bar and asks it of each command; the context menu is not opened.
const trpMenus = `use win/print
use windows/winuser
use windows/windef
use menus
use llvm as x
fn bit(b) { if b { 1 } else { 0 } }
export fn main() {
    case winuser.CreateWindowExA(0, "STATIC", "x", 12582912, 0, 0, 100, 100, 'none, 'none, 'none, 'none) {
        'some(w) -> {
            ignore(print.print_int(bit(menus.create(w))))
            m = winuser.GetMenu(w)
            // each command is in the bar, unchecked; one that is in none is -1
            ignore(print.print_int(winuser.CheckMenuItem(m, menus.cmd_new, 0)))
            ignore(print.print_int(winuser.CheckMenuItem(m, menus.cmd_time, 8)))
            ignore(print.print_int(winuser.CheckMenuItem(m, menus.cmd_time, 0)))
            ignore(print.print_int(winuser.CheckMenuItem(m, menus.cmd_about, 0)))
            ignore(print.print_int(bit(winuser.CheckMenuItem(m, 1, 0) == 2^32 - 1)))
            ignore(winuser.DestroyWindow(w))
        }
        'none -> ignore(print.print_int(0))
    }
}
`

// TINYRETROPAD'S MENUS IN J (examples/trp/menus.oro), on both triples: a command's state, checked and not, and a command the bar has not.
func TestTinyRetroPadsMenus(t *testing.T) {
	trpModule(t, trpMenus, "1 0 0 8 0 1", nil, []struct{ from, to string }{
		{`(0, ""), (57877`, `(0 - 1, ""), (57877`},               // a command below 0
		{`"&Save"), (57859`, `"&Save" ++ string_of(0)), (57859`}, // a text with a NUL
	})
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for name, p := range map[string]*bool{"PlantMixedTupleInterleaved": &emit.PlantMixedTupleInterleaved, "PlantRangesUnflattened": &ir.PlantRangesUnflattened} {
		*p = true
		_, err := besideTRP(t, trpMenus, "windows")
		*p = false
		if err == nil {
			t.Errorf("%s: the module is accepted: the case cannot fail", name)
		}
	}
}

// trpGoTo runs the Go To dialog three times, each ended by the program itself as it begins, and moves a control's caret to a line.
const trpGoTo = `use win/print
use windows/winuser
use windows/windef
use windows/richedit
use windows/libloaderapi
use goto
use llvm as x
fn bit(b) { if b { 1 } else { 0 } }
// the dialog, what the field is given, and how it is ended
fn run(text, command) {
    winuser.DialogBoxIndirectParamA('none, goto.template_bytes(), 'none, fn(h, m, w, l) {
        case {
            m == 272 -> {
                ignore(winuser.SetDlgItemTextA(h, goto.id_line, text))
                ignore(winuser.PostCommand(h, command))
                1
            }
            else -> goto.answer(h, m, w % 2^32)
        }
    }, 0)
}
fn at(e ∈ richedit.RICHEDIT) { (cr, g) = richedit.ExGetSel(e); cr.cpMin }
export fn main() {
    ignore(print.print_int(run("37", 1)))
    ignore(print.print_int(run("37", 2)))
    ignore(print.print_int(run("", 1)))
    ignore(bit(case libloaderapi.LoadLibraryA("Msftedit.dll") { 'some(m) -> true; 'none -> false }))
    case richedit.Create(0, "ab\ncde\nf", 4, 0, 0, 300, 200, 'none) {
        'some(e) -> {
            ignore(print.print_int(bit(goto.go_to(e, 2))))
            ignore(print.print_int(at(e)))
            ignore(print.print_int(bit(goto.go_to(e, 0))))
            ignore(print.print_int(bit(goto.go_to(e, 9))))
            ignore(print.print_int(at(e)))
        }
        'none -> ignore(print.print_int(0))
    }
}
`

// TINYRETROPAD'S GO TO IN J (examples/trp/goto.oro), on both triples: the dialog from its template's bytes, its procedure a λ the call
// applies, its answer the number, 0 where it is cancelled and where there is none; a line the control has, the line before the first, and
// one past the last.
func TestTinyRetroPadsGoTo(t *testing.T) {
	trpModule(t, trpGoTo, "37 0 0 1 3 0 0 3", nil, []struct{ from, to string }{
		{"if line < 1 || line > 2^31 - 1", "if line > 2^31 - 1"},     // a line below 0
		{"if k < 0 || k > 2^31 - 1", "if k < 0"},                     // past a LONG
		{"template[k / 2] % 256", "template[k / 2] % 512"},           // no byte
		{"k ∈ 0..2 * len(template) - 1", "k ∈ 0..2 * len(template)"}, // past the template
	})
}

// trpModule runs a program beside TinyRetroPad's modules on both triples, its answers want; it is refused under plant, and with each of the
// modules' texts changed.
func trpModule(t *testing.T, src, want string, plant *bool, falses []struct{ from, to string }) {
	t.Helper()
	for _, target := range []string{"windows", "windows32"} {
		exe, err := besideTRP(t, src, target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		out, err := program(exe).CombinedOutput()
		if got := strings.Join(strings.Fields(string(out)), " "); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", target, got, err, want)
		}
	}
	if plant != nil {
		restore := oldPath() // the modules' faults are the old compiler's (core's): they go at step 5(e1)
		*plant = true
		_, err := besideTRP(t, src, "windows")
		*plant = false
		restore()
		if err == nil {
			t.Error("under its fault the module is accepted: the case cannot fail")
		}
	}
	for _, c := range falses {
		if _, err := besideTRPWith(t, src, "windows", c.from, c.to); err == nil {
			t.Errorf("%q for %q is accepted", c.to, c.from)
		}
	}
}
