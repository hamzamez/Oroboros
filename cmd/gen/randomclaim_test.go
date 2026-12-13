package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"oroboros/eval"
	"oroboros/ir"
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

// falseClaim is a program that states a claim some input makes false, and that input; "" where none was drawn.
func falseClaim(seed int64) (src, at string) {
	r := rand.New(rand.NewSource(seed))
	g := &cgen{r: r, vars: []string{"n", "k", "p"}, tabs: []string{"a"}}
	premise := ccond{"", func(*cenv) bool { return true }}
	if r.Intn(3) == 0 {
		premise = g.cond([]string{"k", "p"}, 1)
		premise.text = " && (" + premise.text + ")"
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
				return head + "export fn f(a ∈ Array(0..9), k ∈ 0..9, p ∈ -5..5, b ∈ Bool) (Int) where len(a) >= 2 && len(a) <= 50" + premise.text + " {\n    n = len(a)\n" +
					strings.Join(g.lines, "\n") + "\n" + line + "\n    " + end + "\n}", fmt.Sprintf("a = %v, k = %d, p = %d, b = %d", e.tabs["a"], e.ints["k"], e.ints["p"], e.ints["b"])
			}
		}
	}
	return "", ""
}

// accepted is how many of the seeds' false claims are proven, the first few said, and how many were asked.
func accepted(t *testing.T, from, n int64, say bool) (proven, asked int) {
	t.Helper()
	for s := from; s < from+n; s++ {
		src, at := falseClaim(s)
		if src == "" {
			continue
		}
		asked++
		err := logicGen(t, src)
		if err == nil {
			if proven++; say && proven <= 5 {
				t.Errorf("seed %d: a false claim is proven, false at %s\n%s", s, at, src)
			}
		} else if !strings.Contains(err.Error(), "assert") && os.Getenv("ORO_CLAIMS_SAY") != "" {
			t.Logf("seed %d: %v\n%s", s, err, src)
		}
	}
	return proven, asked
}

func TestNoFalseClaimIsProven(t *testing.T) {
	n, from := int64(150), time.Now().UnixNano()%1_000_000_000
	if v := os.Getenv("ORO_CLAIMS"); v != "" { // many: ORO_CLAIMS=20000
		n, _ = strconv.ParseInt(v, 10, 64)
	}
	_, asked := accepted(t, from, n, true)
	t.Logf("%d false claims from seed %d", asked, from)
	if asked < int(n)/2 {
		t.Errorf("only %d of %d programs state a false claim", asked, n)
	}
}

// The search finds each of the five that were accepted: these seeds' claims are proven with the fault, and refused without it. Where what a seed draws changes, they are to be found again: each
// fault is met by 6 to 70 of 1,000.
func TestTheSearchFindsAFalseClaim(t *testing.T) {
	for _, c := range []struct {
		what  string
		p     *bool
		seeds []int64
	}{
		{"two elements of a rule are one", &ir.PlantPlacelessIsConstant, []int64{342, 738, 786}},
		{"a spec's equation past its sets", &ir.PlantSpecPastItsSets, []int64{103, 118, 171}},
		{"an arm's claim lost", &eval.PlantArmsClaimsLost, []int64{4, 21, 67}},
		{"an invariant of what is made after its loop", &ir.PlantHeadedOfLater, []int64{388947167}},   // which the search found, one in 21,000
		{"a choice's range said of every index", &ir.PlantChoiceBoundsEverywhere, []int64{672084049}}, // and this, in the check that followed
	} {
		for _, s := range c.seeds {
			*c.p = true
			with, _ := accepted(t, s, 1, false)
			*c.p = false
			if without, _ := accepted(t, s, 1, true); with != 1 || without != 0 {
				t.Errorf("%s: seed %d's false claim is to be proven with the fault, got %d, and refused without, got %d", c.what, s, with, without)
			}
		}
	}
}
