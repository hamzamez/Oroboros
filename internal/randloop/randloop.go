// Package randloop makes random loops over integers of any size, each with its meaning: for the answers (cmd/build) and for what becomes of the integers' storage (ir's run over a heap).
package randloop

import (
	"fmt"
	"math/big"
	"math/rand"
	"strconv"
	"strings"
)

// RANDOM LOOPS OVER INTEGERS OF ANY SIZE ANSWER WHAT THEY ARE (ir/bigpool.go; pidigits-2026-12-13). On Go an integer's object is written again when it dies, and one written where something still
// reads it is a wrong answer that no type and no proof sees. A program is made at random with its meaning beside it, in integers that are never written: two to four loop variables, what a round computes on
// the way, conditionals, a loop inside, a table that keeps them, and continues that hand them round, twice over or crossed.
type benv struct {
	b map[string]*big.Int
	w map[string]int64
	t []*big.Int
}

type bterm struct {
	text string
	of   func(*benv) *big.Int
}

type bloops struct {
	r    *rand.Rand
	n    int
	bigs []string
	word []string
	tab  bool
}

func (g *bloops) name(p string) string { g.n++; return fmt.Sprintf("%s%d", p, g.n) }

func (g *bloops) term(d int) bterm {
	if d == 0 || g.r.Intn(4) == 0 {
		switch k := g.r.Intn(8); {
		case k < 5:
			v := g.bigs[g.r.Intn(len(g.bigs))]
			return bterm{v, func(e *benv) *big.Int { return e.b[v] }}
		case k < 7:
			v := g.word[g.r.Intn(len(g.word))]
			return bterm{v, func(e *benv) *big.Int { return big.NewInt(e.w[v]) }}
		}
		c := int64(g.r.Intn(12) - 2)
		if c < 0 {
			return bterm{fmt.Sprintf("(0 - %d)", -c), func(*benv) *big.Int { return big.NewInt(c) }}
		}
		return bterm{strconv.FormatInt(c, 10), func(*benv) *big.Int { return big.NewInt(c) }}
	}
	a, b := g.term(d-1), g.term(d-1)
	bin := func(op string, f func(x, y *big.Int) *big.Int) bterm {
		return bterm{"(" + a.text + " " + op + " " + b.text + ")", func(e *benv) *big.Int { return f(a.of(e), b.of(e)) }}
	}
	switch g.r.Intn(9) {
	case 0, 1, 2:
		return bin("+", func(x, y *big.Int) *big.Int { return new(big.Int).Add(x, y) })
	case 3, 4:
		return bin("-", func(x, y *big.Int) *big.Int { return new(big.Int).Sub(x, y) })
	case 5, 6:
		return bin("*", func(x, y *big.Int) *big.Int { return new(big.Int).Mul(x, y) })
	case 7:
		return bterm{"(" + a.text + " / (" + b.text + " * " + b.text + " + 1))", func(e *benv) *big.Int {
			y := b.of(e)
			return new(big.Int).Quo(a.of(e), new(big.Int).Add(new(big.Int).Mul(y, y), big.NewInt(1)))
		}}
	}
	return bterm{"(" + a.text + " % (" + b.text + " * " + b.text + " + 3))", func(e *benv) *big.Int {
		y := b.of(e)
		return new(big.Int).Rem(a.of(e), new(big.Int).Add(new(big.Int).Mul(y, y), big.NewInt(3)))
	}}
}

// held keeps a value to some three hundred digits, so that a product a round does not double it for ever
func (g *bloops) held(t bterm) bterm {
	m := new(big.Int).Exp(big.NewInt(10), big.NewInt(300), nil)
	return bterm{"(" + t.text + " % 10^300)", func(e *benv) *big.Int { return new(big.Int).Rem(t.of(e), m) }}
}

func (g *bloops) cond() (string, func(*benv) bool) {
	a, b := g.term(1), g.term(1)
	if g.r.Intn(2) == 0 {
		return a.text + " < " + b.text, func(e *benv) bool { return a.of(e).Cmp(b.of(e)) < 0 }
	}
	return "(" + a.text + ") % 2 == 0", func(e *benv) bool { return a.of(e).Bit(0) == 0 }
}

