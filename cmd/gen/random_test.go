package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"oroboros/core"
)

// RANDOM PROGRAMS WITH AN ORACLE (loopcarry-2026-12-01 §4). A generator writes each construct as a pair, its text in J and its
// meaning, a Go function of the state, by one walk, so the meaning shares nothing with the compiler. Each program is compiled for
// Node, run on 0..9, and what it prints and answers is compared with what its meaning does. A comparison with an older compiler says
// nothing of a program the older one refuses, and a wrong answer stood behind such refusals.
type rstate struct {
	n    int
	a, b int
	t    [10]int
	r    [2]int
	q    [10][2]int
	o    ropt
	out  []string
}

type ropt struct {
	some bool
	v    int
}

// rval is a term: its text, and its value in a state.
type rval[T any] struct {
	text string
	val  func(s *rstate) T
}

type rstmt struct {
	text []string
	run  func(s *rstate)
}

// rgen's names in scope, each a term.
type rgen struct {
	r     *rand.Rand
	n     int
	loops []rval[int]
	nums  []rval[int]
	recs  []rval[[2]int]
	opts  []rval[ropt]
}

func lit(k int) rval[int] { return rval[int]{strconv.Itoa(k), func(*rstate) int { return k }} }

func pick[T any](g *rgen, xs ...T) T { return xs[g.r.Intn(len(xs))] }

func of[T any](text string, val func(s *rstate) T) rval[T] { return rval[T]{text, val} }

// among is one of some terms and of those in scope.
func among[T any](g *rgen, scope []rval[T], own ...rval[T]) rval[T] {
	return pick(g, append(append([]rval[T]{}, own...), scope...)...)
}

var (
	rcellA = of("a", func(s *rstate) int { return s.a })
	rcellB = of("b", func(s *rstate) int { return s.b })
	rparam = of("n", func(s *rstate) int { return s.n })
	rcellR = of("r", func(s *rstate) [2]int { return s.r })
	rcellO = of("o", func(s *rstate) ropt { return s.o })
)

// e is a natural, small.
func (g *rgen) e(d int) rval[int] {
	k := 6
	if d < 2 {
		k = 12
	}
	switch g.r.Intn(k) {
	case 11: // a value that prints, wherever one may stand
		x, y := g.m(d+1), g.e(d+1)
		return of("{ ignore(io.print_int("+x.text+")); "+y.text+" }", func(s *rstate) int {
			s.out = append(s.out, strconv.Itoa(x.val(s)))
			return y.val(s)
		})
	case 0:
		return lit(g.r.Intn(12))
	case 1:
		return rparam
	case 2:
		return among(g, g.nums, rcellA, rcellB)
	case 3:
		return g.proj()
	case 4:
		i := g.ix()
		return of("t["+i.text+"]", func(s *rstate) int { return s.t[i.val(s)] })
	case 5:
		return among(g, g.loops, rparam)
	case 6:
		x, y := g.e(d+1), g.e(d+1)
		return of("("+x.text+" + "+y.text+")", func(s *rstate) int { return x.val(s) + y.val(s) })
	case 7:
		x, c := g.e(d+1), 1+g.r.Intn(3)
		return of(fmt.Sprintf("(%s * %d)", x.text, c), func(s *rstate) int { return x.val(s) * c })
	case 8:
		q, x, y := g.c(), g.e(d+1), g.e(d+1)
		return of("(if "+q.text+" { "+x.text+" } else { "+y.text+" })", func(s *rstate) int {
			if q.val(s) {
				return x.val(s)
			}
			return y.val(s)
		})
	case 9:
		x, y := g.m(d+1), g.m(d+1)
		return of("g("+x.text+", "+y.text+")", func(s *rstate) int {
			u, v := x.val(s), y.val(s)
			w := (u*3 + v) % 97
			return w*w + u
		})
	}
	o, x := among(g, g.opts, rcellO), g.e(d+1)
	return of("(case "+o.text+" { 'some(v) -> v; 'none -> "+x.text+" })", func(s *rstate) int {
		if z := o.val(s); z.some {
			return z.v
		}
		return x.val(s)
	})
}

