package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// given is a program that opens Windows' empty file in one function, closes it in another, and does BODY between.
func given(shut, body string) string {
	return `use io
use int
use result
use time
use windows/fileapi
use windows/handleapi
use windows/winnt
use windows/minwindef
use windows/errhandlingapi
fn opened(p ∈ String, n ∈ 0..9) (result.Result(winnt.HANDLE, minwindef.DWORD)) where nulfree(p) {
    k = loop i = 0 invariant 0 <= i && i <= n { i >= n -> i; else -> again(i + 1) }
    case fileapi.CreateFileA(p, 2^31, 7, 'none, 3, 128, 'none) {
        'some(h) -> result.'ok(h)
        'none -> result.'err(if k > 9 { 1 } else { errhandlingapi.why(0) })
    }
}
fn shut(h ∈ winnt.HANDLE, n ∈ 0..9) (0..9) {
    k = loop i = 0 invariant 0 <= i && i <= n { i >= n -> i; else -> again(i + 1) }
    ` + shut + `
    k
}
export fn main() {
    n = if time.unix() < 0 { 3 } else { 5 }
    name = if n == 3 { "a" } else { "nul" }
    if nulfree(name) {
        case opened(name, n) {
            result.'ok(h) -> { ` + body + ` }
            result.'err(e) -> io.print_int(e)
        }
        case opened("no such file here", n) { result.'ok(h) -> { ignore(shut(h, n)); () }; result.'err(e) -> io.print_int(e) }
    }
}
`
}

// WHAT A BODY GIVES, TAKES AND HOLDS IS FOUND (ir/bodygives.go), and asked of it and of each of its callers: a file opened in one function and closed in another is compiled with each body once, and one that a
// path of either does not close is refused.
func TestABodyGivesWhatItWasGiven(t *testing.T) {
	closing(t)
	const closes, whole, leak, used = `ignore(handleapi.CloseHandle(h))`, `io.print_int(shut(h, n))`, `io.print_int(n)`, `k = shut(h, n); (size, ok) = fileapi.GetFileSizeEx(h); io.print_int(k + ok)`
	opened := func(src, want string) int {
		t.Helper()
		was := eval.Bodies.Fell.Get() + eval.Bodies.Opened.Get()
		answersOn(t, src, want, "windows")
		return eval.Bodies.Fell.Get() + eval.Bodies.Opened.Get() - was
	}
	if n := opened(given(closes, whole), "5 2"); n != 0 {
		t.Errorf("%d bodies went back to their calls", n)
	}
	refused := []struct{ src, why string }{
		{given(closes, leak), "is not given up on every path"},
		{given(closes, used), "is read after"},
		{given("if n > 4 { "+closes+" } else { () }", whole), "is not given up on every path"},
		{given("()", whole), "is not given up on every path"},
	}
	for _, r := range refused {
		answersOn(t, r.src, "!"+r.why, "windows")
	}
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"PlantBodyGivesUnsaid": &eval.PlantBodyGivesUnsaid, "PlantBodyGivesAlways": &ir.PlantBodyGivesAlways} {
		*p = true
		if opened(given(closes, whole), "5 2") == 0 {
			t.Errorf("%s: no body was opened", name)
		}
		*p = false
	}
	for _, c := range []struct {
		name string
		p    *bool
		src  string
	}{{"PlantBodyUnheard", &emit.PlantBodyUnheard, refused[0].src}, {"PlantTakenByABodyUnasked", &ir.PlantTakenByABodyUnasked, refused[2].src}} {
		*c.p = true
		if got, _ := answeredOn(t, c.src, "5 2", "windows"); strings.Contains(got, "given up") {
			t.Errorf("%s: want the program accepted, and what it opened left open: %.300s", c.name, got)
		}
		*c.p = false
	}
}
