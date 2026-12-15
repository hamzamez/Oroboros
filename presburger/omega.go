// Package presburger decides linear arithmetic over the integers: whether a
// conjunction of linear equalities and inequalities over ℤ has a solution.
//
// It is the first of ADR 0049's own complete decision procedures: the
// quantifier-free fragment of Presburger arithmetic (Presburger 1929), decided
// by Pugh's Omega test ("The Omega test: a fast and practical integer
// programming algorithm for dependence analysis", Supercomputing 1991).
//
// THE ALGORITHM, in three parts.
//
//   - NORMALIZATION. A constraint Σaᵢxᵢ + k ≥ 0 is divided by g = gcd(aᵢ), its
//     constant rounded down (the solutions are integers); an equality whose
//     constant g does not divide has none.
//   - EQUALITIES are eliminated exactly. A variable with coefficient ±1 is
//     solved for and substituted. Otherwise Pugh's mod-hat step introduces a new
//     variable σ with mσ = Σ (aᵢ mod̂ m) xᵢ, m = |aₖ| + 1 for the least |aₖ|, in
//     which xₖ has coefficient ∓1 and is solved for; the coefficients shrink, so
//     the step terminates.
//   - INEQUALITIES. A variable bounded on one side only is dropped with its
//     constraints, since it can be taken as large as needed. Otherwise a
//     variable z is eliminated against each pair of a lower bound L ≤ a·z and an
//     upper bound b·z ≤ U: the REAL SHADOW a·U − b·L ≥ 0 is Fourier–Motzkin's,
//     and the DARK SHADOW a·U − b·L ≥ (a − 1)(b − 1) holds only where an integer
//     z lies between. When every pair has a = 1 or b = 1 the two coincide and the
//     elimination is exact. Otherwise: a solution of the dark shadow is one of
//     the system; no solution of the real shadow means none of the system; and
//     between the two, the SPLINTERS a·z = L + i for i = 0 … ⌊(a·m − a − m)/m⌋,
//     m the largest upper coefficient, are each decided.
//
// The procedure is complete for the integers. A row's constant is an integer of
// any size (formula.go's Lin), since an elimination's constants are the
// program's facts' ends combined, and those include the word's own; a
// coefficient stays an int64. It may still answer "unknown": when a
// coefficient would leave int64, or past a budget of steps (the problem
// is NP-complete, and the worst case of the splinters is exponential). Unknown is
// reported as such and never as an answer.
package presburger

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"sync/atomic"
)

// A Constraint is Σ Coef[x]·x + K ≥ 0, or = 0 when Eq.
type Constraint struct {
	Coef map[string]Z
	K    *big.Int // nil is 0
	Eq   bool
}

// Result is the answer to a satisfiability question.
type Result int

const (
	Unsat   Result = iota // no integer solution
	Sat                   // an integer solution exists
	Unknown               // a coefficient overflowed, or the budget ran out
)

func (r Result) String() string { return [...]string{"unsat", "sat", "unknown"}[r] }

// Budget bounds the work of one question: steps of elimination and splinters.
const Budget = 200000

var (
	errOverflow = errors.New("overflow")
	errBudget   = errors.New("budget")
)

// Satisfiable decides whether the conjunction of cs has a solution in ℤ.
func Satisfiable(cs []Constraint) (r Result) {
	return satisfiable(cs, &pool{steps: Budget, rows: RowBudget})
}

// A pool is what one decision may still spend: the Omega test's steps and its shadows' rows. A decision's search asks the
// Omega test at each of its leaves, and each leaf draws on the decision's one pool, so the decision's work is bounded by it,
// not by the number of leaves times a leaf's budget (Budget², 4·10¹⁰ steps: a closed ∀ of two remainders beside a claim
// over a host's fact did not end, golibcbc-2026-12-09). PlantLeafBudgetFresh gives each leaf a pool of its own, as before.
type pool struct {
	steps int
	rows  int
}

