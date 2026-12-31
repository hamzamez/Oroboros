package ir

import (
	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A MAP OF TEXTS IS A MAP OF PLACES INTO A TABLE OF THEM (mapnum.go's factoring, m = t ∘ m′). Held in the map's own cells a text was a word like any other: the store over it, its key's removal and the map's
// end each let it go with nobody to end it. In a table it is that table's, by the rules a table of texts has: a store ends the word it replaces, one put that is another's too is given a share, one read that
// outlives its place is given one, and the table's end ends them all (release.go, share.go). So nothing is built for a map's texts but what the table needs and a table of numerals does not:
//
//   - IT GROWS (texts-grow) as the map does (ADR 0215), and a map(10^9) of three texts has 16 places;
//   - A REMOVAL gives the place left the last one's word, a share of it, and "" to the last, which ends the word that was there: the key's own where it was the last. Where k is absent both are the place after
//     the last, which holds "".

// textsGrow is t with more than i places, t's words in it: its storage taken where it must be larger.
const textsGrow = "texts-grow"

// firstPlaces are the places of a new map's table, as many as its slots at first.
const firstPlaces = 16

// grows says a storage operation answers the table it takes, or a larger one with what it held.
func grows(op string) bool {
	return op == "map-grow" || op == "maps-grow" || op == textsGrow || op == concatIn || op == charIn
}

// splitTextMaps factors f's maps of texts, where the target's texts have owners, and says whether it had one.
func splitTextMaps(tg *emit.Target, f *Func) (bool, error) {
	if PlantMapTextsInCells || !Textual(tg) || !termRealized(tg, shareName) || !termRealized(tg, textsGrow) {
		return false, nil
	}
	return splitMaps(tg, f, "string")
}

// mapsStay says no map of comp is a parameter, a result or given to a call: the two halves of one cross no function's boundary, which is not built, and such a function keeps its maps' texts in their cells.
func mapsStay(f *Func, comp map[V]V) bool {
	is := func(vs []V) bool {
		for _, v := range vs {
			if _, ok := comp[v]; ok {
				return true
			}
		}
		return false
	}
	if is(f.Params) {
		return false
	}
	for _, ty := range f.Results {
		if _, v, ok := core.MapTypes(ty); ok && v == "string" {
			return false
		}
	}
	stay := true
	f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			switch s.Op {
			case ONewMap, OInsert, ORead, OFreeze, OLen, OKeys, OMap, OCopyMap, OLoop, OIf:
			default:
				stay = stay && !is(s.Args) && !is(s.Res)
			}
		}
	})
	return stay
}

func freshOf(f *Func) func(string) V {
	return func(ty string) V {
		f.Types = append(f.Types, ty)
		return V(len(f.Types) - 1)
	}
}

// numberOf is the constant n.
func numberOf(f *Func, out []Stmt, n int) ([]Stmt, V) {
	v := freshOf(f)("int")
	return append(out, Stmt{Op: OConst, Lit: core.Int(int64(n)), Res: []V{v}, FromTerm: true}), v
}

// emptyTexts is to, a table of size places, "" in each.
func emptyTexts(f *Func, out []Stmt, size, to V) []Stmt {
	fresh := freshOf(f)
	ty := f.Types[to]
	made, i0 := fresh(ty), fresh("int")
	i, b, done, none, one, next, set := fresh("int"), fresh(ty), fresh("bool"), fresh("string"), fresh("int"), fresh("int"), fresh(ty)
	body := &Region{Params: []V{i, b}, Stmts: []Stmt{
		{Op: OGe, Args: []V{i, size}, Res: []V{done}, FromTerm: true},
	}, T: TBranch, Cond: done,
		Then: &Region{T: TBreak, Args: []V{b}},
		Else: &Region{Stmts: []Stmt{
			{Op: OConst, Lit: core.Str(""), Res: []V{none}, FromTerm: true},
			{Op: OSet, Args: []V{b, i, none}, Res: []V{set}, FromTerm: true},
			{Op: OConst, Lit: core.Int(1), Res: []V{one}, FromTerm: true},
			{Op: OAdd, Args: []V{i, one}, Res: []V{next}, FromTerm: true},
		}, T: TContinue, Args: []V{next, set}},
	}
	return append(out,
		Stmt{Op: ONew, Args: []V{size}, Res: []V{made}, FromTerm: true},
		Stmt{Op: OConst, Lit: core.Int(0), Res: []V{i0}, FromTerm: true},
		Stmt{Op: OLoop, Args: []V{i0, made}, Res: []V{to}, Sub: []*Region{body}, FromTerm: true})
}

