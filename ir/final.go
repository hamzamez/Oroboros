package ir

import (
	"cmp"
	"fmt"
	"math"
	"math/big"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE STEP FROM IR_A TO IR_P (spec §7), for what a printer needs.
//
// Obligations and modes are already decided when this runs: obligations by the
// refinement checks on terms (Options.Decided), and each operation's mode by
// the IR's own decision (decide.go, spec §7.2). What remains is to make every
// TYPE final:
//
//   - `the` is erased: its result is its operand (L9's reading of an
//     ascription, spec §7 item 4); `require` never reaches L after discharge;
//   - every TABLE CLASS takes one representation, by Theorem D′ below;
//   - a scalar integer stays `int`, the target's word, which is a final type:
//     scalar ranges decide nothing a printer does, because u64 and big are
//     already their own sorts.
//
// THEOREM D′ (the narrowest uniform representation, with fixed members). Take
// the table-valued values of a function and the flow edges between them, and
// let a class be a connected component.
//   1. The representation is constant on a class (spec Theorem D, part 1).
//   2. If a member's representation is FIXED by a declaration — a signature's
//      parameter, a primitive's argument or result — the class takes it. Every
//      member's values lie in the declared set (the analyses proved it, or the
//      program was refused), so it is sound, and no other representation is
//      admissible, since the host compiled the declaration.
//   3. Otherwise the class takes ρ_T(hull), the hull of its SOURCES' element
//      ranges: a build's stores and its zero fill (the interval analysis on the
//      build's own λ, written at lowering), a literal graph's constants, and the
//      word for a source whose range nothing established. That is Theorem D.
//   Two different fixed representations in one class would be a program the
//   host cannot type; it is reported, not resolved.

// Finalize makes every type of p final and marks it IR_P.
func Finalize(tg *emit.Target, p *Program) error {
	for _, f := range p.Funcs {
		if err := finalizeFunc(tg, f); err != nil {
			return fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	p.Stage = StageP
	return nil
}

// PlantLentParamsFixed fixes the lent parameters of a λ lent several buffers at their written types, as before
// (TestEachLentBufferKeepsItsRange).
var PlantLentParamsFixed bool

type tclass struct {
	fixed   string // a declared representation's canonical type, "" if none
	lo, hi  *big.Int
	unknown bool // a source whose range nothing established: the word
	sawAny  bool // some source contributed
}

func finalizeFunc(tg *emit.Target, f *Func) error {
	if err := finalTypes(tg, f); err != nil {
		return err
	}
	// `the` is erased: its result is renamed to its operand, and the statement
	// is dropped. Uses are rewritten through the renaming.
	eraseThe(f)
	if sinkJumps(f, f.Body) {
		Canonicalize(f)
	}
	// A VALUE NOTHING TYPES, like a parameter, has no final type on a target
	// that types its values. Said here, in words, before W9 says it in a rule
	// number: a refusal names what the program lacks, and a verifier failure
	// is the compiler's (localtab-2026-10-14).
	if Typed(tg) {
		return untypedValue(f)
	}
	return nil
}

// finalTypes writes each value's final type and renumbers nothing: f's own values keep their numbers, and a restriction's come after them.
func finalTypes(tg *emit.Target, f *Func) error { return classTypes(tg, f, nil) }

// classTypes is finalTypes, or of the floats alone where q asks it (floattable.go), where the integers' types are of no interest and nothing about them is refused: their facts are not the last ones yet.
func classTypes(tg *emit.Target, f *Func, q *floatClasses) error {
	partOf := PartsOf(tg, f)
	floats := q != nil
	// A PARAMETER NOTHING TYPES has no final type on a target that types its
	// values: no signature declares it and no operation it reaches fixes it.
	// Said here, in words, before W9 says it in a rule number.
	if Typed(tg) {
		for i, x := range f.Params {
			if f.Types[x] == "any" {
				return fmt.Errorf("cannot determine a type for parameter %d: no header declares it, "+
					"and it is never passed to an operation or a primitive whose header would fix it", i+1)
			}
		}
	}
	// L13, where an assumption discharges its premise, and only on a target
	// with a use for a view: one that declares `repr narrow` (Go). Elsewhere
	// the restriction would print as its table and leave a dead length behind.
	rewrites := 0
	if tg.Narrow != "" {
		rewrites = restrictLoops(f)
	}
	nv := f.NV()
	// The IR's own interval analysis, on the IR_A types (before any is
	// rewritten): the second factor of the element range's reduced product.
	// Decide's facts are the same computation on the same function unless a
	// restriction was written since, which adds values.
	fs := f.facts
	if rewrites > 0 || len(fs) != nv {
		fs = analyse(tg, f)
	}
	tainted := map[V]bool{} // a table a host call may write through an unfixed argument
	parent := make([]V, nv)
	for i := range parent {
		parent[i] = V(i)
	}
	var find func(V) V
	find = func(x V) V {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	isTable := func(v V) bool {
		t := unbuffer(f.Types[v])
		return strings.HasPrefix(t, "array ") || tableAlias(tg, t)
	}
	union := func(a, b V) {
		if a < 0 || b < 0 || !isTable(a) || !isTable(b) {
			return
		}
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[rb] = ra
		}
	}
	edge := func(r *Region, k Term, res []V) {
		var walk func(r *Region)
		walk = func(r *Region) {
			if r.T == k {
				for j, a := range r.Args {
					if j < len(res) {
						union(res[j], a)
					}
				}
			}
			if r.T == TBranch {
				walk(r.Then)
				walk(r.Else)
			}
		}
		walk(r)
	}
	// The fixed representations: what a declaration says a value is, or what
	// a primitive demands of an argument.
	fixedAt := map[V]string{}
	// WHO FIXED IT, in the program's words: two representations of one table are two things the program asks of it, and which two was said by a value's number and a theorem. PlantConflictUnsaid.
	who, fixer := "", map[V]string{}
	conflict := func(v V, old, oldBy, ty, by string) string {
		if PlantConflictUnsaid {
			return fmt.Sprintf("%%%d is fixed as %s and as %s", v, old, ty)
		}
		oldBy, by = cmp.Or(oldBy, "a row of a table"), cmp.Or(by, "a row of a table")
		// a buffer the caller lent is handed back, a result no program wrote: it is the parameter
		for i, x := range f.Params {
			if i >= len(f.ParamNames) || f.ParamNames[i] == "" || !isTable(x) || find(x) != find(v) {
				continue
			}
			switch n := "the parameter " + core.ShowName(f.ParamNames[i]); f.Types[x] {
			case old:
				oldBy = n
			case ty:
				old, oldBy, ty, by = ty, n, old, oldBy
			}
		}
		return fmt.Sprintf("%s is a table of %s, and %s is one of %s", oldBy, core.ShowSet(core.ArrayElem(unbuffer(old))), by, core.ShowSet(core.ArrayElem(unbuffer(ty))))
	}
	// ONE VALUE FIXED AT TWO WIDTHS BY A KEPT FUNCTION is two representations
	// of it: a host's result a byte table, handed to a kept function's
	// Array(Int), which reads it eight bytes an element. The map holds one fix,
	// so the second had overwritten the first unseen (ADR 0187). Only a kept
	// function's parameter reads at its own width: a language operation's
	// `Array(Int)` is any table of integers, read at its class's width, so its
	// fix is no width demand (os/host's put and readfile hold both).
	var twice []string
	progFix := map[V]bool{}
	fixAt := func(v V, ty string, program bool) {
		if v >= 0 && isTable(v) && declaresTable(tg, ty) {
			if old, ok := fixedAt[v]; ok && (program || progFix[v] || floatsApart(tg, old, ty)) && ElemBytes(tg, unbuffer(old)) != ElemBytes(tg, unbuffer(ty)) && !PlantWidthConflictUnseen && (!floats || floatsApart(tg, old, ty)) {
				twice = append(twice, conflict(v, old, fixer[v], ty, who))
			}
			progFix[v] = progFix[v] || program
		}
	}
	free := map[V]int{}   // fixed only by an unstated result, its index
	freeAt := map[int]V{} // and one of that result's yields
	fix := func(v V, ty string) {
		if w := tg.FloatTable(ty); w != "" {
			ty = w
		} else {
			ty = doublesInside(tg, ty)
		}
		if floats && !floatElem(tg, ty) {
			return
		}
		delete(free, v)
		fixAt(v, ty, false)
		if v >= 0 && isTable(v) && declaresTable(tg, ty) {
			fixedAt[v], fixer[v] = ty, who
		}
	}
	for i, x := range f.Params {
		if who = "a parameter"; i < len(f.ParamNames) && f.ParamNames[i] != "" {
			who = "the parameter " + core.ShowName(f.ParamNames[i])
		}
		fix(x, f.Types[x])
	}
	// A TABLE ALREADY SAID TO BE OF A FORMAT'S MEMORY is so, and its class with it: the doubles' pass proved each of its elements one of the format (floattable.go).
	who = "a table of floats"
	for v, ty := range f.Types {
		if tg.FloatTable(ty) != "" && fixedAt[V(v)] == "" {
			fix(V(v), ty)
		}
	}
	// The function's declared results fix what its body yields.
	who = "the result"
	for _, ys := range exitsOf(f.Body, TYield) {
		for j, y := range ys {
			if j < len(f.Results) {
				fix(y, f.Results[j])
				// A HEADER THAT STATES NO RESULT FIXES NOTHING (ADR 0062 item 8:
				// no claim): its inferred type is the word's where no declaration
				// says otherwise, and gives way to one that does. Every yield of
				// the result is one class, as the one value a caller receives.
				// NOR DOES A TABLE LENT, HANDED BACK: it is its parameter's, and the header says nothing of it (ADR 0070)
				lent := len(tg.Memory) > 0 && strings.HasPrefix(f.Types[y], "buffer ") && core.IsF64Set(core.ArrayElem(f.Results[j]))
				if (f.unstated || lent) && fixedAt[y] != "" && !PlantUnstatedResultFixes {
					free[y] = j
					if at, ok := freeAt[j]; ok {
						union(y, at)
					}
					freeAt[j] = y
				}
			}
		}
	}
	sources := map[V]tclass{} // a source's own contribution
	// C READS A TABLE BY ITS POINTER'S TYPE (ADR 0323), so its class is held at that width and no other, whatever else the program does with it.
	type pointed struct {
		v     V
		bytes int
		ty    string
		by    string
	}
	var asked []pointed
	structRefs := map[V][]V{} // a struct cell's reference, its leaves
	intConsts := map[V]*core.Term{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			union(pi.V, pi.Of)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			who = "a field"
			switch s.Op {
			case OConst:
				if s.Lit.Kind == core.KInt && (ElemOf(tg, f.Types[s.Res[0]]) == "" || PlantSmallNumeralAWord) { // a small one may be held as its numeral too
					intConsts[s.Res[0]] = s.Lit
				} else if c, ok := ConstValue(s.Lit); ok && ElemOf(tg, f.Types[s.Res[0]]) != "" {
					// A NUMERAL IN READ-ONLY DATA (ADR 0157): its entries, known
					bits := 64
					if b, err := tg.DigitBits(); err == nil {
						bits = b
					}
					k := tclass{sawAny: true}
					for _, d := range NumeralOf(c, bits) {
						k = joinConst(k, new(big.Int).SetUint64(d))
					}
					sources[s.Res[0]] = k
					if ty := f.Types[s.Res[0]]; ty == NumeralType(tg) && !PlantNumeralNarrowed {
						fix(s.Res[0], ty) // what it flows into is a numeral's table too, whatever these digits are
					}
				}
			case OThe:
				union(s.Res[0], s.Args[0])
			case OCellRef, OCellGet:
				// A STRUCT'S TABLE FIELD (ADR 0136 item 1) is its field's set, as
				// a C parameter's: the copy written into the struct and the table
				// read back are one storage, the host's char * between them
				if PlantTableFieldWide {
					break
				}
				// A CELL OF A TABLE is what the host is told it is, `*[]int`: the table put in it and the table read of it are of its element
				if !PlantCellTableFree {
					if s.Op == OCellRef && s.Type == "" && len(s.Args) == 1 {
						fix(s.Args[0], core.CellElem(f.Types[s.Res[0]]))
					}
					if s.Op == OCellGet && s.Lit == nil {
						fix(s.Res[0], core.CellElem(f.Types[s.Args[0]]))
					}
				}
				if s.Op == OCellRef && s.Type != "" {
					if _, rec, ok := tg.CStruct(s.Type); ok {
						ts := tg.StoredLeaves(rec)
						for j, a := range s.Args {
							if j < len(ts) && core.ArrayElem(ts[j]) != "" && !core.IsCStringList(ts[j]) {
								fix(a, ts[j])
							}
						}
						structRefs[s.Res[0]] = s.Args
					}
				}
				if s.Op == OCellGet && s.Lit != nil {
					if lt := partOf(s); core.ArrayElem(lt) != "" {
						fix(s.Res[0], lt)
						if args, ok := structRefs[s.Args[0]]; ok && int(s.Lit.Int) < len(args) {
							union(s.Res[0], args[s.Lit.Int])
						}
					}
				}
			case OSet, OInsert, ORestrict:
				union(s.Res[0], s.Args[0]) // a restriction is a view: one representation
				// WHAT A MAP HOLDS IS AS ITS TYPE SAYS: a map's values are of one representation, the map's, so a table put in one takes it. Its width chosen by itself, a table of fives was bytes in a map of words
				if s.Op == OInsert && len(s.Args) == 3 && isTable(s.Args[2]) && !PlantMapRowsApart {
					if _, el, ok := core.MapTypes(unbuffer(f.Types[s.Args[0]])); ok {
						who = "a map's value"
						fixAt(s.Args[2], el, true)
						fix(s.Args[2], el)
					}
				}
			case OCall:
				p := loweredInMessages(tg, tg.Prims.At(s.Name)) // and a message's number is a numeral
				who = "what " + core.ShowName(s.Name) + " takes"
				// Δ'S SIDES ARE ONE CLASS (Theorem D): compared position by position, a literal table in read-only data and a
				// host's []byte took two widths, and slices.Equal of an []int and a []byte did not build (ztable.go's the same)
				if isTableDiagonal(tg, s) && !PlantDiagonalSidesApart {
					union(s.Args[0], s.Args[1])
				}
				// A LENDING VARIANT (emit/lend.go): b′ is its lent buffer's last
				// version, one class with it, which the λ writes and no
				// declaration fixes; the host's own results follow
				if k := p.Lends(); k > 0 && p.LendArg+k <= len(s.Args) && len(s.Res) >= k {
					for i := 0; i < k; i++ {
						union(s.Res[i], s.Args[p.LendArg+i])
					}
					for j, a := range s.Args {
						if (j < p.LendArg || j >= p.LendArg+k || p.Program && !PlantLentToABodyUnfixed) && j < len(p.Args) { // and a body, whose header says what it reads and writes, does
							fix(a, p.Args[j])
						}
					}
					who = "what " + core.ShowName(s.Name) + " gives"
					for j := k; j < len(s.Res) && j < len(p.Results); j++ {
						fix(s.Res[j], p.Results[j])
					}
					if p.Kind == "stmt" && len(s.Res) > k && len(s.Args) > p.Value {
						union(s.Res[k], s.Args[p.Value])
					}
					break
				}
				if p.Kind == "stmt" && len(s.Args) > p.Value {
					union(s.Res[0], s.Args[p.Value])
				}
				for j, a := range s.Args {
					if j < len(p.Args) {
						if p.Program {
							fixAt(a, p.Args[j], true)
						}
						fix(a, tg.Flat(p.Args[j]))
						if _, w := tg.CTable(p.Args[j]); p.CSym != "" && w > 0 && isTable(a) {
							asked = append(asked, pointed{a, w, tg.Flat(p.Args[j]), who})
						}
					}
					// A host call may write into a table it is handed. Where its
					// declaration fixes the representation that is sound
					// whatever it writes; where nothing fixes it, nothing
					// bounds what it writes.
					if !p.Pure && isTable(a) && (j >= len(p.Args) || !declaresTable(tg, p.Args[j])) {
						tainted[a] = true
					}
				}
				who = "what " + core.ShowName(s.Name) + " gives"
				for j, v := range s.Res {
					if len(p.Results) >= 2 && j < len(p.Results) {
						fix(v, p.Results[j])
					} else if len(p.Results) < 2 && p.Kind != "stmt" {
						fix(v, p.Result)
					}
				}
			case OFn:
				who = "a callback's parameter"
				// the lent region's last parameter is the operand's version,
				// and each exit hands its own back first (lend.go)
				// A CALLBACK'S TABLE PARAMETER IS A BOUNDARY, as the function's own is:
				// its claim's set is the host's promise (ADR 0053 item 4), fixing its
				// representation and the source of its elements (golibseq-2026-11-29)
				// The lent buffers are the last len(s.Args), each its own buffer's class; taken as the last alone, the
				// first of two was fixed at its written type, the word, and the range proven of its elements was lost
				// (dups-2026-12-20, found by the judge's owed ranges). PlantLentParamsFixed.
				lent := len(s.Args)
				if PlantLentParamsFixed && lent > 1 {
					lent = 0
				}
				if len(s.Sub) == 1 && !PlantCallbackTableUnfixed {
					for j, q := range s.Sub[0].Params {
						if j >= len(s.Sub[0].Params)-lent {
							continue // a lent buffer's own class
						}
						if core.ArrayElem(f.Types[q]) != "" {
							fix(q, f.Types[q])
							sources[q] = rangeSource(tg, f.Types[q])
						}
					}
				}
				if k := len(s.Args); k > 0 && len(s.Sub) == 1 && len(s.Sub[0].Params) >= k {
					ps := s.Sub[0].Params
					for i, x := range s.Args {
						union(ps[len(ps)-k+i], x)
					}
					for _, ys := range exitsOf(s.Sub[0], TYield) {
						for i, x := range s.Args {
							if len(ys) > i {
								union(ys[i], x)
							}
						}
					}
				}
			case OFreeze:
				union(s.Res[0], s.Args[0])
			case OIf:
				edge(s.Sub[0], TYield, s.Res)
				edge(s.Sub[1], TYield, s.Res)
			case OLoop:
				for j, q := range s.Sub[0].Params {
					union(q, s.Args[j])
				}
				edge(s.Sub[0], TContinue, s.Sub[0].Params)
				edge(s.Sub[0], TBreak, s.Res)
			case ONew:
				sources[s.Res[0]] = rangeSource(tg, f.Types[s.Res[0]])
			case OTabulate:
				sources[s.Res[0]] = tclass{unknown: true, sawAny: true}
			case OKeys:
				sources[s.Res[0]] = rangeSource(tg, f.Types[s.Res[0]])
			case OGlobal:
				// A TABLE OF CONSTANTS AS STATIC DATA IS ITS LITERAL'S CLASS (ADR 0209 items 2 and 3): its elements at their
				// width, the hull of its integers, as the `array` it replaces had. Without a source it kept its declared word,
				// `[]int{104, 105, 33}` where the literal was `[]byte` (emitstaged-2026-12-06). PlantGlobalClassWord.
				if xs, ok := GlobalInts(s); ok && !PlantGlobalClassWord {
					c := tclass{sawAny: true}
					for _, x := range xs {
						c = joinConst(c, x)
					}
					if len(xs) == 0 {
						c = joinConst(c, big.NewInt(0))
					}
					sources[s.Res[0]] = c
				}
			case OArray:
				c := tclass{sawAny: true}
				for _, a := range s.Args {
					k, ok := intConsts[a]
					if !ok {
						c.unknown = true
						break
					}
					c = joinConst(c, big.NewInt(k.Int))
				}
				if len(s.Args) == 0 {
					c = joinConst(c, big.NewInt(0))
				}
				sources[s.Res[0]] = c
			}
		}
	})
	// WHAT A TABLE HOLDS AT ITS POSITIONS IS ONE CLASS (ADR 0189 item 1: ρ([0, n) → S) = [0, n) → ρ(S)): the tables stored in a table of
	// tables, and the ones read out of it, are read at one width, through the outer table, whose type names one. Apart, a row of bytes was
	// held a byte an integer and read eight: windows printed `1 0 0 1` for `0 2 1 1`, and Go and the JVM did not build it
	// (nested-2026-12-12). A representation fixed on the outer table fixes its rows'. Least fixed point: a union joins two outer classes, and then
	// their rows. PlantRowsApart.
	var held []holding
	members := func() map[V][]V { // a class's tables, in order: each holding asked of every value of the program was an eighth of a large one's compile (ownkit-2026-12-23)
		of := map[V][]V{}
		for v := range V(nv) {
			if isTable(v) {
				of[find(v)] = append(of[find(v)], v)
			}
		}
		return of
	}
	if !PlantRowsApart {
		held = holdings(tg, f)
	}
	for again := len(held) > 0; again; {
		again = false
		// A TABLE DECLARED TO HOLD SOMETHING ELSE IS NO TABLE OF TABLES: `fmt.Println`'s arguments are Array(Value), each entry boxed, and the
		// literal's type here is its first entry's. Joined, a row of strings and one of integers were one class (regexp's program)
		boxed := map[V]bool{}
		for v, ty := range fixedAt {
			if el := ElemOf(tg, unbuffer(ty)); el != "" && ElemOf(tg, unbuffer(el)) == "" {
				boxed[find(v)] = true
			}
		}
		kept := held[:0:0]
		for _, h := range held {
			if !boxed[find(h.t)] {
				kept = append(kept, h)
			}
		}
		held = kept
		first := map[V]V{}
		for _, h := range held {
			r := find(h.t)
			e, ok := first[r]
			if !ok {
				first[r] = h.e
				continue
			}
			if find(e) != find(h.e) {
				union(e, h.e)
				again = true
			}
		}
		who = ""
		of := members() // the classes are joined for this round
		for _, h := range held {
			for _, v := range of[find(h.t)] {
				if tainted[v] && !tainted[h.e] {
					tainted[h.e], again = true, true
				}
				ty, fixed := fixedAt[v]
				if _, unstated := free[v]; !fixed || unstated {
					continue
				}
				if el := core.ArrayElem(unbuffer(ty)); el != "" && fixedAt[h.e] != el && declaresTable(tg, el) {
					if fixAt(h.e, el, false); fixedAt[h.e] != el {
						fixedAt[h.e] = el
					}
					again = true
				}
			}
		}
	}
	// Classes: their fixed representation, and the hull of their sources.
	classes := map[V]*tclass{}
	get := func(v V) *tclass {
		r := find(v)
		c, ok := classes[r]
		if !ok {
			c = &tclass{}
			classes[r] = c
		}
		return c
	}
	conflicts := twice
	by := map[V]string{} // who fixed a class first
	keys := make([]V, 0, len(fixedAt))
	for v := range fixedAt {
		keys = append(keys, v)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, v := range keys {
		ty := fixedAt[v]
		c := get(v)
		if _, ok := free[v]; ok {
			continue
		}
		if c.fixed == "" {
			c.fixed, by[find(v)] = ty, fixer[v]
		} else if tg.HostType(unbuffer(c.fixed)) != tg.HostType(unbuffer(ty)) && !floats || floatsApart(tg, c.fixed, ty) {
			conflicts = append(conflicts, conflict(v, c.fixed, by[find(v)], ty, fixer[v]))
		}
	}
	for _, q := range asked {
		if c := get(q.v); c.fixed != "" && ElemBytes(tg, unbuffer(c.fixed)) != q.bytes && !PlantPointerWidthUnasked && (!floats || floatElem(tg, q.ty)) {
			conflicts = append(conflicts, conflict(q.v, c.fixed, by[find(q.v)], q.ty, q.by))
		}
	}
	given := map[int]bool{} // an unstated result whose class a declaration fixed
	for _, v := range keys {
		j, ok := free[v]
		if !ok {
			continue
		}
		if c := get(v); c.fixed == "" {
			c.fixed = fixedAt[v]
		} else if tg.HostType(unbuffer(c.fixed)) != tg.HostType(unbuffer(fixedAt[v])) || floatsApart(tg, c.fixed, fixedAt[v]) {
			given[j] = true
		}
	}
	for v, s := range sources {
		c := get(v)
		c.sawAny = true
		c.unknown = c.unknown || s.unknown
		if s.lo != nil {
			if c.lo == nil || s.lo.Cmp(c.lo) < 0 {
				c.lo = s.lo
			}
			if c.hi == nil || s.hi.Cmp(c.hi) > 0 {
				c.hi = s.hi
			}
		}
	}
	// The IR factor: ARRAY SMASHING, flow-insensitive (Blanchet et al. 2003).
	// A class's elements are exactly the values ever placed in one of its
	// tables, so its range is the join of their facts: the zero fill of a
	// build, each stored value, a literal's elements, a tabulation's yields,
	// and what a declaration says of a table handed in from outside. Each
	// placed value's scalar fact comes from the converged analysis, so it holds
	// on every execution; a value read back out of the same table carries that
	// table's own fact, so a circular dependence is sound, not assumed away.
	irHull := map[V]iv{}
	irUnknown := map[V]bool{}
	taintedClass := map[V]bool{}
	place := func(t V, x iv) {
		if t < 0 || !isTable(t) {
			return
		}
		r := find(t)
		if !x.finite() && !x.bot {
			irUnknown[r] = true
			return
		}
		if h, ok := irHull[r]; ok {
			irHull[r] = joinIV(h, x)
		} else {
			irHull[r] = x
		}
	}
	for v := 0; v < nv; v++ {
		if x := V(v); isTable(x) && tainted[x] {
			taintedClass[find(x)] = true
		}
	}
	from := map[V]bool{}   // the classes a table from outside is in
	outside := func(v V) { // a table from outside: what its declaration says
		if v >= 0 && isTable(v) {
			from[find(v)] = true
		}
		if fs[v].hasEl && !holdsTables(tg, f, v) {
			place(v, fs[v].el)
		} else {
			place(v, ivTop)
		}
	}
	for _, x := range f.Params {
		outside(x)
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch s.Op {
			case ONew:
				place(s.Res[0], exactIV(0)) // zero-filled
			case OZero:
				// a slot no constructor selected, read by nobody: a table of no elements, the join's unit (as ir/interval.go has
				// it). Unplaced, a class of it alone was of any integer: `result.'err(n)` at an entry point's (Result(Array(0..255),
				// Int)) was refused (specj-2026-12-12). PlantZeroTableUnplaced.
				if !PlantZeroTableUnplaced {
					place(s.Res[0], ivBot)
				}
			case OSet:
				place(s.Args[0], fs[s.Args[2]].v)
			case OArray:
				for _, a := range s.Args {
					place(s.Res[0], fs[a].v)
				}
			case OTabulate:
				for _, y := range exitsOf(s.Sub[0], TYield) {
					if len(y) == 1 {
						place(s.Res[0], fs[y[0]].v)
					}
				}
			case OCall, OKeys, OGlobal:
				// CONSTANTS HOLD WHAT THEY ARE WHERE NO RUN COMES TOO: there every fact is of nothing, which said of a table of 44 to 93 that it
				// holds 0 and no more (found by ir/judge, related-2026-12-14). PlantDeadTableHoldsNothing.
				if xs, ok := GlobalInts(s); ok && len(xs) > 0 && !PlantDeadTableHoldsNothing {
					from[find(s.Res[0])] = true
					all := ivBot
					for _, x := range xs {
						all = joinIV(all, pointIV(x))
					}
					place(s.Res[0], all)
					continue
				}
				for j, v := range s.Res {
					if q := tg.Prims.At(s.Name); s.Op == OCall && j < q.Lends() && (!q.Program || PlantLentToABodyUnfixed) {
						continue // b′: the lent buffer's own class, its stores the λ's
					}
					if isTable(v) && !(s.Op == OCall && tg.Prims.At(s.Name).Kind == "stmt") {
						outside(v)
					}
				}
			case OCellGet:
				// what the host wrote into a struct's table field: its set's
				for _, v := range s.Res {
					if isTable(v) {
						outside(v)
					}
				}
			}
		}
	})
	// a row of a table from outside is from outside; any other row read is one stored here, placed where it was made
	for moved := !PlantRowsApart; moved; {
		moved = false
		for _, h := range held {
			if from[find(h.t)] && !from[find(h.e)] {
				outside(h.e)
				moved = true
			}
		}
	}
	if len(conflicts) > 0 {
		if PlantConflictUnsaid {
			return fmt.Errorf("Theorem D′: a table class with two fixed representations: %s", strings.Join(conflicts, "; "))
		}
		return fmt.Errorf("one table is held in two ways, and it has one representation: %s, which %s holds otherwise; make a table of the second set, array { t[k] : k ∈ 0..len(t)-1 }, and hand that on, or state one set of both", conflicts[0], tg.Name)
	}
	// proven is a class's element range: THE REDUCED PRODUCT of the two
	// factors, each a sound over-approximation of the class's elements, so
	// their meet is.
	proven := func(r V, c *tclass) iv {
		rng := ivTop
		if c.sawAny && !c.unknown && c.lo != nil {
			if l, ok := fromBig(c.lo); ok {
				if h, ok := fromBig(c.hi); ok {
					rng = rangeE(l, h)
				}
			}
		}
		if h, ok := irHull[r]; ok && !irUnknown[r] {
			rng = meetIV(rng, h)
		}
		if rng.bot {
			rng = exactIV(0) // no element ever stored or held: the zero fill's
		}
		return rng
	}
	// Theorem D′'s PREMISE, discharged rather than assumed: a class that takes
	// a declared representation must hold, in every member, only values of the
	// declared set. A literal outside it is refused (literal-elements.md), and
	// so is a class whose range nothing proves inside it: the obligation is
	// discharged, or the program is refused (refinements.md §3a). The term
	// backends checked this at emission; the IR's printers assumed it, and
	// `(x.take (array 104 300 33))` printed []byte{104, 300, 33}
	// (irstep4a-2026-09-26).
	var roots []V
	for r := range classes {
		roots = append(roots, r)
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i] < roots[j] })
	for _, r := range roots {
		c := classes[r]
		if c.fixed == "" || floats {
			continue
		}
		dlo, dhi, ok := core.IntRange(core.ArrayElem(c.fixed))
		if !ok || taintedClass[r] {
			continue // the word, a host alias, or a table a host writes: nothing narrower to prove
		}
		rng := proven(r, c)
		if rng.within(ei(dlo), ei(dhi)) && !rng.bot {
			continue
		}
		// A SET IS A CLAIM AND ITS STORAGE HOLDS WHAT WAS PUT IN IT. That the elements are in the set where the claim stands is the claim's, asked of the prover, which
		// knows a table of zeros that a loop has filled; the storage was zeros before, so what each member's type says is the hull of both, held as the set is.
		if all := joinIV(rng, rangeE(ei(dlo), ei(dhi))); !PlantStorageOwedTheSet && !rng.bot && all.finite() {
			// AS THE SET IS HELD is its bytes too, and not the host's type alone, one pointer for every table on Windows. PlantHeldByHostType.
			if wide := fmt.Sprintf("array int %d %d", all.lo, all.hi); heldAlike(tg, wide, unbuffer(c.fixed)) || PlantHeldByHostType && tg.HostType(wide) == tg.HostType(unbuffer(c.fixed)) {
				c.fixed = wide
				continue
			}
		}
		var bad *core.Term
		f.Walk(func(reg *Region) {
			for i := range reg.Stmts {
				d := &reg.Stmts[i]
				if d.Op != OArray || find(d.Res[0]) != r {
					continue
				}
				for _, a := range d.Args {
					if k, ok := intConsts[a]; ok && bad == nil && (k.Int < dlo || k.Int > dhi) {
						bad = k
					}
				}
			}
		})
		if bad != nil {
			return fmt.Errorf("a literal table's element %d lies outside its declared element %s, "+
				"which decides at a boundary (literal-elements.md)", bad.Int, core.ShowSet(fmt.Sprintf("int %d %d", dlo, dhi)))
		}
		return fmt.Errorf("a table takes the declared element %s, but its elements are only known "+
			"to lie in %s: the declaration's premise is an obligation, and nothing discharges it "+
			"(literal-elements.md, refinements.md §3a)", core.ShowSet(fmt.Sprintf("int %d %d", dlo, dhi)), show(rng))
	}
	if q != nil { // a class nothing fixes, of floats and no other double
		q.choose(nv, isTable, find, func(v V, ty string) {
			if c := get(v); c.fixed == "" {
				c.fixed = ty
			}
		})
	}
	// Write the class's representation onto every member, keeping whether each
	// is a buffer.
	for v := 0; v < nv; v++ {
		x := V(v)
		if !isTable(x) {
			continue
		}
		c, ok := classes[find(x)]
		if !ok {
			continue
		}
		prefix := "array "
		if strings.HasPrefix(f.Types[x], "buffer ") {
			prefix = "buffer "
		}
		switch {
		case c.fixed != "":
			if e := core.ArrayElem(c.fixed); e != "" {
				f.Types[x] = prefix + e
			} else {
				f.Types[x] = c.fixed // a host alias: its realization is the representation
			}
		default:
			elem := core.ArrayElem(unbuffer(f.Types[x]))
			if tg.ValueType(elem) != "int" && elem != "int" {
				continue // not an integer table: nothing to narrow
			}
			r := find(x)
			if taintedClass[r] {
				continue // a host may write anything: the word
			}
			if DoubleTable(f.Types[x]) {
				continue // the double word's, chosen on the whole class (double.go)
			}
			rng := proven(r, c)
			if rng.finite() && rng.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) {
				f.Types[x] = prefix + fmt.Sprintf("int %d %d", rng.lo, rng.hi)
			} else if tg.Word.Unsigned && !rng.bot && rng.within(ep{}, u64Max) && !PlantUClassWord {
				// ρ_T OF A HULL IN U PAST S is U, as a scalar's is (words.go):
				// the element is held in the unsigned word, Go's `uint64`, the
				// same `long` and `i64` read unsigned elsewhere
				f.Types[x] = prefix + "u64"
			}
		}
	}
	// a table of tables' type is of its rows' representation, the innermost first
	var of map[V][]V
	if len(held) > 0 {
		of = members()
	}
	for n := 0; n < 8; n++ {
		moved := false
		for _, h := range held {
			if c, ok := classes[find(h.t)]; ok && c.fixed != "" || taintedClass[find(h.t)] {
				continue
			}
			for _, x := range of[find(h.t)] {
				if core.ArrayElem(unbuffer(f.Types[x])) != "" {
					prefix := "array "
					if strings.HasPrefix(f.Types[x], "buffer ") {
						prefix = "buffer "
					}
					if want := prefix + unbuffer(f.Types[h.e]); f.Types[x] != want {
						f.Types[x], moved = want, true
					}
				}
			}
		}
		if !moved {
			break
		}
	}
	for j := range given {
		f.Results[j] = unbuffer(f.Types[freeAt[j]])
	}
	// SCALAR RANGES (IR_P): every integer value's type is the IR domain's
	// interval, where it is finite and inside the word. A parameter keeps its
	// declared type: a signature is a boundary callers were compiled against.
	// Each loop parameter's fact is a post-fixpoint, so every argument flowing
	// into it is contained in it, which W5 checks.
	isParam := map[V]bool{}
	for _, x := range f.Params {
		isParam[x] = true
	}
	// A CALLBACK'S PARAMETER IS A BOUNDARY TOO (ADR 0143): the host fills it,
	// in the claim's set, and the printer converts from the host's type.
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OFn {
				for _, q := range s.Sub[0].Params {
					isParam[q] = true
				}
			}
		}
	})
	f.never = nil
	fromDouble := map[V]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OIndex && len(s.Res) == 1 && DoubleTable(f.Types[s.Args[0]]) {
				fromDouble[s.Res[0]] = true
			}
		}
	})
	for grew := len(fromDouble) > 0; grew; {
		grew = false
		f.Walk(func(r *Region) {
			for _, pi := range r.Pis {
				if fromDouble[pi.Of] && !fromDouble[pi.V] {
					fromDouble[pi.V], grew = true, true
				}
			}
		})
	}
	for v := 0; v < nv; v++ {
		x := V(v)
		ty := f.Types[x]
		if isParam[x] || (ty != "int" && tg.ValueType(ty) != "int") {
			continue
		}
		if _, _, isRange := core.IntRangeBig(ty); !isRange && ty != "int" {
			continue
		}
		r := fs[x].v
		if fromDouble[x] {
			continue // a double word's read is its two digits, whatever its fact
		}
		if r.bot && ty == "int" {
			f.never = append(f.never, x)
		}
		if r.finite() && r.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) {
			f.Types[x] = fmt.Sprintf("int %d %d", r.lo, r.hi)
		}
	}
	f.Walk(func(r *Region) { // and an arm no run enters is known by its π, whatever that is typed (typeNever)
		for _, pi := range r.Pis {
			if fs[pi.V].v.bot && f.Types[pi.V] != "int" && !PlantUnrunJumpTyped {
				f.never = append(f.never, pi.V)
			}
		}
	})
	// A CELL'S RANGE (IR_P), a table's for one place: a reference only the program writes (ownReferences) holds its first
	// value and what each cell-set puts there, so the hull of their facts contains every read, and the text says it where
	// the judge reads a cell-get, which it checks each put against. Said as the bare word, a cell written in a λ left its
	// reads owed (dups-2026-12-20). PlantCellsUnranged.
	if !PlantCellsUnranged {
		hulls := ownReferences(f)
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				switch {
				case s.Op == OCellRef && len(s.Args) == 1:
					if h, ok := hulls[s.Res[0]]; ok {
						hulls[s.Res[0]] = joinIV(h, fs[s.Args[0]].v)
					}
				case s.Op == OCellFresh:
					if h, ok := hulls[s.Res[0]]; ok {
						hulls[s.Res[0]] = joinIV(h, exactIV(0))
					}
				case s.Op == OCellSet && len(s.Args) == 2:
					if h, ok := hulls[s.Args[0]]; ok {
						hulls[s.Args[0]] = joinIV(h, fs[s.Args[1]].v)
					}
				}
			}
		})
		for c, h := range hulls {
			if f.Types[c] == "cell int" && h.finite() && h.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) {
				f.Types[c] = fmt.Sprintf("cell int %d %d", h.lo, h.hi)
			}
		}
	}
	f.knowLengths(tg, fs)
	return nil
}