func (g *rgen) m(d int) rval[int] {
	x := g.e(d)
	return of("("+x.text+") mod 97", func(s *rstate) int { return x.val(s) % 97 })
}

func (g *rgen) proj() rval[int] {
	x, k := among(g, g.recs, rcellR, rcellR), g.r.Intn(2)
	return of(x.text+"."+"xy"[k:k+1], func(s *rstate) int { return x.val(s)[k] })
}

func (g *rgen) ix() rval[int] { return among(g, g.loops, lit(g.r.Intn(10)), rparam) }

// c is a condition, of one comparison or of two.
func (g *rgen) c() rval[bool] {
	x := g.cmp()
	switch g.r.Intn(8) {
	case 0:
		y := g.cmp()
		return of("("+x.text+" && "+y.text+")", func(s *rstate) bool { return x.val(s) && y.val(s) })
	case 1:
		y := g.cmp()
		return of("("+x.text+" || "+y.text+")", func(s *rstate) bool { return x.val(s) || y.val(s) })
	case 2:
		return of("!("+x.text+")", func(s *rstate) bool { return !x.val(s) })
	}
	return x
}

func (g *rgen) cmp() rval[bool] {
	x := among(g, append(append([]rval[int]{}, g.loops...), g.nums...), rparam, rcellA, rcellB,
		of("r.x", func(s *rstate) int { return s.r[0] }), of("r.y", func(s *rstate) int { return s.r[1] }))
	y := pick(g, rcellA, rcellB, lit(g.r.Intn(10)), lit(g.r.Intn(60)))
	op := pick(g, "<", ">", "==", "<=")
	return of(x.text+" "+op+" "+y.text, func(s *rstate) bool {
		switch u, v := x.val(s), y.val(s); op {
		case "<":
			return u < v
		case ">":
			return u > v
		case "==":
			return u == v
		default:
			return u <= v
		}
	})
}

func (g *rgen) rec(d int) rval[[2]int] {
	pair := func() rval[[2]int] {
		x, y := g.m(d), g.m(d)
		switch g.r.Intn(4) {
		case 0:
			y = g.proj()
		case 1:
			x = g.proj()
		}
		return of("record { x : "+x.text+", y : "+y.text+" }", func(s *rstate) [2]int { return [2]int{x.val(s), y.val(s)} })
	}
	if g.r.Intn(10) >= 3 {
		return pair()
	}
	q, u, v := g.c(), pair(), pair()
	return of("if "+q.text+" { "+u.text+" } else { "+v.text+" }", func(s *rstate) [2]int {
		if q.val(s) {
			return u.val(s)
		}
		return v.val(s)
	})
}

func indent(ls []string) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = "    " + l
	}
	return out
}

// shadow is the names in scope without the one a binding of this name hides.
func shadow[T any](scope []rval[T], name string) []rval[T] {
	var out []rval[T]
	for _, x := range scope {
		if x.text != name {
			out = append(out, x)
		}
	}
	return out
}

// bind is `name = x` for the rest of the block, its name often one in scope, which it hides.
func (g *rgen) bind() rstmt {
	hide := func(name string) {
		g.nums, g.recs, g.opts = shadow(g.nums, name), shadow(g.recs, name), shadow(g.opts, name)
	}
	switch g.r.Intn(3) {
	case 0:
		x, name, at := g.m(0), pick(g, "un", "pn"), new(int)
		hide(name)
		g.nums = append(g.nums, of(name, func(*rstate) int { return *at }))
		return rstmt{[]string{name + " = " + x.text}, func(s *rstate) { *at = x.val(s) }}
	case 1:
		x, name, at := g.rec(1), pick(g, "p", "q"), new([2]int)
		hide(name)
		g.recs = append(g.recs, of(name, func(*rstate) [2]int { return *at }))
		return rstmt{[]string{name + " = " + x.text}, func(s *rstate) { *at = x.val(s) }}
	}
	q, x, at := g.c(), g.m(0), new(ropt)
	hide("h")
	g.opts = append(g.opts, of("h", func(*rstate) ropt { return *at }))
	return rstmt{[]string{"h = if " + q.text + " { 'some(" + x.text + ") } else { 'none }"}, func(s *rstate) {
		v := ropt{}
		if q.val(s) {
			v = ropt{true, x.val(s)}
		}
		*at = v
	}}
}

