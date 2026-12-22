package randclaim

import (
	"fmt"
	"math/rand"
	"strings"
)

// Stored is a program that writes a cell, runs loops that write others or the same one, and claims what the cell holds after: false, or nothing is drawn (ADR 0261's frame: what a loop leaves of a buffer is what its writes' places cannot be).
// A loop goes up or writes from the end, by one or two, from a number or an outer loop's index, some of its writes guarded, and one may be inside another.
func Stored(seed int64) (src, at string) {
	r := rand.New(rand.NewSource(seed))
	pick := func(of ...int) int { return of[r.Intn(len(of))] }
	n := pick(8, 10, 12)
	b := make([]int, n)
	var loop func(outer string, deep int) (string, func(o int))
	loop = func(outer string, deep int) (string, func(o int)) {
		v := []string{"i", "j"}[deep]
		// an end is a number or the outer loop's index
		end := func(of ...int) (string, func(o int) int) {
			if k := r.Intn(len(of) + deep); k < len(of) {
				return fmt.Sprint(of[k]), func(int) int { return of[k] }
			}
			return outer, func(o int) int { return o }
		}
		from, x0 := end(0, 1, 2, 3)
		if from == outer && r.Intn(3) == 0 {
			from, x0 = outer+" + 1", func(o int) int { return o + 1 }
		}
		to, x1 := end(n, n-1, n-2, 5, 6)
		step, c, val := pick(1, 1, 1, 2), pick(0, 0, 1, 2), pick(7, 9)
		place, idx := fmt.Sprintf("%s + %d", v, c), func(x int) int { return x + c }
		if r.Intn(3) == 0 {
			place, idx = fmt.Sprintf("%d - %s", n-1, v), func(x int) int { return n - 1 - x }
		}
		guard, holds := "", func(int) bool { return true }
		switch r.Intn(4) {
		case 0:
			guard, holds = " && "+v+" != 4", func(x int) bool { return x != 4 }
		case 1:
			guard, holds = " && "+v+" > 2", func(x int) bool { return x > 2 }
		}
		inner, in := "", func(int) {}
		if deep == 0 && r.Intn(3) == 0 {
			inner, in = loop(v, 1)
			inner += "; "
		}
		return fmt.Sprintf("loop %s = %s { %s >= %s -> (); else -> { if %s >= 0 && %s < %d%s { b[%s] := %d } else { () }; %sagain(%s + %d) } }",
				v, from, v, to, place, place, n, guard, place, val, inner, v, step), func(o int) {
				for x := x0(o); x < x1(o); x += step {
					if i := idx(x); i >= 0 && i < n && holds(x) {
						b[i] = val
					}
					in(x)
				}
			}
	}
	p, w := r.Intn(n), pick(3, 5)
	b[p] = w
	parts := []string{fmt.Sprintf("b[%d] := %d", p, w)}
	for k := pick(1, 1, 2); k > 0; k-- {
		text, run := loop("", 0)
		parts = append(parts, text)
		run(0)
	}
	q, say := p, w
	if r.Intn(5) == 0 {
		q = r.Intn(n)
	}
	if q != p || r.Intn(5) == 0 {
		say = pick(0, w, 7)
	}
	if b[q] == say {
		return "", ""
	}
	return fmt.Sprintf("use io\nexport fn main() {\n    var b := array { 0 : k ∈ 0..%d }\n    %s\n    assert b[%d] == %d\n    io.print_int(b[%d])\n}\n", n-1, strings.Join(parts, "\n    "), q, say, q),
		fmt.Sprintf("b[%d] = %d", q, b[q])
}
