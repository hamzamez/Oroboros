package ir

import (
	"fmt"
	"maps"
	"math/big"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// LOWERING, L : residual → IR (spec §8).
//
// L carries an environment from the residual's de Bruijn binders to values: a
// stack of frames, one pushed per λ crossed, and a binder is its frame's slot.
// A λ's body is read through Closed(), which does not rebuild the term, so no
// binder is ever reopened and no term is ever copied (research §4).
//
// Every row of spec §8.1's table is a case below, and anything else is an
// error that names the term: the IR has no opaque operation.

// Options says what the pipeline has already decided when it hands L a
// residual.
type Options struct {
	// Decided: the residual has passed the legality check (ADR 0019): every
	// plain integer operation is proven inside its representation, and every
	// unproven one was rewritten to the target's checked form. Lowering then
	// writes each operation's mode, `exact` or `trap` (spec §4.4). Without it,
	// modes are left undecided, which is IR_A's normal state.
	Decided bool
	// Elements: the decision's own lowering (DischargeRanges), which lowers
	// an element claim's table, (#reqw d φ b) with φ emit.ElementsOf's, and
	// records the values it became, so the claim is decided on their element
	// intervals. Never set for the lowering that is printed: the table is a
	// copy of the argument there, which only the decision may compute.
	Elements bool
}

// promote turns a call of an overloaded host operator into the language's
// integer operation when typing has shown both operands are integers
// (JavaScript's `+` over its one number type). Promotion only adds equations
// (the operands and result are `int`), so re-typing after it is monotone and
// the loop in Lower reaches a fixpoint. It reports whether anything changed.
func promote(tg *emit.Target, f *Func, opt Options) bool {
	changed := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || len(s.Res) != 1 {
				continue
			}
			p := tg.Prims.At(s.Name)
			o, m, ok := classify(tg, s.Name, p, len(s.Args), opt)
			if !ok {
				continue
			}
			for _, a := range s.Args {
				if tg.ValueType(f.Types[a]) != "int" {
					ok = false
				}
			}
			if ok {
				// The host primitive is kept as PROVENANCE: JavaScript's `+` is
				// ℤ's only inside ±(2⁵³−1), so a promoted operation is ℤ's under a
				// premise, and outside it is still the host's, which is legal
				// with no portability claim. The decision (Decide)
				// needs to know which is which; the canonical text does not
				// print it, and no printer reads it.
				s.Op, s.Mode = o, m
				if o.IsCmp() {
					s.Mode = MNone
				}
				changed = true
			}
		}
	})
	return changed
}

type lowerError struct{ msg string }

type lowerer struct {
	tg  *emit.Target
	opt Options
	// invs are the decided invariants (each a λ over a loop's variables), by
	// the λ of the loop their mark encloses (Hoare's rule in the IR)
	invs   map[string]*core.Term
	nv     int
	frames [][]V
	// names parallels frames: each binder's name hints, so provenance can be
	// printed with the names the source used (named).
	names [][]string
	decl  map[V]string // types a definition declares: a parameter's, a primitive's result, an ascription
	sig   *core.Sig
	top   []string // the function's parameter hints, which the interval analysis keys its signature by
	marks map[*core.Term][]V
	// elemMarks are the element claims met under Options.Elements, each with
	// the values its table became (Func.elemMarks).
	elemMarks map[*core.Term][]V
	// undecided counts the contract marks met (Func.undecided).
	undecided int
	// lenOfV maps a value defined as (len x), x a bound table, to x's frame
	// (absolute depth, index): a guard on the value is a guard on x's length,
	// as one on (len x) written in place is. β binds a length where the
	// program wrote it, outside a loop that compares against it (ADR 0071).
	lenOfV map[V][2]int
}

func (l *lowerer) fail(format string, args ...any) {
	panic(lowerError{fmt.Sprintf(format, args...)})
}

func (l *lowerer) fresh() V { l.nv++; return V(l.nv - 1) }

func (l *lowerer) freshN(n int) []V {
	out := make([]V, n)
	for i := range out {
		out[i] = l.fresh()
	}
	return out
}

func (l *lowerer) emit(r *Region, s Stmt) { r.Stmts = append(r.Stmts, s) }

func (l *lowerer) prim(name string) (emit.Prim, bool) {
	p, ok := l.tg.Prims.Get(name)
	return p, ok
}

