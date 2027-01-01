package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

const (
	wdsForgotten = `use windows/wdsclientapi
export fn main() {
    (s, r) = wdsclientapi.WdsCliCreateSession(array { 65, 0, 0, 0 }, 'none)
    if r >= 0 { case s { 'some(h) -> KEPT; 'none -> () } } else { () }
}
`
	iconShared = `use windows/winuser
export fn main() {
    case winuser.LoadIconA('none, "x") { 'some(h) -> ignore(winuser.DestroyIcon(h)); 'none -> () }
}
`
	penBefore = `use windows/windowsx
use windows/wingdi
export fn main() {
    case wingdi.CreateCompatibleDC('none) {
        'some(d) -> {
            case wingdi.CreatePen(0, 1, 255) {
                'some(p) -> {
                    case windowsx.SelectPen(d, p) { 'some(o) -> BEFORE; 'none -> () }
                    ignore(windowsx.DeletePen(p))
                }
                'none -> ()
            }
            ignore(wingdi.DeleteDC(d))
        }
        'none -> ()
    }
}
`
	capsOfMade = `use windows/wingdi
export fn main() {
    case wingdi.CreateCompatibleDC('none) {
        'some(d) -> { ignore(wingdi.GetDeviceCaps(d, 12)); ignore(wingdi.DeleteDC(d)) }
        'none -> ()
    }
}
`
)

// heldCase is a program, and why it is refused, "" where it is not.
func heldCase(t *testing.T, what, src, why string) {
	t.Helper()
	_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
	if got := errText(err); why == "" && err != nil || why != "" && !strings.Contains(got, why) {
		t.Errorf("%s: want %q, got %.400s", what, why, got)
	}
}

// TestAnEndOfAWiderSetIsAnEnd: WdsCliClose closes any of four kinds, each in WDSHANDLE, and is the end of each. A session that nobody closes was accepted, there being no end of a session's own (drawdelete-2027-01-01).
func TestAnEndOfAWiderSetIsAnEnd(t *testing.T) {
	planted.Beside(t)
	forgotten, closed := strings.Replace(wdsForgotten, "KEPT", "()", 1), strings.Replace(wdsForgotten, "KEPT", "ignore(wdsclientapi.WdsCliClose(h))", 1)
	heldCase(t, "forgotten", forgotten, "what `windows/wdsclientapi`.WdsCliCreateSession gives is not given up on every path: `windows/wdsclientapi`.WdsCliClose takes it")
	heldCase(t, "closed", closed, "")
	if !planted.Due(t) {
		return
	}
	emit.PlantTakenExactly = true
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": forgotten}); err != nil {
		t.Errorf("PlantTakenExactly: %v, and the fault shows nothing", err)
	}
	emit.PlantTakenExactly = false
}

// TestWhatACallAnswersIsNotGiven: to have x is not to have f(x). The pen a context had before is not the program's to delete, though its own pen and its own context were what was given; nor is an icon that Windows keeps for every program.
func TestWhatACallAnswersIsNotGiven(t *testing.T) {
	planted.Beside(t)
	deleted, putBack := strings.Replace(penBefore, "BEFORE", "ignore(windowsx.DeletePen(o))", 1), strings.Replace(penBefore, "BEFORE", "ignore(windowsx.SelectPen(d, o))", 1)
	heldCase(t, "the pen before", deleted, "it is what `windows/wingdi`.SelectObject answers, which does not say it gives it")
	heldCase(t, "put back", putBack, "")
	heldCase(t, "a shared icon", iconShared, "it is what `windows/winuser`.LoadIconA answers, which does not say it gives it")
	if !planted.Due(t) {
		return
	}
	ir.PlantAnswerIsItsArgument = true
	for _, src := range []string{deleted, iconShared} {
		if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": src}); err != nil {
			t.Errorf("PlantAnswerIsItsArgument: %v, and the fault shows nothing", err)
		}
	}
	ir.PlantAnswerIsItsArgument = false
}

// TestAValueOfAKindWithinStandsForSomeOfIt: a context made is a device's context, and stands for 'some of one where an Option of one is asked for (ADR 0282).
func TestAValueOfAKindWithinStandsForSomeOfIt(t *testing.T) {
	planted.Beside(t)
	heldCase(t, "a made context's capabilities", capsOfMade, "")
	heldCase(t, "a pen's", strings.NewReplacer("CreateCompatibleDC('none)", "CreatePen(0, 1, 255)", "DeleteDC(d)", "DeleteObject(d)").Replace(capsOfMade), "is `windows/windef`.HPEN")
	if !planted.Due(t) {
		return
	}
	eval.PlantOptionOfItsKind = true
	if _, err := surfaceGen(t, "windows", map[string]string{"p.oro": capsOfMade}); err == nil {
		t.Error("PlantOptionOfItsKind: taken all the same, and the fault shows nothing")
	}
	eval.PlantOptionOfItsKind = false
}
