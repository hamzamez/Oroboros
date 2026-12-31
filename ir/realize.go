package ir

import (
	"fmt"
	"math/big"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE TARGET'S INTERPRETATION OF THE LANGUAGE, APPLIED (ADR 0089).
//
// A target that states its realizations (ADR 0088) interprets each of the
// language's integer operations f by a list ι₁(f), ι₂(f), …: each a derived
// operation of its host's signature, a host operation or a term over host
// operations (a definition the target makes, D_T). The interpretation is a
// derived signature morphism Σ_L → T(Σ_H) (Goguen and Burstall's theory
// interpretations), and two things make it sound:
//
//   - DEFINEDNESS: each ιᵢ(f) is defined on the instances it is used at. A
//     later ιᵢ, i ≥ 2, is a host operation, used only where its domain, its
//     parameters' sets and its `where`, holds of the operands' proven facts;
//     a term is checked once against its own header (its host operations'
//     obligations decided as a program's are, DecideMarks), and inlined.
//   - AGREEMENT: ⟦ι(f)⟧(x) = f(x) for x in f's domain. The site's own
//     obligations (f's result inside the word) are decided before ι is
//     applied, so a term may rely on them: `<<`'s term answers 0 past a count
//     of 63 because a·2ᵏ is in the word only for a = 0. Checked against ℤ's
//     definition on the IR's interpreter (realize_test.go).
//
// A term is over host operations, never over an operation itself realized by
// a term: ι maps into T(Σ_H), so substitution is one step and terminates.

// RealizeOps applies the stated interpretation to f's integer operations: per
// statement, the narrowest later realization whose domain the facts prove,
// recorded as the statement's Via; otherwise the first, a host operation (the
// statement prints by it) or a term (its instance inlined). A trapped
// statement takes the checked form, inlined when it is a term. It reports how
// many it substituted; the decision is to be taken again, which decides the
// instances' word arithmetic under the site's facts.
func RealizeOps(tg *emit.Target, f *Func) (int, error) { return realizeOnly(tg, f, nil) }

// textMakers are the language's operations that answer a text, or the table it is, on a layer where a text is a table (ADR 0117).
var textMakers = map[string]bool{core.ConcatName: true, "decimal": true, "string-of": true, "ascii": true, "utf8-decode": true, "utf8-encode": true}

// Textual says the target's texts are tables of its own, whose operations are terms it states.
func Textual(tg *emit.Target) bool {
	names, _, ok := tg.RealizedNames(core.ConcatName)
	return ok && tg.IsDefinition(names[0])
}

// PlantTextsAfterRelease substitutes the texts' terms with the others, after the release pass (TestATextMadeIsReleased).
var PlantTextsAfterRelease bool

// realizeOnly is RealizeOps of the operations only names, or of every one.
func realizeOnly(tg *emit.Target, f *Func, only map[string]bool) (int, error) {
	if !tg.States() {
		return realizeSpelled(tg, f)
	}
	fs := analyse(tg, f)
	plan := map[*Stmt]string{}
	// THE DOUBLE WORD'S OPERATIONS are the printer's, in i128 (ADR 0103): an
	// MDouble operation and every one that reads an intermediate back. ι's
	// terms are over the word's instructions, and none takes an i128.
	dbl := Doubles(f)
	readsDouble := func(s *Stmt) bool {
		for _, a := range s.Args {
			if dbl[a] {
				return true
			}
		}
		return s.Mode == MDouble
	}
	konst := map[V]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OConst && len(s.Res) == 1 {
				konst[s.Res[0]] = true
			}
		}
	})
	var err error
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if readsDouble(s) || only != nil && !(s.Op == OCall && only[s.Name]) {
				continue
			}
			// A LANGUAGE NAME THAT IS A CALL (`abandon`, `trap-if`, a fit) realized by
			// a term: its instance, whatever its results. A FIT AND A CARRY TRAP ARE
			// THEIR CHECKED FORMS WHEREVER THEY STAND: each is the partial identity,
			// its form the identity and its checked form the restriction, so the
			// checked term is its meaning, as it is where a target is read by
			// spelling (realizeSpelled).
			if s.Op == OCall && s.Name == "abandon" && f.Process && !s.FromTerm && !PlantCrashRealized {
				continue
			}
			if s.Op == OCall && err == nil {
				if names, checked, ok := tg.RealizedNames(s.Name); ok {
					if checked != "" && emit.IsBigOp(s.Name) && tg.IsDefinition(checked) && !PlantCallCheckUnread {
						plan[s] = checked
					} else if u := tg.DecimalAtU(); u != "" && s.Name == "decimal" && tg.ValueType(f.Types[s.Args[0]]) == core.U64Type {
						if tg.IsDefinition(u) {
							plan[s] = u // rendering at the unsigned word, the target's term
						} else {
							s.Name = u // or the host's own
						}
					} else if tg.IsDefinition(names[0]) {
						plan[s] = names[0]
					}
				}
				continue
			}
			if !(s.Op.IsArith() || s.Op.IsCmp()) || s.Via != "" || len(s.Res) != 1 || err != nil {
				continue
			}
			names, checked, ok := tg.RealizedNames(opLanguageName(s.Op))
			if !ok {
				continue
			}
			if s.Mode == MTrap {
				if tg.IsDefinition(checked) && !PlantSpelledTermUnread {
					plan[s] = checked
				}
				continue
			}
			// A RESIDUE'S OPERATION (fused, ADR 0082 item 3) is the one the target states for it, π_W ∘ op on every operand (ADR
			// 0226); where it states none its first wraps at W itself
			if w := tg.Wrapping(opLanguageName(s.Op)); s.Mode == MWrap && w != "" && !PlantWrapUnstated {
				s.Via = w
				continue
			}
			if v := narrowest(tg, f, names[1:], s, fs); v != "" {
				s.Via = v
				continue
			}
			// THE FIRST REALIZES THE NAME AT ITS OWN SORT ONLY: an operation of N
			// at F64 that no later realization's domain holds is not the word's
			// operation, and printing it so would read a double as an integer.
			if q, ok := tg.Prims.Get(names[0]); ok && !PlantSortFault && !sortsHold(tg, f, q, s) {
				err = fmt.Errorf("%s on F64: no realization of target %s takes operands of that sort (ADR 0088; llvm.md §3b)",
					opLanguageName(s.Op), tg.Name)
				continue
			}
			// AND ON THE WORD ONLY: a first realization holds everywhere on it, and a constant outside it is no value of the word,
			// whatever a pass took it for (an operation's result outside it is the decision's to refuse). Refused, since printed it is a wrong answer (randombits-2026-12-12: 2^56 - 2^24
			// at JavaScript's `|`, the pair's digit not read as its residue).
			if k, ok := outsideTheWord(tg, f, s, fs, konst); ok && !PlantOperandPastTheWord {
				err = fmt.Errorf("operand %d of `%s` is %s, no value of target %s's word, %d..%d, where its realization %s computes it",
					k+1, opLanguageName(s.Op), show(fs[s.Args[k]].v), tg.Name, tg.Word.Lo, tg.Word.Hi, core.ShowName(names[0]))
				continue
			}
			if tg.IsDefinition(names[0]) {
				plan[s] = names[0]
			}
		}
	})
	if err != nil || len(plan) == 0 {
		return 0, err
	}
	return inlinePlan(tg, f, plan, fs)
}