// round is a loop's body from here on: some lines, then one continue or two. step answers the next variables' values.
func (g *bloops) round(vars []string, in string, depth int) (text []string, step func(*benv) []*big.Int) {
	bigs := g.bigs
	defer func() { g.bigs = bigs }()
	var do []func(*benv)
	for q := g.r.Intn(4); q > 0; q-- {
		v, t := g.name("x"), g.term(2)
		switch k := g.r.Intn(6); {
		case k < 3:
			text = append(text, in+v+" = "+t.text)
			do = append(do, func(e *benv) { e.b[v] = t.of(e) })
		case k < 4:
			c, is := g.cond()
			u := g.term(1)
			text = append(text, in+v+" = if "+c+" { "+t.text+" } else { "+u.text+" }")
			do = append(do, func(e *benv) {
				if is(e) {
					e.b[v] = t.of(e)
				} else {
					e.b[v] = u.of(e)
				}
			})
		case k < 5 && g.tab:
			text = append(text, in+"p[i] := "+g.held(t).text, in+v+" = p[i / 2]")
			h := g.held(t)
			do = append(do, func(e *benv) { e.t[e.w["i"]] = h.of(e); e.b[v] = e.t[e.w["i"]/2] })
		default: // a loop inside, over some of what there is
			a, z, j := g.name("y"), g.term(1), g.name("j")
			outer, words := g.bigs, g.word
			g.bigs, g.word = append(append([]string(nil), g.bigs...), a), append(append([]string(nil), g.word...), j)
			next := g.held(g.term(2))
			g.bigs, g.word = outer, words
			text = append(text, in+v+" = loop "+j+" = 0, "+a+" = "+z.text+" { "+j+" >= 3 -> "+a+"; else -> again("+j+" + 1, "+next.text+") }")
			do = append(do, func(e *benv) {
				e.b[a] = z.of(e)
				for e.w[j] = 0; e.w[j] < 3; e.w[j]++ {
					e.b[a] = next.of(e)
				}
				e.b[v] = e.b[a]
			})
		}
		g.bigs = append(append([]string(nil), g.bigs...), v)
	}
	again := func() (string, func(*benv) []*big.Int) {
		var ts []bterm
		var xs []string
		for range vars {
			t := g.held(g.term(2))
			if g.r.Intn(3) == 0 { // handed on as it is, perhaps to another, perhaps twice
				t = g.term(0)
			}
			ts, xs = append(ts, t), append(xs, t.text)
		}
		return "again(i + 1, " + strings.Join(xs, ", ") + ")", func(e *benv) []*big.Int {
			out := make([]*big.Int, len(ts))
			for k, t := range ts {
				out[k] = t.of(e)
			}
			return out
		}
	}
	run := func(e *benv) {
		for _, f := range do {
			f(e)
		}
	}
	if depth > 0 && g.r.Intn(2) == 0 {
		c, is := g.cond()
		a, f := g.round(vars, in+"    ", depth-1)
		b, h := g.round(vars, in+"    ", depth-1)
		text = append(append(append(append(append(text, in+"if "+c+" {"), a...), in+"} else {"), b...), in+"}")
		return text, func(e *benv) []*big.Int {
			run(e)
			if is(e) {
				return f(e)
			}
			return h(e)
		}
	}
	a, f := again()
	return append(text, in+a), func(e *benv) []*big.Int { run(e); return f(e) }
}

// Loop is a definition of name over n in 0..12 and k in 1..9, and what it answers at them.
func Loop(seed int64, name string) (string, func(n, k int64) *big.Int) {
	g := &bloops{r: rand.New(rand.NewSource(seed)), word: []string{"k", "i"}}
	g.tab = g.r.Intn(3) == 0
	var vars []string
	var inits []bterm
	for q := g.r.Intn(3) + 2; q > 0; q-- {
		vars = append(vars, g.name("b"))
		c := int64(g.r.Intn(5))
		inits = append(inits, []bterm{{strconv.FormatInt(c, 10), func(*benv) *big.Int { return big.NewInt(c) }}, {"k", func(e *benv) *big.Int { return big.NewInt(e.w["k"]) }},
			{"k * 10^30", func(e *benv) *big.Int {
				return new(big.Int).Mul(big.NewInt(e.w["k"]), new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil))
			}}}[g.r.Intn(3)])
	}
	g.bigs = vars
	head := make([]string, len(vars))
	for q, v := range vars {
		head[q] = v + " = " + inits[q].text
	}
	out := g.term(2)
	body, step := g.round(vars, "            ", 2)
	loop := "    loop i = 0, " + strings.Join(head, ", ") + " {\n        i >= n -> " + out.text + "\n        else -> {\n" + strings.Join(body, "\n") + "\n        }\n    }\n"
	src := "fn " + name + "(n ∈ 0..12, k ∈ 1..9) (Int) {\n" + loop + "}\n"
	if g.tab {
		src = "fn " + name + "(n ∈ 0..12, k ∈ 1..9) (Int) {\n    var p := array { 0 : _ ∈ 0..12 }\n    last =" + strings.TrimPrefix(loop, "   ") + "    last + p[3] - 7 * p[7]\n}\n"
	}
	return src, func(n, k int64) *big.Int {
		e := &benv{b: map[string]*big.Int{}, w: map[string]int64{"k": k}}
		for q := 0; q < 13; q++ {
			e.t = append(e.t, new(big.Int))
		}
		for q, v := range vars {
			e.b[v] = inits[q].of(e)
		}
		for e.w["i"] = 0; e.w["i"] < n; e.w["i"]++ {
			next := step(e)
			for q, v := range vars {
				e.b[v] = next[q]
			}
		}
		r := out.of(e)
		if g.tab {
			r = new(big.Int).Sub(new(big.Int).Add(r, e.t[3]), new(big.Int).Mul(big.NewInt(7), e.t[7]))
		}
		return r
	}
}
