package emit

import (
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"

	"oroboros/core"
)

// A DEFINITION'S CONTRACT IS CHECKED AT ITS CALLS (ADR 0028, refinements.md §6b).
//
// Reduction inlines every non-exported call, so a declared parameter range or a
// `where` has no call site left once anything is analysed. The reducer marks
// them instead (core.Env.Requires, core.Env.Wheres):
//
//	(#req  "def" "param" "type" a)    a range, on the argument; its value is a
//	(#reqw "def" cond body)           a `where`, on the call's result; its value is body
//
// DischargeRequires decides every mark immediately after reduction and returns
// the residual with the marks erased — the term reduction gives without them —
// so nothing downstream ever sees one. The order is literal (decided by the
// reducer as it reduces), then the interval analysis, then the refinement layer
// with every fact in scope; an obligation none of them proves is refused.

// RequireSet carries what deciding a program's marks needs beyond the marks.
type RequireSet struct {
	// enforced is E_P, the one set the program enforces above the word (ADR
	// 0029): what a declared result there is known to be in. ok is false when
	// nothing is enforced — no bound, or an unbounded type.
	enforced   rangeSet
	enforcedOK bool
}

type requireFail struct {
	def, param, ty, arg, got, known string
	literal                         bool
	// why is a conjunct a string homomorphism decides false on its literal
	// (ADR 0091, 0163), said instead of "does not follow"; may, that the
	// literal is only one of the values the argument may take
	why string
	may bool
	// raw is the definition whose contract the mark is, as the program names
	// it, and cond the obligation as a term: what a kept definition's lifting
	// reads (ADR 0113, Theorem 4), and what names the definition P4 inlines.
	raw  string
	cond *core.Term
}

// RequireError is a residual's obligation that does not follow: its message,
// and every distinct failure as its definition and its condition.
type RequireError struct {
	msg   string
	Fails []RequireFailure
}

// RequireFailure is one obligation that does not follow: Def the definition
// whose contract it is (a callee's name, or a label for an obligation of no
// definition), Cond its condition, nil where it is no term (above the word).
type RequireFailure struct {
	Def  string
	Cond *core.Term
}

func (e *RequireError) Error() string { return e.msg }

// InstallRequires is the program's RequireSet: E_P, the one set it enforces
// above the word. The contract tables themselves are the environment's, put
// there by Target.Env for every caller (installContracts): a driver that
// forgot this call used to compile a program with no obligations at all.
func InstallRequires(env *core.Env, prog *core.Program) *RequireSet {
	sigs := make([]*core.Sig, 0, len(prog.Sigs))
	for _, sig := range prog.Sigs {
		sigs = append(sigs, sig)
	}
	return RequiresOf(env.Word, sigs...)
}

// RequiresOf is the RequireSet of a program given by its signatures.
func RequiresOf(w core.Word, sigs ...*core.Sig) *RequireSet {
	set := &RequireSet{}
	if bits, signed, ok := BigHull(w, sigs...); ok {
		set.enforced, set.enforcedOK = rangeSet{bits: bits, signed: signed}, true
	}
	return set
}

// installContracts puts a program's contracts in its environment: every signed
// definition's parameter ranges and `where`, exported ones included (from
// outside an export's contract is assumed, and a call from inside the program
// is a call). The host functions' ranges are there already (hostRequires).
//
// THE OBLIGATIONS OF (P, T) ARE A FUNCTION OF P AND T (hazard-2026-10-02). An
// obligation is the domain condition of an application, f : A → B applied to a
// needs ⟦a⟧ ∈ A, so which ones a program has cannot depend on who compiles it.
// This is called by Target.Env, the only way an environment for a target is
// made, so reduction marks every one, and each stays in the residual until
// something decides it: there is no side table a caller could fail to read.
func installContracts(env *core.Env, prog *core.Program, tg *Target) {
	w := tg.Word
	if env.Requires == nil {
		env.Requires = map[string][]string{}
	}
	env.Wheres = map[string]core.WhereContract{}
	env.Sorts = map[string][]string{}
	env.Arrows = map[string]map[int]string{}
	env.Lent = map[string]map[int]bool{}
	for _, m := range []string{core.RequireName, core.RequireWhereName, core.RequireFalseName, core.ClaimName, core.SortClaimName, ValuesName} {
		env.Prim[m], env.Pure[m] = true, true
	}
	env.SumDecls = prog.Sums
	env.InRange = func(ty string, v int64) bool { return literalIn(w, ty, big.NewInt(v)) }
	for name, sig := range prog.Sigs {
		if sig == nil {
			continue
		}
		if _, isDef := prog.Defs[name]; !isDef {
			continue
		}
		// A HEADER'S SET IS WHAT THE TARGET DEFINES IT AS: `go.Word` is a range, so a
		// parameter in it is an obligation at each call and a result in it a claim, as
		// the range written out is. Read by name, neither was one.
		set := func(ty string) string {
			if u := tg.UnfoldType(moduleOf(name), ty); strings.HasPrefix(u, "int ") && !PlantManifestSetOpaque {
				return u
			}
			return ty
		}
		sig.ClaimRange(set(sig.Result))
		tys := make([]string, len(sig.Params))
		ranged := false
		for i, p := range sig.Params {
			p.Type = set(p.Type)
			// A RANGE, OR A DECIMAL GRID (ADR 0086): x ∈ D(k, lo..hi) is an
			// obligation at every call, decided on the IR by the argument's scale
			// and its numerator's interval (ir/require.go), and by nothing else.
			if _, _, ok := core.IntRangeBig(p.Type); ok {
				tys[i], ranged = p.Type, true
			} else if _, _, _, ok := core.GridRange(p.Type); ok {
				tys[i], ranged = p.Type, true
			} else if _, _, ok := core.F64Range(p.Type); ok {
				// and F64 ∩ [lo, hi], decided on the doubles' intervals
				tys[i], ranged = p.Type, true
			} else if core.IsRecord(p.Type) {
				// A RECORD SET: r ∈ Π S_l iff each r.l ∈ S_l, so the mark is split
				// into one per component where the argument is seen (core/record.go)
				tys[i], ranged = p.Type, true
			} else if (core.IsProd(p.Type) || sumSet(prog, p.Type)) && env.OwesRange(p.Type) {
				// A TUPLE'S OR A VARIANT'S SET OF SETS: the claim acts on the
				// components, where the argument is taken apart (core/setclaim.go)
				tys[i], ranged = p.Type, true
			}
		}
		if ranged {
			env.Requires[name] = tys
		}
		// A SET THAT IS NO RANGE IS A CLAIM AT THE CALL TOO (ADR 0154): f : S → R
		// applied to a owes ⟦a⟧ ∈ S whoever reads the parameter, so it is marked
		// where the call is, and the type checker decides it there.
		sorts := make([]string, len(sig.Params))
		sorted := false
		for i, p := range sig.Params {
			// the set as the target defines it: windows' `error` is 0..2^32-1,
			// a range, whose claim is the argument's mark and not this one
			ty := tg.UnfoldType(moduleOf(name), p.Type)
			if tys[i] == "" && sortClaim(ty) && !sumSet(prog, ty) {
				sorts[i], sorted = ty, true
			}
			// a lent buffer's elements are in its set when it is lent, a premise of the
			// body as a table's are: its sort the mode's, its formula owed (ElementsClaim)
			if core.IsBuffer(ty) && len(ElementsClaims(ty, core.Name("b"))) > 0 {
				sorts[i], sorted = ty, true
			}
		}
		if sorted {
			env.Sorts[name] = sorts
		}
		if pa := core.PureArrows(sig); len(pa) > 0 {
			env.Arrows[name] = pa
		}
		for i, p := range sig.Params {
			if core.IsBuffer(p.Type) {
				if env.Lent[name] == nil {
					env.Lent[name] = map[int]bool{}
				}
				env.Lent[name][i] = true
			}
		}
		// THE CALL'S OWN OBLIGATION: the `where` as written, and each range the
		// argument mark cannot carry — one with an infinite endpoint, whose finite
		// side is still a conjunct (`(int 0 +inf)` is `0 <= n`).
		cond := sig.Written
		ps := make([]string, len(sig.Params))
		for i, p := range sig.Params {
			ps[i] = p.Name
			if tys[i] != "" || p.Name == "" {
				continue
			}
			lo, hi, haveLo, haveHi := core.RangeBounds(set(p.Type))
			if haveLo {
				cond = conjTerm(cond, core.App(core.Name("<="), core.Int(lo), core.Name(p.Name)))
			}
			if haveHi {
				cond = conjTerm(cond, core.App(core.Name("<="), core.Name(p.Name), core.Int(hi)))
			}
		}
		if cond != nil {
			env.Wheres[name] = core.WhereContract{Params: ps, Cond: cond}
		}
	}
}

// PlantManifestSetOpaque reads a target's manifest set in a header by its name, which
// claims nothing: `fn f(n ∈ Int) (go.Word) { n }` is then accepted
// (TestATablesSetIsClaimedOfAResult).
var PlantManifestSetOpaque bool

// sortClaim says whether a parameter's set is a claim the type checker decides
// at the call (core.SortClaimName): a set that is no range, grid or record (each
// its own mark), and no buffer, cell or product, whose parameter is a mode or a
// flattening rather than a value's set.
func sortClaim(ty string) bool {
	if ty == "" || ty == "any" || ty == core.UnitType || core.IsBuffer(ty) || core.IsCell(ty) || core.IsProd(ty) || core.IsRecord(ty) {
		return false
	}
	if _, _, ok := core.IntRangeBig(ty); ok {
		return false
	}
	if _, _, _, ok := core.GridRange(ty); ok {
		return false
	}
	if _, _, ok := core.F64Range(ty); ok {
		return false
	}
	return true
}

// sumSet says whether ty is a variant's set (a declared sum, or `option`): its
// values are λs in the core, which the reducer takes apart, and its claim is the
// eliminator's, a case's exhaustiveness (ADR 0042), not a mark's.
func sumSet(prog *core.Program, ty string) bool {
	head := ty
	if i := strings.IndexAny(head, " ("); i >= 0 {
		head = head[:i]
	}
	if head == "option" || head == "Option" {
		return true
	}
	if _, ok := prog.Sums[head]; ok {
		return true
	}
	return false
}

// literalFails are the marks reduction decided against: a range mark whose
// argument is a literal outside the range, and a where-mark whose clause
// reduced to false. Both stay in the residual so that no caller can miss them.
func literalFails(w core.Word, t *core.Term) []requireFail {
	var out []requireFail
	var walk func(*core.Term)
	walk = func(x *core.Term) {
		if x == nil {
			return
		}
		switch {
		case core.IsRequire(x):
			if a := x.Kids[4]; a.Kind == core.KInt && !literalIn(w, x.Kids[3].Str, big.NewInt(a.Int)) {
				out = append(out, requireFail{def: x.Kids[1].Str, param: x.Kids[2].Str, ty: x.Kids[3].Str,
					arg: core.ShowTerm(a), literal: true, raw: x.Kids[1].Str})
			}
		case core.IsRequireWhere(x):
			if clause, isFalse := core.IsRequireFalse(x.Kids[2]); isFalse {
				out = append(out, requireFail{def: x.Kids[1].Str, param: "where", arg: core.ShowTerm(clause), literal: true,
					raw: x.Kids[1].Str, cond: clause})
			}
		}
		for _, k := range x.Kids {
			walk(k)
		}
	}
	walk(t)
	return out
}

// conjTerm is a conjunction in the reader's erased spelling, `(if a b false)`,
// which every consumer of a `where` already reads (booleans.md).
func conjTerm(a, b *core.Term) *core.Term {
	if a == nil {
		return b
	}
	return core.App(core.Name("if"), a, b, core.Bool(false))
}

