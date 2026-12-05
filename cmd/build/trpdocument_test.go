package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"oroboros/core"
	"oroboros/emit"
)

// trpDocument saves a window's text to the first argument of a command line, and asks the document what each answer to "Save changes?"
// leaves; the dialog is not opened.
const trpDocument = `use win/print
use windows/winuser
use windows/windef
use document
use dialogs
use llvm as x

fn bit(b) { if b { 1 } else { 0 } }
fn kept(o ∈ Option(Array(0..255))) (Int) { case o { 'some(p) -> 100 + p[0]; 'none -> 0 } }
fn show(line ∈ Array(0..255)) {
    p = document.startup_file(line)
    loop i = 0 { i >= 128 -> (); p[i] == 0 -> (); else -> { ignore(print.print_int(p[i])); again(i + 1) } }
}

export fn main() {
    show(array { 34, 97, 32, 98, 34, 32, 9, 34, 99, 32, 100, 34, 101, 0 })
    ignore(print.print_int(0))
    show(array { 97, 98, 32, 99, 100, 32, 101, 0 })
    ignore(print.print_int(0))
    show(array { 97, 98, 32, 32, 0 })
    show(array { 34, 97 })
    ignore(print.print_int(0))
    case winuser.CreateWindowExA(0, "STATIC", "hello there", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(w) -> {
            p = document.startup_file(array { 97, 32, 111, 117, 116, 46, 116, 120, 116, 0 })
            ignore(print.print_int(bit(document.save_file(w, p))))
            ignore(print.print_int(kept(document.answered(w, w, p, 2))))
            ignore(print.print_int(kept(document.answered(w, w, p, 7))))
            ignore(print.print_int(kept(document.answered(w, w, p, 6))))
            ignore(print.print_int(kept(document.maybe_save(w, w, p, false))))
            // a folder that is not there: the save says no, and the document stays what it was
            ignore(print.print_int(kept(document.answered(w, w, document.startup_file(array { 97, 32, 110, 92, 110, 92, 110, 0 }), 6))))
            q = document.new_file(w, w)
            ignore(print.print_int(q[0]))
            ignore(winuser.DestroyWindow(w))
        }
        'none -> ignore(print.print_int(0))
    }
}
`

// trpEdit asks a Rich Edit control for the date and for its lines, wrapped and not.
const trpEdit = `use win/print
use windows/winuser
use windows/windef
use windows/richedit
use windows/libloaderapi
use document
use llvm as x

fn bit(b) { if b { 1 } else { 0 } }

export fn main() {
    ignore(bit(case libloaderapi.LoadLibraryA("Msftedit.dll") { 'some(m) -> true; 'none -> false }))
    case richedit.Create(0, "one two three four five six seven eight nine ten", 4, 0, 0, 100, 200, 'none) {
        'some(e) -> {
            ignore(print.print_int(bit(richedit.GetLineCount(e) > 1)))
            w1 = document.toggle_wrap(e, true)
            ignore(print.print_int(bit(w1)))
            ignore(print.print_int(richedit.GetLineCount(e)))
            w2 = document.toggle_wrap(e, w1)
            ignore(print.print_int(bit(w2)))
            ignore(print.print_int(bit(richedit.GetLineCount(e) > 1)))
            ignore(winuser.SetWindowTextA(richedit.window(e), ""))
            ignore(document.insert_time_date(e))
            var t := array { 0 : _ ∈ 0..63 }
            n = winuser.GetWindowTextA(richedit.window(e), t)
            loop i = 0 { i >= n || i >= 63 -> (); else -> { ignore(print.print_int(t[i])); again(i + 1) } }
        }
        'none -> ignore(print.print_int(0))
    }
}
`

// TINYRETROPAD'S DOCUMENT IN J (examples/trp/document.oro), on both triples: the command line's first argument, quoted or not; a save, the
// four answers to "Save changes?", a save that fails; the date and the time in the control, and its lines wrapped and not.
func TestTinyRetroPadsDocument(t *testing.T) {
	const want = "99 32 100 0 99 100 0 0 1 0 211 211 211 0 0"
	for _, target := range []string{"windows", "windows32"} {
		exe, err := besideTRP(t, trpDocument, target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		dir := t.TempDir()
		cmd := program(exe)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if got := strings.Join(strings.Fields(string(out)), " "); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", target, got, err, want)
		}
		if b, err := os.ReadFile(filepath.Join(dir, "out.txt")); err != nil || string(b) != "hello there" {
			t.Errorf("%s: the file holds %q, %v", target, b, err)
		}
		if exe, err = besideTRP(t, trpEdit, target); err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		out, err = program(exe).CombinedOutput()
		f := strings.Fields(string(out))
		if err != nil || len(f) < 12 || strings.Join(f[:5], " ") != "1 0 1 1 1" {
			t.Fatalf("%s: %q, %v; want the lines wrapped, not, and wrapped, and then a date", target, f, err)
		}
		text := ""
		for _, c := range f[5:] {
			var n int
			fmt.Sscan(c, &n)
			text += string(rune(n))
		}
		if !strings.Contains(text, fmt.Sprint(time.Now().Year())) {
			t.Errorf("%s: the date and time are %q", target, text)
		}
	}
	// what the module needs: a value under an obligation has its body's type
	// (seen where the definitions are inlined, which a kept call marked again makes them, trpwindow-2026-12-01)
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	emit.PlantMarkUntyped, core.PlantKeptMarkedAgain = true, true
	_, err := besideTRP(t, trpDocument, "windows")
	emit.PlantMarkUntyped, core.PlantKeptMarkedAgain = false, false
	if err == nil {
		t.Error("with a marked value untyped the module is accepted: the case cannot fail")
	}
	// its claims, each falsified
	for _, c := range []struct{ from, to string }{
		{"    b[dialogs.cap - 1] := 0\n    b\n}\n\n// a document that has no file", "    b\n}\n\n// a document that has no file"}, // no 0 is stored, and the claim says there is one
		{"first + k >= len(line) -> ()", "first + k > len(line) -> ()"},                                                           // past the line
		{"line[i] == quote -> i + 1", "line[i] == quote -> i + 2"},                                                                // past its end
	} {
		if _, err := besideTRPWith(t, trpDocument, "windows", c.from, c.to); err == nil {
			t.Errorf("%q for %q is accepted", c.to, c.from)
		}
	}
}
