package ir

import "github.com/hamzamez/oroboros/emit"

// A TABLE'S LENGTH IS SAID WHERE THE READING IS CUT (carried-research step 6, lengths-2026-12-14). An integer's type is its range; a table's is its elements', and of its length the text said nothing, so a `len` of 55 was 55 for no reason there is in the text. A statement that makes a table says how long it is, and one from a choice or a loop is as
// long as what each way gives. A loop's variable, an argument and a call's result are from where the reading is not: of those the text says the length's range, `(long (%v lo hi) …)` on the function, as it says an integer's there, and who reads the text asks it of what comes in (ir/judge). No printer reads it.

// knowLengths keeps on f the length's range of each table, its facts fs having one. What is cut of a function and what is joined to another takes its tables' with it (outline.go).
func (f *Func) knowLengths(tg *emit.Target, fs []fact) {
	f.Long = nil
	if PlantLengthUnsaid {
		return
	}
	for i, t := range f.Types {
		v := V(i)
		// AN UNSIGNED WORD THAT IS NOT 0, whose type says no range: a block cut out where a test of it had been answered has an arm nothing enters, and the text is to say why (reread-2026-12-26)
		if t == "u64" && i < len(fs) && !PlantUnsignedLeastUnsaid {
			if lo, ok := fs[v].v.lo.i64(); ok && lo > 0 && !fs[v].v.bot && !fs[v].v.nlo {
				if f.Long == nil {
					f.Long = map[V][2]int64{}
				}
				f.Long[v] = [2]int64{lo, NoMost}
			}
			continue
		}
		if !isTable(t) || i >= len(fs) || !fs[v].hasLn {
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

// joinLengths takes into f the lengths g's tables are of, value for value: of one both have, the least range over the two, and of any other nothing.
func (f *Func) joinLengths(g *Func) {
	for v, l := range f.Long {
		m, ok := g.Long[v]
		if !ok {
			delete(f.Long, v)
			continue
		}
		if l[1] == NoMost {
			f.Long[v] = [2]int64{min(l[0], m[0]), NoMost}
			continue
		}
		f.Long[v] = [2]int64{min(l[0], m[0]), max(l[1], m[1])}
	}
}

// saidLengths are the tables whose length the text says: those that come from where the reading is not.
func (f *Func) saidLengths() map[V]bool {
	if len(f.Long) == 0 {
		return nil
	}
	out := map[V]bool{}
	cut := func(vs []V) {
		for _, v := range vs {
			if l, known := f.Long[v]; known && l[1] != NoMost {
				out[v] = true
			}
		}
	}
	if f.Internal { // an entry's argument is its caller's, and what its `where` says is assumed in the body
		for _, v := range f.Params {
			if _, known := f.Long[v]; known {
				out[v] = true
			}
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			switch s := &r.Stmts[i]; s.Op {
			case OLoop:
				cut(s.Sub[0].Params)
			case OCall:
				cut(s.Res)
			}
		}
	})
	return out
}

// NoMost stands for the most of an unsigned word, of which only its least is said.
const NoMost = -1

// PlantUnsignedLeastUnsaid says no unsigned word's least (TestAnUnsignedWordsLeastIsSaid).
var PlantUnsignedLeastUnsaid bool

// PlantLengthUnsaid says no table's length, as before (TestATablesLengthIsSaidWhereTheReadingIsCut).
var PlantLengthUnsaid bool
