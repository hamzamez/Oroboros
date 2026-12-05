package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

// trpFind calls TinyRetroPad's find and replace on a hidden Rich Edit control.
const trpFind = `use win/print
use windows/winuser
use windows/windef
use windows/commdlg
use windows/richedit
use windows/libloaderapi
use find
use llvm

fn bytes(a ∈ 0..255, b ∈ 0..255, c ∈ 0..255) (r ∈ Array(0..255)) ensure len(r) == 128 {
    var t := array { 0 : k ∈ 0..127 }
    t[0] := a
    t[1] := b
    t[2] := c
    t
}

fn bit(b) { if b { 1 } else { 0 } }

export fn main() {
    ignore(bit(case libloaderapi.LoadLibraryA("Msftedit.dll") { 'some(m) -> true; 'none -> false }))
    case richedit.Create(0, "", 4, 0, 0, 300, 200, 'none) {
        'some(e) -> {
            ignore(winuser.SetWindowTextA(richedit.window(e), "one two one three"))
            ignore(richedit.ExSetSel(e, record { cpMin : 0, cpMax : 0 }))
            what = bytes(111, 110, 101)
            put = bytes(79, 78, 69)
            ignore(print.print_int(bit(find.find_next(e, 5, what))))
            (a, ra) = richedit.ExGetSel(e)
            ignore(ra)
            ignore(print.print_int(a.cpMin * 100 + a.cpMax))
            ignore(print.print_int(bit(find.replace_one(e, 5, what, put))))
            (b, rb) = richedit.ExGetSel(e)
            ignore(rb)
            ignore(print.print_int(b.cpMin * 100 + b.cpMax))
            ignore(print.print_int(bit(find.find_next(e, 5, what))))
            ignore(print.print_int(find.replace_all(e, 1, what, bytes(33, 0, 0))))
            var t := array { 0 : k ∈ 0..63 }
            n = winuser.GetWindowTextA(richedit.window(e), t)
            ignore(print.print_int(n))
            ignore(print.print_int(t[0]))
        }
        'none -> ignore(print.print_str("no control"))
    }
}
`

// trpReplace is the whole of it: the Replace dialog keeps fr, the program types into it and presses Replace All, and the
// window procedure hands fr to on_message, which changes the control.
const trpReplace = `use win/print
use windows/winuser
use windows/richedit
use windows/windef
use windows/minwindef
use windows/commdlg
use windows/libloaderapi
use find
use llvm

set S = record { msg ∈ minwindef.UINT, edit ∈ richedit.RICHEDIT }

fn step(s ∈ S inout, fr ∈ commdlg.FINDREPLACEA inout, h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) {
    asked = s.msg
    if m == asked && asked != 0 {
        e = s.edit
        closed = find.on_message(fr, e)
        if closed { ignore(winuser.PostQuitMessage(3)) } else { () }
        0
    } else { winuser.DefWindowProcA(h, m, w, l) }
}


export fn main() {
    ignore(case libloaderapi.LoadLibraryA("Msftedit.dll") { 'some(m) -> 1; 'none -> 0 })
    case richedit.Create(0, "", 4, 0, 0, 300, 200, 'none) {
        'none -> ignore(print.print_str("no control"))
        'some(e) -> {
            ignore(winuser.SetWindowTextA(richedit.window(e), "one two one three"))
            var s := record { msg : winuser.RegisterWindowMessageA("commdlg_FindReplace"), edit : e }
            var fr := record { hwndOwner : 'none, Flags : 1, lpstrFindWhat : alloc(array { 0 : k ∈ 0..127 }),
                lpstrReplaceWith : alloc(array { 0 : k ∈ 0..127 }) }
            wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, fr, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
                hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroReplace" }
            a = winuser.RegisterClassA(wc)
            case winuser.CreateWindowExA(0, "OroReplace", "", 0, 0, 0, 0, 0, 'none, 'none, 'none, 'none) {
                'none -> ignore(print.print_str("no window"))
                'some(h) -> {
                    fr.hwndOwner := 'some(h)
                    case commdlg.ReplaceTextA(fr) {
                        'none -> ignore(print.print_int(commdlg.CommDlgExtendedError()))
                        'some(d) -> {
                            ignore(winuser.SetDlgItemTextA(d, 1152, "one"))
                            ignore(winuser.SetDlgItemTextA(d, 1153, "four"))
                            ignore(winuser.PostCommand(d, 1025))
                            ignore(winuser.PostCommand(d, 2))
                            loop n = 0, quit = 0 - 1 {
                                quit >= 0 -> {
                                    ignore(print.print_int(quit))
                                    var t := array { 0 : k ∈ 0..63 }
                                    len2 = winuser.GetWindowTextA(richedit.window(e), t)
                                    ignore(print.print_int(len2))
                                    ignore(print.print_int(t[0] * 1000 + t[9]))
                                }
                                n > 100000 -> ()
                                else -> {
                                    (msg, r) = winuser.GetMessageA('none, 0, 0)
                                    x = winuser.IsDialogMessageA(d, msg)
                                    if x == 0 {
                                        ignore(winuser.TranslateMessage(msg))
                                        ignore(winuser.DispatchMessageA(msg))
                                    } else { () }
                                    again(n + 1, if r > 0 { 0 - 1 } else { if msg.wParam < 1000 { msg.wParam } else { 1000 } })
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
`

