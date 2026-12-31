package ir

import (
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// THE VERIFIER: W1–W10 of spec §3. It runs after lowering and after every pass
// that rewrites the IR, and every consumer may assume what it accepts. Each
// message begins with the rule it enforces, so a planted-fault test can say
// which rule caught which fault.

// Verify checks a program against the target it was lowered for.
func Verify(tg *emit.Target, p *Program) error {
	var errs []string
	add := func(format string, args ...any) {
		if len(errs) < 20 {
			errs = append(errs, fmt.Sprintf(format, args...))
		}
	}
	if p.Header != nil { // W10: covering, for a file that declared its operations
		declared := map[string]bool{}
		for _, h := range p.Header {
			declared[h] = true
		}
		for _, o := range p.Ops() {
			if !declared[o] {
				add("W10: %s is used and not in the header's (ops …)", o)
			}
		}
	}
	globals := map[string]bool{}
	for _, g := range p.Globals {
		globals[g.Name] = true
	}
	for _, f := range p.Funcs {
		v := &verifier{tg: tg, p: p, f: f, add: func(format string, args ...any) {
			add(f.Name+": "+format, args...)
		}, globals: globals}
		v.run()
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.New(strings.Join(errs, "\n"))
}

type verifier struct {
	tg      *emit.Target
	p       *Program
	f       *Func
	add     func(string, ...any)
	globals map[string]bool

	defined []bool
	scope   []bool
	undo    []V
	buf     []bool
	alias   []V   // a π or an ascription is its source renamed (L9)
	depth   []int // the loop depth at each value's definition (W7)
	def     map[V]*Stmt
	lits    map[litKey]litSet // implied's memo: a guard's literals, by its value and side
	consts  map[string]V      // a constant of each literal (verifycall.go)
	dbl     map[V]bool        // the double word's intermediates (ADR 0103, W14)
	// unimplied, where it is set, is given each π its arm's guard does not imply, in place of a complaint (dropUnimplied)
	unimplied func(pi Pi)
	// wrong, where it is set, is told each value that flows where another kind is taken, cur the statement it flows into, nil at a terminator (operand.go)
	wrong func(x V, want, where string)
	cur   *Stmt
}

type litKey struct {
	c V
	b bool
}

type litSet struct {
	lits      []literal
	reachable bool
}

func (v *verifier) run() {
	if !PlantSecondClassUnchecked {
		defer v.secondClass()
	}
	yields := v.regions()
	for _, ys := range yields {
		if len(ys) != len(v.f.Results) {
			v.add("W4: the function yields %d values and declares %d results", len(ys), len(v.f.Results))
			break
		}
		for j, y := range ys {
			v.flowDeclared(y, v.f.Results[j], "the function's result")
			// at one width too: a caller of a body compiled apart reads what the header says
			if v.p.Stage == StageP && !PlantAnsweredWidthUnchecked && v.apart(y, v.f.Results[j]) {
				v.add("W5: %%%d, of type %s, is what the function answers, and its header says %s", y, v.f.Types[y], v.f.Results[j])
			}
		}
	}
	// W7: linearity, path by path.
	lin := &linear{v: v}
	lin.region(v.f.Body, map[V]bool{}, 0)
	// W9: the print stage.
	if v.p.Stage == StageP {
		v.f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				switch {
				case s.Op == OThe || s.Op == ORequire && !IsBlockMark(s):
					v.add("W9: (%s …) in IR_P; the step to IR_P erases it", s.Op)
				case s.Op.IsArith() && s.Mode != MExact && s.Mode != MTrap && s.Mode != MWrap && s.Mode != MWrapPair && s.Mode != MDouble &&
					!(s.Op == ONeg && v.f.Types[s.Args[0]] == core.F64Name):
					v.add("W9: (%s …) with no mode in IR_P", s.Op)
				}
			}
		})
		// A type is final where the host types its values; on a host with no
		// static types (JavaScript, x86) `any` is the faithful type.
		for x := 0; x < v.f.NV() && Typed(v.tg); x++ {
			if v.defined[x] && openType(v.f.Types[x]) {
				v.add("W9: %%%d's type %s is not final", x, v.f.Types[x])
			}
		}
	}
}

// regions is the definitions (W1) and the one walk of the regions (W2–W6): the lists the function yields.
func (v *verifier) regions() [][]V {
	nv := v.f.NV()
	v.defined = make([]bool, nv)
	v.scope = make([]bool, nv)
	v.depth = make([]int, nv)
	v.alias = make([]V, nv)
	v.def = map[V]*Stmt{}
	for i := range v.alias {
		v.alias[i] = V(i)
	}
	// W1: one definition per value.
	def := func(x V, d int) {
		if x < 0 || int(x) >= nv {
			v.add("W1: %%%d is outside the function's values", x)
			return
		}
		if v.defined[x] {
			v.add("W1: %%%d is defined twice", x)
		}
		v.defined[x] = true
		v.depth[x] = d
	}
	var defs func(r *Region, d int)
	defs = func(r *Region, d int) {
		for _, x := range r.Params {
			def(x, d)
		}
		for _, pi := range r.Pis {
			def(pi.V, d)
			if pi.Of >= 0 && int(pi.Of) < nv && int(pi.V) < nv {
				v.alias[pi.V] = pi.Of
			}
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, x := range s.Res {
				def(x, d)
				v.def[x] = s
			}
			if s.Op == OThe && len(s.Res) == 1 && len(s.Args) == 1 {
				v.alias[s.Res[0]] = s.Args[0]
			}
			for _, sub := range s.Sub {
				// A CALLBACK'S REGION RUNS 0.. TIMES DURING ITS CALL (ADR
				// 0143), as a loop's body does: its values are its own.
				if s.Op == OLoop || s.Op == OFn {
					defs(sub, d+1)
				} else {
					defs(sub, d)
				}
			}
		}
		if r.T == TBranch {
			defs(r.Then, d)
			defs(r.Else, d)
		}
	}
	for _, x := range v.f.Params {
		def(x, 0)
	}
	for p, q := range v.f.same {
		v.alias[p] = q
	}
	defs(v.f.Body, 0)
	for x := 0; x < nv; x++ {
		if v.defined[x] && v.f.Types[x] == "" {
			v.add("W5: %%%d has no type", x)
		}
	}
	v.buf = buffers(v.tg, v.f)
	v.double()

	// W2–W6: one walk, with the scope and the region's kind.
	for _, x := range v.f.Params {
		v.enter(x)
	}
	return v.region(v.f.Body, ctx{kind: kFunc})
}

func (v *verifier) enter(x V) {
	if x >= 0 && int(x) < len(v.scope) && !v.scope[x] {
		v.scope[x] = true
		v.undo = append(v.undo, x)
	}
}

func (v *verifier) use(x V, where string) {
	if x < 0 || int(x) >= len(v.scope) || !v.scope[x] {
		v.add("W2: %%%d is used in %s outside its scope", x, where)
	}
}

func (v *verifier) ty(x V) string {
	if x < 0 || int(x) >= len(v.f.Types) {
		return ""
	}
	return v.f.Types[x]
}

// rows is W5 for a table of tables, once each representation is chosen: what it holds at a position is a table of its element type, as wide.
// A row stored a byte an integer and read through a type of eight was a wrong answer on windows (nested-2026-12-12). It re-derives what
// Finalize chose. PlantRowWidthUnchecked.
func (v *verifier) rows() {
	if v.p.Stage != StageP || PlantRowWidthUnchecked {
		return
	}
	for _, h := range holdings(v.tg, v.f) {
		row, want := unbuffer(v.f.Types[h.e]), ElemOf(v.tg, unbuffer(v.f.Types[h.t]))
		hr, hw := v.tg.HostType(row), v.tg.HostType(want)
		if ElemBytes(v.tg, row) != ElemBytes(v.tg, want) || hr != hw && hr != "" && hw != "" {
			v.add("W5: %%%d, of type %s, is held in the table of tables %%%d, whose element is %s", h.e, row, h.t, want)
		}
	}
}

// handed is W5 for a table handed to a function of the program, or answered by one: both read it at one width. A host's type does not say the width where every table is a pointer, so a
// join that wrote its rows eight bytes each gave them to a search reading four, and found none (nextrepairs-2026-12-26). PlantHandedWidthUnchecked.
func (v *verifier) handed() {
	if v.p.Stage != StageP || PlantHandedWidthUnchecked {
		return
	}
	of := map[string]*Func{}
	for _, f := range v.p.Funcs {
		of[f.Name] = f
	}
	apart := v.apart
	v.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall {
				continue
			}
			g := of[s.Name]
			if g == nil { // it is compiled apart, and its declaration says what it reads
				if p := v.tg.Prims.At(s.Name); p.Program {
					for j, a := range s.Args {
						if j < len(p.Args) && apart(a, v.tg.Flat(p.Args[j])) {
							v.add("W5: %%%d, of type %s, is handed to %s, which reads it as %s", a, v.f.Types[a], s.Name, p.Args[j])
						}
					}
				}
				continue
			}
			for j, a := range s.Args {
				if j < len(g.Params) && apart(a, g.Types[g.Params[j]]) {
					v.add("W5: %%%d, of type %s, is handed to %s, which reads it as %s", a, v.f.Types[a], s.Name, g.Types[g.Params[j]])
				}
			}
			for j, a := range s.Res {
				if len(s.Res) == len(g.Results) && apart(a, g.Results[j]) {
					v.add("W5: %%%d, of type %s, is answered by %s, which made it as %s", a, v.f.Types[a], s.Name, g.Results[j])
				}
			}
		}
	})
}

