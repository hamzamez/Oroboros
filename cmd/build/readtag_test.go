package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A TAG READ BACK IS OF ITS SET (ADR 0196): two variants are two sets, whatever their shapes, and a value of one went for the other's once a table, a map or a loop had held it. `case t[1] { 'b(k) -> k }` of a table
// of 'a(5) was 5.
func TestATagReadBackIsOfItsSet(t *testing.T) {
	planted.Beside(t)
	const (
		head  = "use io\nuse os\nset A = 'a(0..100) ∪ 'x\nset B = 'b(0..100) ∪ 'y\n"
		ofB   = "{ 'b(k) -> k; 'y -> 77 }"
		ofA   = "{ 'a(k) -> k; 'x -> 66 }"
		tests = "!this one tests a value of `A#sets` for a constructor of `B#sets`"
		table = "var t := array { 'b(1) : _ ∈ 0..3 }; t[len(os.Args()) % 3] := 'y; "
		holds = "!t holds values of B, but values of A are required here"
	)
	main := func(body string) string { return head + "export fn main() () { " + body + " }\n" }
	stored := main("var t := array { 'a(5) : _ ∈ 0..3 }; t[2] := 'x; io.print_int(case t[1] " + ofB + ")")
	round := main("x = loop i = 0, x = 'a(1) { i >= len(os.Args()) -> x; else -> again(i + 1, 'x) }; io.print_int(case x " + ofB + ")")
	given := head + "fn f(t ∈ Array(A)) (Int) { len(t) }\nexport fn main() () { " + table + "io.print_int(f(t)) }\n"
	for _, c := range []struct{ what, src, want string }{
		{"out of a table", stored, tests},
		{"and of its own set", main("var t := array { 'a(5) : _ ∈ 0..3 }; t[2] := 'x; io.print_int(case t[1] " + ofA + " + case t[2] " + ofA + ")"), "71"},
		{"out of a map", main("var m := map(4); m[1] := 'a(3); io.print_int(case m[1] { 'some('b(k)) -> k; else -> 0 })"), tests},
		{"out of a table given", head + "fn f(t ∈ Array(A), i ∈ Nat) (Int) where i < len(t) { case t[i] " + ofB + " }\nexport fn main() () { io.print_int(f(array { 'a(5), 'x }, len(os.Args()) % 2)) }\n", tests},
		{"out of a record of a table", main("var t := array { record { v : 'a(5), n : 1 } : _ ∈ 0..3 }; t[2].v := 'x; io.print_int(case t[2].v " + ofB + ")"), tests},
		{"round a loop", round, tests},
		{"round a loop, of its own", main("x = loop i = 0, x = 'a(1) { i >= len(os.Args()) -> x; else -> again(i + 1, 'x) }; io.print_int(case x " + ofA + ")"), "66"},
		{"two sets round a loop", main("x = loop i = 0, x = 'a(1) { i >= len(os.Args()) -> x; else -> again(i + 1, 'y) }; io.print_int(case x " + ofB + ")"), "!a loop's variable is a value of A, and a back edge brings a value of B"},
		{"two sets of one number round a loop", main("x = loop i = 0, x = 'a(1) { i >= len(os.Args()) -> x; else -> again(i + 1, 'b(7)) }; io.print_int(case x " + ofA + ")"), "!a loop's variable is a value of A, and a back edge brings a value of B"},
		{"a cell written in a loop", main("var x := 'a(1); loop i = 0 { i < len(os.Args()) -> { x := 'x; again(i + 1) }; else -> () }; io.print_int(case x " + ofB + ")"), tests},
		{"a table of the other given", given, holds},
		{"a table of the other answered", head + "fn f(n ∈ Nat) (Array(A)) { var t := array { 'b(1) : _ ∈ 0..3 }; t[n % 3] := 'y; t }\nexport fn main() () { io.print_int(len(f(len(os.Args())))) }\n", "!a table holds values of B, but values of A are required here"},
		{"in a record", head + "fn f(r ∈ record { v ∈ Array(A) }) (Int) { len(r.v) }\nexport fn main() () { " + table + "io.print_int(f(record { v : t })) }\n", holds},
		{"in an option", head + "fn f(t ∈ Array(Option(A))) (Int) { len(t) }\nexport fn main() () { var t := array { 'some('b(1)) : _ ∈ 0..3 }; t[len(os.Args()) % 3] := 'none; io.print_int(f(t)) }\n", holds},
		{"in a pair", head + "fn f(t ∈ Array((A, Int))) (Int) { len(t) }\nexport fn main() () { var t := array { ('b(1), 2) : _ ∈ 0..3 }; t[len(os.Args()) % 3] := ('y, 3); io.print_int(f(t)) }\n", holds},
		{"in a pair, of its own", head + "fn f(t ∈ Array((A, Int))) (Int) { len(t) }\nexport fn main() () { var t := array { ('a(1), 2) : _ ∈ 0..3 }; t[len(os.Args()) % 3] := ('x, 3); io.print_int(f(t)) }\n", "4"},
		{"where pairs are required", head + "fn f(t ∈ Array((Int, Int))) (Int) { len(t) }\nexport fn main() () { " + table + "io.print_int(f(t)) }\n", "!t holds values of B, but values of Int × Int are required here"},
		{"pairs where it is", head + "fn f(t ∈ Array(A)) (Int) { len(t) }\nexport fn main() () { var t := array { (1, 2) : _ ∈ 0..3 }; t[len(os.Args()) % 3] := (3, 4); io.print_int(f(t)) }\n", "!t holds tuples of 2, but values of A are required here"},
	} {
		t.Run(c.what, func(t *testing.T) { answersOn(t, c.src, c.want, "go") })
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantTagReadOfNoSet, stored, tests, "go")
	withFault(t, &eval.PlantLoopTagOfNoSet, round, tests, "go")
	withFault(t, &eval.PlantRowsVariantUnasked, given, holds, "go")
}
