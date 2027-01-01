package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

const oneCase = `use io
set M = 'm(0..100)
set W = 'up
set R = 'got(0..9) relevant
set S = 'ok(0..9) success 'ok
`

// A SET MAY HAVE ONE CASE (ADR 0331): 'm(3) is not 3, and the program says which it means.
func TestASetMayHaveOneCase(t *testing.T) {
	planted.Beside(t)
	main := func(body string) string { return oneCase + "export fn main() () { " + body + " }\n" }
	all := []string{"go", "windows"}
	for _, c := range []struct{ what, src, want string }{
		{"a cell, a map, a table and a record of them", main(`var c := 'm(1); c := 'm(5); var q := map(4); q[1] := 'm(7); var t := array { 'up : _ ∈ 0..3 }; t[1] := 'up
    r = record { a : 'm(6), b : 'up }
    io.print_int(case c { 'm(k) -> k } + case q[1] { 'some('m(k)) -> k; 'none -> 0 } + case r.a { 'm(k) -> k } + (if t[1] == 'up { 100 } else { 0 }))`), "118"},
		{"one that may be missing", oneCase + "fn f(o ∈ Option(M)) (Int) { case o { 'some('m(k)) -> k; 'none -> -1 } }\nexport fn main() () { io.print_int(f('some('m(4))) + f('none)) }\n", "3"},
		{"two of them at once", oneCase + "fn f(x ∈ M, y ∈ M) (Int) { case (x, y) { ('m(a), 'm(b)) -> a * b } }\nexport fn main() () { io.print_int(f('m(6), 'm(7))) }\n", "42"},
		{"what succeeds always", oneCase + "fn f(n ∈ 0..9) (S) { 'ok(n) }\nfn g() (S) { try 'ok(x) = f(3) { 'ok(x) } }\nexport fn main() () { io.print_int(case g() { 'ok(x) -> x }) }\n", "3"},
		{"messages of one case", "use io\nset ToMain = 'sum(Int)\nset ToCounter = 'add(0..100)\n" +
			"fn counter(to ∈ Address(ToMain)) () receive ToCounter { loop i = 0, s = 0 { i >= 3 -> send(to, 'sum(s)); else -> receive { 'add(n) -> again(i + 1, s + n) } } }\n" +
			"export fn main() () receive ToMain { c = start(counter(self)); send(c, 'add(3)); send(c, 'add(4)); send(c, 'add(5)); receive { 'sum(s) -> io.print_int(s) } }\n", "12"},
		{"a message that says nothing else", oneCase + "export fn main() () receive W { send(self, 'up); receive { 'up -> io.print_int(2) } }\n", "2"},
		{"and a number is none", oneCase + "fn f(x ∈ M) (Int) { case x { 'm(k) -> k } }\nexport fn main() () { io.print_int(f(6)) }\n", "!an integer literal is Int, but M is required here"},
		{"nor is it a number", oneCase + "fn f(x ∈ M) (Int) { x + 1 }\nexport fn main() () { io.print_int(f('m(6))) }\n", "!the argument is a value of M, a variant, but Int is required here"},
		{"a number sent where one is taken", "use io\nset M = 'm(0..100)\nexport fn main() () receive M { send(self, 3); receive { 'm(k) -> io.print_int(k) } }\n", "!M"},
		{"outside its numbers", oneCase + "fn f(x ∈ M) (Int) { case x { 'm(k) -> k } }\nexport fn main() () { io.print_int(f('m(101))) }\n", "!declared in 0..100, and a call passes 101"},
		{"a case that leaves some of it", oneCase + "fn f(x ∈ M) (Int) { case x { 'm(3) -> 1 } }\nexport fn main() () { io.print_int(f('m(6))) }\n", "!a case has no arm for its value"},
		{"one that must be used", oneCase + "fn f(n ∈ 0..9) (R) { 'got(n) }\nexport fn main() () { f(3); io.print_int(1) }\n", "!a relevant type"},
		{"one set's taken for another's", "use io\nset A = 'a(0..100)\nset B = 'b(0..100)\nexport fn main() () { x = 'a(3); io.print_int(case x { 'b(k) -> k }) }\n", "!this one tests a value of `A#sets` for a constructor of `B#sets`"},
		{"and inside a pair", "use io\nset A = 'a(0..100)\nset B = 'b(0..100)\nexport fn main() () { io.print_int(case ('a(3), 2) { ('b(k), j) -> k + j }) }\n", "!this one tests a value of `A#sets` for a constructor of `B#sets`"},
	} {
		t.Run(c.what, func(t *testing.T) { answersOn(t, c.src, c.want, all...) })
	}
	// the name is the program's: nothing of it is left in what is computed
	if got, err := genGo(t, "set M = 'm(0..100)\nfn g(x ∈ M) (1..101) { case x { 'm(k) -> k + 1 } }\nexport fn f(n ∈ 0..50) (1..101) { g('m(n)) }\n"); err != nil || !strings.Contains(got, "return (v0 + 1)") {
		t.Errorf("the name costs something: %v\n%s", err, got)
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &core.PlantOneCaseUnasked, "use io\nset A = 'a(0..100)\nset B = 'b(0..100)\nexport fn main() () { x = 'a(3); io.print_int(case x { 'b(k) -> k }) }\n",
		"!this one tests a value of `A#sets` for a constructor of `B#sets`", "go")
}

// A TAG IN A PATTERN IS NO VARIABLE, and one of the program's of that spelling does not take its place, however deep the tag is. It was so of the outermost alone: `m = 5; case o { 'some('m(k)) -> … }`
// was refused as a pattern that is #0.0.
func TestATagInAPatternIsNoVariable(t *testing.T) {
	planted.Beside(t)
	const head = "use io\nset M = 'm(0..100) ∪ 'z\n"
	const bound = head + "fn f(o ∈ Option(M)) (Int) { m = 5; case o { 'some('m(k)) -> k + m; else -> 0 } }\nexport fn main() () { io.print_int(f('some('m(7)))) }\n"
	for _, c := range []struct{ what, src, want string }{
		{"a binding", bound, "12"},
		{"a parameter", head + "fn f(o ∈ Option(M), z ∈ 0..9) (Int) { case o { 'some('z) -> z; else -> 90 } }\nexport fn main() () { io.print_int(f('some('z), 5) + f('some('m(1)), 5)) }\n", "95"},
		{"a cell", head + "export fn main() () { var z := 5; z := 6; o = if z > 5 { 'some('z) } else { 'none }; io.print_int(case o { 'some('z) -> z; else -> 90 }) }\n", "6"},
		{"in a pair", head + "fn f(x ∈ M, m ∈ 0..9) (Int) { case (x, m) { ('m(k), 3) -> k; ('m(_), j) -> j; else -> 90 } }\nexport fn main() () { io.print_int(f('m(7), 3) + f('m(7), 4) + f('z, 4)) }\n", "101"},
	} {
		t.Run(c.what, func(t *testing.T) { answersOn(t, c.src, c.want, "go") })
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &core.PlantNestedTagIsAName, bound, "12", "go")
}