// PlantCrashRealized makes a process's crash the target's, which ends the program (TestTheProgramsOfProcesses on windows).
var PlantCrashRealized bool

// outsideTheWord is s's first operand that is a constant, an integer held in the word, and no value of the target's words, S or U.
func outsideTheWord(tg *emit.Target, f *Func, s *Stmt, fs []fact, konst map[V]bool) (int, bool) {
	for k, a := range s.Args {
		if !konst[a] {
			continue
		}
		if t := f.Types[a]; t != "int" && !strings.HasPrefix(t, "int ") || int(a) >= len(fs) {
			continue
		}
		x := fs[a].v
		hi := ei(tg.Word.Hi)
		if tg.Word.Unsigned {
			hi = u64Max
		}
		if !x.bot && (!x.nlo && hi.lt(x.lo) || !x.phi && x.hi.lt(ei(tg.Word.Lo))) {
			return k, true
		}
	}
	return 0, false
}

// PlantWrapUnstated computes a residue by the operation itself, so a product past 2^53 under `mod 2^32` is a double's, rounded
// (TestTheResiduesOperationIsStated).
var PlantWrapUnstated bool

// PlantOperandPastTheWord prints a first realization whatever its operands' facts, as a stating target did
// (TestAFusedLiteralIsItsResidue).
var PlantOperandPastTheWord bool

