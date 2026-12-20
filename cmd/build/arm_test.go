package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
)

// AN ARM'S BINDER IS ITS OWN (core/desugar.go's armApart): it shadows a name in scope, a
// binding, a cell, a parameter or another arm's, as any binder does, with its projections
// and its guard; and a message names it as the program did. The fault: the binder left
// the name the program wrote, which the enclosing binder then closes over, and the case
// is refused as a pattern that is (some #0.0).
func TestAnArmsBinderIsItsOwn(t *testing.T) {
	const head = `use io
set P = record { l ∈ 0..9, h ∈ 0..9 }
fn f(n) { if n > 0 { 'some(n) } else { 'none } }
fn g(n ∈ 0..9) { if n > 0 { 'some(record { l : n, h : 9 }) } else { 'none } }
fn p(b ∈ 0..9) (0..9) { case f(b) { 'some(b) -> b
    'none -> 0 } }
`
	src := head + `export fn main() {
    b = 3
    case f(b) {
        'some(b) -> io.print_int(b + 1)
        'none -> ()
    }
    var c := 4
    case f(c) {
        'some(c) if c > 9 -> io.print_int(0 - 1)
        'some(c) -> case g(c) {
            'some(c) -> io.print_int(c.l + c.h)
            'none -> ()
        }
        'none -> ()
    }
    case (b, c) {
        (b, 0) -> io.print_int(b)
        (c, b) -> io.print_int(10 * c + b)
    }
    io.print_int(p(7))
}
`
	if got, err := runOn(t, src, "go"); err != nil || got != "4 13 34 7" {
		t.Errorf("%q, %v; want 4 13 34 7", got, err)
	}
	core.PlantArmBinderShared = true
	_, err := runOnMayFail(t, src, "go")
	core.PlantArmBinderShared = false
	if err == nil || !strings.Contains(err.Error(), "pattern") {
		t.Errorf("the binder the enclosing name: want it refused as no pattern, got %v", err)
	}
	bad := head + "fn q(b ∈ 0..20) (0..20) { case f(b) { 'some(b) -> { assert b < 10\n b }\n 'none -> 0 } }\nexport fn main() { loop i = 0 { i < 20 -> { io.print_int(q(i))\n again(i + 1) }\n else -> () } }\n"
	if _, err := runOnMayFail(t, bad, "go"); err == nil || strings.Contains(err.Error(), "#arm") || !strings.Contains(err.Error(), "assert") {
		t.Errorf("a false assertion on an arm's binder: want it refused in names the program wrote, got %v", err)
	}
}