// apart says x is a table that is not held as want is.
func (v *verifier) apart(x V, want string) bool {
	have := unbuffer(v.f.Types[x])
	want = unbuffer(want)
	return ElemOf(v.tg, have) != "" && ElemOf(v.tg, want) != "" && !heldAlike(v.tg, have, want)
}

// PlantAnsweredWidthUnchecked leaves the width of what a function answers unchecked, as before: a body compiled apart made its table eight bytes an element, and its caller read one (TestATableHandedOnIsReadAtOneWidth).
var PlantAnsweredWidthUnchecked bool

// heldAlike says two tables' types are of one layout: one host type, and as many bytes an element.
func heldAlike(tg *emit.Target, a, b string) bool {
	return tg.HostType(a) == tg.HostType(b) && ElemBytes(tg, a) == ElemBytes(tg, b)
}

// PlantHandedWidthUnchecked leaves a handed table's width unchecked (TestATableHandedOnIsReadAtOneWidth).
var PlantHandedWidthUnchecked bool

// PlantRowWidthUnchecked leaves a row's width unchecked (TestATableOfTablesIsReadAtItsRowsWidth).
var PlantRowWidthUnchecked bool

// double is W14 (ADR 0103): a value of the double word is read only inside
// its term, by + − · neg, by a quotient, remainder, `mod` or right shift of
// which it is the dividend, by a comparison, or by a π, itself the double
// word's; never by a table, a call, a branch or a region's exit, which would hold an integer above the word
// in a word. And it is held there only on a target that declares the double
// word. It re-derives what SelectDouble chose, independently of it.
func (v *verifier) double() {
	v.rows()
	v.handed()
	v.dbl = Doubles(v.f)
	// A TABLE'S ELEMENT IN THE DOUBLE WORD is read as one: its read's type is its element's,
	// two digits that a word's read of the same region would take for one
	v.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OIndex && len(s.Res) == 1 && len(s.Args) == 2 &&
				DoubleTable(v.f.Types[s.Args[0]]) && !pastBothWords(v.f.Types[s.Res[0]]) && !PlantW14TableUnread {
				v.add("W14: %%%d, of type %s, is read from a table of double words", s.Res[0], v.f.Types[s.Res[0]])
			}
		}
	})
	if len(v.dbl) == 0 {
		return
	}
	if v.tg.DoubleWidth != 128 {
		v.add("W14: an operation in the double word on target %s, which declares none", v.tg.Name)
	}
	// A LOOP'S JOINS (ADR 0153): an exit a loop's body owns flows into its
	// variables (a continue) or its results (a break), and the loop's own
	// arguments into its variables; a double-word value may pass there only
	// into a join the double word holds, by its type (Doubles)
	into := map[*Region][]V{}
	var own func(r *Region, cont, brk []V)
	own = func(r *Region, cont, brk []V) {
		switch r.T {
		case TContinue:
			into[r] = cont
		case TBreak:
			into[r] = brk
		case TBranch:
			own(r.Then, cont, brk)
			own(r.Else, cont, brk)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OLoop {
				continue
			}
			for _, sub := range s.Sub {
				own(sub, cont, brk)
			}
		}
	}
	v.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OLoop && len(s.Sub) == 1 {
				own(s.Sub[0], s.Sub[0].Params, s.Res)
			}
		}
	})
	// AN `if`'S YIELDS flow into its results, a join too (eshapes-research §1): each arm's own yields, a branch's arms included,
	// not a nested statement's
	var yields func(r *Region, res []V)
	yields = func(r *Region, res []V) {
		switch r.T {
		case TYield:
			into[r] = res
		case TBranch:
			yields(r.Then, res)
			yields(r.Else, res)
		}
	}
	v.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OIf && len(s.Sub) == 2 {
				yields(s.Sub[0], s.Res)
				yields(s.Sub[1], s.Res)
			}
		}
	})
	v.f.Walk(func(r *Region) {
		for j, a := range r.Args {
			if v.dbl[a] && !(PlantW14JoinsUnread == false && j < len(into[r]) && v.dbl[into[r][j]]) {
				v.add("W14: the double word's %%%d leaves its term through a region's exit", a)
			}
		}
		if r.T == TBranch && v.dbl[r.Cond] {
			v.add("W14: a branch on the double word's %%%d", r.Cond)
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for j, a := range s.Args {
				if !v.dbl[a] {
					continue
				}
				ok := s.Name == "" && s.Via == "" && len(s.Res) == 1
				switch s.Op {
				case OLoop:
					// a loop's initial argument, into its variable
					ok = len(s.Sub) == 1 && j < len(s.Sub[0].Params) && v.dbl[s.Sub[0].Params[j]] && !PlantW14JoinsUnread
				case OAdd, OSub, OMul, ONeg, OEq, ONe, OLt, OLe, OGt, OGe:
				case OAnd:
					// by a natural mask, the other operand, a word's
					m := s.Args[1-j]
					ok = ok && !v.dbl[m] && v.natural(m)
				case ODiv, ORem, OMod:
					// by a constant, or by a word through the triple's 2-by-1 division: a remainder is a word, and a quotient is held in two, or its type says it is one
					ok = ok && j == 0
					if d := v.def[s.Args[1]]; ok && (d == nil || d.Op != OConst) {
						ok = HasTwoByOne(v.tg) && !v.dbl[s.Args[1]] && (s.Op != ODiv || v.dbl[s.Res[0]] || v.oneWord(s.Res[0]))
					}
				case OShr:
					ok = ok && j == 0
				case OOr:
					// the digits' composition, (h << 64) | l (SelectDouble)
				case OShl:
					// by a constant count in [0, 127]: x·2^c
					d := v.def[s.Args[1]]
					ok = ok && j == 0 && d != nil && d.Op == OConst && d.Lit != nil && d.Lit.Kind == core.KInt && d.Lit.Int >= 0 && d.Lit.Int <= 127
				case OSet, OArray:
					// into a table of the double word's, at its element's place
					t := s.Args[0]
					if s.Op == OArray {
						t = s.Res[0]
					}
					ok = ok && (s.Op == OArray || j == 2) && DoubleTable(v.f.Types[t]) && !PlantW14TableUnread
				default:
					ok = false
				}
				if !ok {
					v.add("W14: the double word's %%%d leaves its term through (%s …)", a, s.Op)
				}
			}
		}
	})
}

// PlantW14JoinsUnread refuses every double-word value at a loop's exit, as
// before ADR 0153: a loop variable in E then fails W14
// (TestALoopVariableInEIsTheDoubleWords).
var PlantW14JoinsUnread bool

// readsDouble says s computes in the double word or reads it back.
func (v *verifier) readsDouble(s *Stmt) bool {
	if s.Mode == MDouble {
		return true
	}
	for _, a := range s.Args {
		if v.dbl[a] {
			return true
		}
	}
	return false
}

// natural says x's type holds only naturals below 2⁶⁴: the unsigned word, or a
// range in [0, 2⁶⁴).
func (v *verifier) natural(x V) bool {
	ty := v.f.Types[x]
	if ty == "u64" || v.tg.ValueType(ty) == core.U64Type {
		return true
	}
	lo, hi, ok := core.IntRangeBig(ty)
	return ok && lo != nil && hi != nil && lo.Sign() >= 0 && hi.Cmp(new(big.Int).SetUint64(1<<64-1)) <= 0
}

// oneWord says x's type holds integers of one word alone, signed or not.
func (v *verifier) oneWord(x V) bool {
	lo, hi, ok := core.IntRangeBig(v.f.Types[x])
	return v.natural(x) || ok && lo != nil && hi != nil && lo.IsInt64() && hi.IsInt64()
}