// TINYRETROPAD'S FIND AND REPLACE IN J (examples/trp/find.oro), its third module: on a control by itself, and through the
// Replace dialog, whose host keeps fr (core/keptstruct.go). On both triples.
func TestTinyRetroPadFindsAndReplaces(t *testing.T) {
	run := func(src, target string) (string, error) {
		exe, err := besideTRP(t, src, target)
		if err != nil {
			return "", err
		}
		out, err := program(exe).CombinedOutput()
		return strings.Join(strings.Fields(string(out)), " "), err
	}
	for _, target := range []string{"windows", "windows32"} {
		// found at 0..3; replaced, the next at 8..11; no third; then two replaced with "!", 13 characters
		if got, err := run(trpFind, target); err != nil || got != "1 3 1 811 0 2 13 33" {
			t.Errorf("%s: %q, %v; want 1 3 1 811 0 2 13 33", target, got, err)
		}
		// "four two four three", 19 characters, 'f' at 0 and at 9
		if got, err := run(trpReplace, target); err != nil || got != "3 19 102102" {
			t.Errorf("%s: %q, %v; want 3 19 102102", target, got, err)
		}
	}
	emit.PlantHandleNoState = true
	_, err := run(trpReplace, "windows")
	emit.PlantHandleNoState = false
	if err == nil || !strings.Contains(err.Error(), "a callback's state is a record of") {
		t.Errorf("with no handle in a callback's state, want it refused, got %v: the case cannot fail", err)
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantPlaceReadWhereLent = true
	_, err = run(trpReplace, "windows")
	core.PlantPlaceReadWhereLent = false
	if err == nil || !strings.Contains(err.Error(), "takes a cell in scope") {
		t.Errorf("with a place read where it is lent on, want it refused, got %v: the case cannot fail", err)
	}
}

// A constant of the program in a definition's `ensure` is its value: r[cap - 1] is r[127].
func TestAClaimReadsItsConstants(t *testing.T) {
	const src = `use io
cap = 128
fn ended(t ∈ Array(0..255)) (r ∈ Array(0..255)) where len(t) == cap ensure len(r) == cap && r[cap - 1] == 0 {
    var b := array { t[k] : k ∈ 0..cap - 1 }
    b[cap - 1] := 0
    b
}
export fn main() {
    r = ended(alloc(array { 7 : k ∈ 0..127 }))
    io.print_int(r[126] * 10 + r[127])
}
`
	if got, err := runOn(t, src, "go"); err != nil || got != "70" {
		t.Errorf("%q, %v; want 70", got, err)
	}
	if _, err := buildAndRunNoExec(t, strings.Replace(src, "r[cap - 1] == 0", "r[cap - 2] == 0", 1), "go"); err == nil ||
		!strings.Contains(err.Error(), "does not establish its `ensure`") {
		t.Errorf("a claim of the entry before: want it refused, got %v", err)
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	emit.PlantClaimConstantByName = true
	defer func() { emit.PlantClaimConstantByName = false }()
	if _, err := buildAndRunNoExec(t, src, "go"); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`") {
		t.Errorf("with the constant a name, want it refused, got %v: the case cannot fail", err)
	}
}