func (g *rgen) st(d int) rstmt {
	k := 9
	if d < 3 {
		k = 21
	}
	set := func(text string, run func(s *rstate)) rstmt { return rstmt{[]string{text}, run} }
	switch c := g.r.Intn(k); c {
	case 0:
		x := g.m(0)
		return set("a := "+x.text, func(s *rstate) { s.a = x.val(s) })
	case 1:
		x := g.m(0)
		return set("b := "+x.text, func(s *rstate) { s.b = x.val(s) })
	case 2:
		i, x := g.ix(), g.m(0)
		return set("t["+i.text+"] := "+x.text, func(s *rstate) { s.t[i.val(s)] = x.val(s) })
	case 3:
		f, x := g.r.Intn(2), g.m(0)
		return set("r."+"xy"[f:f+1]+" := "+x.text, func(s *rstate) { s.r[f] = x.val(s) })
	case 4, 5:
		x := g.rec(0)
		return set("r := "+x.text, func(s *rstate) { s.r = x.val(s) })
	case 6:
		x := g.m(0)
		return set("ignore(io.print_int("+x.text+"))", func(s *rstate) { s.out = append(s.out, strconv.Itoa(x.val(s))) })
	case 7:
		if g.r.Intn(10) < 4 {
			return set("o := 'none", func(s *rstate) { s.o = ropt{} })
		}
		x := g.m(0)
		return set("o := 'some("+x.text+")", func(s *rstate) { s.o = ropt{true, x.val(s)} })
	case 8:
		return g.bind()
	case 9, 10:
		q, A := g.c(), g.bl(d+1)
		B := rstmt{[]string{"    ()"}, func(*rstate) {}}
		if g.r.Intn(10) < 6 {
			B = g.bl(d + 1)
		}
		text := append([]string{"if " + q.text + " {"}, A.text...)
		return rstmt{append(append(append(text, "} else {"), B.text...), "}"), func(s *rstate) {
			if q.val(s) {
				A.run(s)
			} else {
				B.run(s)
			}
		}}
	case 11, 12:
		return g.cases(d)
	case 16, 17:
		return g.places()
	case 18, 19:
		return g.pattern(d)
	case 20:
		return g.lambda(d)
	}
	return g.loop(d)
}

