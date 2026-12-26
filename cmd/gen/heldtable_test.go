package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A CALL'S ANSWER HOLDS IS OUT UNTIL IT ENDS (ADR 0292): `ensure k ↦ sound`. The sound is read while k has it and written by nobody, k is given up once, on every path, and used no more, and then the sound is the program's again. No sound is played: these are compiled only.
func TestATableIsHeldUntilItsHolderEnds(t *testing.T) {
	planted.Beside(t)
	const (
		use  = "use windows/mmeapi\nuse windows/wave\n"
		head = "export fn f(w ∈ mmeapi.HWAVEOUT, n ∈ 1..1000) (Int) {\n    var b := array { 128 : _ ∈ 0..n - 1 }\n    b[0] := 3\n"
		U    = "wave.unprepare(k)"
		held = "holds the table it was given, `ensure k ↦ sound`"
		path = "is not given up on every path"
	)
	in := func(body string) string {
		return use + head + "    (o, r) = wave.prepare(w, b)\n    case o { 'none -> 0; 'some(k) -> { " + body + " } }\n}\n"
	}
	other := func(some string) string {
		return in("(p, q) = wave.prepare(w, b); case p { 'some(j) -> { " + some + " }; 'none -> { " + U + "; 2 } }")
	}
	hands := func(ensure, body string) string {
		return use + "fn hand(w ∈ mmeapi.HWAVEOUT, s ∈ Array(0..255), z ∈ Array(0..255)) (k ∈ Option(wave.Queued)) where len(s) <= 2^32-1 ensure " + ensure + " { (o, r) = wave.prepare(w, s); o }\n" +
			"export fn f(w ∈ mmeapi.HWAVEOUT) (Int) { case hand(w, array { k mod 256 : k ∈ 0..99 }, array { k mod 25 : k ∈ 0..99 }) { 'some(k) -> { " + body + "; 1 }; 'none -> 0 } }\n"
	}
	cases := []struct{ what, src, why string }{
		{"played, read, given back and written", in("ignore(wave.play(k)); x = b[0]; " + U + "; b[0] := 5; x + b[0]"), ""},
		{"written while it is held", in("b[0] := 5; " + U + "; b[0] mod 7"), held},
		{"written in an arm", in("if n > 5 { b[0] := 5 } else { () }; " + U + "; b[0] mod 7"), held},
		{"written in a loop", in("loop i = 0 { i >= n -> (); else -> { b[i] := 1; again(i + 1) } }; " + U + "; b[0] mod 7"), held},
		{"forgotten", in("1"), path},
		{"forgotten in one arm", in("if n > 5 { " + U + " } else { () }; 1"), path},
		{"given back twice", in(U + "; " + U + "; 1"), "given up once"},
		{"played after", in(U + "; wave.play(k) mod 5"), "is read after"},
		{"held again after", in(U + "; b[0] := 7; (p, q) = wave.prepare(w, b); case p { 'some(j) -> { wave.unprepare(j); 1 }; 'none -> 2 }"), ""},
		{"held by two, written under one", other(U + "; b[0] := 1; wave.unprepare(j); b[0] mod 7"), held},
		{"held by two, written after both", other(U + "; wave.unprepare(j); b[0] := 1; b[0] mod 7"), ""},
		{"by a definition", hands("k ↦ s", U), ""},
		{"by a definition that does not say what is held", hands("k ↦ _", U), "does not say that it holds one"},
		{"by a definition that says another", hands("k ↦ z", U), "does not say that it holds one"},
		{"by a definition, and forgotten", hands("k ↦ s", "ignore(wave.play(k))"), path},
	}
	at := map[string]string{}
	for _, c := range cases {
		at[c.what] = c.src
		_, err := genWin(t, c.src)
		if c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.why, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name string
		p    *bool
		what string
		ok   bool // the program is right, and the fault refuses it
	}{
		{"PlantHeldTableWritten", &ir.PlantHeldTableWritten, "written while it is held", false},
		{"PlantHoldingUnsaid", &ir.PlantHoldingUnsaid, "by a definition that says another", false},
		{"PlantPartGivenBack", &ir.PlantPartGivenBack, "played, read, given back and written", true},
	} {
		*c.p = true
		_, err := genWin(t, at[c.what])
		*c.p = false
		if (err != nil) != c.ok {
			t.Errorf("with %s, %s: %v, so the test cannot fail", c.name, c.what, err)
		}
	}
}