// threadedCall emits a call with several results and returns the values of its
// threaded results, the ones the core binds. A WRITE-BORROW'S BUFFER COMES BACK AS
// THE SAME STORAGE (ADR 0070): its component is the argument's own value, and the
// call is the host primitive with the host's own results (Prim.Host), so Go gets
// `n := hex.Encode(dst, src)` and nothing manufactures the pair.
func (l *lowerer) threadedCall(r *Region, name string, p emit.Prim, args []V) []V {
	if p.Host == "" {
		l.call(r, name, p, args)
		return r.Stmts[len(r.Stmts)-1].Res
	}
	hp, ok := l.prim(p.Host)
	if !ok {
		l.fail("%s writes a buffer in place, and its host call %s is not declared", core.ShowName(name), p.Host)
	}
	l.call(r, p.Host, hp, args)
	host := r.Stmts[len(r.Stmts)-1].Res
	arg := map[int]int{}
	for _, ip := range p.InPlace {
		arg[ip.Result] = ip.Arg
	}
	n := len(p.Results)
	if n == 0 && p.Result != "" {
		n = 1 // the buffer alone, written in place (a kept definition's, ADR 0113)
	}
	out := make([]V, n)
	next := 0
	for j := range out {
		if i, in := arg[j]; in {
			out[j] = args[i]
			continue
		}
		out[j] = host[next]
		next++
	}
	return out
}

// call emits a primitive call with its declared number of results.
func (l *lowerer) call(r *Region, name string, p emit.Prim, args []V) V {
	// A call writing a buffer in place is lowered only by its continuation
	// (threadedCall), which binds the buffer to its argument; here its template,
	// the host's own call, would be printed against the threaded results.
	if p.Host != "" {
		l.fail("%s writes a buffer in place and reaches lowering without its continuation", core.ShowName(name))
	}
	// A HOST CALL HAS A TEMPLATE. A primitive with none is a structural kind
	// this lowering does not know, and printing it as a call printed `()`:
	// the cell forms did, before their lowering existed (outcells-2026-10-09).
	// A NAME REALIZED BY A TERM (ADR 0089) has no template: RealizeOps
	// substitutes the term's instance for the call. Nor has a C function (ADR
	// 0094), whose call the printer derives from its prototype.
	// Nor has a process's operation (emit.ProcessKind), which the cut takes away.
	if p.Form == "" && p.CSym == "" && p.Kind != emit.ProcessKind && !termRealized(l.tg, name) {
		l.fail("%s has no template and no lowering: a %s is not a host call", core.ShowName(name), p.Kind)
	}
	n := 1
	if len(p.Results) >= 2 {
		n = len(p.Results)
	}
	res := l.freshN(n)
	for i, v := range res {
		switch {
		case i < p.Lends():
			// b′, the lent buffer's version: the operand's type, which typing
			// equates (lend.go); `buffer any` declares nothing of it
		case n >= 2 && declares(p.Results[i]):
			l.decl[v] = p.Results[i]
		case n == 1 && p.Kind != "stmt" && declares(p.Result):
			l.decl[v] = p.Result
		}
	}
	l.emit(r, Stmt{Op: OCall, Name: name, Args: args, Res: res})
	return res[0]
}

// declares reports whether a declared type says more than the solver would:
// a range, or a host's own name. `int` and `any` say nothing unification does
// not.
func declares(ty string) bool {
	return ty != "" && ty != "any" && ty != "int"
}

// integerOp classifies a primitive once, here, as the language's integer
// operation it is (spec §1.2, §8.1): by the target's own classification
// (emit.ArithOp, emit.CmpOp), and only where the primitive is an integer one —
// `go.f+` is a float call, not `add`.
func (l *lowerer) integerOp(name string, p emit.Prim, n int) (Op, Mode, bool) {
	o, m, ok := classify(l.tg, name, p, n, l.opt)
	if !ok {
		return 0, 0, false
	}
	for _, a := range p.Args {
		if l.tg.ValueType(a) != "int" {
			return 0, 0, false // an overloaded host operator: decided after typing (promote)
		}
	}
	if len(p.Args) != n {
		return 0, 0, false
	}
	return o, m, true
}