// entryWord is W5 for what is put in a table, once each representation is chosen: held in the unsigned word where the table's entries are, and in the signed one where they are. Asked where the host tells the two words
// apart, as Go does, which refuses the one for the other; where both are `i64` or `long` either is right (wordclass-2026-12-29). PlantEntryWordUnchecked.
func (v *verifier) entryWord(x, t V, where string) {
	if v.p.Stage != StageP || v.tg.HostType("u64") == v.tg.HostType("int") || PlantEntryWordUnchecked {
		return
	}
	el := core.ArrayElem(unbuffer(v.f.Types[t]))
	u := func(ty string) bool { return ty == "u64" || v.tg.ValueType(ty) == core.U64Type }
	if el != "" && valueKind(el) == "integer" && valueKind(v.f.Types[x]) == "integer" && u(el) != u(v.f.Types[x]) {
		v.add("W5: %%%d is %s and is put by %s in a table held as %s", x, v.f.Types[x], where, el)
	}
}

// entry is W5 for a value put in a table written entry by entry or by a rule, whose element is el.
func (v *verifier) entry(a V, el, where string) {
	if x, y := valueKind(el), valueKind(v.ty(a)); x != "" && y != "" && x != y {
		v.add("W5: %%%d is %s and is an entry of %s, whose element is %s", a, v.ty(a), where, el)
	} else if (hostSet(v.tg, el) || hostSet(v.tg, v.ty(a))) && !PlantHostEntryUnchecked { // a host's value flows into its table's element (hostjoin.go)
		v.flow(a, el, where+"'s entry")
	}
}

// PlantRulesEntryUnchecked asks it of a table by a rule nothing, as before (TestWholeNumbersInATableAreFloatsToC).
var PlantRulesEntryUnchecked bool

// hostsOwn is whether x is what a function of the host answered, held as its declaration says and not as its set does: Go's BitLen is a natural with no end said, and an int (wholefill-2026-12-29).
func (v *verifier) hostsOwn(x V) bool {
	s := v.def[v.root(x)]
	if s == nil || s.Op != OCall || IsProgramFunc(v.tg, s.Name) || PlantAnswerHeldByItsSet {
		return false
	}
	p, ok := v.tg.Prims.Get(s.Name)
	return ok && p.Result != core.BigType
}

// PlantAnswerHeldByItsSet has such an answer be past every word (TestALoopOfLargeNumbersEnds).
var PlantAnswerHeldByItsSet bool

// PlantEntryWordUnchecked asks nothing of it, as before.
var PlantEntryWordUnchecked bool

// PlantWordsOpOnAnInteger lets one through, as before (TestABodyGivenANumberPastTheWord).
var PlantWordsOpOnAnInteger bool

// flow is W5's flow rule on one edge: the checker's own relation (types.md),
// with a buffer read as the table it is (ADR 0020), and a host alias equal to
// the language type it realizes (spec §4.2).
func (v *verifier) flow(x V, want, where string) {
	if !v.agrees(v.ty(x), want) {
		if v.wrong != nil {
			v.wrong(x, want, where)
		}
		v.add("W5: %%%d is %s and flows into %s, which is %s", x, v.ty(x), where, want)
	}
}

// PlantUnsignedNotDouble lets no unsigned word into a loop's variable of two (TestTheDoubleWordsRing).
var PlantUnsignedNotDouble bool

// flowDeclared is W5 on an edge into a DECLARED type: a primitive's argument
// or the function's result. That a value lies in a declared range is an
// obligation (ADR 0028) the pipeline discharged before IR_P; the IR's own
// domain may be weaker and need not re-prove it, so the edge is checked by
// sort in either stage. Edges between values, which the IR's domain wrote,
// are checked by containment in IR_P.
func (v *verifier) flowDeclared(x V, want, where string) {
	got := v.ty(x)
	if sortOf(v.tg, got) == sortOf(v.tg, want) || v.agrees(sortOf(v.tg, got), sortOf(v.tg, want)) {
		return
	}
	v.flow(x, want, where)
}

func (v *verifier) agrees(got, want string) bool {
	if v.p.Stage == StageP {
		got, want = numbered(got), numbered(want) // ρ of an address is its process's name, a number: what a map's cell gives back. Whose it is was asked of the program's own sets, in IR_A
		if subtype(v.tg, got, want) {
			return true
		}
		// A WORD OF THE UNSIGNED ONE IS ONE OF TWO: what the double word holds holds each natural of 64 bits, its high digit 0 (a loop in it begun at a word past 2⁶³,
		// ringdouble-2026-12-14). PlantUnsignedNotDouble.
		if got == "u64" && v.tg.DoubleWidth == 128 && pastBothWords(want) && subtype(v.tg, "int 0 18446744073709551615", want) && !PlantUnsignedNotDouble {
			return true
		}
		// A value above the word held as LIMBS is a table on this target
		// (ρ_T's kernel, as in IR_A): a `big` and a limb table are compared as
		// the sort they share. Its bound is enforced by big-fit (ADR 0029), not
		// by a range on the table.
		if v.tg.BigRepr == "limbs" && (involvesBig(v.tg, got) || involvesBig(v.tg, want)) {
			got, want = sortOf(v.tg, got), sortOf(v.tg, want)
		}
	} else {
		// IR_A: SORTS, not ranges. Whether a value lies in a declared range is
		// an obligation (ADR 0028) the analyses discharge, not a typing
		// question, so every range is read as the representation ρ_T gives it.
		got, want = sortOf(v.tg, got), sortOf(v.tg, want)
	}
	got, want = unbuffer(got), unbuffer(want)
	if got == want || got == "any" || want == "any" || got == "" || want == "" {
		return true
	}
	// THE TWO WORD REALIZATIONS DO NOT AGREE (ADR 0033). The term checker
	// types both as ℤ, because it has no representation to check; W5 is where
	// representation is checked, and a u64 flowing where an int is held (or
	// the reverse) is a missing conversion, which a host would type-reject or
	// compute in the wrong width.
	if rg, rw := sortOf(v.tg, got), sortOf(v.tg, want); rg != rw && isWordRep(rg) && isWordRep(rw) {
		return false
	}
	// NOR DO A WORD AND ARBITRARY PRECISION: an exact value where a word is
	// held is a narrowing no one proved, and a word where an exact value is
	// held is a missing `big-of` (ir/big.go).
	if rg, rw := sortOf(v.tg, got), sortOf(v.tg, want); (rg == core.BigType && isWordRep(rw)) || (rw == core.BigType && isWordRep(rg)) {
		return false
	}
	if v.tg.Agrees(got, want) {
		return true
	}
	scalar := map[string]bool{"int": true, "f64": true, "bool": true, "string": true}
	if scalar[got] || scalar[want] {
		return false // ADR 0030: a language scalar is not a host type by realization
	}
	hg, hw := v.tg.HostType(got), v.tg.HostType(want)
	return hg != "" && hg == hw && !strings.HasPrefix(hg, "/*")
}

// hasLength is whether a value of type t has a length on this target: a
// property of its REPRESENTATION, ρ_T(t). A table, a buffer, a map, a string
// and a host type have one; a float and a bool do not; an integer has one only
// where ρ_T realizes it as a table of limbs, `(big-repr limbs)` (ADR 0029).
func (v *verifier) hasLength(t string) bool {
	switch t {
	case "f64", "bool":
		return false
	}
	if s := sortOf(v.tg, t); s == "int" || s == core.U64Type {
		return false
	} else if s == core.BigType {
		return v.tg.BigRepr == "limbs"
	}
	return true
}

type kind uint8

const (
	kFunc  kind = iota
	kArm        // an `if` arm
	kScope      // a build, build-map or tabulate body
	kLoop       // a loop body
)

type ctx struct {
	kind kind
	// The arm's guard: entered only when guard has the value side (Theorem
	// E). guarded is false for a region no branch enters.
	guard   V
	side    bool
	guarded bool
}

// region walks r in scope, checks W2–W6, and returns the argument lists of the
// yields (outside a loop) or of the breaks and continues (in a loop body) of
// its terminator tree, which its owner checks against its results (W4).
func (v *verifier) region(r *Region, c ctx) [][]V {
	mark := len(v.undo)
	defer func() {
		for _, x := range v.undo[mark:] {
			v.scope[x] = false
		}
		v.undo = v.undo[:mark]
	}()
	for _, x := range r.Params {
		v.enter(x)
	}
	for _, pi := range r.Pis {
		v.use(pi.Of, "a π")
		v.use(pi.Other, "a π")
		if pi.Len {
			if t := v.ty(pi.Of); !v.hasLength(t) {
				v.add("W6: a length π on %%%d, whose type %s has no length", pi.Of, t)
			}
		} else if !v.agrees(v.ty(pi.V), v.ty(pi.Of)) {
			v.add("W6: π %%%d is %s and its source %%%d is %s", pi.V, v.ty(pi.V), pi.Of, v.ty(pi.Of))
		}
		v.justified(pi, c)
		v.enter(pi.V)
	}
	for i := range r.Stmts {
		v.stmt(&r.Stmts[i])
	}
	return v.terminator(r, c)
}