// places is a write of a component whose value writes the place too, one of several places at once, or one of an element of a buffer
// of records (spec/local.md §2.1).
func (g *rgen) places() rstmt {
	set := func(text string, run func(s *rstate)) rstmt { return rstmt{[]string{text}, run} }
	f := g.r.Intn(2)
	l, m := "xy"[f:f+1], "yx"[f:f+1]
	switch g.r.Intn(8) {
	case 0:
		x, y := g.m(0), g.m(0)
		return set("r.x, r.y := "+x.text+", "+y.text, func(s *rstate) { s.r = [2]int{x.val(s), y.val(s)} })
	case 1:
		x, y := g.m(0), g.m(0)
		return set("r."+l+" := { r."+m+" := "+x.text+"; "+y.text+" }", func(s *rstate) {
			s.r[1-f] = x.val(s)
			s.r[f] = y.val(s)
		})
	case 2:
		x := g.m(0)
		return set("r."+l+" := h2(r, "+x.text+")", func(s *rstate) {
			s.r[1] = (s.r[0] + x.val(s)) % 97
			s.r[f] = s.r[1] * 2 % 97
		})
	case 3:
		x, y := g.m(0), g.m(0)
		return set("a, t[a mod 10] := "+x.text+", "+y.text, func(s *rstate) {
			i, u, v := s.a%10, x.val(s), y.val(s)
			s.a, s.t[i] = u, v
		})
	case 4:
		i, x := g.ix(), g.m(0)
		return set("qs["+i.text+"]."+l+" := "+x.text, func(s *rstate) { s.q[i.val(s)][f] = x.val(s) })
	case 5:
		i := g.ix()
		return set("qs["+i.text+"], qs[b mod 10] := qs[b mod 10], qs["+i.text+"]", func(s *rstate) {
			k, j := i.val(s), s.b%10
			s.q[k], s.q[j] = s.q[j], s.q[k]
		})
	case 6:
		i, x := g.ix(), g.m(0)
		return set("qs["+i.text+"] := record { x : qs["+i.text+"].y, y : "+x.text+" }", func(s *rstate) {
			k := i.val(s)
			s.q[k] = [2]int{s.q[k][1], x.val(s)}
		})
	}
	i := g.ix()
	return set("r."+l+" := qs["+i.text+"]."+m, func(s *rstate) { s.r[f] = s.q[i.val(s)][1-f] })
}

func (g *rgen) cases(d int) rstmt {
	o, at := among(g, g.opts, rcellO), new(int)
	g.n++
	v := fmt.Sprintf("v%d", g.n)
	g.nums = append(g.nums, of(v, func(*rstate) int { return *at }))
	A := g.bl(d + 1)
	g.nums = g.nums[:len(g.nums)-1]
	B := g.bl(d + 1)
	text := append([]string{"case " + o.text + " {", "    'some(" + v + ") -> {"}, indent(A.text)...)
	text = append(text, "        b := (b + "+v+") mod 97", "    }", "    'none -> {")
	return rstmt{append(append(text, indent(B.text)...), "    }", "}"), func(s *rstate) {
		z := o.val(s)
		if !z.some {
			B.run(s)
			return
		}
		*at = z.v
		A.run(s)
		s.b = (s.b + z.v) % 97
	}}
}

