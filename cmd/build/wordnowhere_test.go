package build

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// A WORD THAT IS NOWHERE HAS NO LENGTH (wordnowhere-2026-12-31). A new table of texts holds no address before its first store, and a store ends the word it replaces: the length was loaded before the
// question whose the word is. A constant table's stores are written out, so the load is at an address LLVM knows nothing of, and it may drop it only where nobody asks the length.

// nowhereProgram stores two texts in a new table, whose function is compiled once and whose texts are read after others are made.
const nowhereProgram = `use io
fn pick(t ∈ Array(String), n ∈ 1..9) (String) where len(t) == 3 { if n > 4 { t[0] } else { t[1] } }
fn g(src ∈ Array(0..127), n ∈ 1..9) () where len(src) >= 64 {
    a = ascii(src, n, 5)
    r = {
        var u := array { a, a, "" }
        u[2] := ascii(src, n, 7)
        pick(u, n)
    }
    b = ascii(src, 30, 5)
    io.print_line(a)
    io.print_line(r)
    io.print_line(b)
}
export fn main() () { s = alloc(array { 65 + k % 20 : k ∈ 0..63 }); g(s, 3); g(s, 7) }
`

func TestAWordThatIsNowhereHasNoLength(t *testing.T) {
	t.Parallel()
	const want = "DEFGH DEFGH KLMNO HIJKL HIJKL KLMNO"
	for _, target := range []string{"windows", "windows32", "go"} {
		if got, err := runOn(t, nowhereProgram, target); err != nil || strings.Join(strings.Fields(got), " ") != want {
			t.Errorf("%s: %q, %v; want %q", target, got, err, want)
		}
	}
	// a message ends its places, and one its constructor has not is nowhere: the process has ended, and nobody takes these
	const lost = `use io
use time
set M = 'one(Array(0..1000)) ∪ 'two(Array(String)) ∪ 'bare
fn quitter() () receive M { receive { 'bare -> (); 'one(_) -> (); 'two(_) -> () } }
export fn main() () {
    e = start(quitter())
    k = 3 + time.unix() mod 1
    loop i = 0 {
        i >= 6 -> ()
        else -> { send(e, 'one(alloc(array { i + j : j ∈ 0..k }))); send(e, 'bare); again(i + 1) }
    }
    io.print_line("sent")
}
`
	for _, target := range []string{"windows", "windows32"} {
		if got, err := runOn(t, lost, target); err != nil || strings.TrimSpace(got) != "sent" {
			t.Errorf("%s, a message nobody takes: %q, %v", target, got, err)
		}
	}
	// the length read before the question, as before
	dir := changedTargets(t, "../llvm/lang", "{ if shares.last(t) { release(t, held(t), w) } else { true } }", "{ n = held(t); if shares.last(t) { release(t, n, w) } else { true } }")
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(nowhereProgram), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := strings.TrimSuffix(p, "oro") + "exe"
	if err := run(dir, p, "windows", exe, filepath.Join("..", "..", "lib"), false, false, ""); err != nil {
		t.Fatal(err)
	}
	if b, err := exec.Command(exe).Output(); err == nil {
		t.Errorf("with the length read first the program ran to its end: %q; want it stopped", b)
	}
}

// A PATH THAT NEVER RETURNS ENDS ITS FUNC. Go asks a terminating statement at the end of a func with a result, and a call is one only where it is the built-in panic: `gos.Exit(3)` in a function that
// answers an integer was refused by Go, "missing return", at an export since the first of them, and in any body once bodies are compiled apart.
func TestAPathThatNeverReturnsEndsItsFunc(t *testing.T) {
	closing(t)
	const src = `use go/os as gos
use io
fn first(b ∈ Array(0..255), x ∈ 0..255) (Int) {
    n = loop i = 0 { i >= len(b) -> -1; b[i] == x -> i; else -> again(i + 1) }
    if n >= 0 { n } else { gos.Exit(3) }
}
export fn main() () {
    b = utf8_encode(if len(gos.Args()) > 0 { "abc,d" } else { "x" })
    io.print_int(first(b, 44))
    io.print_int(first(b, 99))
    io.print_int(first(b, 47))
}
`
	ask := func() (string, int, error) {
		got, err := runOnMayFail(t, src, "go")
		var x *exec.ExitError
		if errors.As(err, &x) {
			return strings.Join(strings.Fields(got), " "), x.ExitCode(), nil
		}
		return got, 0, err
	}
	if got, status, err := ask(); err != nil || got != "3 2" || status != 3 {
		t.Errorf("got %q, status %d, %v; want 3 2, status 3", got, status, err)
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantEndUnsaid = true
	got, status, _ := ask() // Go's own refusal, a status of its build: no program runs, so nothing is printed
	golang.PlantEndUnsaid = false
	if got != "" || status == 3 {
		t.Errorf("with the end unsaid Go took the program: %q, status %d", got, status)
	}
}
