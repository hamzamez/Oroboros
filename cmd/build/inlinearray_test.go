package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir/llvm"
)

// fontRoundTrip makes the font a LOGFONTA names and asks GDI for it back: the
// face's name is an inline array, read by CreateFontIndirectA and written by
// GetObjectA.
const fontRoundTrip = `use win/print
use windows/wingdi

export fn main() {
    name = { var b := array { 0 : _ ∈ 0..LAST }; b[0] := 65; b[1] := 114; b[2] := 105; b[3] := 97; b[4] := 108; b }
    lf = record { lfHeight : -12, lfWidth : 0, lfEscapement : 0, lfOrientation : 0, lfWeight : 700, lfItalic : 0,
        lfUnderline : 0, lfStrikeOut : 1, lfCharSet : 0, lfOutPrecision : 0, lfClipPrecision : 0, lfQuality : 0,
        lfPitchAndFamily : 0, lfFaceName : name }
    case wingdi.CreateFontIndirectA(lf) {
        'some(f) -> {
            (g, n) = wingdi.GetObjectA_LOGFONTA(f)
            t = g.lfFaceName
            print.print_int(n)
            print.print_int(len(t))
            print.print_int(t[0] * 1000000 + t[4] * 1000 + t[5])
            print.print_int(g.lfWeight + g.lfHeight)
            print.print_int(g.lfStrikeOut)
            ignore(wingdi.DeleteObject(f))
            0
        }
        'none -> { print.print_int(0 - 1); 0 }
    }
}
`

// AN INLINE ARRAY IS THE STRUCT'S OWN (ADR 0136 item 3): `lfFaceName[32]` is 32 of
// the struct's 60 bytes, a table field written into it before the call and read
// back after, its length the declarator's. FindFirstFileA's two names lie in an
// `_Out_` struct whose other fields come before them, BeginPaint's reserved bytes
// come back and go to EndPaint. On both triples. Planted: the array laid out as a
// table field's pointer, which has no length (refused), its bytes not written, and
// its bytes not read back.
func TestAnInlineArrayIsTheStructsOwn(t *testing.T) {
	font := strings.Replace(fontRoundTrip, "LAST", "31", 1)
	const find = `use win/print
use windows/fileapi
use windows/errhandlingapi

fn strlen(t) { loop i = 0 { i >= len(t) -> i; t[i] == 0 -> i; else -> again(i + 1) } }

export fn main() {
    (d, h) = fileapi.FindFirstFileA("C:/Windows/System32/kernel32.d*")
    case h {
        'none -> { print.print_int(0 - errhandlingapi.GetLastError()); 0 }
        'some(s) -> {
            print.print_int(len(d.cFileName))
            print.print_int(strlen(d.cFileName))
            print.print_int(d.cFileName[8])
            print.print_int(len(d.cAlternateFileName))
            ignore(fileapi.FindClose(s))
            0
        }
    }
}
`
	const paint = `use win/print
use windows/winuser
use llvm

export fn main() {
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { winuser.DefWindowProcA(h, m, w, l) }, cbClsExtra : 0,
        cbWndExtra : 0, hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroPaint" }
    a = winuser.RegisterClassA(wc)
    case winuser.CreateWindowExA(0, "OroPaint", "", 0, 0, 0, 0, 0, 'none, 'none, 'none, 'none) {
        'some(h) -> {
            (ps, dc) = winuser.BeginPaint(h)
            print.print_int(len(ps.rgbReserved))
            print.print_int(case dc { 'some(d) -> 1; 'none -> 0 })
            print.print_int(if winuser.EndPaint(h, ps) == 0 { 0 } else { 1 })
            ignore(winuser.DestroyWindow(h))
            0
        }
        'none -> { print.print_int(0 - 1); 0 }
    }
}
`
	const fontWant, findWant, paintWant = "60 32 65108000 688 1", "260 12 46 14", "32 1 1"
	for _, target := range []string{"windows", "windows32"} {
		for _, c := range []struct{ name, src, want string }{{"font", font, fontWant}, {"find", find, findWant}, {"paint", paint, paintWant}} {
			if out, err := runOn(t, c.src, target); err != nil || out != c.want {
				t.Errorf("%s on %s: %q, %v; want %q", c.name, target, out, err, c.want)
			}
		}
	}
	if t.Failed() {
		return // a planted fault says nothing where the program does not run
	}
	for name, plant := range map[string]*bool{"laid out as a pointer": &emit.PlantInlineAsPointer,
		"unwritten": &llvm.PlantInlineUnwritten, "unread": &llvm.PlantInlineUnread} {
		*plant = true
		out, err := runOnMayFail(t, font, "windows")
		*plant = false
		if err == nil && out == fontWant {
			t.Errorf("%s: the font comes back whole, so the test cannot fail", name)
		}
		t.Logf("%s: %q, %v", name, out, err)
	}
}

// AN INLINE ARRAY'S LENGTH IS CLAIMED: the printer copies the declarator's 32
// bytes, so a table of 31 is refused naming the field. Planted: unclaimed, it
// builds.
func TestAnInlineArraysLengthIsClaimed(t *testing.T) {
	short := strings.Replace(fontRoundTrip, "LAST", "30", 1)
	if _, err := buildOnly(t, short, "windows"); err == nil || !strings.Contains(err.Error(), "lfFaceName") {
		t.Errorf("a face name of 31 bytes: %v", err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantInStructLengthUnclaimed = true
	defer func() { core.PlantInStructLengthUnclaimed = false }()
	if _, err := buildOnly(t, short, "windows"); err != nil {
		t.Errorf("unclaimed, it should build, so the test can fail: %v", err)
	}
}
