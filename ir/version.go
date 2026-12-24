package ir

// WHAT A FUNCTION LEAVES IN A TABLE IT IS LENT IS THAT TABLE'S OWN STORAGE (lentwhole-2026-12-24). A host that lends a table, or is lent one for a function's sake, hands no value on: what the
// function leaves is read from the storage afterwards. So a value given back there is a version of the table, or is written into it (eval's giveBack).

// A Lineage says of the values of a region which are versions of which buffer: the same storage, by the statements between.
type Lineage struct {
	def  map[V]*Stmt
	at   map[V]int         // which of its statement's results, or of its region's parameters
	loop map[V]*Stmt       // a loop's parameter's loop
	pi   map[V]V           // a π's value
	from func(V) (V, bool) // what a call was lent, where v is what it gives back
}

// LineageOf reads r, and all in it; from says what a call's result is the buffer of, where the caller knows.
func LineageOf(r *Region, from func(V) (V, bool)) *Lineage {
	l := &Lineage{def: map[V]*Stmt{}, at: map[V]int{}, loop: map[V]*Stmt{}, pi: map[V]V{}, from: from}
	(&Func{Body: r}).Walk(func(r *Region) {
		for _, p := range r.Pis {
			l.pi[p.V] = p.Of
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for k, v := range s.Res {
				l.def[v], l.at[v] = s, k
			}
			if s.Op == OLoop {
				for k, p := range s.Sub[0].Params {
					l.loop[p], l.at[p] = s, k
				}
			}
		}
	})
	return l
}

// Version says that v is a version of the buffer of on every way to it: false where that is not seen.
func (l *Lineage) Version(v, of V) bool {
	seen := map[V]bool{}
	var is func(v V) bool
	all := func(es [][]V, k int) bool {
		for _, e := range es {
			if k >= len(e) || !is(e[k]) {
				return false
			}
		}
		return true
	}
	is = func(v V) bool {
		if v == of || seen[v] { // a loop's variable is one where all it is given are, itself supposed
			return true
		}
		if x, ok := l.pi[v]; ok {
			return is(x)
		}
		if x, ok := l.from(v); ok {
			return is(x)
		}
		k := l.at[v]
		if s := l.loop[v]; s != nil {
			seen[v] = true
			return k < len(s.Args) && is(s.Args[k]) && all(exitsOf(s.Sub[0], TContinue), k)
		}
		s := l.def[v]
		if s == nil {
			return false
		}
		switch s.Op {
		case OSet, OInsert, OFreeze, OThe:
			return is(s.Args[0])
		case OIf:
			for _, sub := range s.Sub {
				if !all(exitsOf(sub, TYield), k) {
					return false
				}
			}
			return true
		case OLoop:
			return all(exitsOf(s.Sub[0], TBreak), k)
		}
		return false
	}
	return is(v)
}

// Made says that v is a table made in the region: no storage of another's.
func (l *Lineage) Made(v V) bool {
	for {
		s := l.def[v]
		if s == nil {
			return false
		}
		switch s.Op {
		case OSet, OInsert, OFreeze, OThe:
			v = s.Args[0]
		case ONew, OArray, OTabulate, OGlobal:
			return true
		default:
			return false
		}
	}
}
