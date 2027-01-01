package build

import (
	"strings"
	"testing"
)

// A PEN IS DRAWN WITH AND DELETED, and so are the bitmap it draws on and the memory device context (gauntlet/stdlib/win32/README.md, "What is drawn with"). Nothing is shown. The line's dot is red, 255. Each end answers that it was done, so what
// was deleted was there to delete and in no context, and what a second end would have answered is not asked: the program that asks it is refused (cmd/gen, TestWhatIsDrawnWithIsDeleted).
// And Windows' own count of the process's objects, GetGuiResources, is after a thousand rounds what it was after one.
func TestAPenIsDrawnWithAndDeleted(t *testing.T) {
	t.Parallel()
	const src = `use win/print
use windows/processthreadsapi
use windows/windowsx
use windows/wingdi
use windows/winuser

// a dot of a line of the pen, and how many of the three were deleted
fn drawn(d, b) (Int, Int) {
    was = windowsx.SelectBitmap(d, b)
    (dot, n) = case wingdi.CreatePen(wingdi.PS_SOLID, 1, 255) {
        'some(p) -> {
            old = windowsx.SelectPen(d, p)
            ignore(wingdi.MoveToEx(d, 0, 3))
            ignore(wingdi.LineTo(d, 8, 3))
            dot = wingdi.GetPixel(d, 4, 3)
            case old { 'some(o) -> ignore(windowsx.SelectPen(d, o)); 'none -> () }
            (dot, if windowsx.DeletePen(p) != 0 { 1 } else { 0 })
        }
        'none -> (0, 0)
    }
    case was { 'some(o) -> ignore(windowsx.SelectBitmap(d, o)); 'none -> () }
    (dot, n)
}

fn turn() (Int, Int) {
    expect 'some(d) = wingdi.CreateCompatibleDC('none) else "no device context"
    expect 'some(b) = wingdi.CreateBitmap_null(8, 8, 1, 32) else "no bitmap"
    (dot, n) = drawn(d, b)
    m = if windowsx.DeleteBitmap(b) != 0 { 1 } else { 0 }
    k = if wingdi.DeleteDC(d) != 0 { 1 } else { 0 }
    (dot, n + m + k)
}

fn objects() (Int) { winuser.GetGuiResources(processthreadsapi.GetCurrentProcess(), 0) }

export fn main() {
    (dot, n) = turn()
    ignore(print.print_int(dot))
    ignore(print.print_int(n))
    a = objects()
    loop i = 0 { i < 1000 -> { (x, y) = turn(); ignore(x); ignore(y); again(i + 1) }; else -> () }
    ignore(print.print_int(objects() - a))
}
`
	for _, target := range bothWindows {
		out, err := buildAndRun(t, src, target, "")
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if got := strings.Join(strings.Fields(out), " "); got != "255 3 0" {
			t.Errorf("%s: %q, want a red dot, three ended, and no object left", target, got)
		}
	}
	// The fault: a pen that nobody gives. The program that forgets it then builds, and Windows' count has a thousand more.
	forgets := strings.Replace(src, "if windowsx.DeletePen(p) != 0 { 1 } else { 0 }", "wingdi.GetObjectType(p)", 1)
	if got := refusedOf(t, "forgets", forgets); !strings.Contains(got, "what `windows/wingdi`.CreatePen gives is not given up on every path: `windows/windowsx`.DeletePen or `windows/wingdi`.DeleteObject takes it") {
		t.Errorf("a pen is forgotten: %q", got)
	}
	silent := changedTargets(t, "wingdi", "ensure r ↦ _ { host expr call CreatePen stdcall", "{ host expr call CreatePen stdcall")
	if got := strings.Join(strings.Fields(ranWith(t, silent, forgets)), " "); got != "255 3 1000" {
		t.Errorf("with a pen that nobody gives, %q: want a thousand left, or the count cannot fail", got)
	}
}