// PlantCellsUnranged says a cell of the program's as the bare word, as before (TestACellSaysWhatItHolds).
var PlantCellsUnranged bool

// typeNever gives each value no run makes a range, and is whether there was one. A VALUE NO RUN MAKES IS IN EVERY SET, and its type says one of them, as a table's elements do where nothing is held: a constant's its own,
// any other's {0}. Asked where the verifier objects, and there alone: what the facts prove is never run has sizes of any integer, which flow into an allocator's argument, and a correct program was refused (novalue-2026-12-20);
// given everywhere it changed the functions blocks are shared by in a hundred programs that wanted nothing. PlantNoValueUntyped.
func typeNever(f *Func) bool {
	if len(f.never) == 0 || PlantNoValueUntyped {
		return false
	}
	is := map[V]int64{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OConst && len(s.Res) == 1 && s.Lit != nil && s.Lit.Kind == core.KInt {
				is[s.Res[0]] = s.Lit.Int
			}
		}
	})
	never := map[V]bool{}
	for _, v := range f.never {
		if never[v] = true; f.Types[v] == "int" {
			f.Types[v] = fmt.Sprintf("int %d %d", is[v], is[v])
		}
	}
	f.never = nil
	jumpsNeverMade(f, never)
	return true
}

// jumpsNeverMade has each jump in an arm no run enters pass the loop's own variable where what it passes is not of that variable's set. The variable's fact is the hull of what the jumps that are made give it, so what
// one that is not passes may lie outside: k ∈ 1..9 into a variable proven in 10^30..9·10^30, held in two words (the random loops' seed 77310044).
func jumpsNeverMade(f *Func, never map[V]bool) {
	if PlantUnrunJumpTyped {
		return
	}
	var walk func(r *Region, of []V, dead bool)
	walk = func(r *Region, of []V, dead bool) {
		if r == nil {
			return
		}
		for _, pi := range r.Pis {
			dead = dead || never[pi.V]
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, sub := range s.Sub {
				if s.Op == OLoop {
					walk(sub, sub.Params, false)
				} else {
					walk(sub, nil, false)
				}
			}
		}
		if dead && r.T == TContinue && len(r.Args) == len(of) {
			r.Args = slices.Clone(r.Args)
			for j, p := range of {
				if _, _, ok := core.IntRangeBig(f.Types[p]); ok && f.Types[r.Args[j]] != f.Types[p] {
					r.Args[j] = p
				}
			}
		}
		walk(r.Then, of, dead)
		walk(r.Else, of, dead)
	}
	walk(f.Body, nil, false)
}

