package ir

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A TABLE IS REPRESENTED POSITION BY POSITION (ADR 0189): ρ([0, n) → S) = [0, n) → ρ(S). The
// rung above the word is the least fixed point of supply and demand over a function's
// integers (big.go), and a table's element is one of them. A CLASS is the tables that flow
// into one another, one representation by Theorem D′, and its element ε one node more:
//
//	a store t[i] := v, a literal's entry, a rule's value        a join of v into ε
//	a read t[i]                                                 a join of ε into the read
//
// so a value held exactly and stored supplies the class, the class demands every value stored
// in it, a word among them by ι, and what is read from it is held exactly, coming back into
// the word where its own fact lies there, as any value of the rung does. Nothing is a sink by
// being stored. What is one is what was: an index, a host's word, a claim in the word, and a
// class whose representation something FIXES: the function's boundary, a host's parameter or
// result, a callback's table, a struct's field.
//
// The facts need nothing: a table's elements are the hull of what is stored, on ℤ, with no
// word assumed (interval.go's el), so a class whose stores are proven in the word stays there,
// and one whose hull leaves it is taken by the operation that left it.

// epsilonBase numbers the classes' elements apart from a function's values.
const epsilonBase V = 1 << 28

// tclassOf are a function's classes of integer tables on a target that has an integer of any
// size to hold an element in.
type tclassOf struct {
	parent   []V
	free     map[V]bool // a root whose representation nothing fixes, or fixes at ℤ
	z        map[V]bool // a root a declaration fixes at the host's integers of any size
	rows     map[V]V    // a table of tables' root: a member of its rows' class (rowsOf)
	messages []V        // the tables a message holds in ℤ
}

// rowsOf is a table of tables' row, a member of the class of every row put into or read out of t's class; -1 where t has none.
func (c *tclassOf) rowsOf(t V) V {
	if c == nil || t < 0 || int(t) >= len(c.parent) {
		return -1
	}
	if r, ok := c.rows[c.find(t)]; ok {
		return r
	}
	return -1
}

// PlantTableIsAWord reads every table as fixed at the word, as before: a prefix sum past 2⁶³
// is refused at its store (TestATableIsRepresentedPositionByPosition).
var PlantTableIsAWord bool

// PlantBoundaryClassFree reads a boundary as fixing nothing: an export's `[]int` is then a
// table of big integers inside (TestATableIsRepresentedPositionByPosition).
var PlantBoundaryClassFree bool

// integerTable says v is a table of integers, flat.
func integerTable(tg *emit.Target, ty string) bool {
	ty = unbuffer(ty)
	e, ok := strings.CutPrefix(ty, "array ")
	if !ok {
		return false
	}
	switch tg.ValueType(e) {
	case "int", core.BigType:
		return true
	case core.U64Type:
		return tg.Word.Pair && !PlantWideTableInTheWords // whose element is no pair: ℤ's
	}
	return false
}

// A MAP OF INTEGERS IS A TABLE BY ITS OWN DOMAIN (mapvalues-research §1): m : K ⇀ ℤ, its values over a run one set, the hull of
// what is inserted, so its values are a class's element as a table's are. `insert m k v` joins v into ε, a read's 'some payload
// is ε joined into the read, a literal's values join ε; a class whose hull leaves the words is ℤ's, `(map K int)` `(map K big)`.
// PlantMapValuesAWord holds every map's values in the word, as before: Catalan's numbers are refused at their first product
// (TestAMapsValuesAreAnyIntegers).
func integerMap(tg *emit.Target, ty string) bool {
	if PlantMapValuesAWord {
		return false
	}
	_, v, ok := core.MapTypes(ty)
	if !ok {
		return false
	}
	switch tg.ValueType(v) {
	case "int", core.BigType:
		return true
	}
	return false
}

// ClaimsNoSize takes from each table that f, a definition compiled apart, makes the set of all integers from an end on: `Array(Nat)` in its header is a claim of the entries, and a table's type in the IR says how they are
// held (ADR 0079, 0189 item 3), which the facts are to choose. Taken for a declaration, positions below 2^26 were held as integers of any size, and the body went back to its calls. What it is given is its callers'.
func ClaimsNoSize(f *Func) {
	if PlantClaimIsASize {
		return
	}
	for v, ty := range f.Types {
		for _, held := range []string{"array int", "buffer int"} {
			if strings.HasPrefix(ty, held+" ") && strings.HasSuffix(ty, "inf") && !slices.Contains(f.Params, V(v)) {
				f.Types[v] = held
			}
		}
	}
}