// A CHECKED FORM FOUND BY SPELLING MAY BE A TERM (templates-research §3): on a
// target that states no realizations, a trapped operation is its spelled
// declaration's `checked` form, and where that form is a definition over the
// host's operations, not a template, its instance is inlined as a stated
// term's is. The interpretation is the same ι : Σ_L → T(Σ_H) (ADR 0089), found
// rather than stated; a template is printed as before.
func realizeSpelled(tg *emit.Target, f *Func) (int, error) {
	if PlantSpelledTermUnread {
		return 0, nil
	}
	names := map[Op]string{OAdd: "add", OSub: "sub", OMul: "mul", ODiv: "div", ONeg: "neg"}
	plan := map[*Stmt]string{}
	dbl := Doubles(f)
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			// THE IR'S OWN FIT AND CARRY TRAP ARE THEIR CHECKED FORMS WHEREVER
			// THEY STAND: a fit is the partial identity, its declaration's form
			// the identity and its checked form the restriction (`big-fit`,
			// `trap-if`), so the term is its meaning. A program's own call of a
			// host operation (`js.+`) is that operation, whose checked form is
			// the decision's choice where it traps, below
			if s.Op == OCall && emit.IsBigOp(s.Name) && !PlantCallCheckUnread {
				if c := tg.Prims.At(s.Name).Checked; c != "" && tg.IsDefinition(c) {
					plan[s] = c
				}
				continue
			}
			if s.Mode != MTrap || len(s.Res) != 1 || s.Via != "" {
				continue
			}
			// an arithmetic operation's declaration is found by its spelling, a
			// bit operation's (`<<`, `~`) by the language's own name (ADR 0082)
			c := ""
			if op, ok := names[s.Op]; ok {
				c = tg.SpelledChecked(op)
			} else if n, ok := bitName[s.Op]; ok {
				c = tg.Prims.At(n).Checked
			} else {
				continue
			}
			doubled := dbl[s.Res[0]]
			for _, a := range s.Args {
				doubled = doubled || dbl[a]
			}
			if doubled {
				continue
			}
			if c != "" && tg.IsDefinition(c) {
				plan[s] = c
			}
		}
	})
	if len(plan) == 0 {
		return 0, nil
	}
	return inlinePlan(tg, f, plan, analyse(tg, f))
}

// PlantCallCheckUnread prints a call's declared form where its checked form
// is a term, as if the restriction were not its meaning: a fit prints the
// identity, and a value past its set is returned (TestAFitsCheckIsItsMeaning, cmd/build).
var PlantCallCheckUnread bool

// PlantSpelledTermUnread prints a checked form that is a term, stated or spelled, as a
// template, as before templates-research: it has none, and the printer
// refuses the program (TestACheckedFormIsATerm).
var PlantSpelledTermUnread bool

// inlinePlan replaces each planned statement by its realization's instance.
func inlinePlan(tg *emit.Target, f *Func, plan map[*Stmt]string, fs []fact) (int, error) {
	var err error
	ren := map[V]V{}
	count := 0
	// where the program's definitions are blocks, a target's term is one too (outline.go)
	blocks := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			blocks = blocks || IsBlockMark(&r.Stmts[i])
		}
	})
	var region func(r *Region)
	region = func(r *Region) {
		var out []Stmt
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, sub := range s.Sub {
				region(sub)
			}
			def, ok := plan[s]
			if !ok {
				out = append(out, *s)
				continue
			}
			// A STORAGE OPERATION IS A FUNCTION, decided once (storagecall-2026-12-07, arms-2026-12-26): growth, the drop glues, a table's making and its release
			// are d's identity, placed after the program was decided, so inlined they give the decision no
			// fact and cost it their statements in every decision after, round and kept definition; their Hoare triple,
			// decided under their parameters' sets, is all a site needs (ADR 0113's kept definition, the double word's callee)
			if s.Op == OCall && storageTerms[s.Name] && !isInstance(f.Name) && !PlantStorageInlined && !(PlantAllocatorInlined && loopFree[s.Name]) {
				name, e := termCallee(tg, def)
				if e != nil {
					err = e
					return
				}
				count++
				k := *s
				k.Name = name
				out = append(out, k)
				continue
			}
			c, e := Instance(tg, def)
			if e != nil {
				err = e
				return
			}
			count++
			c = c.whereShown(s, fs)
			if s.Op == OCall || !s.Op.IsArith() {
				blocks := blocks && !(s.Op == OCall && tg.IsBottom(s.Name)) // a call into ∅ ends its region, as itself
				if blocks {
					out = append(out, BlockMark(def))
				}
				out = inlineInto(f, out, c, s.Args, s.Res, ren)
				if blocks {
					out = append(out, BlockMark(""))
				}
				continue
			}
			// THE INTERPRETATION IS A HOMOMORPHISM, so what was proven of f(x) holds
			// of ι(f)(x) (agreement, realize_test.go): the instance's value is
			// ascribed the site's fact, met with the word, which a trapped
			// operation's result is in wherever it returns. Recomputed on the
			// term alone, a branch's join or a host result forgot it.
			t := V(len(f.Types))
			f.Types = append(f.Types, f.Types[s.Res[0]])
			out = inlineInto(f, out, c, s.Args, []V{t}, ren)
			// Counted where it stood only if the decision counts its operation:
			// `+ − · / neg` and ADR 0082's, not `%` (decide.go).
			counted := s.Op == OAdd || s.Op == OSub || s.Op == OMul || s.Op == ONeg || s.Op == ODiv || s.Op.IsBit()
			out = append(out, Stmt{Op: OThe, Type: factType(tg, fs[s.Res[0]].v), Args: []V{t}, Res: s.Res, Src: s.Src,
				Mode: s.Mode, Realized: counted})
		}
		r.Stmts = out
		if r.T == TBranch {
			region(r.Then)
			region(r.Else)
		}
	}
	region(f.Body)
	if err != nil {
		return 0, err
	}
	f.rename(ren)
	Canonicalize(f)
	f.facts = nil
	return count, nil
}

