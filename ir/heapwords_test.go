package ir

import (
	"fmt"
	"math/rand"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// wordsGen writes a program of texts, tables of texts, buffers and maps, and what it answers beside each line: every text a program names may come from a table, a map's keys, a choice of two or a loop, so that who has it is
// a relation of many and not of one.
type wordsGen struct {
	r     *rand.Rand
	lines []string
	n     int
	n0    int64 // the parameter's value
	texts []wordsVar
	tabs  []wordsVar // tables and buffers of three texts
	keys  []wordsVar // keys(m), sorted
	held  bool       // a host may be given a text to keep
	also  []string   // what the definitions that give it one answered
	long  int        // and their sum
}

type wordsVar struct {
	name string
	text string
	els  []string
	buf  bool
}

func (g *wordsGen) fresh(p string) string { g.n++; return p + strconv.Itoa(g.n) }

// text is a text's expression and what it is: a name, an element of a table, or one made there.
func (g *wordsGen) text() (string, string) {
	switch k := g.r.Intn(8); {
	case k < 3 && len(g.texts) > 0:
		v := g.texts[g.r.Intn(len(g.texts))]
		return v.name, v.text
	case k < 6 && len(g.tabs) > 0:
		v := g.tabs[g.r.Intn(len(g.tabs))]
		i := g.r.Intn(3)
		return fmt.Sprintf("%s[%d]", v.name, i), v.els[i]
	case k == 6:
		return fmt.Sprintf("%q", "literal"), "literal"
	}
	c := g.r.Intn(2000)
	return fmt.Sprintf(`"w" ++ decimal(n + %d)`, c), "w" + strconv.FormatInt(g.n0+int64(c), 10)
}

// cond is a condition the compiler cannot decide, and its truth.
func (g *wordsGen) cond() (string, bool) {
	c := g.r.Intn(4)
	return fmt.Sprintf("n > %d", c), g.n0 > int64(c)
}

func (g *wordsGen) say(f string, a ...any) { g.lines = append(g.lines, "    "+fmt.Sprintf(f, a...)) }

func (g *wordsGen) step() {
	of := 9
	if g.held {
		of = 15
	}
	switch g.r.Intn(of) {
	case 9, 10: // a text the host may keep
		a, _ := g.text()
		v := g.fresh("h")
		g.say("%s = %s", v, a)
		g.say("if nulfree(%s) { ignore(held.keep(%s)) } else { () }", v, v)
	case 13, 14: // a table of numbers, given the same way and read after
		t, y, c, k := g.fresh("t"), g.fresh("y"), g.r.Intn(200), g.r.Intn(9)
		g.say("%s = filled(n + %d, %d)", t, 3+k, c)
		g.say("%s = mark(%s, n + %d) + %s[1]", y, t, k, t)
		s := 0
		for i := 0; i < int(g.n0)+3+k; i++ {
			e := c
			if i == 2 {
				e = 7
			}
			s = (s*3 + e) % 1001
		}
		g.also, g.long = append(g.also, y), g.long+s+int(g.n0)+k+c
	case 11, 12: // and one a definition of the program's gives it
		a, x := g.text()
		v, k := g.fresh("y"), g.r.Intn(9)
		g.say("%s = note(%s, n + %d)", v, a, k)
		s := 0
		for i := 0; i < len(x); i++ {
			s = (s*3 + int(x[i])) % 1001
		}
		g.also, g.long = append(g.also, v), g.long+s+int(g.n0)+k
	case 0: // two texts joined end to end
		a, x := g.text()
		b, y := g.text()
		v := g.fresh("s")
		g.say("%s = %s ++ %s", v, a, b)
		g.texts = append(g.texts, wordsVar{name: v, text: x + y})
	case 1, 2: // a choice
		a, x := g.text()
		b, y := g.text()
		c, is := g.cond()
		if !is {
			x = y
		}
		v := g.fresh("s")
		g.say("%s = if %s { %s } else { %s }", v, c, a, b)
		g.texts = append(g.texts, wordsVar{name: v, text: x})
	case 3: // a table
		var es, xs []string
		for k := 0; k < 3; k++ {
			e, x := g.text()
			es, xs = append(es, e), append(xs, x)
		}
		v := g.fresh("t")
		if g.r.Intn(2) == 0 {
			g.say("var %s := array { %s }", v, strings.Join(es, ", "))
			g.tabs = append(g.tabs, wordsVar{name: v, els: xs, buf: true})
			return
		}
		g.say("%s = array { %s }", v, strings.Join(es, ", "))
		g.tabs = append(g.tabs, wordsVar{name: v, els: xs})
	case 4: // a table by its rule
		c := g.r.Intn(500)
		v := g.fresh("t")
		w := wordsVar{name: v}
		for k := 0; k < 3; k++ {
			w.els = append(w.els, "e"+strconv.FormatInt(g.n0+int64(c+k), 10))
		}
		g.say(`%s = array { "e" ++ decimal(n + %d + i) : i ∈ 0..2 }`, v, c)
		g.tabs = append(g.tabs, w)
	case 5: // a store
		for k := range g.tabs {
			if g.tabs[k].buf && g.r.Intn(2) == 0 {
				e, x := g.text()
				i := g.r.Intn(3)
				g.say("%s[%d] := %s", g.tabs[k].name, i, e)
				g.tabs[k].els = slices.Clone(g.tabs[k].els)
				g.tabs[k].els[i] = x
				return
			}
		}
	case 6: // a map's keys
		m, ks := g.fresh("m"), g.fresh("k")
		g.say("var %s := map(8)", m)
		has := map[string]bool{}
		for k := 0; k < 1+g.r.Intn(3); k++ {
			e, x := g.text()
			g.say("%s[%s] := %d", m, e, k)
			has[x] = true
			if g.r.Intn(3) == 0 {
				e, x := g.text()
				g.say("remove(%s, %s)", m, e)
				delete(has, x)
			}
		}
		g.say("%s = keys(%s)", ks, m)
		w := wordsVar{name: ks}
		for x := range has {
			w.els = append(w.els, x)
		}
		sort.Strings(w.els)
		g.keys = append(g.keys, w)
	case 7: // a key of them
		if len(g.keys) > 0 {
			w := g.keys[g.r.Intn(len(g.keys))]
			e, x := g.text()
			i := g.r.Intn(2)
			if i < len(w.els) {
				x = w.els[i]
			}
			v := g.fresh("s")
			g.say("%s = if len(%s) > %d { %s[%d] } else { %s }", v, w.name, i, w.name, i, e)
			g.texts = append(g.texts, wordsVar{name: v, text: x})
		}
	case 8: // a loop that has a text, and gives itself another
		a, x := g.text()
		b, y := g.text()
		v := g.fresh("s")
		if g.r.Intn(2) == 0 {
			g.say("%s = loop i = 0, z = %s { i >= n -> z; else -> again(i + 1, %s) }", v, a, b)
			if g.n0 > 0 {
				x = y
			}
		} else {
			g.say("%s = loop i = 0, z = %s { i >= n -> z; else -> again(i + 1, if i == 1 { %s } else { z ++ \"+\" }) }", v, a, b)
			for i := int64(0); i < g.n0; i++ {
				if i == 1 {
					x = y
				} else {
					x += "+"
				}
			}
		}
		g.texts = append(g.texts, wordsVar{name: v, text: x})
	}
}

// wordsProgram is the program of a seed, and what it answers at n: the lengths of what it named, weighed by their places.
func wordsProgram(seed, n int64) (string, string) { return wordsOf(seed, n, false) }

func wordsOf(seed, n int64, held bool) (string, string) {
	g := &wordsGen{r: rand.New(rand.NewSource(seed)), n0: n, held: held}
	for k := 0; k < 3+int(seed%8); k++ {
		g.step()
	}
	var sum []string
	total := 0
	for k := 0; k < 4; k++ {
		e, x := g.text()
		sum = append(sum, fmt.Sprintf("%d * len(utf8_encode(%s))", k+1, e))
		total += (k + 1) * len(x)
	}
	head := ""
	if held {
		sum, total, head = append(sum, g.also...), total+g.long, heldHead
	}
	return head + "export fn f(n ∈ 0..5) (Int) {\n" + strings.Join(g.lines, "\n") + "\n    " + strings.Join(sum, " + ") + "\n}\n", strconv.Itoa(total)
}

// RANDOM PROGRAMS OF TEXTS, RUN WITH STORAGE: a word read out of a table, a map's keys, one of two, handed round a loop, put in another table. No storage is read once it is given back and none is given back twice. What leaks is
// counted and not refused. ORO_WORDS is how many programs, from ORO_SEED.
func TestTheStorageOfAProgramsWords(t *testing.T) {
	fresh, n := planted.Seed(t)%(1<<40), planted.Sample(24)
	if v, _ := strconv.Atoi(os.Getenv("ORO_WORDS")); v > 0 {
		n = v
	}
	if v, err := strconv.ParseInt(os.Getenv("ORO_SEED"), 10, 64); err == nil {
		fresh = v
	}
	ns := []int64{0, 1, 3, 5}
	var points [][]cval
	for _, x := range ns {
		points = append(points, ints(x))
	}
	runs, leak := 0, 0
	ended := map[string]int{}
	for k := 0; k < n; k++ {
		seed := fresh + int64(k)
		src, _ := wordsProgram(seed, 0)
		o, err := ownedOf(t, program(t, src), points, func(k int) string { _, w := wordsProgram(seed, ns[k]); return w })
		if err != nil {
			t.Errorf("seed %d: %v\n%s", seed, err, src)
			continue
		}
		for _, x := range append(o.faults, o.wrong...) {
			t.Errorf("seed %d: %s\n%s", seed, x, src)
		}
		if len(o.leaks) > 0 {
			leak++
			if os.Getenv("ORO_WORDS") != "" {
				t.Logf("seed %d leaks: %s", seed, o.leaks[0])
			}
		}
		for w, c := range o.ended {
			ended[w] += c
		}
		runs += o.runs
	}
	t.Logf("%d programs from seed %d, %d runs, %d programs leak, ended early %v", n, fresh, runs, leak, ended)
	if runs < 2*n {
		t.Errorf("%d runs of %d programs: the test sees nothing", runs, n)
	}
}

// The search sees the faults of who has a word: each of the three, planted, with W11 unasked, is a use of storage given back or a leak in one of a few fixed programs.
func TestTheRunWithStorageFindsWhoHasAWord(t *testing.T) {
	const two = `export fn f(n ∈ 0..5) (Int) {
    var a := array { "a" ++ decimal(n + i) : i ∈ 0..2 }
    var b := array { "b" ++ decimal(n + i) : i ∈ 0..2 }
    w = if n > 2 { a[1] } else { b[2] }
    x = "x" ++ decimal(n)
    len(utf8_encode(x)) + len(utf8_encode(w))
}
`
	const keyed = `export fn f(n ∈ 0..5) (Int) {
    var m := map(8)
    m["w" ++ decimal(n)] := 1
    ks = keys(m)
    w = if len(ks) > 0 { ks[0] } else { "none" }
    x = "x" ++ decimal(n)
    len(utf8_encode(x)) + len(utf8_encode(w))
}
`
	const looped = `export fn f(n ∈ 0..5) (Int) {
    var m := map(8)
    m["w" ++ decimal(n)] := 1
    ks = keys(m)
    loop k = 0, s = 0 { k >= len(ks) -> s; else -> again(k + 1, s + (case m[ks[k]] { 'some(x) -> x; 'none -> 0 })) }
}
`
	points := [][]cval{ints(1), ints(4)}
	for _, c := range []struct {
		what, src string
		plant     *bool
		fault     bool
	}{
		{"a word of one of two tables", two, &PlantOneOwnerOfAChoice, true},
		{"a key of keys(m)", keyed, &PlantLentIsNotLentOn, true},
		{"keys(m) read through a loop", looped, &PlantLentByTheHolder, false},
	} {
		run := func() ownedRuns {
			o, err := ownedOf(t, program(t, c.src), points, nil)
			if err != nil || o.runs == 0 && len(o.faults) == 0 {
				t.Fatalf("%s: %v, %d runs, %v", c.what, err, o.runs, o.ended)
			}
			return o
		}
		if o := run(); len(o.faults)+len(o.leaks) > 0 {
			t.Errorf("%s: %v %v", c.what, o.faults, o.leaks)
		}
		if !planted.Due(t) {
			continue
		}
		*c.plant, PlantReleasesUnchecked = true, true
		o := run()
		*c.plant, PlantReleasesUnchecked = false, false
		if c.fault && len(o.faults) == 0 || !c.fault && len(o.leaks) == 0 {
			t.Errorf("%s, its fault planted: %d uses of storage given back, %d leaks", c.what, len(o.faults), len(o.leaks))
		}
	}
}