// classify is the operation a primitive would be if its operands are
// integers: the target's own classification (emit.ArithOp, emit.CmpOp), where
// nothing in its declaration says otherwise — `go.f+` declares f64 and is a
// float call, and JavaScript's `+` declares `any` and is decided by its
// operands (promote).
func classify(tg *emit.Target, name string, p emit.Prim, n int, opt Options) (Op, Mode, bool) {
	// THE POWER IS THE LANGUAGE'S ON EVERY TARGET (ADR 0185), stated or not:
	// one operation for the decision, expanded after it (pow.go)
	if name == emit.PowerName && n == 2 {
		mode := MNone
		if opt.Decided {
			mode = MExact
		}
		return OPow, mode, true
	}
	// A TARGET THAT STATES ITS REALIZATIONS (ADR 0088, 0089) is read by the
	// statement: a host operation is the language's operation whose stated
	// realizations hold it, on its domain, and nothing is read off a name.
	if tg.States() {
		lang, ok := tg.StatedOp(name)
		if !ok {
			return 0, 0, false
		}
		o, ok := LanguageOp[lang]
		if !ok || (o == ONot) != (n == 1) {
			return 0, 0, false
		}
		mode := MNone
		if opt.Decided && !o.IsCmp() {
			mode = MExact
			if emit.IsCheckedName(name) {
				mode = MTrap
			}
		}
		return o, mode, true
	}
	open := func(ty string) bool { return ty == "" || ty == "any" || tg.ValueType(ty) == "int" }
	for _, a := range p.Args {
		if !open(a) {
			return 0, 0, false
		}
	}
	// THE LANGUAGE'S BOOLEAN OPERATIONS are the language's names only (ADR
	// 0082): a host's own `js.&` is π₃₂ˢ of the and and `java.>>` masks its
	// count, so a program naming one gets the host's meaning, a call.
	if o, ok := bitOps[name]; ok && len(p.Args) == n && (n == 1) == (o == ONot) {
		mode := MNone
		if opt.Decided {
			mode = MExact
		}
		return o, mode, true
	}
	if open(p.Result) {
		ops := map[string]Op{"add": OAdd, "sub": OSub, "mul": OMul, "neg": ONeg, "div": ODiv, "rem": ORem}
		if o, ok := ops[emit.ArithOp(name, n)]; ok {
			if (o == ODiv || o == ORem) && !IntegerDivision(tg, name, p) {
				return 0, 0, false // a host's division in the reals is not ℤ's
			}
			mode := MNone
			if opt.Decided {
				mode = MExact
				if emit.IsCheckedName(name) {
					mode = MTrap
				}
			}
			return o, mode, true
		}
	}
	if n == 2 && (p.Result == "bool" || p.Result == "" || p.Result == "any") {
		ops := map[string]Op{"eq": OEq, "ne": ONe, "lt": OLt, "le": OLe, "gt": OGt, "ge": OGe}
		if o, ok := ops[emit.CmpOp(name)]; ok {
			return o, MNone, true
		}
	}
	return 0, 0, false
}

// termRealized reports a language name whose stated first realization is a
// term (ADR 0089).
func termRealized(tg *emit.Target, name string) bool {
	names, _, ok := tg.RealizedNames(name)
	return ok && tg.IsDefinition(names[0])
}

// LanguageOp is the IR's operation for each of the language's integer names.
var LanguageOp = map[string]Op{"+": OAdd, "-": OSub, "*": OMul, "/": ODiv, "%": ORem,
	"=": OEq, "!=": ONe, "<": OLt, "<=": OLe, ">": OGt, ">=": OGe,
	"&": OAnd, "|": OOr, "⊕": OXor, "~": ONot, "<<": OShl, ">>": OShr, "mod": OMod}

// via is the host operation a statement of o is computed by, where it is not
// o's first stated realization: a host operation a realization's term names
// (ADR 0089). "" elsewhere, and on a target that states nothing.
func via(tg *emit.Target, o Op, name string) string {
	if !tg.States() || !o.IsArith() {
		return ""
	}
	lang := opLanguageName(o)
	names, _, _ := tg.RealizedNames(lang)
	if name == lang || len(names) == 0 || name == names[0] {
		return ""
	}
	return name
}

func opLanguageName(o Op) string {
	for n, x := range LanguageOp {
		if x == o {
			return n
		}
	}
	return ""
}

func yieldArity(r *Region) int {
	switch r.T {
	case TYield:
		return len(r.Args)
	case TBranch:
		if n := yieldArity(r.Then); n >= 0 {
			return n
		}
		return yieldArity(r.Else)
	}
	return -1
}

