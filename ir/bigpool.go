package ir

import "github.com/hamzamez/Oroboros/core"

// A LOOP'S INTEGERS LIVE IN OBJECTS THAT GO ROUND WITH IT (pidigits-2026-12-13). reuseBig writes a result into the object of one of its own operands, where that operand is a loop's variable and dies.
// What a round computes on the way, the terms of `4 * q + r - t < d * t`, was a fresh object each, and the digits of π took 2.1 times as long as by hand, all of it storage.
//
// THE ALGEBRA is register allocation (Chaitin 1981; on SSA, where interference is chordal and the greedy choice along dominance is optimal, Hack 2006) with one thing more, that the registers are carried
// by the loop. An object is OWNED by one name at a time. A round begins with the objects of the loop's owned variables and K spare ones, and
//   - an operation takes a spare one for its result, or, the host's contract allowing a receiver to be an operand, that of an operand which dies at it;
//   - a name that dies gives its object back;
//   - a continue hands the owned variables' objects and the spare ones to the next round.
// No step makes an object or loses one, so on every path to a continue as many are spare as at the head, K, and K is the most that are asked for at once over the paths. So a round makes none. The spare
// ones are K more variables of the loop, whose value no one reads: which object is spare differs from round to round, and the variables' simultaneous assignment is the permutation.
//
// WHAT MAY NOT GO ROUND: an object something else may hold, one stored, yielded by a conditional, given to another loop or to a host that answers an integer or has an effect. The names that own are the
// greatest set closed under this, with the loop's variables that hold them.

// PlantPoolLive gives an object back where it is read again (TestALoopsIntegersGoRound).
var PlantPoolLive bool

// PlantPoolStored lets an object go round that a conditional or a table holds (the same).
var PlantPoolStored bool

// PlantNoPool makes an object for each result that is no operand's, as before (the same counts them).
var PlantNoPool bool

// bigBorrows are the operations that read an integer and keep nothing of it.
var bigBorrows = map[string]bool{"big&": true, "big|": true, "big⊕": true, "big~": true, "big<<": true, "big>>": true, "big-mod": true}

type pool struct {
	u      *reuse
	l      *Stmt
	body   *Region
	owned  map[int]bool // the loop's variables that own their objects
	root   map[V]V      // a name's first: what a π, a fit or a destination renames
	class  map[V]map[V]bool
	made   map[V]*Stmt // the operations of the round whose results go round, by root
	slot   map[*Region][]V
	demand int
	grow   bool
}

// spare adds the loop's spare objects and has its round's operations take them; false where nothing goes round but what reuseBig does.
func (u *reuse) pooled(l *Stmt, pre map[*Stmt][]Stmt) bool {
	if PlantNoPool || u.tg.Prims.At("big-of!").Name == "" || u.tg.Prims.At("big-of").Name == "" {
		return false
	}
	p := &pool{u: u, l: l, body: l.Sub[0], owned: map[int]bool{}, root: map[V]V{}, class: map[V]map[V]bool{}, made: map[V]*Stmt{}}
	if !p.structured(p.body) {
		return false
	}
	p.names()
	p.owners()
	if len(p.made) == 0 {
		return false
	}
	p.grow = true
	p.walk(p.body, nil, p.atHead(), 0)
	if p.demand == 0 || p.demand > 16 {
		return false
	}
	p.grow = false
	var spare []V
	for k := 0; k < p.demand; k++ {
		zero, obj, v := u.f.fresh("int"), u.f.fresh("big"), u.f.fresh("big")
		pre[l] = append(pre[l], Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zero}}, Stmt{Op: OCall, Name: "big-of", Args: []V{zero}, Res: []V{obj}})
		l.Args = append(l.Args, obj)
		p.body.Params = append(p.body.Params, v)
		if p.body.Binders != nil {
			p.body.Binders = append(p.body.Binders, "")
		}
		spare = append(spare, v)
	}
	p.slot = map[*Region][]V{}
	p.walk(p.body, spare, p.atHead(), 0)
	for r, vs := range p.slot {
		r.Args = append(r.Args, vs...)
	}
	return true
}

// structured is whether the round leaves only by its branches: an `if` with an exit in it is left as it is.
func (p *pool) structured(r *Region) bool {
	for i := range r.Stmts {
		if s := &r.Stmts[i]; s.Op == OIf {
			for _, q := range s.Sub {
				if len(ownExits(q, TContinue))+len(ownExits(q, TBreak)) > 0 || !p.structured(q) {
					return false
				}
			}
		}
	}
	return r.T != TBranch || p.structured(r.Then) && p.structured(r.Else)
}

// regions visits the round's own regions: the body, its arms and its conditionals', and not what runs again inside it.
func (p *pool) regions(r *Region, f func(*Region)) {
	f(r)
	for i := range r.Stmts {
		if s := &r.Stmts[i]; s.Op == OIf {
			for _, q := range s.Sub {
				p.regions(q, f)
			}
		}
	}
	if r.T == TBranch {
		p.regions(r.Then, f)
		p.regions(r.Else, f)
	}
}

