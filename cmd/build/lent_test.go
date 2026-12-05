package main

import (
	"os"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/planted"
)

// WHAT A WINDOW PROCEDURE IS LENT (ADR 0200). message(m, w, l) is a symbol of the logic that only Windows gives, in the
// procedure's claim, and a reader of what l is the address of asks for it and for its own message's number. The program
// is examples/native/listview-win.oro, four messages in four shapes: read, read behind a code the first read says,
// written back, and a table beside its length. It prints what C's does, on both triples.
//
// What must be refused, each its reason read: an address made up; another message's lParam; the notification read as a
// list view's with no test of its code; another integer of the message's own; an lParam kept and read in a later call;
// a forged message forwarded; a spec in a computation, and in a loop's invariant.
func TestAWindowProcedureReadsWhatItIsLent(t *testing.T) {
	b, err := os.ReadFile("../../examples/native/listview-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	const want = "300 4 110 5 111 2 1"
	for _, tg := range []string{"windows", "windows32"} {
		if got, err := runOnMayFail(t, src, tg); err != nil || got != want {
			t.Errorf("on %s: want %s, got %q, %v", tg, want, got, err)
		}
	}
	with := func(a, c string) string {
		t.Helper()
		if !strings.Contains(src, a) {
			t.Fatalf("the program has no %q", a)
		}
		return strings.Replace(src, a, c, 1)
	}
	kept := strings.NewReplacer("record { row ∈ -1..1000 }", "record { row ∈ -1..1000, kept ∈ minwindef.LPARAM }",
		"record { row : -1 }", "record { row : -1, kept : 0 }",
		"            n = winuser.Notify(m, w, l)\n", "            s.kept := l\n            n = winuser.Notify(m, w, l)\n",
		"            say(s.row)\n", "            x = winuser.Notify(78, 0, s.kept)\n            say(x.code)\n").Replace(src)
	for _, c := range []struct{ name, src, why string }{
		{"an address made up", with("winuser.Notify(m, w, l)", "winuser.Notify(m, w, 1234567)"), "requires `windows/winuser`.message(m, w, 1234567)"},
		{"another message's lParam", with("m == wm_notify ->", "m == 5 ->"), "`windows/winuser`.Notify requires m == 78, which does not"},
		{"no test of the code", with("if n.code == lvn_itemchanged {", "if n.code != 7 {"), "requires `windows/winuser`.code(m, w, l) == 4294967195"},
		{"another integer of the message", with("winuser.GetMinMaxInfo(m, w, l)", "winuser.GetMinMaxInfo(m, w, w & 65535)"), "which does not follow"},
		{"an lParam kept, and read in a later call", kept, "requires `windows/winuser`.message(78, 0, "},
		{"a forged message forwarded", with("winuser.DefWindowProcA(h, m, w, l)", "winuser.DefWindowProcA(h, 12, 0, 1234567)"), "requires `windows/winuser`.message(12, 0, 1234567)"},
		{"a spec computed", with("m == wm_create ->", "m == wm_create && winuser.message(m, w, l) ->"), "winuser`.message is the logic's: a spec with no body is computed by nothing"},
		{"a spec in an invariant", with("            say(c.cx)\n", "            say(loop i = 0 invariant winuser.message(m, w, l) { i > 3 -> i; else -> again(i + 1) })\n"),
			"winuser`.message is the logic's, and a loop's `invariant` holds it past the call it is a fact of"},
	} {
		for _, tg := range []string{"windows", "windows32"} {
			if _, err := buildOnly(t, c.src, tg); err == nil || !strings.Contains(err.Error(), c.why) {
				t.Errorf("%s, on %s: want refused (%s), got %v", c.name, tg, c.why, err)
			}
		}
	}
	// the fact need not be stated in step's header: it is then expanded where its claims need the λ's facts (P4)
	silent := with("(minwindef.LRESULT) where winuser.message(m, w, l) {", "(minwindef.LRESULT) {")
	if got, err := runOnMayFail(t, silent, "windows"); err != nil || got != want {
		t.Errorf("not stated in the header: want %s, got %q, %v", want, got, err)
	}
	// THE FAULTS
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for _, p := range []struct {
		name  string
		plant *bool
	}{
		{"the claim's where unread", &emit.PlantClaimWhereUnread},
		{"a spec's name in a claim as written", &emit.PlantSpecNameBare},
		{"a promise about a struct answered unread", &emit.PlantFreshStructEnsureUnread},
	} {
		*p.plant = true
		_, err := buildOnly(t, src, "windows")
		*p.plant = false
		if err == nil {
			t.Errorf("with %s the program should be refused, so the witness can fail", p.name)
		}
	}
	for _, p := range []struct {
		name  string
		plant *bool
		src   string
	}{
		{"a spec let stand in a computation", &core.PlantSpecComputed, with("m == wm_create ->", "m == wm_create && winuser.message(m, w, l) ->")},
		{"a spec let stand in an invariant", &core.PlantSpecInvariant, with("            say(c.cx)\n", "            say(loop i = 0 invariant winuser.message(m, w, l) { i > 3 -> i; else -> again(i + 1) })\n")},
	} {
		*p.plant = true
		_, err := buildOnly(t, p.src, "windows")
		*p.plant = false
		if err != nil && strings.Contains(err.Error(), "is the logic's") {
			t.Errorf("with %s the refusal should not be this one: %v", p.name, err)
		}
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantSpecOwesRange = true
	_, err = buildOnly(t, kept, "windows")
	emit.PlantSpecOwesRange = false
	if err == nil || !strings.Contains(err.Error(), "`step~at1` requires") {
		t.Errorf("with a spec's arguments marked, the claim on step's own call should not follow: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	// a pointer carried by an integer passed as the integer is two arguments on i686
	emit.PlantAddressUncarried = true
	got, err := runOnMayFail(t, src, "windows32")
	emit.PlantAddressUncarried = false
	if err == nil && got == want {
		t.Error("with an address uncarried the program still prints what it should on windows32, so the witness cannot fail")
	}
}

// A MESSAGE IS DISPATCHED WHERE IT CAME FROM: DispatchMessageA and IsDialogMessageA ask that GetMessageA gave the message,
// so a program's own, whose lParam a procedure would believe, is refused. The claim is on three fields of a struct passed
// by address, and the promise on three read back.
func TestAMessageIsDispatchedWhereItCameFrom(t *testing.T) {
	b, err := os.ReadFile("../../examples/native/wndproc-win.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	for _, tg := range []string{"windows", "windows32"} {
		if got, err := runOnMayFail(t, src, tg); err != nil || got != "3 3" {
			t.Errorf("the loop on %s: want 3 3, got %q, %v", tg, got, err)
		}
	}
	const call = "winuser.DispatchMessageA(msg)"
	for _, c := range []struct{ name, arg, why string }{
		{"a field changed", "msg with { lParam : 1234567 }", "requires `windows/winuser`.queued(`msg#message`, `msg#wParam`, 1234567)"},
		{"made by the program", "record { hwnd : 'some(h), message : 78, wParam : 0, lParam : 1234567, time : 0, pt : record { x : 0, y : 0 } }",
			"requires `windows/winuser`.queued(78, 0, 1234567)"},
	} {
		// the evaluator says the fields by their names, the old by their values (owed: a record's fields substituted at a `where`)
		if _, err := buildOnly(t, strings.Replace(src, call, "winuser.DispatchMessageA("+c.arg+")", 1), "windows"); !says(err, c.why+"|DispatchMessageA requires `windows/winuser`.queued(msg.message, msg.wParam, 1234567) == 1, which does not follow|DispatchMessageA requires `windows/winuser`.queued(78, 0, 1234567) == 1") {
			t.Errorf("%s: want refused (%s), got %v", c.name, c.why, err)
		}
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for _, p := range []struct {
		name  string
		plant *bool
	}{
		{"a field read through a reference opaque", &emit.PlantRefFieldOpaque},
		{"a promise over one leaf alone", &emit.PlantOneLeafPromise},
	} {
		*p.plant = true
		_, err := buildOnly(t, src, "windows")
		*p.plant = false
		if err == nil {
			t.Errorf("with %s the loop should be refused, so the witness can fail", p.name)
		}
	}
}

// A MESSAGE SENT IS THE PROGRAM'S OWN, OR A MEMBER (ADR 0200, 0141): SendMessageA and PostMessageA take WM_APP's range, whose
// integers are integers to every window, and any other number is refused where it is written.
func TestAMessageSentIsTheProgramsOwnOrAMember(t *testing.T) {
	const head = "use win/print\nuse windows/winuser\nuse windows/windef\nexport fn main() {\n" +
		"    case winuser.CreateWindowExA(0, \"STATIC\", \"x\", 2^31, 0, 0, 30, 20, 'none, 'none, 'none, 'none) {\n" +
		"        'some(h) -> { ignore("
	const tail = "); ignore(print.print_int(winuser.GetTextLength(h))) }\n        'none -> ()\n    }\n}\n"
	for _, c := range []string{"winuser.SendMessageA(h, 12, 0, 1234567)", "winuser.PostMessageA('some(h), 1025, 0, 0)", "winuser.SendMessageA(h, 49152, 0, 0)"} {
		if _, err := buildOnly(t, head+c+tail, "windows"); !says(err, "parameter m is declared in 32768..49151|, which is false here") { // the old's words, or the evaluator's: its where, refuted
			t.Errorf("%s: want refused, got %v", c, err)
		}
	}
	for _, c := range []string{"winuser.SendMessageA(h, 32768, 0, 1234567)", "winuser.PostMessageA('some(h), 49151, 1234567, 1234567)", "winuser.Command(h, 5)"} {
		if got, err := runOnMayFail(t, head+c+tail, "windows"); err != nil || got != "1" {
			t.Errorf("%s: want 1, got %q, %v", c, got, err)
		}
	}
}
