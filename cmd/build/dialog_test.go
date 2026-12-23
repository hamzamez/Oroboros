package build

import (
	"strings"
	"testing"
)

// A DIALOG IS A VALUE (dialog-research §6, decided by hamza 2026-12-07): windows/dialog's DIALOG, its controls made by the library's
// functions, and enc, the template. A Go To box as a value encodes to the 96 bytes of DLGTEMPLATE's layout; a font sets
// DS_SETFONT and follows the title with its size and face; a title past the BMP is two UTF-16 units, a surrogate pair. The header's
// two claims are decided at the call (a style the program sets DS_SETFONT in, and DLGTEMPLATEEX's mark), and the raw
// DialogBoxIndirectParamA is the target's own: a program naming it is refused. On both triples.
func TestADialogIsAValue(t *testing.T) {
	t.Parallel()
	const head = "use win/print\nuse windows/dialog\n"
	gotoForm := `dialog.modal("Go To", 160, 50, array { dialog.number(1000, 8, 8, 144, 12), dialog.default(1, "OK", 55, 30, 50, 14) })`
	printAll := `
export fn main() {
    a = dialog.template(FORM)
    ignore(print.print_int(len(a)))
    loop k = 0 {
        k >= len(a) -> ()
        else -> { ignore(print.print_int(a[k])); again(k + 1) }
    }
}
`
	words := func(ws ...int) []int64 {
		var bs []int64
		for _, w := range ws {
			bs = append(bs, int64(w%256), int64(w/256))
		}
		return bs
	}
	// the Go To box's template: the header (style, no extended style, 2 controls, at 0, 0, 160 by 50, no menu, the default class,
	// the title and a word to align), the number field (an edit, 1000) and the default button (OK, 1), each aligned to four bytes
	goTo := words(128, 33992, 0, 0, 2, 0, 0, 160, 50, 0, 0, 71, 111, 32, 84, 111, 0, 0,
		8192, 20609, 0, 0, 8, 8, 144, 12, 1000, 65535, 129, 0, 0, 0,
		1, 20481, 0, 0, 55, 30, 50, 14, 1, 65535, 128, 79, 75, 0, 0, 0)
	// a font and a title of Ä, a space and U+1F600: style | DS_SETFONT; the title's units 0xC4, 0x20, 0xD83D, 0xDE00, 0; the size 9
	// and the face "A", 0; padded to four; no controls
	font := `dialog.modal("Ä 😀", 100, 50, array { }) with { font : 'some(record { size : 9, face : "A" }) }`
	fontWords := words(192, 33992, 0, 0, 0, 0, 0, 100, 50, 0, 0, 0xC4, 0x20, 0xD83D, 0xDE00, 0, 9, 65, 0, 0)
	for _, c := range []struct {
		name, form string
		want       []int64
	}{{"Go To", gotoForm, goTo}, {"a font and a title past the BMP", font, fontWords}} {
		for _, target := range []string{"windows", "windows32"} {
			src := head + strings.Replace(printAll, "FORM", c.form, 1)
			got := numbers(t, src, target, len(c.want)+1)
			if got[0] != int64(len(c.want)) || !sameInts(got[1:], c.want) {
				t.Errorf("%s on %s: %v, want %d bytes %v", c.name, target, got, len(c.want), c.want)
			}
		}
	}
	for _, c := range []struct{ name, form, why string }{
		{"DS_SETFONT set by the program", gotoForm + ` with { style : 2227699904 }`, "d.style % 128 < 64"},
		{"DLGTEMPLATEEX's mark", gotoForm + ` with { style : 4294901761 }`, "4294901761"},
	} {
		src := head + strings.Replace(printAll, "FORM", c.form, 1)
		if _, err := buildAndRunNoExec(t, src, "windows"); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: want refused naming %q, got %v", c.name, c.why, err)
		}
	}
	raw := "use windows/winuser\nexport fn main() { ignore(winuser.DialogBoxIndirectParamA('none, array { 0 }, 'none, fn(h, m, w, l) { 0 }, 0)) }\n"
	if _, err := buildAndRunNoExec(t, raw, "windows"); err == nil || !strings.Contains(err.Error(), "DialogBoxIndirectParamA") {
		t.Errorf("a program naming the raw call: want refused, got %v", err)
	}
}

func sameInts(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
