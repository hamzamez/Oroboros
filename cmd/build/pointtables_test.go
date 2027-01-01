//go:build windows

package build

import (
	"fmt"
	"math/rand"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/hamzamez/oroboros/planted"
)

// WHAT TAKES AN ARRAY OF STRUCTS IS GIVEN A TABLE OF THEM (pointtables-2026-12-31): Win32's own declarations say so, of a struct whose fields are of one C type. The program's points are computed of how many arguments it has, so nothing is laid out while compiling.
const pointTables = `use os
use win/print
use windows/windowsx
use windows/wingdi
set P = record { x ∈ -4..36, y ∈ -3..33 }
fn corners(n ∈ 0..64) (Array(P)) { array { record { x : (n * i * i + 7 * i) mod 41 - 4, y : (n * i + 5 * i * i * i + 3) mod 37 - 3 } : i ∈ 0..8 } }
fn grid(r) (String) { loop k = 0, s = "" { k >= 1600 -> s; else -> again(k + 1, s ++ (if wingdi.PtInRegion(r, k mod 40 - 2, k / 40 - 2) != 0 { "#" } else { "." })) } }
fn region(t, mode ∈ 1..2) () {
    case wingdi.CreatePolygonRgn(t, mode) {
        'some(r) -> { ignore(print.print_str(grid(r))); ignore(windowsx.DeleteRgn(r)) }
        'none -> ignore(print.print_str("no region"))
    }
}
fn path(dc, t) () where len(t) == 9 {
    ignore(wingdi.BeginPath(dc))
    ignore(wingdi.PolyDraw(dc, t, array { if i == 0 { wingdi.PT_MOVETO } else { wingdi.PT_LINETO } : i ∈ 0..8 }, 9))
    ignore(wingdi.CloseFigure(dc))
    ignore(wingdi.EndPath(dc))
    case wingdi.PathToRegion(dc) {
        'some(r) -> { ignore(print.print_str(grid(r))); ignore(windowsx.DeleteRgn(r)) }
        'none -> ignore(print.print_str("no path"))
    }
}
fn nine(t) (String) where len(t) >= 9 { loop i = 0, s = "" { i >= 9 -> s; else -> again(i + 1, s ++ decimal(t[i].x) ++ "," ++ decimal(t[i].y) ++ " ") } }
fn lines(dc, t, n ∈ 0..64) () where len(t) == 9 {
    ignore(wingdi.BeginPath(dc))
    ignore(wingdi.PolyDraw(dc, t, array { if i == 0 { wingdi.PT_MOVETO } else { wingdi.PT_LINETO } : i ∈ 0..8 }, 9))
    ignore(wingdi.EndPath(dc))
    var q := array { record { x : 0, y : 0 } : _ ∈ 0..9 }
    var kinds := array { 7 : _ ∈ 0..9 }
    m = wingdi.GetPath(dc, q, kinds, 10)
    ignore(print.print_str(nine(q) ++ decimal(m) ++ " " ++ decimal(q[9].x) ++ " " ++ decimal(kinds[0]) ++ " " ++ decimal(kinds[8]) ++ " " ++ decimal(kinds[9])))
    (was, ok) = wingdi.SetViewportOrgEx(dc, n, -7)
    ignore(wingdi.LPtoDP(dc, q))
    ignore(print.print_str(nine(q)))
    ignore(wingdi.DPtoLP(dc, q[3:5]))
    ignore(print.print_str(nine(q)))
}
fn colors(n ∈ 0..64) () {
    head = array { case { k == 1 || k == 2 -> 3; k > 3 && k < 7 -> 11 * (k - 3); else -> 0 } : k ∈ 0..15 }
    case wingdi.CreatePalette(head) {
        'none -> ignore(print.print_str("no palette"))
        'some(p) -> {
            put = wingdi.SetPaletteEntries(p, 1, array { record { peRed : n + i, peGreen : 100 + n + i, peBlue : 180 + n + i, peFlags : 0 } : i ∈ 0..1 })
            var b := array { record { peRed : 0, peGreen : 0, peBlue : 0, peFlags : 0 } : _ ∈ 0..2 }
            got = wingdi.GetPaletteEntries(p, 0, b)
            ignore(print.print_str(loop i = 0, s = decimal(put) ++ " " ++ decimal(got) {
                i >= 3 -> s
                else -> again(i + 1, s ++ " " ++ decimal(b[i].peRed) ++ " " ++ decimal(b[i].peGreen) ++ " " ++ decimal(b[i].peBlue) ++ " " ++ decimal(b[i].peFlags))
            }))
            ignore(windowsx.DeletePalette(p))
        }
    }
}
export fn main() {
    n = len(os.Args()) mod 60
    t = corners(n)
    region(t, 1)
    region(t, 2)
    region(t[2:7], 1)
    case wingdi.CreateCompatibleDC('none) { 'some(dc) -> { path(dc, t); ignore(wingdi.DeleteDC(dc)) }; 'none -> ignore(print.print_str("no device context")) }
    colors(n)
    case wingdi.CreateCompatibleDC('none) { 'some(dc) -> { lines(dc, t, n); ignore(wingdi.DeleteDC(dc)) }; 'none -> ignore(print.print_str("no device context")) }
}
`