// PlantClaimIsASize leaves such a table typed by its header's claim (TestABodysTableIsHeldAsItsFactsAre).
var PlantClaimIsASize bool

// PlantNumeralsAnsweredBare leaves the type of a table of numerals that a function answers as the program has it, where the table made is of the target's (TestABodysTableIsHeldAsItsFactsAre).
var PlantNumeralsAnsweredBare bool

// PlantMapValuesAWord: integerMap.
var PlantMapValuesAWord bool

// ExactElems says a table's elements are integers of any size.
func ExactElems(ty string) bool { return unbuffer(ty) == "array "+core.BigType }

// PlantZeroFillNil leaves such a table as the host makes it, null at every index nothing
// wrote (TestATableIsRepresentedPositionByPosition).
var PlantZeroFillNil bool

// resultFixes says the header fixes the representation of result j's elements: it is not
// declared `Array(Int)`, whose elements are ℤ and held as ρ of what is proven of them (ADR
// 0189 item 3, as a result `Int` is, ADR 0147), nor left unclaimed.
func resultFixes(sig *core.Sig, j int) bool {
	if PlantTableResultFixed {
		return true
	}
	if resultUnclaimed(sig, j) {
		return false
	}
	ty := sig.Result
	if len(sig.Results) > 0 {
		ty = ""
		if j < len(sig.Results) {
			ty = sig.Results[j]
		}
	}
	return ty != "array int"
}

// PlantTableResultFixed reads a result `Array(Int)` as the host's words: prefix_sums over
// them is refused, as finding 119 has it (TestAResultTableIsRhoOfItsElements).
var PlantTableResultFixed bool

func tableClasses(tg *emit.Target, f *Func, sig *core.Sig) *tclassOf {
	if PlantTableIsAWord || WordsOnly || !tg.HoldsZ() || tg.HasBig() && tg.BigRepr == "limbs" {
		return nil
	}
	// AN ENTRY POINT'S TABLE IS ITS CALLER'S: C has no integer past the two words (entryIntegersAreC), so a result table is held in them and what leaves them is refused at
	// the operation that does, by its name. PlantEntryTableOfNumerals answers C a table of the program's own numerals.
	ours := !tg.HasBig() && sig != nil && sig.Entry && !PlantEntryTableOfNumerals
	return classesOf(tg, f, func(j int) bool { return ours || resultFixes(sig, j) }, true)
}

// PlantEntryTableOfNumerals lets an entry point answer a table of numerals on a target with no integer of any size (TestATableOfNumeralsStaysInside).
var PlantEntryTableOfNumerals bool

// doubleClasses are f's classes a double word may hold (double.go): every boundary fixes
// one, a host having no such element, and a rule's table, whose element is a region's.
func doubleClasses(tg *emit.Target, f *Func) *tclassOf {
	if PlantTableNoDouble || tg.DoubleWidth != 128 {
		return nil
	}
	c := classesOf(tg, f, func(int) bool { return true }, false)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OTabulate {
				for _, v := range s.Res {
					delete(c.free, c.find(v))
				}
			}
		}
	})
	for v, ty := range f.Types {
		if e := ElemOf(tg, unbuffer(ty)); e == core.BigType || e == core.U64Type {
			delete(c.free, c.find(V(v)))
		}
		// a map's value cell holds one word or a numeral's address, no pair of digits
		if _, _, ok := core.MapTypes(ty); ok {
			delete(c.free, c.find(V(v)))
		}
	}
	for _, v := range c.messages { // ℤ's, whatever its numbers are: the other side has it so
		delete(c.free, c.find(v))
	}
	return c
}

// PlantTableNoDouble gives no table the double word: a table of products of two words is
// the host's integers of any size, and windows refuses it (TestADoubleWordTable).
var PlantTableNoDouble bool

// DoubleTable says a table's elements are held in the double word, two digits each: its
// elements' range is past both words.
func DoubleTable(ty string) bool {
	e, ok := strings.CutPrefix(unbuffer(ty), "array ")
	return ok && pastBothWords(e)
}