// DischargeRequires decides every contract mark in one unit's residual and
// returns the residual without them, or the first obligation nothing proves.
//
// ranges is the interval route: it returns the residual with every range mark
// it proves replaced by its argument (ir.DischargeRanges, the IR's facts since
// irstep4f). nil decides no range there, which is sound: the refinement route
// still sees every mark. The route's own error, a residual it could not lower,
// decides nothing either, and is the cause of any refusal that follows: it is
// joined to that refusal, and dropped when nothing is refused.
func DischargeRequires(set *RequireSet, tgt *Target, what string, sig *core.Sig, t *core.Term,
	ranges func(*core.Term) (*core.Term, error)) (*core.Term, error) {
	if set == nil {
		set = &RequireSet{}
	}
	t = Unscope(tgt, sig, TypingWheresAsMarks(t))
	fails := literalFails(tgt.Word, t)
	var routeErr error
	t, _ = set.decideAscribed(tgt.Word, t)
	// THE DECIDERS READ WHAT THE TYPING MARKS DENOTE, their bodies: a typing
	// claim is the checker's (ADR 0137, 0154), and the residual handed on keeps
	// it for the checker.
	dec := t
	if HasTypingMarks(t) {
		dec = EraseTypingMarks(t)
	}
	if hasRequireMarks(dec) {
		// The interval route decides the ranges it can and leaves every mark it
		// cannot, and every `where`. It runs only when there is a range to
		// decide: it has nothing to say about a `where`.
		rest := dec
		if hasRangeMarks(dec) && ranges != nil {
			rest, routeErr = ranges(dec)
		}
		// A CLOSED CONDITION NEEDS NO CONTEXT. `(go.< 20 1048576)` — a length
		// that folded, against a literal — is decided with no facts at all, and
		// when every mark left is one of those, the refinement walk, which reads
		// the facts at every point of the program, is not run.
		if hasRequireMarks(rest) && !closedWheresHold(tgt, rest) {
			r := &refiner{tgt: tgt, pure: pureAtomsFor(tgt, sig, rest), syms: ArrowSymbols(sig), rankable: ArrowRankable(sig), probe: true, requires: &[]requireFail{},
				memo: &refineMemo{houdini: map[string][]*core.Term{}, summary: map[string]summaryMemo{}}}
			f := newFacts()
			f.pure = r.pure
			if rest.Kind == core.KFn && sig != nil && sig.Where != nil {
				assume(f, sig.Where)
			}
			// A PARAMETER'S SET IS A PREMISE, a table's as Refine assumes it: a definition with an `ensure` that hands a table it
			// is given to another owes the table's set there, and its own header says it
			if rest.Kind == core.KFn && sig != nil && !PlantParamSetNoPremise {
				for i, name := range rest.Params {
					if i < len(sig.Params) {
						if phi := tableSetFormula(tgt, sig.Params[i].Type, name); phi != nil {
							assume(f, phi)
						}
					}
				}
			}
			seedFacts(f, rest, langFacts)
			seedInsertSizes(tgt, f, rest)
			seedResultSets(tgt, f, rest)
			_ = r.walk(rest, f) // a dry walk: only the marks decide, in r.requires
			fails = append(fails, *r.requires...)
		}
	}
	// ONE CALL, ONE OBLIGATION: a range mark rides every copy of its argument,
	// so the same failure can be met at each use of the parameter.
	seen := map[string]bool{}
	var distinct []requireFail
	for _, f := range fails {
		k := f.def + "|" + f.param + "|" + f.ty + "|" + f.arg
		if !seen[k] {
			seen[k] = true
			distinct = append(distinct, f)
		}
	}
	if len(distinct) > 0 {
		// WHERE THE RESIDUAL DOES NOT LOWER, a false claim on an argument's sort is the cause and is said: the
		// intervals decide nothing then, and what the logic could not decide alone is no fault of the program's
		if routeErr != nil {
			var at *ClaimAtError
			if err := Check(tgt, what, CStringBuffers(tgt, nil, TypingMarksAsLets(AscribeParams(sig, KeepSortAscriptions(tgt.Word, false, t))))); errors.As(err, &at) {
				return nil, fmt.Errorf("%s: %w", what, at)
			}
		}
		e := &RequireError{msg: fmt.Sprintf("%s: %s", what, distinct[0].message(len(distinct)))}
		if routeErr != nil {
			e.msg += fmt.Sprintf("\n  The IR's intervals decided none of the ranges here, so the refinement layer was asked alone:\n"+
				"  %v\n  That is the error to fix first: the IR may prove what the refinement layer cannot.", routeErr)
		}
		for _, f := range distinct {
			e.Fails = append(e.Fails, RequireFailure{Def: f.raw, Cond: f.cond})
		}
		return nil, e
	}
	return core.StripDecided(t), nil
}

// showDef is the subject of a failed obligation as J writes it: a definition's
// name by σ_J, or a label already written (a residual range's, requireRange).
func showDef(s string) string {
	s, _, _ = strings.Cut(s, "#seg") // a call over a segment is a call of what it restricts
	if strings.ContainsAny(s, " ,") {
		return s
	}
	return core.ShowName(s)
}

func (f requireFail) message(n int) string {
	var b strings.Builder
	// A diagnostic names what the program wrote: a fallible declaration's raw
	// call by the name it was declared under (retract.go).
	if d, ok := DeclaredName(f.def); ok {
		f.def = d
	}
	f.def = showDef(f.def)
	if a, lo, hi, ok := ElementsOf(f.cond); ok {
		if x, ok := strings.CutPrefix(f.def, core.BinderClaim); ok {
			what, set := core.ShowTerm(a), "Array("+rangeText(lo)+".."+rangeText(hi)+")"
			if m, isMap := ValuesOf(a); isMap {
				what, set = core.ShowTerm(m), "a map of values in "+rangeText(lo)+".."+rangeText(hi)
			}
			fmt.Fprintf(&b, "the claim %s ∈ %s is not proven: an element of %s is not proven in %s..%s\n"+
				"  A binder's claim, `b ∈ S = e`, is an obligation: proven of e, or the program is refused\n"+
				"  (ADR 0049). Prove it — narrow what e comes from — or drop the claim.",
				core.ShowName(x), set, what, rangeText(lo), rangeText(hi))
			return b.String()
		}
		if m, isMap := ValuesOf(a); isMap {
			fmt.Fprintf(&b, "%s takes a map whose values are in %s..%s, and a value of %s is not proven in it at a call\n"+
				"  A map's set is a claim on every value, owed of the argument at the call, whatever the body reads.",
				f.def, rangeText(lo), rangeText(hi), core.ShowTerm(m))
			return b.String()
		}
		set := "Array(" + rangeText(lo) + ".." + rangeText(hi) + ")"
		fmt.Fprintf(&b, "%s takes a table in %s, and an element of %s is not proven in %s..%s at a call\n"+
			"  A table's set is a claim on every element: t ∈ Array(S) is ∀ k ∈ 0..len(t) - 1 : t[k] ∈ S,\n"+
			"  owed of the argument at the call, whatever the body reads (the book's finding 135).",
			f.def, set, core.ShowTerm(a), rangeText(lo), rangeText(hi))
		return b.String()
	}
	switch {
	case f.def == showDef(core.ClaimDef) && f.literal:
		fmt.Fprintf(&b, "the claim %s ∈ %s is false: its value is %s", core.ShowName(f.param), core.ShowSet(f.ty), f.arg)
		return b.String()
	case f.def == showDef(core.ClaimDef):
		fmt.Fprintf(&b, "the claim %s ∈ %s is not proven of %s", core.ShowName(f.param), core.ShowSet(f.ty), f.arg)
		if f.got != "" {
			fmt.Fprintf(&b, "\n  its interval: %s", f.got)
		}
		if f.known != "" {
			fmt.Fprintf(&b, "\n  known: %s", f.known)
		}
		b.WriteString("\n  A binder's claim, `b ∈ S = e`, is an obligation: proven of e, or the program is refused\n" +
			"  (ADR 0049). Prove it — narrow what e comes from — or drop the claim.")
		return b.String()
	case f.raw == core.LoopInvariantDef:
		fmt.Fprintf(&b, "a loop's invariant does not hold %s\n  known: %s\n"+
			"  `invariant I` is Hoare's rule (j.md §2.8): I holds on entry and is kept by every `again`,\n"+
			"  assuming I; then it holds at every iteration. Prove it, strengthen it until it is kept, or\n"+
			"  drop it.", f.arg, f.known)
		return b.String()
	case f.param == "where" && f.literal && strings.HasPrefix(f.def, "the claim "):
		fmt.Fprintf(&b, "%s is false: %s\n"+
			"  A binder's claim, `b ∈ S = e`, is an obligation: proven of e, or the program is refused\n"+
			"  (ADR 0049), whoever reads b.", f.def, f.arg)
		return b.String()
	case f.param == "where" && f.literal && f.def == core.AssertDef:
		fmt.Fprintf(&b, "an `assert` is false: %s", f.arg)
		return b.String()
	case f.param == "where" && f.literal && f.def == core.CaseCoverDef:
		fmt.Fprintf(&b, "a case has no arm for its value: its last arm's pattern is false of it: %s\n"+
			"  Add the arm, or an `else`.", core.ShowCaseCover(f.arg))
		return b.String()
	case f.param == "where" && f.literal:
		fmt.Fprintf(&b, "%s's `where` is false at a call: %s", f.def, f.arg)
		if why := falseOfLiterals(f.cond); why != "" {
			b.WriteString(": " + why)
			return b.String()
		}
	case f.param == "where" && strings.HasPrefix(f.def, "the claim "):
		fmt.Fprintf(&b, "%s is not proven: %s does not follow\n  known: %s\n"+
			"  A binder's claim, `b ∈ S = e`, is an obligation: proven of e, or the program is refused\n"+
			"  (ADR 0049). Prove it — narrow what e comes from — or drop the claim.", f.def, f.arg, f.known)
		return b.String()
	case f.param == "where" && f.def == core.CaseCoverDef:
		fmt.Fprintf(&b, "a case is not proven exhaustive: what its other arms leave is not inside its last arm: %s "+
			"does not follow\n  known: %s\n"+
			"  The last arm has no test, so the arms must cover the value (ADR 0162). Add the missing arm, an "+
			"`else`, or narrow the value's set.", core.ShowCaseCover(f.arg), core.ShowCaseCover(f.known))
		return b.String()
	case f.param == "where" && f.def == core.AssertDef:
		fmt.Fprintf(&b, "an `assert` does not follow at its point: %s\n  known: %s\n"+
			"  An assertion is a claim the program makes there (ADR 0062, 0145), decided from the facts in "+
			"scope, every quantifier by its polarity: proven, or the program is refused.", f.arg, f.known)
		return b.String()
	case f.param == "where" && f.def == ClaimFormulaDef:
		fmt.Fprintf(&b, "the body does not establish its `ensure`: %s does not follow from the parameters' sets "+
			"and its `where`\n  known: %s\n"+
			"  A declared result is a claim decided at its definition (ADR 0072), a formula by the logic's own "+
			"procedures (ADR 0145): every quantifier taken by its polarity, the rest by the Omega test. Fix the "+
			"body, or the claim, or narrow a parameter's set.", f.arg, f.known)
		return b.String()
	case f.param == "where" && f.why != "" && f.may:
		fmt.Fprintf(&b, "%s requires %s at a call, which does not follow: %s", f.def, f.arg, f.why)
		return b.String()
	case f.param == "where" && f.why != "":
		fmt.Fprintf(&b, "%s requires %s at a call, which is false there: %s", f.def, f.arg, f.why)
		return b.String()
	case f.param == "where":
		fmt.Fprintf(&b, "%s requires %s at a call, which does not follow\n  known: %s", f.def, f.arg, f.known)
	case f.literal && strings.Contains(f.ty, "|"):
		fmt.Fprintf(&b, "%s requires %s ∈ %s, and a call passes %s", f.def, core.ShowName(f.param), core.ShowSet(f.ty), f.arg)
	case f.literal:
		fmt.Fprintf(&b, "%s's parameter %s is declared in %s, and a call passes %s", f.def, core.ShowName(f.param), core.ShowSet(f.ty), f.arg)
	default:
		fmt.Fprintf(&b, "%s's parameter %s is declared in %s, and at a call the argument %s is not proven in it",
			f.def, core.ShowName(f.param), core.ShowSet(f.ty), f.arg)
		if f.got != "" {
			fmt.Fprintf(&b, "\n  its interval: %s", f.got)
		}
		if f.known != "" {
			fmt.Fprintf(&b, "\n  known: %s", f.known)
		}
	}
	b.WriteString("\n  A definition's declared parameter range and `where` are obligations at every call it is\n" +
		"  inlined into (ADR 0028). Prove the argument in range — narrow it, or declare the range of\n" +
		"  what it comes from — or widen the declaration if the definition is right outside it.")
	if n > 1 {
		fmt.Fprintf(&b, "\n  (%d obligations at calls fail; this is the first.)", n)
	}
	return b.String()
}