// TestWin32TakesATableOfPoints holds a region of nine points, by both rules of what is inside, of five of them, a part, and of the path the nine draw, to the region of the same points in Go's structs, asked of 1,600 places; and a palette's entries, whose
// fields are in another order in their record than in the struct, to their bytes. And what Windows writes, two tables in one call, all of one table and a part of it, to the points they are of (crows-2027-01-01). PLANTED, in a copy of the targets: a point's x after its y, and a color's blue before its red.
func TestWin32TakesATableOfPoints(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	gdi := syscall.NewLazyDLL("gdi32.dll")
	create, in, del := gdi.NewProc("CreatePolygonRgn"), gdi.NewProc("PtInRegion"), gdi.NewProc("DeleteObject")
	type point struct{ x, y int32 }
	region := func(ps []point, mode uintptr) string {
		h, _, _ := create.Call(uintptr(unsafe.Pointer(&ps[0])), uintptr(len(ps)), mode)
		if h == 0 {
			t.Fatalf("no region of %v", ps)
		}
		defer del.Call(h)
		var b strings.Builder
		for k := range 1600 {
			if r, _, _ := in.Call(h, uintptr(k%40-2), uintptr(k/40-2)); r != 0 {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		return b.String()
	}
	says := func(n int) string {
		var ps []point
		for i := range 9 {
			ps = append(ps, point{int32((n*i*i+7*i)%41 - 4), int32((n*i+5*i*i*i+3)%37 - 3)})
		}
		colors := "2 3 11 22 33 0"
		for i := range 2 {
			colors += fmt.Sprintf(" %d %d %d 0", n+i, 100+n+i, 180+n+i)
		}
		even := region(ps, 1)
		if !strings.Contains(even, "#") || !strings.Contains(even, ".") || even == region(ps, 2) && n == 1 {
			t.Fatalf("%d: a region that shows nothing: %s", n, even)
		}
		// what Windows writes: the path's points, and a tenth's place as it was; each moved to the device's, and two of them back
		at := func(from, to int) (s string) {
			for i, p := range ps {
				if i >= from && i < to {
					p.x, p.y = p.x+int32(n), p.y-7
				}
				s += fmt.Sprintf("%d,%d ", p.x, p.y)
			}
			return s
		}
		back := strings.Fields(at(0, 9))
		copy(back[3:5], strings.Fields(at(0, 0))[3:5])
		return strings.Join([]string{even, region(ps, 2), region(ps[2:7], 1), even, colors, at(0, 0) + "9 0 6 2 7", strings.TrimSpace(at(0, 9)), strings.Join(back, " ")}, "\n")
	}
	r := rand.New(rand.NewSource(planted.Seed(t)))
	for _, target := range bothWindows {
		for _, more := range []int{0, 1 + r.Intn(57)} {
			out, err := ran(t, target, pointTables, "", "", strings.Fields(strings.Repeat("a ", more))...)
			if err != nil {
				t.Fatalf("%s: %v\n%s", target, err, out)
			}
			if got, want := strings.ReplaceAll(strings.TrimSpace(strings.ReplaceAll(out, "\r", "")), " \n", "\n"), says(1+more); got != want {
				t.Errorf("%s, of %d: it says\n%s\nand Go\n%s", target, 1+more, got, want)
			}
		}
	}
	// bytes are no points
	got := refusedOf(t, "bytes", "use windows/wingdi\nexport fn main() { ignore(wingdi.CreatePolygonRgn(array { 0, 0, 0, 0, 9, 0, 0, 0 }, 1)) }\n")
	if !strings.Contains(got, "record") {
		t.Errorf("a table of bytes given for points: %q", got)
	}
	if !planted.Due(t) {
		return
	}
	want := strings.Fields(says(1))
	for _, c := range []struct {
		header, from, to string
		word             int // the first that it makes wrong
	}{
		{"windef", "repr POINT c(x, y)", "repr POINT c(y, x)", 0},
		{"wingdi", "repr PALETTEENTRY c(peRed, peGreen, peBlue, peFlags)", "repr PALETTEENTRY c(peBlue, peGreen, peRed, peFlags)", 6},
	} {
		got := strings.Fields(ranWith(t, changedTargets(t, c.header, c.from, c.to), pointTables))
		first := 0
		for first < len(want) && first < len(got) && got[first] == want[first] {
			first++
		}
		if first != c.word {
			t.Errorf("planted, %s: the first wrong is the %dth of %v", c.to, first, got)
		}
	}
}

const lineDots = `use os
use win/print
use windows/wingdi
export fn main() {
    n = len(os.Args())
    var k := 0
    var s := 0
    ok = wingdi.LineDDA(3 - 7 * n, 2 * n, 40 * n, 5 - 9 * n, fn(x, y) { k := (k + 1) mod 2^20; s := (31 * s + 1000 * x + y) mod 2^40 })
    ignore(print.print_str(if ok != 0 { decimal(k) ++ " " ++ decimal(s) } else { "failed" }))
}
`

// TestWindowsWalksALine holds LineDDA, which calls a function that answers nothing (ADR 0143) once a point, to the points it gives Go's, how many and in what order. PLANTED: the two numbers of a point in each other's place.
func TestWindowsWalksALine(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	k, s := 0, 0
	mod := func(a, m int) int { return ((a % m) + m) % m }
	r, _, _ := syscall.NewLazyDLL("gdi32.dll").NewProc("LineDDA").Call(^uintptr(3), 2, 40, ^uintptr(3), syscall.NewCallback(func(x, y, _ uintptr) uintptr {
		k, s = k+1, mod(31*s+1000*int(int32(x))+int(int32(y)), 1<<40)
		return 0
	}), 0)
	if r == 0 || k < 40 {
		t.Fatalf("Go's own line has %d points", k)
	}
	want := fmt.Sprint(k, " ", s)
	for _, target := range bothWindows {
		out, err := ran(t, target, lineDots, "", "")
		if err != nil || strings.TrimSpace(out) != want {
			t.Errorf("%s: %v %q, and Go's is %q", target, err, out, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	if got := ranWith(t, changedTargets(t, "wingdi", "repr LINEDDAPROC c(a1, a2, ctx)", "repr LINEDDAPROC c(a2, a1, ctx)"), lineDots); got == want {
		t.Errorf("planted, a point's y before its x: %q all the same", got)
	}
}
