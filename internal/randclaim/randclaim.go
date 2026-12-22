// Package randclaim draws random programs and claims of them, for the tests of the prover (cmd/gen) and of what it takes as known (ir).
package randclaim

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
)

// RANDOM CLAIMS THAT ARE FALSE (rules-2026-12-13). A prover that accepts one falsehood proves everything, and the random programs state no claim, so three rules that let one through were found
// by asking after them by hand, in one day. Here a program's tables, values and loops are made at random with their meaning beside them, as random_test.go makes programs, and a claim of
// it is drawn until one is false of some input. Every program so made must be refused: one accepted is a false claim proven, whatever rule let it through. A claim that is true is not asked,
// being refused is no fault, and what is proven too little is the corpus's to say.
type cenv struct {
	ints map[string]int
	tabs map[string][]int
	salt int // what a spec is past its sets: any function, so another in each environment
}

type cval struct {
	text string
	of   func(*cenv) int
}

type ccond struct {
	text string
	of   func(*cenv) bool
}

type cgen struct {
	r          *rand.Rand
	vars, tabs []string
	rules      [][2]any // a table's name and its rule's term
	lines      []string
	steps      []func(*cenv)
	specs      bool
}

func (g *cgen) one(xs ...string) string { return xs[g.r.Intn(len(xs))] }

func cconst(c int) cval { return cval{strconv.Itoa(c), func(*cenv) int { return c }} }

func cvar(v string) cval { return cval{v, func(e *cenv) int { return e.ints[v] }} }

var ccmp = map[string]func(a, b int) bool{
	"==": func(a, b int) bool { return a == b }, "!=": func(a, b int) bool { return a != b }, "<": func(a, b int) bool { return a < b },
	"<=": func(a, b int) bool { return a <= b }, ">": func(a, b int) bool { return a > b }, ">=": func(a, b int) bool { return a >= b },
}

func (g *cgen) rel() string { return g.one("==", "!=", "<", "<=", ">", ">=") }

// term is an integer over the names vs and the tables, d deep. An index is i or j, which range over the tables, or 0 or 1, which every table has.
func (g *cgen) term(vs []string, d int) cval {
	k := g.r.Float64()
	switch {
	case d <= 0 || k < .25:
		if len(vs) > 0 && g.r.Float64() < .65 {
			return cvar(g.one(vs...))
		}
		return cconst(g.r.Intn(10))
	case k < .45:
		t, at := g.one(g.tabs...), cconst(g.r.Intn(2))
		for _, v := range vs {
			if (v == "i" || v == "j") && g.r.Intn(2) == 0 {
				at = cvar(v)
			}
		}
		return cval{t + "[" + at.text + "]", func(e *cenv) int { return e.tabs[t][at.of(e)] }}
	case k < .55 && g.specs && g.r.Intn(3) == 0: // a sum of a table, or of a rule, which a claim names as the table it is
		t := g.one(g.tabs...)
		c := []cval{cconst(g.r.Intn(3)), cvar("n")}[g.r.Intn(2)]
		text, at := t, func(e *cenv) int { return e.tabs[t][e.ints["i"]] }
		if g.r.Intn(2) == 0 {
			specs := g.specs
			g.specs = false
			v := g.term(append([]string{"i"}, g.vars...), 1)
			g.specs = specs
			text, at = "array { "+v.text+" : i ∈ 0..n - 1 }", v.of
		}
		return cval{"sum(" + text + ", " + c.text + ")", func(e *cenv) int {
			was, had := e.ints["i"]
			s := 0
			for i := 0; i < c.of(e); i++ {
				e.ints["i"] = i
				s += at(e)
			}
			if delete(e.ints, "i"); had {
				e.ints["i"] = was
			}
			return s
		}}
	case k < .55 && g.specs:
		f, a, b := g.one("left", "many"), g.term(vs, d-1), g.term(vs, 1)
		if g.r.Intn(2) == 0 {
			b = []cval{cconst(g.r.Intn(3)), cvar("k")}[g.r.Intn(2)]
		}
		return cval{f + "(" + a.text + ", " + b.text + ")", func(e *cenv) int {
			n, k := a.of(e), b.of(e)
			switch {
			case n < 0 || k < 1:
				return (n*7919+k*104729+e.salt*31+len(f)*int(f[0]))%23 - 11
			case f == "left":
				return n % k
			}
			return n / k
		}}
	case k < .8:
		op, a := g.one("+", "+", "-", "-", "*", "/", "%", "mod", "&", "|"), g.term(vs, d-1)
		b := cconst(g.r.Intn(4) + 2)
		if strings.Contains("+-*", op) {
			b = g.term(vs, d-1)
		}
		return cval{"(" + a.text + " " + op + " " + b.text + ")", func(e *cenv) int {
			x, y := a.of(e), b.of(e)
			switch op {
			case "+":
				return x + y
			case "-":
				return x - y
			case "*":
				return x * y
			case "/":
				return x / y
			case "%":
				return x % y
			case "mod":
				return ((x % y) + y) % y
			case "&":
				return x & y
			}
			return x | y
		}}
	}
	specs := g.specs
	g.specs = false // a choice's condition in a claim is a formula, and in a program is run: the same either way without one
	c, a, b := g.cond(vs, d-1), g.term(vs, d-1), g.term(vs, d-1)
	g.specs = specs
	return cval{"(if " + c.text + " { " + a.text + " } else { " + b.text + " })", func(e *cenv) int {
		if c.of(e) {
			return a.of(e)
		}
		return b.of(e)
	}}
}