// names finds each integer's first name and the names of it.
func (p *pool) names() {
	var first func(v V) V
	first = func(v V) V {
		for {
			v = p.u.obj(v)
			s := p.u.def[v]
			if s == nil || s.Op != OCall || len(s.Args) == 0 {
				return v
			}
			if _, dest := destSource(s.Name); !dest && s.Name != "big-of!" && s.Name != "big-fit" && s.Name != "big-fit-signed" {
				return v
			}
			v = s.Args[0]
		}
	}
	for v, ty := range p.u.f.Types {
		if ty != "big" {
			continue
		}
		r := first(V(v))
		p.root[V(v)] = r
		if p.class[r] == nil {
			p.class[r] = map[V]bool{}
		}
		p.class[r][V(v)] = true
	}
}

// first is v's object's first name.
func (p *pool) first(v V) V {
	if r, ok := p.root[v]; ok {
		return r
	}
	return v
}

// owners is the greatest set of variables and results that own their objects: the one fixed point's (release.go, ownership; ownership-research §4 step 4),
// of the results a round may compute into an object of its own. PlantOwnersOwn asks this pass's own rules, as before.
func (p *pool) owners() {
	if PlantOwnersOwn {
		p.ownersOwn()
		return
	}
	u := p.u
	if u.objs == nil {
		u.objs = newObjCtx(u.tg, u.f)
		u.own = u.objs.ownership()
	}
	for j, v := range p.body.Params {
		if u.f.Types[v] == core.BigType && j < len(p.l.Args) && u.own[u.objs.rootOf(v)] {
			p.owned[j] = true
		}
	}
	for r, s := range p.candidates() {
		if u.own[u.objs.rootOf(r)] {
			p.made[r] = s
		}
	}
	p.round()
}

// candidates are the round's operations that may compute into an object of the pool: one with a destination form, and a word's inclusion the next round has.
func (p *pool) candidates() map[V]*Stmt {
	handed := map[V]bool{}
	for _, args := range ownExits(p.body, TContinue) {
		for _, a := range args {
			handed[p.first(a)] = true
		}
	}
	out := map[V]*Stmt{}
	p.regions(p.body, func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || len(s.Res) != 1 {
				continue
			}
			// A WORD'S OBJECT IS GO'S, unless the next round has it: `big.NewInt(k)` that nothing keeps is on the stack and costs nothing, and written into an object of the heap it made 200! 1.2 times as long
			if d, ok := bigDest[s.Name]; ok && p.u.tg.Prims.At(d).Name != "" || s.Name == "big-of" && handed[s.Res[0]] {
				out[s.Res[0]] = s
			}
		}
	})
	return out
}

// ownersOwn is owners by this pass's own rules, before the one fixed point.
func (p *pool) ownersOwn() {
	for j, v := range p.body.Params {
		if p.u.f.Types[v] == "big" && j < len(p.l.Args) && p.u.fresh(p.l.Args[j]) != nil {
			p.owned[j] = true
		}
	}
	p.made = p.candidates()
	p.round()
}

// round keeps of the owners those whose objects go round with this loop (the pool's law: the registers are carried by the loop): an object owned may
// be handed on only through this round's choices, to a variable of the next round that holds it alone, or out at the break; given to an inner loop,
// a host, a table or another region it is not the round's.
func (p *pool) round() {
	param := map[V]int{}
	for j, v := range p.body.Params {
		if p.owned[j] {
			param[v] = j
		}
	}
	// what each object meets: an escape, or a variable of the next round
	for changed := true; changed; {
		changed = false
		drop := func(v V) {
			r := p.first(v)
			if j, ok := param[r]; ok && p.owned[j] {
				delete(p.owned, j)
				changed = true
			}
			if p.made[r] != nil {
				delete(p.made, r)
				changed = true
			}
		}
		owns := func(v V) bool {
			r := p.first(v)
			j, is := param[r]
			return is && p.owned[j] || p.made[r] != nil
		}
		var visit func(r *Region, own bool)
		visit = func(r *Region, own bool) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				for k, a := range s.Args {
					if p.u.f.Types[a] == "big" && !p.borrows(s, k) {
						drop(a)
					}
				}
				for _, q := range s.Sub {
					visit(q, own && s.Op == OIf)
				}
			}
			switch {
			case r.T == TBranch:
				visit(r.Then, own)
				visit(r.Else, own)
			case r.T == TContinue && own:
				seen := map[V]bool{}
				for j, a := range r.Args {
					if j >= len(p.body.Params) || p.u.f.Types[p.body.Params[j]] != "big" {
						continue
					}
					if !owns(a) || seen[p.first(a)] { // the variable holds what is not its own
						if p.owned[j] {
							delete(p.owned, j)
							changed = true
						}
					}
					if !p.owned[j] || seen[p.first(a)] {
						drop(a)
					}
					seen[p.first(a)] = true
				}
			case r.T == TBreak && own: // the loop is over, and nothing is written after
			default:
				for _, a := range r.Args {
					if p.u.f.Types[a] == "big" && !PlantPoolStored {
						drop(a)
					}
				}
			}
		}
		visit(p.body, true)
	}
}