// pattern binds one name or two to what a conditional, a block, a loop or a case gives, each of whose arms does something first (the
// book's finding 229): `(u, v) = if c { a := 1; (x, y) } else { b := 2; (z, w) }`, and then reads them.
func (g *rgen) pattern(d int) rstmt {
	g.n++
	u, v, two := fmt.Sprintf("u%d", g.n), fmt.Sprintf("v%d", g.n), g.r.Intn(3) > 0
	got := new([2]int)
	type arm struct {
		text []string
		run  func(s *rstate)
	}
	mk := func() arm {
		var x, y rval[int]
		A := g.block(d+1, func() { x, y = g.m(0), g.m(0) })
		val := x.text
		if two {
			val = "(" + x.text + ", " + y.text + ")"
		}
		return arm{append(append([]string{}, A.text...), "    "+val), func(s *rstate) {
			A.run(s)
			got[0] = x.val(s)
			if two {
				got[1] = y.val(s)
			}
		}}
	}
	name, use, read := u, "a := (a + "+u+") mod 97", func(s *rstate) { s.a = (s.a + got[0]) % 97 }
	if two {
		name, use = "("+u+", "+v+")", "a := (a + "+u+" * 3 + "+v+") mod 97"
		read = func(s *rstate) { s.a = (s.a + got[0]*3 + got[1]) % 97 }
	}
	var text []string
	var run func(s *rstate)
	switch g.r.Intn(4) {
	case 0:
		q, A, B := g.c(), mk(), mk()
		text = append(append([]string{name + " = if " + q.text + " {"}, A.text...), "} else {")
		text = append(append(text, B.text...), "}")
		run = func(s *rstate) {
			if q.val(s) {
				A.run(s)
			} else {
				B.run(s)
			}
		}
	case 1:
		A := mk()
		text = append(append([]string{name + " = {"}, A.text...), "}")
		run = A.run
	case 2:
		g.n++
		i, at := fmt.Sprintf("i%d", g.n), new(int)
		B := mk()
		g.loops = append(g.loops, of(i, func(*rstate) int { return *at }))
		A := g.bl(d + 2)
		g.loops = g.loops[:len(g.loops)-1]
		text = append([]string{name + " = loop " + i + " = 0 {", "    " + i + " >= 10 -> {"}, indent(B.text)...)
		text = append(append(text, "    }", "    else -> {"), indent(A.text)...)
		text = append(text, "        again("+i+" + 1)", "    }", "}")
		run = func(s *rstate) {
			for k := 0; k < 10; k++ {
				*at = k
				A.run(s)
			}
			B.run(s)
		}
	default:
		o, at := among(g, g.opts, rcellO), new(int)
		g.n++
		w := fmt.Sprintf("v%d", g.n)
		g.nums = append(g.nums, of(w, func(*rstate) int { return *at }))
		A := mk()
		g.nums = g.nums[:len(g.nums)-1]
		B := mk()
		text = append([]string{name + " = case " + o.text + " {", "    'some(" + w + ") -> {"}, indent(A.text)...)
		text = append(append(text, "    }", "    'none -> {"), indent(B.text)...)
		text = append(text, "    }", "}")
		run = func(s *rstate) {
			if z := o.val(s); z.some {
				*at = z.v
				A.run(s)
			} else {
				B.run(s)
			}
		}
	}
	return rstmt{append(text, use), func(s *rstate) {
		run(s)
		read(s)
	}}
}

// lambda is a definition applied to a λ that does something, the definition's own names those of the program's cells and parameter (the book's
// finding 234): `rep` applies it three times, `two` twice and answers what the second gave.
func (g *rgen) lambda(d int) rstmt {
	g.n++
	w, at := fmt.Sprintf("w%d", g.n), new(int)
	x := g.m(1)
	g.nums = append(g.nums, of(w, func(*rstate) int { return *at }))
	var y rval[int]
	A := g.block(d+3, func() { y = g.m(1) })
	g.nums = g.nums[:len(g.nums)-1]
	if g.r.Intn(2) == 0 {
		text := append([]string{"rep(" + x.text + ", fn(" + w + ") {"}, A.text...)
		return rstmt{append(text, "})"), func(s *rstate) {
			k := x.val(s)
			for i := 0; i < 3; i++ {
				*at = (i + k) % 97
				A.run(s)
			}
		}}
	}
	u := fmt.Sprintf("u%d", g.n)
	text := append([]string{u + " = two(" + x.text + ", fn(" + w + ") {"}, A.text...)
	return rstmt{append(text, "    "+y.text, "})", "a := (a + "+u+") mod 97"), func(s *rstate) {
		k := x.val(s)
		v := (k + 1) % 97
		for i := 0; i < 2; i++ {
			*at = v
			A.run(s)
			v = y.val(s)
		}
		s.a = (s.a + (v+k)%97) % 97
	}}
}