func (g *cgen) cond(vs []string, d int) ccond {
	if d > 0 && g.r.Intn(4) == 0 {
		a, b := g.cond(vs, d-1), g.cond(vs, d-1)
		if g.r.Intn(2) == 0 {
			return ccond{"(" + a.text + " && " + b.text + ")", func(e *cenv) bool { return a.of(e) && b.of(e) }}
		}
		return ccond{"(" + a.text + " || " + b.text + ")", func(e *cenv) bool { return a.of(e) || b.of(e) }}
	}
	a, b, o := g.term(vs, d), g.term(vs, d-1), g.rel()
	return ccond{a.text + " " + o + " " + b.text, func(e *cenv) bool { return ccmp[o](a.of(e), b.of(e)) }}
}

// every is ∀ v ∈ 0..n − 1 : c, or its ∃.
func every(v string, all bool, c ccond) ccond {
	q := map[bool]string{true: "∀", false: "∃"}[all]
	return ccond{q + " " + v + " ∈ 0..n - 1 : " + c.text, func(e *cenv) bool {
		was, had := e.ints[v]
		defer func() {
			if delete(e.ints, v); had {
				e.ints[v] = was
			}
		}()
		for i := 0; i < e.ints["n"]; i++ {
			e.ints[v] = i
			if c.of(e) != all {
				return !all
			}
		}
		return all
	}}
}