// apart is whether the host computes s into an operand's object by leaving its storage: math/big's product and quotient of two long integers write where neither is (nat.mul and nat.divLarge, `z = nil`
// where z is an operand), so the object kept would be an empty one. By a word, which `big-of` made, they compute in place.
func (p *pool) apart(s *Stmt) bool {
	if s.Name != "big*" && s.Name != "big/" && s.Name != "big%" {
		return false
	}
	word := func(v V) bool {
		d := p.u.def[p.u.obj(v)]
		return d != nil && d.Op == OCall && (d.Name == "big-of" || d.Name == "big-of!")
	}
	return !word(s.Args[1]) && (s.Name != "big*" || !word(s.Args[0]))
}

// borrows is whether s reads its k-th operand and keeps nothing of it.
func (p *pool) borrows(s *Stmt, k int) bool {
	if s.Op != OCall {
		return PlantPoolStored && s.Op == OSet
	}
	if _, ok := bigDest[s.Name]; ok || bigBorrows[s.Name] || s.Name == "big-fit" || s.Name == "big-fit-signed" {
		return true
	}
	if _, ok := destSource(s.Name); ok {
		return k > 0
	}
	if !p.u.tg.Prims.At(s.Name).Pure || len(s.Sub) > 0 {
		return false
	}
	for _, v := range s.Res { // a host's function that answers no object keeps none of what it was given
		if t := p.u.f.Types[v]; t != "bool" && t != "string" && !isInt(t) {
			return false
		}
	}
	return len(s.Res) > 0
}

// atHead are the names that own an object when a round begins.
func (p *pool) atHead() []V {
	var out []V
	for j, v := range p.body.Params {
		if p.owned[j] {
			out = append(out, v)
		}
	}
	return out
}

// walk gives the round's operations their objects along each path. spare are the objects no one owns, each by a name of it; held the names that own one, of those this region may give back. Where the demand
// is being found there are none to begin with, and one asked for where none is spare is made (made of them on the path).
func (p *pool) walk(r *Region, spare, held []V, made int) ([]V, int) {
	spare = append([]V(nil), spare...)
	release := func(i int) { // what nothing reads from statement i on
		var still []V
		for _, v := range held {
			c := p.class[p.first(v)]
			if readsIn(r.Stmts[i:], c) || readsExit(r, c) {
				still = append(still, v)
			} else {
				spare = append(spare, v)
			}
		}
		held = still
	}
	if r != p.body {
		release(0)
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		if s.Op == OIf { // what dies in it dies after it, and what its arms take they give back
			most := made
			for _, q := range s.Sub {
				_, m := p.walk(q, spare, nil, made)
				most = max(most, m)
			}
			for ; made < most; made++ {
				spare = append(spare, -1)
			}
			release(i + 1)
			continue
		}
		mine := len(s.Res) == 1 && p.made[s.Res[0]] == s
		was := len(spare)
		if PlantPoolLive && mine {
			release(min(i+2, len(r.Stmts)))
		} else if !mine || !p.apart(s) {
			release(i + 1)
		}
		if !mine {
			continue
		}
		v := s.Res[0]
		if len(spare) == 0 {
			if !p.grow { // cannot be: the demand is the most any path asks for
				panic("a loop's spare objects are fewer than its round asks for")
			}
			spare = append(spare, -1)
			made++
		}
		k := len(spare) - 1
		for j := was; j < len(spare); j++ { // an operand's that dies here, its first
			if len(s.Args) > 0 && spare[j] >= 0 && p.first(spare[j]) == p.first(s.Args[0]) {
				k = j
			}
		}
		o := spare[k]
		spare = append(spare[:k:k], spare[k+1:]...)
		if !p.grow {
			d := "big-of!"
			if s.Name != "big-of" {
				d = bigDest[s.Name]
			}
			s.Name, s.Args = d, append([]V{o}, s.Args...)
		}
		if p.class[p.first(v)] == nil {
			continue
		}
		held = append(held, v)
		release(i + 1) // a result no one reads
	}
	p.demand = max(p.demand, made)
	switch r.T {
	case TBranch:
		p.walk(r.Then, spare, held, made)
		p.walk(r.Else, spare, held, made)
	case TContinue:
		if p.slot != nil {
			if len(spare) != p.demand {
				panic("a loop's round keeps or loses an object")
			}
			p.slot[r] = spare
		}
	}
	return spare, made
}

// insertBefore puts each loop's spare objects' first makings before it.
func insertBefore(f *Func, pre map[*Stmt][]Stmt) {
	if len(pre) == 0 {
		return
	}
	f.Walk(func(r *Region) {
		n := 0
		for i := range r.Stmts {
			n += len(pre[&r.Stmts[i]])
		}
		if n == 0 {
			return
		}
		out := make([]Stmt, 0, len(r.Stmts)+n)
		for i := range r.Stmts {
			out = append(append(out, pre[&r.Stmts[i]]...), r.Stmts[i])
		}
		r.Stmts = out
	})
}
