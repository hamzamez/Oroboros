package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// AN INVARIANT IS SAID OF ITS DEFINITION at every value the header takes (ADR 0333): `invariant s <= 20` of a sum that is 45 at n = 10 was refused by nobody where the calls made were of 3.
func TestAFalseInvariantIsRefusedWhereItIsWritten(t *testing.T) {
	planted.Beside(t)
	const sum = "{ loop i = 0, s = 0 invariant s <= 20 { i >= n -> s; else -> again(i + 1, s + i) } }\n"
	const no = "!a loop's invariant does not hold at every iteration: it is not kept by every `again`, s <= 20"
	called := "use io\nfn f(n ∈ 0..10) (Int) " + sum + "export fn main() () { io.print_int(f(3)) }\n"
	small := "use io\nfn f(n ∈ Int) (Int) { loop i = 0 invariant n <= 5 { i >= 3 -> i; else -> again(i + 1) } }\nexport fn main() () { io.print_int(f(3)) }\n"
	for _, c := range []struct{ what, src, want string }{
		{"called where it holds", called, no},
		{"and the values it is false at", called, "!false at: n = 7, s = 21, after the round where i = 6"},
		{"and of an integer of any size a small one", small, "!false at: n = 6"},
		{"called by nothing", "use io\nfn f(n ∈ 0..10) (Int) " + sum + "export fn main() () { io.print_int(3) }\n", no},
		{"beside a claim that holds", "use io\nfn f(n ∈ 0..10) (r ∈ Int) ensure r >= 0 " + sum + "export fn main() () { io.print_int(f(3)) }\n", no},
		{"on entry", "use io\nfn f(n ∈ 0..10, k ∈ 0..10) (Int) { loop i = k, s = 0 invariant i <= n { i >= n -> s; else -> again(i + 1, s + i) } }\nexport fn main() () { io.print_int(f(3, 1)) }\n", "!a loop's invariant does not hold on entry: k <= n"},
		{"of a table", "use io\nfn f(t ∈ Array(0..9)) (Int) { loop i = 0, s = 0 invariant s <= 9 { i >= len(t) -> s; else -> again(i + 1, s + t[i]) } }\nexport fn main() () { io.print_int(f(array { 1, 2 })) }\n", "!it is not kept by every `again`, s <= 9"},
		{"true by the header's `where`", "use io\nfn f(n ∈ 0..10, k ∈ 0..10) (Int) where k <= n { loop i = k, s = 0 invariant i <= n { i >= n -> s; else -> again(i + 1, s + i) } }\nexport fn main() () { io.print_int(f(3, 1)) }\n", "3"},
		{"true of its numbers", "use io\nfn f(n ∈ 0..6) (Int) " + sum + "export fn main() () { io.print_int(f(6)) }\n", "15"},
	} {
		t.Run(c.what, func(t *testing.T) { answersOn(t, c.src, c.want, "go") })
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantFalseInvariantUnasked, called, no, "go")
	withFault(t, &eval.PlantFalseRemembered, called, no, "go") // found false before, by the first of these
	withFault(t, &ir.PlantMomentsMixed, called, "!false at: n = 7, s = 21, after the round where i = 6", "go")
	withFault(t, &ir.PlantFirstFalseSaid, small, "!false at: n = 6", "go")
}

// WHAT IS STAGED ONLY TO BE RUN ASKS NOTHING and reaches nothing. A first compile on Windows of a program that reads its arguments was told that what the library's `ReadFile` is given "was asked of nobody": a loop beside it had been run for its
// invariant, and a second compile, which had the answer, was told nothing.
func TestARunForInvariantsReachesNothing(t *testing.T) {
	const src = "use io\nuse os\nexport fn main() () { io.print_int(len(os.Args())) }\n"
	compile := func() error {
		defer func(was bool, from int) { ir.NoCache, eval.CloseFrom = was, from }(ir.NoCache, eval.CloseFrom)
		ir.NoCache, eval.CloseFrom = true, 0 // each call its body, which reached them
		p := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return gen.Run(gen.Options{Target: "windows", Name: "p", Package: "main", Out: p + ".ll", Targets: "../../targets", Path: "../../lib", Src: p})
	}
	if err := compile(); err != nil {
		t.Error(err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRunReaches = true
	eval.ToldUnderPlants = true
	defer func() { eval.PlantRunReaches, eval.ToldUnderPlants = false, false }()
	if err := compile(); err == nil || !strings.Contains(err.Error(), "asked of nobody") {
		t.Errorf("PlantRunReaches: want a claim asked of nobody, and got %v", err)
	}
}
