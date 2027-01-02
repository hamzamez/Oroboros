package ir

import (
	"math/big"

	"github.com/hamzamez/oroboros/core"
)

// WHERE A BODY IS PUT BACK IT IS STAGED AGAIN, as far as the constants of its call say (raylib's wall 66). A function compiled once is staged of arguments it does not know, and a call's constants came into its text by their names: `if k > 0 { t[k - 1] }`
// at k = 0 was `if 0 > 0 { t[0 - 1] }`, which Go refuses to compile, whether or not it ever runs. Staging chooses the arm, and so does this: an `if` or a branch whose truth value is made of constants is the arm it chooses. What is made of constants
// otherwise stays as it is: a printer folds it, and nothing reads it where the choice is made.

// PlantPutUnfolded puts a body in the place of its call as it is, as before (TestABodyPutBackIsStagedOfItsConstants).
var PlantPutUnfolded bool

// folder is the constants known in a text, and the names that go for others where an arm is chosen.
type folder struct {
	ints  map[V]*big.Int
	bools map[V]bool
	as    names
}

// constantsIn is the constants r's statements are.
func constantsIn(r *Region) *folder {
	k := &folder{ints: map[V]*big.Int{}, bools: map[V]bool{}}
	(&Func{Body: r}).Walk(func(r *Region) {
		for i := range r.Stmts {
			if r.Stmts[i].Op == OConst {
				k.made(&r.Stmts[i])
			}
		}
	})
	return k
}

// made is what s makes of constants.
func (k *folder) made(s *Stmt) {
	if len(s.Res) != 1 {
		return
	}
	v := s.Res[0]
	if s.Op == OConst {
		if s.Lit != nil && s.Lit.Kind == core.KInt {
			k.ints[v] = big.NewInt(s.Lit.Int)
		} else if s.Lit != nil && s.Lit.Kind == core.KBool {
			k.bools[v] = s.Lit.IsTrue()
		}
		return
	}
	if len(s.Args) == 1 {
		x, number := k.ints[s.Args[0]]
		b, truth := k.bools[s.Args[0]]
		switch {
		case s.Op == ONeg && number:
			k.ints[v] = new(big.Int).Neg(x)
		case s.Op == ONot && truth:
			k.bools[v] = !b
		}
		return
	}
	if len(s.Args) != 2 {
		return
	}
	x, y := k.ints[s.Args[0]], k.ints[s.Args[1]]
	if x == nil || y == nil {
		return
	}
	c := x.Cmp(y)
	switch s.Op {
	case OAdd:
		k.ints[v] = new(big.Int).Add(x, y)
	case OSub:
		k.ints[v] = new(big.Int).Sub(x, y)
	case OEq:
		k.bools[v] = c == 0
	case ONe:
		k.bools[v] = c != 0
	case OLt:
		k.bools[v] = c < 0
	case OLe:
		k.bools[v] = c <= 0
	case OGt:
		k.bools[v] = c > 0
	case OGe:
		k.bools[v] = c >= 0
	case OMul, ODiv, ORem, OMod:
		if z, ok := foldInt(s.Op, x, y); ok {
			k.ints[v] = z
		}
	}
}

// same gives v what is known of w.
func (k *folder) same(v, w V) {
	if x := k.ints[w]; x != nil {
		k.ints[v] = x
	}
	if b, ok := k.bools[w]; ok {
		k.bools[v] = b
	}
}

// enter is an arm in the place of the choice: its πs are what they are of.
func (k *folder) enter(arm *Region) {
	for _, p := range arm.Pis {
		k.as[p.V] = p.Of
	}
	arm.Pis = nil
}

// region folds r, whose statements are read in their order.
func (k *folder) region(r *Region) {
	if r == nil {
		return
	}
	for _, p := range r.Pis {
		k.same(p.V, p.Of)
	}
	var out []Stmt
	for i := range r.Stmts {
		s := r.Stmts[i]
		if s.Op == OIf && len(s.Args) == 1 && len(s.Sub) == 2 {
			arm := s.Sub[1]
			if b, ok := k.bools[s.Args[0]]; ok {
				if b {
					arm = s.Sub[0]
				}
				if k.region(arm); arm.T == TYield && len(arm.Args) == len(s.Res) {
					k.enter(arm)
					out = append(out, arm.Stmts...)
					for j, v := range s.Res {
						k.as[v] = arm.Args[j]
						k.same(v, arm.Args[j])
					}
					continue
				}
			}
			k.region(s.Sub[0])
			k.region(s.Sub[1])
			if a, b := s.Sub[0], s.Sub[1]; a.T == TYield && b.T == TYield { // what both arms are
				for j, v := range s.Res {
					if j < len(a.Args) && j < len(b.Args) {
						if x, y := k.ints[a.Args[j]], k.ints[b.Args[j]]; x != nil && y != nil && x.Cmp(y) == 0 {
							k.ints[v] = x
						}
						x, okx := k.bools[a.Args[j]]
						if y, oky := k.bools[b.Args[j]]; okx && oky && x == y {
							k.bools[v] = x
						}
					}
				}
			}
		} else {
			for _, sub := range s.Sub {
				k.region(sub)
			}
			k.made(&s)
		}
		out = append(out, s)
	}
	r.Stmts = out
	if r.T != TBranch {
		return
	}
	b, ok := k.bools[r.Cond]
	if !ok {
		k.region(r.Then)
		k.region(r.Else)
		return
	}
	arm := r.Else
	if b {
		arm = r.Then
	}
	k.region(arm)
	k.enter(arm)
	r.Stmts = append(r.Stmts, arm.Stmts...)
	r.T, r.Args, r.At, r.Cond, r.Then, r.Else = arm.T, arm.Args, arm.At, arm.Cond, arm.Then, arm.Else
}