// A π IS JUSTIFIED BY ITS ARM'S GUARD (Theorem E, spec §6): the region is
// entered only when its guard c has the value b, and the π states a literal
// ⟦c⟧ = b implies. The literals implied are a homomorphism over how lowering
// builds a guard (implied), compared modulo π and ascription, a π being its
// source renamed (L9), and a constant by its literal. W6 checked a π's types
// only, and a π on the wrong table passed it (work-2026-10-22 §5).
func (v *verifier) justified(pi Pi, c ctx) {
	if !c.guarded {
		v.add("W6: π %%%d is on a region no branch enters, so no guard justifies it (Theorem E)", pi.V)
		return
	}
	lits, reachable := v.implied(c.guard, c.side, 0)
	if !reachable {
		return // no execution enters the arm: every literal holds of it
	}
	for _, l := range lits {
		if v.states(pi, l) {
			return
		}
	}
	if v.unimplied != nil {
		v.unimplied(pi)
		return
	}
	what := fmt.Sprintf("%%%d %s %%%d", pi.Of, pi.Rel, pi.Other)
	if pi.Len {
		what = fmt.Sprintf("(len %%%d) %s %%%d", pi.Of, pi.Rel, pi.Other)
	}
	side := "true"
	if !c.side {
		side = "false"
	}
	v.add("W6: π %%%d states %s, which its arm's guard %%%d = %s does not imply (Theorem E)", pi.V, what, c.guard, side)
}

// dropUnimplied drops each π its arm's guard does not imply, by the verifier's own rule: what a pass that answers a test calls after it. A test answered is a constant, which implies nothing, and neither does a connective over one
// imply what that test said, though the facts make it true. A π is its source with a fact, so its uses become its source's; a fact dropped weakens and is never unsound. Which names go was a list of the tests answered, by their
// operands, once in each of two passes, and a second copy of a constant was no operand of any (W6; deadarms-2026-12-22). PlantPiFault drops none.
func dropUnimplied(tg *emit.Target, f *Func) {
	if PlantPiFault {
		return
	}
	ren := map[V]V{}
	v := &verifier{tg: tg, p: &Program{Target: tg.Name, Stage: StageA, Funcs: []*Func{f}}, f: f, add: func(string, ...any) {}, globals: map[string]bool{},
		unimplied: func(pi Pi) { ren[pi.V] = pi.Of }}
	v.regions()
	if len(ren) == 0 {
		return
	}
	f.Walk(func(r *Region) {
		keep := r.Pis[:0]
		for _, pi := range r.Pis {
			if _, gone := ren[pi.V]; !gone {
				keep = append(keep, pi)
			}
		}
		r.Pis = keep
	})
	f.rename(ren)
}

// literal is x REL y.
type literal struct {
	x, y V
	rel  string
}

// implied is the set of literals ⟦c⟧ = b implies. A comparison implies its
// literal, or its negation's, and an ascription or a π its source's. A guard
// built as `c = if a { arm₀ } else { arm₁ }` (lowering's ∧, ∨ and ¬, and
// chains of them) implies the MEET over the routes by which c can be b: a
// route is a path through an arm's branch tree to a yield, and implies its
// path's guards and what its yield implies being b; a constant yield is a
// route only if it is b.
//
//	I(x REL y, b) = {x REL y} if b, {x ¬REL y} if not
//	I(if a {arm₀} else {arm₁}, b) = ⋂ { I(a, true) ∪ R : R a route of arm₀ to b }
//	                              ∩ ⋂ { I(a, false) ∪ R : R a route of arm₁ to b }
//
// So a ∧ t is I(a, true) ∪ I(t, true) when true, and nothing atomic when
// false; a ∨ e is I(a, false) ∪ I(e, false) when false. The second result is
// false when no route reaches b: the arm is unreachable, and every literal
// holds of it vacuously.
func (v *verifier) implied(c V, b bool, depth int) ([]literal, bool) {
	if depth > 64 {
		return nil, true
	}
	c = v.root(c)
	if m, ok := v.lits[litKey{c, b}]; ok {
		return m.lits, m.reachable
	}
	lits, reachable := v.implied1(c, b, depth)
	if v.lits == nil {
		v.lits = map[litKey]litSet{}
	}
	v.lits[litKey{c, b}] = litSet{lits, reachable}
	return lits, reachable
}

func (v *verifier) implied1(c V, b bool, depth int) ([]literal, bool) {
	s := v.def[c]
	if s == nil {
		return nil, true
	}
	switch {
	case s.Op.IsCmp() && len(s.Args) == 2:
		rel := relOf(s.Op)
		if !b {
			rel = negate(rel)
		}
		return []literal{{s.Args[0], s.Args[1], rel}}, true
	case s.Op == OConst && s.Lit != nil && s.Lit.Kind == core.KBool:
		return nil, (s.Lit.Int != 0) == b
	case s.Op == OCall && len(s.Args) == 2 && v.callRel(s.Name) != "":
		// The unsigned word's order is ℤ's on the integers it holds (words.go),
		// and a host's comparison is the one the target's classification says,
		// as lowering read it when it placed the π (lower.go, cond): on a
		// value no analysis reads as an integer, the π is idle (L9).
		rel := v.callRel(s.Name)
		if !b {
			rel = negate(rel)
		}
		return []literal{{s.Args[0], s.Args[1], rel}}, true
	case s.Op == OThe && len(s.Args) == 1:
		return v.implied(s.Args[0], b, depth+1)
	case s.Op == OCall && v.calleeOf(s.Name) != nil:
		for k, r := range s.Res {
			if r == c {
				return v.throughCall(s, k, b, depth+1)
			}
		}
	case s.Op == OIf && len(s.Sub) == 2:
		// THE k-TH RESULT OF A CHOICE OF SEVERAL (the evaluator's L6 joins two choices on one condition into one with both
		// results): its routes end in each arm's k-th yield, as the one result's end in its one. PlantIfResultFirst reads the
		// first yield whatever the result.
		k := -1
		for j, r := range s.Res {
			if r == c {
				k = j
			}
		}
		if k < 0 {
			return nil, true
		}
		if PlantIfResultFirst {
			k = 0
		}
		var meet []literal
		any := false
		for i, arm := range s.Sub {
			guard, ok := v.implied(s.Args[0], i == 0, depth+1)
			if !ok {
				continue
			}
			for _, route := range v.routes(arm, b, depth+1, k, len(s.Res)) {
				lits := append(append([]literal(nil), guard...), route...)
				if !any {
					meet, any = lits, true
				} else {
					meet = v.intersect(meet, lits)
				}
			}
		}
		return meet, any
	}
	return nil, true
}

// routes are the literal sets of r's paths to a yield of a value that may be
// b: each branch's guard on the side taken, and the yield's being b.
func (v *verifier) routes(r *Region, b bool, depth, k, n int) [][]literal {
	switch r.T {
	case TBranch:
		var out [][]literal
		for _, side := range []struct {
			arm  *Region
			take bool
		}{{r.Then, true}, {r.Else, false}} {
			g, ok := v.implied(r.Cond, side.take, depth+1)
			if !ok {
				continue
			}
			for _, rt := range v.routes(side.arm, b, depth+1, k, n) {
				out = append(out, append(append([]literal(nil), g...), rt...))
			}
		}
		return out
	case TYield:
		if len(r.Args) != n || k >= n {
			return nil
		}
		lits, ok := v.implied(r.Args[k], b, depth+1)
		if !ok {
			return nil
		}
		return [][]literal{lits}
	}
	return nil // no value leaves it: no route
}

// intersect is the literals of a that b states too.
func (v *verifier) intersect(a, b []literal) []literal {
	var out []literal
	for _, x := range a {
		for _, y := range b {
			if v.sameLit(x, y) {
				out = append(out, x)
				break
			}
		}
	}
	return out
}

func (v *verifier) sameLit(x, y literal) bool {
	return (x.rel == y.rel && v.same(x.x, y.x) && v.same(x.y, y.y)) ||
		(x.rel == flip(y.rel) && v.same(x.x, y.y) && v.same(x.y, y.x))
}

// root is a value with its π-parameters and ascriptions taken off: the value
// it renames (L9).
func (v *verifier) root(x V) V {
	for i := 0; i < 256 && x >= 0 && int(x) < len(v.alias); i++ {
		if v.alias[x] != x {
			x = v.alias[x]
			continue
		}
		// A CONVERSION BETWEEN REPRESENTATIONS is the identity on the integer
		// it holds (ADR 0083): the word selection converts only a value in
		// U ∩ S (words.go), so its comparison's operands are the π's.
		if s := v.def[x]; s != nil && s.Op == OCall && len(s.Args) == 1 && (s.Name == "u64-of" || s.Name == "int-of-u64") {
			x = s.Args[0]
			continue
		}
		break
	}
	return x
}

