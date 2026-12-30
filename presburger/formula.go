package presburger

// FORMULAS OF PRESBURGER ARITHMETIC, AND THEIR VALIDITY (ADR 0145, logic-research §3–§4.1).
//
// A Formula is built from linear atoms over ℤ, t ≥ 0, t = 0 and d | t (d a
// positive constant), propositional atoms (a Boolean the procedures do not
// interpret), the connectives ¬ ∧ ∨ and the quantifiers ∃ and ∀ over ℤ.
//
// VALIDITY IS UNSATISFIABILITY OF THE NEGATION: hyps ⊢ goal iff hyps ∧ ¬goal
// has no model. The negation is put in negation normal form, and then the
// quantifiers are taken by polarity:
//   - AN ∃ NOT UNDER A ∀ is Skolemized: renamed fresh and dropped, its variable
//     free (Theorem S: Γ ∧ ∃x. ψ(x) is satisfiable iff Γ ∧ ψ(c) is, c fresh);
//   - EVERY OTHER QUANTIFIER is eliminated by Cooper's algorithm ("Theorem
//     proving in arithmetic without multiplication", 1972), ∀x. φ as ¬∃x. ¬φ,
//     innermost first, each giving a quantifier-free formula equivalent over ℤ.
//
// The quantifier-free result is searched, a disjunction a choice and what follows from a choice taken first, and each
// conjunct of it decided by the Omega test (Satisfiable): d | t is t = d·q, and its
// negation t = d·q + m with 1 ≤ m ≤ d − 1, q and m fresh. A propositional atom
// is consistent unless the conjunct holds it and its negation.
//
// Unknown (an overflow, a budget) is never valid: a claim is proven or the
// program is refused.

import (
	"fmt"
	"github.com/hamzamez/oroboros/tally"
	"math"
	"math/big"
	"math/bits"
	"sort"
	"strings"
	"sync"
)

// Lin is the linear term Σ cₓ·x + k: AN ELEMENT OF THE FREE ℤ-MODULE over the variables, with a constant.
//
// ITS CANONICAL FORM is the vector of its nonzero coordinates, sorted by variable (linforms-2026-12-16): the module's sum is
// a merge of two such vectors, one allocation of the result's size, and two equal terms are equal vectors. It was a map and
// a big integer, and every sum allocated a map and two big integers: most of the prover's allocation, which made the
// collector half a test's CPU. A term is never written in place, so its vector is shared by its copies.
//
// THE CONSTANT IS AN INTEGER, NOT A WORD: the procedures decide arithmetic over ℤ, and a program's facts carry the word's
// own ends, ±2⁶³, which one negation or one combination by a coefficient 2 takes past int64. Held as a word, the midpoint's
// lo + (hi − lo)/2 ≤ hi over full words overflowed and was "unknown", so refused (the book's finding 108). It is a Z, a word
// where it fits one, and of any size past it. A COEFFICIENT IS ONE TOO (z.go): a step of long division, r·2⁶⁴ + d, is a term.
type Lin struct {
	ts []Term // sorted by X, no C zero; never written in place
	k  Z
}

// Term is c·x, one coordinate of a linear form.
type Term struct {
	X string
	C Z
}

// Const is the constant term k.
func Const(k int64) Lin { return Lin{k: kWord(k)} }

// ConstZ is Const of an integer of any size.
func ConstZ(k Z) Lin { return Const(1).Times(k) }

// ConstBig is the constant term k, an integer of any size.
func ConstBig(k *big.Int) Lin { return Lin{k: kBig(new(big.Int).Set(k))} }

// Var is the term x.
func Var(x string) Lin { return Lin{ts: []Term{{x, zOne}}} }

// Terms are a's coordinates, sorted by variable: read, never written.
func (a Lin) Terms() []Term { return a.ts }

// Len is how many variables a has.
func (a Lin) Len() int { return len(a.ts) }

// at is where x is in a's vector, or where it would go.
func (a Lin) at(x string) (int, bool) {
	i := sort.Search(len(a.ts), func(i int) bool { return a.ts[i].X >= x })
	return i, i < len(a.ts) && a.ts[i].X == x
}

// Coef is x's coefficient in a, 0 where x is not in it.
func (a Lin) Coef(x string) Z {
	if i, ok := a.at(x); ok {
		return a.ts[i].C
	}
	return Z{}
}

// Has is x's coefficient and whether x is in a.
func (a Lin) Has(x string) (Z, bool) {
	if i, ok := a.at(x); ok {
		return a.ts[i].C, true
	}
	return Z{}, false
}

// Konst is a's constant.
func (a Lin) Konst() Z { return a.k }

// KOf is a term's constant as an integer.
func KOf(a Lin) *big.Int { return a.k.Big() }

// Add is a + b·s, checked.
func (a Lin) Add(b Lin, s int64) Lin { return a.Plus(b, ZOf(s)) }

