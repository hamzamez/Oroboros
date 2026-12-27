package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A CALL OF A FUNCTION NOT YET KNOWN IS MADE (the book's finding 235), once, where it is written: a definition's parameter, what hands one on, a
// name bound to a λ, a function's answer, a pair's component, a parameter whose set is an arrow. Each program prints as many times as it says in its
// source, whether or not what the calls answer is read.
func TestACallOfAnUnknownFunctionIsMade(t *testing.T) {
	const say = "fn(w) { io.print_int(w) }"
	const twice = "fn(w) { io.print_int(w); w * 10 }"
	const loop = "fn rep(f) () { loop a = 0 { a >= 3 -> (); else -> { f(a); again(a + 1) } } }\n"
	main := func(b string) string { return "export fn main(m ∈ 0..9) (Int) { " + b + " }\n" }
	progs := map[string]struct {
		src   string
		calls int
	}{
		"in a loop":           {loop + main("rep("+say+")\n 5"), 1},
		"two in a row":        {"fn rep(f) () { f(1); f(2) }\n" + main("rep("+say+")\n 5"), 2},
		"an unread name":      {"fn rep(f) (Int) { y = f(1)\n 6 }\n" + main("rep("+twice+")"), 1},
		"an ignored one":      {"fn rep(f) (Int) { ignore(f(1))\n 6 }\n" + main("rep("+twice+")"), 1},
		"handed on":           {loop + "fn outer(f) () { rep(f); rep(f) }\n" + main("outer("+say+")\n 5"), 2},
		"a definition's name": {"fn out(w) () { io.print_int(w) }\n" + loop + main("rep(out)\n 5"), 1},
		"a local λ":           {main("g = " + say + "\n g(1)\n g(2)\n 5"), 2},
		// its codomain is a claim, where `ignore(e)` is the unit and a statement by itself is not yet (printint-2026-12-27 §5)
		"under an arrow":          {"fn rep(f ∈ fn(w ∈ 0..9) (0..9)) (Int) { f(1); f(2); 6 }\n" + main("rep(fn(w) { ignore(io.print_int(w)); w })"), 2},
		"with no argument":        {"fn rep(f) () { f(); f(); () }\n" + main("rep(fn() { io.print_int(5) })\n 5"), 2},
		"in a case's arm":         {"fn rep(m, f) () { case m { 1 -> { f(m); () }; _ -> () } }\n" + main("rep(m, "+say+")\n 5"), 1},
		"what a call answers":     {"fn rep(f) () { h = f(1)\n h(2); () }\n" + main("rep(fn(a) { fn(b) { io.print_int(a + b) } })\n 5"), 1},
		"a pair's":                {"fn rep(p) () { (f, g) = p\n f(1); g(2); () }\n" + main("rep(("+say+", "+say+"))\n 5"), 2},
		"composed":                {"fn comp(f, g) { fn(x) { f(g(x)) } }\n" + main("h = comp("+twice+", "+twice+")\n h(m)\n 3"), 2},
		"read twice, made once":   {"fn two(f) { a = f(1)\n a + a }\n" + main("two("+twice+")"), 1},
		"a table's rule":          {"fn p(m, f) { t = alloc(array { f(k) : k ∈ 0..2 })\n t[1] }\n" + main("p(m, "+twice+")"), 1},
		"a tuple's component":     {"fn p(m, f) { (f(m), f(m + 1)) }\n" + main("(a, b) = p(m, "+twice+")\n b"), 2},
		"a variant's payload":     {"fn p(m, f) { if m > 3 { 'some(f(m)) } else { 'none } }\n" + main("x = p(m, "+twice+")\n 5"), 1},
		"a guard's second":        {"fn both(m, f) (Int) { if f(m) > 20 && f(m + 1) > 20 { 1 } else { 0 } }\n" + main("both(m, "+twice+")"), 2},
		"before and after a cell": {"fn p(m, f) { var c := m\n x = f(c)\n c := 7\n x + f(c) }\n" + main("p(m, "+twice+")"), 2},
	}
	for what, c := range progs {
		code, err := onGo(t, "use io\n"+c.src)
		if n := strings.Count(code, "Println"); err != nil || n != c.calls {
			t.Errorf("%s: it prints in %d places, want %d: %v", what, n, c.calls, err)
		}
	}
	// A CONSTANT HANDED AN EFFECT BY NAME IS A COMPUTATION: `x = call(io.print_int)` would print at each unfolding, so it is refused
	// (CheckDefs, the latent effect the one reader of PlantLatentUnread since step 5); with the fault the call is pure, the constant
	// accepted and its print dropped
	const handed = "use io\nfn call(f) { f(7) }\nx = call(io.print_int)\nexport fn main() { ignore(x); ignore(x) }\n"
	if _, err := onGo(t, handed); err == nil || !strings.Contains(err.Error(), "the body of x is a computation") {
		t.Errorf("a constant handed io.print_int: want it refused as a computation, got %v", err)
	}
	core.PlantLatentUnread = true
	_, err := onGo(t, handed)
	core.PlantLatentUnread = false
	if err != nil && strings.Contains(err.Error(), "is a computation") {
		t.Errorf("core.PlantLatentUnread: still refused, so this test cannot see the latent effect: %v", err)
	}
	// in the order written
	code, err := onGo(t, "use io\nfn two(f) { a = f(100)\n b = f(200)\n b - a }\n"+main("two("+twice+")"))
	if a, b := strings.Index(code, `("100")`), strings.Index(code, `("200")`); err != nil || a < 0 || a > b {
		t.Errorf("two calls in order: %v\n%s", err, code)
	}
}

// AN EXPANDED DEFINITION CAPTURES NOTHING (the book's finding 234): a definition applied to a λ that reads or writes a cell is put where its
// call stands (ADR 0144), its own names apart from all the λ's. `n = m + 5; f(n) + n` read its n for the caller's cell n.
func TestAnExpandedDefinitionCapturesNothing(t *testing.T) {
	t.Parallel()
	// the evaluator's environments are positional: at m = 3 the cell's n is 4 and search's own is 8, so f(n) + n is 12 + 8 and
	// main answers 2004 (a capture would read search's n in the λ, 2404)
	const src = "fn search(m, f) { n = m + 5\n  f(n) + n }\nexport fn main(m ∈ 0..9) (Int) { var n := 1\n  n := n + m\n  x = search(m, fn(d) { n + d })\n  x * 100 + n }\n"
	if got, err := onNode(t, src); err != nil || got != "2004" {
		t.Errorf("a cell read: %q, %v; want 2004", got, err)
	}
	for what, c := range map[string]string{
		"a written cell":        "fn search(f) () { n = 5\n ignore(f(n)) }\nexport fn main(m ∈ 0..9) (Int) { var n := 0\n search(fn(d) { n := n + d; true })\n n }\n",
		"a tuple pattern":       "fn pair(m) { (m, m + 1) }\nfn search(m, f) () { (n, r) = pair(m)\n ignore(f(n + r)) }\nexport fn main(m ∈ 0..9) (Int) { var n := 0\n search(m, fn(d) { n := n + d; true })\n n }\n",
		"a loop's variable":     "fn search(m, f) () { loop n = 0 { n >= m -> (); else -> { ignore(f(n)); again(n + 1) } } }\nexport fn main(m ∈ 0..9) (Int) { var n := 0\n search(m, fn(d) { n := (n + d) mod 97; true })\n n }\n",
		"a cell of its own":     "fn search(m, f) () { var n := m\n n := n + 1\n ignore(f(n)) }\nexport fn main(m ∈ 0..9) (Int) { var n := 0\n search(m, fn(d) { n := (n + d) mod 97; true })\n n }\n",
		"its λ's own parameter": "fn app(f, x, y) { f(x, y) }\nexport fn main(m ∈ 0..9) (Int) { var n := 0\n x = m + 1\n r = app(fn(y, x) { n := n + 1; y * 100 + x }, 5, x)\n r + n * 1000 }\n",
	} {
		if _, err := onGo(t, c); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
}