// loop is a loop of the unit, one that carries a record of its own, or one that gives a number.
func (g *rgen) loop(d int) rstmt {
	g.n++
	i, w, at := fmt.Sprintf("i%d", g.n), fmt.Sprintf("w%d", g.n), new(int)
	kind := g.r.Intn(3)
	z, p := rval[[2]int]{}, new([2]int)
	recs := g.recs
	if kind == 1 {
		z = g.rec(1)
		g.recs = append(shadow(g.recs, "p"), of("p", func(*rstate) [2]int { return *p }))
	}
	g.loops = append(g.loops, of(i, func(*rstate) int { return *at }))
	x := rval[[2]int]{}
	// A CHOICE AT THE BLOCK'S END (ADR 0202): one arm goes round at once, the other does something first, or leaves
	turn, leave := g.r.Intn(3), false
	q, E := rval[bool]{}, rstmt{run: func(*rstate) {}}
	A := g.block(d+1, func() {
		if kind == 1 {
			x = g.rec(1) // the jump's, in the block's scope: a `p` bound in it is this one's
		} else if turn > 0 {
			q, E = g.c(), g.bl(d+3)
			leave = kind == 0 && g.r.Intn(2) == 0
		}
	})
	if kind == 1 {
		turn = 0
	}
	// step is an iteration after its block, whether the loop goes round
	step := func(s *rstate) bool {
		if turn == 0 || q.val(s) {
			return true
		}
		E.run(s)
		return !leave
	}
	g.loops, g.recs = g.loops[:len(g.loops)-1], recs
	body := func(head, exit, again string) []string {
		text := append([]string{head, "    " + i + " >= 10 -> " + exit, "    else -> {"}, indent(A.text)...)
		jump := "again(" + i + " + 1" + again + ")"
		if turn == 0 {
			return append(text, "        "+jump, "    }", "}")
		}
		other := append(append([]string{}, indent(indent(E.text))...), "            "+jump)
		if leave {
			other[len(other)-1] = "            " + exit
		}
		first, second := "        if "+q.text+" { "+jump+" } else {", "        }"
		if turn == 2 {
			text = append(text, "        case {", "        "+q.text+" -> "+jump, "        else -> {")
			return append(append(text, other...), "        }", "        }", "    }", "}")
		}
		return append(append(append(text, first), other...), second, "    }", "}")
	}
	switch kind {
	case 0:
		return rstmt{body("loop "+i+" = 0 {", "()", ""), func(s *rstate) {
			for k := 0; k < 10; k++ {
				*at = k
				A.run(s)
				if !step(s) {
					break
				}
			}
		}}
	case 1:
		text := body(w+" = loop "+i+" = 0, p = "+z.text+" {", "(p.x * 2 + p.y) mod 97", ", "+x.text)
		return rstmt{append(text, "a := (a + "+w+") mod 97"), func(s *rstate) {
			*p = z.val(s)
			for k := 0; k < 10; k++ {
				*at = k
				A.run(s)
				*p = x.val(s)
			}
			s.a = (s.a + (p[0]*2+p[1])%97) % 97
		}}
	}
	text := body(w+" = loop "+i+" = 0, z = 1 {", "z", ", (z * 3 + t["+i+"]) mod 97")
	return rstmt{append(text, "a := (a + "+w+") mod 97"), func(s *rstate) {
		z := 1
		for k := 0; k < 10; k++ {
			*at = k
			A.run(s)
			step(s)
			z = (z*3 + s.t[k]) % 97
		}
		s.a = (s.a + z) % 97
	}}
}

var rbinding = regexp.MustCompile(`^\w+ = `)

func (g *rgen) bl(d int) rstmt { return g.block(d, func() {}) }

// block is a block of statements, and what stands at its end, written in its scope.
func (g *rgen) block(d int, end func()) rstmt {
	nums, recs, opts := g.nums, g.recs, g.opts
	defer func() { g.nums, g.recs, g.opts = nums, recs, opts }()
	var all []rstmt
	var text []string
	bound := false
	for k := 1 + g.r.Intn(3); k > 0; k-- {
		x := g.st(d)
		all = append(all, x)
		text = append(text, indent(x.text)...)
		bound = len(x.text) == 1 && rbinding.MatchString(x.text[0])
	}
	end()
	if bound {
		text = append(text, "    ()") // a block does not end in a binding
	}
	return rstmt{text, func(s *rstate) {
		for _, x := range all {
			x.run(s)
		}
	}}
}