// Plus is a + b·s, s any integer: the two vectors merged.
func (a Lin) Plus(b Lin, s Z) Lin {
	c := Lin{k: kAdd(a.k, kMul(b.k, s))}
	if PlantConstantWord && c.k.b != nil {
		panic(errOverflow)
	}
	if s.Zero() || len(b.ts) == 0 {
		c.ts = a.ts
		return c
	}
	out := make([]Term, 0, len(a.ts)+len(b.ts))
	i, j := 0, 0
	for i < len(a.ts) || j < len(b.ts) {
		switch {
		case j >= len(b.ts) || i < len(a.ts) && a.ts[i].X < b.ts[j].X:
			out = append(out, a.ts[i])
			i++
		case i >= len(a.ts) || b.ts[j].X < a.ts[i].X:
			out = append(out, Term{b.ts[j].X, b.ts[j].C.Mul(s)})
			j++
		default:
			if e := a.ts[i].C.Add(b.ts[j].C.Mul(s)); !e.Zero() {
				out = append(out, Term{a.ts[i].X, e})
			}
			i++
			j++
		}
	}
	if len(out) == 0 {
		out = nil
	}
	c.ts = out
	return c
}

// PlantConstantWord holds a term's constant in int64 again, an overflow
// "unknown": the midpoint over full words is then refused
// (TestAConstantPastTheWordIsAnInteger).
var PlantConstantWord bool

// Scale is s·a, checked.
func (a Lin) Scale(s int64) Lin { return Const(0).Add(a, s) }

// Times is s·a, s any integer.
func (a Lin) Times(s Z) Lin { return Const(0).Plus(a, s) }

// Without is a with x's coordinate 0: its projection away from x.
func (a Lin) Without(x string) Lin {
	i, ok := a.at(x)
	if !ok {
		return a
	}
	ts := make([]Term, 0, len(a.ts)-1)
	ts = append(append(ts, a.ts[:i]...), a.ts[i+1:]...)
	if len(ts) == 0 {
		ts = nil
	}
	return Lin{ts: ts, k: a.k}
}

// With is a with x's coefficient c.
func (a Lin) With(x string, c Z) Lin {
	b := a.Without(x)
	if c.Zero() {
		return b
	}
	i, _ := b.at(x)
	ts := make([]Term, 0, len(b.ts)+1)
	ts = append(append(append(ts, b.ts[:i]...), Term{x, c}), b.ts[i:]...)
	return Lin{ts: ts, k: a.k}
}

// Rename is a with x read as y: x's coefficient added to y's.
func (a Lin) Rename(x, y string) Lin {
	c, ok := a.Has(x)
	if !ok || x == y {
		return a
	}
	b := a.Without(x)
	return b.With(y, b.Coef(y).Add(c))
}

func (a Lin) String() string {
	parts := make([]string, 0, len(a.ts)+1)
	for _, t := range a.ts {
		parts = append(parts, t.C.String()+"·"+t.X)
	}
	parts = append(parts, a.k.String())
	return strings.Join(parts, " + ")
}

// THE CONSTANT'S ARITHMETIC is ℤ's, with no bound: a word's where the result is one, and a big integer's past it (a
// coefficient's past 2^4096 is an overflow, z.go; a constant never was).
func kWord(n int64) Z {
	if n == math.MinInt64 {
		return Z{b: big.NewInt(n)}
	}
	return Z{n: n}
}

func kBig(b *big.Int) Z {
	if b.IsInt64() && b.Int64() != math.MinInt64 {
		return Z{n: b.Int64()}
	}
	return Z{b: b}
}

func kAdd(a, b Z) Z {
	if a.b == nil && b.b == nil {
		r := a.n + b.n
		// a signed overflow is two operands of one sign and a result of the other; MinInt64 is no word of Z's (z.go)
		if !((a.n >= 0) == (b.n >= 0) && (r >= 0) != (a.n >= 0)) && r != math.MinInt64 {
			return Z{n: r}
		}
	}
	return kBig(new(big.Int).Add(a.Big(), b.Big()))
}

func kMul(a, s Z) Z {
	if a.b == nil && s.b == nil {
		if a.n == 0 || s.n == 0 {
			return Z{}
		}
		hi, lo := bits.Mul64(abs64(a.n), abs64(s.n))
		if hi == 0 && lo < 1<<63 {
			r := int64(lo)
			if (a.n < 0) != (s.n < 0) {
				r = -r
			}
			return Z{n: r}
		}
	}
	return kBig(new(big.Int).Mul(a.Big(), s.Big()))
}

// Kind is a formula's former.
type Kind int

const (
	FTrue Kind = iota
	FFalse
	FGe    // T ≥ 0
	FEq    // T = 0
	FDiv   // D | T
	FNDiv  // ¬(D | T), in negation normal form only
	FProp  // a propositional atom, Name
	FNProp // its negation, in negation normal form only
	FNot
	FAnd
	FOr
	FExists // ∃ Var ∈ ℤ : Xs[0]
	FForall // ∀ Var ∈ ℤ : Xs[0]
)

// Formula is a formula of Presburger arithmetic with propositional atoms.
type Formula struct {
	Kind Kind
	T    Lin
	D    int64
	Name string
	Var  string
	Xs   []*Formula
}

var (
	True  = &Formula{Kind: FTrue}
	False = &Formula{Kind: FFalse}
)

