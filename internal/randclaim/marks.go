package randclaim

import (
	"fmt"
	"math/rand"
	"strings"
)

// Marks is a program over tables of truth values and a claim of them that is false, and an input it is false at: "" where the seed's claim is true of every one.
// a is given, c is a table made whole by a rule or a, by a choice, b made of them by a rule, stored to at places given and by a loop, and the claim read off the three. An input is a's four values and three indices, 1,024 in
// all, and each is run, so what is false is known and not guessed.
func Marks(seed int64) (src, at string) {
	r := rand.New(rand.NewSource(seed))
	type state struct {
		a, b, c [4]bool
		v       map[string]int // i, j, n and k
	}
	type expr struct {
		s string
		f func(*state) bool
	}
	index := func(k bool) (string, func(*state) int) {
		names := []string{"i", "j", "n"}
		if k {
			names = append(names, "k", "k")
		}
		x := names[r.Intn(len(names))]
		switch r.Intn(5) {
		case 0:
			c := r.Intn(4)
			return fmt.Sprint(c), func(*state) int { return c }
		case 1:
			return "3 - " + x, func(s *state) int { return 3 - s.v[x] }
		}
		return x, func(s *state) int { return s.v[x] }
	}
	chosen := false // c is made
	var cond expr   // and the arm it is made by a rule in
	var make_ func(depth int, k, b bool) expr
	make_ = func(depth int, k, b bool) expr {
		switch c := r.Intn(8); {
		case depth > 0 && c < 2:
			x, y := make_(depth-1, k, b), make_(depth-1, k, b)
			return expr{"(" + x.s + " && " + y.s + ")", func(s *state) bool { return x.f(s) && y.f(s) }}
		case depth > 0 && c == 2:
			x, y := make_(depth-1, k, b), make_(depth-1, k, b)
			return expr{"(" + x.s + " || " + y.s + ")", func(s *state) bool { return x.f(s) || y.f(s) }}
		case depth > 0 && c == 3:
			x := make_(depth-1, k, b)
			return expr{"!" + x.s, func(s *state) bool { return !x.f(s) }}
		case c == 4:
			m, f := index(k)
			n, g := index(k)
			if r.Intn(2) == 0 {
				return expr{"(" + m + " < " + n + ")", func(s *state) bool { return f(s) < g(s) }}
			}
			return expr{"(" + m + " == " + n + ")", func(s *state) bool { return f(s) == g(s) }}
		}
		m, f := index(k)
		if b && r.Intn(3) > 0 {
			return expr{"b[" + m + "]", func(s *state) bool { return s.b[f(s)] }}
		}
		if chosen && r.Intn(2) == 0 {
			return expr{"c[" + m + "]", func(s *state) bool { return s.c[f(s)] }}
		}
		return expr{"a[" + m + "]", func(s *state) bool { return s.a[f(s)] }}
	}
	var steps []func(*state)
	var p strings.Builder
	p.WriteString("export fn f(a ∈ Array(Bool), i ∈ 0..3, j ∈ 0..3, n ∈ 0..3) (Int) where len(a) == 4 {\n")
	each := func(e expr) func(*state) { // b[k] := e for each k, in order
		return func(s *state) {
			for k := 0; k < 4; k++ {
				s.v["k"] = k
				s.b[k] = e.f(s)
			}
		}
	}
	if r.Intn(2) == 0 {
		e := make_(1, true, false)
		cond = make_(0, false, false)
		fmt.Fprintf(&p, "    c = if %s { array { %s : k ∈ 0..3 } } else { a }\n", cond.s, e.s)
		steps = append(steps, func(s *state) {
			s.c = s.a
			for k := 0; k < 4 && cond.f(s); k++ {
				s.v["k"] = k
				s.c[k] = e.f(s)
			}
		})
		chosen = true
	}
	rule := make_(2, true, false)
	fmt.Fprintf(&p, "    var b := array { %s : k ∈ 0..3 }\n", rule.s)
	steps = append(steps, each(rule))
	for n := r.Intn(3); n > 0; n-- {
		if r.Intn(4) == 0 {
			e := make_(1, true, true)
			fmt.Fprintf(&p, "    loop k = 0 { k < 4 -> { b[k] := %s; again(k + 1) }; else -> () }\n", e.s)
			steps = append(steps, each(e))
			continue
		}
		m, f := index(false)
		e := make_(1, false, true)
		fmt.Fprintf(&p, "    b[%s] := %s\n", m, e.s)
		steps = append(steps, func(s *state) { x := e.f(s); s.b[f(s)] = x })
	}
	x, y := make_(1, false, true), make_(1, false, true)
	claim := expr{x.s + " ⇒ " + y.s, func(s *state) bool { return !x.f(s) || y.f(s) }}
	if r.Intn(3) == 0 {
		claim = expr{x.s + " == " + y.s, func(s *state) bool { return x.f(s) == y.f(s) }}
	}
	if chosen && r.Intn(2) == 0 { // two of c's where its rule made it: a rule read where it is written is computed away, and is no read
		m, f := index(false)
		n, g := index(false)
		claim = expr{cond.s + " ⇒ c[" + m + "] == c[" + n + "]", func(s *state) bool { return !cond.f(s) || s.c[f(s)] == s.c[g(s)] }}
	}
	fmt.Fprintf(&p, "    assert %s\n    if b[0] { 1 } else { 0 }\n}\n", claim.s)
	for in := 0; in < 1024; in++ {
		s := &state{v: map[string]int{"i": in >> 4 & 3, "j": in >> 6 & 3, "n": in >> 8 & 3}}
		for k := range s.a {
			s.a[k] = in>>k&1 == 1
		}
		for _, do := range steps {
			do(s)
		}
		if !claim.f(s) {
			return p.String(), fmt.Sprintf("a = %v, i = %d, j = %d, n = %d", s.a, s.v["i"], s.v["j"], s.v["n"])
		}
	}
	return "", ""
}