// factType is the type an interval ascribes, met with the word: an infinite
// end is the word's.
func factType(tg *emit.Target, v iv) string {
	lo, hi := big.NewInt(tg.Word.Lo), big.NewInt(tg.Word.Hi)
	if !v.bot {
		if !v.nlo && v.lo.big().Cmp(lo) > 0 {
			lo = v.lo.big()
		}
		if !v.phi && v.hi.big().Cmp(hi) < 0 {
			hi = v.hi.big()
		}
	}
	if lo.Cmp(hi) > 0 {
		lo, hi = big.NewInt(tg.Word.Lo), big.NewInt(tg.Word.Hi)
	}
	return "int " + lo.String() + " " + hi.String()
}

// PlantSortFault skips the sort test on a statement's first realization: an
// operation on doubles is then printed as the word's.
var PlantSortFault = false

// sortsHold reports that each of s's operands is of its parameter's sort in
// q: F64's are the values the IR types as doubles, and an integer set's are
// the others. A set is a sort before it is a range (numbers.md §2): the
// interval test below reads integers' facts, which a double has none of.
func sortsHold(tg *emit.Target, f *Func, q emit.Prim, s *Stmt) bool {
	if len(q.Args) != len(s.Args) {
		return false
	}
	for k, a := range s.Args {
		// A PARAMETER'S SET HOLDS ITS OPERAND'S: `Any` holds every set's values, F64's and the word's alike (Go's
		// polymorphic ==, stated for `=`, realize-research); any other parameter is F64 exactly where its operand is
		if q.Args[k] == "any" && !PlantAnyNoSort {
			continue
		}
		if (q.Args[k] == core.F64Name || tg.IsHostDouble(q.Args[k])) != (f.Types[a] == core.F64Name) { // the host's double holds F64, its order ℚ's there
			return false
		}
	}
	return true
}

// PlantAnyNoSort takes a parameter over Any for one of integers alone, refusing a double at Go's ==
// (TestGoStatesItsRealizations).
var PlantAnyNoSort bool

// PlantRealizeUnasked chooses a later realization without asking whether the
// operands lie in its parameters' sets: TestADivisionInNIsUnsignedAndOnlyThere
// must see `udiv` reach a negative dividend.
var PlantRealizeUnasked bool

// narrowest is the later realization whose domain holds of s's operands'
// facts with the least total width of its parameters' sets, or "": each
// operand of its parameter's sort, then within its set and its `where`. Of two
// as narrow, the first the target lists: `srem_natk`, where point(b) holds,
// before `urem_nat` (ADR 0138).
func narrowest(tg *emit.Target, f *Func, names []string, s *Stmt, fs []fact) string {
	best, bestW := "", (*big.Int)(nil)
	for _, n := range names {
		q, ok := tg.Prims.Get(n)
		if !ok || !sortsHold(tg, f, q, s) {
			continue
		}
		w := new(big.Int)
		fits := true
		for k, a := range s.Args {
			if q.Args[k] == core.F64Name || tg.IsHostDouble(q.Args[k]) {
				continue
			}
			lo, hi := setEnds(tg, q.Args[k])
			if !fs[a].v.within(lo.ep, hi.ep) && !PlantRealizeUnasked {
				fits = false
				break
			}
			w.Add(w, new(big.Int).Sub(hi.b, lo.b))
		}
		// AND WHERE ITS RESULT'S SET HOLDS THE OPERATION'S (ADR 0225): q : A → R is the operation reduced into R, so on A it is the
		// operation exactly where op(x̄) ∈ R. Of a host's exact operation that is a theorem; JavaScript's `&` is ToInt32 of the
		// and, and its `>>> 0` form ToUint32 of it, each the and only where the result is proven in its window (ADR 0083 item 2).
		if fits && len(s.Res) == 1 && s.Op.IsArith() && q.Result != core.F64Name && !PlantResultUnasked && !PlantRealizeUnasked {
			lo, hi := setEnds(tg, q.Result)
			fits = fs[s.Res[0]].v.within(lo.ep, hi.ep)
			w.Add(w, new(big.Int).Sub(hi.b, lo.b))
		}
		if !fits || (q.Where != nil && whereHolds(q.Where, q.Names, s.Args, fs) != yes) {
			continue
		}
		if best == "" || w.Cmp(bestW) < 0 {
			best, bestW = n, w
		}
	}
	return best
}