// hasRangeMarks reports a range mark, the kind the interval analysis decides.
func hasRangeMarks(t *core.Term) bool {
	if t == nil {
		return false
	}
	if core.IsRequire(t) {
		return true
	}
	// an element claim is a range of each element, the IR's to decide first
	// (elemclaim.go); a proven one is a fact
	if core.IsRequireWhere(t) && !core.IsProvenFact(t) {
		if _, _, _, ok := ElementsOf(t.Kids[2]); ok {
			return true
		}
		if _, _, _, ok := ElementsRead(t.Kids[2]); ok {
			return true
		}
		if _, _, _, ok := core.HoistedRange(t); ok {
			return true
		}
	}
	if t.Kind == core.KFn {
		return hasRangeMarks(t.Kids[0])
	}
	for _, k := range t.Kids {
		if hasRangeMarks(k) {
			return true
		}
	}
	return false
}

// closedWheresHold reports that every mark left is a `where` whose condition
// has no free names and is proven with no facts, so no context could matter.
func closedWheresHold(tgt *Target, t *core.Term) bool {
	ok := true
	var walk func(*core.Term)
	walk = func(x *core.Term) {
		if !ok || x == nil {
			return
		}
		switch {
		case core.IsRequire(x):
			ok = false
			return
		case core.IsRequireWhere(x):
			cond := x.Kids[2]
			r := &refiner{tgt: tgt, pure: pureAtomsFor(tgt, nil, cond), probe: true,
				memo: &refineMemo{houdini: map[string][]*core.Term{}, summary: map[string]summaryMemo{}}}
			f := newFacts()
			f.pure = r.pure
			if !closedCond(tgt, cond) || !r.proveCond(cond, f) {
				ok = false
				return
			}
			walk(x.Kids[3])
			return
		case x.Kind == core.KFn:
			walk(x.Kids[0])
			return
		}
		for _, k := range x.Kids {
			walk(k)
		}
	}
	walk(t)
	return ok
}

// closedCond reports a condition that mentions no variable: no bound index, and
// every name a primitive of the target or one of the language's own operators.
func closedCond(tgt *Target, t *core.Term) bool {
	switch t.Kind {
	case core.KBound, core.KFn:
		return false
	case core.KName:
		if _, ok := tgt.Prims[t.Name]; ok {
			return true
		}
		switch t.Name {
		case "if", "and", "or", "not", "=", "<", "<=", ">", ">=", "+", "-", "*", "/", "%", "len":
			return true
		}
		return false
	case core.KApp:
		for _, k := range t.Kids {
			if !closedCond(tgt, k) {
				return false
			}
		}
	}
	return true
}

// HasRequireMarks reports a contract mark that nothing has decided yet.
func HasRequireMarks(t *core.Term) bool { return hasRequireMarks(t) }

func hasRequireMarks(t *core.Term) bool {
	if t == nil {
		return false
	}
	if core.IsProvenFact(t) {
		return hasRequireMarks(t.Kids[3]) // decided: a fact, no obligation
	}
	if core.IsRequire(t) || core.IsRequireWhere(t) {
		return true
	}
	if t.Kind == core.KFn {
		return hasRequireMarks(t.Kids[0])
	}
	for _, k := range t.Kids {
		if hasRequireMarks(k) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- the set a range denotes

// rangeSet is the set a declared range denotes on a target: exact within the
// word, and ABOVE the word its least member of H, the sets a sign and a bit
// length decide (ADR 0029): [0, 2^bits) for a range with no negative value,
// (−2^bits, 2^bits) for one with, bits the bit length of max(|lo|, |hi|).
type rangeSet struct {
	lo, hi *big.Int // exact; nil when bitwise
	bits   int      // above the word: |x| < 2^bits
	signed bool     // above the word: negative values admitted
}

func setOf(w core.Word, ty string) (rangeSet, bool) {
	lo, hi, ok := core.IntRangeBig(ty)
	if !ok {
		return rangeSet{}, false
	}
	if !w.Exceeds(ty) {
		return rangeSet{lo: lo, hi: hi}, true
	}
	m := new(big.Int).Abs(lo)
	if a := new(big.Int).Abs(hi); a.Cmp(m) > 0 {
		m = a
	}
	return rangeSet{bits: m.BitLen(), signed: lo.Sign() < 0}, true
}

// has reports v in a set above the word.
func (s rangeSet) has(v *big.Int) bool {
	return (s.signed || v.Sign() >= 0) && new(big.Int).Abs(v).BitLen() <= s.bits
}

// within reports a ⊆ b for two sets above the word, H's order:
// Nⱼ ⊆ Nₖ, Zⱼ ⊆ Zₖ and Nⱼ ⊆ Zₖ exactly when j ≤ k, and Zⱼ ⊄ Nₖ.
func (a rangeSet) within(b rangeSet) bool {
	return a.bits <= b.bits && (!a.signed || b.signed)
}

func literalIn(w core.Word, ty string, v *big.Int) bool {
	if members, ok := unionMembers(ty); ok {
		for _, m := range members {
			if literalIn(w, m, v) {
				return true
			}
		}
		return false
	}
	s, ok := setOf(w, ty)
	if !ok {
		return true
	}
	if s.lo != nil {
		return v.Cmp(s.lo) >= 0 && v.Cmp(s.hi) <= 0
	}
	return s.has(v)
}

// decideAscribed discharges every range mark whose argument is a declared result
// above the word, `(the T e)`, and returns the term without them and how many.
//
// WHAT THE ASCRIPTION TELLS is not T's set but E_P, the program's, because that
// is all that is enforced: the bound is one per program (BigBound), so a result
// declared (int 0 2^100) in a program whose widest type is 2^200 is checked
// against 2^201 and may be 2^150. ADR 0028 read it as T's own set, a false
// proof ADR 0029 corrects. So the mark is discharged exactly when E_P lies in
// the parameter's set; any other is left for the analyses, which know nothing
// of a bignum's value, and is refused.
// RequireResult is one decided range obligation, for a report: the argument,
// the interval it was decided on, and whether it was proven.
type RequireResult struct {
	Def, Param, Type, Arg string
	Got                   string
	Proven                bool
}

func (set *RequireSet) decideAscribed(w core.Word, t *core.Term) (*core.Term, []RequireResult) {
	if !set.enforcedOK || !hasRangeMarks(t) {
		return t, nil
	}
	var proven []RequireResult
	var walk func(*core.Term) *core.Term
	walk = func(x *core.Term) *core.Term {
		if x == nil || (x.Kind != core.KApp && x.Kind != core.KFn) {
			return x
		}
		if x.Kind == core.KFn {
			return core.FnClosed(x.Params, walk(x.Closed()))
		}
		if core.IsRequire(x) && len(x.Kids) == 5 {
			def, param, ty, arg := x.Kids[1].Str, x.Kids[2].Str, x.Kids[3].Str, x.Kids[4]
			if s, ok := setOf(w, ty); ok && s.lo == nil && ascribedAbove(w, arg) && set.enforced.within(s) {
				proven = append(proven, RequireResult{Def: def, Param: param, Type: ty,
					Arg: arg.String(), Got: "[-inf, +inf]", Proven: true})
				return walk(arg)
			}
		}
		kids := make([]*core.Term, len(x.Kids))
		for i, k := range x.Kids {
			kids[i] = walk(k)
		}
		return &core.Term{Kind: core.KApp, Kids: kids}
	}
	out := walk(t)
	if len(proven) == 0 {
		return t, nil
	}
	return out, proven
}

// ascribedAbove reports `(the T e)` with T above the word, at the term or at
// the tail of the residual lets around it: a let's value is its body's, and β
// binds a value where the program wrote it (ADR 0071).
func ascribedAbove(w core.Word, t *core.Term) bool {
	for t != nil && t.Kind == core.KApp && len(t.Kids) == 3 && t.Op().Kind == core.KName &&
		t.Op().Name == "let" && t.Kids[2].Kind == core.KFn && len(t.Kids[2].Params) == 1 {
		t = t.Kids[2].Closed()
	}
	if t == nil || t.Kind != core.KApp || t.Op().Kind != core.KName || t.Op().Name != core.AscribeName ||
		len(t.Args()) != 2 || t.Args()[0].Kind != core.KStr {
		return false
	}
	s, ok := setOf(w, t.Args()[0].Str)
	return ok && s.lo == nil
}

// span is an interval of ℤ̄ with exact ends: a nil end is infinite, and bot is
// the empty interval (no value reaches the point).
type span struct {
	lo, hi *big.Int
	bot    bool
}

// inside reports span ⊆ [lo, hi], where lo and hi are finite.
func (v span) inside(lo, hi *big.Int) bool {
	return v.bot || (v.lo != nil && v.hi != nil && v.lo.Cmp(lo) >= 0 && v.hi.Cmp(hi) <= 0)
}

// provenIn decides a range obligation on the evidence of an interval: the
// argument's values all lie in the set ⟦ty⟧ the obligation names (setOf).
func provenIn(w core.Word, v span, ty string) bool {
	if v.bot {
		return true // unreachable
	}
	// A UNION OF RANGES holds an interval that lies inside one member. That is
	// sufficient, not necessary: [0, 9] ⊆ [0, 4] ∪ [5, 9] is missed when the
	// members touch, and a host's union never has touching members.
	if members, ok := unionMembers(ty); ok {
		for _, m := range members {
			if provenIn(w, v, m) {
				return true
			}
		}
		return false
	}
	s, ok := setOf(w, ty)
	if !ok {
		return false
	}
	// a range holding the whole signed word is a range like any other: an `Int` is ℤ
	// (ADR 0147, 0150), and what holds it is chosen after this is decided
	if core.PlantWholeWordUnowed && s.lo != nil && s.lo.IsInt64() && s.hi.IsInt64() && s.lo.Int64() <= w.Lo && s.hi.Int64() >= w.Hi {
		return true
	}
	if s.lo != nil {
		return v.inside(s.lo, s.hi)
	}
	// Above the word the set is bitwise: [0, 2^b) or (−2^b, 2^b) (ADR 0029).
	lim := new(big.Int).Lsh(big.NewInt(1), uint(s.bits))
	lim.Sub(lim, big.NewInt(1))
	lo := new(big.Int).Neg(lim)
	if !s.signed {
		lo = new(big.Int)
	}
	return v.inside(lo, lim)
}

// residualRange is what a range obligation the interval could not prove hands
// the refinement layer: within the word, a condition naming only the ends it
// did not establish, so that each layer proves what it can. `0 <= Rem64(…)`
// from the interval with `Rem64(…) <= 10^18 − 1` from Rem64's `ensures` is a
// proof neither has alone. The condition rides a where-mark labelled with the
// parameter, so a refusal still names it. Above the word the set is bitwise,
// which the linear fragment cannot state, and the range mark stays as it is.
func residualRange(w core.Word, v span, def, param, ty string, arg *core.Term) *core.Term {
	if members, ok := unionMembers(ty); ok {
		// THE REFINEMENT ROUTE GETS THE WHOLE DISJUNCTION, the condition the
		// `where` stated, so a union the intervals did not prove is decided
		// exactly as before ADR 0084's build: never weaker.
		var cond *core.Term
		for i := len(members) - 1; i >= 0; i-- {
			lo, hi, ok := core.IntRangeBig(members[i])
			if !ok || !lo.IsInt64() || !hi.IsInt64() {
				return &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name(core.RequireName),
					core.Str(def), core.Str(param), core.Str(ty), arg}}
			}
			plain := core.StripRequires(arg)
			m := conjTerm(core.App(core.Name("<="), core.Int(lo.Int64()), plain),
				core.App(core.Name("<="), plain, core.Int(hi.Int64())))
			if cond == nil {
				cond = m
			} else {
				cond = core.App(core.Name("if"), m, core.Bool(true), cond)
			}
		}
		if d, ok := DeclaredName(def); ok {
			def = d
		}
		label := fmt.Sprintf("%s's parameter %s, declared in %s,", core.ShowName(def), core.ShowName(param), core.ShowSet(ty))
		return &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name(core.RequireWhereName), core.Str(label), cond, arg}}
	}
	s, ok := setOf(w, ty)
	if !ok || s.lo == nil || !s.lo.IsInt64() || !s.hi.IsInt64() {
		return &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name(core.RequireName),
			core.Str(def), core.Str(param), core.Str(ty), arg}}
	}
	// THE CONDITION STATES THE BOUND OF THE VALUE: a mark inside the argument
	// is the identity on it and decided on its own, and left in the condition
	// it is an opaque atom to the refinement layer (a rule's index that is a
	// parameter's ranged argument, ADR 0084's build).
	plain := core.StripRequires(arg)
	var cond *core.Term
	if v.lo == nil || v.lo.Cmp(s.lo) < 0 {
		cond = core.App(core.Name("<="), core.Int(s.lo.Int64()), plain)
	}
	if v.hi == nil || v.hi.Cmp(s.hi) > 0 {
		cond = conjTerm(cond, core.App(core.Name("<="), plain, core.Int(s.hi.Int64())))
	}
	if d, ok := DeclaredName(def); ok {
		def = d // the name the program wrote (retract.go)
	}
	label := fmt.Sprintf("%s's parameter %s, declared in %s,", core.ShowName(def), core.ShowName(param), core.ShowSet(ty))
	if def == core.ClaimDef {
		label = fmt.Sprintf("the claim %s ∈ %s", core.ShowName(param), core.ShowSet(ty))
	}
	return &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name(core.RequireWhereName), core.Str(label), cond, arg}}
}

