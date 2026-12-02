package ir

// THE ONE CONSTRAINT SYSTEM (rho-research §8). A representation pass states rules over a set B of values held in a row above
// the one they start in, and over D, the values a position demands there; the solver is Kleene's iteration from the supply, each
// rule monotone in B and D, so it ends at the least B closing them. The rung (big.go) is its first user, its five kinds of rule
// those of §8 for the rows {S, ℤ}; the double word and the unsigned word are to state theirs the same way.

// rhoRule is one rule, applied in the order the pass states them.
type rhoRule struct {
	kind rhoKind
	v    V
	on   []V
	when func() bool // a guard, or nil
}

type rhoKind uint8

const (
	rhoFlow rhoKind = iota // v ∈ B when some of on is (an exact operation's result, a join's)
	rhoTake                // v ∈ B when when() holds (a demanded value that can be held there)
	rhoNeed                // every one of on demanded when v ∈ B
	rhoPair                // both of on demanded when one is in B (a comparison)
)

// rhoSystem is the rules and the two sets they close, each keyed by what a value renames (root).
type rhoSystem struct {
	rules []rhoRule
	root  func(V) V
	b, d  map[V]bool
}

func (s *rhoSystem) in(v V) bool { return v >= 0 && s.b[s.root(v)] }

func (s *rhoSystem) flow(v V, on []V, when func() bool) {
	s.rules = append(s.rules, rhoRule{kind: rhoFlow, v: v, on: on, when: when})
}
func (s *rhoSystem) take(v V, when func() bool) {
	s.rules = append(s.rules, rhoRule{kind: rhoTake, v: v, when: when})
}
func (s *rhoSystem) need(v V, on []V) {
	s.rules = append(s.rules, rhoRule{kind: rhoNeed, v: v, on: on})
}
func (s *rhoSystem) pair(a, b V) { s.rules = append(s.rules, rhoRule{kind: rhoPair, on: []V{a, b}}) }

// solve iterates the rules until neither set grows.
func (s *rhoSystem) solve() {
	for changed := true; changed; {
		changed = false
		add := func(set map[V]bool, v V) {
			v = s.root(v)
			if !set[v] {
				set[v], changed = true, true
			}
		}
		for i := range s.rules {
			r := &s.rules[i]
			switch r.kind {
			case rhoFlow:
				for _, a := range r.on {
					if s.in(a) && (r.when == nil || r.when()) {
						add(s.b, r.v)
					}
				}
			case rhoTake:
				if r.when() {
					add(s.b, r.v)
				}
			case rhoNeed:
				if s.in(r.v) {
					for _, a := range r.on {
						add(s.d, a)
					}
				}
			case rhoPair:
				if s.in(r.on[0]) || s.in(r.on[1]) {
					add(s.d, r.on[0])
					add(s.d, r.on[1])
				}
			}
		}
	}
}