// PlantPointUndecided leaves point(x) undecided, so a constant divisor takes
// `urem` again (TestARemainderByAConstantIsSigned).
var PlantPointUndecided bool

// point is the interval's one element, when it has one inside int64.
func (x iv) point() (int64, bool) {
	if x.bot || x.nlo || x.phi {
		return 0, false
	}
	lo, ok1 := x.lo.i64()
	hi, ok2 := x.hi.i64()
	if !ok1 || !ok2 || lo != hi {
		return 0, false
	}
	return lo, true
}

// PlantResultUnasked chooses a later realization by its operands alone, so JavaScript's 32-bit `&` computes an and past 32
// bits (TestTheBrowserStatesItsRealizations).
var PlantResultUnasked bool

type end struct {
	ep ep
	b  *big.Int
}

// setEnds is a parameter set's ends, the word's where it has none.
func setEnds(tg *emit.Target, ty string) (end, end) {
	lo, hi := big.NewInt(tg.Word.Lo), big.NewInt(tg.Word.Hi)
	if l, h, ok := core.IntRangeBig(ty); ok {
		if l != nil {
			lo = l
		}
		if h != nil {
			hi = h
		}
	}
	le, _ := fromBig(lo)
	he, _ := fromBig(hi)
	return end{le, lo}, end{he, hi}
}

type tri int

const (
	no tri = iota
	yes
	unknown
)

// whereHolds decides a `where` on the operands' intervals: a comparison of a
// parameter with a constant, and the connectives as D writes them, `if c a b`
// with Boolean constants. Anything else is unknown, so the domain is not
// proven and the realization not chosen.
func whereHolds(t *core.Term, names []string, args []V, fs []fact) tri {
	switch {
	case t.Kind == core.KBool:
		if t.IsTrue() {
			return yes
		}
		return no
	case t.Kind != core.KApp || len(t.Kids) == 0 || t.Kids[0].Kind != core.KName:
		return unknown
	}
	head, kids := t.Kids[0].Name, t.Kids[1:]
	// point(x): x's proven set is one value (ADR 0138), a realization chosen for
	// a constant operand; pow2(x): that value is 2^k. Not known to be one value
	// is not chosen.
	if (head == "point" || head == "pow2") && len(kids) == 1 {
		x, ok := operandIV(kids[0], names, args, fs)
		if !ok || PlantPointUndecided {
			return unknown
		}
		c, isPoint := x.point()
		switch {
		case head == "point" && isPoint:
			return yes
		case head == "point":
			return no
		case !isPoint:
			return unknown
		case c > 0 && c&(c-1) == 0:
			return yes
		}
		return no
	}
	if head == "if" && len(kids) == 3 {
		c := whereHolds(kids[0], names, args, fs)
		a, b := whereHolds(kids[1], names, args, fs), whereHolds(kids[2], names, args, fs)
		switch {
		case c == yes:
			return a
		case c == no:
			return b
		case a == b:
			return a
		}
		return unknown
	}
	cmp := emit.CmpOp(head)
	if cmp == "" || len(kids) != 2 {
		return unknown
	}
	x, ok1 := operandIV(kids[0], names, args, fs)
	y, ok2 := operandIV(kids[1], names, args, fs)
	if !ok1 || !ok2 {
		return unknown
	}
	return compareIV(cmp, x, y)
}

func operandIV(t *core.Term, names []string, args []V, fs []fact) (iv, bool) {
	if t.Kind == core.KInt {
		e, _ := fromBig(big.NewInt(t.Int))
		return iv{lo: e, hi: e}, true
	}
	if t.Kind == core.KName {
		for k, n := range names {
			if n == t.Name && k < len(args) {
				return fs[args[k]].v, true
			}
		}
	}
	return iv{}, false
}

// compareIV decides x REL y for every pair of their elements: yes when it
// holds of all, no when of none, unknown otherwise.
func compareIV(rel string, x, y iv) tri {
	if x.bot || y.bot {
		return yes // no execution reaches it
	}
	lt := func(a, b iv) tri { // a < b for all elements, or for none
		switch {
		case !a.phi && !b.nlo && a.hi.lt(b.lo):
			return yes
		case !a.nlo && !b.phi && b.hi.le(a.lo):
			return no
		}
		return unknown
	}
	point := func(a iv) bool { return !a.nlo && !a.phi && a.lo == a.hi }
	not := func(t tri) tri {
		switch t {
		case yes:
			return no
		case no:
			return yes
		}
		return unknown
	}
	switch rel {
	case "lt":
		return lt(x, y)
	case "gt":
		return lt(y, x)
	case "le":
		return not(lt(y, x))
	case "ge":
		return not(lt(x, y))
	case "eq", "ne":
		eq := unknown
		switch {
		case lt(x, y) == yes || lt(y, x) == yes:
			eq = no
		case point(x) && point(y) && x.lo == y.lo:
			eq = yes
		}
		if rel == "ne" {
			return not(eq)
		}
		return eq
	}
	return unknown
}

