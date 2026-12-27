package ir

import (
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A TRUTH IS OF WHAT IS SAID, not of the name it is kept under. `x > 3` asked before an `if` and `x <= 3` asked after it are one proposition and its negation, and a path that chose by the first knows the second: the compiler writes both, for one
// choice asked again. Each comparison of two values has a representative, the first in the text that says it or denies it, and what a path knows is kept of that one (raylib's wall 21: memory asked for in one arm of a choice, and given up
// where the same choice, asked again, says there is some).

// asProposition is a truth as another one, or as its negation.
type asProposition struct {
	v   V
	not bool
}

type propKey struct {
	eq   bool
	a, b V // b is -1 where it is the number k
	k    string
}

// PlantSaidAgainIsAnother keeps what a path knows of each comparison by its own name, as before (TestAChoiceAskedAgainIsTheSame).
var PlantSaidAgainIsAnother bool

// PlantDenialsAgree takes a comparison and its negation for one truth (TestWhatIsTakenIsTakenOnceInARun).
var PlantDenialsAgree bool

// propositions finds what each comparison of f says, and how often each is said and each value read.
func (t *takenCtx) propositions() {
	t.says, t.often, t.uses = map[V]asProposition{}, map[V]int{}, map[V]int{}
	alias := map[V]V{}
	root := func(v V) V {
		if a, ok := alias[v]; ok {
			return a
		}
		return v
	}
	lit := map[V]*big.Int{}
	first := map[propKey]V{}
	t.f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			alias[p.V] = root(p.Of)
		}
		for _, a := range r.Args {
			t.uses[a]++
		}
		if r.T == TBranch {
			t.uses[r.Cond]++
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != ORequire && s.Op != OAssume {
				for _, a := range s.Args {
					t.uses[a]++
				}
			}
			switch s.Op {
			case OThe:
				alias[s.Res[0]] = root(s.Args[0])
			case OConst:
				if s.Lit != nil && s.Lit.Kind == core.KInt {
					lit[s.Res[0]] = big.NewInt(s.Lit.Int)
				}
			case OEq, ONe, OLt, OLe, OGt, OGe:
				if PlantSaidAgainIsAnother {
					continue
				}
				a, b := root(s.Args[0]), root(s.Args[1])
				k, not, ok := propKey{}, false, true
				if s.Op == OEq || s.Op == ONe {
					k, not = propKey{eq: true, a: min(a, b), b: max(a, b)}, s.Op == ONe
					for i, x := range []V{a, b} {
						if n := lit[x]; n != nil {
							k = propKey{eq: true, a: []V{b, a}[i], b: -1, k: n.String()}
						}
					}
				} else if k, not, ok = t.atMost(s.Op, a, b, lit); !ok {
					continue
				}
				v := s.Res[0]
				if g, ok := first[k]; ok {
					t.says[v] = asProposition{g, not != t.says[g].not}
				} else {
					first[k], t.says[v] = v, asProposition{v, not}
				}
			}
		}
	})
	// the representative says itself, whichever way it was written
	for v, s := range t.says {
		if s.v == v {
			t.says[v] = asProposition{v, false}
		}
	}
	if PlantDenialsAgree {
		for v, s := range t.says {
			t.says[v] = asProposition{s.v, false}
		}
	}
	for v := range t.says {
		t.often[t.says[v].v]++
	}
}

// atMost is an order of two integers as `a <= b`, or as its negation.
func (t *takenCtx) atMost(op Op, a, b V, lit map[V]*big.Int) (k propKey, not, ok bool) {
	whole := func(v V) bool { ty := t.f.Types[v]; return ty == "int" || strings.HasPrefix(ty, "int ") }
	if !whole(a) || !whole(b) {
		return k, false, false // of doubles neither of `a <= b` and `b < a` need be
	}
	if lit[a] != nil {
		a, b, op = b, a, map[Op]Op{OLt: OGt, OLe: OGe, OGt: OLt, OGe: OLe}[op]
	}
	if n := lit[b]; n != nil {
		if op == OLt || op == OGe {
			n = new(big.Int).Sub(n, big.NewInt(1))
		}
		return propKey{a: a, b: -1, k: n.String()}, op == OGt || op == OGe, true
	}
	if op == OLt || op == OGe {
		a, b = b, a
	}
	return propKey{a: a, b: b}, op == OLt || op == OGt, true
}

// rep is the value a truth is kept under.
func (t *takenCtx) rep(c V) V {
	if s, ok := t.says[c]; ok {
		return s.v
	}
	return c
}

// truthOf is what is known of c on this path.
func (h *lockState) truthOf(t *takenCtx, c V) (int64, bool) {
	b, ok := h.truth[t.rep(c)]
	if ok && t.says[c].not {
		b = 1 - b
	}
	return b, ok
}