// ---------------------------------------------------------------- the refinement layer's half

// plantRangeMarkFault restores the bug that shipped: an in-word range mark the
// interval route left, refused as if above the word (TestARangeMarkTheIntervalsLeftIsDecidedByTheFacts).
var plantRangeMarkFault bool

// requireMark decides a mark the interval analysis left, with the facts in
// scope, and walks on into what it wraps. Only the top-level walk records.
func (r *refiner) requireMark(t *core.Term, f *facts) error {
	if core.IsInvariantMark(t) {
		return r.invariantMark(t, f)
	}
	// A PROVEN CLAIM KEPT AS A FACT (core.ProvenFactDef) is assumed in its
	// body, as an assertion joins Γ after its point
	if core.IsProvenFact(t) {
		h := f.clone()
		assume(h, t.Kids[2])
		return r.walk(t.Kids[3], h)
	}
	// A CALL'S ARGUMENTS ARE EVALUATED BEFORE IT, so the guarantees of the pure
	// calls inside them are in scope — collected on a copy, as `walk` collects
	// them before a primitive's `where` (refine.go), so they reach this goal and
	// nothing after it.
	if core.IsRequireWhere(t) {
		cond := t.Kids[2]
		if _, isFalse := core.IsRequireFalse(cond); isFalse {
			// Reduction decided it false, and DischargeRequires reports it from
			// the term (literalFails).
			return r.walk(t.Kids[3], f)
		}
		g := f.clone()
		r.collectEnsures(cond, g)
		// A CLAIM WITH THE LOGIC'S FORMERS, or a definition's own claim, is
		// decided as a formula when the quantifier-free route does not prove it
		// (ADR 0145, stage 2): Γ the facts here, by polarity and the Omega test
		proved := func() bool {
			if core.HasFormula(cond) || len(g.formulas) > 0 && !r.proveCond(cond, g) {
				return r.formulaHolds(cond, g)
			}
			// AND ARITHMETIC THE LINEAR FRAGMENT CANNOT HOLD: its constants are
			// int64, so `bot + n <= top - n` at S₆₄'s ends, −2⁶³ − (2⁶³ − 1) + 2n
			// ≤ 0, is no linear term there; the Omega test's constants are
			// exact (presburger.Lin), so the logic decides it before the
			// program is refused (PlantObligationLinearOnly)
			return r.proveCond(cond, g) || (t.Kids[1].Str == ClaimFormulaDef || core.IsAssertion(t.Kids[1].Str) ||
				!PlantObligationLinearOnly && arithClaim(cond)) && r.formulaHolds(cond, g)
		}
		if r.requires != nil && !proved() {
			raw := t.Kids[1].Str
			if r.rangeDef != "" {
				raw = r.rangeDef
			}
			fail := requireFail{def: t.Kids[1].Str, param: "where",
				arg: r.tgt.ShowClaim(cond), known: f.known(), raw: raw, cond: cond}
			fail.why, fail.may = r.literalFalse(cond)
			// A BINDER NO PROGRAM WROTE is said as what it is, a part of the
			// list, not by its compiler name (the book's finding 129)
			if fail.may {
				for _, c := range conjuncts(cond) {
					for _, pred := range []string{"nonempty", "nulfree"} {
						if s, ok := strPredArg(c, pred); ok && s.Kind == core.KName && strings.HasPrefix(s.Name, "#") {
							fail.arg = strings.ReplaceAll(fail.arg, core.ShowTerm(s), "part")
							fail.why = strings.ReplaceAll(fail.why, core.ShowTerm(s)+" is read", "each part is read")
						}
					}
				}
			}
			*r.requires = append(*r.requires, fail)
		}
		// AN ASSERTION JOINS Γ after its point (spec/abstract.md §7):
		// 𝒪_Γ(assert(φ; e)) = {Γ ⊢ φ} ∪ 𝒪_{Γ, φ}(e)
		// AND AN ELEMENT CLAIM (ADR 0170): decided at the call, or the program
		// refused, so its formula holds of the argument in the call's body
		if _, _, _, isElems := core.ElementsOf(cond); core.IsAssertion(t.Kids[1].Str) || isElems && !core.PlantElementFactErased {
			h := f.clone()
			assume(h, cond)
			return r.walk(t.Kids[3], h)
		}
		return r.walk(t.Kids[3], f)
	}
	// A UNION OF RANGES THAT REACHES HERE was not decided on the IR (it could
	// not be lowered): it is its residual, the hull and the host's disjunction.
	if _, ok := unionMembers(t.Kids[3].Str); ok && r.tgt != nil {
		return r.requireMark(r.tgt.unionResidual(span{}, t.Kids[1].Str, t.Kids[2].Str, t.Kids[3].Str, t.Kids[4]), f)
	}
	// A RANGE MARK INSIDE THE WORD THAT REACHES HERE was not handed on by the
	// interval route, which leaves every mark of a program it cannot lower (a
	// table of tuples, llvm-2026-11-02): it is decided as that route would hand
	// it on, its ends a condition the facts prove (residualRange). It was read
	// as above the word and refused with its bounds among the known facts.
	if r.tgt != nil && !plantRangeMarkFault {
		if res := residualRange(r.tgt.Word, span{}, t.Kids[1].Str, t.Kids[2].Str, t.Kids[3].Str, t.Kids[4]); core.IsRequireWhere(res) {
			// the condition's label is a sentence; the failure keeps the
			// definition's own name (raw)
			saved := r.rangeDef
			r.rangeDef = t.Kids[1].Str
			err := r.requireMark(res, f)
			r.rangeDef = saved
			return err
		}
	}
	// A RANGE MARK ABOVE THE WORD: the set is bitwise, which the linear
	// fragment cannot state, so what the interval analysis did not prove is
	// not proven.
	a := t.Kids[4]
	if err := r.walk(a, f); err != nil {
		return err
	}
	if r.requires != nil {
		*r.requires = append(*r.requires, requireFail{def: t.Kids[1].Str, param: t.Kids[2].Str,
			ty: t.Kids[3].Str, arg: core.ShowTerm(a), known: f.known(), raw: t.Kids[1].Str})
	}
	return nil
}

// invariantMark decides a loop's invariant by Hoare's rule (j.md §2.8): the
// mark (#reqw "a loop's invariant" (fn (x⃗) I) (loop (fn (x⃗ …) B) z⃗ …)) holds
// when I(z⃗) holds on entry and I is kept by every `again` assuming I, the
// induction step; then I holds at every iteration and is assumed in the body.
// The entry is decided here; I is handed to the loop's Houdini as candidates
// that must survive (houdini), which is exactly the induction step, its back
// edges checked under the kept set. The invariant's variables are matched to
// the loop's by name (invariantPositions): the state translation threads a
// buffer's version or a cell beside the program's own variables. Once decided,
// the mark stays as LoopInvariantProven, a fact of the loop: the refinement
// layer's later walk hands it to Houdini again and owes nothing.
func (r *refiner) invariantMark(t *core.Term, f *facts) error {
	inv, body := t.Kids[2], t.Kids[3]
	fail := func(what string, cond *core.Term) {
		if r.requires != nil {
			// a buffer the loop writes is named by its version, #vb; the program
			// wrote b (the book's finding 129's rule: no binder no program wrote)
			shown := core.ShowTerm(cond)
			for _, p := range inv.Params {
				if u, ok := strings.CutPrefix(p, core.VersionPrefix); ok {
					shown = strings.ReplaceAll(shown, core.ShowName(p), core.ShowName(u))
				}
			}
			*r.requires = append(*r.requires, requireFail{def: core.LoopInvariantDef, param: "where",
				arg: what + shown, known: f.known(), raw: core.LoopInvariantDef, cond: cond})
		}
	}
	if body.Kind == core.KApp && body.Op().Kind == core.KName && loopKinds[body.Op().Name] &&
		len(body.Args()) >= 1 && body.Args()[0].Kind == core.KFn {
		lam, inits := body.Args()[0], body.Args()[1:]
		at := invariantPositions(inv, lam.Params)
		if at == nil || len(inits) < len(lam.Params) {
			fail("as stated: its variables are not the loop's, ", inv.Body())
			return r.walk(body, f)
		}
		zs := make([]*core.Term, len(at))
		for i, j := range at {
			zs[i] = inits[j]
		}
		// A FORMULA INVARIANT (ADR 0145 stage 3), Hoare's rule with the logic's
		// procedures: I(z⃗) on entry, I(params) assumed in the body, I(args)
		// owed at every `again` (refine.go), and so I at every exit. And any
		// invariant where formulas are in scope: its step may need them, as
		// cstrlen's i ≤ r needs i ≠ r from b[i] ≠ 0 and b[r] = 0, the reads'
		// congruence, which Houdini's linear facts do not hold; the logic's
		// sequents read the linear facts too, so nothing the old route proved
		// is lost
		// AND AN INVARIANT THAT READS A BUFFER'S ELEMENTS, quantified or not, is
		// a formula of the array theory: its reads are McCarthy's, which the
		// linear facts read as opaque atoms
		if core.HasFormula(inv.Body()) || readsVersion(inv) || len(f.formulas) > 0 && !PlantInvariantLinearWithFormulas {
			// a PROVEN invariant (an instance of a definition proven once, ADR
			// 0177 item 1) is assumed in the body and owes nothing
			provenF := core.IsProvenInvariant(t)
			if !provenF && !r.formulaHolds(inv.OpenWith(zs), f.clone()) {
				fail("on entry: ", inv.OpenWith(zs))
			}
			fi := &fInv{inv: inv, at: at, kept: true, proven: provenF}
			r.nextFInv = fi
			err := r.walk(body, f)
			r.nextFInv = nil
			if err == nil && !fi.kept && !provenF {
				fail("at every iteration: it is not kept by every `again`, ", inv.Body())
			}
			return err
		}
		// DECIDED (core.LoopInvariantProven): a fact of the loop, handed to its
		// Houdini so the body assumes it, and owed nothing again.
		proven := core.IsProvenInvariant(t)
		entry := inv.OpenWith(zs)
		if !proven && !r.proveCond(entry, f.clone()) {
			fail("on entry: ", entry)
		}
		r.nextInv, r.invKept = inv, false
		err := r.walk(body, f)
		r.nextInv = nil
		if err == nil && !r.invKept && !proven {
			fail("at every iteration: it is not kept by every `again`, ", inv.Body())
		}
		return err
	}
	// NO LOOP REMAINS (nothing jumped back, so D made it a let): I is a claim
	// on the initial values alone.
	if body.Kind == core.KApp && len(body.Kids) == 1+len(inv.Params) && body.Kids[0].Kind == core.KFn && !core.IsProvenInvariant(t) {
		entry := inv.OpenWith(body.Kids[1:])
		if !r.proveCond(entry, f.clone()) {
			fail("on entry: ", entry)
		}
	}
	return r.walk(body, f)
}