// Terms is f with each atom's term replaced by what to says, false where f is of more than atoms and connectives.
func (f *Formula) Terms(to func(Lin) (Lin, bool)) (*Formula, bool) {
	g := *f
	ok := true
	switch f.Kind {
	case FTrue, FFalse:
	case FGe, FEq, FDiv:
		g.T, ok = to(f.T)
	case FNot, FAnd, FOr:
		g.Xs = make([]*Formula, len(f.Xs))
		for i := range f.Xs {
			if g.Xs[i], ok = f.Xs[i].Terms(to); !ok {
				break
			}
		}
	default:
		ok = false
	}
	return &g, ok
}

// Ge is t ≥ 0.
func Ge(t Lin) *Formula { return &Formula{Kind: FGe, T: t} }

// Eq is t = 0.
func EqF(t Lin) *Formula { return &Formula{Kind: FEq, T: t} }

// Div is d | t, d ≥ 1.
func Div(d int64, t Lin) *Formula { return &Formula{Kind: FDiv, D: d, T: t} }

// Prop is the propositional atom n.
func Prop(n string) *Formula { return &Formula{Kind: FProp, Name: n} }

// Not is ¬f.
func Not(f *Formula) *Formula { return &Formula{Kind: FNot, Xs: []*Formula{f}} }

// And is the conjunction of fs, ⊤ when there are none.
func And(fs ...*Formula) *Formula { return &Formula{Kind: FAnd, Xs: fs} }

// Or is the disjunction of fs, ⊥ when there are none.
func Or(fs ...*Formula) *Formula { return &Formula{Kind: FOr, Xs: fs} }

// Exists is ∃x ∈ ℤ : f.
func Exists(x string, f *Formula) *Formula { return &Formula{Kind: FExists, Var: x, Xs: []*Formula{f}} }

// Forall is ∀x ∈ ℤ : f.
func Forall(x string, f *Formula) *Formula { return &Formula{Kind: FForall, Var: x, Xs: []*Formula{f}} }

// Implies is ¬a ∨ b.
func Implies(a, b *Formula) *Formula { return Or(Not(a), b) }

// Iff is (¬a ∨ b) ∧ (a ∨ ¬b).
func Iff(a, b *Formula) *Formula { return And(Or(Not(a), b), Or(a, Not(b))) }

// Valid decides hyps ⊢ goal over ℤ: Unsat when it is valid (no model of hyps ∧
// ¬goal), Sat when a countermodel exists, Unknown when the work overflowed or
// ran past its budget.
func Valid(hyps []*Formula, goal *Formula) Result {
	if PlantRelevanceOff {
		return Satisfies(And(append(append([]*Formula(nil), hyps...), Not(goal))...))
	}
	return SatisfiesAll(append(append([]*Formula(nil), hyps...), Not(goal)))
}

// ExactN counts the questions given to the exact decision, as QuickN the quick one's.
var ExactN tally.N

// SatisfiesAll decides whether the conjunction of fs has a model, FACTOR BY
// FACTOR: fs split into the classes of the relation "shares a free symbol"
// (a variable or a propositional atom), transitively closed, and the factors
// have pairwise disjoint symbols, so models of each combine into one of the
// whole: ∧ fs is satisfiable iff every factor is. So Unsat if one factor is,
// Sat if all are, Unknown otherwise; the factor holding the last formula,
// Valid's negated goal, is decided first. A closed ∀ an earlier `assert`
// proved is then a factor of its own, decided alone, where it was one more
// block of Cooper's elimination beside the goal's: a valid goal was refused,
// past the budget, once a true hypothesis joined it, and a false one took the
// budget's whole time to refuse.
func SatisfiesAll(fs []*Formula) Result { return SatisfiesUntil(fs, nil) }

// SatisfiesUntil is SatisfiesAll, long called at each step of its search: who asks may end it by a panic of its own.
func SatisfiesUntil(fs []*Formula, long func()) Result {
	ExactN.Inc()
	if len(fs) == 0 {
		return Sat
	}
	syms := make([]map[string]bool, len(fs))
	for i, f := range fs {
		syms[i] = map[string]bool{}
		f.free(map[string]bool{}, syms[i])
	}
	// the classes, by union–find over the formulas
	parent := make([]int, len(fs))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	owner := map[string]int{}
	for i := range fs {
		for s := range syms[i] {
			if j, ok := owner[s]; ok {
				parent[find(i)] = find(j)
			} else {
				owner[s] = i
			}
		}
	}
	classes := map[int][]*Formula{}
	var order []int
	last := find(len(fs) - 1)
	order = append(order, last)
	for i, f := range fs {
		r := find(i)
		if _, ok := classes[r]; !ok && r != last {
			order = append(order, r)
		}
		classes[r] = append(classes[r], f)
	}
	closed := map[int]bool{}
	for i := range fs {
		if r := find(i); len(syms[i]) > 0 {
			closed[r] = false
		} else if _, seen := closed[r]; !seen {
			closed[r] = true
		}
	}
	unknown := false
	for _, r := range order {
		res := Unknown
		if closed[r] && r != last {
			// A FACTOR WITH NO FREE SYMBOL IS A SENTENCE, true or false in ℤ,
			// so it has a model iff its negation has none: a hypotheses'
			// factor, ∀s assumed, is decided through ¬C, whose ∃s are
			// Skolemized, where C's ∀s would each be eliminated by Cooper's
			// algorithm. The goal's factor, ¬φ, is in that direction already. Exact, and only a cost: no
			// verdict of a program accepted rests on it (no false sentence is
			// in its Γ), so it has no planted fault; a refused program's later
			// claims, decided with the false one in Γ, took 26 s and take 5
			switch closedVerdict(Not(And(classes[r]...))) {
			case Unsat:
				res = Sat
			case Sat:
				res = Unsat
			}
		} else {
			res = satisfies(And(classes[r]...), long)
		}
		switch res {
		case Unsat:
			return Unsat
		case Unknown:
			unknown = true
		}
	}
	if unknown {
		return Unknown
	}
	return Sat
}