// PlantLeafBudgetFresh gives each leaf of a decision's search a full budget of its own (TestADecisionsWorkIsBounded).
var PlantLeafBudgetFresh bool

// satisfiable is Satisfiable drawing on pl, which it leaves at what is left.
func satisfiable(cs []Constraint, pl *pool) (r Result) {
	if PlantLeafBudgetFresh {
		pl = &pool{steps: Budget, rows: RowBudget}
	}
	s := &solver{budget: pl.steps, rows: pl.rows}
	defer func() {
		pl.steps, pl.rows = s.budget, s.rows
	}()
	defer func() {
		if e := recover(); e != nil {
			if e == errOverflow || e == errBudget {
				r = Unknown
				return
			}
			panic(e)
		}
	}()
	p := make([]row, 0, len(cs))
	for _, c := range cs {
		r := row{coef: map[string]Z{}, k: kOf(c.K), eq: c.Eq}
		for x, a := range c.Coef {
			if !a.Zero() {
				r.coef[x] = a
			}
		}
		p = append(p, r)
	}
	if s.solve(p) {
		return Sat
	}
	return Unsat
}

type row struct {
	coef map[string]Z
	k    *big.Int // never written in place: a row's constant may be shared
	eq   bool
}

func (r row) String() string {
	op := ">="
	if r.eq {
		op = "="
	}
	return fmt.Sprintf("%v + %s %s 0", r.coef, r.k, op)
}

func (r row) clone() row {
	c := row{coef: make(map[string]Z, len(r.coef)), k: r.k, eq: r.eq}
	for x, a := range r.coef {
		c.coef[x] = a
	}
	return c
}

type solver struct {
	budget int
	rows   int // what the shadows may still make
	fresh  int
}

// RowBudget bounds the rows one question's shadows make. A step of Fourier–Motzkin makes |lower|·|upper| + |rest| rows, so its work
// is that, not one: counted by steps, a non-transitive comparator's law under ∀∀∀ ran an hour, its shadows tripling to 9.4 million
// rows, and the step budget never ran out (relevance_test.go, by the evaluator). Past it the answer is Unknown, as past the steps.
// PlantShadowUncharged.
var RowBudget = 2000000

// PlantShadowUncharged charges a shadow's rows to nothing, so a question's work is its steps alone (TestAShadowsRowsAreCharged).
var PlantShadowUncharged bool

// Rows counts the rows the Omega test has made, in every process's decisions: what its eliminations cost (polybox-2026-12-15).
var Rows atomic.Int64

func (s *solver) charge(n int) {
	if PlantShadowUncharged {
		return
	}
	s.rows -= n
	Rows.Add(int64(n))
	if s.rows < 0 {
		panic(errBudget)
	}
}

func (s *solver) tick() {
	s.budget--
	if s.budget < 0 {
		panic(errBudget)
	}
}

// solve decides a conjunction of rows.
func (s *solver) solve(p []row) bool {
	s.tick()
	p, ok := normalize(p)
	if !ok {
		return false
	}
	for i, r := range p {
		if r.eq {
			return s.solve(s.eliminateEquality(p, i))
		}
	}
	return s.solveInequalities(p)
}

// normalize divides every row by the gcd of its coefficients, decides the rows
// with none, and reports false on a row no integer satisfies.
func normalize(p []row) ([]row, bool) {
	out := p[:0:0]
	for _, r := range p {
		if len(r.coef) == 0 {
			if r.eq && r.k.Sign() != 0 || !r.eq && r.k.Sign() < 0 {
				return nil, false
			}
			continue
		}
		g := Z{}
		for _, a := range r.coef {
			g = gcdZ(g, a)
		}
		if !g.Is1() {
			r = r.clone() // rows are shared between branches: never divide one in place
			G := g.Big()
			if r.eq {
				q, m := new(big.Int).QuoRem(r.k, G, new(big.Int))
				if m.Sign() != 0 {
					return nil, false
				}
				r.k = q
			} else {
				r.k = new(big.Int).Div(r.k, G) // Euclidean, so ⌊k/g⌋ for g > 0
			}
			for x, a := range r.coef {
				r.coef[x] = a.Over(g)
			}
		}
		out = append(out, r)
	}
	return out, true
}

