package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE PROGRAMS OF docs/concurrency-programs.md, whole, on each target that has processes: a room each of whose members hears what one says, a sum whose workers may die at any line, and a server
// asked more than it can do. The order things happen in is the scheduler's, one function of the program, so each target says the same.
// Planted, on windows: what is sent lent and not kept, so given back before it is read; and a process's crash the program's.
func TestTheProgramsOfProcesses(t *testing.T) {
	planted.Beside(t)
	want := map[string]string{
		"room":   "1 hello 2 hello 2 anyone?",
		"total":  "4340 and 20 lines lost",
		"front":  "twelve are answered read 14",
		"group":  "the sum is 10 begun 4 times",
		"primes": "62 primes, the last 293",
		"late":   "a: read in 20 c: read in 100 b: not in 300",
	}
	says := func(name, target string) (string, error) {
		src, err := os.ReadFile(filepath.Join("..", "..", "examples", "processes", name+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		return runOnMayFail(t, string(src), target)
	}
	for name := range want {
		for _, target := range []string{"go", "browser", "windows", "windows32"} {
			if got, err := says(name, target); err != nil || got != want[name] {
				t.Errorf("%s on %s says %q, %v, want %q", name, target, got, err, want[name])
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []*bool{&ir.PlantCrashRealized} {
		*p = true
		got, err := says("total", "windows")
		*p = false
		if err == nil && got == want["total"] {
			t.Error("planted, and the sum is right still")
		}
	}
}

// A BODY COMPILED ONCE IS OF WHATEVER PROCESS CALLS IT, so it does not know what its process takes: `self` there was the address of a process that takes nothing, and a program whose main gives its own to
// two others was refused on windows, from the day bodies were compiled once from 100 statements there (selfofnobody-2026-12-31). Its call is written out, as one that receives is.
func TestABodyKnowsNoProcess(t *testing.T) {
	closing(t)
	const src = `use io
use int
use supervise
set ToScreen = 'sum(Int) ∪ 'begun(0..1)
fn group(k ∈ 0..1, screen ∈ Address(ToScreen)) () receive Ending { send(screen, 'begun(k)) }
export fn main() () receive ToScreen {
    here = self
    ignore(start(supervise.keep(2, fn() { group(1, here) })))
    ignore(start(supervise.keep(2, fn() { group(1, here) })))
    receive { 'begun(k) -> io.print_line("begun " ++ int.decimal(k)); 'sum(n) -> () }
}
`
	for _, target := range []string{"windows", "windows32", "go"} {
		if got, err := runOnMayFail(t, src, target); err != nil || strings.TrimSpace(got) != "begun 1" {
			t.Errorf("%s: %q, %v", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantSelfOfNobody = true
	defer func() { eval.PlantSelfOfNobody = false }()
	if _, err := runOnMayFail(t, src, "windows"); err == nil || !strings.Contains(err.Error(), "here is Address(∅)") {
		t.Errorf("planted, and it is said: %v", err)
	}
}

// A MESSAGE NO ARM TAKES IS LEFT, AND THE NEXT IS ASKED BY THE SAME GUARDS: a table only one of them reads is read again, so it is not given back where that guard is done. It was, on windows, and the program ended in the
// heap's own check.
func TestAMessageLeftIsReadAgain(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use int
set ToWait = 'a(0..1000) ∪ 'b(0..1000)
set ToMain = 'got(0..100000) ∪ 'never
fn wait(n ∈ 1..1000, to ∈ Address(ToMain)) () receive ToWait {
    t = { var b := array { 0 : _ ∈ 0..29 }; loop i = 0 { i >= 30 -> (); else -> { b[i] := (n * i + 7) mod 101; again(i + 1) } }; b }
    k = receive { 'a(x) if x == t[x mod 30] + 500 -> x; 'b(x) if x == 34 -> x }
    send(to, 'got(k))
}
export fn main() () receive ToMain {
    w = start(wait(20, self))
    send(w, 'a(3))
    send(w, 'a(5))
    send(w, 'b(7))

    send(w, 'a(3)); send(w, 'b(34))
    loop i = 0 { i >= 30 -> (); else -> { send(w, 'a(i)); again(i + 1) } }
    receive { 'got(k) -> io.print_line(int.decimal(k)); 'never -> () }
}
`
	for _, target := range []string{"go", "browser", "windows"} {
		if got, err := runOnMayFail(t, src, target); err != nil || got != "34" {
			t.Errorf("on %s it says %q, %v, want 34", target, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantPassUnread = true
	_, err := runOnMayFail(t, src, "windows")
	ir.PlantPassUnread = false
	if err == nil || !strings.Contains(err.Error(), "W11") {
		t.Errorf("with the way back unread, want W11's refusal, got %v", err)
	}
}
