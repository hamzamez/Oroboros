package gen

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// THE LAW (carried-research §5, step 0): whether a program is accepted, and how its values are held, does not change under a change that keeps its meaning. Not under every one, since what two programs mean alike is
// undecided and what is accepted is decided (Rice 1953), but under the equations below, each of which is a theorem of the compiler's design, or owed, and listed as owed with what fails. No oracle of meaning is asked:
// both sides mean one thing by their form, and what is compared is what the compiler says of them.

// held is how a program's integers are held, cheapest first.
type held int

const (
	inWords held = iota
	inTwoWords
	inAnySize
	refused
)

func (h held) String() string {
	return [...]string{"in words", "in two words", "in an integer of any size", "refused"}[h]
}

// heldBy compiles src and says how it holds its integers, the costliest of any.
func heldBy(t *testing.T, target, src string) (held, error) {
	t.Helper()
	h := inWords
	ir.RhoTrace = func(stage string, f *ir.Func) {
		if stage != "pairs" {
			return
		}
		f.Walk(func(r *ir.Region) {
			for i := range r.Stmts {
				if r.Stmts[i].Mode == ir.MDouble {
					h = max(h, inTwoWords)
				}
			}
		})
	}
	defer func() { ir.RhoTrace = nil }()
	// an integer of any size is the compiler's own note, the same on a target with one and on a target that makes it
	notes, err := os.CreateTemp(t.TempDir(), "notes")
	if err != nil {
		t.Fatal(err)
	}
	was := os.Stderr
	os.Stderr = notes
	_, err = surfaceGen(t, target, map[string]string{"p.oro": src})
	os.Stderr = was
	notes.Close()
	if err != nil {
		return refused, err
	}
	if b, _ := os.ReadFile(notes.Name()); strings.Contains(string(b), "in arbitrary precision") {
		h = inAnySize
	}
	return h, nil
}

// lterm is a term of the ring, and what may be done to it.
type lterm struct {
	op   string // "", a leaf
	leaf string
	l, r *lterm
}

func (e *lterm) String() string {
	if e.op == "" {
		return e.leaf
	}
	return "(" + e.l.String() + " " + e.op + " " + e.r.String() + ")"
}

type lawgen struct {
	r    *rand.Rand
	sets map[string]string
	vars []string
}

func (g *lawgen) one(xs ...string) string { return xs[g.r.Intn(len(xs))] }

func (g *lawgen) term(d int) *lterm {
	if d == 0 || g.r.Intn(5) == 0 {
		if g.r.Intn(4) == 0 {
			return &lterm{leaf: g.one("3", "7", "1000", "2^31")}
		}
		return &lterm{leaf: g.one(g.vars...)}
	}
	return &lterm{op: g.one("+", "+", "-", "*"), l: g.term(d - 1), r: g.term(d - 1)}
}

// program is a term and a reader of it.
type lawProgram struct {
	g      *lawgen
	e      *lterm
	reader string // %s the term
	result string
}

func (p *lawProgram) with(body string) string { return p.sets("", body) }

func (p *lawProgram) sets(extra, body string) string {
	var ps []string
	for _, v := range p.g.vars {
		ps = append(ps, v+" ∈ "+p.g.sets[v])
	}
	return "export fn f(" + strings.Join(ps, ", ") + extra + ") (" + p.result + ") { " + body + " }\n"
}

func (p *lawProgram) read(e string) string { return strings.ReplaceAll(p.reader, "%s", e) }

func lawOf(seed int64) *lawProgram {
	g := &lawgen{r: rand.New(rand.NewSource(seed)), vars: []string{"a", "b", "c"}, sets: map[string]string{}}
	for _, v := range g.vars {
		g.sets[v] = g.one("0..2^63-1", "0..2^62", "-2^62..2^62", "0..1000", "1..2^40")
	}
	p := &lawProgram{g: g, e: g.term(g.r.Intn(2) + 2)}
	for p.e.op == "" {
		p.e = g.term(2)
	}
	switch g.r.Intn(5) {
	case 0:
		p.reader, p.result = "%s", "Int"
	case 1:
		p.reader, p.result = "%s / 2^62", "Int"
	case 2:
		p.reader, p.result = "%s % 1000", "-999..999"
	case 3:
		p.reader, p.result = "%s % 1000", "Int"
	default:
		p.reader, p.result = "if %s < 1000 { 1 } else { 2 }", "1..2"
	}
	return p
}