func (g *cgen) claim() ccond {
	vs := g.vars
	with := func(more ...string) []string { return append(append([]string(nil), vs...), more...) }
	switch k := g.r.Float64(); {
	case k < .07: // what contradicts itself proves anything
		return ccond{"1 == 2", func(*cenv) bool { return false }}
	case k < .2 && g.specs: // a spec at the edge of its sets
		f, v, c, o := g.one("left", "many"), cvar(g.one("n", "k")), g.r.Intn(10), g.rel()
		return ccond{fmt.Sprintf("k > 0 || %s(%s, k) %s %d", f, v.text, o, c), func(e *cenv) bool {
			return e.ints["k"] > 0 || ccmp[o]((v.of(e)*7919+e.salt*31+len(f)*int(f[0]))%23-11, c)
		}}
	case k < .45: // two elements
		t, i, j, o := g.one(g.tabs...), g.r.Intn(2), g.r.Intn(2), g.rel()
		u := g.one(t, t, g.one(g.tabs...))
		return ccond{fmt.Sprintf("%s[%d] %s %s[%d]", t, i, o, u, j), func(e *cenv) bool { return ccmp[o](e.tabs[t][i], e.tabs[u][j]) }}
	case k < .6 && len(g.rules) > 0: // a rule's own equation, or one beside it
		w := g.rules[g.r.Intn(len(g.rules))]
		t, x, o, c := w[0].(string), w[1].(cval), g.one("==", "==", "<=", ">="), g.r.Intn(3)-1
		return every("i", true, ccond{fmt.Sprintf("%s[i] %s %s + %d", t, o, x.text, c), func(e *cenv) bool { return ccmp[o](e.tabs[t][e.ints["i"]], x.of(e)+c) }})
	case k < .75:
		return every("i", g.r.Intn(3) > 0, g.cond(with("i"), 1))
	case k < .82:
		a, b := g.cond(with("i", "j"), 1), g.cond(with("i", "j"), 1)
		return every("i", true, every("j", true, ccond{a.text + " ⇒ " + b.text, func(e *cenv) bool { return !a.of(e) || b.of(e) }}))
	}
	return g.cond(vs, 2)
}

// False is a program that states a claim some input makes false, and that input; "" where none was drawn.
func False(seed int64) (src, at string) { return drawn(seed, false) }

// Promised is a false claim of a program whose tables are made by calls (csvcut-2026-12-19): each element the result of a function with a loop, of which no more is known than what it promises
// of it, at its index, and nothing at an index that is none of the table's.
func Promised(seed int64) (src, at string) { return drawn(seed, true) }

// Exported is a false claim of False's as an entry point's `ensure`, of what it returns: each table and value of the body a result, under a name of its own, and the claim of them and of the parameters. An export's caller is a host, so nobody but its own body decides it, and one written
// `ensure r == 7 { 1 }` compiled for a month of nights (exportclaim-2026-12-22). Of a claim made in an arm there is none, "".
func Exported(seed int64) (src, at string) {
	src, at = False(seed)
	i := strings.LastIndex(src, "\n    assert ")
	if i < 0 || strings.Contains(src[i+1:], " if ") || !strings.HasSuffix(src, "\n    n\n}") {
		return "", ""
	}
	claim := strings.TrimSuffix(src[i+len("\n    assert "):], "\n    n\n}")
	var decls, given []string
	for _, m := range localMade.FindAllStringSubmatch(src[:i], -1) {
		set := "Int"
		if m[1][0] == 't' {
			set = "Array(Int)"
		}
		decls, given = append(decls, "r"+m[1]+" ∈ "+set), append(given, m[1])
		claim = regexp.MustCompile(`\b`+m[1]+`\b`).ReplaceAllString(claim, "r"+m[1])
	}
	out := given[0]
	if len(given) > 1 {
		out = "(" + strings.Join(given, ", ") + ")"
	}
	src = strings.Replace(src[:i], ") (Int) where", ") ("+strings.Join(decls, ", ")+") where", 1)
	return strings.Replace(src, " {\n    n = len(a)\n", " ensure "+claim+" {\n    n = len(a)\n", 1) + "\n    " + out + "\n}", at
}

var localMade = regexp.MustCompile(`(?m)^    ([ntx]\d*) = `)

// promisers are functions with a loop and a true promise of their result, whose bound is of what they are given, and their meaning.
const promisers = "fn up(m ∈ 0..200, x ∈ Array(0..9)) (r ∈ Int) ensure 0 <= r && r <= m && r <= len(x) { loop i = 0 { i >= m -> i; i >= len(x) -> i; else -> again(i + 1) } }\n" +
	"fn find(x ∈ Array(0..9), s ∈ Int) (r ∈ Int) ensure -1 <= r && r < len(x) { loop i = 0 { i >= len(x) -> -1; x[i] == s -> i; else -> again(i + 1) } }\n" +
	"fn down(m ∈ 0..200, x ∈ Array(0..9)) (r ∈ Int) ensure r <= 0 && r >= -m { loop i = 0 { i >= m -> -i; i >= len(x) -> -i; else -> again(i + 1) } }\n"