// classesOf are f's classes of tables, freeDiagonal saying a host's equality of two fixes neither.
func classesOf(tg *emit.Target, f *Func, resultFixed func(j int) bool, freeDiagonal bool) *tclassOf {
	nv := len(f.Types)
	c := &tclassOf{parent: make([]V, nv), free: map[V]bool{}}
	for i := range c.parent {
		c.parent[i] = V(i)
	}
	is := func(v V) bool {
		return v >= 0 && int(v) < nv && (integerTable(tg, f.Types[v]) || integerMap(tg, f.Types[v]))
	}
	// A TABLE OF TABLES IS REPRESENTED POSITION BY POSITION TOO (ADR 0189, the book's finding 320): ρ([0, n) → ([0, m) → ℤ)) = [0, n) → ρ([0, m) → ℤ), so
	// its element is a class of tables, every row put into or read out of it one class. Apart, a row read knew nothing of the rows stored, and Pascal's
	// triangle in a buffer of rows was refused at its first sum. Its classes are joined as a table's are; a boundary fixing one fixes its rows.
	// PlantRowClassesApart.
	outer := func(v V) bool {
		if PlantRowClassesApart || v < 0 || int(v) >= nv {
			return false
		}
		e, ok := strings.CutPrefix(unbuffer(f.Types[v]), "array ")
		return ok && integerTable(tg, e)
	}
	fixedOuter := map[V]bool{}
	union := func(a, b V) {
		if outer(a) && outer(b) {
			if ra, rb := c.find(a), c.find(b); ra != rb {
				c.parent[rb] = ra
			}
			return
		}
		if is(a) && is(b) {
			if ra, rb := c.find(a), c.find(b); ra != rb {
				c.parent[rb] = ra
			}
		}
	}
	var inMessages []V // the tables a message holds in ℤ
	fixed := map[V]bool{}
	fix := func(v V) {
		if is(v) {
			fixed[v] = true
		}
		if outer(v) {
			fixedOuter[v] = true
		}
	}
	exits := func(r *Region, k Term, res []V) {
		for _, args := range exitsOf(r, k) {
			for j, a := range args {
				if j < len(res) {
					union(res[j], a)
				}
			}
		}
	}
	if !PlantBoundaryClassFree {
		for _, p := range f.Params {
			fix(p)
		}
		for _, args := range exitsOf(f.Body, TYield) {
			for j, a := range args {
				if resultFixed(j) {
					fix(a)
				}
			}
		}
	}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			union(pi.V, pi.Of)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if freeDiagonal && isTableDiagonal(tg, s) {
				// Δ's two sides are compared position by position, so they are one class (Theorem D): apart, a literal table
				// folded to static data and a table made at run time took two widths, and Go's slices.Equal of an []int and a
				// []byte did not build (TestUTF8IsAnIsomorphism, the evaluator by default). PlantDiagonalSidesApart.
				if !PlantDiagonalSidesApart {
					union(s.Args[0], s.Args[1])
				}
				continue
			}
			// A TABLE OF CONSTANTS IS NOT FIXED BY BEING STATIC DATA (the book's finding 320): `(global NAME (array c…))` is the word class's layout of integers that
			// are ℤ's as much as the word's, so it demands nothing of its class, and where the class is chosen ℤ the rung builds the table of the same constants
			// (globalInZ). Fixed, `loop up = array { 1, 1 }` held every table the loop carried in the word, and a row that grew past it was refused at its first
			// operation. PlantGlobalTableFixes.
			if _, ok := GlobalInts(s); ok && len(s.Res) == 1 && !PlantGlobalTableFixes {
				continue
			}
			switch s.Op {
			case OThe, ORestrict, OSet:
				if len(s.Res) > 0 && len(s.Args) > 0 {
					union(s.Res[0], s.Args[0])
				}
				// an ascription of a set of tables is a claim, and one in the word fixes
				// the word: what it claims of the elements is proven there
				if s.Op == OThe && s.Type != "" && integerTable(tg, s.Type) && core.ArrayElem(unbuffer(s.Type)) != "int" {
					fix(s.Res[0])
				}
			case OIndex, OLen, OConst, OArray:
			case OTabulate:
			case OIf:
				exits(s.Sub[0], TYield, s.Res)
				exits(s.Sub[1], TYield, s.Res)
			case OLoop:
				for j, q := range s.Sub[0].Params {
					union(q, s.Args[j])
				}
				exits(s.Sub[0], TContinue, s.Sub[0].Params)
				exits(s.Sub[0], TBreak, s.Res)
			case ONew, ONewMap:
			case OFreeze, OCopyMap, OInsert:
				union(s.Res[0], s.Args[0])
			case ORead, OMap:
			case OKeys:
				// a map's keys are a table of their own, its values untouched
				fix(s.Res[0])
			default:
				// a host's parameter or result, a callback's, a struct's field, a map's
				// key list, a comparison of two tables: its representation is another's
				if s.Op == OCall { // and a message's is its set's (heldAs)
					p := heldInMessages(tg, tg.Prims.At(s.Name))
					for j, v := range s.Args {
						if p.Kind == emit.ProcessKind && j < len(p.Args) && p.Args[j] == "array "+core.BigType {
							inMessages = append(inMessages, v)
						}
					}
					for j, v := range s.Res {
						if ty := resultType(p, j); p.Kind == emit.ProcessKind && ty == "array "+core.BigType {
							inMessages = append(inMessages, v)
						}
					}
				}
				for _, v := range s.Args {
					fix(v)
				}
				for _, v := range s.Res {
					fix(v)
				}
				for _, sub := range s.Sub {
					for _, v := range sub.Params {
						fix(v)
					}
					for _, args := range exitsOf(sub, TYield) {
						for _, v := range args {
							fix(v)
						}
					}
				}
			}
			// a numeral in read-only data and a name of the target's own are fixed
			if s.Op == OConst || s.Op == OGlobal {
				for _, v := range s.Res {
					fix(v)
				}
			}
		}
	})
	// each table of tables' rows: what is put into one, read out of one, or made its element, joined with its class's row
	c.rows = map[V]V{}
	row := func(t, r V) {
		if !outer(t) || !is(r) {
			return
		}
		if had, ok := c.rows[c.find(t)]; ok {
			union(had, r)
		} else {
			c.rows[c.find(t)] = r
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch {
			case s.Op == OIndex && len(s.Args) == 2 && len(s.Res) == 1:
				row(s.Args[0], s.Res[0])
			case s.Op == OSet && len(s.Args) == 3:
				row(s.Args[0], s.Args[2])
			case s.Op == OArray && len(s.Res) == 1:
				for _, a := range s.Args {
					row(s.Res[0], a)
				}
			case s.Op == OTabulate && len(s.Res) == 1 && len(s.Sub) == 1:
				for _, args := range ownExits(s.Sub[0], TYield) {
					for _, a := range args {
						row(s.Res[0], a)
					}
				}
			}
		}
	})
	for v := range fixedOuter {
		if r, ok := c.rows[c.find(v)]; ok {
			fix(r)
		}
	}
	for v := range f.Types {
		if is(V(v)) {
			c.free[c.find(V(v))] = true
		}
	}
	for v := range fixed {
		delete(c.free, c.find(v))
	}
	// A CLASS A DECLARATION HOLDS IN ℤ, an export's parameter `Array(Int)` or a result past
	// the word, is the rung's own: ε is in B, and what is stored there is demanded
	c.z = map[V]bool{}
	for v, ty := range f.Types {
		if is(V(v)) && heldAs(tg, ElemOf(tg, unbuffer(ty))) == core.BigType {
			c.z[c.find(V(v))], c.free[c.find(V(v))] = true, true
		}
	}
	for _, v := range inMessages {
		if is(v) {
			c.z[c.find(v)], c.free[c.find(v)] = true, true
			c.messages = append(c.messages, v)
		}
	}
	return c
}