// readsVersion is whether an invariant reads a buffer's elements: the state
// translation gives it the buffer's version, `#v…`, as a parameter exactly
// then (core/cell.go), and its body applies it.
func readsVersion(inv *core.Term) bool {
	if PlantVersionReadLinear {
		return false
	}
	vs := map[string]bool{}
	for _, p := range inv.Params {
		if strings.HasPrefix(p, core.VersionPrefix) {
			vs[p] = true
		}
	}
	found := false
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t == nil || found || t.Kind != core.KApp {
			return
		}
		if op := t.Op(); op.Kind == core.KName && vs[op.Name] {
			found = true
			return
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	if len(vs) > 0 {
		walk(inv.Body())
	}
	return found
}

// PlantVersionReadLinear sends an invariant over a buffer's elements with no
// quantifier to the linear facts, which read b(0) as an opaque atom:
// `invariant b[0] == 0` is refused on entry (TestALoopsInvariantIsHoaresRule).
var PlantVersionReadLinear bool

// invariantPositions is, for each of a stated invariant's variables, the
// position of the loop's parameter it is: the one of the same name, since the
// translations that thread a buffer or a cell through the loop add parameters
// beside the program's own and keep their spelling; or, failing a name, the
// same position when the counts agree. nil when neither matches.
func invariantPositions(inv *core.Term, params []string) []int {
	at := make([]int, len(inv.Params))
	for i, n := range inv.Params {
		at[i] = -1
		for j, p := range params {
			if p == n {
				at[i] = j
				break
			}
		}
		if at[i] < 0 {
			if len(inv.Params) != len(params) {
				return nil
			}
			at[i] = i
		}
	}
	return at
}

// proveCond is discharge's decision for a condition that is not a primitive's:
// a disequality by either side, a linear conjunction by entailment, an opaque
// atom by an identical assumption. It proves or it does not; it never refuses.
func (r *refiner) proveCond(cond *core.Term, f *facts) bool {
	f = claimBounds(cond, f)
	// A C STRING (ADR 0091): nulfree(s) is ν(s) = false, decided on s's term;
	// and nonempty(s) is λ(s) = true (ADR 0163), the same decision.
	if s, ok := nulfreeArg(cond); ok && r.nulFree(s, f) {
		return true
	}
	if s, ok := nonemptyArg(cond); ok && r.nonEmpty(s, f) {
		return true
	}
	// VALID UTF-8 (ADR 0112): φ on an array literal, else an identical guard.
	if b, ok := utf8ValidArg(cond); ok && r.utf8Valid(b, f) {
		return true
	}
	// A CLOSED COMPARISON IS DECIDED IN ℤ, exactly, as a primitive's is
	// (discharge): a literal past the word, lib/bytes' 2^64 − 1, folds nowhere
	// else, and folding in a proof emits nothing (ADR 0009 governs code).
	if v, ok := closedIntComparison(cond); ok {
		return v
	}
	if lo, hi, isNe := disequality(cond); isNe {
		// AN ASSUMED ≠ IS AN ATOM, as at a primitive's call (goalHolds; the book's finding 301)
		if k, ok := neKey(cond); ok && f.entailsOpaque(k) && !PlantNeGoalUnmatched {
			return true
		}
		return f.entailsEither(lo, hi)
	}
	// Γ ⊢ a ∧ b iff Γ ⊢ a and Γ ⊢ b, when a conjunct is an atom (ADR 0112).
	if a, b, ok := conjunction(cond); ok && (hasAtom(a) || hasAtom(b)) {
		return r.proveCond(a, f) && r.proveCond(b, f)
	}
	goals, ok := f.oblig(cond)
	if !ok {
		if f.entailsOpaque(opaqueKey(cond)) {
			return true
		}
		// A CONDITION OVER A CONDITIONAL is split by cases, as a linear goal the
		// facts do not entail is: `(if j >= 0 { k + j } else { n }) <= 65536`, a
		// claim on a piece's end (examples/lines/shape.oro), holds on each branch.
		budget := splitBudget
		return r.provedBySplit(cond, f, &budget)
	}
	for _, g := range goals {
		if !f.entails(g) {
			budget := splitBudget
			return r.provedBySplit(cond, f, &budget)
		}
	}
	return true
}

// conjunction is (a, b) when cond is a ∧ b, `(if a b false)`.
func conjunction(cond *core.Term) (*core.Term, *core.Term, bool) {
	if cond.Kind == core.KApp && len(cond.Kids) == 4 && cond.Kids[0].Kind == core.KName && cond.Kids[0].Name == "if" &&
		cond.Kids[3].Kind == core.KBool && !cond.Kids[3].IsTrue() {
		return cond.Kids[1], cond.Kids[2], true
	}
	return nil, nil, false
}

// hasAtom reports a conjunct that is one of the decision's atoms: `nulfree`,
// `s != ""` or `utf8_valid`, or a conjunction holding one.
func hasAtom(t *core.Term) bool {
	if _, ok := nulfreeArg(t); ok {
		return true
	}
	if _, ok := nonemptyArg(t); ok {
		return true
	}
	if _, ok := utf8ValidArg(t); ok {
		return true
	}
	if a, b, ok := conjunction(t); ok {
		return hasAtom(a) || hasAtom(b)
	}
	return false
}

// utf8ValidArg is b when cond is `utf8_valid(b)`.
func utf8ValidArg(cond *core.Term) (*core.Term, bool) {
	if cond.Kind == core.KApp && len(cond.Kids) == 2 && cond.Kids[0].Kind == core.KName && cond.Kids[0].Name == "utf8-valid" {
		return cond.Kids[1], true
	}
	return nil, false
}

// utf8Valid proves b ∈ V, the valid UTF-8 (ADR 0112, strings.md §11). V =
// φ⁻¹(F) for φ into the transition monoid of Table 3-7's automaton, so on an
// array literal of byte constants the decision is φ itself, the bytes run
// through the automaton (Go's utf8.Valid is that automaton). And because φ is
// a homomorphism with F = {q₀}, q₀ initial, V is a SUBMONOID of B*:
// δ(q₀, xy) = δ(δ(q₀, x), y) = q₀ (strings-2026-11-16). So, on b's term:
//
//	φ(literal)                             the bytes run through the automaton
//	alloc(e)                               e's: the allocation is its extension
//	table(n, k ↦ if k < len x {x(k)} else {y(k − len x)}), n = len x + len y
//	                                       x·y, in V of x, y ∈ V (the submonoid)
//	table(n, i ↦ x(i)), n = len x          x itself, extensionally
//	if c a b                               both arms
//
// and a name is in V by an identical assumption: a guard `if utf8_valid(b)`
// on the arm it enters (Theorem E), a `let` whose bound term is in V (walk),
// or a declaration's `ensure` (str.utf8's, ρ's image). Any other term is the
// atom utf8_valid(b).
func (r *refiner) utf8Valid(b *core.Term, f *facts) bool {
	if core.IsRequire(b) {
		b = b.Kids[4]
	}
	if b.Kind == core.KApp && len(b.Kids) >= 2 && b.Kids[0].Kind == core.KName && !PlantCatValid {
		args := b.Kids[1:]
		switch op := b.Kids[0].Name; {
		case op == "alloc" && len(args) == 1:
			return r.utf8Valid(args[0], f)
		case op == "if" && len(args) == 3:
			return r.utf8Valid(args[1], f) && r.utf8Valid(args[2], f)
		case op == "table" && len(args) == 2:
			if x, y, ok := catRule(args[1]); ok {
				sum := core.App(core.Name("+"), core.App(core.Name("len"), x), core.App(core.Name("len"), y))
				return r.proveCond(core.App(core.Name("="), args[0], sum), f) && r.utf8Valid(x, f) && r.utf8Valid(y, f)
			}
			if x, ok := copyRule(args[1]); ok {
				return r.proveCond(core.App(core.Name("="), args[0], core.App(core.Name("len"), x)), f) && r.utf8Valid(x, f)
			}
		}
	}
	if b.Kind == core.KApp && len(b.Kids) >= 1 && b.Kids[0].Kind == core.KName && b.Kids[0].Name == "array" {
		bs := make([]byte, 0, len(b.Kids)-1)
		for _, k := range b.Kids[1:] {
			if k.Kind != core.KInt || k.Int < 0 || k.Int > 255 {
				return f.entailsOpaque(opaqueKey(core.App(core.Name("utf8-valid"), b)))
			}
			bs = append(bs, byte(k.Int))
		}
		return PlantUTF8Fault || utf8.Valid(bs)
	}
	// A TABLE OF ASCII IS IN V: every byte below 128 takes the automaton's start
	// state to itself, so φ is the identity on (B₇)* and φ(b)(q₀) = q₀ ∈ F, and
	// (B₇)* ⊆ V. So b is valid UTF-8 where its elements are proven in 0..127,
	// whatever else is known of it (the words audit's item 2: `ascii`'s domain is
	// inside `utf8_decode`'s).
	if !PlantASCIINotInV && r.elemsWithin(b, 0, 127, f, 4) {
		return true
	}
	return f.entailsOpaque(opaqueKey(core.App(core.Name("utf8-valid"), b)))
}

// PlantASCIINotInV leaves a table of ASCII to the atom utf8_valid(b), as
// before: a table proven in 0..127 is then refused at `utf8_decode`
// (TestATableOfASCIIIsValidUTF8).
var PlantASCIINotInV bool

// elemsWithin says every element of the table term b is proven in lo..hi: by
// an element claim in Γ on b (a parameter's `Array(lo..hi)`, a literal's hull,
// a definition's `where ∀`, ADR 0170), by its content facts (array smashing),
// or through a rule that reads another table at an index, a copy or a segment,
// table(n, k ↦ x(e)), whose elements are x's.
func (r *refiner) elemsWithin(b *core.Term, lo, hi int64, f *facts, depth int) bool {
	if depth < 0 || b == nil {
		return false
	}
	if core.IsRequire(b) {
		b = b.Kids[4]
	}
	for core.IsRequireWhere(b) {
		b = b.Kids[3]
	}
	if b.Kind == core.KApp && len(b.Kids) == 2 && b.Kids[0].Kind == core.KName && b.Kids[0].Name == "alloc" {
		return r.elemsWithin(b.Kids[1], lo, hi, f, depth-1)
	}
	if b.Kind == core.KApp && len(b.Kids) == 3 && b.Kids[0].Kind == core.KName && b.Kids[0].Name == "table" {
		if rule := b.Kids[2]; rule.Kind == core.KFn && len(rule.Params) == 1 {
			e := rule.Body()
			if e.Kind == core.KApp && len(e.Kids) == 2 && e.Kids[0].Kind == core.KName &&
				r.elemsWithin(e.Kids[0], lo, hi, f, depth-1) {
				return true
			}
			// a rule's elements are its body's values over k ∈ 0..n − 1
			g := f.clone()
			k := core.Name(rule.Params[0])
			assume(g, core.App(core.Name("<="), core.Int(0), k))
			assume(g, core.App(core.Name("<"), k, b.Kids[1]))
			return r.proveCond(core.App(core.Name("<="), core.Int(lo), e), g) &&
				r.proveCond(core.App(core.Name("<="), e, core.Int(hi)), g)
		}
		return false
	}
	if b.Kind == core.KApp && len(b.Kids) >= 1 && b.Kids[0].Kind == core.KName && b.Kids[0].Name == "array" {
		for _, k := range b.Kids[1:] {
			if k.Kind != core.KInt || k.Int < lo || k.Int > hi {
				return false
			}
		}
		return true
	}
	for _, phi := range f.formulas {
		tab, l, h, ok := ElementsOf(phi)
		if ok && tab.Equal(b) && l != nil && h != nil && l.IsInt64() && h.IsInt64() && l.Int64() >= lo && h.Int64() <= hi {
			return true
		}
	}
	if b.Kind == core.KName && len(f.content[b.Name]) > 0 {
		g := f.clone()
		e := core.Name("#u8e")
		for _, phi := range f.content[b.Name] {
			if _, _, isRec := splitRec(phi); isRec {
				continue
			}
			assume(g, instance(phi, e))
		}
		return r.proveCond(core.App(core.Name("<="), core.Int(lo), e), g) &&
			r.proveCond(core.App(core.Name("<="), e, core.Int(hi)), g)
	}
	return false
}

// PlantUTF8Fault reads every byte literal as valid UTF-8, the decision without
// φ: TestValidUTF8IsRecognizedByItsMonoid must then accept an overlong.
var PlantUTF8Fault bool

// PlantCatValid drops the structural cases, the submonoid's among them:
// lang.cat's ρ⁻¹ is then refused, its concatenation unproven.
var PlantCatValid bool

// catRule is (x, y) when body is k ↦ if k < len(x) { x(k) } else { y(k − len(x)) },
// the rule whose table is x·y when its length is len(x) + len(y).
func catRule(body *core.Term) (*core.Term, *core.Term, bool) {
	if body.Kind != core.KFn || len(body.Params) != 1 {
		return nil, nil, false
	}
	k := body.Params[0]
	e := body.Body()
	if e.Kind != core.KApp || len(e.Kids) != 4 || e.Kids[0].Kind != core.KName || e.Kids[0].Name != "if" {
		return nil, nil, false
	}
	c, th, el := e.Kids[1], e.Kids[2], e.Kids[3]
	// k < len(x)
	if c.Kind != core.KApp || len(c.Kids) != 3 || c.Kids[0].Kind != core.KName || c.Kids[0].Name != "<" ||
		!isName(c.Kids[1], k) || !isLen(c.Kids[2]) {
		return nil, nil, false
	}
	x := c.Kids[2].Kids[1]
	// x(k)
	if th.Kind != core.KApp || len(th.Kids) != 2 || !sameTerm(th.Kids[0], x) || !isName(th.Kids[1], k) {
		return nil, nil, false
	}
	// y(k − len(x))
	if el.Kind != core.KApp || len(el.Kids) != 2 {
		return nil, nil, false
	}
	d := el.Kids[1]
	if d.Kind != core.KApp || len(d.Kids) != 3 || d.Kids[0].Kind != core.KName || d.Kids[0].Name != "-" ||
		!isName(d.Kids[1], k) || !isLen(d.Kids[2]) || !sameTerm(d.Kids[2].Kids[1], x) {
		return nil, nil, false
	}
	return x, el.Kids[0], true
}

// copyRule is x when body is i ↦ x(i), the rule whose table is x itself when
// its length is len(x), or x itself, the rule η-reduced: a table is the
// function it is (tables.md).
func copyRule(body *core.Term) (*core.Term, bool) {
	if body.Kind == core.KName {
		return body, true
	}
	if body.Kind != core.KFn || len(body.Params) != 1 {
		return nil, false
	}
	e := body.Body()
	if e.Kind != core.KApp || len(e.Kids) != 2 || !isName(e.Kids[1], body.Params[0]) {
		return nil, false
	}
	return e.Kids[0], true
}

func isName(t *core.Term, n string) bool { return t.Kind == core.KName && t.Name == n }

func isLen(t *core.Term) bool {
	return t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "len"
}

// sameTerm is syntactic identity, which in a residual whose binders are named
// apart (ADR 0036) is the same value.
func sameTerm(a, b *core.Term) bool { return a.String() == b.String() }

// nulfreeArg is s when cond is `nulfree(s)`.
func nulfreeArg(cond *core.Term) (*core.Term, bool) { return strPredArg(cond, "nulfree") }

// nonemptyArg is s when cond is `s != ""`.
func nonemptyArg(cond *core.Term) (*core.Term, bool) { return strPredArg(cond, "nonempty") }

// λ IS AN EQUATION'S NEGATION (ADR 0191 item 6): λ(s) = true iff s ≠ ε, so it is written
// `s != ""`, (if (= s "") false true), and has no word of its own.
func strPredArg(cond *core.Term, name string) (*core.Term, bool) {
	if name == "nonempty" {
		if cond.Kind == core.KApp && len(cond.Kids) == 4 && cond.Kids[0].Kind == core.KName && cond.Kids[0].Name == "if" &&
			cond.Kids[2].Kind == core.KBool && !cond.Kids[2].IsTrue() && cond.Kids[3].Kind == core.KBool && cond.Kids[3].IsTrue() {
			if e := cond.Kids[1]; e.Kind == core.KApp && len(e.Kids) == 3 && e.Kids[0].Kind == core.KName && e.Kids[0].Name == "=" {
				for k := 1; k <= 2; k++ {
					if x := e.Kids[k]; x.Kind == core.KStr && x.Str == "" && !PlantNotEmptyUnread {
						return e.Kids[3-k], true
					}
				}
			}
		}
		return nil, false
	}
	if cond.Kind == core.KApp && len(cond.Kids) == 2 && cond.Kids[0].Kind == core.KName && cond.Kids[0].Name == name {
		return cond.Kids[1], true
	}
	return nil, false
}

// PlantNotEmptyUnread reads `s != ""` as no homomorphism's: a joined string's part is then
// proven non-empty by nothing but the same guard (TestANonEmptyStringIsDecidedByItsHomomorphism).
var PlantNotEmptyUnread bool

// A HOMOMORPHISM Σ* → (𝔹, ∨, false) IS FIXED BY ITS GENERATORS (ADR 0163): by
// the free monoid's universal property each subset G ⊆ Σ gives exactly one,
// h_G(s) = "s holds a scalar of G", and every one is decided on a term the
// same way. Two are the language's: ν = h_{U+0000}, whose kernel is the C
// strings (`nulfree` is ¬ν), and λ = h_Σ, true exactly on a non-empty string
// (`nonempty`). A C string list's part is ker ν ∩ λ⁻¹(true).
//
// strHom proves h(s) = want, h given by its value on a literal and on η(c):
//
//	h(literal)       its scalars
//	h(a ++ b)        h(a) ∨ h(b): false needs both false, true either true
//	h(string_of(c))  h(⟨c⟩), by the facts on c
//	h(if c a b)      both arms
//	h(decimal(n))    a numeral is a word of {−, 0, …, 9}⁺: no NUL in it, and not empty, whatever n is
//	h(x)             each value x may be: a record's leaf, a literal table's
//	                 entries where x was read from one (strChoices)
//
// and any other term only by an identical assumption, a guard on its arm.
type strHom struct {
	name string
	want bool
	lit  func(s string) bool // h on a literal
}

var (
	homNul      = strHom{name: "nulfree", want: false, lit: func(s string) bool { return strings.ContainsRune(s, 0) }}
	homNonempty = strHom{name: "nonempty", want: true, lit: func(s string) bool { return s != "" }}
)

// eta proves h(⟨c⟩) = want: ν(⟨c⟩) = [c = 0], so c ≠ 0 from the facts; λ(⟨c⟩)
// is true for every c.
func (r *refiner) eta(h strHom, c *core.Term, f *facts) bool {
	if h.name != "nulfree" {
		return true
	}
	ne := core.App(core.Name("if"), core.App(core.Name("="), c, core.Int(0)), core.Bool(false), core.Bool(true))
	return r.proveCond(ne, f)
}

func (r *refiner) strHolds(h strHom, s *core.Term, f *facts) bool {
	if core.IsRequire(s) {
		s = s.Kids[4]
	}
	// A RECORD'S COMPONENT, `wc.lpszClassName` (ADR 0128): h of the leaf the
	// projection reads, of a record value or of an `_In_` struct's reference.
	if leaf, ok := r.projected(s); ok {
		return r.strHolds(h, leaf, f)
	}
	switch s.Kind {
	case core.KStr:
		if h.name == "nulfree" && PlantNulFault {
			return true
		}
		return h.lit(s.Str) == h.want
	case core.KName:
		// A NAME WITH FINITELY MANY VALUES, one of a literal table's entries
		// (strChoices): h of each, their join; of none, read from an empty
		// table, vacuously true, the read being one that never runs
		if cs, ok := r.strChoices[s.Name]; ok && !PlantChoicesUnread {
			all := true
			for _, c := range cs {
				all = all && r.strHolds(h, c, f)
			}
			if all {
				return true
			}
		}
	case core.KApp:
		// A READ OF A LITERAL TABLE, t[i] with t written in place or bound to
		// one: one of its entries, whatever i is, so their join
		if len(s.Kids) == 2 && s.Kids[1].Kind != core.KFn && !PlantChoicesUnread {
			if es := r.literalEntries(s.Kids[0]); es != nil {
				all := true
				for _, e := range es {
					all = all && r.strHolds(h, e, f)
				}
				if all {
					return true
				}
			}
		}
		if op := s.Kids[0]; op.Kind == core.KName {
			switch {
			case op.Name == "concat" && len(s.Kids) == 3:
				if h.want {
					return r.strHolds(h, s.Kids[1], f) || r.strHolds(h, s.Kids[2], f)
				}
				return r.strHolds(h, s.Kids[1], f) && r.strHolds(h, s.Kids[2], f)
			case op.Name == "string-of" && len(s.Kids) == 2:
				c := s.Kids[1]
				if core.IsRequire(c) {
					c = c.Kids[4]
				}
				return r.eta(h, c, f)
			case op.Name == "if" && len(s.Kids) == 4:
				return r.strHolds(h, s.Kids[2], f) && r.strHolds(h, s.Kids[3], f)
			case op.Name == "decimal" && len(s.Kids) == 2 && !PlantNumeralOpaque:
				return true
			}
		}
	}
	if h.name == "nonempty" {
		// an assumed negation of an equation is its disequality's key, either way round
		ne := func(a, b *core.Term) bool { return f.entailsOpaque(opaqueKey(core.App(core.Name("!="), a, b))) }
		return ne(s, core.Str("")) || ne(core.Str(""), s) || f.entailsOpaque(opaqueKey(core.NotEmpty(s)))
	}
	return f.entailsOpaque(opaqueKey(core.App(core.Name(h.name), s)))
}

// PlantChoicesUnread forgets a name's finitely many values: the parts of a
// literal table of strings are then unknown, and the file dialog's filter
// refused (TestAFilterIsAListOfPairs).
var PlantChoicesUnread bool

// nonEmpty proves λ(s) = true, s a non-empty string (ADR 0163).
func (r *refiner) nonEmpty(s *core.Term, f *facts) bool { return r.strHolds(homNonempty, s, f) }

// nulFree proves ν(s) = false, ν : Σ* → (𝔹, ∨, false) the monoid homomorphism
// true exactly on U+0000 (ADR 0091). Because ν is a homomorphism the decision
// is ν evaluated on s's term, and exact there:
//
//	ν(literal)       its scalars
//	ν(a ++ b)        ν(a) ∨ ν(b)
//	ν(string_of(c))  [c = 0], so c ≠ 0 from the facts
//	ν(if c a b)      ν(a) ∨ ν(b)
//
// and any other term is the atom nulfree(s), proven only by an identical
// assumption: a guard `if nulfree(s)` on the arm it enters (Theorem E).
func (r *refiner) nulFree(s *core.Term, f *facts) bool { return r.strHolds(homNul, s, f) }

// PlantNulFault reads every literal as NUL-free, the decision without ν's
// generator case: TestACStringIsTheKernelOfNu must then accept "a\u{0}b".
var PlantNulFault bool

// DecideRange is a range obligation ⟦a⟧ ∈ ⟦ty⟧ decided on an interval for a
// whose ends are exact (nil for an open end; bot for no value): the sets are
// this file's (setOf, provenIn, ADR 0026 and 0029), so one definition serves
// every route. When it is not proven, residual is what the refinement route
// still has to show (ResidualRange); for a range above the word, the mark
// itself.
func DecideRange(tg *Target, ty string, lo, hi *big.Int, bot bool, def, param string, arg *core.Term) (proven bool, residual *core.Term) {
	w := tg.Word
	v := span{lo: lo, hi: hi, bot: bot}
	if provenIn(w, v, ty) {
		return true, nil
	}
	if _, ok := unionMembers(ty); ok {
		return false, tg.unionResidual(v, def, param, ty, arg)
	}
	return false, residualRange(w, v, def, param, ty, arg)
}

// unionResidual is what a union of ranges the interval did not prove hands the
// refinement layer: exactly the two obligations the `where` stated before it
// was read as a union (whereUnions). The hull of the members, a range, is
// residualRange's, dropping each end the interval establishes; inside it, the
// host's own disjunction with the argument for the parameter, so a guard the
// program wrote the same way proves it by identity, as it did.
func (tg *Target) unionResidual(v span, def, param, ty string, arg *core.Term) *core.Term {
	members, _ := unionMembers(ty)
	var lo, hi *big.Int
	for _, m := range members {
		l, h, ok := core.IntRangeBig(m)
		if !ok {
			return &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name(core.RequireName),
				core.Str(def), core.Str(param), core.Str(ty), arg}}
		}
		if lo == nil || l.Cmp(lo) < 0 {
			lo = l
		}
		if hi == nil || h.Cmp(hi) > 0 {
			hi = h
		}
	}
	inner := arg
	if cond := tg.unionCondition(def, param, arg); cond != nil {
		label := core.ShowName(def)
		if d, ok := DeclaredName(def); ok {
			label = core.ShowName(d)
		}
		inner = &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name(core.RequireWhereName),
			core.Str(label), cond, arg}}
	}
	hull := "int " + lo.String() + " " + hi.String()
	if provenIn(tg.Word, v, hull) {
		return inner
	}
	r := residualRange(tg.Word, v, def, param, hull, arg)
	if core.IsRequireWhere(r) {
		return &core.Term{Kind: core.KApp, Kids: []*core.Term{r.Kids[0], r.Kids[1], r.Kids[2], inner}}
	}
	return r
}