// PlantInvariantUnassumed assumes nothing of a proven invariant at its loop's head: the evaluator's (eval/claim.go), and the
// old lowering's, which lowers it as its body alone, as
// before: i − s under 0 ≤ s ≤ i is [−100, 100] at the loop's exit, and
// repair's k + i − s unbounded below, every windows program that reads text
// refused (TestAProvenInvariantIsAssumedAtTheLoopsHead).
var PlantInvariantUnassumed bool

// ---------------------------------------------------------------- π-parameters (spec §6)

func flip(rel string) string {
	switch rel {
	case "lt":
		return "gt"
	case "le":
		return "ge"
	case "gt":
		return "lt"
	case "ge":
		return "le"
	}
	return rel
}

func negate(rel string) string {
	switch rel {
	case "lt":
		return "ge"
	case "le":
		return "gt"
	case "gt":
		return "le"
	case "ge":
		return "lt"
	case "eq":
		return "ne"
	case "ne":
		return "eq"
	}
	return rel
}

var cmpRel = map[Op]string{OEq: "eq", ONe: "ne", OLt: "lt", OLe: "le", OGt: "gt", OGe: "ge"}

// IntegerDivision reports whether a primitive the target classifies as `div` or
// `rem` is ℤ's truncating division (integers.md §3). The same spelling means
// different things on different hosts: Go's `/` on integers truncates, and
// JavaScript's `/` is division in the reals, embedded in floats (7/2 is 3.5).
// So it is ℤ's operation only where the declaration fixes integer operands, or
// the target names it integer division (`idiv`, `irem`).
func IntegerDivision(tg *emit.Target, name string, p emit.Prim) bool {
	seg := name
	if i := strings.LastIndex(seg, "."); i >= 0 {
		seg = seg[i+1:]
	}
	if seg == "idiv" || seg == "irem" {
		return true
	}
	if len(p.Args) == 0 {
		return false
	}
	for _, a := range p.Args {
		if tg.ValueType(a) != "int" {
			return false
		}
	}
	return true
}

// settleZeros makes each zero (OZero) concrete once typing has given it the
// type of the slot it fills. A scalar's zero is a literal, so it becomes the
// constant every printer already inlines: 0, false, 0.0, "". An integer is the
// common case, an enum's slot or a unit's (data.md §3.6: 1 is represented by
// {0} ⊂ int), and it is exactly the literal 0 a nullary constructor wrote
// before Theorem R's encoding existed. A zero no flow typed fills a slot no
// constructor of this program writes, and is that integer. A non-scalar zero
// stays OZero, and each printer spells its host's.
func settleZeros(tg *emit.Target, f *Func, declared []string) {
	zero := map[V]bool{}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if r.Stmts[i].Op == OZero {
				zero[r.Stmts[i].Res[0]] = true
			}
		}
	})
	var yields func(r *Region)
	yields = func(r *Region) {
		switch r.T {
		case TYield:
			for j, a := range r.Args {
				if zero[a] && j < len(declared) && (f.Types[a] == "" || f.Types[a] == "any") {
					f.Types[a] = declared[j]
				}
			}
		case TBranch:
			yields(r.Then)
			yields(r.Else)
		}
	}
	yields(f.Body)
	// And the function's own result: typing read it off the first yield, whose
	// component may be a zero it had not typed. The signature's is the type.
	for j := range f.Results {
		if (f.Results[j] == "" || f.Results[j] == "any") && j < len(declared) && declared[j] != "" {
			f.Results[j] = declared[j]
		}
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OZero {
				continue
			}
			v := s.Res[0]
			switch ty := f.Types[v]; {
			case ty == "" || ty == "any" || ty == "int" || strings.HasPrefix(ty, "int "):
				if ty == "" || ty == "any" {
					f.Types[v] = "int"
				}
				s.Op, s.Lit = OConst, &core.Term{Kind: core.KInt}
			case ty == core.U64Type && !PlantUZeroOpen:
				// 0 ∈ U: the unsigned word's zero is the integer 0, a fact [0, 0] that a join with the slot's selected value
				// leaves that value's (ReadUvarint's 'ok payload, typed u64 by the evaluator, was ⊤ and refused in S)
				s.Op, s.Lit = OConst, &core.Term{Kind: core.KInt}
			case ty == "bool":
				s.Op, s.Lit = OConst, core.Bool(false)
			case ty == "f64" || tg.IsHostDouble(ty):
				s.Op, s.Lit = OConst, core.Decimal(core.NewDec(new(big.Int), 0))
			case ty == "string":
				s.Op, s.Lit = OConst, core.Str("")
			}
		}
	})
}

