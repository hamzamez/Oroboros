package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION MAY RECEIVE A SET THAT IT IS GIVEN, `fn newest(M, …) (M) receive M` (hamza, 2027-01-02; ADR 0334): its messages are its process's own still, so a call gives it the set that the caller takes, and `start` any.
func TestAFunctionReceivesTheSetItIsGiven(t *testing.T) {
	planted.Beside(t)
	const newest = "fn newest(M, first ∈ M, n ∈ 1..100) (M) receive M { loop i = 0, x = first { i >= n -> x; else -> receive { m -> again(i + 1, m) } } }\n"
	const child = "fn child(to ∈ Address(Int)) () { send(to, 1); send(to, 2); send(to, 3) }\n"
	const echo = "fn echo(M, to ∈ Address(M), n ∈ 1..100) () receive M { loop i = 0 { i >= n -> (); else -> receive { m -> { send(to, m); again(i + 1) } } } }\n"
	const begin = "export fn main() () receive Int { ignore(start(child(self))); "
	called := "use io\n" + newest + child + begin + "io.print_int(newest(Int, 0, 3)) }\n"
	for _, c := range []struct {
		what, src, want string
		on              []string
	}{
		{"integers", called, "3", []string{"go", "browser", "windows"}},
		{"a variant", "use io\nset Cmd = 'add(Int) ∪ 'stop\n" + newest + "fn child(to ∈ Address(Cmd)) () { send(to, 'add(4)); send(to, 'stop); send(to, 'add(9)) }\n" +
			"export fn main() () receive Cmd { ignore(start(child(self))); case newest(Cmd, 'stop, 3) { 'add(k) -> io.print_int(k); 'stop -> io.print_int(0) } }\n", "9", []string{"go", "windows"}},
		{"a set that `receive` alone names", "use io\nfn drain(M, n ∈ 0..100) () receive M { loop i = 0 { i >= n -> (); else -> receive { m -> again(i + 1) } } }\n" + child + begin +
			"drain(Int, 2); receive { k -> io.print_int(k) } }\n", "3", []string{"go"}},
		{"begun by start", "use io\n" + echo + "export fn main() () receive Int { e = start(echo(Int, self, 2)); send(e, 5); send(e, 6); receive { k -> receive { j -> io.print_int(10 * k + j) } } }\n", "56", []string{"go", "windows"}},
		{"through another", "use io\nfn two(M, a ∈ M) (M) receive M { ignore(newest(M, a, 1)); newest(M, a, 1) }\n" + newest + child + begin + "io.print_int(two(Int, 0)) }\n", "2", []string{"go"}},
		{"by another name of it", "use io\nset Msg = Int\n" + newest + child + "export fn main() () receive Msg { ignore(start(child(self))); io.print_int(newest(Int, 0, 3)) }\n", "3", []string{"go"}},
		{"of another set", "use io\n" + newest + child + begin + "io.print_line(newest(String, \"\", 3)) }\n", "!newest is given String, whose messages it takes, and is called in main, which takes Int", []string{"go"}},
		{"where nothing is received", "use io\n" + newest + "export fn main() () { io.print_int(newest(Int, 0, 3)) }\n", "!newest is given Int, whose messages it takes, and is called in main, which takes none", []string{"go"}},
		{"in a function nobody calls", "use io\n" + newest + "fn kid() () receive String { ignore(newest(Int, 0, 3)) }\nexport fn main() () { io.print_int(3) }\n", "!is called in kid, which takes String", []string{"go"}},
		{"of a range, which its call asks", "use io\n" + newest + child + begin + "io.print_int(newest(0..5, 0, 3)) }\n", "!newest(0..5) takes messages of 0..5, and is called in main, which takes Int", []string{"go"}},
		{"an address of another set", "use io\n" + echo + "export fn main() () receive Int { e = start(echo(String, self, 2)); send(e, 5) }\n", "!is Address(Int), but Address(String) is required here", []string{"go"}},
	} {
		t.Run(c.what, func(t *testing.T) { answersOn(t, c.src, c.want, c.on...) })
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &core.PlantGivenClauseIsItsName, called, "3", "go")
}