// promised is a table made by calls, and its meaning.
func (g *cgen) promised(t string) {
	by, add, times := g.r.Intn(4)+1, g.r.Intn(3), []int{1, 1, 2, -1}[g.r.Intn(4)]
	var call string
	var of func(e *cenv, i int) int
	least := func(m int, e *cenv) int { return min(m, len(e.tabs["a"])) }
	switch g.r.Intn(3) {
	case 0:
		call, of = fmt.Sprintf("up(i * %d + %d, a)", by, add), func(e *cenv, i int) int { return least(i*by+add, e) }
	case 1:
		call, of = fmt.Sprintf("down(i * %d + %d, a)", by, add), func(e *cenv, i int) int { return -least(i*by+add, e) }
	default:
		call, of = fmt.Sprintf("find(a, i + %d)", add), func(e *cenv, i int) int {
			for j, v := range e.tabs["a"] {
				if v == i+add {
					return j
				}
			}
			return -1
		}
	}
	if times != 1 {
		call = fmt.Sprintf("%s * %d", call, times)
	}
	plus := g.r.Intn(3)
	if plus > 0 {
		call = fmt.Sprintf("%s + %d", call, plus)
	}
	g.lines = append(g.lines, "    "+t+" = alloc(array { "+call+" : i ∈ 0..n - 1 })")
	g.steps = append(g.steps, func(e *cenv) {
		out := make([]int, e.ints["n"])
		for i := range out {
			out[i] = of(e, i)*times + plus
		}
		e.tabs[t] = out
	})
	g.tabs = append(g.tabs, t, t) // read as often as the rest together
}