// PlantUnrunJumpTyped leaves what a jump no run makes passes as it is, as before (TestAJumpNoRunMakesPassesAnything).
var PlantUnrunJumpTyped bool

// PlantNoValueUntyped leaves a value no run makes of any integer, as before (TestWhatIsNeverRunVerifies).
var PlantNoValueUntyped bool

// holding is a table e held at a position of a table of tables t: stored, yielded by its rule, or read out of it.
type holding struct{ t, e V }

func holdings(tg *emit.Target, f *Func) []holding {
	var out []holding
	add := func(t, e V) {
		if holdsTables(tg, f, t) && e >= 0 && int(e) < len(f.Types) && ElemOf(tg, unbuffer(f.Types[e])) != "" {
			out = append(out, holding{t, e})
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			switch s := &r.Stmts[i]; s.Op {
			case OIndex:
				if len(s.Res) == 1 {
					add(s.Args[0], s.Res[0])
				}
			case OSet:
				add(s.Args[0], s.Args[2])
			case OArray:
				for _, a := range s.Args {
					add(s.Res[0], a)
				}
			case OTabulate:
				for _, y := range exitsOf(s.Sub[0], TYield) {
					if len(y) == 1 {
						add(s.Res[0], y[0])
					}
				}
			}
		}
	})
	return out
}

