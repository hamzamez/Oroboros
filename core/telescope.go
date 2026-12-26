package core

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// A RANGE'S END MAY BE A TERM WHEREVER A HEADER WRITES A SET (telescope-2026-12-26). lo..hi is {x ∈ ℤ : lo ≤ x ≤ hi} whatever its ends are, a separation, and a header is a dependent product: a parameter's set may name the parameters
// before it (openRange), a result's all of them, a function's result those before it and the function's own. Only the first was read: `(r ∈ 0..n - 1)` and `Array(0..n - 1)` were no types, and the end of `g ∈ fn(k ∈ Nat) (0..n - 1) pure`
// was dropped, neither known of g's answers nor asked of the function given.
//
// So such a range becomes its separation where it stands, and what lifts a separation out of a former (lift.go) lifts it: F({x ∈ S : φ}) = {y ∈ F(S) : F̂(φ)(y)}.

// ends is what a parameter's own set says of it, a side nil where it says nothing.
type ends struct{ lo, hi *big.Int }

// opened is set with each range in it that ends at a term over names as its separation. Its base is the range between what the names' own sets say of the ends; one of a table's elements is what they are held in, so there it is found or the range is left as it was
// written, and refused.
func opened(set Expr, names map[string]bool, known map[string]ends) Expr {
	if PlantTelescopeRefused {
		return set
	}
	var in func(e Expr, held bool) Expr
	in = func(e Expr, held bool) Expr {
		if x, s, phi, ok := separation(e); ok {
			a := e.(*Apply)
			return &Apply{Pos: a.Pos, Fn: a.Fn, Args: []Expr{&Var{Name: x}, in(s, held), phi}, No: a.No}
		}
		a, ok := e.(*Apply)
		if !ok || isArrow(e) {
			return e
		}
		v, ok := a.Fn.(*Var)
		if !ok {
			return e
		}
		if v.Name != "int" {
			out := *a
			out.Args = make([]Expr, len(a.Args))
			for i, x := range a.Args {
				out.Args[i] = in(x, held || v.Name != "tuple")
			}
			return &out
		}
		base, phi, ok := openRange(e, &Var{Name: endBinder}, names)
		if !ok {
			return e
		}
		b := base.(*Apply)
		for i, end := range a.Args {
			if literalEnd(end) {
				continue
			}
			at := endsOf(end, known).lo
			if i == 1 {
				at = endsOf(end, known).hi
			}
			if at != nil {
				b.Args[i] = &Lit{T: IntLiteral(at.String())}
			} else if held {
				return e
			}
		}
		return &Apply{Pos: a.Pos, Fn: &Var{Name: SepName}, Args: []Expr{&Var{Name: endBinder}, base, phi}}
	}
	return in(set, false)
}

// fileNumbers are the constants of a file that are integers, `CAP = 16`, each by the ones it is computed of: what a set that ends at `CAP * n - 1` is held in.
func fileNumbers(decls []Decl) map[string]ends {
	out := map[string]ends{}
	for again := true; again && !PlantFileNumbersUnread; {
		again = false
		for _, dc := range decls {
			d, ok := dc.(*DefDecl)
			if !ok {
				continue
			}
			if _, done := out[d.Name]; done {
				continue
			}
			v := d.Value
			if a, ok := v.(*Apply); ok && len(a.Args) == 2 {
				if the, ok := a.Fn.(*Var); ok && the.Name == "the" {
					v = a.Args[1]
				}
			}
			if e := endsOf(v, out); e.lo != nil && e.hi != nil && e.lo.Cmp(e.hi) == 0 {
				out[d.Name], again = e, true
			}
		}
	}
	return out
}

// numbersOf are the names of a header that are no parameter's, but the file's numbers.
func numbersOf(names map[string]bool) map[string]bool {
	out := map[string]bool{}
	for n, parameter := range names {
		if !parameter {
			out[n] = false
		}
	}
	return out
}

// headerNames says a header gives a name of its own to n.
func headerNames(c *Claim, n string) bool {
	for _, p := range c.Params {
		if p.Name == n {
			return true
		}
	}
	return false
}

// PlantFileNumbersUnread knows no constant of the file where a header's sets are read, as before (TestAnEndIsATermWhereverASetIsWritten).
var PlantFileNumbersUnread bool

// endBinder binds the element of a separation that was written as a range: no name of a program's, so it captures none, and a message shows the range (shownRange).
const endBinder = "#in"

