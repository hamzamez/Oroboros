package build

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CHOICE IS TESTED BY ITS WHOLE CONDITION (L4, choiceEq). `case` of a variant that `if c { 'none } else { 'some(v) }` chose branches on c, or on ¬c, and ¬c was read off what c says where it is false: of `x > 50 || y > 50` that was x <= 50 alone
// where y was made in its arm, since a fact over y names nothing outside. So `case` took the arm of 'some for a 'none, and read the 0 its slot holds. What a condition says is implied by it; only a comparison is what it says.
//
// Random conditions of &&, || and !, over comparisons whose sides are each made where they are read, each choosing a variant one way or the other; what each answers is computed here.
func TestAChoiceIsTestedByItsWholeCondition(t *testing.T) {
	r := rand.New(rand.NewSource(planted.Seed(t)))
	var src strings.Builder
	src.WriteString("use io\nuse int\nuse time\n")
	var cond func(depth int) (string, func(n int) bool)
	cond = func(depth int) (string, func(n int) bool) {
		if depth == 0 {
			k, c, m := 1+r.Intn(30), r.Intn(100), 5+r.Intn(40)
			return fmt.Sprintf("(n * %d + %d) %% %d > %d", k, c, m, m/2), func(n int) bool { return (n*k+c)%m > m/2 }
		}
		a, x := cond(depth - 1)
		switch r.Intn(5) {
		case 0:
			return "!(" + a + ")", func(n int) bool { return !x(n) }
		case 1, 2:
			b, y := cond(r.Intn(depth))
			return "(" + a + ") || (" + b + ")", func(n int) bool { return x(n) || y(n) }
		}
		b, y := cond(r.Intn(depth))
		return "(" + a + ") && (" + b + ")", func(n int) bool { return x(n) && y(n) }
	}
	var calls, want []string
	for k := range 12 {
		c, is := cond(1 + k%3)
		if k == 0 { // the one it was found by
			c, is = "n % 100 > 50 || (n + 40) % 100 > 50", func(n int) bool { return n%100 > 50 || (n+40)%100 > 50 }
		}
		none := k%2 == 0
		arms := "{ 'none } else { 'some(5 + n % 6) }"
		if !none {
			arms = "{ 'some(5 + n % 6) } else { 'none }"
		}
		fmt.Fprintf(&src, "fn at%d(n ∈ 0..99) (Option(5..10)) { if %s %s }\n", k, c, arms)
		for _, n := range []int{20, 60, r.Intn(100), r.Intn(100)} {
			calls = append(calls, fmt.Sprintf("    io.print_line(int.decimal(case at%d(z + %d) { 'some(v) -> v; 'none -> 99 }))\n", k, n))
			if is(n) == none {
				want = append(want, "99")
			} else {
				want = append(want, fmt.Sprint(5+n%6))
			}
		}
	}
	src.WriteString("export fn main() () {\n    z = time.unix() % 1\n" + strings.Join(calls, "") + "}\n")
	answersOn(t, src.String(), strings.Join(want, " "), "go", "windows")
	defer func(was int) { eval.CloseFrom = was }(eval.CloseFrom)
	eval.CloseFrom = 0 // each definition where it is called, as in a small program: a body compiled apart answers a tag, and none reads what it was chosen by
	answersOn(t, src.String(), strings.Join(want, " "), "go", "windows")
	if !planted.Due(t) {
		return
	}
	eval.PlantFactTakenForItsCondition = true
	defer func() { eval.PlantFactTakenForItsCondition = false }()
	notWithout(t, src.String(), strings.Join(want, " "), "go")
}