// closedVerdict is Satisfies of a sentence, memoized by its text: a sentence's verdict is a function of the sentence
// alone, so a closed hypothesis every claim of a program carries (a table's elements, a remainder's bounds) is decided once a
// process, where it was decided again at every claim and try (golibcbc-2026-12-09). PlantClosedUnmemoized decides it each
// time, as before.
func closedVerdict(f *Formula) Result {
	if PlantClosedUnmemoized {
		return Satisfies(f)
	}
	key := f.String()
	if r, ok := closedMemo.Load(key); ok {
		return r.(Result)
	}
	r := Satisfies(f)
	closedMemo.Store(key, r)
	return r
}

var closedMemo sync.Map

// PlantClosedUnmemoized decides a closed factor at every question (TestAClosedFactorIsDecidedOnce).
var PlantClosedUnmemoized bool

// PlantDisequalityOpaque reads ¬(T = 0) as nothing known, not T > 0 ∨ T < 0 (emit's
// TestTheLanguagesNotEqualIsADisequality).
var PlantDisequalityOpaque bool

// PlantRelevanceOff decides the conjunction whole: an assertion's ∀ after an
// earlier one is refused again (TestAProvenAssertionCostsNothing).
var PlantRelevanceOff bool

// free adds f's free symbols to out: each variable with a coefficient, not
// bound by a quantifier around it, and each propositional atom, "?" before
// its name.
func (f *Formula) free(bound, out map[string]bool) {
	switch f.Kind {
	case FGe, FEq, FDiv, FNDiv:
		for _, xc := range f.T.Terms() {
			x, c := xc.X, xc.C
			if !c.Zero() && !bound[x] {
				out[x] = true
			}
		}
	case FProp, FNProp:
		out["?"+f.Name] = true
	case FExists, FForall:
		was := bound[f.Var]
		bound[f.Var] = true
		for _, x := range f.Xs {
			x.free(bound, out)
		}
		bound[f.Var] = was
	default:
		for _, x := range f.Xs {
			x.free(bound, out)
		}
	}
}

// PlantSkolemShared names every Skolem constant alike, so two existentials
// share one witness: a ∀ goal over two quantifiers is then believed from one
// instance (TestAFormulaIsDecidedByPolarity must catch it).
var PlantSkolemShared bool

// PlantCooperNoBounds drops the lower-bound instances from Cooper's
// elimination, keeping only φ at −∞: ∃x. x = c is then false.
var PlantCooperNoBounds bool

// Satisfies decides whether f has a model over ℤ.
func Satisfies(f *Formula) (r Result) { return satisfies(f, nil) }

func satisfies(f *Formula, long func()) (r Result) {
	defer func() {
		if e := recover(); e != nil {
			if e == errOverflow || e == errBudget {
				r = Unknown
				return
			}
			panic(e)
		}
	}()
	d := &decider{work: &pool{steps: DecisionBudget, rows: RowBudget, long: long}}
	g := d.nnf(f, false)
	g = d.skolem(g)
	g = d.qe(g)
	return d.search([]*Formula{simplify(g)}, nil)
}

// literals is f as a conjunction of literals, a literal alone a conjunction of
// one; false when f holds a disjunction or a quantifier.
func literals(f *Formula) ([]*Formula, bool) {
	if literal(f) {
		return []*Formula{f}, true
	}
	if f.Kind != FAnd {
		return nil, false
	}
	var out []*Formula
	for _, x := range f.Xs {
		ls, ok := literals(x)
		if !ok {
			return nil, false
		}
		out = append(out, ls...)
	}
	return out, true
}

// literal reports an atom or a negated one.
func literal(f *Formula) bool {
	switch f.Kind {
	case FGe, FEq, FDiv, FNDiv, FProp, FNProp:
		return true
	}
	return false
}