// PlantUZeroOpen leaves the unsigned word's zero an OZero, its fact ⊤ (TestTheZeroOfTheUnsignedWordIsZero).
var PlantUZeroOpen bool

// bitOps are the language's Boolean operations, shifts and Euclidean remainder
// by their core names (ADR 0082; core.LanguageSignature).
var bitOps = map[string]Op{"&": OAnd, "|": OOr, "⊕": OXor, "~": ONot, "<<": OShl, ">>": OShr, "mod": OMod}

// handleEqs makes each `==` whose operands are typed one handle kind that
// kind's equality, the host operation `icmp eq ptr` (ADR 0146 item 2): the
// language's `=` is ℤ's, and a kind's is the host's. It runs once typing has
// given every value its type, which the lowering does not know for a payload
// taken from an Option. It reports whether anything changed.
func handleEqs(tg *emit.Target, f *Func) bool {
	changed := false
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OEq || len(s.Args) != 2 || PlantHandleEqAsInteger {
				continue
			}
			ty := f.Types[s.Args[0]]
			if ty == "" || ty != f.Types[s.Args[1]] || !tg.HandleKind(ty) {
				continue
			}
			if _, ok := tg.Prims.Get(emit.HandleEq(ty)); !ok {
				continue
			}
			s.Op, s.Name, s.Mode, s.Via = OCall, emit.HandleEq(ty), MNone, ""
			changed = true
		}
	})
	if !changed {
		return false
	}
	// A π names an operand of an IR comparison on one arm (spec §6), and a
	// comparison that became the kind's call is none, as big.go's stripPis
	// says of `big<`: each π on a handle is renamed to its source, the same
	// handle
	ren := map[V]V{}
	f.Walk(func(r *Region) {
		out := r.Pis[:0]
		for _, pi := range r.Pis {
			if tg.HandleKind(f.Types[pi.Of]) || tg.HandleKind(f.Types[pi.Other]) {
				ren[pi.V] = pi.Of
				continue
			}
			out = append(out, pi)
		}
		r.Pis = out
	})
	f.rename(ren)
	return true
}

// PlantDiagonalUnsaid leaves an equality of texts as the bytes it compares where the target writes it out, as before (TestAGuardOnATextIsKnown).
var PlantDiagonalUnsaid bool

