package ir

import "oroboros/emit"

// A TABLE'S LENGTH IS SAID WHERE WAYS MEET (carried-research step 6, lengths-2026-12-14). An integer's type is its range; a table's is its elements', and of its length the text said nothing, so a `len` of 55 was 55 for no reason there is in the text. A statement that makes a table says how long it is. Where one is from more ways than one, a loop's
// variable, a choice's or a loop's result, an argument, a call's result, the text says the length's range, `(long (%v lo hi) …)` on the function, as it says an integer's there, and who reads the text asks it of each way in (ir/judge). Of those only that a `len` is of. No printer reads it.

// sayLengths puts on f the length's range of each table that a length is read of and no one statement gives.
func (f *Func) sayLengths(tg *emit.Target, fs []fact) {
	f.Long = nil
	if PlantLengthUnsaid {
		return
	}
	from := map[V][]V{} // where a table's length is from
	meets := map[V]bool{}
	var want []V
	flow := func(args, into []V) {
		for k, a := range args {
			if k < len(into) {
				from[into[k]], meets[into[k]] = append(from[into[k]], a), true
			}
		}
	}
	if f.Internal { // an entry's argument is its caller's, and what its `where` says is assumed in the body
		for _, p := range f.Params {
			meets[p] = true
		}
	}
	f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			from[p.V] = append(from[p.V], p.Of)
		}
		for i := range r.Stmts {
			switch s := &r.Stmts[i]; s.Op {
			case OLen:
				want = append(want, s.Args[0])
			case OFreeze, OSet, OThe:
				from[s.Res[0]] = append(from[s.Res[0]], s.Args[0])
			case OLoop:
				body := s.Sub[0]
				flow(s.Args, body.Params)
				for _, args := range ownExits(body, TContinue) {
					flow(args, body.Params)
				}
				for _, args := range ownExits(body, TBreak) {
					flow(args, s.Res)
				}
			case OIf:
				for _, sub := range s.Sub {
					for _, args := range ownExits(sub, TYield) {
						flow(args, s.Res)
					}
				}
			case OCall:
				for _, v := range s.Res {
					meets[v] = true
				}
			}
		}
	})
	seen := map[V]bool{}
	for len(want) > 0 {
		v := want[len(want)-1]
		want = want[:len(want)-1]
		if seen[v] {
			continue
		}
		seen[v] = true
		want = append(want, from[v]...)
		if !meets[v] || !isTable(f.Types[v]) || int(v) >= len(fs) || !fs[v].hasLn {
			continue
		}
		l := fs[v].ln
		lo, ok := l.lo.i64()
		hi, ok2 := l.hi.i64()
		if l.bot || l.nlo || l.phi || !ok || !ok2 || lo <= 0 && hi >= tg.MaxLenOf() {
			continue
		}
		if f.Long == nil {
			f.Long = map[V][2]int64{}
		}
		f.Long[v] = [2]int64{lo, hi}
	}
}

// PlantLengthUnsaid says no table's length, as before (TestATablesLengthIsSaidWhereWaysMeet).
var PlantLengthUnsaid bool
