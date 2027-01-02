package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A HEADER GIVES `where` AND `ensure` ONCE, as a host declaration does: of two the last was kept and the first dropped unsaid, so `f(0)` was accepted of `where n >= 1 where n <= 9`.
func TestAHeaderGivesAClauseOnce(t *testing.T) {
	planted.Beside(t)
	of := func(header, call string) string {
		return "use io\nfn f(n ∈ 0..100) (r ∈ Int) " + header + " { n }\nexport fn main() () { io.print_int(" + call + ") }\n"
	}
	const where, ensure = "!a header gives `where` twice", "!a header gives `ensure` twice"
	two := of("where n >= 1 where n <= 9", "f(0)")
	for _, c := range []struct{ what, src, want string }{
		{"two preconditions", two, where},
		{"that hold at the call", of("where n >= 1 where n <= 9", "f(3)"), where},
		{"on two lines", of("where n >= 1\n where n <= 9", "f(3)"), where},
		{"two promises", of("ensure r >= 1 ensure r <= 200", "f(0)"), ensure},
		{"one between them", of("where n >= 1 ensure r >= 1 where n <= 9", "f(3)"), where},
		{"of a λ", "use io\nexport fn main() () { g = fn(n ∈ 0..100) (Int) where n >= 1 where n <= 9 { n }\n io.print_int(g(3)) }\n", where},
		{"one of each", of("where n >= 1 && n <= 9 ensure r >= 1 && r <= 9", "f(3)"), "3"},
		{"one of each, the promise first", of("ensure r >= 1 where n >= 1", "f(3)"), "3"},
	} {
		t.Run(c.what, func(t *testing.T) { answersOn(t, c.src, c.want, "go") })
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &core.PlantSecondClauseTaken, two, where, "go")
}