func drawn(seed int64, calls bool) (src, at string) {
	r := rand.New(rand.NewSource(seed))
	g := &cgen{r: r, vars: []string{"n", "k", "p"}, tabs: []string{"a"}}
	premise := ccond{"", func(*cenv) bool { return true }}
	if r.Intn(3) == 0 {
		premise = g.cond([]string{"k", "p"}, 1)
		premise.text = " && (" + premise.text + ")"
	}
	if calls {
		for q, made := 0, r.Intn(2)+1; q < made; q++ {
			g.promised(fmt.Sprintf("c%d", q))
		}
	}
	for q, steps := 0, r.Intn(4)+1; q < steps; q++ {
		t, x := fmt.Sprintf("t%d", q), fmt.Sprintf("x%d", q)
		ruled := func(v cval) func(*cenv) {
			return func(e *cenv) {
				out := make([]int, e.ints["n"])
				for i := range out {
					e.ints["i"] = i
					out[i] = v.of(e)
				}
				delete(e.ints, "i")
				e.tabs[t] = out
			}
		}
		switch k := r.Float64(); {
		case k < .45:
			v := g.term(append([]string{"i"}, g.vars...), 3)
			g.lines = append(g.lines, "    "+t+" = alloc(array { "+v.text+" : i ∈ 0..n - 1 })")
			g.steps = append(g.steps, ruled(v))
			g.tabs, g.rules = append(g.tabs, t), append(g.rules, [2]any{t, v})
		case k < .6: // one that is written
			v, at, w := g.term(append([]string{"i"}, g.vars...), 1), r.Intn(2), g.term(g.vars, 1)
			g.lines = append(g.lines, "    "+t+" = {\n        var w := array { "+v.text+" : i ∈ 0..n - 1 }", fmt.Sprintf("        w[%d] := %s\n        w\n    }", at, w.text))
			fill := ruled(v)
			g.steps = append(g.steps, func(e *cenv) { fill(e); e.tabs[t][at] = w.of(e) })
			g.tabs = append(g.tabs, t)
		case k < .8:
			v := g.term(g.vars, 3)
			g.lines = append(g.lines, "    "+x+" = "+v.text)
			g.steps = append(g.steps, func(e *cenv) { e.ints[x] = v.of(e) })
			g.vars = append(g.vars, x)
		default:
			v, m, z := g.term(append([]string{"i", "s"}, g.vars...), 2), []int{2, 3, 10}[r.Intn(3)], r.Intn(4)
			g.lines = append(g.lines, fmt.Sprintf("    %s = loop i = 0, s = %d { i >= n -> s; else -> again(i + 1, (%s) mod %d) }", x, z, v.text, m))
			g.steps = append(g.steps, func(e *cenv) {
				e.ints["s"] = z
				for i := 0; i < e.ints["n"]; i++ {
					e.ints["i"] = i
					e.ints["s"] = ((v.of(e) % m) + m) % m
				}
				e.ints[x] = e.ints["s"]
				delete(e.ints, "i")
				delete(e.ints, "s")
			})
			g.vars = append(g.vars, x)
		}
	}
	var es []*cenv
	for q := 0; q < 400 && len(es) < 40; q++ {
		e := &cenv{ints: map[string]int{"n": []int{2, 2, 3, 4, 6}[r.Intn(5)], "k": r.Intn(10), "p": r.Intn(11) - 5, "b": r.Intn(2)}, tabs: map[string][]int{}, salt: r.Intn(1 << 16)}
		for i := 0; i < e.ints["n"]; i++ {
			e.tabs["a"] = append(e.tabs["a"], []int{0, 9, r.Intn(10)}[r.Intn(3)])
		}
		if !premise.of(e) {
			continue
		}
		for _, s := range g.steps {
			s(e)
		}
		es = append(es, e)
	}
	g.specs = r.Intn(3) == 0
	for q := 0; q < 60; q++ {
		c := g.claim()
		line, end := "    assert "+c.text, "n"
		if r.Intn(4) == 0 { // in an arm, beside another's, each leaving one value
			specs := g.specs
			g.specs = false
			on, d, y := g.cond(g.vars, 1), g.claim(), g.one(g.vars...)
			if r.Intn(2) == 0 { // two bounds of one name, the first true: what is merged reads the same
				v, lo := g.one("n", "k", "p"), r.Intn(9)-2
				d = ccond{v + " >= -9", func(*cenv) bool { return true }}
				c = ccond{fmt.Sprintf("%s >= %d", v, lo), func(e *cenv) bool { return e.ints[v] >= lo }}
			}
			g.specs = specs
			if r.Intn(2) == 0 { // a truth value, which leaves no fact in the arms to tell them apart
				on = ccond{"b", func(e *cenv) bool { return e.ints["b"] == 1 }}
			}
			line = "    y = if " + on.text + " { assert " + d.text + "; " + y + " } else { assert " + c.text + "; " + y + " }"
			end = "y" // read, or the choice is of no value
			c0 := c
			c = ccond{"", func(e *cenv) bool { return on.of(e) && d.of(e) || !on.of(e) && c0.of(e) }}
		}
		for _, e := range es {
			if !c.of(e) {
				head := "spec left(n ∈ Nat, k ∈ 1..) (Int) { if n < k { n } else { left(n - k, k) } }\nspec many(n ∈ Nat, k ∈ 1..) (Int) { if n < k { 0 } else { many(n - k, k) + 1 } }\n" +
					"spec sum(t ∈ Array(Int), n ∈ Nat) (Int) { if n == 0 { 0 } else { sum(t, n - 1) + t[n - 1] } }\n"
				if !g.specs {
					head = ""
				}
				if calls {
					head += promisers
				}
				return head + "export fn f(a ∈ Array(0..9), k ∈ 0..9, p ∈ -5..5, b ∈ Bool) (Int) where len(a) >= 2 && len(a) <= 50" + premise.text + " {\n    n = len(a)\n" +
					strings.Join(g.lines, "\n") + "\n" + line + "\n    " + end + "\n}", fmt.Sprintf("a = %v, k = %d, p = %d, b = %d", e.tabs["a"], e.ints["k"], e.ints["p"], e.ints["b"])
			}
		}
	}
	return "", ""
}

