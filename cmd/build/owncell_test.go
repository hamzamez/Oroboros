package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// counterOf is a record over a cell of its own (ADR 0307).
const counterOf = "fn counter(n) { var c := n; record { bump : fn() { c := c + 1 }, value : fn() { c } } }\n"

const heldTable = "fn held() { var t := array { 3, 4, 5 }; record { t : t, set : fn(x) { t[0] := x }, get : fn() { t[0] } } }\n"

// ownCell is a program with defs before main and body in it, z a 0 that is not known while compiling.
func ownCell(defs, body string) string {
	return "use io\nuse time\n" + defs + "export fn main() {\n    z = if time.unix() < 0 { 1 } else { 0 }\n    " + strings.ReplaceAll(body, "\n", "\n    ") + "\n}\n"
}

// A BLOCK'S CELL LIVES WITH WHAT REACHES IT (ADR 0307): `{ c = { var n := 0; R }; rest }` is `{ var n := 0; c = R; rest }`, and was refused, "a place is read out of its scope".
func TestABlockAnswersFunctionsOverItsCell(t *testing.T) {
	planted.Beside(t)
	for _, c := range []struct{ defs, body, want string }{
		{counterOf, "a = counter(z); b = counter(10 + z)\na.bump(); b.bump(); a.bump()\nio.print_int(a.value()); io.print_int(b.value())", "2 11"},
		{counterOf, "a = counter(z); d = a\nd.bump()\nio.print_int(a.value())", "1"}, // two names of one cell
		{counterOf, "r = loop i = z, s = 0 { i >= 4 -> s; else -> { c = counter(i); c.bump(); c.bump(); again(i + 1, s + c.value()) } }\nio.print_int(r)", "14"},
		{counterOf, "c = counter(z)\nloop i = z { i >= 5 -> (); else -> { c.bump(); again(i + 1) } }\nio.print_int(c.value())", "5"},
		{counterOf, "r = { b = counter(10); b.bump(); b.value() }\nc = counter(20); c.bump()\nio.print_int(r * 100 + c.value() + z)", "1121"},
		{counterOf + "fn pair(n) { a = counter(n); b = counter(2 * n); record { both : fn() { a.bump(); b.bump() }, sum : fn() { a.value() + b.value() }, first : a } }\n",
			"p = pair(3 + z); p.both(); p.both(); f = p.first; f.bump()\nio.print_int(p.sum())", "14"},
		{counterOf + "fn twice(c) { c.bump(); c.bump() }\n", "a = counter(z); twice(a); b = counter(5); twice(b)\nio.print_int(a.value() * 10 + b.value())", "27"},
		{"fn ticks() { var c := 0; fn() { c := c + 1; c } }\n", "f = ticks(); g = ticks()\na = f(); b = f(); d = g()\nio.print_int(a * 100 + b * 10 + d + z)", "121"},
		{"fn log() { var s := \"\"; record { add : fn(t) { s := s ++ t }, all : fn() { s } } }\n",
			"a = log(); b = log()\nloop i = z { i >= 3 -> (); else -> { a.add(\"x\"); b.add(\"yz\"); again(i + 1) } }\nio.print_line(a.all()); io.print_line(b.all())", "xxx yzyzyz"},
		{"fn names() { var m := map(8); var n := 0; record { put : fn(k) { if len(m) < 8 { m[k] := n; n := n + 1 } else { } }, get : fn(k) { case m[k] { 'some(v) -> v; 'none -> -1 } } } }\n",
			"a = names(); b = names()\na.put(\"x\"); a.put(\"y\"); b.put(\"y\")\nio.print_int(a.get(\"y\") * 10 + b.get(\"y\") + b.get(\"x\") + z)", "9"},
		{"fn held(n) { var t := array { k : k ∈ 0..n }; record { put : fn(i, x) { if 0 <= i && i < len(t) { t[i] := x } else { } }, table : fn() { alloc(t) } } }\n",
			"a = held(3); b = held(3)\na.put(z, 9); b.put(1, 8); u = a.table(); v = b.table(); a.put(z, 1)\nio.print_int(u[0] * 100 + v[1] * 10 + a.table()[0])", "981"},
		{counterOf + "fn deep(n) { fn(x) { var c := n; fn(y) { c := c + x + y; c } } }\n", // in an 'some, of a function of a function, in a product, and with one part another
			"o = { var c := 5 + z; 'some(fn() { c := c + 1; c }) }\nr = case o { 'some(f) -> { ignore(f()); f() }; 'none -> 0 }\nh = deep(5 + z)(10); ignore(h(1))\n" +
				"(a, b) = { x = counter(1); y = counter(2); (x, y) }; a.bump(); b.bump(); b.bump()\ne = a with { value : fn() { 100 + a.value() } }; e.bump()\n" +
				"io.print_int(r); io.print_int(h(2)); io.print_int(e.value() * 10 + b.value())", "7 28 1034"},
	} {
		answersOn(t, ownCell(c.defs, c.body), c.want, "go", "browser", "windows")
	}
	const known = "a = counter(z + 4); assert a.value() == z + 4; a.bump(); assert a.value() == z + 5\nio.print_int(a.value())"
	answersOn(t, ownCell(counterOf, known), "5", "go") // what the cell holds is known through the record
	answersOn(t, ownCell(counterOf, "a = counter(z); a.bump(); assert a.value() == z; io.print_int(a.value())"), "!is false", "go")
	// the walls: a function is no value of the run
	answersOn(t, ownCell(counterOf, "c = if z == 0 { counter(1) } else { counter(2) }; c.bump(); io.print_int(c.value())"), "!which function a choice gives", "go")
	answersOn(t, ownCell(counterOf, "r = loop i = z, k = counter(7), s = 0 { i >= 3 -> s; else -> { k.bump(); again(i + 1, counter(i), s + k.value()) } }\nio.print_int(r)"),
		"!Call it in the round, and carry what it answers", "go")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantCellEndsWithItsBlock, ownCell(counterOf, "a = counter(z); a.bump(); io.print_int(a.value())"), "1", "go")
}