// subterm is one of e's, and e with another in its place.
func (g *lawgen) subterm(e *lterm) (*lterm, func(*lterm) *lterm) {
	if e.op == "" || g.r.Intn(3) == 0 {
		return e, func(x *lterm) *lterm { return x }
	}
	if g.r.Intn(2) == 0 {
		s, put := g.subterm(e.l)
		return s, func(x *lterm) *lterm { return &lterm{op: e.op, l: put(x), r: e.r} }
	}
	s, put := g.subterm(e.r)
	return s, func(x *lterm) *lterm { return &lterm{op: e.op, l: e.l, r: put(x)} }
}

// addends is a sum's terms with their signs.
func addends(e *lterm, sign int, out *[][2]any) {
	switch e.op {
	case "+":
		addends(e.l, sign, out)
		addends(e.r, sign, out)
	case "-":
		addends(e.l, sign, out)
		addends(e.r, -sign, out)
	default:
		*out = append(*out, [2]any{sign, e})
	}
}

// distributed is x·(y + z) and x·y + x·z.
func distributed(p *lawProgram) (string, string) {
	y, z := p.g.term(1), p.g.term(1)
	x := p.g.term(1)
	l := &lterm{op: "*", l: x, r: &lterm{op: "+", l: y, r: z}}
	r := &lterm{op: "+", l: &lterm{op: "*", l: x, r: y}, r: &lterm{op: "*", l: x, r: z}}
	return p.with(p.read(l.String())), p.with(p.read(r.String()))
}

// ofAWord are the laws that are the ring's (ir/demand.go): of a value a word holds they say both are held so, and past one, only that both are accepted or neither.
var ofAWord = map[string]bool{"the order of a sum": true, "a product over a sum, x * (y + z) = x * y + x * z": true}

