package gen

import (
	"strings"
	"sync"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A CALL LEAVES IN A CELL, IT GIVES WHERE IT SUCCEEDED (ADR 0306): the path that knows it did not owes nothing and has nothing to give up, and every other owes all of it.
func TestWhatIsGivenWhereACallSucceeded(t *testing.T) {
	planted.Beside(t)
	const doors = `provides windows door {
    pub set Word = -2^31..2^31-1
    pub set Door = host "DOOR__*"
    pub set Pair = record { a ∈ Option(Door), b ∈ Option(Door), n ∈ Word }
    repr Pair c(a, b, n)
    pub fn open(n ∈ Word) (d ∈ Option(Door), r ∈ Word) ensure (r != 0 ⇒ d ↦ _) { host expr call OpenDoor(n, &d) lib "door" }
    pub fn both(n ∈ Word) (p ∈ Pair, r ∈ Word) ensure (r != 0 ⇒ p.a ↦ _ && p.b ↦ _) { host expr call OpenBoth(n, &p) lib "door" }
    pub fn found(n ∈ Word) (d ∈ Option(Door), r ∈ Word) ensure (r == 0 || r == 234 ⇒ d ↦ _) { host expr call FindDoor(n, &d) lib "door" }
    pub fn made(n ∈ Word) (d ∈ Option(Door), r ∈ Word) ensure (r >= 0 ⇒ d ↦ _) { host expr call MakeDoor(n, &d) lib "door" }
    pub fn again(p ∈ Pair inout) (r ∈ Word) ensure (r != 0 ⇒ p'.a ↦ _) { host expr call AgainDoor(p) lib "door" }
    pub fn close(d ∈ Door) () where d ↦ _ { host stmt call CloseDoor(d) lib "door" }
}
`
	asked := func(decl, body string) string {
		_, err := surfaceGen(t, "windows", map[string]string{"door/windows.oro": decl, "p.oro": "use door\nuse io\nfn opened(n ∈ 0..9) (Option(door.Door), door.Word) { door.open(n) }\nexport fn main() () { " + body + " }\n"})
		if err != nil {
			return err.Error()
		}
		return ""
	}
	const shut, forgotten, nothing = "case d { 'some(x) -> door.close(x); 'none -> () }", "is not given up on every path: door.close takes it", "where that call says it did not succeed, and gave nothing"
	early := "(d, r) = door.open(3); if r == 0 { io.print_line(\"no\") } else { " + shut + " }"
	pair := "(p, r) = door.both(3); if r == 0 { () } else { case p.a { 'some(x) -> door.close(x); 'none -> () }; case p.b { 'some(x) -> door.close(x); 'none -> () } }"
	again := "var p := record { a : 'none, b : 'none, n : 2 }; if door.again(p) == 0 { () } else { case p.a { 'some(x) -> door.close(x); 'none -> () } }"
	var wg sync.WaitGroup
	at := make(chan bool, 4)
	for _, c := range [][2]string{
		{early, ""},
		{"(d, r) = door.open(3); " + shut, ""},
		{"(d, r) = door.open(3); if r != 0 { " + shut + " } else { () }", ""},
		{"(d, r) = door.open(3); if r == 1 { " + shut + " } else { () }", forgotten},
		{"(d, r) = door.open(3); if r > 5 { " + shut + " } else { () }", forgotten},
		{"(d, r) = door.open(3); if r != 0 { " + shut + " } else { " + shut + " }", nothing},
		{pair, ""},
		{strings.Replace(pair, "case p.b { 'some(x) -> door.close(x); 'none -> () }", "()", 1), forgotten},
		{"(d, r) = opened(3); if r == 0 { () } else { " + shut + " }", ""},
		{"(d, r) = opened(3); if r == 0 { " + shut + " } else { () }", forgotten},
		{"(d, r) = door.open(3); no = r == 0; if no { () } else { " + shut + " }", ""},
		{again, ""},
		{strings.Replace(again, "case p.a { 'some(x) -> door.close(x); 'none -> () }", "()", 1), forgotten},
		{"(d, r) = door.found(3); if r == 0 { " + shut + " } else if r == 234 { " + shut + " } else { () }", ""},
		{"(d, r) = door.found(3); if r == 0 { " + shut + " } else { () }", forgotten},
		{"(d, r) = door.found(3); if r != 0 && r != 234 { () } else { " + shut + " }", ""},
		{"(d, r) = door.made(3); if r < 0 { () } else { " + shut + " }", ""},
		{"(d, r) = door.made(3); if r <= 0 { () } else { " + shut + " }", forgotten},
	} {
		wg.Add(1)
		go func() {
			at <- true
			defer func() { <-at; wg.Done() }()
			if bad := asked(doors, c[0]); c[1] == "" && bad != "" || !strings.Contains(bad, c[1]) {
				t.Errorf("%s: want %q, got %q", c[0], c[1], bad)
			}
		}()
	}
	wg.Wait()
	for _, c := range [][3]string{
		{"(r != 0 ⇒ d ↦ _)", "(n != 0 ⇒ d ↦ _)", "the condition is its answer compared with a number"},
		{"(r != 0 ⇒ d ↦ _)", "(r != 0 && r == 0 ⇒ d ↦ _)", "which is never"},
		{"(r != 0 ⇒ d ↦ _)", "(r != 0 ⇒ d ↦ _ && r > 0)", "what is given where the call succeeded is what it leaves in a cell"},
		{"r ∈ Word) ensure (r != 0 ⇒ d ↦ _)", "r ∈ Door) ensure (r != 0 ⇒ d ↦ _)", "it answers no integer that would say so"},
	} {
		if !strings.Contains(doors, c[0]) {
			t.Fatalf("%s is not in the declarations", c[0])
		}
		if bad := asked(strings.Replace(doors, c[0], c[1], 1), "()"); !strings.Contains(bad, c[2]) {
			t.Errorf("%s: want %q, got %q", c[1], c[2], bad)
		}
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&ir.PlantGivenAlways}, func() {
		if bad := asked(doors, early); !strings.Contains(bad, forgotten) {
			t.Errorf("PlantGivenAlways is not seen: %q", bad)
		}
	})
}