// PlantMapRowsApart chooses the width of a table put in a map by itself, as before (TestATableInAMapIsAsTheMapHoldsIt).
var PlantMapRowsApart bool

// PlantRowsApart chooses a width for each row of a table of tables by itself, as before (TestATableOfTablesIsReadAtItsRowsWidth).
var PlantRowsApart bool

// openType reports `any`, or a type made of it: `array any`, `prod(int,any)`. It is a word of the type and no part of a name, so a host's set `Company` is a type like another.
func openType(ty string) bool {
	if PlantOpenByItsLetters {
		return strings.Contains(ty, "any")
	}
	for _, w := range strings.FieldsFunc(ty, func(r rune) bool { return strings.ContainsRune(" (),", r) }) {
		if w == "any" {
			return true
		}
	}
	return false
}

// PlantOpenByItsLetters looks for the letters of `any` in a type's text, as before (TestATypesNameIsNotOpenByItsLetters).
var PlantOpenByItsLetters bool

// untypedValue refuses the first value of f whose type is still open, naming
// the operation that defines it.
func untypedValue(f *Func) error {
	var err error
	open := func(x V, what string) {
		if err == nil && x >= 0 && int(x) < len(f.Types) && openType(f.Types[x]) {
			err = fmt.Errorf("cannot determine a type for %s, of type %s: nothing stored into it, "+
				"read from it or declared of it fixes the open part, and the target types every value",
				what, f.Types[x])
		}
	}
	f.Walk(func(r *Region) {
		for _, x := range r.Params {
			open(x, "a region's parameter")
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, x := range s.Res {
				open(x, fmt.Sprintf("the value of (%s …)", s.Op))
			}
		}
	})
	return err
}