// diagonals makes each `==` at a sort other than ℤ's that sort's diagonal
// (ADR 0186): the host's equality, a call, where its representation is
// injective on the sort; the derived term otherwise, its instance checked once
// against its header and inlined, as a map's realization is (maps.go). A π on
// an operand of such a comparison is renamed to its source: the comparison is
// a call, and a π states only an IR comparison's literal (Theorem E).
func diagonals(tg *emit.Target, f *Func) (bool, error) {
	if PlantDiagonalAsInteger {
		return false, nil
	}
	changed := false
	ren := map[V]V{}
	gone := map[V]bool{}
	var err error
	var region func(r *Region)
	region = func(r *Region) {
		out := make([]Stmt, 0, len(r.Stmts))
		for _, s := range r.Stmts {
			for _, sub := range s.Sub {
				region(sub)
			}
			key := ""
			if s.Op == OEq && len(s.Args) == 2 && len(s.Res) == 1 {
				key = emit.DiagonalKey(f.Types[s.Args[0]])
				if k := emit.DiagonalKey(f.Types[s.Args[1]]); k != key {
					key = ""
				}
			}
			// A HOST'S SET OF ITS OWN (emit.HostDiagonal): its diagonal the target's `eq_S` where stated, and refused where not,
			// since the host's `==` on it may be no diagonal (a pointer's identity). It had stayed the integer `eq`, and the
			// verifier refused it in its own words (W5, golibmathbig-2026-12-10). PlantHostDiagonalUnread leaves it so.
			if key == "" && s.Op == OEq && len(s.Args) == 2 && len(s.Res) == 1 && !PlantHostDiagonalUnread {
				ty := f.Types[s.Args[0]]
				name := tg.DiagonalOver(ty, f.Types[s.Args[1]])
				if _, _, host := tg.HostDiagonal(ty); name != "" || host && f.Types[s.Args[1]] == ty {
					if name == "" {
						if err == nil {
							err = fmt.Errorf("%s: `==` at the host's set %s, whose diagonal target %s states none: the host's `==` on it "+
								"may be no equality of values (a pointer's is its identity), so the language does not read one "+
								"into it (ADR 0186); call the host's own where its relation is meant", f.at(&s), core.ShowSet(ty), tg.Name)
						}
						out = append(out, s)
						continue
					}
					changed = true
					gone[s.Args[0]], gone[s.Args[1]] = true, true
					s.Op, s.Name, s.Mode, s.Via = OCall, name, MNone, ""
					out = append(out, s)
					continue
				}
			}
			if key == "" {
				out = append(out, s)
				continue
			}
			changed = true
			gone[s.Args[0]], gone[s.Args[1]] = true, true
			name, def := tg.Diagonal(key)
			if !def {
				s.Op, s.Name, s.Mode, s.Via = OCall, name, MNone, ""
				out = append(out, s)
				continue
			}
			c, e := Instance(tg, name)
			if e != nil {
				if err == nil {
					err = fmt.Errorf("%s: Δ at %s on target %s: %w", f.at(&s), key, tg.Name, e)
				}
				out = append(out, s)
				continue
			}
			out = inlineInto(f, out, c, s.Args, s.Res, ren)
			// WHAT THE TERM COMPUTES IS THE EQUALITY IT STANDS FOR (ADR 0186: e is injective, so s = t iff e(s) = e(t)). A guard `if s != "."` had become two tables' lengths and bytes, and the claim `s != "."` under it, a text's, did not follow
			// from it: refused on windows, where Go's own `==` stays a call and is read as the equation. PlantDiagonalUnsaid.
			if key == "string" && !PlantDiagonalUnsaid {
				v, same := &Expr{K: EArg}, Cmp("eq", &Expr{K: EArg, I: 1}, &Expr{K: EArg, I: 2})
				is := &Prop{K: PBool, L: v}
				out = append(out, Stmt{Op: ORequire, Args: []V{s.Res[0], s.Args[0], s.Args[1]}, Line: s.Line, Claim: &Claim{Of: "an equality", Assumed: true,
					P: Any(All(is, same), All(Neg(is), Neg(same)))}})
			}
		}
		r.Stmts = out
		if r.T == TBranch {
			region(r.Then)
			region(r.Else)
		}
	}
	region(f.Body)
	if err != nil || !changed {
		return changed, err
	}
	// BY THE VALUE, whatever an arm calls it: after `s == x || t == x` an arm says of x that it is not s, and of what it then calls x that it is not t. By the operand's name the second stayed, a fact of
	// no comparison, and the program was refused (W6, two-equalities-of-texts). PlantDiagonalFactByName.
	of := map[V]V{}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			of[pi.V] = pi.Of
		}
	})
	value := func(v V) V {
		for u, ok := of[v]; ok && !PlantDiagonalFactByName; u, ok = of[v] {
			v = u
		}
		return v
	}
	for _, v := range slices.Collect(maps.Keys(gone)) {
		gone[value(v)] = true
	}
	f.Walk(func(r *Region) {
		out := r.Pis[:0]
		for _, pi := range r.Pis {
			if (!pi.Len || PlantDiagonalFactByName) && (gone[value(pi.Of)] || gone[value(pi.Other)]) { // a length's is of an integer comparison
				ren[pi.V] = pi.Of
				continue
			}
			out = append(out, pi)
		}
		r.Pis = out
	})
	f.rename(ren)
	return true, nil
}

// PlantDiagonalFactByName drops what an arm says of a compared value by the name the comparison had for it, as before (TestTwoTextsAreComparedWithOne).
var PlantDiagonalFactByName bool

// PlantHostDiagonalUnread leaves `==` at a host's set of its own the integer equality, as before: IR_P then does not verify, a
// `go.bytestring` flowing into (eq …) (TestAHostSetsDiagonalIsTheTargets).
var PlantHostDiagonalUnread bool

// PlantHandleEqAsInteger leaves `==` between two handles the integer
// equality, as the lowering made it: IR_P then does not verify, a handle
// flowing into (eq …) (TestAHandleIsAHostTypeAndItsFailureANiche).
var PlantHandleEqAsInteger bool