// unionCondition is the host's disjunction a union was read from, with arg for
// the parameter, or nil when the primitive kept none.
func (tg *Target) unionCondition(def, param string, arg *core.Term) *core.Term {
	p, ok := tg.Prims[def]
	if !ok {
		return nil
	}
	for i, n := range p.Names {
		if n == param {
			if c, ok := p.Unions[i]; ok {
				return core.Rename2(c, map[string]*core.Term{param: arg})
			}
		}
	}
	return nil
}

// DecideAscribed is decideAscribed for a caller outside the package (gen's
// -report-requires): the marks an ascription above the word discharges against
// E_P, the program's enforced set.
func (set *RequireSet) DecideAscribed(w core.Word, t *core.Term) (*core.Term, []RequireResult) {
	return set.decideAscribed(w, t)
}

// Undecided is the error a consumer returns for a residual that still carries a
// contract mark, or nil. The refinement layer and the printers are transparent
// to a mark, so reading a marked residual would let "not refused" stand for
// "proven"; each requires the marks decided first, and says so with this
// (hazard-2026-10-02).
func Undecided(what string, t *core.Term) error {
	if !hasRequireMarks(t) {
		return nil
	}
	return fmt.Errorf("%s: the residual carries a contract obligation nothing has decided (ADR 0028). "+
		"Decide its marks first: ir.DecideMarks, which ir.Entry and every FromResidual call, or "+
		"emit.DischargeRequires", what)
}