// callRel is a comparison call's relation: the unsigned word's (wordRel), or a
// host primitive's by the target's classification (classify), "" for another.
func (v *verifier) callRel(name string) string {
	if r := wordRel[name]; r != "" {
		return r
	}
	if p, ok := v.tg.Prims.Get(name); ok {
		if o, _, ok := classify(v.tg, name, p, 2, Options{}); ok && o.IsCmp() {
			return cmpRel[o]
		}
	}
	return ""
}

// wordRel is the unsigned word's comparisons' relations (words.go, wordOp).
var wordRel = map[string]string{"u64=": "eq", "u64<": "lt", "u64<=": "le", "u64>": "gt", "u64>=": "ge"}

// same reports one value: equal modulo π, or two constants of one literal.
func (v *verifier) same(a, b V) bool {
	a, b = v.root(a), v.root(b)
	if a == b {
		return true
	}
	sa, sb := v.def[a], v.def[b]
	if sa == nil || sb == nil || sa.Op != OConst || sb.Op != OConst || sa.Lit == nil || sb.Lit == nil {
		return false
	}
	if sa.Lit.String() != sb.Lit.String() {
		// equal numbers spelled apart, `1` and `1.0` (see below)
		qa, oka := ratOfLit(sa.Lit)
		qb, okb := ratOfLit(sb.Lit)
		return oka && okb && qa.Cmp(qb) == 0 && !PlantNumeralsApartBySort
	}
	// one literal is one element of its sort: a constant's range type, which
	// the decision gives it at IR_P, is a fact about the same integer
	ta, tb := v.f.Types[a], v.f.Types[b]
	if ta == tb || (isIntegerType(ta) && isIntegerType(tb)) {
		return true
	}
	// A NUMERAL IS ONE ELEMENT OF ℚ (ADR 0188) at whatever sort holds it, ℤ ⊂ ℚ: the 1 an F64 comparison holds at N and the
	// 1 a π restates before its arm as an integer are one number. Apart by sort, `if y >= 0 && y <= 1 { g(y) }` on a double
	// failed W6 (a correct program refused since 5(d), found moving ir's tests). PlantNumeralsApartBySort keeps them apart.
	return isNumeralLit(sa.Lit) && isNumeralLit(sb.Lit) && !PlantNumeralsApartBySort
}

// isNumeralLit says a literal is a number: an integer or a decimal, an element of ℚ.
func isNumeralLit(t *core.Term) bool { return t.Kind == core.KInt || t.Kind == core.KDec }

// ratOfLit is a numeral's value in ℚ.
func ratOfLit(t *core.Term) (*big.Rat, bool) {
	switch t.Kind {
	case core.KInt:
		return new(big.Rat).SetInt64(t.Int), true
	case core.KDec:
		return t.Dec.Rat(), true
	}
	return nil, false
}

// PlantNumeralsApartBySort compares two equal numerals as two operands where their sorts differ.
var PlantNumeralsApartBySort bool

func isIntegerType(ty string) bool {
	if ty == "int" {
		return true
	}
	_, _, ok := core.RangeEnds(ty)
	return ok
}

// states reports whether π states literal l, as written or flipped: x REL y is
// y flip(REL) x. A length π states (len Of) REL Other, so its literal's side
// is a value defined as the length of a table that is Of, modulo π.
func (v *verifier) states(pi Pi, l literal) bool {
	match := func(x V, rel string, y V) bool {
		if rel != pi.Rel || !v.same(y, pi.Other) {
			return false
		}
		if !pi.Len {
			return v.same(x, pi.Of)
		}
		s := v.def[v.root(x)]
		return s != nil && s.Op == OLen && len(s.Args) == 1 && v.root(s.Args[0]) == v.root(pi.Of)
	}
	return match(l.x, l.rel, l.y) || match(l.y, flip(l.rel), l.x)
}

// neverCompletes says a statement's value set is ∅, so nothing after it runs (ADR 0090: 0 is initial, a statement into ∅ is
// k ∘ h = h): a call into ∅; a loop whose body's terminator tree has no break, so no exit leaves it, only continues and crashes;
// a choice no arm of which yields. A loop whose every exit crashes, followed by code, was refused by W3 as falling out of it,
// the program correct (staledead-2026-12-10, found writing PlantNeverIsTop's witness). PlantLoopIntoEmptyFalls reads a call
// into ∅ alone, as before.
func (v *verifier) neverCompletes(s *Stmt) bool {
	switch {
	case s.Op == OCall:
		return v.tg.IsBottom(s.Name)
	case PlantLoopIntoEmptyFalls:
		return false
	case s.Op == OLoop && len(s.Sub) == 1:
		return !exitsBy(s.Sub[0], TBreak)
	case s.Op == OIf && len(s.Sub) > 0:
		for _, sub := range s.Sub {
			if exitsBy(sub, TYield) {
				return false
			}
		}
		return true
	}
	return false
}

// exitsBy says some leaf of r's terminator tree is a terminator of kind t.
func exitsBy(r *Region, t Term) bool {
	switch r.T {
	case t:
		return true
	case TBranch:
		return exitsBy(r.Then, t) || exitsBy(r.Else, t)
	}
	return false
}

// PlantLoopIntoEmptyFalls reads only a call into ∅ as never completing, as before: a loop whose every exit crashes, followed by
// code, is then refused by W3 (TestALoopNoExitLeavesIsIntoTheEmptySet).
var PlantLoopIntoEmptyFalls bool

func (v *verifier) terminator(r *Region, c ctx) [][]V {
	for _, a := range r.Args {
		v.use(a, r.T.String())
	}
	switch r.T {
	case TYield:
		if c.kind == kLoop {
			v.add("W3: yield in a loop body; a loop is left by break")
			return nil
		}
		return [][]V{r.Args}
	case TBreak, TContinue:
		if c.kind != kLoop {
			v.add("W3: %s outside a loop body's terminator tree (exits are single-level, spec §1.3)", r.T)
			return nil
		}
		return [][]V{append([]V{V(r.T)}, r.Args...)} // tagged: the owner splits break from continue
	case TBranch:
		v.use(r.Cond, "a branch")
		if !v.agrees(v.ty(r.Cond), "bool") {
			if v.wrong != nil {
				v.cur = nil
				v.wrong(r.Cond, "bool", "a condition")
			}
			v.add("W5: a branch on %%%d, which is %s", r.Cond, v.ty(r.Cond))
		}
		then, els := c, c
		then.guard, then.side, then.guarded = r.Cond, true, true
		els.guard, els.side, els.guarded = r.Cond, false, true
		return append(v.region(r.Then, then), v.region(r.Else, els)...)
	case TUnreachable:
		// NO EXIT, so it contributes nothing to its owner's results. It is
		// sound only if control really cannot fall out: the region's last
		// statement is the crash (spec/errors.md §8).
		if n := len(r.Stmts); n == 0 || !v.neverCompletes(&r.Stmts[n-1]) {
			v.add("W3: unreachable, but the region does not end in a statement that never completes (a call into ∅, abandon or a declaration whose result is ∅, or a loop no exit leaves), so control may fall out of it")
		}
		return nil
	}
	return nil
}

// mapSlots is the number of slots a map's value has: its product's components,
// or one. A type the typing left unknown is one slot.
func mapSlots(ty string) int {
	if _, val, ok := core.MapTypes(ty); ok {
		if parts := core.ProdTypes(val); len(parts) >= 2 {
			return len(parts)
		}
	}
	return 1
}

// sigma is Σ's arity table: operands and results, -1 for "any number".
var sigma = map[Op][2]int{
	OConst: {0, 1}, OGlobal: {0, 1},
	OAdd: {2, 1}, OSub: {2, 1}, OMul: {2, 1}, ONeg: {1, 1}, ODiv: {2, 1}, ORem: {2, 1},
	OAnd: {2, 1}, OOr: {2, 1}, OXor: {2, 1}, ONot: {1, 1}, OShl: {2, 1}, OShr: {2, 1}, OMod: {2, 1}, OPow: {2, 1},
	OEq: {2, 1}, ONe: {2, 1}, OLt: {2, 1}, OLe: {2, 1}, OGt: {2, 1}, OGe: {2, 1},
	OIndex: {2, 1}, OLen: {1, 1}, OArray: {-1, 1}, OMap: {-1, 1}, ORead: {2, -1},
	OKeys: {1, 1}, OSet: {3, 1}, OInsert: {-1, 1},
	OIf: {1, -1}, OLoop: {-1, -1}, OTabulate: {1, 1},
	OThe: {1, 1}, ORequire: {-1, 0},
	ORestrict: {2, 1}, OAssume: {1, 0}, OZero: {0, 1},
	OCellRef: {-1, 1}, OCellFresh: {0, 1}, OCellGet: {1, 1}, OStorage: {1, 1},
	OFn: {-1, 1}, OCellSet: {2, 0},
	ONew: {1, 1}, ONewMap: {1, 1}, OFreeze: {1, 1}, OCopyMap: {1, 1},
}

var subs = map[Op]int{OIf: 2, OLoop: 1, OTabulate: 1, OFn: 1}