// eliminateEquality removes the equality p[i] exactly: a unit coefficient is
// solved for; otherwise Pugh's mod-hat step makes one.
func (s *solver) eliminateEquality(p []row, i int) []row {
	e := p[i]
	k, ak := "", Z{}
	for _, x := range sortedVars(e.coef) {
		a := e.coef[x]
		if ak.Zero() || a.Abs().Cmp(ak.Abs()) < 0 {
			k, ak = x, a
		}
	}
	if ak.Abs().Is1() {
		// xₖ = −(Σ_{j≠k} aⱼxⱼ + c)/aₖ, and aₖ = ±1.
		def := row{coef: map[string]Z{}, k: new(big.Int).Mul(e.k, ak.Neg().Big())}
		for x, a := range e.coef {
			if x != k {
				def.coef[x] = a.Neg().Mul(ak)
			}
		}
		out := make([]row, 0, len(p)-1)
		for j, r := range p {
			if j != i {
				out = append(out, substitute(r, k, def))
			}
		}
		return out
	}
	// THE MOD-HAT STEP. m = |aₖ| + 1, and σ is new with
	//   m·σ = Σᵢ (aᵢ mod̂ m)·xᵢ + (c mod̂ m),
	// in which aₖ mod̂ m = −sign(aₖ), so
	//   xₖ = sign(aₖ)·(Σ_{i≠k} (aᵢ mod̂ m)·xᵢ + (c mod̂ m) − m·σ).
	m := ak.Abs().Add(zOne)
	sign := ZOf(int64(ak.Sign()))
	s.fresh++
	sigma := fmt.Sprintf("σ%d", s.fresh)
	def := row{coef: map[string]Z{sigma: m.Neg().Mul(sign)}, k: new(big.Int).Mul(modHat(e.k, m.Big()), sign.Big())}
	for x, a := range e.coef {
		if x != k {
			if h := ZBig(modHat(a.Big(), m.Big())); !h.Zero() {
				def.coef[x] = h.Mul(sign)
			}
		}
	}
	out := make([]row, len(p))
	for j, r := range p {
		out[j] = substitute(r, k, def)
	}
	return out
}

// modHat is Pugh's symmetric residue, a − m·⌊a/m + 1/2⌋; its value lies in (−m/2, m/2].
func modHat(a, M *big.Int) *big.Int {
	num := new(big.Int).Add(new(big.Int).Mul(big.NewInt(2), a), M)
	q := new(big.Int).Div(num, new(big.Int).Mul(big.NewInt(2), M)) // ⌊·⌋, 2m > 0
	return new(big.Int).Sub(a, new(big.Int).Mul(M, q))
}

// substitute replaces x in r by the linear expression def (coefficients and
// constant).
func substitute(r row, x string, def row) row {
	a, ok := r.coef[x]
	if !ok {
		return r
	}
	out := r.clone()
	delete(out.coef, x)
	for y, b := range def.coef {
		if c := out.coef[y].Add(a.Mul(b)); c.Zero() {
			delete(out.coef, y)
		} else {
			out.coef[y] = c
		}
	}
	out.k = new(big.Int).Add(out.k, new(big.Int).Mul(a.Big(), def.k))
	return out
}