// unionMembers splits a finite union of ranges, `int a b|int c d`, into its
// members, each a range (emit/wherebounds.go). A set that is one range is no
// union.
func unionMembers(ty string) ([]string, bool) {
	if !strings.Contains(ty, "|") {
		return nil, false
	}
	return strings.Split(ty, "|"), true
}

// projected is the leaf (#get l r) reads where r is seen: a record value's
// component, or leaf l of an `_In_` struct's reference (#ref "C" leaves…), its
// leaves in the record's canonical order (llvm.md §6b).
func (r *refiner) projected(s *core.Term) (*core.Term, bool) {
	if s.Kind != core.KApp || len(s.Kids) != 3 || s.Kids[0].Kind != core.KName || s.Kids[0].Name != core.GetName ||
		s.Kids[1].Kind != core.KStr {
		return nil, false
	}
	l, v := s.Kids[1].Str, s.Kids[2]
	if c, ok := r.projected(v); ok {
		v = c
	}
	// AN `inout` STRUCT'S REFERENCE, let-bound before the call (ADR 0164): its
	// leaves are the ones written into it
	if v.Kind == core.KName && !PlantRefUnresolved {
		if t, ok := r.refTerms[v.Name]; ok {
			v = t
		}
	}
	if v.Kind != core.KApp || len(v.Kids) < 2 || v.Kids[0].Kind != core.KName {
		return nil, false
	}
	switch {
	case v.Kids[0].Name == core.RecName && v.Kids[1].Kind == core.KStr:
		for i, m := range strings.Fields(v.Kids[1].Str) {
			if m == l && 2+i < len(v.Kids) {
				return v.Kids[2+i], true
			}
		}
	case v.Kids[0].Name == core.RefName && v.Kids[1].Kind == core.KStr:
		_, rec, ok := r.tgt.CStruct(v.Kids[1].Str)
		if !ok {
			return nil, false
		}
		if j, ok := core.LeafIndex(rec, l); ok && 2+j < len(v.Kids) {
			return v.Kids[2+j], true
		}
	}
	return nil, false
}

// ClaimFormulaDef labels a definition's own claim decided as a formula: an
// `ensure` that is no constant bounds on the result (ADR 0145, stage 2).
const ClaimFormulaDef = "the definition's claim"

// DecideClaim decides a definition's `ensure` that is no constant bounds on its
// result, as 𝒪's sequent for a λ (spec/abstract.md §7): Γ₀ ⊢ ψ[body/result], Γ₀
// the parameters' sets and its `where`. It is a where-mark on the body, decided
// by the refinement layer with every fact in scope, a formula by the logic's
// procedures. The result's range, if declared, stays the interval route's.
func DecideClaim(tg *Target, name string, sig *core.Sig, nf *core.Term) error {
	return decideClaim(tg, name, sig, nf, false)
}

// DecideRangeClaim decides a postcondition of constant bounds, the result's
// range among them, by the logic: the route for a claim the intervals do not
// establish. The intervals are a non-relational domain, so the join of a
// body's results forgets how they relate to the parameters: Bloch's midpoint
// `lo + (hi - lo) / 2` under `lo <= hi` is in [lo, hi] ⊆ S₆₄, which is
// lo ≤ lo + ⌊(hi − lo)/2⌋ ≤ hi, a Presburger sentence (q = ⌊d/2⌋ is
// 2q ≤ d ≤ 2q + 1), while the intervals give its value [−2⁶³, 2⁶⁴ − 2].
// The logic decides Presburger arithmetic exactly (Cooper's elimination, the
// Omega test), so the route is sound, and complete for what it reads; what it
// does not read, it refuses, and the intervals' refusal stands.
func DecideRangeClaim(tg *Target, name string, sig *core.Sig, nf *core.Term) error {
	if sig == nil || sig.Ensures == nil || PlantRangeClaimUnread {
		return fmt.Errorf("no claim the logic reads")
	}
	s := *sig
	s.ResultRange = nil // Stated is then the whole postcondition
	if !arithClaim(s.Ensures) {
		return fmt.Errorf("%s is not a claim the logic reads", core.ShowTerm(s.Ensures))
	}
	return decideClaim(tg, name, &s, nf, true)
}

// PlantRangeClaimUnread leaves a range claim the intervals do not establish
// refused, as before: Bloch's midpoint is then refused on every target
// (TestBlochsMidpointIsProven), so the witness can fail.
var PlantRangeClaimUnread bool

func decideClaim(tg *Target, name string, sig *core.Sig, nf *core.Term, bounds bool) error {
	if sig == nil {
		return nil
	}
	arrows := len(core.PureArrows(sig)) > 0 && !PlantArrowBodyPerInstance
	var st *core.Term
	if sig.Ensures != nil {
		st = sig.Stated()
	}
	// constant bounds are the interval route's, except over a pure arrow: its
	// caller then hands the route the result's range alone, and a value that
	// applies c is the logic's (an `ensure r > 0` over c(d, a) was decided by
	// nothing, and a false one compiled)
	if st != nil && (!arrows || PlantArrowBoundsToIntervals) {
		if _, _, ok := EnsuresBounds(tg, st); ok && !core.HasFormula(st) && !bounds {
			st = nil
		}
	}
	if st == nil && !arrows {
		return nil
	}
	body, params := nf, []string(nil)
	if nf.Kind == core.KFn {
		body, params = nf.Body(), nf.Params
	}
	// THE CLAIM AT EACH TAIL of the body (ADR 0145 stage 3): ψ[v/result] where
	// each value v is given, a loop's exits among them, so a loop's invariant
	// and its exit's guard are in scope where the claim is decided; Γ₀'s
	// `where` a premise of each, φ ⇒ ψ[v/result], read exactly by the logic
	mark := body // a pure arrow's body alone: its own claims, decided once
	var unread error
	if st != nil {
		comps := resultComponents(st)
		mark = mapTails(body, func(v *core.Term) *core.Term {
			at := map[string]*core.Term{core.ResultName: v}
			if comps == 0 && len(sig.Results) < 2 && !PlantLentResultWhole {
				// ONE RESULT BESIDE THE BUFFERS LENT is the last of the tuple S makes
				// of them: the claim is of it, and not of the tuple
				lent := 0
				for _, p := range sig.Params {
					if core.IsBuffer(p.Type) {
						lent++
					}
				}
				if vs, ok := tailComponents(v, false); ok && lent > 0 && len(vs) == lent+1 {
					at[core.ResultName] = vs[lent]
				}
			}
			// A BUFFER LENT IS b′ AFTER THE CALL (ADR 0066 item 7), the component S hands
			// it back as, the first ones of the tuple, or the value itself where it is all
			// there is
			if lent := lentNames(sig); len(lent) > 0 && mentionsPrimed(st, lent) {
				vs, ok := tailComponents(v, false)
				if !ok && len(lent) == 1 && len(sig.Results) < 2 && (sig.Result == "" || sig.Result == core.UnitType) {
					vs, ok = []*core.Term{v}, true
				}
				if !ok || len(vs) < len(lent) {
					unread = fmt.Errorf("%s: its `ensure` says what a buffer it is lent is after it, and a value its body "+
						"gives, %s, hands none back that the claim can be read of", core.ShowName(name), core.ShowTerm(v))
				} else {
					for j, b := range lent {
						at[b+"'"] = vs[j]
						if PlantPrimedComponentShifted {
							at[b+"'"] = vs[len(lent)-1-j]
						}
					}
				}
			}
			if comps > 0 {
				// A COMPONENT OF A PRODUCT is its projection at each tail, which
				// is a tuple: the buffers a definition lends are handed back
				// first (S), and its results follow
				// the product written, or its sums and records each their parts
				n, lent := len(sig.Results), 0
				for _, p := range sig.Params {
					if core.IsBuffer(p.Type) {
						lent++
					}
				}
				fits := func(vs []*core.Term) bool { return len(vs) == n || len(vs) == lent+n }
				vs, ok := tailComponents(v, false)
				if !fits(vs) {
					vs, ok = tailComponents(v, true)
				}
				if !ok || !fits(vs) || comps > n {
					unread = fmt.Errorf("%s: its `ensure` names a component of its result, and a value its body gives, %s, is "+
						"no tuple the claim can be read of", core.ShowName(name), core.ShowTerm(v))
				} else {
					for j, c := range vs[len(vs)-n:] {
						at[core.ResultComponent(j)] = c
					}
				}
			}
			cond := core.Rename2(st, at)
			if sig.Where != nil {
				cond = &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name(core.ImpliesName), sig.Where, cond}}
			}
			cond = tg.withConstants(cond)
			return &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name(core.RequireWhereName), core.Str(ClaimFormulaDef), cond, v}}
		})
	}
	if unread != nil {
		return unread
	}
	t := mark
	if params != nil {
		t = core.Fn(params, mark)
	}
	_, err := DischargeRequires(nil, tg, name, sig, t, nil)
	return err
}

// withConstants is a claim's formula with each integer constant of the program its value: a name whose
// definition is a literal, folded in a body by δ and read in a formula by name, so `r[cap - 1] == 0` was an
// index nothing knew.
func (tg *Target) withConstants(t *core.Term) *core.Term {
	m, ok := tg.Cache().Load(constantsKey{})
	if !ok || PlantClaimConstantByName {
		return t
	}
	return core.Rename2(t, m.(map[string]*core.Term))
}

// constantsKey keys the program's integer constants on its target (Env).
type constantsKey struct{}

// PlantClaimConstantByName reads a constant in a claim by its name, as before (TestAClaimReadsItsConstants).
var PlantClaimConstantByName bool

// PlantPrimedComponentShifted takes one lent buffer's value after the call for another's
// (TestALentBuffersEnsure).
var PlantPrimedComponentShifted bool