// laws are the equations: two programs from one seed, the second owed to be held no worse, and, where both is set, the first no worse than it.
var laws = []struct {
	name string
	both bool
	owed string // what is known to fail it, "" where it is a theorem
	pair func(p *lawProgram) (string, string)
}{
	{"a name for a subterm, f(e) = { x = e; f(x) }", true, "", func(p *lawProgram) (string, string) {
		s, put := p.g.subterm(p.e)
		return p.with(p.read(p.e.String())), p.with("x = " + s.String() + "; " + p.read(put(&lterm{leaf: "x"}).String()))
	}},
	// an arm knows more than the value alone, and may hold it cheaper
	{"a choice of one value twice, e = if q { e } else { e }", false, "", func(p *lawProgram) (string, string) {
		s, put := p.g.subterm(p.e)
		x := "x = if a < b { " + s.String() + " } else { " + s.String() + " }; "
		return p.with(p.read(p.e.String())), p.with(x + p.read(put(&lterm{leaf: "x"}).String()))
	}},
	{"a value read where a test has named it", false, "", func(p *lawProgram) (string, string) {
		k := p.g.one("1000", "2^62", "2^40")
		x := "x = " + p.e.String() + "; "
		return p.with(x + p.read("x")), p.with(x + "if x > " + k + " { " + p.read("x") + " } else { 1 }")
	}},
	{"the order of a sum its `where` bounds", true, "", func(p *lawProgram) (string, string) {
		ts := []string{"+a", "+b", "-c"}
		if p.g.r.Intn(2) == 0 {
			ts = append(ts, p.g.one("+", "-")+"d")
		}
		sum := func() string {
			out := ""
			for i, t := range ts {
				switch {
				case i == 0 && t[0] == '+':
					out = t[1:]
				case i == 0:
					out = "0 - " + t[1:]
				default:
					out += " " + t[:1] + " " + t[1:]
				}
			}
			return out
		}
		first := sum()
		p.g.r.Shuffle(len(ts), func(i, j int) { ts[i], ts[j] = ts[j], ts[i] })
		of := func(body string) string {
			return "export fn f(a ∈ 0..2^63-1, b ∈ 0..2^63-1, c ∈ 0..2^63-1, d ∈ 0..2^63-1) (0..1000) where " + first + " <= 1000 && " + first + " >= 0 { " + body + " }\n"
		}
		return of(first), of(sum())
	}},
	{"the order of a sum", true, "", func(p *lawProgram) (string, string) {
		var ts [][2]any
		addends(p.e, 1, &ts)
		p.g.r.Shuffle(len(ts), func(i, j int) { ts[i], ts[j] = ts[j], ts[i] })
		var b strings.Builder
		for i, t := range ts {
			sign := map[bool]string{true: " + ", false: " - "}[t[0].(int) > 0]
			if i == 0 {
				sign = map[bool]string{true: "", false: "0 - "}[t[0].(int) > 0]
			}
			b.WriteString(sign + t[1].(*lterm).String())
		}
		return p.with(p.read(p.e.String())), p.with(p.read("(" + b.String() + ")"))
	}},
	{"a product over a sum, x * (y + z) = x * y + x * z", true, "", distributed},
	{"the same where its value is two words'", true, "", distributed},
	{"a set said of a subterm, e = { x ∈ Int = e; x }", true, "", func(p *lawProgram) (string, string) {
		s, put := p.g.subterm(p.e)
		return p.with(p.read(p.e.String())), p.with("x ∈ Int = " + s.String() + "; " + p.read(put(&lterm{leaf: "x"}).String()))
	}},
	{"a definition for a subterm", true, "", func(p *lawProgram) (string, string) {
		s, put := p.g.subterm(p.e)
		def := "fn g(a ∈ " + p.g.sets["a"] + ", b ∈ " + p.g.sets["b"] + ", c ∈ " + p.g.sets["c"] + ") (Int) { " + s.String() + " }\n"
		return p.with(p.read(p.e.String())), def + p.with(p.read(put(&lterm{leaf: "g(a, b, c)"}).String()))
	}},
	{"a parameter's set made narrower", false, "", func(p *lawProgram) (string, string) {
		l := p.with(p.read(p.e.String()))
		v := p.g.one(p.g.vars...)
		p.g.sets[v] = map[string]string{"0..2^63-1": "0..2^50", "0..2^62": "5..2^61", "-2^62..2^62": "-2^40..0", "0..1000": "3..3", "1..2^40": "2..2^20"}[p.g.sets[v]]
		return l, p.with(p.read(p.e.String()))
	}},
	// WHERE A RESIDUE IS TAKEN IS NO MATTER (ADR 0257): of a part of a term the ring reads, and of a loop's variable, every round or at the end
	{"a residue taken on the way, e mod 2^32 = e[s := s mod 2^64] mod 2^32", true, "", func(p *lawProgram) (string, string) {
		p.reader, p.result = "%s mod 2^32", "0..2^32-1"
		s, put := p.g.subterm(p.e)
		return p.with(p.read(p.e.String())), p.with(p.read(put(&lterm{leaf: "(" + s.String() + " mod 2^64)"}).String()))
	}},
	{"a residue taken every round, or at the loop's end", true, "", func(p *lawProgram) (string, string) {
		return p.loop(p.g.one("x mod 2^32", "(x & 4095)"))
	}},
	{"the same, its end shifted down", true, "a quotient by 2^c that fits a word is whole, and asks c bits more than its word of what it is of, whatever is asked of it", func(p *lawProgram) (string, string) {
		return p.loop("(x >> 9) mod 2^32")
	}},
	{"what is asserted of it first", false, "", func(p *lawProgram) (string, string) {
		x := p.e.String()
		return p.with(p.read(x)), p.with("assert " + x + " == " + x + "; " + p.read(x))
	}},
}