// search decides a quantifier-free NNF formula by case splitting with pruning,
// DPLL's search without its learning (Davis, Logemann and Loveland 1962): the
// pending formulas are taken apart, conjunctions and literals before any
// disjunction, each literal added to the branch's conjunction, and the branch
// cut the moment the Omega test finds that conjunction unsatisfiable. A
// disjunction is tried disjunct by disjunct. Sat when a branch closes with no
// pending formula and its conjunction satisfiable.
func (d *decider) search(pending []*Formula, lits []*Formula) Result {
	for {
		d.tick()
		// ABSORB conjunctions and literals, which never branch, each literal
		// checked as it joins, so a contradiction closes the branch at once
		for {
			i := -1
			for j, f := range pending {
				if f.Kind != FOr {
					i = j
					break
				}
			}
			if i < 0 {
				break
			}
			f := pending[i]
			pending = append(append([]*Formula(nil), pending[:i]...), pending[i+1:]...)
			switch f.Kind {
			case FTrue:
			case FFalse:
				return Unsat
			case FAnd:
				pending = append(pending, f.Xs...)
			default:
				if r := d.satWith(lits, []*Formula{f}); r != Sat {
					return r
				}
				lits = append(lits, f)
			}
		}
		if len(pending) == 0 {
			return Sat
		}
		// PROPAGATION (DPLL's unit rule, the Omega test the theory): a
		// disjunction the branch already satisfies, one of its literal
		// disjuncts entailed, is dropped; a disjunct the branch contradicts is
		// removed; with none left the branch closes, with one left it is taken
		// without branching
		var keep, units []*Formula
		for _, f := range pending {
			var live []*Formula
			satisfied := false
			for _, x := range f.Xs {
				parts, ok := literals(x)
				if !ok {
					live = append(live, x)
					continue
				}
				if d.satWith(lits, parts) == Unsat {
					continue
				}
				if len(parts) == 1 {
					if neg := d.nnf(parts[0], true); literal(neg) && d.satWith(lits, []*Formula{neg}) == Unsat {
						satisfied = true
						break
					}
				}
				live = append(live, x)
			}
			switch {
			case satisfied:
			case len(live) == 0:
				return Unsat
			case len(live) == 1:
				units = append(units, live[0])
			default:
				keep = append(keep, &Formula{Kind: FOr, Xs: live})
			}
		}
		pending = append(keep, units...)
		if len(units) == 0 {
			sort.SliceStable(pending, func(i, j int) bool { return len(pending[i].Xs) < len(pending[j].Xs) })
			break
		}
	}
	if len(pending) == 0 {
		return d.sat(lits)
	}
	// a disjunction: each disjunct in turn, the rest pending
	f := pending[0]
	rest := pending[1:]
	unknown := false
	for _, x := range f.Xs {
		next := append(append([]*Formula(nil), rest...), x)
		switch d.search(next, append([]*Formula(nil), lits...)) {
		case Sat:
			return Sat
		case Unknown:
			unknown = true
		}
	}
	if unknown {
		return Unknown
	}
	return Unsat
}

type decider struct {
	n     int
	steps int
	work  *pool             // what the Omega test may still spend across the search's leaves
	memo  map[string]Result // satWith's answers, by the conjunction's literals
	lits  map[*Formula]litInfo
}

func (d *decider) fresh(stem string) string {
	d.n++
	if PlantSkolemShared && stem == "#sk" {
		return stem
	}
	return fmt.Sprintf("%s%d", stem, d.n)
}

func (d *decider) tick() {
	d.steps++
	if d.steps > Budget {
		panic(errBudget)
	}
}

// nnf is f, or ¬f when neg, in negation normal form: negation only on atoms,
// ¬(t ≥ 0) as −t − 1 ≥ 0, ¬(t = 0) as t ≥ 1 ∨ −t ≥ 1.
func (d *decider) nnf(f *Formula, neg bool) *Formula {
	d.tick()
	switch f.Kind {
	case FTrue:
		if neg {
			return False
		}
		return True
	case FFalse:
		if neg {
			return True
		}
		return False
	case FGe:
		if neg {
			return Ge(f.T.Scale(-1).Add(Const(-1), 1))
		}
		return f
	case FEq:
		if neg && PlantDisequalityOpaque {
			return True
		}
		if neg { // ¬(T = 0) is T > 0 ∨ T < 0, the disequality every ≠ is
			return Or(Ge(f.T.Add(Const(-1), 1)), Ge(f.T.Scale(-1).Add(Const(-1), 1)))
		}
		return f
	case FDiv:
		if neg {
			return &Formula{Kind: FNDiv, D: f.D, T: f.T}
		}
		return f
	case FNDiv:
		if neg {
			return &Formula{Kind: FDiv, D: f.D, T: f.T}
		}
		return f
	case FProp:
		if neg {
			return &Formula{Kind: FNProp, Name: f.Name}
		}
		return f
	case FNProp:
		if neg {
			return Prop(f.Name)
		}
		return f
	case FNot:
		return d.nnf(f.Xs[0], !neg)
	case FAnd, FOr:
		k := f.Kind
		if neg {
			k = FAnd + FOr - k
		}
		xs := make([]*Formula, len(f.Xs))
		for i, x := range f.Xs {
			xs[i] = d.nnf(x, neg)
		}
		return &Formula{Kind: k, Xs: xs}
	case FExists, FForall:
		k := f.Kind
		if neg {
			k = FExists + FForall - k
		}
		return &Formula{Kind: k, Var: f.Var, Xs: []*Formula{d.nnf(f.Xs[0], neg)}}
	}
	panic(fmt.Sprintf("presburger: no formula of kind %d", f.Kind))
}