// randomProgram is seed's program and what it prints and answers at n.
func randomProgram(seed int64) (string, func(n int) string) {
	g := &rgen{r: rand.New(rand.NewSource(seed))}
	var all []rstmt
	var text []string
	for k := 2 + g.r.Intn(4); k > 0; k-- {
		x := g.st(0)
		all = append(all, x)
		text = append(text, indent(x.text)...)
	}
	src := "use io\nfn g(u, v) { w = (u * 3 + v) mod 97; w * w + u }\n" +
		"fn rep(n, f) () { loop a = 0 { a >= 3 -> (); else -> { b = (a + n) mod 97; f(b); again(a + 1) } } }\n" +
		"fn two(b, f) { a = (b + 1) mod 97; n = f(a); r = f(n); (r + b) mod 97 }\n" +
		"fn h2(s ∈ record { x ∈ 0..96, y ∈ 0..96 } inout, k ∈ 0..96) (0..96) { s.y := (s.x + k) mod 97; (s.y * 2) mod 97 }\nexport fn f(n ∈ 0..9) (Int) {\n    var a := 0\n    var b := 1\n" +
		"    var t := array { (k * 7) mod 97 : k ∈ 0..9 }\n    var r := record { x : 3, y : 4 }\n" +
		"    var qs := array { record { x : k, y : 2 * k } : k ∈ 0..9 }\n    var o := 'none\n" +
		"    if n > 100 { o := 'some(1) } else { () }\n" + strings.Join(text, "\n") +
		"\n    (a + b * 100 + t[n] * 10000 + r.x * 3 + r.y * 5 + qs[n].x * 7 + qs[n].y * 11) mod 1000003 + (case o { 'some(v) -> v; 'none -> 0 })\n}\n"
	return src, func(n int) string {
		s := &rstate{n: n, b: 1, r: [2]int{3, 4}}
		for k := range s.t {
			s.t[k] = k * 7 % 97
			s.q[k] = [2]int{k, 2 * k}
		}
		for _, x := range all {
			x.run(s)
		}
		v := (s.a + s.b*100 + s.t[n]*10000 + s.r[0]*3 + s.r[1]*5 + s.q[n][0]*7 + s.q[n][1]*11) % 1000003
		if s.o.some {
			v += s.o.v
		}
		return strings.Join(s.out, " ") + " = " + strconv.Itoa(v)
	}
}