// soundWindow is a window that plays a sound at one message and ends it at another, MM_WOM_DONE (957), keeping what plays it in its state, `s.playing`. It is compiled and never run.
func soundWindow(play, stop string) string {
	return `use windows/winuser
use windows/windef
use windows/mmeapi
use windows/mmsyscom
use windows/wave
use windows/minwindef
set S = record { dev ∈ Option(mmeapi.HWAVEOUT), playing ∈ Option(wave.Queued) }
fn prepared(s ∈ S inout, sound ∈ Array(0..255)) (k ∈ Option(wave.Queued), r ∈ mmsyscom.MMRESULT) where len(sound) <= 2^32-1 ensure k ↦ sound {
    case s.dev { 'some(d) -> wave.prepare(d, sound); 'none -> ('none, 6) }
}
fn step(s ∈ S inout, sound ∈ Array(0..255), h ∈ windef.HWND, m ∈ minwindef.UINT, w ∈ minwindef.WPARAM, l ∈ minwindef.LPARAM) (minwindef.LRESULT) where winuser.message(m, w, l) {
    case {
        m == winuser.WM_LBUTTONDOWN -> { ` + play + `; 0 }
        m == 957 -> { ` + stop + `; 0 }
        else -> winuser.DefWindowProcA(h, m, w, l)
    }
}
fn window(dev ∈ mmeapi.HWAVEOUT, sound ∈ Array(0..255)) () {
    var s := record { dev : 'some(dev), playing : 'none }
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s, sound, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroSound" }
    ignore(winuser.RegisterClassA(wc))
    case winuser.CreateWindowExA(0, "OroSound", "", 0, 0, 0, 0, 0, 'none, 'none, 'none, 'none) {
        'some(h) -> loop n = 0 { n >= 1000 -> (); else -> { (msg, r) = winuser.GetMessageA('none, 0, 0); ignore(winuser.DispatchMessageA(msg)); if r > 0 { again(n + 1) } else { () } } }
        'none -> ()
    }
}
export fn main() {
    sound = array { (k * k) mod 256 : k ∈ 0..7999 }
    f = record { wFormatTag : 1, nChannels : 1, nSamplesPerSec : 8000, nAvgBytesPerSec : 8000, nBlockAlign : 1, wBitsPerSample : 8, cbSize : 0 }
    case mmeapi.waveOutOpen(0, f, 0, 0, 0) { ('some(dev), r) -> { window(dev, sound); ignore(mmeapi.waveOutClose(dev)) }; ('none, r) -> () }
}
`
}