// skolem renames every ∃ not under a ∀ to a fresh free variable and drops it
// (Theorem S). In negation normal form such an ∃ may be pulled to the prefix:
// its variable, renamed fresh, occurs nowhere else.
func (d *decider) skolem(f *Formula) *Formula {
	switch f.Kind {
	case FExists:
		c := d.fresh("#sk")
		return d.skolem(rename(f.Xs[0], f.Var, c))
	case FAnd, FOr:
		xs := make([]*Formula, len(f.Xs))
		for i, x := range f.Xs {
			xs[i] = d.skolem(x)
		}
		return &Formula{Kind: f.Kind, Xs: xs}
	}
	return f // an atom, or a ∀ and everything under it
}

// rename is f with the free variable x renamed y.
func rename(f *Formula, x, y string) *Formula {
	switch f.Kind {
	case FGe, FEq, FDiv, FNDiv:
		if _, ok := f.T.Has(x); !ok {
			return f
		}
		return &Formula{Kind: f.Kind, D: f.D, T: f.T.Rename(x, y)}
	case FAnd, FOr, FNot:
		xs := make([]*Formula, len(f.Xs))
		for i, s := range f.Xs {
			xs[i] = rename(s, x, y)
		}
		return &Formula{Kind: f.Kind, Xs: xs}
	case FExists, FForall:
		if f.Var == x {
			return f
		}
		return &Formula{Kind: f.Kind, Var: f.Var, Xs: []*Formula{rename(f.Xs[0], x, y)}}
	}
	return f
}

// qe eliminates every quantifier of an NNF formula, innermost first.
func (d *decider) qe(f *Formula) *Formula {
	switch f.Kind {
	case FAnd, FOr:
		xs := make([]*Formula, len(f.Xs))
		for i, x := range f.Xs {
			xs[i] = d.qe(x)
		}
		return &Formula{Kind: f.Kind, Xs: xs}
	case FExists:
		// the bound variable renamed apart, so a substitution cannot meet it
		x := d.fresh("#q")
		return d.cooper(x, d.qe(rename(f.Xs[0], f.Var, x)))
	case FForall:
		// ∀x. φ = ¬∃x. ¬φ
		x := d.fresh("#q")
		body := d.qe(rename(f.Xs[0], f.Var, x))
		return d.nnf(d.cooper(x, d.nnf(body, true)), true)
	}
	return f
}

// cooper eliminates x from ∃x. φ, φ quantifier-free in negation normal form.
func (d *decider) cooper(x string, phi *Formula) *Formula {
	d.tick()
	phi = splitEq(phi, x)
	// l: the least common multiple of x's coefficients, so every atom's is ±l
	l := int64(1)
	walkAtoms(phi, func(a *Formula) {
		if c := a.T.Coef(x); !c.Zero() {
			l = lcm(l, word(c.Abs()))
		}
	})
	// x′ = l·x: each atom scaled to coefficient ±l, then read in x′
	norm := mapAtoms(phi, func(a *Formula) *Formula {
		c := a.T.Coef(x)
		if c.Zero() {
			return a
		}
		m := l / word(c.Abs())
		t := a.T.Scale(m).With(x, ZOf(int64(c.Sign()))) // ±1 on x′, named x still
		switch a.Kind {
		case FGe:
			return Ge(t)
		case FDiv:
			return Div(mul(a.D, m), t)
		case FNDiv:
			return &Formula{Kind: FNDiv, D: mul(a.D, m), T: t}
		}
		panic("presburger: an equality in cooper")
	})
	if l > 1 {
		norm = And(norm, Div(l, Var(x)))
	}
	// δ: the least common multiple of the divisors over x′; B: its lower bounds
	delta := int64(1)
	var lower []Lin
	walkAtoms(norm, func(a *Formula) {
		c := a.T.Coef(x)
		if c.Zero() {
			return
		}
		switch a.Kind {
		case FDiv, FNDiv:
			delta = lcm(delta, a.D)
		case FGe:
			if c.Sign() > 0 {
				// x′ + t ≥ 0 is x′ > −t − 1
				lower = append(lower, a.T.Without(x).Scale(-1).Add(Const(-1), 1))
			}
		}
	})
	if delta > 4096 || len(lower)*int(delta) > 4096 {
		panic(errBudget)
	}
	// φ at −∞: a lower bound false, an upper bound true, divisibility kept
	minusInf := mapAtoms(norm, func(a *Formula) *Formula {
		c := a.T.Coef(x)
		if a.Kind == FGe && c.Sign() > 0 {
			return False
		}
		if a.Kind == FGe && c.Sign() < 0 {
			return True
		}
		return a
	})
	var out []*Formula
	for j := int64(1); j <= delta; j++ {
		out = append(out, simplify(substF(minusInf, x, Const(j))))
		if PlantCooperNoBounds {
			continue
		}
		for _, b := range lower {
			out = append(out, simplify(substF(norm, x, b.Add(Const(j), 1))))
		}
	}
	return simplify(Or(out...))
}