// WHAT CreateProcess LEAVES IN ITS STRUCT IS CLOSED, though the target takes that call apart, the table it is lent to write being handed back beside the answer.
func TestWhatCreateProcessGivesIsClosed(t *testing.T) {
	planted.Beside(t)
	asked := func(body string) string {
		_, err := surfaceGen(t, "windows", map[string]string{"p.oro": "use windows/handleapi\nuse windows/processthreadsapi\nfn run(c ∈ Array(0..255) inout) () where len(c) >= 1 && c[len(c)-1] == 0 {\n" +
			"    (p, ok) = processthreadsapi.CreateProcessA_null(c, 'none, 'none, 0, 0, 'none, zero(processthreadsapi.STARTUPINFOA))\n    if ok == 0 { () } else { " + body + " }\n}\n" +
			"export fn main() () { var c := array { 0 : _ ∈ 0..5 }; run(c) }\n"})
		if err != nil {
			return err.Error()
		}
		return ""
	}
	const one, two = "case p.hProcess { 'some(x) -> ignore(handleapi.CloseHandle(x)); 'none -> () }", "case p.hThread { 'some(x) -> ignore(handleapi.CloseHandle(x)); 'none -> () }"
	if bad := asked(one + "; " + two); bad != "" {
		t.Errorf("both closed: %s", bad)
	}
	if bad := asked(one); !strings.Contains(bad, "is not given up on every path") {
		t.Errorf("the thread's forgotten: got %q", bad)
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&emit.PlantPartsOfTheRawAlone}, func() {
		if bad := asked(one); strings.Contains(bad, "is not given up on every path") || bad == "" {
			t.Errorf("PlantPartsOfTheRawAlone is not seen: %q", bad)
		}
	})
}