// loop is a loop of a term, read at its end by at, and the same with the term's residue taken each round.
func (p *lawProgram) loop(at string) (string, string) {
	p.result = "0..2^32-1"
	p.g.vars = append(p.g.vars, "x")
	e := p.g.term(p.g.r.Intn(2) + 2).String()
	p.g.vars = p.g.vars[:3]
	loop := func(e string) string {
		return p.with("loop x = a, i = 0 { i >= 5 -> " + at + "; else -> again(" + e + ", i + 1) }")
	}
	return loop(e), loop(e + " mod 2^64")
}

// lawWitness are seeds whose programs fail an owed law. Where what a seed draws changes, they are found again by ORO_LAWS=200.
var lawWitness = map[string][]int64{"the same, its end shifted down": {2, 13}}

// lawFailures are the seeds at which a law fails on target, and how many were asked.
func lawFailures(t *testing.T, k int, target string, from, n int64) (bad []string, asked int) {
	t.Helper()
	for s := from; s < from+n; s++ {
		p := lawOf(s)
		a, b := laws[k].pair(p)
		ha, ea := heldBy(t, target, a)
		hb, eb := heldBy(t, target, b)
		asked++
		// A VALUE BETWEEN THE WORDS HANDED OUT AS AN `Int` is an integer of any size there, made of the word's at the end or computed as one, as its last operation is: the same answer at another cost, owed (not-built.md)
		if p.reader == "%s" && ha != refused && hb != refused {
			continue
		}
		if ofAWord[laws[k].name] && ha != inWords && hb != inWords && ha != refused && hb != refused {
			continue
		}
		if hb > ha || laws[k].both && ha > hb {
			why := ea
			if hb > ha {
				why = eb
			}
			m := ""
			if why != nil {
				m = strings.SplitN(why.Error(), "\n", 2)[0]
			}
			bad = append(bad, fmt.Sprintf("seed %d: %v, and %v\n  %s  %s  %.160s", s, ha, hb, a, b, m))
		}
	}
	return bad, asked
}

// Each law that is a theorem holds of every program asked, and each that is owed fails where it is said to: the day one does not, the thing is built, its `owed` is struck, and it is a theorem.
func TestAChangeThatKeepsTheMeaningKeepsTheVerdict(t *testing.T) {
	n, fresh := int64(planted.Sample(8)), planted.Seed(t)%(1<<40)
	if v := os.Getenv("ORO_LAWS"); v != "" { // a measurement: ORO_LAWS=200
		n, _ = strconv.ParseInt(v, 10, 64)
	}
	if v := os.Getenv("ORO_SEED"); v != "" {
		fresh, _ = strconv.ParseInt(v, 10, 64)
	}
	for k, l := range laws {
		for _, target := range []string{"go", "windows"} {
			var bad []string
			asked := n
			if l.owed == "" {
				bad, _ = lawFailures(t, k, target, fresh, n)
			} else { // the seeds that show it, always: a law owed may hold of any number of others
				asked = 0
				if os.Getenv("ORO_LAWS") != "" {
					bad, _ = lawFailures(t, k, target, 0, n)
					asked = n
				}
				for _, s := range lawWitness[l.name] {
					b, _ := lawFailures(t, k, target, s, 1)
					if testing.Verbose() {
						t.Log(b)
					}
					bad, asked = append(bad, b...), asked+1
				}
			}
			t.Logf("%-58s %-8s %3d of %d fail", l.name, target, len(bad), asked)
			switch {
			case l.owed == "":
				for i, b := range bad {
					if i < 3 {
						t.Errorf("%s, on %s:\n%s", l.name, target, b)
					}
				}
			case len(bad) == 0:
				t.Errorf("%s holds of %d programs on %s, and is said to be owed (%s): it is built, so say it is a theorem", l.name, asked, target, l.owed)
			}
		}
	}
}