// learn says c is b on this path.
func (h *lockState) learn(t *takenCtx, c V, b int64) {
	if t.says[c].not {
		b = 1 - b
	}
	h.truth[t.rep(c)] = b
}

// A LOOP THAT CAN BE SEEN TO END goes on to what is after it whatever a path knows, so what chose to run it is nothing to what is held (deciding). Its end is seen where a round comes to it by choices that no path knows beforehand: each made in
// the loop, of what no path keeps, and asked once. Every other loop may be found, by what a path knows, to come to no end.
func (t *takenCtx) ends(s *Stmt) bool {
	if PlantLoopsEndUnseen {
		return false
	}
	if t.ended == nil {
		t.ended = map[*Stmt]bool{}
	}
	if e, ok := t.ended[s]; ok {
		return e
	}
	t.ended[s] = false
	in := t.within[s]
	// free is of a truth that is made anew each round and that no path knows
	free := func(c V) bool {
		d := t.w.def[c]
		if d == nil || !in[c] || t.uses[c] != 1 || t.often[t.rep(c)] > 0 && t.often[t.rep(c)] != 1 {
			return false
		}
		switch d.Op {
		case OLt, OLe, OGt, OGe:
			return true
		case OEq, ONe:
			return t.unkept(d.Args[0]) || t.unkept(d.Args[1])
		case OCall:
			return !isNull(d.Name)
		}
		return false
	}
	var reaches func(r *Region) bool
	// may is which of true and false c can be, by free choices
	var may func(c V) (yes, no bool)
	may = func(c V) (yes, no bool) {
		if free(c) {
			return true, true
		}
		d := t.w.def[c]
		if d == nil || !in[c] || t.uses[c] != 1 {
			return false, false
		}
		switch d.Op {
		case ONot:
			no, yes = may(d.Args[0])
		case OIf:
			if len(d.Res) != 1 {
				break
			}
			y, n := may(d.Args[0])
			for k, b := range d.Sub {
				if (k == 0 && y || k == 1 && n) && b.T == TYield && reaches(b) {
					a := b.Args[0]
					if e := t.w.def[a]; e != nil && e.Op == OConst && e.Lit != nil && e.Lit.Kind == core.KBool {
						yes, no = yes || e.Lit.Int != 0, no || e.Lit.Int == 0
						continue
					}
					p, q := may(a)
					yes, no = yes || p, no || q
				}
			}
		}
		return yes, no
	}
	reaches = func(r *Region) bool {
		for i := range r.Stmts {
			switch s := &r.Stmts[i]; s.Op {
			case OIf:
				y, n := may(s.Args[0])
				if !(y && reaches(s.Sub[0]) || n && reaches(s.Sub[1])) {
					return false
				}
			case OLoop:
				if !t.ends(s) {
					return false
				}
			}
		}
		switch r.T {
		case TYield, TBreak:
			return true
		case TBranch:
			y, n := may(r.Cond)
			return y && reaches(r.Then) || n && reaches(r.Else)
		}
		return false
	}
	t.ended[s] = reaches(s.Sub[0])
	return t.ended[s]
}

// PlantLoopsEndUnseen takes every loop for one that may come to no end, as before (TestWhatIsHeldOverChoicesIsWalkedOnce), and PlantLoopsAllEnd none (TestWhatIsTakenIsAskedOnce).
var PlantLoopsEndUnseen, PlantLoopsAllEnd bool

// unkept is of a value that no path keeps: a number that is computed, read or answered.
func (t *takenCtx) unkept(v V) bool {
	d := t.w.def[v]
	if d == nil {
		return false
	}
	switch d.Op {
	case OConst, OEq, ONe, ONot, OIf, OLoop:
		return false
	case OThe:
		return t.unkept(d.Args[0])
	case OCall:
		return !isNull(d.Name)
	}
	return true
}

// ledTo has h know the choices that led to where it is, each made in the round it is in: memory asked for in the second arm of a choice was asked for where the first was not taken.
func (t *takenCtx) ledTo(h *lockState) {
	if PlantLedToUnknown {
		return
	}
	var find func(r *Region) bool
	find = func(r *Region) bool {
		if r == h.at.r {
			return true
		}
		for i := range r.Stmts {
			for k, b := range r.Stmts[i].Sub {
				if find(b) {
					if s := &r.Stmts[i]; s.Op == OIf {
						h.learn(t, s.Args[0], truth(k == 0))
					}
					return true
				}
			}
		}
		if r.T == TBranch {
			for k, b := range []*Region{r.Then, r.Else} {
				if find(b) {
					h.learn(t, r.Cond, truth(k == 0))
					return true
				}
			}
		}
		return false
	}
	find(t.f.Body)
}

// PlantLedToUnknown begins a path with no knowledge of how it was come to, as before (TestAChoiceAskedAgainIsTheSame).
var PlantLedToUnknown bool