// growTexts is t with a place i.
func growTexts(f *Func, out []Stmt, t, i V) ([]Stmt, V) {
	if PlantTextsUngrown {
		return out, t
	}
	g := freshOf(f)(f.Types[t])
	return append(out, Stmt{Op: OCall, Name: textsGrow, Args: []V{t, i}, Res: []V{g}, FromTerm: true}), g
}

// removeText is s, a removal from the map of places, and the words' table after it, to.
func removeText(f *Func, out []Stmt, s Stmt, t, to V) []Stmt {
	fresh := freshOf(f)
	m := s.Args[0]
	tag, j0, n, zero, one, last, some, j, c := fresh("int"), fresh("int"), fresh("int"), fresh("int"), fresh("int"), fresh("int"), fresh("bool"), fresh("int"), fresh("int")
	x, w, none := fresh("string"), fresh("string"), fresh("string")
	out = append(out,
		Stmt{Op: ORead, Args: []V{m, s.Args[1]}, Res: []V{tag, j0}, FromTerm: true},
		Stmt{Op: OLen, Args: []V{m}, Res: []V{n}, FromTerm: true},
		Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zero}, FromTerm: true},
		Stmt{Op: OConst, Lit: core.Int(1), Res: []V{one}, FromTerm: true},
		Stmt{Op: OSub, Mode: MExact, Args: []V{n, one}, Res: []V{last}, FromTerm: true},
		Stmt{Op: OEq, Args: []V{tag, zero}, Res: []V{some}, FromTerm: true},
		Stmt{Op: OIf, Args: []V{some}, Res: []V{j, c}, Sub: []*Region{{T: TYield, Args: []V{j0, last}}, {T: TYield, Args: []V{n, n}}}, FromTerm: true},
		Stmt{Op: OInsert, Name: denseMap, Args: s.Args, Res: s.Res})
	out, g := growTexts(f, out, t, c)
	mid := fresh(f.Types[t])
	out = append(out,
		Stmt{Op: OIndex, Args: []V{g, c}, Res: []V{x}, FromTerm: true},
		Stmt{Op: OCall, Name: shareName, Args: []V{x}, Res: []V{w}, FromTerm: true},
		Stmt{Op: OSet, Args: []V{g, j, w}, Res: []V{mid}, FromTerm: true})
	if PlantLastTextLeft {
		out[len(out)-1].Res = []V{to}
		return out
	}
	return append(out,
		Stmt{Op: OConst, Lit: core.Str(""), Res: []V{none}, FromTerm: true},
		Stmt{Op: OSet, Args: []V{mid, c, none}, Res: []V{to}}) // the program's, and no fill of a fresh table: it ends the word there
}

// PlantMapTextsInCells keeps a map's texts in its cells, as before: each written over or removed is lost (TestAMapEndsItsTexts).
var PlantMapTextsInCells bool

// PlantTextsUngrown leaves their table with the places it began with: the seventeenth is written past it (TestAMapEndsItsTexts).
var PlantTextsUngrown bool

// PlantLastTextLeft leaves the last place its word at a removal: a key taken out keeps its text until the place is written again (TestAMapEndsItsTexts).
var PlantLastTextLeft bool
