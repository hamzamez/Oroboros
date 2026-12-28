package ir

// THE ONE CONSTRAINT SYSTEM (rho-research §8). A representation pass states rules over a set B of values held in a row above
// the one they start in, and over D, the values a position demands there; the solver is Kleene's iteration from the supply, each
// rule monotone in B and D, so it ends at the least B closing them. The rung (big.go) is its first user, its five kinds of rule
// those of §8 for the rows {S, ℤ}; the double word and the unsigned word are to state theirs the same way.

// RhoTrace, when a test sets it, is called at each integer representation pass's input ("rung", "double", "words", "pairs")
// and after them ("end"), the function as decided there: rho-research §8's measurement of whether one ρ can be taken at one
// point. Each value's number at the rung's input is f.Origin's.
var RhoTrace func(stage string, f *Func)

// RhoPredictedE, when a test sets it with RhoTrace, receives at the rung's input the double word's selection predicted there
// (doublesAfterTheRung), keyed by the function, its values their own origins.
var RhoPredictedE map[*Func]map[V]bool

func rhoTrace(stage string, f *Func) {
	if RhoTrace == nil {
		return
	}
	if stage == "rung" || f.origin == nil {
		f.origin = make([]V, f.NV())
		for v := range f.origin {
			f.origin[v] = V(v)
		}
	}
	RhoTrace(stage, f)
}

// rhoRule is one rule, applied in the order the pass states them, at a level of the chain of rows (rho-research §8): ρ(x) ≥ at
// is what it reads and raises. A pass that decides one row states its rules at level 1, the row above the one its values start in.
type rhoRule struct {
	kind rhoKind
	v    V
	on   []V
	when func() bool // a guard, or nil
	at   int         // the rule's level, 1 for a pass deciding one row
}

type rhoKind uint8

const (
	rhoFlow rhoKind = iota // v ∈ B when some of on is (an exact operation's result, a join's)
	rhoTake                // v ∈ B when when() holds (a demanded value that can be held there)
	rhoNeed                // every one of on demanded when v ∈ B
	rhoPair                // both of on demanded when one is in B (a comparison)
)

// rhoSystem is the rules and what they close, each keyed by what a value renames (root): ρ, each value's row in the chain
// S < U < E < ℤ read as levels 0, 1, 2, …, and each value's demanded level. A pass deciding one row reads its set b, the values at
// level 1 or above, and d, the values demanded there: §8's graded system, each pass one level of it.
type rhoSystem struct {
	rules []rhoRule
	root  func(V) V
	b, d  map[V]bool
	rho   map[V]int // ρ(v) ≥ rho[v]; absent, 0
	dem   map[V]int // demanded at dem[v] or above
	// level is the level a pass states its rules at (1 where unset), and views each pass's sets in one system: the values at
	// its level or above, and those demanded there, written as the iteration raises them, which its guards read
	level  int
	views  []rhoView
	viewed bool // b and d registered as a view
}

// rhoView is a pass's sets in one system: b the values whose row is at level k or above, d those demanded there.
type rhoView struct {
	k    int
	b, d map[V]bool
}

func (s *rhoSystem) lvl() int {
	if s.level == 0 {
		return 1
	}
	return s.level
}

func (s *rhoSystem) at(v V, k int) bool { return v >= 0 && s.rho[s.root(v)] >= k }

func (s *rhoSystem) flow(v V, on []V, when func() bool) {
	s.rules = append(s.rules, rhoRule{kind: rhoFlow, v: v, on: on, when: when, at: s.lvl()})
}
func (s *rhoSystem) take(v V, when func() bool) {
	s.rules = append(s.rules, rhoRule{kind: rhoTake, v: v, when: when, at: s.lvl()})
}
func (s *rhoSystem) need(v V, on []V) {
	s.rules = append(s.rules, rhoRule{kind: rhoNeed, v: v, on: on, at: s.lvl()})
}
func (s *rhoSystem) pair(a, b V) {
	s.rules = append(s.rules, rhoRule{kind: rhoPair, on: []V{a, b}, at: s.lvl()})
}