// Instance is a term realization's body as an IR function of its parameters:
// the definition normalized, its obligations decided against its own header
// (the theory checked once, ADR 0035's shape), and lowered. Cached per target
// and definition.
func Instance(tg *emit.Target, def string) (*Func, error) {
	key := instanceOf{def}
	if v, ok := tg.Cache().Load(key); ok {
		if err, bad := v.(error); bad {
			return nil, err
		}
		return v.(*Func), nil
	}
	ck, stored := instanceCacheKey(tg, "term", def, "", "")
	c, _, err := cachedBuild(ck, stored, tg.OwnLibs, func(rec *depRec) (*Func, *Legality, error) {
		c, err := instance(tg, def, rec)
		return c, nil, err
	})
	if err != nil {
		err = fmt.Errorf("the realization %s: %w", def, err)
		tg.Cache().Store(key, err)
		return nil, err
	}
	tg.Cache().Store(key, c)
	return c, nil
}

// keepRealization makes a term of the target's a function of the program, called and not taken in: for a path seldom gone.
func keepRealization(tg *emit.Target, def string) (string, error) {
	c, err := Instance(tg, def)
	if err != nil {
		return "", err
	}
	name := def + "~kept"
	if _, ok := tg.Prims.Get(name); !ok {
		g := c.Clone()
		g.Name = name
		g.Walk(func(r *Region) { r.Stmts = slices.DeleteFunc(r.Stmts, func(s Stmt) bool { return IsBlockMark(&s) }) })
		if err := ToP(tg, g); err != nil {
			return "", err
		}
		g.final = true
		calleeMu.Lock()
		regOf(tg).callees[calleeKey{name, false}] = g
		calleeMu.Unlock()
		registerProgramFunc(tg, g)
	}
	return name, nil
}

// instanceOf names a term realization's instance in its target's Cache.
type instanceOf struct{ def string }

func instance(tg *emit.Target, def string, rec *depRec) (*Func, error) {
	// A REALIZATION'S INSTANCE IS ITS MODULE'S ENTRY POINT (step 5(e2), as a theory's is): the term the target makes is staged
	// by the evaluator, its header as written (no host's interface), and what it owes, a host operation's `where` among it, is
	// decided as a definition's claims are.
	if StageEntry == nil {
		return nil, fmt.Errorf("the realization %s is staged by the evaluator, and none is linked (ir.StageEntry)", def)
	}
	c, _, err := stagedRealizationSig(tg, def, rec)
	if err != nil {
		return nil, err
	}
	return c, fromTerm(tg, c)
}

// A REALIZATION AT ITS STATIC ARGUMENTS IS ITS INSTANCE THERE (keystride-2026-12-08): f(…, k, …) = f_k(…), staging's own law
// (ADR 0203), so a term the compiler calls with a constant it made (a map's stride 2 + w, a component's place j) is staged with
// it, its arithmetic in that constant linear and decided: a slot's cell s·slot + j < s·n <= len(t) at s constant, where the
// stride as a parameter is a product of unknowns no procedure decides. PlantInstanceUnfixed stages every one at its header.
var PlantInstanceUnfixed bool

type instanceAt struct {
	def   string
	fixed string
}

// InstanceAt is Instance with the parameters fixed holds given those constants: its function's parameters are the others, in
// their order.
func InstanceAt(tg *emit.Target, def string, fixed map[int]int64) (*Func, error) {
	if len(fixed) == 0 || StageEntryAt == nil || PlantInstanceUnfixed {
		return Instance(tg, def)
	}
	ks := make([]int, 0, len(fixed))
	for i := range fixed {
		ks = append(ks, i)
	}
	sort.Ints(ks)
	var parts []string
	for _, i := range ks {
		parts = append(parts, fmt.Sprintf("%d=%d", i, fixed[i]))
	}
	key := instanceAt{def, strings.Join(parts, ",")}
	if v, ok := tg.Cache().Load(key); ok {
		if err, bad := v.(error); bad {
			return nil, err
		}
		return v.(*Func), nil
	}
	ck, stored := instanceCacheKey(tg, "term", def, key.fixed, "")
	c, _, err := cachedBuild(ck, stored, tg.OwnLibs, func(rec *depRec) (*Func, *Legality, error) {
		mod := def[:lastDot(def)]
		forms, err := core.Read("use " + mod + "\nexport fn realization_probe() { 0 }")
		if err != nil {
			return nil, nil, err
		}
		r, err := core.LoadResolved(forms, rec.searchPath(tg.OwnLibs), tg)
		if err != nil {
			return nil, nil, err
		}
		if r.Defs[def] == nil {
			return nil, nil, fmt.Errorf("the target defines no %s", def)
		}
		c, err := StageEntryAt(tg, r, def, "realize-"+def+"@"+strings.Join(parts, ","), fixed)
		if err != nil {
			return nil, nil, err
		}
		AssumeParams(tg, c)
		if err := decideClaims(tg, c, false); err != nil {
			return nil, nil, err
		}
		return c, nil, fromTerm(tg, c)
	})
	if err != nil {
		err = fmt.Errorf("the realization %s at %s: %w", def, key.fixed, err)
		tg.Cache().Store(key, err)
		return nil, err
	}
	tg.Cache().Store(key, c)
	return c, nil
}