// A TABLE BESIDE THE FUNCTION THAT WRITES IT is a version of the buffer, as it is where the `var` is in the block itself: read before the write, and refused after it.
func TestATableBesideTheFunctionThatWritesIt(t *testing.T) {
	planted.Beside(t)
	answersOn(t, ownCell(heldTable, "h = held()\nio.print_int(h.t[0]); h.set(5 + z); io.print_int(h.get())"), "3 5", "go", "browser", "windows")
	answersOn(t, ownCell(heldTable, "h = held(); q = alloc(h.t); var u := q\nu[0] := 9 + z; h.set(5); io.print_int(u[0] * 10 + h.get())"), "95", "go", "browser", "windows")
	const after = "h = held()\nh.set(5 + z); io.print_int(h.t[0])"
	answersOn(t, ownCell(heldTable, after), "!as they were before a store", "go")
	const taken = "h = held(); q = h.t; var u := q\nu[0] := 9 + z; h.set(5); io.print_int(u[0] * 10 + h.get())"
	answersOn(t, ownCell(heldTable, taken), "!as they were before a store", "go")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantCellFrozenWithItsBlock, ownCell(heldTable, after), "!as they were before a store", "go")
}

// A FUNCTION LEAVES A LOOP by its one exit with what it names of the loop, its cells among them. A loop run by staging makes its places anew each round, and the last ones are the program's.
func TestAFunctionLeavesALoop(t *testing.T) {
	planted.Beside(t)
	const plain = "f = loop i = z { i >= 3 -> fn(x) { x + i }; else -> again(i + 1) }\nio.print_int(f(4))"
	const made = "c = loop i = z { i >= 3 -> counter(i); else -> again(i + 1) }\nc.bump(); var y := 100; y := y + 1\nio.print_int(c.value()); io.print_int(y)"
	const staged = "c = loop i = 0 { i >= 3 -> counter(i); else -> { var q := i; q := q + 1; again(q) } }\nvar y := 100 + z; y := y + 1; c.bump()\nio.print_int(c.value()); io.print_int(y)"
	answersOn(t, ownCell("", plain), "7", "go", "browser", "windows")
	answersOn(t, ownCell(counterOf, made), "4 101", "go", "browser", "windows")
	answersOn(t, ownCell(counterOf, staged), "4 101", "go", "browser", "windows")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantFunctionLeavesAsItIs, ownCell("", plain), "7", "go")
	withFault(t, &eval.PlantLoopCellsForgotten, ownCell(counterOf, staged), "4 101", "go")
}