// solveInequalities decides a conjunction of inequalities.
func (s *solver) solveInequalities(p []row) bool {
	if len(p) == 0 {
		return true
	}
	// A variable bounded on one side only can be taken as far as its
	// constraints need: they are all satisfiable, and leave with it.
	lower, upper := map[string]int{}, map[string]int{}
	for _, r := range p {
		for x, a := range r.coef {
			if a.Sign() > 0 {
				lower[x]++
			} else {
				upper[x]++
			}
		}
	}
	for _, x := range sortedKeys(lower, upper) {
		if lower[x] == 0 || upper[x] == 0 {
			var rest []row
			for _, r := range p {
				if _, in := r.coef[x]; !in {
					rest = append(rest, r)
				}
			}
			return s.solve(rest)
		}
	}
	// PARALLEL ROWS (Pugh 1991 §2.3): of a·x + k₁ ≥ 0 and a·x + k₂ ≥ 0 the
	// one with the smaller constant implies the other, so one row per
	// coefficient vector is kept; a·x + k₁ ≥ 0 and −a·x + k₂ ≥ 0 with
	// k₁ + k₂ < 0 contradict. Both by hashing the vector, linear in the rows,
	// where Fourier–Motzkin's combinations make many parallel ones.
	var bad bool
	if p, bad = parallel(p); bad {
		return false
	}
	z, exact := pickVariable(p, lower, upper)
	var los, ups, rest []row
	for _, r := range p {
		switch a := r.coef[z].Sign(); {
		case a > 0:
			los = append(los, r)
		case a < 0:
			ups = append(ups, r)
		default:
			rest = append(rest, r)
		}
	}
	shadow := func(dark bool) []row {
		s.charge(len(rest) + len(los)*len(ups))
		out := append([]row(nil), rest...)
		for _, lo := range los {
			a := lo.coef[z]
			for _, up := range ups {
				b := up.coef[z].Neg()
				// lo: a·z + L ≥ 0, up: −b·z + U ≥ 0, so b·L' … : the
				// combination b·lo + a·up eliminates z.
				r := row{coef: map[string]Z{}}
				for x, c := range lo.coef {
					if x != z {
						r.coef[x] = r.coef[x].Add(b.Mul(c))
					}
				}
				for x, c := range up.coef {
					if x != z {
						r.coef[x] = r.coef[x].Add(a.Mul(c))
					}
				}
				for x, c := range r.coef {
					if c.Zero() {
						delete(r.coef, x)
					}
				}
				r.k = new(big.Int).Add(new(big.Int).Mul(b.Big(), lo.k), new(big.Int).Mul(a.Big(), up.k))
				if dark {
					r.k = new(big.Int).Sub(r.k, a.Sub(zOne).Mul(b.Sub(zOne)).Big())
				}
				out = append(out, r)
			}
		}
		return out
	}
	if exact {
		return s.solve(shadow(false))
	}
	if s.solve(shadow(true)) {
		return true
	}
	if !s.solve(shadow(false)) {
		return false
	}
	// THE SPLINTERS. An integer solution of the real shadow that the dark
	// shadow misses lies close to a lower bound: a·z = −L' + i for some i in
	// 0 … ⌊(a·m − a − m)/m⌋, m the largest upper coefficient of z.
	m := Z{}
	for _, up := range ups {
		if b := up.coef[z].Neg(); b.Cmp(m) > 0 {
			m = b
		}
	}
	for _, lo := range los {
		a := lo.coef[z]
		top, ok := a.Mul(m).Sub(a.Add(m)).floorBy(m).Int64()
		if !ok {
			panic(errBudget)
		}
		for i := int64(0); i <= top; i++ {
			eq := lo.clone()
			eq.eq = true
			eq.k = new(big.Int).Sub(eq.k, big.NewInt(i))
			q := append(append([]row(nil), p...), eq)
			if s.solve(q) {
				return true
			}
		}
	}
	return false
}