// runRandom compiles each seed's program for Node and runs those accepted: the seeds refused with their reasons, and those whose
// answers are wrong.
func runRandom(t *testing.T, seeds []int64) (refused, wrong map[int64]string) {
	t.Helper()
	dir, err := os.MkdirTemp(".", "surfacetest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	refused, wrong = map[int64]string{}, map[int64]string{}
	var js strings.Builder
	js.WriteString("let L = []; console.log = (x) => L.push(String(x));\nconst one = async (k, f) => { const m = await import(f); " +
		"for (let n = 0; n < 10; n++) { L = []; const v = Object.values(m)[0](n); " +
		"process.stdout.write(k + '|' + n + '|' + L.join(' ') + ' = ' + String(v) + '\\n'); } };\n")
	meaning := map[int64]func(int) string{}
	texts := map[int64]string{}
	for _, seed := range seeds {
		src, val := randomProgram(seed)
		texts[seed] = src
		f := filepath.Join(dir, fmt.Sprintf("p%d", seed))
		if err := os.WriteFile(f+".oro", []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", f+".oro", "node", f+".mjs", "a", "../../lib", false, ""); err != nil {
			refused[seed] = err.Error()
			continue
		}
		meaning[seed] = val
		fmt.Fprintf(&js, "await one(%d, './p%d.mjs');\n", seed, seed)
	}
	main := filepath.Join(dir, "main.mjs")
	if err := os.WriteFile(main, []byte(js.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("node", main).Output()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	got := map[string]string{}
	for _, l := range strings.Split(string(out), "\n") {
		if p := strings.SplitN(l, "|", 3); len(p) == 3 {
			got[p[0]+"|"+p[1]] = p[2]
		}
	}
	for seed, val := range meaning {
		for n := 0; n < 10; n++ {
			if g, w := got[fmt.Sprintf("%d|%d", seed, n)], val(n); g != w {
				wrong[seed] = fmt.Sprintf("f(%d) is %q, want %q\n%s", n, g, w, texts[seed])
				break
			}
		}
	}
	return refused, wrong
}

// The programs of a fixed range of seeds, and of a fresh one's: every one accepted answers what it means, and most are accepted. Under
// the faults that name a binder by its hint some answer wrongly, so the test can fail. ORO_SEED repeats a run.
func TestRandomProgramsAnswer(t *testing.T) {
	was := useEval // the switch as this test found it, restored at its end (5(d)(ii))
	defer func() { useEval = was }()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	// the faults below are each seen by one of these
	seeds := []int64{100, 101, 102, 103, 105, 106, 108, 113, 116, 118, 120, 130}
	fresh := rand.Int63n(1 << 40)
	if s := os.Getenv("ORO_SEED"); s != "" {
		fresh, _ = strconv.ParseInt(s, 10, 64)
	}
	for k := int64(0); k < 16; k++ {
		seeds = append(seeds, fresh+k)
	}
	refused, wrong := runRandom(t, seeds)
	for seed, w := range wrong {
		t.Errorf("seed %d: %s", seed, w)
	}
	// THE EVALUATOR ANSWERS EVERY ONE (rewrite-research §6; stepbound-2026-12-03): the compiler the rewrite builds reads the same
	// programs, and each must answer what it means and be refused by nothing. The old reducer's step limit refuses a program whose
	// reduction is superlinear in its size (cells written under λs and nested choices: up to 18,000 steps a line, where most take
	// 1,000 to 3,000), which the evaluator compiles in half a second; step 5 deletes that reducer. Such a refusal hides no answer,
	// since the evaluator's is checked, so it is named and not counted as the old compiler reading too few.
	useEval = true
	eRefused, eWrong := runRandom(t, seeds)
	useEval = false
	for seed, w := range eWrong {
		t.Errorf("seed %d, by the evaluator: %s", seed, w)
	}
	for seed, m := range eRefused {
		t.Errorf("seed %d, by the evaluator: refused, %.200s", seed, m)
	}
	for seed, m := range refused {
		if _, byEval := eRefused[seed]; !byEval && strings.Contains(m, "reduction did not terminate within the step limit") &&
			!PlantStepLimitCounted {
			t.Logf("seed %d: the old reducer's step limit, which the evaluator passes", seed)
			delete(refused, seed)
		}
	}
	if len(refused) > len(seeds)/8 {
		for seed, m := range refused {
			t.Logf("seed %d: %.200s", seed, m)
		}
		t.Errorf("%d of %d programs are refused: the test reads too few", len(refused), len(seeds))
	}
	t.Logf("%d programs, %d refused, from seed %d", len(seeds), len(refused), fresh)
	for _, f := range []struct {
		what   string
		seeds  []int64
		plants []*bool
	}{
		{"a place read before its component's value", []int64{102, 113}, []*bool{&core.PlantPlaceReadFirst}},
		{"an exit's unread component dropped", []int64{120, 130}, []*bool{&core.PlantSelectedEffectDropped}},
		{"what a pattern takes apart read as a call", []int64{116, 118}, []*bool{&core.PlantPatternsValueACall}},
	} {
		for _, p := range f.plants {
			*p = true
		}
		_, wrong = runRandom(t, f.seeds)
		for _, p := range f.plants {
			*p = false
		}
		if len(wrong) == 0 {
			t.Errorf("with %s every program answers right: the test cannot fail", f.what)
		}
	}
}

// PlantStepLimitCounted counts the old reducer's step-limit refusals as the test reading too few, as before (stepbound-2026-12-03).
var PlantStepLimitCounted bool