// stagedRealizationSig is stagedRealization with its definition's header.
func stagedRealizationSig(tg *emit.Target, def string, rec *depRec) (*Func, *core.Sig, error) {
	mod := def[:lastDot(def)]
	forms, err := core.Read("use " + mod + "\nexport fn realization_probe() { 0 }")
	if err != nil {
		return nil, nil, err
	}
	r, err := core.LoadResolved(forms, rec.searchPath(tg.OwnLibs), tg) // a term may be a library's, `eq`'s (ADR 0186)
	if err != nil {
		return nil, nil, err
	}
	if r.Defs[def] == nil {
		return nil, nil, fmt.Errorf("the target defines no %s", def)
	}
	c, err := StageEntry(tg, r, def, "realize-"+def)
	if err != nil {
		return nil, nil, err
	}
	AssumeParams(tg, c) // its parameters' sets, read where it is substituted (assumed.go)
	if err := decideClaims(tg, c, false); err != nil {
		return nil, nil, err
	}
	return c, r.Sigs[def], nil
}

// fromTerm marks a realization's statements as its term's, and refuses a term one of whose operations is itself realized by
// a term: ι maps into T(Σ_H), and a term inside a term would make substitution recursive.
func fromTerm(tg *emit.Target, c *Func) error {
	var err error
	c.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			s.FromTerm = true
			if (s.Op.IsArith() || s.Op.IsCmp()) && s.Via == "" && err == nil {
				if names, _, ok := tg.RealizedNames(opLanguageName(s.Op)); ok && tg.IsDefinition(names[0]) {
					err = fmt.Errorf("its `%s` is itself realized by a term (%s); a realization is a term over the host's operations", opLanguageName(s.Op), names[0])
				}
			}
		}
	})
	return err
}

func lastDot(s string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '.' {
			return i
		}
	}
	return len(s)
}

// storageTerms are the operations whose terms are functions of the program: a map's growth, which places every key again, the drop glues, which release what a container owns, a table's
// making and its release. The loop-free ones were inlined, "which costs the decision nothing": in a program over files they were 23,000 of the 37,670 statements three decisions read (arms-2026-12-26).
// And `utf8_valid`, whose loop is no storage's: its claim is decided with the program's, and nothing after reads into it.
var storageTerms = map[string]bool{"map-grow": true, "maps-grow": true, textsGrow: true, concatIn: true, charIn: true, textMove: true, "release-keys": true, releaseWords: true, releaseWordsLast: true, "release-text": true,
	"release-word": true, "release-key": true, "share": true, "alloc-raw": true, "alloc": true, "release": true, "utf8-valid": true}

// textMove moves a text to a larger region.
const textMove = "text-move"

// CalledTerm says def is a term that another calls and does not hold.
func CalledTerm(tg *emit.Target, def string) bool {
	return !PlantTextMovedWithin && storageOfDef(tg, def) == textMove
}

// TermFunction is termCallee, for the evaluator.
func TermFunction(tg *emit.Target, def string) (string, error) { return termCallee(tg, def) }

// PlantTextMovedWithin writes the move of a text in each function that adds to one: a measure's, the answers being the same.
var PlantTextMovedWithin bool

// RarelyRun says name is the function that moves a growing text to a larger region. A region's length doubles, so of n writes about log n come here: a call costs them nothing, and its text beside the write costs
// every write the registers it needs (charwrite-2026-12-31). A map's growth is not told so: measured, 2% less in one program and 2% more in the gauntlet's two.
func RarelyRun(tg *emit.Target, name string) bool {
	return storageOp(tg, name) == textMove && !PlantGrowthBesideWrite
}

// PlantGrowthBesideWrite leaves LLVM to write the move where it is called: a measure's.
var PlantGrowthBesideWrite bool

// isInstance says name is a theory's instance, whose terms stay where they are used: it is built once a machine and read back in another process, so it calls nothing the program it is
// read into has not defined; and it is built under the lock that termCallee takes.
func isInstance(name string) bool {
	return strings.HasPrefix(name, natPrefix) || strings.HasPrefix(name, doublePrefix)
}