// resultType is what p declares its j-th result to be.
func resultType(p emit.Prim, j int) string {
	if len(p.Results) >= 2 && j < len(p.Results) {
		return p.Results[j]
	}
	return p.Result
}

// Δ AT A TABLE HELD IN ℤ IS THE LANGUAGE'S TERM (ADR 0186, 0189). Δ_{Array(S)} = ⋃ₙ Δ_S^n, and a
// host's equality computes it where the carrier's is S's: Go's slices.Equal and the JVM's
// Arrays.equals compare words, and a word is its integer. A table past the word holds references to
// integers of any size, which those compare as references, d(x) = d(y) ⇍ x = y on Go. So the
// host's call stands at lowering, no sink and no boundary (a table's elements may be past the word
// for all it asks), and where the rung holds a side in ℤ it is `eq.of_table`, inlined, its
// comparisons the rung's own.

// isTableDiagonal says s is the host's equality of two tables of integers, Δ's.
func isTableDiagonal(tg *emit.Target, s *Stmt) bool {
	if s.Op != OCall || len(s.Args) != 2 || PlantDiagonalIsAWords {
		return false
	}
	name, def := tg.Diagonal("table")
	return !def && s.Name == name
}

// PlantDiagonalIsAWords reads a host's equality of two tables as any call, a sink and a boundary,
// as before: two tables of cubes may not be compared (TestTheDiagonalOfATableOfZ).
var PlantDiagonalIsAWords bool