func exitsOf(r *Region, k Term) [][]V {
	var out [][]V
	var walk func(r *Region)
	walk = func(r *Region) {
		if r.T == k {
			out = append(out, r.Args)
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(r)
	return out
}

func rangeSource(tg *emit.Target, ty string) tclass {
	e := core.ArrayElem(ty)
	if lo, hi, ok := core.IntRangeBig(e); ok {
		return tclass{lo: lo, hi: hi, sawAny: true}
	}
	if e == "int" || tg.ValueType(e) == "int" {
		return tclass{unknown: true, sawAny: true}
	}
	return tclass{sawAny: true} // not an integer table: nothing to narrow
}

// PlantNumeralNarrowed gives a choice of constant numerals the hull of their digits, which the constants themselves do not take: IR_P does not verify (TestAChoiceOfConstantNumerals).
var PlantNumeralNarrowed bool

// PlantSmallNumeralAWord reads a small constant held as its numeral as a word: its digits have no range, and windows32 refuses a cube's printing (TestACubeIsPrintedOnWindows).
var PlantSmallNumeralAWord bool

func joinConst(c tclass, k *big.Int) tclass {
	if c.lo == nil || k.Cmp(c.lo) < 0 {
		c.lo = k
	}
	if c.hi == nil || k.Cmp(c.hi) > 0 {
		c.hi = k
	}
	return c
}

// tableAlias reports whether a host atom realizes a language table.
func tableAlias(tg *emit.Target, ty string) bool {
	// a function of the target, fixed once it is loaded, and of the type: kept,
	// since a fresh unifier sorts every host type and finalize asks for each
	// declared value (windowtext's compile 3× once handles were host types,
	// handle-2026-11-20)
	k := tableAliasKey{ty}
	if v, ok := tg.Cache().Load(k); ok {
		return v.(bool)
	}
	_, ok := newUnifier(tg).aliasOf(ty)
	tg.Cache().Store(k, ok)
	return ok
}

// tableAliasKey names tableAlias's answer in its target's Cache.
type tableAliasKey struct{ ty string }

// PlantUnstatedResultFixes lets a result no header states fix its class, as a
// declared one does: a program ending in a host statement on bytes is refused
// (TestAnUnstatedResultFixesNothing).
var PlantUnstatedResultFixes bool

// PlantHeldByHostType takes two tables of one host type for held alike, whatever their bytes (TestATableHandedOnIsReadAtOneWidth).
var PlantHeldByHostType bool

// PlantStorageOwedTheSet asks of a table's storage, at every time, the set claimed of it at one (TestATablesStorageIsNoClaimOfIt).
var PlantStorageOwedTheSet bool

// PlantCallbackTableUnfixed gives a callback's table parameter no representation
// and no source: bytes.Lines's yield, reading its piece, is refused
// (the acceptance program seq).
var PlantCallbackTableUnfixed bool

// declaresTable reports whether a declared type fixes a table's
// representation: a language table type, or a host alias of one.
// PlantPointerWidthUnasked gives C a table held at another width than its pointer's (TestATableIsCsArray).
var PlantPointerWidthUnasked bool

func declaresTable(tg *emit.Target, ty string) bool {
	if ty == "" || ty == "any" {
		return false
	}
	return core.ArrayElem(ty) != "" || tableAlias(tg, ty)
}

// eraseThe removes every `the`, renaming its result to its operand. AN ASCRIPTION IS ITS OPERAND WITH A PROOF, the(R, x) = x where
// x ∈ R there. Where it stands in x's own region, nothing between x's definition and it narrows x (a region is straight-line, its πs
// at its head), so x ∈ R wherever x is: x's final type is met with the ascription's range, which finalTypes gave it. In an arm below
// it, after a test, the range is the arm's and not x's; and of a choice, whose range is its arms', a dead one's sentinel among them,
// what the ascription knows is which arm is taken (the judge's 21 ranges denied, each a choice's). Renamed to a residue typed
// as the whole word, a back edge into a loop variable the double word holds, typed by that range, did not verify
// (TestWhatIsAskedIsAnswered's seed 387707296774, erasedthe-2026-12-21). PlantErasedAscriptionForgets.
func eraseThe(f *Func) {
	if !PlantErasedAscriptionForgets {
		f.Walk(func(r *Region) {
			here := map[V]bool{}
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op != OThe || len(s.Res) != 1 || len(s.Args) != 1 || !here[s.Args[0]] {
					if len(s.Sub) == 0 { // a choice's range is its arms' hull, which the judge reads: what a test after it knows is not its own
						for _, v := range s.Res {
							here[v] = true
						}
					}
					continue
				}
				here[s.Res[0]] = true
				rlo, rhi, ok := core.IntRangeBig(f.Types[s.Res[0]])
				x := s.Args[0]
				if !ok || f.Types[x] != "int" && !isIntRange(f.Types[x]) {
					continue
				}
				if lo, hi, ok := core.IntRangeBig(f.Types[x]); ok {
					if lo.Cmp(rlo) > 0 {
						rlo = lo
					}
					if hi.Cmp(rhi) < 0 {
						rhi = hi
					}
				}
				if rlo.Cmp(rhi) <= 0 && rlo.Cmp(big.NewInt(math.MinInt64)) >= 0 && rhi.Cmp(big.NewInt(math.MaxInt64)) <= 0 {
					f.Types[x] = fmt.Sprintf("int %s %s", rlo, rhi)
				}
			}
		})
	}
	eraseTheIf(f, func(*Stmt) bool { return true }, true)
}

func isIntRange(ty string) bool { _, _, ok := core.IntRangeBig(ty); return ok }

// PlantErasedAscriptionForgets renames an ascription to its operand and keeps the operand's type, as before (TestAnErasedAscriptionKeepsItsRange).
var PlantErasedAscriptionForgets bool

// eraseTheKeeping is the rung's erasure: every `the` but a realized one in the
// word (a proven power's, pow.go), which the decisions after it count where
// the program's operation stood, and a word read back from the rung with its
// proven fact (back); the final one (eraseThe) removes it.
func eraseTheKeeping(f *Func) { eraseTheIf(f, keeping, true) }

// keeping is an ascription that only kept a fact: neither a realization's nor the rung's `back`.
func keeping(s *Stmt) bool { return !s.Realized && s.Name != backName }

// eraseTheIf erases the ascriptions drop says, renaming each to its operand, and renumbers the function when renumber says
// (a caller holding facts in its numbering renumbers later).
func eraseTheIf(f *Func, drop func(*Stmt) bool, renumber bool) {
	ren := names{}
	f.Walk(func(r *Region) {
		out := r.Stmts[:0]
		for _, s := range r.Stmts {
			if s.Op == OThe && len(s.Res) == 1 && len(s.Args) == 1 && drop(&s) {
				ren[s.Res[0]] = s.Args[0]
				continue
			}
			out = append(out, s)
		}
		r.Stmts = out
	})
	if len(ren) == 0 {
		return
	}
	f.rename(ren)
	if renumber {
		Canonicalize(f)
	}
}

// bitName is each of ADR 0082's operations by the language's name.
var bitName = map[Op]string{OAnd: "&", OOr: "|", OXor: "⊕", ONot: "~", OShl: "<<", OShr: ">>", OMod: "mod"}

// PlantGlobalClassWord gives a table of constants' global no source, so it keeps its declared word (emit's
// TestALiteralTableTakesTheHullOfItsElements).
var PlantGlobalClassWord bool

// PlantDeadTableHoldsNothing says a table of constants holds 0 where no run comes to it (TestATableOfConstantsHoldsThemWhereNoRunComes).
var PlantDeadTableHoldsNothing bool

// PlantZeroTableUnplaced leaves an unselected table slot's elements unknown, as before (TestAVariantsClaimIsItsPayloads).
var PlantZeroTableUnplaced bool

// PlantConflictUnsaid says a table's two representations by a value's number and a theorem's name, as before (TestATableHeldInTwoWaysSaysWhoAsks).
var PlantConflictUnsaid bool

// PlantCellTableFree lets a table put in a cell be held as its own entries let it, a []byte at the host's *[]int (TestACellsTableIsItsOwn).
var PlantCellTableFree bool

// PlantLentToABodyUnfixed has a table lent to a body keep the set its own function gives it, where the two share one storage (TestABodyLentATableIsCompiledOnce).
var PlantLentToABodyUnfixed bool