// loopFree are those that were inlined, PlantAllocatorInlined's: it writes each where it is used, as before (TestAnAllocationIsACall).
var loopFree = map[string]bool{"alloc-raw": true, "alloc": true, "release": true, "utf8-valid": true}

// PlantAllocatorInlined is a measure's: the answers are the same.
var PlantAllocatorInlined bool

// storageLegs is each storage term function's legality on its target: what its decision proved, counted once a program at
// the first entry that calls it, as a kept definition is (eval's compile).
var storageLegs sync.Map

// StorageLegality is the legality of the storage term function name on tg, if name is one.
func StorageLegality(tg *emit.Target, name string) (Legality, bool) {
	if l, ok := storageLegs.Load(tg.Name + "\x00" + name); ok {
		return l.(Legality), true
	}
	return Legality{}, false
}

// storageOp is the storage operation a call realizes: its own name, or, for `term.D` with D the target's realization of a
// storage operation, that operation. It reads the name and the target's declarations alone, so the IR's text says
// it (ADR 0038): the check's `ir` step verifies each program read back from its text in another process.
func storageOp(tg *emit.Target, name string) string {
	if def, ok := strings.CutPrefix(name, termPrefix); ok && tg != nil {
		if op := storageOfDef(tg, def); op != "" {
			return op
		}
	}
	return name
}

// termPrefix names a storage term's function among a program's functions.
const termPrefix = "term."

// termCallee is the realization def as a program function on tg, built and registered once: its name. Its term is staged as
// its module's entry point and its claims decided under its parameters' sets (stagedRealization, the theory checked once,
// ADR 0035), then taken through the stages an entry takes after its rung, as the double word's instances are.
func termCallee(tg *emit.Target, def string) (string, error) {
	name := termPrefix + def
	k := calleeKey{name, false}
	reg := regOf(tg)
	calleeMu.Lock()
	if _, ok := reg.callees[k]; ok {
		calleeMu.Unlock()
		return name, nil
	}
	if err := reg.calleeEr[k]; err != nil {
		calleeMu.Unlock()
		return "", err
	}
	calleeMu.Unlock()
	ck, stored := instanceCacheKey(tg, "termfn", def, "", "")
	f, leg, err := cachedBuild(ck, stored, tg.OwnLibs, func(rec *depRec) (*Func, *Legality, error) { return buildTermCallee(tg, def, name, rec) })
	if err == nil && !PlantTermCalledUnbuilt { // THE TERMS IT CALLS: read back from the disk it names them, and another process built them
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				if s := &r.Stmts[i]; err == nil && s.Op == OCall && s.Name != name && strings.HasPrefix(s.Name, termPrefix) {
					_, err = termCallee(tg, strings.TrimPrefix(s.Name, termPrefix))
				}
			}
		})
	}
	calleeMu.Lock()
	defer calleeMu.Unlock()
	if err != nil {
		reg.calleeEr[k] = err
		return "", err
	}
	if leg != nil {
		storageLegs.Store(tg.Name+"\x00"+name, *leg)
	}
	if _, ok := reg.callees[k]; !ok {
		reg.callees[k] = f
		registerProgramFunc(tg, f)
	}
	return name, nil
}

func buildTermCallee(tg *emit.Target, def, name string, rec *depRec) (*Func, *Legality, error) {
	f, sig, err := stagedRealizationSig(tg, def, rec)
	if err != nil {
		return nil, nil, fmt.Errorf("the realization %s as a function: %w", def, err)
	}
	f.Name = name
	if err := fromTerm(tg, f); err != nil {
		return nil, nil, fmt.Errorf("the realization %s: %w", def, err)
	}
	f.remember()
	defer f.forget()
	leg := Decide(tg, f, false)
	f.carries = true
	if leg, err = afterRung(tg, f, name, sig, false, leg, func(Note) {}); err != nil {
		return nil, nil, fmt.Errorf("the realization %s as a function: %w", def, err)
	}
	if err := leg.Refusal(name, tg); err != nil {
		return nil, nil, fmt.Errorf("the realization %s is not decided under its parameters' sets: %w", def, err)
	}
	return f, leg, nil
}

// PlantTermCalledUnbuilt leaves the terms a term calls to be built by whoever built it, which another process did (cmd/build's TestATermReadBackBringsItsOwn).
var PlantTermCalledUnbuilt bool

// storageOfDef is the storage operation whose realization def is.
func storageOfDef(tg *emit.Target, def string) string {
	for op := range storageTerms {
		if names, _, ok := tg.RealizedNames(op); ok && len(names) > 0 && names[0] == def {
			return op
		}
	}
	return ""
}

// PlantStorageInlined inlines every storage operation's term, as before storagecall-2026-12-07: the answers are the same and
// a map program's compile on windows doubles (cmd/gen's TestAStorageTermIsDecidedOnce).
var PlantStorageInlined bool