// WHAT A CELL OF THE PROGRAM'S STATE HAS IS GIVEN UP ONCE (ADR 0292, ir/taken.go's cells): the cell is NULL or has what it names, wherever a function of the program's may begin.
func TestWhatACellHasIsGivenUpOnce(t *testing.T) {
	planted.Beside(t)
	const (
		U     = "wave.unprepare"
		play  = "case prepared(s, sound) { ('some(k), r) -> { ignore(wave.play(k)); case s.playing { 'some(old) -> { s.playing := 'some(k); " + U + "(old) }; 'none -> { s.playing := 'some(k) } } }; ('none, r) -> () }"
		stop  = "case s.playing { 'some(k) -> { s.playing := 'none; " + U + "(k) }; 'none -> () }"
		over  = "is written over, and it may have"
		stale = "used after a call that may run another of the program's functions"
	)
	cases := []struct{ what, play, stop, why string }{
		{"put, taken out and ended", play, stop, ""},
		{"asked before the call and not after", "case s.playing { 'some(k) -> (); 'none -> case prepared(s, sound) { ('some(k), r) -> { ignore(wave.play(k)); s.playing := 'some(k) }; ('none, r) -> () } }", stop, over},
		{"ended in the cell", play, "case s.playing { 'some(k) -> { " + U + "(k); s.playing := 'none }; 'none -> () }", stale},
		{"ended and left there", play, "case s.playing { 'some(k) -> " + U + "(k); 'none -> () }", stale},
		{"dropped", play, "s.playing := 'none", over},
		{"taken out and forgotten", play, "case s.playing { 'some(k) -> { s.playing := 'none }; 'none -> () }", "is not given up on every path"},
		{"taken out and ended twice", play, "case s.playing { 'some(k) -> { s.playing := 'none; " + U + "(k); " + U + "(k) }; 'none -> () }", "given up once"},
		{"played in the cell", play, "case s.playing { 'some(k) -> ignore(wave.play(k)); 'none -> () }", ""},
		{"put in the cell and used", "case prepared(s, sound) { ('some(k), r) -> { case s.playing { 'some(old) -> { s.playing := 'some(k); " + U + "(old) }; 'none -> { s.playing := 'some(k) } }; ignore(wave.play(k)) }; ('none, r) -> () }", stop, "after it is put in a cell"},
		{"never put there", "case prepared(s, sound) { ('some(k), r) -> ignore(wave.play(k)); ('none, r) -> () }", "()", "is not given up on every path"},
	}
	at := map[string]string{}
	for _, c := range cases {
		at[c.what] = soundWindow(c.play, c.stop)
		_, err := genWin(t, at[c.what])
		if c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.why, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name string
		p    *bool
		what string
	}{
		{"PlantCellUnasked", &ir.PlantCellUnasked, "dropped"},
		{"PlantCellNamesLast", &ir.PlantCellNamesLast, "asked before the call and not after"},
	} {
		*c.p = true
		_, err := genWin(t, at[c.what])
		*c.p = false
		if err != nil {
			t.Errorf("with %s, %s: %v, so the test cannot fail", c.name, c.what, err)
		}
	}
}

// A FUNCTION THE HOST KEEPS READS NO VALUE OF THE RUN THAT GAVE IT (ADR 0133). It is a function of its own, whose names are its own, and one that read `b` below answered its message's number, since both are the second name of their function: a wrong answer, found by the
// window above when it read its device (views-2026-12-26).
func TestAKeptFunctionReadsNoValueOfTheRun(t *testing.T) {
	planted.Beside(t)
	prog := func(read, bind string) string {
		return "use windows/winuser\nuse windows/sysinfoapi\nexport fn main() {\n    a = sysinfoapi.GetTickCount()\n    b = sysinfoapi.GetTickCount()\n    ignore(winuser.MessageBeep(a))\n" + bind +
			"    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { " + read + " }, cbClsExtra : 0, cbWndExtra : 0,\n" +
			"        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : \"OroCap\" }\n    ignore(winuser.RegisterClassA(wc))\n}\n"
	}
	const why = "a value of the run that gives it to the host"
	cases := []struct{ what, src, why string }{
		{"a number", prog("b", ""), "reads b, " + why},
		{"a number in a pair", prog("p[0]", "    p = (b, 1)\n"), why},
		{"by a function it calls", prog("g(1)", "    g = fn(x) { x + b mod 2 }\n"), why},
		{"a constant", prog("c", "    c = 7\n"), ""},
		{"a var", prog("v", "    var v := b\n"), ""},
	}
	for _, c := range cases {
		_, err := genWin(t, c.src)
		if c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want a refusal saying %q, got %v", c.what, c.why, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantKeptOfAValue = true
	defer func() { eval.PlantKeptOfAValue = false }()
	if out, err := genWin(t, cases[0].src); err != nil || !strings.Contains(out, "ret i64 %v1") {
		t.Errorf("PlantKeptOfAValue: want the message's number answered for b, got %v\n%.1500s", err, out)
	}
}