func (v *verifier) stmt(s *Stmt) {
	v.cur = s
	where := "(" + s.Op.String() + " …)"
	for _, a := range s.Args {
		v.use(a, where)
	}
	// A TABLE'S STORAGE (ADR 0092): one pointer, used by a statement that makes
	// a table.
	if len(s.Store) > 0 {
		if len(s.Store) != 1 || (s.Op != ONew && s.Op != OTabulate && s.Op != OArray) {
			v.add("W4: %s takes no storage", where)
		}
		for _, a := range s.Store {
			v.use(a, where)
		}
	}
	// W4: arities.
	if s.Op == OCall {
		p, ok := v.tg.Prims.Get(s.Name)
		if v.p.Stage == StageP {
			p = loweredInMessages(v.tg, p) // as the rung holds what a message does (big.go)
		}
		if !ok {
			v.add("W10: %s is not a primitive of target %s", s.Name, v.tg.Name)
		} else {
			if len(p.Args) > 0 && len(s.Args) != len(p.Args) {
				v.add("W4: %s takes %d arguments, given %d", s.Name, len(p.Args), len(s.Args))
			}
			want := 1
			if len(p.Results) >= 2 {
				want = len(p.Results)
			}
			if len(s.Res) != want {
				v.add("W4: %s has %d results, bound to %d", s.Name, want, len(s.Res))
			}
			for j, a := range s.Args {
				// A LENDING VARIANT'S BUFFER (emit/lend.go) is the λ's, declared
				// `buffer any`: its type is checked as one with b′, which is
				// its last version, and with the region's parameter (fnRegion)
				if k := p.Lends(); k > 0 && j >= p.LendArg && j < p.LendArg+k {
					if i := j - p.LendArg; len(s.Res) > i && !sameTable(v.f.Types[s.Res[i]], v.f.Types[a]) {
						v.add("W5: %s's b′ %%%d is %s, and the buffer it lends %%%d is %s", s.Name, s.Res[i], v.f.Types[s.Res[i]], a, v.f.Types[a])
					}
					continue
				}
				if j < len(p.Args) {
					v.flowDeclared(a, v.tg.Flat(p.Args[j]), fmt.Sprintf("%s's argument %d", s.Name, j+1))
				}
			}
		}
	} else if ar, ok := sigma[s.Op]; ok {
		if ar[0] >= 0 && len(s.Args) != ar[0] {
			v.add("W4: %s takes %d operands, given %d", where, ar[0], len(s.Args))
		}
		if ar[1] >= 0 && len(s.Res) != ar[1] {
			v.add("W4: %s has %d results, bound to %d", where, ar[1], len(s.Res))
		}
		if s.Op == OMap && len(s.Args)%2 != 0 {
			v.add("W4: a map literal's operands are pairs")
		}
		// A MAP'S VALUE IS ITS SLOTS (emit/mapprod.go): a read gives its tag and
		// one result per component of the value's type, an insert takes one
		// operand per component after the map and the key.
		if (s.Op == ORead || s.Op == OInsert) && len(s.Args) > 0 {
			n := mapSlots(v.f.Types[s.Args[0]])
			if s.Op == ORead && len(s.Res) != 1+n {
				v.add("W4: %s reads a map whose value has %d slot(s), bound to %d results", where, n, len(s.Res))
			}
			if s.Op == OInsert && len(s.Args) != 2+n && !s.Removes() {
				v.add("W4: %s inserts into a map whose value has %d slot(s), given %d operands", where, n, len(s.Args))
			}
		}
	} else {
		v.add("W4: an operation outside Σ, %d", s.Op)
	}
	if n, ok := subs[s.Op]; ok && len(s.Sub) != n {
		v.add("W4: %s owns %d regions, not %d", where, n, len(s.Sub))
		return
	} else if !ok && len(s.Sub) > 0 {
		v.add("W4: %s owns no region", where)
		return
	}
	if s.Op == OGlobal && s.Lit == nil && !v.globals[s.Name] {
		v.add("W2: the global %s is not declared", s.Name)
	}
	// W5: operand sorts.
	// THE DOUBLES' OWN OPERATIONS (ADR 0086, numbers.md §6.2) are those F64 is
	// closed under, so no rounding is needed: N's order and equality on two
	// doubles, which IEEE 754 compares as reals, and negation. Every other
	// operation on a double is a realization's call (doubles.go).
	doubles := len(s.Args) > 0
	for _, a := range s.Args {
		doubles = doubles && v.f.Types[a] == core.F64Name
	}
	// A CONSTANT IS OF ITS LITERAL'S KIND: `(val (%9 int) (const "x"))` was typed by unification with a loop's integer variable
	// and printed `v3 = "x"` into a Go int (emitstaged-2026-12-06). PlantConstKindUnchecked.
	if !PlantConstKindUnchecked {
		if lk := v.litKind(s); lk != "" {
			v.add("W5: %%%d is %s and holds the %s literal %s", s.Res[0], v.ty(s.Res[0]), lk, s.Lit)
		}
	}
	switch {
	case s.Op == ONeg && doubles:
		v.flow(s.Res[0], core.F64Name, where)
	case s.Op.IsCmp() && doubles:
	case (s.Op.IsArith() || s.Op.IsCmp()) && v.readsDouble(s):
		// the double word's operation: its operands are W14's, a natural or a
		// signed word each, extended by the printer (ADR 0105)
	case s.Op.IsArith() || s.Op.IsCmp():
		for _, a := range s.Args {
			// what is held as the host's integer of any size is no operand of the word's operation: `v0 == 0` of a *big.Int is no Go, and of a BigInt is false whatever it is (wideparam-2026-12-29)
			if v.p.Stage == StageP && v.tg.HasBig() && v.tg.ValueType(v.f.Types[a]) == core.BigType && !v.hostsOwn(a) && !PlantWordsOpOnAnInteger {
				v.add("W5: %%%d is %s, an integer past every word, and flows into %s, the word's", a, v.ty(a), where)
				continue
			}
			v.flow(a, "int", where)
		}
	case s.Op == ORequire && s.Claim != nil:
	case s.Op == OIf || s.Op == ORequire || s.Op == OAssume:
		v.flow(s.Args[0], "bool", where)
	case s.Op == ORestrict:
		v.flow(s.Args[1], "int", where+"'s length")
	case s.Op == OArray && !PlantArrayEntryUnchecked:
		// A TABLE LITERAL'S ENTRIES ARE ONE KIND, its element's: `[]float64{1.0, "a"}` was printed for `array { 1.0, "a" }`
		// claimed Array(F64) (emitstaged-2026-12-06). PlantArrayEntryUnchecked.
		if el := core.ArrayElem(strings.Replace(v.ty(s.Res[0]), "buffer ", "array ", 1)); el != "" {
			for _, a := range s.Args {
				v.entry(a, el, where)
			}
		}
	case s.Op == OInsert || s.Op == OMap:
		// a host's value flows into its map's, each slot of a product into its own (hostjoin.go)
		if _, val, ok := core.MapTypes(strings.TrimPrefix(v.ty(s.Res[0]), "buffer ")); ok && !PlantHostEntryUnchecked {
			ts := []string{val}
			if ps := core.ProdTypes(val); ps != nil {
				ts = ps
			}
			at := func(vs []V) {
				for j, a := range vs {
					if len(vs) == len(ts) && (hostSet(v.tg, ts[j]) || hostSet(v.tg, v.ty(a))) {
						v.flow(a, ts[j], where+"'s value")
					}
				}
			}
			if s.Op == OInsert {
				at(s.Args[2:])
			} else {
				for j := 1; j < len(s.Args); j += 2 {
					at(s.Args[j : j+1])
				}
			}
		}
	case s.Op == OIndex, s.Op == OSet:
		if len(s.Args) >= 2 {
			v.flow(s.Args[1], "int", where+"'s index")
		}
		// A STORE'S VALUE FLOWS INTO ITS BUFFER'S ELEMENT, by sort as into a declared position: an integer into a table of
		// truth values was printed as Go's `v[0] = 5` into a []bool, which Go refuses (emitstaged-2026-12-06).
		// PlantSetValueUnchecked checks only the index, as before.
		// By KIND, not representation: an integer held in the word, the unsigned word, a range or above the word is one kind,
		// which the words pass converts between (ADR 0083); a truth value, a text or a number is another.
		if s.Op == OSet && len(s.Args) >= 3 {
			v.entryWord(s.Args[2], s.Args[0], where)
		}
		if s.Op == OSet && len(s.Args) >= 3 && !PlantSetValueUnchecked {
			if el := core.ArrayElem(strings.Replace(v.ty(s.Args[0]), "buffer ", "array ", 1)); el != "" {
				if a, b := valueKind(el), valueKind(v.ty(s.Args[2])); a != "" && b != "" && a != b {
					v.add("W5: %%%d is %s and flows into %s's value, which is %s", s.Args[2], v.ty(s.Args[2]), where, el)
				} else if (hostSet(v.tg, el) || hostSet(v.tg, v.ty(s.Args[2]))) && !PlantHostEntryUnchecked {
					v.flow(s.Args[2], core.ArrayElem(strings.Replace(v.ty(s.Res[0]), "buffer ", "array ", 1)), where+"'s value") // the version it makes holds what was there and it
				}
			}
		}
	}
	// The regions, and W3/W4 at their exits.
	switch s.Op {
	case OFn:
		v.fnRegion(s, where)
	case OIf:
		for i, sub := range s.Sub {
			v.results(v.region(sub, ctx{kind: kArm, guard: s.Args[0], side: i == 0, guarded: true}), s.Res, where)
		}
	case OTabulate:
		body := s.Sub[0]
		if len(body.Params) != 1 {
			v.add("W4: %s's region has %d parameters, not 1", where, len(body.Params))
		}
		ys := v.region(body, ctx{kind: kScope})
		if s.Op == OTabulate {
			for _, y := range ys {
				if len(y) != 1 {
					v.add("W4: a tabulate's rule yields %d values, not 1", len(y))
				} else {
					v.entryWord(y[0], s.Res[0], where)
					if el := core.ArrayElem(unbuffer(v.ty(s.Res[0]))); el != "" && !PlantRulesEntryUnchecked {
						v.entry(y[0], el, where)
					}
				}
			}
		} else {
			v.results(ys, s.Res, where)
		}
	case OLoop:
		body := s.Sub[0]
		if len(body.Params) != len(s.Args) {
			v.add("W4: a loop with %d parameters and %d initial values", len(body.Params), len(s.Args))
		}
		for j, a := range s.Args {
			if j < len(body.Params) {
				v.flow(a, v.ty(body.Params[j]), "a loop parameter")
			}
		}
		for _, exit := range v.region(body, ctx{kind: kLoop}) {
			vals := exit[1:]
			if Term(exit[0]) == TContinue {
				if len(vals) != len(body.Params) {
					v.add("W4: continue passes %d values to %d loop parameters", len(vals), len(body.Params))
					continue
				}
				for j, a := range vals {
					v.flow(a, v.ty(body.Params[j]), "a loop parameter")
				}
			} else {
				v.results([][]V{vals}, s.Res, "a loop's break")
			}
		}
	}
	for _, x := range s.Res {
		v.enter(x)
	}
}