// solve iterates the rules until no value's row or demand rises: Kleene's iteration from the supply, each rule monotone in
// ρ and the demand, so it ends at the least ρ closing them. A pass's sets b and d are its view at level 1; a pass sharing the
// system with others has its view among views, at its level.
func (s *rhoSystem) solve() {
	if s.rho == nil {
		s.rho, s.dem = map[V]int{}, map[V]int{}
	}
	// the pass's own sets, kept where it reads them, are its view at level 1, registered once
	if (s.b != nil || s.d != nil) && !s.viewed {
		s.views = append(s.views, rhoView{k: 1, b: s.b, d: s.d})
		s.viewed = true
	}
	for _, w := range s.views {
		for v, in := range w.b {
			if in && s.rho[v] < w.k {
				s.rho[v] = w.k
			}
		}
		for v, in := range w.d {
			if in && s.dem[v] < w.k {
				s.dem[v] = w.k
			}
		}
	}
	changed := true
	// raise lifts v's row (or its demand, dem) to level k, and writes each view at k or below at once, as a guard reads its
	// sets while the iteration runs
	raise := func(dem bool, v V, k int) {
		v = s.root(v)
		m := s.rho
		if dem {
			m = s.dem
		}
		if m[v] < k {
			m[v], changed = k, true
		}
		for _, w := range s.views {
			if k < w.k {
				continue
			}
			if dem && w.d != nil {
				w.d[v] = true
			} else if !dem && w.b != nil {
				w.b[v] = true
			}
		}
	}
	for changed {
		changed = false
		for i := range s.rules {
			r := &s.rules[i]
			switch r.kind {
			case rhoFlow:
				for _, a := range r.on {
					if s.at(a, r.at) && (r.when == nil || r.when()) {
						raise(false, r.v, r.at)
					}
				}
			case rhoTake:
				if r.when() {
					raise(false, r.v, r.at)
				}
			case rhoNeed:
				if s.at(r.v, r.at) {
					for _, a := range r.on {
						raise(true, a, r.at)
					}
				}
			case rhoPair:
				if s.at(r.on[0], r.at) || s.at(r.on[1], r.at) {
					raise(true, r.on[0], r.at)
					raise(true, r.on[1], r.at)
				}
			}
		}
	}
}

// rowWalk is the walk a representation's rewrite makes of a function (rho-research §8): each region's statements rewritten in
// order, each value leaving a region taken into the row its receiver holds it in (a yield's, a break's, a loop variable's).
// The unsigned word and the rung each state what a statement becomes, a π's type, and what an exit does; the walk is theirs both.
type rowWalk struct {
	stmts *[]Stmt
	loops *[][]V
	stmt  func(s *Stmt)
	pi    func(v V)
	exit  func(a V, recv []int, j int, what string) V // recv: each receiver's row
	held  func(p V) int                               // a loop variable's row
}

// loopVariable is what an exit is into where it goes round.
const loopVariable = "a loop variable"

func (w *rowWalk) region(r *Region, recv []int) {
	for _, pi := range r.Pis {
		w.pi(pi.V)
	}
	outer := *w.stmts
	*w.stmts = nil
	for i := range r.Stmts {
		s := r.Stmts[i]
		w.stmt(&s)
	}
	switch r.T {
	case TYield, TBreak:
		for j, a := range r.Args {
			r.Args[j] = w.exit(a, recv, j, "a result")
		}
	case TContinue:
		if n := len(*w.loops); n > 0 {
			ps := (*w.loops)[n-1]
			pr := make([]int, len(ps))
			for j, p := range ps {
				pr[j] = w.held(p)
			}
			for j, a := range r.Args {
				if j < len(ps) {
					r.Args[j] = w.exit(a, pr, j, loopVariable)
				}
			}
		}
	}
	r.Stmts = *w.stmts
	*w.stmts = outer
	if r.T == TBranch {
		w.region(r.Then, recv)
		w.region(r.Else, recv)
	}
}

// Origin is v's number at the rung's input, or −1 (RhoTrace).
func (f *Func) Origin(v V) V {
	if v < 0 || int(v) >= len(f.origin) {
		return -1
	}
	return f.origin[v]
}

// Fact is v's interval as last decided, as text ("" where none is kept).
func (f *Func) Fact(v V) string {
	if int(v) >= len(f.facts) || v < 0 || len(f.facts) != f.NV() {
		return ""
	}
	x := f.facts[v].v
	if x.bot {
		return "⊥"
	}
	lo, hi := "-inf", "+inf"
	if !x.nlo {
		lo = x.lo.String()
	}
	if !x.phi {
		hi = x.hi.String()
	}
	return lo + ".." + hi
}