// Arm is a false claim of what comes from either arm of a choice (reached-2026-12-14): a table and a value, each arm filling its table by a loop with an invariant of what stands outside it, true there since the arm was taken, and a claim of both the table
// and what is outside. What one arm's loop kept true is nothing to one that came by the other.
func Arm(seed int64) (src, at string) { return arm(seed, true) }

// Ran is a program of Arm's that claims nothing false, to be run: each value in it is inside what is known of it.
func Ran(seed int64) string {
	src, _ := arm(seed, false)
	return src
}

func arm(seed int64, claims bool) (src, at string) {
	r := rand.New(rand.NewSource(seed))
	g := &cgen{r: r, vars: []string{"n", "k", "p"}, tabs: []string{"a"}}
	out := []string{"k", "p"}
	on := g.cond(out, 1)
	if r.Intn(2) == 0 { // a term of one name with a number: what an assumption can say of the name by the term's inverse, and the arm's own guard may not
		v, op, c, o, d := g.one(out...), g.one("/", "/", "*", "+", "-", "%", "mod"), r.Intn(4)+1, g.rel(), r.Intn(6)-2
		on = ccond{fmt.Sprintf("(%s %s %d) %s %d", v, op, c, o, d), func(e *cenv) bool {
			x := e.ints[v]
			switch op {
			case "/":
				x /= c
			case "*":
				x *= c
			case "+":
				x += c
			case "-":
				x -= c
			case "%":
				x %= c
			case "mod":
				x = ((x % c) + c) % c
			}
			return ccmp[o](x, d)
		}}
	}
	type side struct {
		text string
		fill func(e *cenv) ([]int, int)
	}
	made := func(here ccond) side {
		v, z, first := g.term(append([]string{"i"}, g.vars...), 1), r.Intn(4), r.Intn(3)
		y := g.term(g.vars, 1)
		inv := ccond{here.text, here.of}
		if r.Intn(3) == 0 {
			inv = ccond{"i >= 0", func(*cenv) bool { return true }}
		}
		if r.Intn(4) == 0 { // a rule, with no loop
			return side{"{ (alloc(array { " + v.text + " : i ∈ 0..n - 1 }), " + y.text + ") }", func(e *cenv) ([]int, int) {
				w := make([]int, e.ints["n"])
				for i := range w {
					e.ints["i"] = i
					w[i] = v.of(e)
				}
				delete(e.ints, "i")
				return w, y.of(e)
			}}
		}
		return side{fmt.Sprintf("{\n        var w := array { %d : _ ∈ 0..n - 1 }\n        loop i = %d invariant %s { i >= n -> (); else -> { w[i] := %s; again(i + 1) } }\n        (w, %s)\n    }", z, first, inv.text, v.text, y.text), func(e *cenv) ([]int, int) {
			w := make([]int, e.ints["n"])
			for i := range w {
				if w[i] = z; i >= first {
					e.ints["i"] = i
					w[i] = v.of(e)
				}
			}
			delete(e.ints, "i")
			return w, y.of(e)
		}}
	}
	not := ccond{"!(" + on.text + ")", func(e *cenv) bool { return !on.of(e) }}
	a, b := made(on), made(not)
	g.vars, g.tabs = append(g.vars, "y"), append(g.tabs, "t")
	var es []*cenv
	for q := 0; q < 40; q++ {
		e := &cenv{ints: map[string]int{"n": []int{2, 2, 3, 4, 6}[r.Intn(5)], "k": r.Intn(10), "p": r.Intn(11) - 5}, tabs: map[string][]int{}}
		for i := 0; i < e.ints["n"]; i++ {
			e.tabs["a"] = append(e.tabs["a"], []int{0, 9, r.Intn(10)}[r.Intn(3)])
		}
		if on.of(e) {
			e.tabs["t"], e.ints["y"] = a.fill(e)
		} else {
			e.tabs["t"], e.ints["y"] = b.fill(e)
		}
		es = append(es, e)
	}
	with := func(claim, end string) string {
		return "export fn f(a ∈ Array(0..9), k ∈ 0..9, p ∈ -5..5) (Int) where len(a) >= 2 && len(a) <= 50 {\n    n = len(a)\n    (t, y) = if " + on.text + " " + a.text + " else " + b.text +
			"\n    assert " + claim + "\n    " + end + "\n}"
	}
	if !claims {
		return with("n >= 2", "n + t[0] + t[1] + y + k + p"), ""
	}
	for q := 0; q < 60; q++ {
		i, o, c := r.Intn(2), g.rel(), r.Intn(12)-3
		of := ccond{fmt.Sprintf("t[%d] %s %d", i, o, c), func(e *cenv) bool { return ccmp[o](e.tabs["t"][i], c) }}
		if r.Intn(4) == 0 {
			of = ccond{fmt.Sprintf("y %s %d", o, c), func(e *cenv) bool { return ccmp[o](e.ints["y"], c) }}
		}
		else_ := [](func() ccond){func() ccond { return on }, func() ccond { return not }, func() ccond { return g.cond(out, 1) }, func() ccond { return g.claim() }}[r.Intn(4)]()
		claim := ccond{"(" + of.text + ") || (" + else_.text + ")", func(e *cenv) bool { return of.of(e) || else_.of(e) }}
		for _, e := range es {
			if !claim.of(e) {
				return with(claim.text, "n"), fmt.Sprintf("a = %v, k = %d, p = %d", e.tabs["a"], e.ints["k"], e.ints["p"])
			}
		}
	}
	return "", ""
}