// results checks exits against an owner's results (W4, W5).
func (v *verifier) results(exits [][]V, res []V, where string) {
	for _, ys := range exits {
		if len(ys) != len(res) {
			v.add("W4: %s's region leaves with %d values and it has %d results", where, len(ys), len(res))
			continue
		}
		for j, y := range ys {
			// A WORD INTO A JOIN THE DOUBLE WORD HOLDS (ADR 0153, eshapes-research §1) is extended by every printer: its
			// sort is what agrees, its range a fact the join's type need not contain
			if v.dbl[res[j]] && (v.ty(y) == "int" || v.ty(y) == core.U64Type || strings.HasPrefix(v.ty(y), "int ")) &&
				!PlantW5DoubleJoinRange {
				continue
			}
			v.flow(y, v.ty(res[j]), where+"'s result")
		}
	}
}

// ---------------------------------------------------------------- W7

// linear checks W7 on every path: a buffer is consumed at most once, and read
// only before it is consumed. A path through a loop body that ends in
// `continue` runs again, so on it no buffer defined outside the loop may be
// consumed; a path that ends in `break` runs once, and may.
type linear struct {
	v     *verifier
	entry []map[V]bool // per enclosing loop: what was consumed before its body began
}

func (l *linear) root(x V) V {
	for x >= 0 && int(x) < len(l.v.alias) && l.v.alias[x] != x {
		x = l.v.alias[x]
	}
	return x
}

// PlantW5DoubleJoinRange checks a word yielded into a join of the double word by its range, as before: the JVM's rationals,
// whose `if` joins a word of all S into the double word, are refused (TestARationalOfAnySize).
var PlantW5DoubleJoinRange bool

// PlantW14TableUnread reads no table of double words in W14 (TestADoubleWordTable).
var PlantW14TableUnread bool

// PlantMapLengthNoUse exempts a map's length from W7, as it was: one read after an insert
// verifies (TestAMapsLengthAfterItsInsertIsAUse).
var PlantMapLengthNoUse bool

func (l *linear) isMap(x V) bool {
	return x >= 0 && int(x) < len(l.v.f.Types) && strings.HasPrefix(l.v.f.Types[x], "map ")
}

func (l *linear) isBuf(x V) bool {
	r := l.root(x)
	return r >= 0 && int(r) < len(l.v.buf) && l.v.buf[r]
}

// region walks r with the consumed set of its path; loop is the depth of the
// innermost loop body r is in. It returns the set after r (a union over r's
// own branch arms, for an owner that joins).
func (l *linear) region(r *Region, consumed map[V]bool, loop int) map[V]bool {
	cons := func(x V, what string) {
		if !l.isBuf(x) {
			return
		}
		rt := l.root(x)
		if consumed[rt] {
			l.v.add("W7: buffer %%%d is consumed twice on one path (%s)", rt, what)
		}
		consumed[rt] = true
	}
	read := func(x V, what string) {
		if l.isBuf(x) && consumed[l.root(x)] {
			l.v.add("W7: buffer %%%d is used after it was consumed (%s)", l.root(x), what)
		}
	}
	for i := range r.Stmts {
		s := &r.Stmts[i]
		where := "(" + s.Op.String() + " …)"
		// A LENGTH IS NOT A USE: `set` passes its buffer's length through, so
		// len ∘ set = len ∘ π₁ and the length of a consumed buffer is its
		// successor's. Linearity orders what a store can change, and a table's length
		// sees no store. A MAP'S sees every
		// insert of a new key, so it is a use: read after one, it is another number.
		if s.Op != OLen || len(s.Args) == 1 && l.isMap(s.Args[0]) && !PlantMapLengthNoUse {
			for _, a := range s.Args {
				read(a, where)
			}
		}
		switch s.Op {
		case OSet, OInsert:
			if len(s.Args) > 0 {
				if !l.isBuf(s.Args[0]) {
					l.v.add("W7: %s stores into %%%d, which is not a live buffer (a frozen table, ADR 0031)", where, s.Args[0])
				}
				cons(s.Args[0], where)
			}
		case OFreeze:
			cons(s.Args[0], where)
		case OCall:
			if p := l.v.tg.Prims.At(s.Name); p.Kind == "stmt" && len(s.Args) > p.Value && (p.Result != core.UnitType || PlantUnitCallConsumes) {
				cons(s.Args[p.Value], s.Name)
			}
			// A MAP'S GROWTH IS A MOVE (ADR 0215), B ⊸ B, called as its term's function (realize.go's storage callees) as
			// it was inlined: the table it is given is consumed, and a read of it after is of a version gone
			if op := storageOp(l.v.tg, s.Name); grows(op) && len(s.Args) > 0 && !PlantGrowNotConsumed {
				cons(s.Args[0], op)
			}
		case OLoop:
			for _, a := range s.Args {
				cons(a, "a loop's initial value")
			}
			after := copySet(consumed)
			l.entry = append(l.entry, copySet(consumed))
			l.loopBody(s.Sub[0], consumed, after, loop+1)
			l.entry = l.entry[:len(l.entry)-1]
			consumed = after
		case OIf:
			a := l.region(s.Sub[0], copySet(consumed), loop)
			b := l.region(s.Sub[1], copySet(consumed), loop)
			consumed = union(a, b)
		case OTabulate:
			consumed = l.region(s.Sub[0], copySet(consumed), loop)
		}
	}
	switch r.T {
	case TYield, TBreak:
		for _, a := range r.Args {
			read(a, r.T.String())
			cons(a, r.T.String())
		}
	case TContinue:
		for _, a := range r.Args {
			read(a, "continue")
			cons(a, "continue")
		}
		// This path runs again: nothing from outside the loop may be consumed on
		// it. What was consumed before the loop began is not this path's.
		entry := map[V]bool{}
		if len(l.entry) > 0 {
			entry = l.entry[len(l.entry)-1]
		}
		for x := range consumed {
			if !entry[x] && int(x) < len(l.v.depth) && l.v.depth[x] < loop && l.v.defined[x] {
				l.v.add("W7: buffer %%%d, defined outside a loop, is consumed on a path that continues it, so on every iteration", x)
			}
		}
	case TBranch:
		read(r.Cond, "branch")
		a := l.region(r.Then, copySet(consumed), loop)
		b := l.region(r.Else, copySet(consumed), loop)
		return union(a, b)
	}
	return consumed
}