// shownRange is such a separation as the program wrote it: an end is the one its formula states, or the base's.
func shownRange(base string, phi *Term) string {
	lo, hi := "", ""
	if f := strings.Fields(base); len(f) == 3 && f[0] == "int" {
		lo, hi = f[1], f[2]
	}
	var read func(t *Term)
	read = func(t *Term) {
		switch a := t.Kids; {
		case t.Kind != KApp:
		case len(a) == 3 && a[0].Kind == KName && a[0].Name == "<=" && a[1].Kind == KName && a[1].Name == endBinder:
			hi = showAt(a[2], pRange+1)
		case len(a) == 3 && a[0].Kind == KName && a[0].Name == "<=" && a[2].Kind == KName && a[2].Name == endBinder:
			lo = showAt(a[1], pRange+1)
		default:
			for _, k := range a {
				read(k)
			}
		}
	}
	read(phi)
	return strings.TrimPrefix(lo, "-inf") + ".." + strings.TrimPrefix(hi, "+inf")
}

// endsOf is what is known of a term from what is known of its names: interval arithmetic, of the operations an end is computed with.
func endsOf(e Expr, known map[string]ends) ends {
	switch e := e.(type) {
	case *Lit:
		if v, ok := EvalEndpoint(e.T); ok {
			return ends{v, v}
		}
	case *Var:
		return known[e.Name]
	case *Apply:
		op, ok := e.Fn.(*Var)
		if !ok || len(e.Args) != 2 {
			return ends{}
		}
		a, b := endsOf(e.Args[0], known), endsOf(e.Args[1], known)
		of := func(x, y *big.Int) *big.Int {
			if x == nil || y == nil {
				return nil
			}
			v, _ := endpoint2(op.Name, x, y)
			return v
		}
		switch op.Name {
		case "+":
			return ends{of(a.lo, b.lo), of(a.hi, b.hi)}
		case "-":
			return ends{of(a.lo, b.hi), of(a.hi, b.lo)}
		case "*":
			var out ends
			for _, v := range []*big.Int{of(a.lo, b.lo), of(a.lo, b.hi), of(a.hi, b.lo), of(a.hi, b.hi)} {
				if v == nil {
					return ends{}
				}
				if out.lo == nil || v.Cmp(out.lo) < 0 {
					out.lo = v
				}
				if out.hi == nil || v.Cmp(out.hi) > 0 {
					out.hi = v
				}
			}
			return out
		case "pow":
			if a.lo != nil && b.lo != nil && a.lo == a.hi && b.lo == b.hi {
				v := of(a.lo, b.lo)
				return ends{v, v}
			}
		}
	}
	return ends{}
}

// saidEnds is what a parameter's set says of it: a range's ends, an open one's what its terms can be.
func saidEnds(set Expr, known map[string]ends) ends {
	if _, s, _, ok := separation(set); ok {
		return saidEnds(s, known)
	}
	a, ok := set.(*Apply)
	if !ok || len(a.Args) != 2 {
		return ends{}
	}
	if v, ok := a.Fn.(*Var); !ok || v.Name != "int" {
		return ends{}
	}
	return ends{endsOf(a.Args[0], known).lo, endsOf(a.Args[1], known).hi}
}

// arrowLifted is a function's set with its result's separations lifted: f ∈ Π(u ∈ S). {x ∈ R : φ} is f ∈ Π(u ∈ S). R with ∀ u ∈ S : φ(f(u)), a sentence of the `where`, as a result between two numbers already is (arrowCodomain). It was erased with nothing said.
func arrowLifted(set Expr, name string, names map[string]bool, known map[string]ends) (Expr, Expr) {
	if x, s, phi, ok := separation(set); ok {
		s, claim := arrowLifted(s, name, names, known)
		if claim == nil {
			return set, nil
		}
		a := set.(*Apply)
		return &Apply{Pos: a.Pos, Fn: a.Fn, Args: []Expr{&Var{Name: x}, s, phi}, No: a.No}, claim
	}
	if !isArrow(set) || PlantArrowSeparationErased {
		return set, nil
	}
	a := set.(*Apply)
	sets, ok := a.Args[0].(*Apply)
	if !ok || len(a.Args) != 4 {
		return set, nil
	}
	own := a.Args[3].(*Apply).Args
	inner, us := map[string]bool{}, make([]Expr, len(own))
	for n, parameter := range names {
		inner[n] = parameter
	}
	for i, n := range own {
		u := n.(*Lit).T.Str
		if u == name { // the function's own name, which the sentence is of
			return set, nil
		}
		inner[u], us[i] = true, &Var{Name: u}
	}
	r, claim := lifted(opened(a.Args[1], inner, known), &Apply{Fn: &Var{Name: name}, Args: us})
	if claim == nil {
		return set, nil
	}
	for i := len(us) - 1; i >= 0; i-- {
		claim = &Apply{Fn: &Var{Name: ForallName}, Args: []Expr{ranged(sets.Args[i]), &Lam{Params: []string{own[i].(*Lit).T.Str}, Body: claim}}}
	}
	return &Apply{Pos: a.Pos, Fn: a.Fn, Args: []Expr{a.Args[0], r, a.Args[2], a.Args[3]}, No: a.No}, claim
}