// lentNames are the buffers a definition is lent, in order.
func lentNames(sig *core.Sig) []string {
	var out []string
	for _, p := range sig.Params {
		if core.IsBuffer(p.Type) {
			out = append(out, p.Name)
		}
	}
	return out
}

// mentionsPrimed says t names one of xs after the call.
func mentionsPrimed(t *core.Term, xs []string) bool {
	if t == nil {
		return false
	}
	if t.Kind == core.KName {
		for _, x := range xs {
			if t.Name == x+"'" {
				return true
			}
		}
	}
	for _, k := range t.Kids {
		if mentionsPrimed(k, xs) {
			return true
		}
	}
	return false
}

// PlantLentResultWhole reads a claim on the one result of a definition lent a buffer as of
// the tuple the state translation makes, the buffer first (TestAnEnsureIsItsCallersFact).
var PlantLentResultWhole bool

// DecideComponentSet decides component j's declared set by the logic, as
// DecideRangeClaim decides a result's.
func DecideComponentSet(tg *Target, name string, sig *core.Sig, nf *core.Term, j int, lo, hi *big.Int) error {
	if !lo.IsInt64() || !hi.IsInt64() {
		return fmt.Errorf("no claim the logic reads")
	}
	r := core.Name(core.ResultComponent(j))
	s := *sig
	s.Ensures = core.App(core.Name("if"), core.App(core.Name("<="), core.Int(lo.Int64()), r),
		core.App(core.Name("<="), r, core.Int(hi.Int64())), core.Bool(false))
	return DecideRangeClaim(tg, name, &s, nf)
}

// DecideElements decides by the logic that the elements of a result, component j of
// several, lie in [lo, hi]: ∀ k ∈ 0..len(r) − 1 : lo <= r(k) <= hi (ADR 0170).
func DecideElements(tg *Target, name string, sig *core.Sig, nf *core.Term, j int, lo, hi *big.Int) error {
	if j < 0 || lo != nil && !lo.IsInt64() || hi != nil && !hi.IsInt64() {
		return fmt.Errorf("no claim the logic reads")
	}
	r := core.Name(core.ResultName)
	if len(sig.Results) > 1 {
		r = core.Name(core.ResultComponent(j))
	}
	s := *sig
	s.Ensures = elementsIn(r, lo, hi)
	return DecideClaim(tg, name, &s, nf)
}

// resultComponents is one past the highest component of its result a claim names.
func resultComponents(t *core.Term) int {
	if t == nil {
		return 0
	}
	n := 0
	if t.Kind == core.KName && strings.HasPrefix(t.Name, core.ResultName+"#") {
		if j, err := strconv.Atoi(strings.TrimPrefix(t.Name, core.ResultName+"#")); err == nil {
			n = j + 1
		}
	}
	for _, k := range t.Kids {
		n = max(n, resultComponents(k))
	}
	return n
}

// tailComponents is the components of a tuple, λk. k v⃗,
// and where flat the components of each component that is one.
func tailComponents(t *core.Term, flat bool) ([]*core.Term, bool) {
	if t == nil || t.Kind != core.KFn || len(t.Params) != 1 {
		return nil, false
	}
	// a tuple's binder, renamed apart where one is inside another
	if b := t.Closed(); b.Kind != core.KApp || len(b.Kids) < 3 || b.Kids[0].Kind != core.KBound || b.Kids[0].Depth != 0 {
		return nil, false
	}
	var out []*core.Term
	for _, a := range t.Body().Args() {
		if vs, ok := tailComponents(a, true); ok && flat {
			out = append(out, vs...)
		} else {
			out = append(out, a)
		}
	}
	return out, true
}

// PlantArrowBoundsToIntervals leaves a pure arrow's constant-bound `ensure` to
// the interval route, which its caller then never hands it: the three-point
// cycle's false `ensure r > 0` compiles (TestAComparatorIsAPureArrow).
var PlantArrowBoundsToIntervals bool

// PlantArrowBodyPerInstance decides a pure arrow's definition only where it
// states an `ensure`, as before: one stating none is then decided by nothing,
// its instances carrying its claims proven, and a false invariant in it is
// accepted (TestAPureArrowsDefinitionWithNoEnsureIsDecided).
var PlantArrowBodyPerInstance bool

// FormulaClaim reports an `ensure` the interval route does not decide, which
// DecideClaim does: a formula, or a relation to the parameters.
func FormulaClaim(tg *Target, sig *core.Sig) bool {
	// A DEFINITION OVER A PURE ARROW IS PROVEN ONCE (ADR 0177 item 1):
	// its body's claims are decided here, for every c the `where` admits, and
	// its instances carry them proven, so the logic decides it whatever it
	// states of its result
	if sig != nil && len(core.PureArrows(sig)) > 0 && !PlantArrowBodyPerInstance {
		return true
	}
	if sig == nil || sig.Ensures == nil {
		return false
	}
	st := sig.Stated()
	if st == nil {
		return false
	}
	if _, _, ok := EnsuresBounds(tg, st); ok && !core.HasFormula(st) {
		return false
	}
	// THE LOGIC'S CLAIMS: a formula, or arithmetic relating the result to the
	// parameters. A predicate with its own decision, utf8_valid or nulfree on
	// a string (ADR 0091, 0112), is not a claim this route reads.
	return arithClaim(st)
}

// arithClaim reports a claim built only from comparisons of integer terms,
// Boolean constants and names, the connectives (`if`, the logic's formers):
// every atom is one the translation reads (emit/formula.go).
func arithClaim(t *core.Term) bool {
	switch t.Kind {
	case core.KBool, core.KName:
		return true
	case core.KApp:
	default:
		return false
	}
	op := t.Op()
	if op.Kind != core.KName {
		return false
	}
	args := t.Args()
	switch {
	case (op.Name == core.ForallName || op.Name == core.ExistsName) && len(args) == 2 && args[1].Kind == core.KFn:
		return arithClaim(args[1].Closed())
	case op.Name == core.ImpliesName || op.Name == core.IffName || isOp(op.Name, "if"):
		for _, a := range args {
			if !arithClaim(a) {
				return false
			}
		}
		return true
	case cmpOp(op.Name) != "":
		return true
	}
	return false
}

// mapTails is t with each tail value v replaced by leaf(v): through a
// conditional's branches, a let's and a continuation's body, a mark's value,
// and a loop's exits (its `again`s are no tails). A λ's body is opened at its
// own names and closed again, the binders named apart (ADR 0036).
func mapTails(t *core.Term, leaf func(*core.Term) *core.Term) *core.Term {
	if t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName {
		n, args := t.Kids[0].Name, t.Kids[1:]
		switch {
		case isOp(n, "if") && len(args) == 3:
			return core.App(t.Kids[0], args[0], mapTails(args[1], leaf), mapTails(args[2], leaf))
		case (isOp(n, "let") || n == "let") && len(args) == 2 && args[1].Kind == core.KFn:
			return core.App(t.Kids[0], args[0], core.Fn(args[1].Params, mapTails(args[1].Body(), leaf)))
		case n == core.RequireWhereName && len(args) == 3:
			return core.App(t.Kids[0], args[0], args[1], mapTails(args[2], leaf))
		case n == "loop" && len(args) >= 1 && args[0].Kind == core.KFn:
			kids := append([]*core.Term{t.Kids[0], core.Fn(args[0].Params, loopTails(args[0].Body(), leaf))}, args[1:]...)
			return &core.Term{Kind: core.KApp, Kids: kids}
		case n == "again":
			return t
		case n == "build" && len(args) == 2 && args[1].Kind == core.KFn && !PlantBuildTailsOpaque:
			// A BUFFER'S SCOPE is its body's value, the buffer frozen (ADR 0031),
			// and freezing changes no element: its tails are its body's, so a
			// claim on a table a loop fills is decided at the loop's exits, its
			// invariant in scope
			return core.App(t.Kids[0], args[0], core.Fn(args[1].Params, mapTails(args[1].Body(), leaf)))
		case n == core.AscribeName && len(args) == 2 && args[0].Kind == core.KStr:
			// (the S e) is e's value, its claim decided apart (desugar.go), so
			// its tails are e's: a result wrapped by its set above the word
			// (AscribeWide) has its claim at its loop's exits
			return core.App(t.Kids[0], args[0], mapTails(args[1], leaf))
		}
	}
	// a continuation, ((p a…) (fn (x̄) b)), or a let as a redex, ((fn (x) b) e)
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[1].Kind == core.KFn && t.Kids[0].Kind == core.KApp {
		return core.App(t.Kids[0], core.Fn(t.Kids[1].Params, mapTails(t.Kids[1].Body(), leaf)))
	}
	if t.Kind == core.KApp && len(t.Kids) >= 1 && t.Kids[0].Kind == core.KFn && len(t.Kids[0].Params) == len(t.Kids)-1 {
		kids := append([]*core.Term{core.Fn(t.Kids[0].Params, mapTails(t.Kids[0].Body(), leaf))}, t.Kids[1:]...)
		return &core.Term{Kind: core.KApp, Kids: kids}
	}
	return leaf(t)
}

// PlantBuildTailsOpaque leaves a buffer's scope a value, as before: a claim on
// the table a loop fills is decided on the whole scope's term, and the prefix
// maximum's `ensure` is refused (TestABuffersInvariantIsItsVersionAtTheHead).
var PlantBuildTailsOpaque bool

// loopTails maps a loop body's tails, its `again`s left as they are.
func loopTails(t *core.Term, leaf func(*core.Term) *core.Term) *core.Term {
	return mapTails(t, leaf)
}

// PlantObligationLinearOnly decides a `where` at a call by the linear fragment
// alone, as before: an obligation whose constants pass int64 is then refused,
// `mid(bot + n, top - n)` at S₆₄'s ends (TestAnObligationPastInt64IsDecided).
var PlantObligationLinearOnly bool

// literalWhy is why a homomorphism's claim is false of a literal, or "".
func literalWhy(s *core.Term, pred string) string {
	switch {
	case pred == "nonempty" && s.Kind == core.KStr && s.Str == "":
		return "the string is empty"
	case pred == "nulfree" && s.Kind == core.KStr && strings.ContainsRune(s.Str, 0):
		return fmt.Sprintf("%s holds U+0000 after %d byte(s), and a C string ends at its first NUL (ADR 0091)",
			core.ShowTerm(s), strings.IndexRune(s.Str, 0))
	}
	return ""
}

// falseOfLiterals is literalWhy of cond's first conjunct that is false.
func falseOfLiterals(cond *core.Term) string {
	if cond == nil {
		return ""
	}
	for _, c := range conjuncts(cond) {
		for _, pred := range []string{"nonempty", "nulfree"} {
			if s, ok := strPredArg(c, pred); ok {
				if w := literalWhy(s, pred); w != "" {
					return w
				}
			}
		}
	}
	return ""
}

// literalFalse is why a conjunct of cond is false on a literal, or "": an
// empty string where λ is required, a NUL where ¬ν is (ADR 0091, 0163); the
// literal the argument is, or one of the literal table entries it is read
// from (strChoices).
func (r *refiner) literalFalse(cond *core.Term) (string, bool) {
	why := literalWhy
	for _, c := range conjuncts(cond) {
		for _, pred := range []string{"nonempty", "nulfree"} {
			s, ok := strPredArg(c, pred)
			if !ok {
				continue
			}
			if w := why(s, pred); w != "" {
				return w, false
			}
			if s.Kind != core.KName {
				continue
			}
			for _, e := range r.strChoices[s.Name] {
				if w := why(e, pred); w != "" {
					return fmt.Sprintf("%s is read from a literal table, one of whose entries is %s: %s",
						core.ShowTerm(s), core.ShowTerm(e), w), true
				}
			}
		}
	}
	return "", false
}

// PlantRefUnresolved leaves a projection of an `inout` struct's reference
// unresolved: ShellExecuteExA's `where nulfree(e.lpFile)` is then undecided.
var PlantRefUnresolved bool

// PlantParamSetNoPremise decides a definition's marks without its table parameters' sets: one with an `ensure` that calls another with
// its own table is refused (TestTinyRetroPadsTitle).
var PlantParamSetNoPremise bool

// PlantNumeralOpaque knows nothing of an integer's numeral: a window's text with a number in it is refused
// (TestTinyRetroPadsStatusLine).
var PlantNumeralOpaque bool