// parallel keeps, of the rows sharing one coefficient vector, the tightest,
// and reports two rows a·x + k₁ ≥ 0 and −a·x + k₂ ≥ 0 that no integer meets,
// k₁ + k₂ < 0; at k₁ + k₂ = 0 they meet, a·x = −k₁.
func parallel(p []row) ([]row, bool) {
	best := map[string]int{}
	keys := make([]string, len(p))
	var out []row
	for i, r := range p {
		keys[i] = vecKey(r.coef, 1)
		if j, ok := best[keys[i]]; ok {
			if r.k.Cmp(out[j].k) < 0 {
				out[j] = r
			}
			continue
		}
		best[keys[i]] = len(out)
		out = append(out, r)
	}
	for _, r := range out {
		j, ok := best[vecKey(r.coef, -1)]
		if !ok {
			continue
		}
		sum := new(big.Int).Add(r.k, out[j].k).Sign()
		if sum < 0 || PlantParallelTouching && sum == 0 {
			return nil, true
		}
	}
	return out, false
}

// PlantParallelTouching reads rows that meet, a·x + k ≥ 0 and −a·x − k ≥ 0,
// as contradicting: x ≥ 3 and x ≤ 3 is then unsatisfiable
// (TestKnownSystems), and every claim proven from x = 3 a false one.
var PlantParallelTouching bool

// vecKey is a coefficient vector times sign, printed in its variables' order.
func vecKey(c map[string]Z, sign int64) string {
	xs := sortedVars(c)
	var b strings.Builder
	for _, x := range xs {
		b.WriteString(x)
		b.WriteByte(':')
		b.WriteString(c[x].Mul(ZOf(sign)).String())
		b.WriteByte(',')
	}
	return b.String()
}

// pickVariable chooses the variable to eliminate: one whose elimination is
// exact if any, and of those the one making the fewest combinations.
func pickVariable(p []row, lower, upper map[string]int) (string, bool) {
	best, bestExact, bestCost := "", false, math.MaxInt
	for _, x := range sortedKeys(lower, upper) {
		// EXACT (Pugh 1991) where every lower bound's coefficient or every upper's is one: not exact where some row has x above 1 and some row below −1. Asked of each pair of rows, it was quadratic in them, and a system
		// of products' envelopes spent its time here (polybox-2026-12-15)
		above, below := false, false
		for _, r := range p {
			a := r.coef[x]
			above = above || a.Cmp(zOne) > 0
			below = below || a.Neg().Cmp(zOne) > 0
		}
		exact := !(above && below)
		cost := lower[x] * upper[x]
		if best == "" || exact && !bestExact || exact == bestExact && cost < bestCost {
			best, bestExact, bestCost = x, exact, cost
		}
	}
	return best, bestExact
}

func sortedVars(m map[string]Z) []string {
	out := make([]string, 0, len(m))
	for x := range m {
		out = append(out, x)
	}
	sort.Strings(out)
	return out
}

func sortedKeys(a, b map[string]int) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range []map[string]int{a, b} {
		for x := range m {
			if !seen[x] {
				seen[x] = true
				out = append(out, x)
			}
		}
	}
	sort.Strings(out)
	return out
}

// ---- arithmetic, every step checked: an overflow is "unknown", never a
// wrong answer ----

func add(a, b int64) int64 {
	c := a + b
	if (c > a) != (b > 0) {
		panic(errOverflow)
	}
	return c
}

// Overflowed reports whether a recovered panic is the checked arithmetic's
// overflow, which a caller reads as "unknown", never as an answer.
func Overflowed(e any) bool { return e == errOverflow }

func mul(a, b int64) int64 {
	if a == 0 || b == 0 {
		return 0
	}
	c := a * b
	if c/b != a || a == -1 && b == math.MinInt64 || b == -1 && a == math.MinInt64 {
		panic(errOverflow)
	}
	return c
}

func abs(a int64) int64 {
	if a == math.MinInt64 {
		panic(errOverflow)
	}
	if a < 0 {
		return -a
	}
	return a
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// floorDiv is ⌊a/b⌋ for b > 0.
func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}
