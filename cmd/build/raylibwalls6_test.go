package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A BUFFER MADE IN A LOOP'S ARM LEARNS ITS ELEMENTS' SHAPE FROM ITS FIRST STORE, as one made anywhere does (wall 49): the arm goes round in its tail, which another walk of the evaluator reads, and there it was of bare values.
func TestABufferOfALoopsArmLearnsItsShape(t *testing.T) {
	planted.Beside(t)
	const records = "use io\nset P = record { x ∈ 0..100, y ∈ 0..100 }\nZERO = record { x : 0, y : 0 }\nfn at(i ∈ 0..100) (P) { record { x : i, y : 100 - i } }\nexport fn main() () {\n    loop i = 0 {\n        i > 5 -> ()\n" +
		"        else -> { var t := array { ZERO : _ ∈ 0..1 }; t[0] := at(i); io.print_int(t[0].x); again(i + 1) }\n    }\n}\n"
	const pairs = "use io\nuse time\nexport fn main() () {\n    n = if time.unix() < 0 { 1 } else { 4 }\n    loop i = 0 {\n        i > n -> ()\n" +
		"        else -> { var t := array { (0, 0) : _ ∈ 0..1 }; t[0] := (i, 1); { (a, b) = t[0]; io.print_int(a + b) }; if i == 2 { again(i + 2) } else { again(i + 1) } }\n    }\n}\n"
	answersOn(t, records, "0 1 2 3 4 5", "go", "windows", "browser")
	answersOn(t, pairs, "1 2 3 5", "go", "windows", "browser")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantArmsBufferIsBare, records, "0 1 2 3 4 5", "go")
}

// A TABLE BY A RULE THAT CALLS WHAT LOOPS is in its set where what the loop answers is (wall 50), and not where it is not. The program makes it once.
func TestARuleThatLoopsIsInItsSet(t *testing.T) {
	planted.Beside(t)
	of := func(set, rule string) string {
		return "use io\nuse time\nfn best(x ∈ 0..100, t ∈ Array(0..100)) (0..11) where len(t) == 12 {\n    loop i = 0, b = 0 { i >= 12 -> b; else -> if t[i] > x { again(i + 1, i) } else { again(i + 1, b) } }\n}\n" +
			"fn state(l ∈ Array(0..100), t ∈ Array(0..100)) (b ∈ Array(" + set + ")) where len(l) == 10 && len(t) == 12 ensure len(b) == 20 {\n    c = array { best(l[i], t) : i ∈ 0..9 }\n    array { " + rule + " : k ∈ 0..19 }\n}\n" +
			"export fn main() () { n = if time.unix() < 0 { 1 } else { 30 }; io.print_int(state(array { n : _ ∈ 0..9 }, array { if k < 9 { 5 * k } else { 0 } : k ∈ 0..11 })[5]) }\n"
	}
	const chosen = "if k < 10 { c[k] } else { 0 }"
	answersOn(t, of("0..255", chosen), "8", "go", "windows", "browser")
	answersOn(t, of("0..10", chosen), "!its elements are [0, 11]", "go")
	answersOn(t, of("0..11", "if k < 10 { c[k] } else { 12 }"), "!does not establish that its result is in Array(0..11)", "go")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantRulesLoopUndecided, of("0..255", chosen), "8", "go")
}
