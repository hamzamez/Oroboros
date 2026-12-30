package presburger

import (
	"math/big"
	"sort"
)

// A REFUTATION FROM THE FACTS A COUNTEREXAMPLE BREAKS. A quantified hypothesis instantiated at every term there is gives hundreds of facts, of which a
// proof uses a dozen. So the first fact, the claim's negation, is asked alone; the values that satisfy what has been asked are tried on the rest, and
// the facts they break are asked with it, until nothing satisfies them, which refutes the whole, or the values satisfy every fact, which refutes
// nothing. It is the choice of instances by a model (Ge and de Moura 2009) of hypotheses made already, and McMillan's lazy abstraction's
// reason: what is left out only weakens what is known, so a refutation without it is one with it.

// LazyRounds is how many counterexamples are asked for, and LazyTaken how many facts each brings at most: a few at a time first, and where the
// search they make is past its budget, fewer, which makes another.
var LazyRounds, LazyTaken = 60, []int{8, 3, 1}

// LazyWork is the work one question's searches may do, all of them: the cells their pivots write and the facts their choices read again. Each search had an end of its own and there are hundreds, so a false claim of four lines, with 29,395 facts of one table's reads, took 292 million and minutes, and was
// refused all the same. Of 3,103 questions of the corpus the most that ended in a proof did 20 million (guardbounds-2026-12-30).
var LazyWork = 80_000_000

// PlantLazyUncounted ends each search by its own budget alone (TestAQuestionsSearchesHaveOneBudget).
var PlantLazyUncounted bool

// model is values found to satisfy some formulas.
type model struct {
	ints  map[string]*big.Rat
	props map[string]bool
}

// Lazily decides that fs has no model, fs[0] among what is asked from the start, or does not know; last says that no other attempt follows, so fewer
// facts at a time are tried too.
func (c *Context) Lazily(fs []*Formula, last bool) Result {
	if len(fs) == 0 {
		return Unknown
	}
	c.left, c.counted = LazyWork, !PlantLazyUncounted
	defer func() { c.counted = false }()
	for _, n := range LazyTaken {
		switch r, all := c.lazily(fs, n); {
		case r == Unsat:
			return Unsat
		case all, !last: // the values satisfy every fact there is, or another attempt follows this one
			return Unknown
		}
	}
	return Unknown
}

// lazily takes most facts at each counterexample; all says that the last satisfied them all.
func (c *Context) lazily(fs []*Formula, most int) (r Result, all bool) {
	size := make([]int, len(fs))
	for i, f := range fs {
		size[i] = weight(f)
	}
	vars := make([][]string, len(fs))
	for i, f := range fs {
		for v := range f.Free() {
			vars[i] = append(vars[i], v)
		}
	}
	in := make([]bool, len(fs))
	in[0] = true
	asked := []*Formula{fs[0]}
	for n := 0; n < LazyRounds*2; n++ {
		c.found = nil
		c.want = true
		r := c.Quick(asked)
		c.want = false
		if r == Unsat {
			return Unsat, false
		}
		m := c.found
		if m == nil { // past a budget: no values to try
			return Unknown, false
		}
		var broken []int
		c.left -= len(fs)
		for i, f := range fs {
			if v, known := m.holds(f); !in[i] && known && !v {
				broken = append(broken, i)
			}
		}
		if len(broken) == 0 {
			return Unknown, true
		}
		// what speaks of the values there are before what would bring new ones in, and the smaller before the larger
		far := map[int]int{}
		for _, i := range broken {
			far[i] = m.unspoken(vars[i])
		}
		sort.SliceStable(broken, func(i, j int) bool {
			a, b := broken[i], broken[j]
			return far[a] < far[b] || far[a] == far[b] && size[a] < size[b]
		})
		// more as more are asked, so the rounds are few where many facts are needed: each asks everything again
		if n := max(most, len(asked)*most/32); len(broken) > n {
			broken = broken[:n]
		}
		for _, i := range broken {
			in[i] = true
			asked = append(asked, fs[i])
		}
	}
	return Unknown, false
}

// unspoken is how many of some variables the values do not speak of.
func (m *model) unspoken(vs []string) int {
	n := 0
	for _, x := range vs {
		if _, ok := m.ints[x]; !ok {
			n++
		}
	}
	return n
}

// weight is a formula's atoms.
func weight(f *Formula) int {
	n := 1
	for _, x := range f.Xs {
		n += weight(x)
	}
	return n
}

// holds is what the values say of a formula; not known where it quantifies. A variable they do not speak of is 0, and a proposition false.
func (m *model) holds(f *Formula) (v, known bool) {
	at := func(t Lin) *big.Rat {
		out := new(big.Rat).SetInt(KOf(t))
		for _, xc := range t.Terms() {
			x, k := xc.X, xc.C
			if y, ok := m.ints[x]; ok {
				out.Add(out, new(big.Rat).Mul(new(big.Rat).SetInt(k.Big()), y))
			}
		}
		return out
	}
	switch f.Kind {
	case FGe:
		return at(f.T).Sign() >= 0, true
	case FEq:
		return at(f.T).Sign() == 0, true
	case FDiv:
		x := at(f.T)
		return x.IsInt() && new(big.Int).Mod(x.Num(), big.NewInt(f.D)).Sign() == 0, true
	case FProp:
		return m.props[f.Name], true
	case FNot:
		v, known = m.holds(f.Xs[0])
		return !v, known
	case FAnd, FOr:
		all := true
		for _, x := range f.Xs {
			v, k := m.holds(x)
			if k && v == (f.Kind == FOr) {
				return v, true
			}
			all = all && k
		}
		return f.Kind == FAnd, all
	}
	return false, false
}

// Model is a model of fs that the quick decision finds, each variable's integer and each proposition's truth, where it finds one
// whole (Quick's Sat: integers, every formula read); nil otherwise. Each formula is asked of the values again before they are
// answered, so what is answered satisfies all of fs (refusal-model-2026-12-17).
// choices bounds the search as Within does, 0 none: a refusal's values are worth what a refusal's question costs, no more.
func (c *Context) Model(fs []*Formula, choices int) (ints map[string]*big.Int, props map[string]bool) {
	c.found = nil
	c.want = true
	c.most = choices
	r := c.Quick(fs)
	c.most = 0
	c.want = false
	m := c.found
	c.found = nil
	if r != Sat || m == nil {
		return nil, nil
	}
	for _, f := range fs {
		if v, known := m.holds(f); !known || !v {
			return nil, nil
		}
	}
	ints = map[string]*big.Int{}
	for x, v := range m.ints {
		if !v.IsInt() {
			return nil, nil
		}
		ints[x] = new(big.Int).Set(v.Num())
	}
	return ints, m.props
}