// exactDiagonals replaces each such equality with a side held in ℤ, and says whether any was.
func (g *bigs) exactDiagonals() (bool, error) {
	any := false
	ren := map[V]V{}
	var err error
	var region func(r *Region)
	region = func(r *Region) {
		out := make([]Stmt, 0, len(r.Stmts))
		for _, s := range r.Stmts {
			for _, sub := range s.Sub {
				region(sub)
			}
			held := func(t V) bool {
				return g.exactEps(t) || g.tg.ValueType(ElemOf(g.tg, unbuffer(g.f.Types[t]))) == core.BigType
			}
			if err != nil || PlantDiagonalOfReferences || !isTableDiagonal(g.tg, &s) || !held(s.Args[0]) && !held(s.Args[1]) {
				out = append(out, s)
				continue
			}
			var c *Func
			if c, err = Instance(g.tg, "eq.of-table"); err != nil {
				out = append(out, s)
				continue
			}
			any = true
			out = inlineInto(g.f, out, c, s.Args, s.Res, ren)
		}
		r.Stmts = out
		if r.T == TBranch {
			region(r.Then)
			region(r.Else)
		}
	}
	region(g.f.Body)
	if any {
		g.f.rename(ren)
	}
	return any, err
}

// PlantDiagonalOfReferences leaves the host's equality at a table held in ℤ: on Go two tables of
// the same cubes are then different (TestTheDiagonalOfATableOfZ).
var PlantDiagonalOfReferences bool

// heldInZ are the elements of the classes a declaration holds in ℤ.
func (c *tclassOf) heldInZ() []V {
	if c == nil {
		return nil
	}
	var out []V
	for r := range c.z {
		out = append(out, epsilonBase+r)
	}
	return out
}

func (c *tclassOf) find(v V) V {
	for c.parent[v] != v {
		c.parent[v] = c.parent[c.parent[v]]
		v = c.parent[v]
	}
	return v
}

// eps is the element of t's class, −1 where t is no table of a free class.
func (c *tclassOf) eps(t V) V {
	if c == nil || t < 0 || int(t) >= len(c.parent) {
		return -1
	}
	if r := c.find(t); c.free[r] {
		return epsilonBase + r
	}
	return -1
}

// elements are the joins a statement makes of a free class's element: what it puts there,
// and what it reads.
func (c *tclassOf) elements(s *Stmt) (eps V, put []V, read V) {
	read = -1
	if c == nil {
		return -1, nil, -1
	}
	switch s.Op {
	case OSet:
		if len(s.Args) == 3 {
			return c.eps(s.Args[0]), s.Args[2:], -1
		}
	case OIndex:
		if len(s.Args) == 2 && len(s.Res) == 1 {
			return c.eps(s.Args[0]), nil, s.Res[0]
		}
	case OArray:
		if len(s.Res) == 1 {
			return c.eps(s.Res[0]), s.Args, -1
		}
	case OInsert:
		if len(s.Args) == 3 {
			return c.eps(s.Args[0]), s.Args[2:], -1
		}
	case ORead:
		if len(s.Args) == 2 && len(s.Res) == 2 {
			return c.eps(s.Args[0]), nil, s.Res[1]
		}
	case OMap:
		if len(s.Res) == 1 {
			for j := 1; j < len(s.Args); j += 2 {
				put = append(put, s.Args[j])
			}
			return c.eps(s.Res[0]), put, -1
		}
	case OTabulate:
		if len(s.Res) == 1 && len(s.Sub) == 1 {
			for _, args := range ownExits(s.Sub[0], TYield) {
				put = append(put, args...)
			}
			return c.eps(s.Res[0]), put, -1
		}
	}
	return -1, nil, -1
}

