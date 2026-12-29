package build

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A SET WITH A CONDITION IS GIVEN TO A CALL (ADR 0319): a range whose end the run knows, a set by separation, of integers, of texts and of records. What the call is given is held to the condition, and what it answers has it.
func TestASetWithAConditionIsGivenToACall(t *testing.T) {
	planted.Beside(t)
	const (
		first = "fn first(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 { t[0] }\n"
		main  = "export fn main() () {\n    n = if time.unix() < 0 { 3 } else { 5 }\n"
		head  = "use io\nuse time\n"

		ranges = head + first + "fn twice(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 { first(S, t) }\n" + main +
			`    names = array { "a", "b", "c", "d", "e", "f" }
    i = twice(0..n, alloc(array { n - k : k ∈ 0..n }))
    j = first(n..9, alloc(array { n + k : k ∈ 0..2 }))
    assert i <= n && j >= n
    io.print_line(names[i])
    io.print_int(j)
}
`
		lower = head + first + main + "    io.print_int(first(n..9, alloc(array { 4 - k : k ∈ 0..3 })))\n}\n"
		upper = head + first + main + "    io.print_int(first(0..n - 1, alloc(array { n - k : k ∈ 0..3 })))\n}\n"

		said  = "use io\n" + first + "set Said = set { s ∈ String : s != \"\" }\nexport fn main() () {\n    s = first(Said, alloc(array { \"a\", \"b\" }))\n    assert s != \"\"\n    io.print_line(s)\n}\n"
		blank = "use io\n" + first + "set Said = set { s ∈ String : s != \"\" }\nexport fn main() () { io.print_line(first(Said, alloc(array { \"a\", \"\" }))) }\n"

		rows = head + first + "set P = record { x ∈ Int, y ∈ Int }\nset Up = set { p ∈ P : p.x <= p.y }\n" + main +
			"    s = first(Up, alloc(array { record { x : k, y : n } : k ∈ 0..n }))\n    assert s.x <= s.y\n    io.print_int(s.y)\n}\n"
		down = head + first + "set P = record { x ∈ Int, y ∈ Int }\nset Up = set { p ∈ P : p.x <= p.y }\n" + main +
			"    io.print_int(first(Up, alloc(array { record { x : n, y : k } : k ∈ 0..n })).y)\n}\n"

		// the body is held to the set for every condition: at the plain set it is right
		past = head + "fn next(S, t ∈ Array(S)) (r ∈ S) where len(t) > 0 { t[0] + 1 }\n" + main + "    io.print_int(next(0..n, alloc(array { n - k : k ∈ 0..n })))\n}\n"

		// a function of the logic that asks of its set, of the set it is given and not of a wider
		capped = head + "fn top(S, m ∈ Int) (Bool) { ∀ x ∈ S : x <= m }\nfn capped(S, m ∈ Int, y ∈ S) (r ∈ Int) where top(S, m) ensure r <= m { y }\n" + main + "    io.print_int(capped(0..n, n, 2))\n}\n"
		beyond = head + "fn has(S, y ∈ S, m ∈ Nat) (Int) { if m == 0 { if ∃ x ∈ S : x == 7 { 1 } else { 0 } } else { has(S, y, m - 1) } }\nfn over(S, y ∈ S) (r ∈ Int) where has(S, y, 0) == 1 { 7 }\n" + main + "    io.print_int(over(0..n, 1))\n}\n"

		// the sort says each element of its answer is one of the table's, so its answer is in the set
		sorted = "use sort\n" + head + main + `    jobs = alloc(array { (k * 7) % 5 : k ∈ 0..n })
    p = sort.by(0..len(jobs) - 1, alloc(array { n - k : k ∈ 0..n }), fn(i, j) { jobs[i] - jobs[j] })
    io.print_int(jobs[p[0]])
    io.print_int(p[1])
}
`
		// a name for a set with no end is a set as another is
		count = "use io\n" + first + "set Count = Nat\nset Even = set { x ∈ Nat : x % 2 == 0 }\nexport fn main() () {\n    a = first(Count, array { 7 })\n    b = first(Even, array { 8 })\n    io.print_int(a + b)\n}\n"
	)
	// a condition that is given is said of every element, and so of the first
	const law = head + "fn all(is ∈ fn(x ∈ Int) (Bool) pure, t ∈ Array(Int)) (r ∈ Int) where len(t) > 0 && (∀ k ∈ 0..len(t) - 1 : is(t[k])) ensure is(r) { t[0] }\n" +
		main + "    io.print_int(all(fn(x) { x <= n }, alloc(array { n - k : k ∈ 0..n })))\n}\n"
	answersOn(t, law, "5", "go")
	answersOn(t, ranges, "f 5", "go", "windows", "browser")
	answersOn(t, sorted, "0 0", "go", "windows")
	for _, c := range [][2]string{{said, "a"}, {rows, "5"}, {capped, "2"}, {count, "15"},
		{lower, "!first requires t ∈ Array(S)"}, {upper, "!first's `where` is false at a call: first requires t ∈ Array(S)"},
		{blank, "!first requires t ∈ Array(S), which does not hold"}, {down, "!first requires t ∈ Array(S)"},
		{past, "!next, line 3: the body does not establish its `ensure`, result ∈ S"}, {beyond, "!has is given a set with a condition, which is not built for it"}} {
		answersOn(t, c[0], c[1], "go")
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &core.PlantConditionedSetRefused, ranges, "f 5", "go")
	withFault(t, &core.PlantOpenSetNoValue, count, "15", "go")
	withFault(t, &eval.PlantLowerEndLost, lower, "!first requires", "go")
	withFault(t, &eval.PlantAskedOfNoSet, beyond, "!has is given a set with a condition, which is not built for it", "go")
	withFault(t, &eval.PlantConsequenceUnasked, past, "!next", "go")
	withFault(t, &ir.PlantPredicateByItsText, law, "5", "go")
	withFault(t, &ir.PlantPredicateOfNothing, capped, "2", "go")
}

// WHAT A DEFINITION THAT TAKES A FUNCTION SAYS IS SAID OF EVERY FUNCTION, whether it answers a number or a truth value, and is of integers, of texts or of the set the definition is given. Each of these is true at its one call
// and false of the next.
func TestAGivenFunctionIsAnyFunction(t *testing.T) {
	planted.Beside(t)
	srcs := []string{
		"use io\nfn meets(is ∈ fn(x ∈ Int) (Bool) pure) (r ∈ Int) ensure is(r) { 2 }\nexport fn main() () { io.print_int(meets(fn(x) { x < 4 })) }\n",
		"use io\nfn meets(m ∈ fn(s ∈ String) (Int) pure) (r ∈ Int) ensure r == m(\"a\") { 3 }\nexport fn main() () { io.print_int(meets(fn(s) { if s == \"\" { 0 } else { 3 } })) }\n",
		"use io\nfn meets(S, m ∈ fn(x ∈ S) (Int) pure, x ∈ S) (r ∈ Int) ensure r == m(x) { 3 }\nexport fn main() () { io.print_int(meets(0..9, fn(x) { x + 1 }, 2)) }\n",
	}
	for _, src := range srcs {
		answersOn(t, src, "!the body does not establish its `ensure`", "go")
	}
	if !planted.Due(t) {
		return
	}
	for i, p := range []*bool{&eval.PlantPredicateNoSymbol, &eval.PlantTextNoArgument, &eval.PlantGivenSetUnread} {
		withFault(t, p, srcs[i], "!the body does not establish its `ensure`", "go")
	}
}