// AppliedAt is the mark of what a function's argument is, by its place from 0: (#member "#applied:1" f "S" (fn (u₁ … uₙ) φ)) says f is applied where u₂ ∈ S and φ alone. It is no claim of f, whose set says nothing of it elsewhere: it is owed where f is applied (id_T ∘ f ∘ id_S).
const AppliedAt = "#applied:"

// domainsLifted is, of a function's set, what its arguments are said to be beyond a range of constants, `fn(i ∈ 0..len(a) - 1)` and `fn(e ∈ Even)`, each a sentence marked so. They were dropped with nothing said.
func domainsLifted(set Expr, name string, names map[string]bool, known map[string]ends) Expr {
	for {
		_, s, _, ok := separation(set)
		if !ok {
			break
		}
		set = s
	}
	if !isArrow(set) || PlantArrowConditionDropped || name == "" {
		return nil
	}
	a := set.(*Apply)
	sets, ok := a.Args[0].(*Apply)
	if !ok || len(a.Args) != 4 {
		return nil
	}
	own := a.Args[3].(*Apply).Args
	inner, us := map[string]bool{}, make([]string, len(own))
	for n, parameter := range names {
		inner[n] = parameter
	}
	for i, n := range own {
		us[i] = n.(*Lit).T.Str
		if us[i] == name { // the function's own name, which the sentence is of
			return nil
		}
	}
	var all Expr
	for i, s := range sets.Args {
		if i >= len(us) || isArrow(s) {
			break
		}
		base, claim := lifted(opened(s, inner, known), &Var{Name: us[i]})
		inner[us[i]] = true
		if claim != nil {
			said := &Apply{Fn: &Var{Name: MemberName}, Args: []Expr{&Lit{T: Str(fmt.Sprintf("%s%d", AppliedAt, i))}, &Var{Name: name}, base, &Lam{Params: us, Body: claim}}}
			if all == nil {
				all = said
			} else {
				all = &And{Xs: []Expr{all, said}}
			}
		}
	}
	return all
}

// AppliedTo are a condition's sentences of what the function f is applied to: each argument's place, its set, and what is said of the arguments, a function of them.
func AppliedTo(t *Term, f string) (at []int, sets []string, says []*Term) {
	if t == nil {
		return
	}
	if IsMember(t) && strings.HasPrefix(t.Kids[1].Str, AppliedAt) {
		if t.Kids[2].Kind == KName && t.Kids[2].Name == f {
			n, _ := strconv.Atoi(t.Kids[1].Str[len(AppliedAt):])
			return []int{n}, []string{t.Kids[3].Str}, []*Term{t.Kids[4]}
		}
		return
	}
	if t.Kind == KApp {
		for _, k := range t.Kids {
			a, s, p := AppliedTo(k, f)
			at, sets, says = append(at, a...), append(sets, s...), append(says, p...)
		}
	}
	return
}

// PlantArrowConditionDropped asks nothing of an argument's set but its range of constants, as before (TestAGivenFunctionsSetsAreOwed).
var PlantArrowConditionDropped bool

// ranged is a header's set as a quantifier writes it.
func ranged(s Expr) Expr {
	switch s := s.(type) {
	case *Var:
		if s.Name == "int" {
			return &Var{Name: "Int"}
		}
	case *Apply:
		if v, ok := s.Fn.(*Var); ok && v.Name == "int" && len(s.Args) == 2 {
			return &Apply{Fn: &Var{Name: ".."}, Args: s.Args}
		}
	}
	return s
}

// PlantArrowSeparationErased drops what a function's result is said to be beyond its range, as before (TestAnEndIsATermWhereverASetIsWritten).
var PlantArrowSeparationErased bool

// PlantHandedBackUncounted counts a header's named results without the places handed back before them, as before (TestAResultsNameIsItsOwn).
var PlantHandedBackUncounted bool