// PlantRowClassesApart leaves a table of tables' rows in classes of their own, as before: a row read is then free of what was stored (TestATableALoopCarriesLeavesTheWord).
var PlantRowClassesApart bool

// PlantGlobalTableFixes fixes a table of constants at the word, as before: a table a loop carries from a literal cannot leave it (TestATableALoopCarriesLeavesTheWord).
var PlantGlobalTableFixes bool

// PlantDiagonalSidesApart leaves Δ's two sides in classes of their own (TestUTF8IsAnIsomorphism).
var PlantDiagonalSidesApart bool

// A TABLE OF NUMERALS (ADR 0189 item 6, bigtables-research Theorem 2): where a target has no integer of any size of its own, an element past the word is K(ℕ*)'s
// numeral, itself a table, so the class is a table of tables. A numeral is never written into, so an element read is the numeral and a store is of its address.

// numeralTables are the fresh tables of integers of any size whose zeros are read, true, or not; nil where f has no table of them. Fixed limbs have no such table: a
// numeral has its own length and they have the program's.
func numeralTables(f *Func, nat bool) (map[*Stmt]bool, error) {
	any := false
	for _, ty := range f.Types {
		any = any || ExactElems(ty)
	}
	if !any {
		return nil, nil
	}
	if !nat {
		return nil, fmt.Errorf("%w: a table of integers past the word", ErrNoLimbForm)
	}
	f.numTables = true
	zeros := map[*Stmt]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ONew && ExactElems(f.Types[s.Res[0]]) && !PlantZeroFillNil {
				zeros[s] = true // whatever the program then stores: a store frees what it writes over, so a fresh table holds numerals before its first
			}
		}
	})
	return zeros, nil
}

// numeralZeros is a fresh table with ℤ's zero at each index: its region's zeros are no numeral's address. The zero is one numeral in read-only data, and the fill a
// loop of the program's, which the decision reads and the written-prefix theorem frees of the region's own.
func numeralZeros(tg *emit.Target, f *Func, out []Stmt, s Stmt) []Stmt {
	fresh := func(ty string) V {
		f.Types = append(f.Types, ty)
		return V(len(f.Types) - 1)
	}
	buf, ty := s.Res[0], f.Types[s.Res[0]]
	made, z, i0 := fresh(ty), fresh(NumeralType(tg)), fresh("int")
	s.Res = []V{made}
	i, b, n, done := fresh("int"), fresh(ty), fresh("int"), fresh("bool")
	one, next, set := fresh("int"), fresh("int"), fresh(ty)
	body := &Region{Params: []V{i, b}, Stmts: []Stmt{
		{Op: OLen, Args: []V{b}, Res: []V{n}, FromTerm: true},
		{Op: OGe, Args: []V{i, n}, Res: []V{done}, FromTerm: true},
	}, T: TBranch, Cond: done,
		Then: &Region{T: TBreak, Args: []V{b}},
		Else: &Region{Stmts: []Stmt{
			{Op: OSet, Args: []V{b, i, z}, Res: []V{set}, FromTerm: true},
			{Op: OConst, Lit: core.Int(1), Res: []V{one}, FromTerm: true},
			{Op: OAdd, Args: []V{i, one}, Res: []V{next}, FromTerm: true},
		}, T: TContinue, Args: []V{next, set}},
	}
	return append(out, s,
		Stmt{Op: OConst, Lit: core.Int(0), Res: []V{z}, FromTerm: true},
		Stmt{Op: OConst, Lit: core.Int(0), Res: []V{i0}, FromTerm: true},
		Stmt{Op: OLoop, Args: []V{i0, made}, Res: []V{buf}, Sub: []*Region{body}, FromTerm: true})
}