// splitEq rewrites each equality mentioning x as two inequalities.
func splitEq(f *Formula, x string) *Formula {
	switch f.Kind {
	case FEq:
		if !f.T.Coef(x).Zero() {
			return And(Ge(f.T), Ge(f.T.Scale(-1)))
		}
		return f
	case FAnd, FOr:
		xs := make([]*Formula, len(f.Xs))
		for i, s := range f.Xs {
			xs[i] = splitEq(s, x)
		}
		return &Formula{Kind: f.Kind, Xs: xs}
	}
	return f
}

func walkAtoms(f *Formula, fn func(*Formula)) {
	switch f.Kind {
	case FGe, FEq, FDiv, FNDiv:
		fn(f)
	case FAnd, FOr:
		for _, x := range f.Xs {
			walkAtoms(x, fn)
		}
	}
}

func mapAtoms(f *Formula, fn func(*Formula) *Formula) *Formula {
	switch f.Kind {
	case FGe, FEq, FDiv, FNDiv:
		return fn(f)
	case FAnd, FOr:
		xs := make([]*Formula, len(f.Xs))
		for i, x := range f.Xs {
			xs[i] = mapAtoms(x, fn)
		}
		return &Formula{Kind: f.Kind, Xs: xs}
	}
	return f
}

// substF is f with the variable x replaced by the term v.
func substF(f *Formula, x string, v Lin) *Formula {
	return mapAtoms(f, func(a *Formula) *Formula {
		c := a.T.Coef(x)
		if c.Zero() {
			return a
		}
		return &Formula{Kind: a.Kind, D: a.D, T: a.T.Without(x).Plus(v, c)}
	})
}

// simplify decides the closed atoms and flattens the connectives.
func simplify(f *Formula) *Formula {
	switch f.Kind {
	case FGe, FEq, FDiv, FNDiv:
		if f.T.Len() > 0 {
			return f
		}
		k := KOf(f.T)
		var v bool
		switch f.Kind {
		case FGe:
			v = k.Sign() >= 0
		case FEq:
			v = k.Sign() == 0
		case FDiv:
			v = new(big.Int).Rem(k, big.NewInt(f.D)).Sign() == 0
		case FNDiv:
			v = new(big.Int).Rem(k, big.NewInt(f.D)).Sign() != 0
		}
		if v {
			return True
		}
		return False
	case FAnd, FOr:
		unit, zero := FTrue, FFalse
		if f.Kind == FOr {
			unit, zero = FFalse, FTrue
		}
		var xs []*Formula
		for _, x := range f.Xs {
			s := simplify(x)
			if s.Kind == zero {
				return &Formula{Kind: zero}
			}
			if s.Kind == unit {
				continue
			}
			if s.Kind == f.Kind {
				xs = append(xs, s.Xs...)
				continue
			}
			xs = append(xs, s)
		}
		if len(xs) == 0 {
			return &Formula{Kind: unit}
		}
		if len(xs) == 1 {
			return xs[0]
		}
		return &Formula{Kind: f.Kind, Xs: xs}
	}
	return f
}

// satWith decides lits ∧ parts where lits is a branch's conjunction, already
// satisfiable, BY ITS FACTOR: lits split into the classes of "shares a free
// symbol", C(parts) the classes touching parts' symbols, transitively closed;
// the rest R shares no symbol with C(parts) ∪ parts and is satisfiable, being
// a part of lits, so a model of C(parts) ∧ parts and one of R combine, and
// lits ∧ parts has a model iff C(parts) ∧ parts has (SatisfiesAll's theorem,
// at each node of the search). Any part of lits is sound for "no model"
// (fewer constraints, more models); the closure makes it complete. The answer
// is remembered by the conjunction's exact literals: the propagation checks
// each pending disjunct at every node, and a disjunct whose factor no new
// literal joined is the same question again (preorder-2026-11-26: the merge's
// 1,221 s, 860 of them in those checks).
func (d *decider) satWith(lits, parts []*Formula) Result {
	syms := make([][]string, len(lits))
	by := map[string][]int{}
	for i, l := range lits {
		syms[i] = d.info(l).syms
		for _, s := range syms[i] {
			by[s] = append(by[s], i)
		}
	}
	seen := map[string]bool{}
	var work []string
	for _, p := range parts {
		for _, s := range d.info(p).syms {
			if !seen[s] {
				seen[s] = true
				work = append(work, s)
			}
		}
	}
	take := make([]bool, len(lits))
	for len(work) > 0 {
		s := work[len(work)-1]
		work = work[:len(work)-1]
		for _, i := range by[s] {
			if take[i] {
				continue
			}
			take[i] = true
			if PlantFactorOpen {
				continue // the direct neighbours alone, the class not closed
			}
			for _, t := range syms[i] {
				if !seen[t] {
					seen[t] = true
					work = append(work, t)
				}
			}
		}
	}
	var conj []*Formula
	for i, l := range lits {
		if take[i] || len(syms[i]) == 0 { // a closed literal (false) is every factor's
			conj = append(conj, l)
		}
	}
	conj = append(conj, parts...)
	keys := make([]string, len(conj))
	for i, l := range conj {
		keys[i] = d.info(l).key
	}
	sort.Strings(keys)
	key := strings.Join(keys, " ∧ ")
	if r, ok := d.memo[key]; ok {
		return r
	}
	r := d.sat(conj)
	if d.memo == nil {
		d.memo = map[string]Result{}
	}
	d.memo[key] = r
	return r
}

