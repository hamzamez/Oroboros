package ir

import (
	"github.com/hamzamez/oroboros/tally"
	"math/big"
	"os"
	"strings"

	"github.com/hamzamez/oroboros/emit"
)

// A DEFINITION WITHOUT SETS IS PROVEN AT ITS CALLS' FACTS (docs/modular-research.md §4). A definition whose header states its sets is proven once at their unknowns and its copies take that (eval/shared.go). Most
// helpers state none, and what they are given the program says: the hull of the facts of its calls' arguments, which the intervals have found before any claim is asked. Proven of every value of the hull, its claims
// are proven at each call.
//
// THE FACTS REST ON CLAIMS NOT YET PROVEN, and it is sound: of a run, take the first claim that is false. Every claim before it held, so what is known of the arguments of the call it is in is true there, so they
// are in the hull, and the claim was proven of every value of the hull.

// Copy is a definition's body at a call, as staged: Of the definition, In the copy its call is in (0 the function itself), Set its arguments' sets as the evaluator writes them, NUL for what the IR is to say, each
// a value of Args, or -1 and the constant of Consts. Set is "" for a call whose arguments cannot be written so.
type Copy struct {
	Of     string
	In     int
	Set    []string
	Args   []V
	Consts []*big.Int
}

// Copies are f's copies, numbered from 1 (Claim.Copy), and ProveAt proves a definition at sets, "" a parameter's own. In memory only.
type Copies struct {
	All     []Copy
	ProveAt func(def string, sets []string) bool
}

// Copies gives the functions b finishes the copies in them: before they are renumbered, since a copy speaks of its arguments by their values.
func (b *Builder) Copies(c *Copies) { b.copies = c }

// PlantCopiesUnrenumbered leaves a copy's arguments at the numbers they were staged with, which are then other values' (TestACopysArgumentsAreItsOwn).
var PlantCopiesUnrenumbered bool

// renumbered is c with its arguments by their new numbers, a new table since a clone of the function shares the old; an argument that is no more is -1 with no constant, of which nothing is known.
func (c *Copies) renumbered(m func(V) (V, bool)) *Copies {
	if c == nil || PlantCopiesUnrenumbered {
		return c
	}
	out := &Copies{ProveAt: c.ProveAt, All: append([]Copy(nil), c.All...)}
	for i := range out.All {
		args := append([]V(nil), out.All[i].Args...)
		for j, v := range args {
			if v < 0 {
				continue
			}
			if w, ok := m(v); ok {
				args[j] = w
			} else {
				args[j] = -1
			}
		}
		out.All[i].Args = args
	}
	return out
}

// PlantHullOfOneCall proves a definition at its first call's facts for all of them, PlantHullUnproven takes its claims whether or not they are proven there, and PlantHullUnasked asks no definition at its calls'
// facts, as before (TestAHelperIsProvenAtItsCalls).
var PlantHullOfOneCall, PlantHullUnproven, PlantHullUnasked bool

// PlantCopyTwice takes a copy's claims where a pass made its code twice (TestACopyMadeTwiceIsNotTaken).
var PlantCopyTwice bool

// CopiesTaken counts the copies whose claims were taken so, for a test.
var CopiesTaken tally.N

// takeCopies takes the claims of each definition proven at the hull of its copies, of f as Decide left it: the outer first, whose proof has the inner's in it.
func takeCopies(tg *emit.Target, f *Func) {
	c := f.copies
	if c == nil || c.ProveAt == nil || PlantHullUnasked || len(f.facts) != f.NV() {
		return
	}
	owed := make([]int, len(c.All)+1) // the claims each copy owes, its inner copies' with them
	// CODE A PASS MADE TWICE has a call's claims twice and other arguments than the copy's in one of the two; a clone shares the claim itself, which shows it
	seen, twice := map[*Claim]bool{}, make([]bool, len(c.All)+1)
	defined := map[V]bool{}
	for _, v := range f.Params {
		defined[v] = true
	}
	f.Walk(func(r *Region) {
		for _, v := range r.Params {
			defined[v] = true
		}
		for _, p := range r.Pis {
			defined[p.V] = true
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				defined[v] = true
			}
			if s.Op == ORequire && s.Claim != nil && !s.Claim.Assumed {
				for k := s.Claim.Copy; k > 0; k = c.All[k-1].In {
					owed[k]++
					twice[k] = twice[k] || seen[s.Claim] && !PlantCopyTwice
				}
				seen[s.Claim] = true
			}
		}
	})
	taken := make([]bool, len(c.All)+1)
	depth := func(k int) (d int) {
		for ; k > 0; k = c.All[k-1].In {
			d++
		}
		return
	}
	type group struct {
		def, key string
		ks       []int
		depth    int
	}
	groups := map[string]*group{}
	var order []*group
	for i := range c.All {
		k := i + 1
		if owed[k] == 0 || c.All[i].Set == nil || twice[k] {
			continue
		}
		key := c.All[i].Of + "\x01" + strings.Join(c.All[i].Set, "\x01") + "\x01" + f.sortsOf(&c.All[i])
		g := groups[key]
		if g == nil {
			g = &group{def: c.All[i].Of, key: key, depth: depth(k)}
			groups[key] = g
			order = append(order, g)
		}
		g.ks, g.depth = append(g.ks, k), min(g.depth, depth(k))
	}
	for d := 1; d <= len(c.All); d++ {
		any := false
		for _, g := range order {
			any = any || g.depth >= d
			if g.depth != d {
				continue
			}
			var ks []int
			for _, k := range g.ks {
				in := false
				for j := k; j > 0; j = c.All[j-1].In {
					in = in || taken[j]
				}
				if !in {
					ks = append(ks, k)
				}
			}
			if len(ks) < 2 {
				continue
			}
			sets, live := f.hull(tg, c, ks, defined)
			if len(live) < 2 || sets == nil {
				continue
			}
			if ok := c.ProveAt(g.def, sets); ok || PlantHullUnproven {
				CopiesTaken.Add(len(live))
				for _, k := range live {
					taken[k] = true
				}
			} else if os.Getenv("ORO_DEF") != "" {
				println("NOT AT ITS CALLS", g.def, strings.Join(sets, ", "))
			}
		}
		if !any {
			break
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != ORequire || s.Claim == nil || s.Claim.Assumed {
				continue
			}
			for k := s.Claim.Copy; k > 0; k = c.All[k-1].In {
				if taken[k] {
					p := *s.Claim
					p.Assumed, p.Theorem = true, true
					s.Claim = &p
					p.End.done() // proven, whether the theorem was proven now or is remembered
					break
				}
			}
		}
	})
}