// loopBody walks a loop body; after collects what its breaking paths consumed.
func (l *linear) loopBody(r *Region, consumed, after map[V]bool, loop int) {
	out := l.region(r, copySet(consumed), loop)
	for x := range out {
		after[x] = true
	}
}

func copySet(m map[V]bool) map[V]bool {
	out := make(map[V]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}

func union(a, b map[V]bool) map[V]bool {
	for k := range b {
		a[k] = true
	}
	return a
}

// isWordRep reports a word-width integer realization: the signed word or U.
func isWordRep(sort string) bool { return sort == "int" || sort == "u64" }

// fnRegion checks a λ the host applies during a call (ADR 0143): its type is
// a callback type's, its region takes the claim's parameters, and every exit
// yields one value, the λ's result. A region is a scope its values do not
// leave, as a loop's body is.
func (v *verifier) fnRegion(s *Stmt, where string) {
	q := strings.TrimPrefix(s.Type, core.CallbackPrefix)
	d, cs, ok := v.tg.CallbackDecl(q)
	if !strings.HasPrefix(s.Type, core.CallbackPrefix) || !ok {
		v.add("W4: %s's type %s is no callback type", where, s.Type)
		return
	}
	// A LENDING VARIANT'S λ (emit/lend.go) takes the lent buffer as its one
	// operand and its last parameter, and each exit hands its version back
	// first, then the claim's own result if it has one; any other takes none
	operands, yields := 0, max(1, len(emit.AnswerSets(d.Result)))
	if k := cs.Lends(); k > 0 {
		operands, yields = k, k
		yields += len(emit.AnswerSets(d.Result))
	}
	if len(s.Args) != operands {
		v.add("W4: %s of %s takes %d operand(s), given %d", where, q, operands, len(s.Args))
	}
	body := s.Sub[0]
	if k := len(s.Args); operands == k && k > 0 && len(body.Params) >= k {
		for i, x := range s.Args {
			if lp := body.Params[len(body.Params)-k+i]; !sameTable(v.f.Types[lp], v.f.Types[x]) {
				v.add("W5: %s's lent parameter %%%d is %s, and the buffer it is lent %%%d is %s", where, lp, v.f.Types[lp], x, v.f.Types[x])
			}
		}
	}
	if len(body.Params) != len(d.Params) {
		v.add("W4: %s's region has %d parameters, and %s has %d", where, len(body.Params), q, len(d.Params))
	}
	for _, exit := range v.region(body, ctx{kind: kScope}) {
		if len(exit) != yields {
			v.add("W4: %s's region yields %d values, not %d", where, len(exit), yields)
		}
	}
}

// secondClass is W16 (ADR 0143): a λ the host applies during a call is a
// second-class value, so each `fn` value is used exactly once, as a call's
// argument at a callback parameter. Yielded, stored, passed to anything else
// or to two calls, it would outlive the call, a closure the language does
// not have.
func (v *verifier) secondClass() {
	fns := map[V]bool{}
	uses := map[V]int{}
	bad := map[V]string{}
	v.f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op == OFn && len(s.Res) == 1 {
				fns[s.Res[0]] = true
			}
			var cb map[int]bool
			if s.Op == OCall {
				cb = callbackParams(v.tg.Prims.At(s.Name))
			}
			for j, a := range s.Args {
				uses[a]++
				if !cb[j] {
					bad[a] = fmt.Sprintf("an argument of (%s …) that is no callback parameter", s.Op)
				}
			}
		}
		for _, a := range r.Args {
			uses[a]++
			bad[a] = "a region's exit"
		}
		if r.T == TBranch {
			bad[r.Cond] = "a branch's condition"
		}
	})
	for f := range fns {
		switch {
		case bad[f] != "":
			v.add("W16: the λ %%%d is used as %s: a callback during a call is second-class (ADR 0143)", f, bad[f])
		case uses[f] != 1:
			v.add("W16: the λ %%%d is used %d times: a callback during a call is applied by one call (ADR 0143)", f, uses[f])
		}
	}
}

// PlantSecondClassUnchecked skips W16: an `fn` value used twice then
// verifies (TestTheVerifierRefusesAFirstClassCallback).
var PlantSecondClassUnchecked bool

// PlantSetValueUnchecked checks a store's index and not its value (TestAStoresValueIsItsBuffersElement).
var PlantSetValueUnchecked bool

// valueKind is a value type's kind for a store's W5: "integer", "bool", "string", or "" where it is none of these (a table,
// a number, a product), which the rule leaves to the others.
func valueKind(ty string) string {
	switch {
	case ty == "bool", ty == "string":
		return ty
	case ty == core.F64Name && !PlantDoubleKindless:
		return ty // a double is a kind of its own: `v0[0] = "x"` into a []float64 was printed (emitstaged-2026-12-06)
	case ty == "int", ty == "u64", ty == "big", strings.HasPrefix(ty, "int "):
		return "integer"
	case (strings.HasPrefix(ty, "array ") || strings.HasPrefix(ty, "buffer ")) && !PlantTableKindless:
		// a table is a kind of its own, a String another (Σ* and [0, n) → B, ADR 0187): `[]string{"c", v4}` of a []byte was
		// printed for `array { "c", utf8_encode(s) }` (evaltests-2026-12-07)
		return "table"
	case strings.HasPrefix(ty, "map ") && !PlantTableKindless:
		return "map"
	}
	return ""
}

// PlantTableKindless reads a table and a map as of no kind, as before: a String beside a table in a literal passes W5 (eval's
// TestAStringBesideATableIsTwoSorts).
var PlantTableKindless bool

// PlantConstKindUnchecked lets a constant hold a literal of another kind than its type, as before (ir's
// TestAConstantIsOfItsLiteralsKind).
var PlantConstKindUnchecked bool

// PlantDoubleKindless reads a double as of no kind, as before, and PlantArrayEntryUnchecked a table literal's entries as
// unchecked (emit's TestATablesEntriesAreOfItsElementsKind).
var PlantDoubleKindless, PlantArrayEntryUnchecked bool

// PlantGrowNotConsumed lets a map's growth, called as its term's function, leave its table unconsumed: a read of the old
// version after it is accepted (cmd/build's TestAReadAndItsInsertAreOneProbe, whose pairing across a read W7 then misses).
var PlantGrowNotConsumed bool

// PlantIfResultFirst reads a choice's first yield as each of its results' (Theorem E's routes).
var PlantIfResultFirst bool

// numeralIn is whether ty is a table whose elements hold every digit of the constant c's numeral: the numeral's own type, or the range the last pass proved of its digits.
func numeralIn(tg *emit.Target, ty string, c *core.Term) bool {
	k, ok := ConstValue(c)
	e := ElemOf(tg, unbuffer(ty))
	if !ok || e == "" {
		return false
	}
	if ty == NumeralType(tg) {
		return true
	}
	lo, hi, ranged := core.IntRangeBig(e)
	bits, err := tg.DigitBits()
	if !ranged || err != nil {
		return false
	}
	for _, d := range NumeralOf(k, bits) {
		if x := new(big.Int).SetUint64(d); x.Cmp(lo) < 0 || x.Cmp(hi) > 0 {
			return false
		}
	}
	return true
}

// PlantHostEntryUnchecked lets a table hold a host's value of another type than its element, as before: Go refused `[]*strings.Reader{v1, os.Stdin}` (TestAJoinOfTwoHostTypesIsAboveBoth).
var PlantHostEntryUnchecked bool

// PlantUnitCallConsumes takes a host statement that answers nothing for one whose value is the buffer it is given, as before
// (TestAHostsWalkGivesItsBufferBack).
var PlantUnitCallConsumes bool

// sameTable says two versions of a lent table have one representation. That a table was borrowed to be written, `buffer`, is said of the parameter it came in, and not of its versions: an exported
// function's own `inout` table, written by a function its host calls, was refused as two types (objects-2026-12-24). PlantLentMarkCompared.
func sameTable(x, y string) bool {
	return x == y || !PlantLentMarkCompared && unbuffer(x) == unbuffer(y)
}

// PlantLentMarkCompared compares the mark too (TestAnInoutParameterWrittenByAHostsFunction).
var PlantLentMarkCompared bool

// litKind is the kind of a constant's literal where its value is of another, and "" where the two agree or are not known.
func (v *verifier) litKind(s *Stmt) string {
	if s.Op != OConst || s.Lit == nil || len(s.Res) != 1 {
		return ""
	}
	ty := v.ty(s.Res[0])
	lk, tk := map[core.Kind]string{core.KStr: "string", core.KBool: "bool", core.KInt: "integer"}[s.Lit.Kind], valueKind(ty)
	if lk == "" || tk == "" || lk == tk || lk == "integer" && (tk == "bool" || tk == core.F64Name || numeralIn(v.tg, ty, s.Lit)) { // an integer held as a numeral is its digits (ADR 0157), a small one too
		return ""
	}
	return lk
}