// litInfo is what satWith reads of a literal, computed once per decider: a
// literal is never changed once built (every rewrite makes a new one), so its
// pointer names it.
type litInfo struct {
	key  string
	syms []string
}

func (d *decider) info(l *Formula) litInfo {
	if in, ok := d.lits[l]; ok {
		return in
	}
	m := map[string]bool{}
	l.free(map[string]bool{}, m)
	in := litInfo{key: literalKey(l), syms: make([]string, 0, len(m))}
	for s := range m {
		in.syms = append(in.syms, s)
	}
	sort.Strings(in.syms)
	if d.lits == nil {
		d.lits = map[*Formula]litInfo{}
	}
	d.lits[l] = in
	return in
}

// literalKey is a literal exactly: its kind, modulus, atom and term, every
// coefficient and the constant.
func literalKey(l *Formula) string {
	t := l.T.String()
	if PlantMemoKeyShort {
		t = strings.TrimSuffix(t, l.T.Konst().String())
	}
	return fmt.Sprintf("%d|%d|%s|%s", l.Kind, l.D, l.Name, t)
}

// PlantFactorOpen takes only the literals sharing a symbol with parts, the
// class not closed: a ≤ b ∧ b ≤ c ∧ c ≤ d ⊢ a ≤ d then has a "model", the
// middle link dropped (TestAConjunctionIsDecidedByItsFactor).
var PlantFactorOpen bool

// PlantMemoKeyShort drops a literal's constant from the memo's key, so x ≥ 1 ∧
// x ≤ 0 and x ≥ 1 ∧ x ≤ 5 are one question and the second is answered "no
// model" (TestAConjunctionIsDecidedByItsFactor).
var PlantMemoKeyShort bool

// sat decides one conjunction of literals by the Omega test.
func (d *decider) sat(lits []*Formula) Result {
	props := map[string]bool{}
	var cs []Constraint
	con := func(t Lin, eq bool) {
		cs = append(cs, Constraint{T: t, Eq: eq})
	}
	for _, a := range lits {
		switch a.Kind {
		case FGe:
			con(a.T, false)
		case FEq:
			con(a.T, true)
		case FDiv:
			q := d.fresh("#dq")
			con(a.T.Add(Var(q), -a.D), true)
		case FNDiv:
			q, m := d.fresh("#dq"), d.fresh("#dm")
			con(a.T.Add(Var(q), -a.D).Add(Var(m), -1), true)
			con(Var(m).Add(Const(-1), 1), false)
			con(Const(a.D-1).Add(Var(m), -1), false)
		case FProp, FNProp:
			want := a.Kind == FProp
			if v, ok := props[a.Name]; ok && v != want {
				return Unsat
			}
			props[a.Name] = want
		case FTrue:
		case FFalse:
			return Unsat
		default:
			panic(fmt.Sprintf("presburger: a literal of kind %d", a.Kind))
		}
	}
	if d.work == nil {
		return Satisfiable(cs)
	}
	return satisfiable(cs, d.work)
}

// DecisionBudget bounds the Omega test's steps over one decision's leaves, all of them together.
var DecisionBudget = 4 * Budget

// word is a coefficient Cooper's algorithm divides by, which is counted to: past a word it is past the budget.
func word(c Z) int64 {
	n, ok := c.Int64()
	if !ok {
		panic(errOverflow)
	}
	return n
}

func lcm(a, b int64) int64 { return mul(a/gcd(a, b), b) }

// Free is f's free symbols, each proposition's name after "?".
func (f *Formula) Free() map[string]bool {
	out := map[string]bool{}
	f.free(map[string]bool{}, out)
	return out
}

func (f *Formula) String() string {
	var xs []string
	for _, x := range f.Xs {
		xs = append(xs, x.String())
	}
	switch f.Kind {
	case FGe:
		return f.T.String() + " >= 0"
	case FEq:
		return f.T.String() + " = 0"
	case FDiv, FNDiv:
		return fmt.Sprintf("%d | %s", f.D, f.T)
	case FProp:
		return f.Name
	case FNProp:
		return "¬" + f.Name
	case FNot:
		return "¬(" + xs[0] + ")"
	case FAnd:
		return "(" + strings.Join(xs, " ∧ ") + ")"
	case FOr:
		return "(" + strings.Join(xs, " ∨ ") + ")"
	case FExists:
		return "∃" + f.Var + "." + xs[0]
	}
	return "∀" + f.Var + "." + xs[0]
}

// Large reports a coefficient past n.
func (f *Formula) Large(n int64) bool {
	for _, xc := range f.T.Terms() {
		c := xc.C
		if c.Cmp(ZOf(n)) > 0 || c.Cmp(ZOf(-n)) < 0 {
			return true
		}
	}
	for _, x := range f.Xs {
		if x.Large(n) {
			return true
		}
	}
	return false
}
