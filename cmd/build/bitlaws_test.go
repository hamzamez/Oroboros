package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE LAWS OF `|`, `&` AND `⊕` ARE OWED AND KNOWN (ir/onebit.go): a program gives them to what asks for a commutative monoid, or a group, of numbers of any width, and a set they lead out of is refused. The
// expected numbers are 1|2|4 = 7, 6&3 = 2, and x ⊕ y with y taken out again.
func TestARecordOfBitsKeepsItsLaws(t *testing.T) {
	planted.Beside(t)
	const (
		all = "use io\nuse next/algebra\nfn all(t ∈ Array(S), m ∈ algebra.Commutative(S)) (S) { loop i = 0, a = m.unit { i >= len(t) -> a; else -> again(i + 1, m.op(a, t[i])) } }\nexport fn main() () {\n"
		or  = "io.print_int(all(array { 1, 2, 4 }, record { unit : 0, op : fn(a, b) { a | b } }))"
		and = "io.print_int(all(array { 6, 3 }, record { unit : TOP, op : fn(a, b) { a & b } }))"
		xor = "io.print_int(all(array { 5, 9, 5 }, record { unit : 0, op : fn(a, b) { a ⊕ b } }))"
	)
	in := func(set, top, body string) string {
		return "set S = " + set + "\n" + strings.ReplaceAll(all+body+"\n}\n", "TOP", top)
	}
	answersOn(t, in("0..2^64-1", "2^64-1", or+"\n"+and+"\n"+xor), "7 2 9", "go", "windows")
	answersOn(t, in("0..15", "15", or+"\n"+and+"\n"+xor), "7 2 9", "go", "windows")
	answersOn(t, in("-2^40..2^40-1", "-1", or+"\n"+and+"\n"+xor), "7 2 9", "go", "windows")
	answersOn(t, in("0..9", "", or), "!m.op(2, b) <= 9", "go")
	answersOn(t, "use io\nuse next/algebra\nfn out(x ∈ 0..2^64-1, y ∈ 0..2^64-1, g ∈ algebra.Group(0..2^64-1)) (0..2^64-1) { g.op(g.op(x, y), g.back(y)) }\nexport fn main() () { io.print_int(out(77, 1000, record { unit : 0, op : fn(a, b) { a ⊕ b }, back : fn(a) { a } })) }\n", "77", "go", "windows")
	if !planted.Due(t) {
		return
	}
	core.PlantArgumentEndsDropped = true
	if !refusedFor(t, in("0..2^64-1", "2^64-1", or), "go", "∀ a ∈ Nat") {
		t.Error("PlantArgumentEndsDropped: the law asked of every natural number should be refused, so this test cannot see it")
	}
	core.PlantArgumentEndsDropped = false
}

// A `where` FALSE OF EVERY CASE IS REFUSED (ir/finite.go): a remainder near 2^62 was computed in a sum no machine integer holds, and this one was taken for true.
func TestAFalseLawOfARemainderIsRefused(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nfn at(k ∈ 0..3000) (0..9) where ∀ x ∈ 0..3000 : (x + 2^62) mod (2^62 + 10000) < 10 { k mod 10 }\nexport fn main() () { io.print_int(at(7)) }\n"
	answersOn(t, src, "!`where` is false", "go")
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantFiniteModWraps, src, "!`where` is false", "go")
}

// THE TREE OF next/fenwick TAKES `|`, whose sign was in the name of the function made for it: one thing, 5, is put with nothing yet, so the first eight are 5 by either.
func TestTheTreeTakesOr(t *testing.T) {
	planted.Beside(t)
	prog := func(op string) string {
		return "use io\nuse next/fenwick\nexport fn main() () {\nseen = fenwick.new(0..255, 20, record { unit : 0, op : fn(a, b) { a " + op + " b } })\nseen.add(3, 5)\nio.print_int(seen.upto(8))\n}\n"
	}
	answersOn(t, prog("|"), "5", "go")
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantTableAfterABar, prog("|"), "5", "go")
}