// sortsOf is what a copy's arguments are, their numbers' ranges apart: the copies of one key have one hull.
func (f *Func) sortsOf(c *Copy) string {
	var out []string
	for j, v := range c.Args {
		switch {
		case v < 0 && c.Consts[j] == nil:
			out = append(out, "?")
		case v < 0:
			out = append(out, "int")
		case int(v) >= len(f.Types):
			out = append(out, "?")
		default:
			out = append(out, kindIn(f.Types[v]))
		}
	}
	return strings.Join(out, "\x02")
}

// kindIn is a type with each range of integers in it their kind.
func kindIn(t string) string {
	for _, pre := range []string{"array ", "buffer "} {
		if strings.HasPrefix(t, pre) {
			return pre + kindIn(t[len(pre):])
		}
	}
	if isZ(t) {
		return "int"
	}
	return t
}

// hull is the sets a definition is proven at for the copies ks, and those of them in code that may run; nil where an argument is of no set the evaluator reads.
func (f *Func) hull(tg *emit.Target, c *Copies, ks []int, defined map[V]bool) (sets []string, live []int) {
	n := len(c.All[ks[0]-1].Args)
	is := make([]iv, n) // an integer's hull, or a table's elements'
	for _, k := range ks {
		at := make([]iv, n)
		dead := false
		for j, v := range c.All[k-1].Args {
			at[j] = ivTop
			switch {
			case v < 0 && c.All[k-1].Consts[j] == nil: // it is no more
			case v < 0:
				if x, ok := fromBig(c.All[k-1].Consts[j]); ok {
					at[j] = iv{lo: x, hi: x}
				}
			case !defined[v]: // nothing reads it
			case isZ(f.Types[v]):
				at[j] = f.facts[v].v
				dead = dead || at[j].bot
			case f.facts[v].hasEl:
				at[j] = f.facts[v].el
			}
		}
		if dead {
			continue
		}
		if live = append(live, k); len(live) == 1 {
			is = at
		} else if !PlantHullOfOneCall {
			for j := range is {
				is[j] = joinIV(is[j], at[j])
			}
		}
	}
	if len(live) == 0 {
		return nil, nil
	}
	one := &c.All[live[0]-1]
	j := 0
	for _, s := range one.Set {
		var b strings.Builder
		for _, r := range s {
			if r != 0 {
				b.WriteRune(r)
				continue
			}
			t := "int"
			if v := one.Args[j]; v >= 0 {
				t = kindIn(f.Types[v])
			} else if one.Consts[j] == nil {
				return nil, nil
			}
			if t == "any" || t == "" || strings.HasPrefix(t, "buffer ") {
				return nil, nil
			}
			// a table of tables' elements are tables, and what is known of them is no number's
			if t == "int" || t == "array int" {
				t = strings.TrimSuffix(t, "int") + ivSet(is[j])
			}
			b.WriteString(t)
			j++
		}
		sets = append(sets, b.String())
	}
	return sets, live
}

// ivSet is an interval as a set's canonical name.
func ivSet(v iv) string {
	if v.bot || v.nlo && v.phi {
		return "int"
	}
	lo, hi := "-inf", "+inf"
	if !v.nlo {
		lo = v.lo.big().String()
	}
	if !v.phi {
		hi = v.hi.big().String()
	}
	return "int " + lo + " " + hi
}
