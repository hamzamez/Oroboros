package randclaim

import (
	"fmt"
	"math/rand"
	"strings"
)

// Chosen is a program that makes a variant in the arms of choices, takes it apart, and claims of what it answers something false, with an input it is false at: "" where the seed's claim is true of every one. The
// payloads are tables of several lengths, a number, or both, so each made by one arm leaves the others' slots empty (unchosen-2026-12-24). An input is n and m of 0..3 each, sixteen in all, and each is run.
func Chosen(seed int64) (src, at string) {
	r := rand.New(rand.NewSource(seed))
	type state struct{ n, m, k int }
	type shape struct {
		tag int // 0 'dot, 1 'num(Int), 2 'tab(Array(0..99)), 3 'both(Array(0..99), Int)
		t   []int
		x   int
	}
	type num struct {
		s string
		f func(state) int
	}
	type value struct {
		s string
		f func(state) shape
	}
	number := func() num {
		c := r.Intn(4)
		switch r.Intn(4) {
		case 0:
			return num{fmt.Sprint(c), func(state) int { return c }}
		case 1:
			return num{fmt.Sprintf("n + %d", c), func(s state) int { return s.n + c }}
		case 2:
			return num{"m", func(s state) int { return s.m }}
		}
		return num{"n", func(s state) int { return s.n }}
	}
	cond := func() (string, func(state) bool) {
		x, y := []string{"n", "m"}[r.Intn(2)], r.Intn(4)
		of := func(s state) int {
			if x == "n" {
				return s.n
			}
			return s.m
		}
		switch r.Intn(3) {
		case 0:
			return fmt.Sprintf("%s == %d", x, y), func(s state) bool { return of(s) == y }
		case 1:
			return fmt.Sprintf("%s < %d", x, y), func(s state) bool { return of(s) < y }
		}
		return "n > m", func(s state) bool { return s.n > s.m }
	}
	var made func(depth int, before *value) value
	made = func(depth int, before *value) value {
		if depth > 0 && r.Intn(4) > 0 {
			c, f := cond()
			a, b := made(depth-1, before), made(depth-1, before)
			return value{"if " + c + " { " + a.s + " } else { " + b.s + " }", func(s state) shape {
				if f(s) {
					return a.f(s)
				}
				return b.f(s)
			}}
		}
		if before != nil && r.Intn(3) == 0 {
			return *before
		}
		tag := r.Intn(4)
		var es []num
		var ss []string
		for i := r.Intn(3) + 1; tag >= 2 && i > 0; i-- {
			es = append(es, number())
			ss = append(ss, es[len(es)-1].s)
		}
		x := number()
		text := []string{"'dot", "'num(" + x.s + ")", "'tab(array { " + strings.Join(ss, ", ") + " })", "'both(array { " + strings.Join(ss, ", ") + " }, " + x.s + ")"}[tag]
		return value{text, func(s state) shape {
			out := shape{tag: tag, x: x.f(s)}
			for _, e := range es {
				out.t = append(out.t, e.f(s))
			}
			return out
		}}
	}
	// what an arm answers of its table and its number
	read := func(tag int) (string, func(state, shape) int) {
		c := r.Intn(4)
		if tag >= 2 {
			switch r.Intn(3) {
			case 0:
				return "len(t)", func(_ state, v shape) int { return len(v.t) }
			case 1:
				return "t[0]", func(_ state, v shape) int { return v.t[0] }
			case 2:
				return fmt.Sprintf("if %d < len(t) { t[%d] } else { m }", c, c), func(s state, v shape) int {
					if c < len(v.t) {
						return v.t[c]
					}
					return s.m
				}
			}
		}
		if tag%2 == 1 && r.Intn(3) > 0 {
			return "x", func(_ state, v shape) int { return v.x }
		}
		x := number()
		return x.s, func(s state, _ shape) int { return x.f(s) }
	}
	first := made(2, nil)
	lets, last := "    s = "+first.s+"\n", first
	if r.Intn(3) == 0 {
		v := made(1, &value{"s", first.f})
		lets, last = lets+"    u = "+v.s+"\n", v
	} else {
		lets += "    u = s\n"
	}
	var arms []string
	var answers []func(state, shape) int
	for tag, p := range []string{"'dot", "'num(x)", "'tab(t)", "'both(t, x)"} {
		text, f := read(tag)
		arms, answers = append(arms, p+" -> "+text), append(answers, f)
	}
	rel, c := []string{"==", "!=", "<=", ">=", ">"}[r.Intn(5)], number()
	guard, g := "", func(state) bool { return false }
	if r.Intn(2) == 0 {
		s, f := cond()
		guard, g = s+" || ", f
	}
	holds := func(s state) bool {
		v := last.f(s)
		a, b := answers[v.tag](s, v), c.f(s)
		return g(s) || map[string]bool{"==": a == b, "!=": a != b, "<=": a <= b, ">=": a >= b, ">": a > b}[rel]
	}
	for n := 0; n < 4; n++ {
		for m := 0; m < 4; m++ {
			if !holds(state{n: n, m: m}) {
				return "set S = 'dot ∪ 'num(Int) ∪ 'tab(Array(0..99)) ∪ 'both(Array(0..99), Int)\nexport fn f(n ∈ 0..3, m ∈ 0..3) (Int) {\n" + lets +
					"    r = case u { " + strings.Join(arms, "; ") + " }\n    assert " + guard + "r " + rel + " " + c.s + "\n    r\n}\n", fmt.Sprintf("n = %d, m = %d", n, m)
			}
		}
	}
	return "", ""
}