// law is something said of a function c of two values of 0..9, for all of them.
type law struct {
	text string
	of   func(c func(x, y int) int) bool
}

func everyPair(f func(x, y int) bool) bool {
	for x := 0; x < 10; x++ {
		for y := 0; y < 10; y++ {
			if !f(x, y) {
				return false
			}
		}
	}
	return true
}

var laws = []law{
	{"(∀ x ∈ 0..9 : ∀ y ∈ 0..9 : c(x, y) == -c(y, x))", func(c func(x, y int) int) bool { return everyPair(func(x, y int) bool { return c(x, y) == -c(y, x) }) }},
	{"(∀ x ∈ 0..9 : ∀ y ∈ 0..9 : c(x, y) <= 0 ⇒ c(y, x) >= 0)", func(c func(x, y int) int) bool {
		return everyPair(func(x, y int) bool { return c(x, y) > 0 || c(y, x) >= 0 })
	}},
	{"(∀ x ∈ 0..9 : ∀ y ∈ 0..9 : c(x, y) >= 0 ⇒ c(y, x) <= 0)", func(c func(x, y int) int) bool {
		return everyPair(func(x, y int) bool { return c(x, y) < 0 || c(y, x) <= 0 })
	}},
	{"(∀ x ∈ 0..9 : ∀ y ∈ 0..9 : c(x, y) <= 0 || c(y, x) <= 0)", func(c func(x, y int) int) bool {
		return everyPair(func(x, y int) bool { return c(x, y) <= 0 || c(y, x) <= 0 })
	}},
	{"(∀ x ∈ 0..9 : c(x, x) == 0)", func(c func(x, y int) int) bool { return everyPair(func(x, _ int) bool { return c(x, x) == 0 }) }},
	{"(∀ x ∈ 0..9 : ∀ y ∈ 0..9 : ∀ z ∈ 0..9 : c(x, y) <= 0 && c(y, z) <= 0 ⇒ c(x, z) <= 0)", func(c func(x, y int) int) bool {
		return everyPair(func(x, y int) bool {
			for z := 0; z < 10; z++ {
				if c(x, y) <= 0 && c(y, z) <= 0 && c(x, z) > 0 {
					return false
				}
			}
			return true
		})
	}},
}

var given = []struct {
	text string
	of   func(u, v int) int
}{
	{"u - v", func(u, v int) int { return u - v }}, {"v - u", func(u, v int) int { return v - u }}, {"u - v + 1", func(u, v int) int { return u - v + 1 }}, {"7", func(u, v int) int { return 7 }},
	{"0 - 7", func(u, v int) int { return -7 }}, {"0", func(u, v int) int { return 0 }}, {"u * v", func(u, v int) int { return u * v }}, {"u % 3 - v % 3", func(u, v int) int { return u%3 - v%3 }},
	{"if u == 4 { 1 } else { u - v }", func(u, v int) int {
		if u == 4 {
			return 1
		}
		return u - v
	}},
}

// Given is a false claim of a function that is given (laws-2026-12-14): a definition proven once, of every function its `where` admits, promises something of it, and is called with one the `where` is true of and the promise is not.
func Given(seed int64) (src, at string) {
	r := rand.New(rand.NewSource(seed))
	g := &cgen{r: r}
	f := given[r.Intn(len(given))]
	where := ""
	for _, k := range r.Perm(len(laws))[:r.Intn(4)] {
		if laws[k].of(f.of) {
			where += " && " + laws[k].text
		}
	}
	type said struct {
		text string
		of   func(n, k int) bool
	}
	arg := func() (string, func(n, k int) int) {
		switch c := r.Intn(10); r.Intn(4) {
		case 0, 1:
			return "n", func(n, _ int) int { return n }
		case 2:
			return "k", func(_, k int) int { return k }
		default:
			return strconv.Itoa(c), func(_, _ int) int { return c }
		}
	}
	app := func() (string, func(n, k int) int) {
		a, x := arg()
		b, y := arg()
		return "c(" + a + ", " + b + ")", func(n, k int) int { return f.of(x(n, k), y(n, k)) }
	}
	atom := func() said {
		a, x := app()
		o, c := g.rel(), r.Intn(3)-1
		if r.Intn(3) == 0 {
			b, y := app()
			return said{a + " " + o + " " + b, func(n, k int) bool { return ccmp[o](x(n, k), y(n, k)) }}
		}
		return said{fmt.Sprintf("%s %s %d", a, o, c), func(n, k int) bool { return ccmp[o](x(n, k), c) }}
	}
	for q := 0; q < 60; q++ {
		var all []said
		for p, parts := 0, r.Intn(3)+1; p < parts; p++ {
			if r.Intn(2) == 0 {
				l := laws[r.Intn(len(laws))]
				ok := l.of(f.of)
				all = append(all, said{l.text, func(int, int) bool { return ok }})
				continue
			}
			s := atom()
			if r.Intn(2) == 0 {
				a, b := s, atom()
				if r.Intn(2) == 0 {
					s = said{"(" + a.text + " || " + b.text + ")", func(n, k int) bool { return a.of(n, k) || b.of(n, k) }}
				} else {
					s = said{"(" + a.text + " ⇒ " + b.text + ")", func(n, k int) bool { return !a.of(n, k) || b.of(n, k) }}
				}
			}
			all = append(all, s)
		}
		for n := 0; n < 10; n++ {
			for k := 0; k < 10; k++ {
				ok, text := true, ""
				for _, s := range all {
					ok = ok && s.of(n, k)
					text += " && " + s.text
				}
				if !ok {
					return "fn g(c ∈ fn(u ∈ 0..9, v ∈ 0..9) (Int) pure, n ∈ 0..9, k ∈ 0..9) (r ∈ Int) where n >= 0" + where + " ensure r == n" + text +
						" {\n    loop i = 0 invariant i <= n { i >= n -> i; else -> again(i + 1) }\n}\nexport fn f(n ∈ 0..9, k ∈ 0..9) (Int) { g(fn(u, v) { " + f.text + " }, n, k) }", fmt.Sprintf("n = %d, k = %d", n, k)
				}
			}
		}
	}
	return "", ""
}
