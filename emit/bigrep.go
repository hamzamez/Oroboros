package emit

import (
	"fmt"
	"strings"

	"oroboros/core"
)

// ARBITRARY PRECISION, SELECTED — ADR 0019's THIRD ESCAPE.
//
// ADR 0019 says an integer operation the compiler cannot prove stays inside the
// portable window is a compile error, cleared by saying one of three things:
// narrow the range, ask for the trap, or DECLARE A RANGE ABOVE THE WINDOW,
// which promotes that value to arbitrary precision. The refusal in bounded.go
// has been offering that third escape in its own error message since the day it
// was written, and nothing implemented it. This is it.
//
// ═══ WHAT IS DECIDED HERE
//
// A representation, out of a two-point lattice `word ⊑ big` with `big`
// absorbing — precision-by-declaration.md's own proposal, and the reason it
// argued the interval domain does NOT have to go arbitrary-precision: an
// operation on a value that is already exact cannot overflow, so the analysis is
// never asked about it. `emit/interval.go`'s `int64` arithmetic is untouched.
//
// The soundness rule is one line: an operation is an error only if EVERY operand
// is word-represented and its result cannot be proven to fit. A big operation is
// therefore not an operation the window accounting sees at all, which is why
// this needed no change to `record`, to `Unbounded`, or to the report — a big
// primitive's declared result is `big`, `transfer` already returns "not
// checkable" for a result that is not `int`, and the operation simply is not
// counted.
//
// ═══ WHY IT MUST BE BIDIRECTIONAL, WITH FACTORIAL AS THE WITNESS
//
// precision-by-declaration.md named this and it is the whole difficulty:
//
//	(sig fact ((n (int 0 30))) (int 0 (pow 2 110)))
//
// every INPUT is small and the accumulator reaches 30! ≈ 2.65×10³². Nothing
// flowing forward makes `acc` big; the pressure comes from the declared RESULT.
// A forward-only solver passes the entire current corpus and fails on the first
// factorial.
//
// So a name is big if it is in the least set B closed under three rules:
//
//	(S) SUPPLY      — some expression assigned to it is big.
//	(D) DEMAND      — it is returned where a big result is declared, or it is
//	                  assigned to a loop variable that is already big.
//	(P) PRESSURE    — a big operation reads it AND it is not provably inside
//	                  the window.
//
// (S) and (D) are the two directions. (P) is the one that is easy to get wrong
// in either direction, and the gate is exactly right: in `fact`, the counter `i`
// is read by the big multiply and IS provably 1..31, so it stays a machine word
// and is widened at the call — which is what keeps a bignum loop from having a
// bignum loop counter. In `power`, `x` is read by the big multiply and its own
// `(* x x)` is unbounded, so it is promoted, which is the only way that program
// can be right.
//
// The system is monotone over a finite lattice, so the least fixed point is
// reached by iteration and the iteration terminates. Promoting too much costs
// speed; promoting too little is caught by the existing refusal. That is the
// same safety direction as the interval analysis's γ-soundness — containment,
// never tightness — and it is chosen for the same reason.
//
// ═══ WIDENING IS THE ONLY IMPLICIT CONVERSION
//
// `int ⊆ big`, so a word value may be widened where a bignum is wanted and this
// pass inserts `big-of` to do it. The other direction is REFUSED, and that
// refusal is unbounded-rung.md §3 — the promotion is a widening rather than a
// refinement, so it is where a programmer finds out a value became a bignum.
// `core.ValueType` returning `big` is what makes the type checker say so.

var bigOpNames = map[string]bool{
	"big+": true, "big-": true, "big*": true, "big/": true, "big%": true,
	"big<": true, "big<=": true, "big>": true, "big>=": true, "big=": true,
	"big-of": true, "big-of-small": true, "decimal": true, "big-word": true, "big-box": true, "big-of-u64": true,
	"big%-small": true,
	"big&":       true, "big|": true, "big⊕": true, "big~": true, "big<<": true, "big>>": true, "big-mod": true,
}

func isBigOp(name string) bool { return bigOpNames[name] }

// DeclaresBig reports whether a signature mentions a range above the portable
// window, which is the only way a program can ask for arbitrary precision —
// ADR 0019's blast-radius argument, that every source of `big` is a declaration
// somebody wrote.
func DeclaresBig(w core.Word, sig *core.Sig) bool {
	if sig == nil {
		return false
	}
	if w.ValueType(heldSet(sig.Result)) == core.BigType {
		return true
	}
	for _, r := range sig.Results {
		if w.ValueType(heldSet(r)) == core.BigType {
			return true
		}
	}
	for _, sp := range sig.Params {
		if w.ValueType(heldSet(sp.Type)) == core.BigType {
			return true
		}
	}
	return false
}

// heldSet is the set a declared type's integers are in: a table's, its elements' (ADR 0189).
func heldSet(ty string) string {
	if e, ok := strings.CutPrefix(ty, "array "); ok {
		return e
	}
	return ty
}

// MentionsBig reports whether a residual names an arbitrary-precision primitive
// itself, which is the second way a program can ask.
//
// It is not a convenience. Reduction inlines every non-exported call, so a
// helper's declared big result is gone before this pass runs — the same
// structural limit refinements.md §6b records for a `where` and
// indexnarrow-2026-08-27 records for a narrowed parameter. What survives
// inlining is the BOUNDARY, and for a bignum the boundary is `decimal`: a value
// past 2^53 cannot be printed as an `int` on any of the four hosts, so the one
// place a whole program must name arbitrary precision is exactly the one place
// the demand can be read off the residual.
func MentionsBig(w core.Word, t *core.Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == core.KName && isBigOp(t.Name) {
		return true
	}
	// AND AN ASCRIPTION IS THE SECOND WAY, which is the whole point of it: a
	// declaration reduction inlined away is a demand the residual still carries.
	if t.Kind == core.KApp && t.Op().Kind == core.KName &&
		t.Op().Name == core.AscribeName && ascribedBig(w, t.Args()) {
		return true
	}
	for _, k := range t.Kids {
		if MentionsBig(w, k) {
			return true
		}
	}
	return false
}

// ═══ THE DECLARED BOUND, ENFORCED ON THE HOST'S OWN BIGNUM
//
// A range is SEMANTICS: `(int 0 (pow 2 1300))` says the value is a mathematical
// integer in that interval, which is a fact about the program and true on every
// target. Which storage a target picks for it is `BigRepr`'s business.
//
// But then the two representations have to enforce the same thing. The limb
// rung traps when a value passes its bound, because a fixed width has no choice
// — it would otherwise truncate. The host's bignum is exact whatever the
// declaration says, so left alone it would silently ACCEPT what the limb rung
// refuses, and `(big-repr host)` would stop being a change of storage and
// become a change of ANSWER. That is ADR 0009's rule at the representation
// boundary, and it is the one thing this project refuses.
//
// So every operation that can GROW a value is wrapped. `big-of` is not, and
// that is a proof rather than an omission: a range reaches this rung only by
// being above the portable window, so the bound is at least 54 bits, and a
// machine word is under 2^53 — widening one can never exceed it. Comparisons
// and `decimal` produce no big value at all.
//
// The cost is one `BitLen` per operation and it is paid only by a program that
// declares a bound. The SIGN is part of the set (ADR 0029): `big-fit` enforces
// [0, 2ᵏ) and `big-fit-signed` (−2ᵏ, 2ᵏ), the one set of the whole program, and
// each host's template makes its own check say exactly that. A program declaring `(int 0 +inf)` has nothing to check,
// which is the honest difference between the two declarations and the reason
// they are two.
var bigGrows = map[string]bool{
	"big+": true, "big-": true, "big*": true, "big/": true, "big%": true,
	"big+!": true, "big-!": true, "big*!": true, "big/!": true, "big%!": true,
}

func fitBig(tgt *Target, t *core.Term, bits int, signed bool) (*core.Term, error) {
	if bits == 0 {
		return t, nil // `(int 0 +inf)` — no bound was declared, so none is enforced
	}
	fit := "big-fit"
	if signed {
		fit = "big-fit-signed"
	}
	if _, ok := tgt.Prims[fit]; !ok {
		return nil, fmt.Errorf("this program declares a range above the portable "+
			"window with a FINITE bound, and target %s stores that in its own "+
			"arbitrary-precision integer but declares no `%s` to enforce the "+
			"bound.\n"+
			"  A bound the target cannot check is a declaration that means one\n"+
			"  thing here and another on the fixed-limb rung, so it is refused\n"+
			"  rather than dropped. Declare `%s`, or `repr big limbs`.",
			tgt.Name, core.ShowName(fit), core.ShowName(fit))
	}
	return fitWalk(t, fit, bits), nil
}

func fitWalk(t *core.Term, fit string, bits int) *core.Term {
	if t == nil {
		return nil
	}
	if t.Kind == core.KFn {
		// Rebuilt closed: the binders are de Bruijn indices and the wrap
		// introduces no free names, so nothing can capture.
		return core.FnClosed(t.Params, fitWalk(t.Closed(), fit, bits))
	}
	if t.Kind != core.KApp {
		return t
	}
	kids := make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = fitWalk(k, fit, bits)
	}
	out := &core.Term{Kind: core.KApp, Kids: kids}
	if op := out.Op(); op.Kind == core.KName && bigGrows[op.Name] {
		return core.App(core.Name(fit), out, core.Int(int64(bits)))
	}
	return out
}

// ascribedBig reads the range an ascription carries and reports whether it is
// wider than the portable window.
//
// The payload is a STRING — the canonical spelling `TypeName` already produces
// for a signature — so this is the same `ExceedsWindow` every other consumer of
// a declared range uses. There is no second notion of a type here.
func ascribedBig(w core.Word, args []*core.Term) bool {
	return len(args) == 2 && args[0] != nil && args[0].Kind == core.KStr &&
		w.ValueType(args[0].Str) == core.BigType // above the word, ℤ included
}

// eraseAscriptions removes every `(the T e)`, leaving `e`.
//
// A lambda is rebuilt CLOSED: its binders are de Bruijn indices and this
// introduces no free name, so nothing can capture — the same reason `fitWalk`
// and the limb rewrite may descend into one without opening it.
func eraseAscriptions(t *core.Term) *core.Term {
	if t == nil {
		return nil
	}
	if t.Kind == core.KFn {
		return core.FnClosed(t.Params, eraseAscriptions(t.Closed()))
	}
	if t.Kind != core.KApp {
		return t
	}
	if op := t.Op(); op.Kind == core.KName && op.Name == core.AscribeName &&
		len(t.Args()) == 2 {
		return eraseAscriptions(t.Args()[1])
	}
	kids := make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = eraseAscriptions(k)
	}
	return &core.Term{Kind: core.KApp, Kids: kids}
}

// BigPlan is how one residual takes the rung above the word: not at all, on
// the host's bignum, chosen on the IR (ir.SelectBig, ADR 0033), or on fixed
// limbs, which PromoteBig still selects on the term. Bits and Signed are the
// program's one set (ADR 0029); Bits 0 enforces nothing.
type BigPlan struct {
	Host, Limbs bool
	// Var is K(ℕ*), numerals of any length (ADR 0099): an unbounded set on a
	// target with no bignum.
	Var    bool
	Bits   int
	Signed bool
	// Inline are the instances this program inlines although they are
	// program functions elsewhere: a call whose arguments are not in its
	// parameters' sets is inlined, never refused (ADR 0102, P4).
	Inline map[string]bool
	// ResultsOnly is a plan asked for by a result declared `Int` alone (ADR
	// 0147 item 3): ℤ, so a yield its facts leave outside the word is held
	// exactly; ir.CheckClaim skips it, a claim in ℤ being one nothing fails.
	ResultsOnly bool
}

// ResultIsZ reports a signature with a result declared `Int`, ℤ.
func ResultIsZ(sig *core.Sig) bool {
	if sig == nil {
		return false
	}
	if sig.Result == "int" {
		return true
	}
	for _, r := range sig.Results {
		if r == "int" {
			return true
		}
	}
	return false
}

// Holds says the plan holds some value exactly, on any rung.
func (p BigPlan) Holds() bool { return p.Host || p.Limbs || p.Var }

// PlanBig decides the rung, with promoteBig's refusals: a signed program on
// limbs, and a finite bound the host's bignum cannot enforce.
func PlanBig(tgt *Target, sig *core.Sig, t *core.Term, all ...*core.Sig) (BigPlan, error) {
	sigs := append([]*core.Sig{sig}, all...)
	limbs, _, bits := BigRepr(tgt, sigs...)
	_, signed, bounded := BigHull(tgt.Word, sigs...)
	if !limbs && !tgt.HasBig() {
		// AN UNBOUNDED SET ON A TARGET WITH NO BIGNUM is K(ℕ*) (ADR 0099):
		// no finite carrier holds it, so its numerals are of any length. A
		// program that holds nothing exactly keeps the empty plan.
		if !bounded && (DeclaresBig(tgt.Word, sig) || MentionsBig(tgt.Word, t)) {
			return BigPlan{Var: true, Signed: true}, nil
		}
		return BigPlan{}, nil
	}
	if bits == 0 && !DeclaresBig(tgt.Word, sig) && !MentionsBig(tgt.Word, t) {
		if tgt.HasBig() && !limbs && ResultIsZ(sig) && !PlantEntryIntIsTheWord {
			return BigPlan{Host: true, ResultsOnly: true}, nil
		}
		return BigPlan{}, nil
	}
	if limbs {
		// BigRepr keeps a signed program on limbs only when the target has no
		// bignum to take it to, and there it is Z(V_n), the group completion
		// over the magnitudes (ADR 0098, amending ADR 0029 decision 4).
		return BigPlan{Limbs: true, Bits: bits, Signed: signed}, nil
	}
	if bits > 0 {
		if _, err := fitBig(tgt, nil, bits, signed); err != nil {
			return BigPlan{}, err
		}
	}
	return BigPlan{Host: true, Bits: bits, Signed: signed}, nil
}

// EraseAscriptions removes every `(the T e)`, leaving e.
func EraseAscriptions(t *core.Term) *core.Term { return eraseAscriptions(t) }

// EraseAscriptionsButClaims is EraseAscriptions keeping a range within the word:
// a binder's claim, `b ∈ S = e`, the only source of one (AscribeWide writes ranges
// above the word, scope.go a buffer's sort), and PROVEN by the time this runs,
// since its mark is an obligation ir.DecideMarks decides or refuses
// (desugar.go). So the IR may read it as the value's set: ρ from a proven set
// (ADR 0049), which the IR's own intervals cannot derive when the proof is
// relational (ownbuf-2026-10-21). The IR erases it after deciding (ir.eraseThe).
func EraseAscriptionsButClaims(w core.Word, t *core.Term) *core.Term {
	if t == nil {
		return nil
	}
	if t.Kind == core.KFn {
		return core.FnClosed(t.Params, EraseAscriptionsButClaims(w, t.Closed()))
	}
	if t.Kind != core.KApp {
		return t
	}
	if op := t.Op(); op.Kind == core.KName && op.Name == core.AscribeName && len(t.Args()) == 2 {
		a := t.Args()
		if !claimInWord(w, a[0]) {
			return EraseAscriptionsButClaims(w, a[1])
		}
	}
	kids := make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = EraseAscriptionsButClaims(w, k)
	}
	return &core.Term{Kind: core.KApp, Kids: kids}
}

// claimInWord is whether an ascription's set is a range inside the word.
func claimInWord(w core.Word, set *core.Term) bool {
	if set.Kind != core.KStr {
		return false
	}
	lo, hi, isRange := core.IntRangeBig(set.Str)
	return isRange && lo.IsInt64() && hi.IsInt64() && w.Contains(lo, hi)
}

// PlantClaimErasedBesideZ erases a proven claim inside the word where the program
// holds an integer exactly, as before (TestAClaimIsAFactBesideZ).
var PlantClaimErasedBesideZ bool

// isTypingMark recognises a typing mark: a binder's, (#is "S" e body) (ADR
// 0137), or a call's, (#is "S" a body "def" "i") (ADR 0154), its body Kids[3].
func isTypingMark(t *core.Term) bool {
	return t != nil && t.Kind == core.KApp && (len(t.Kids) == 4 || len(t.Kids) == 6) &&
		t.Kids[0].Kind == core.KName && t.Kids[0].Name == core.TypingName
}

// TypingWheresAsMarks is t with each call's sort claim, the where-mark
// (#reqw "def" (#in "S" a "i") body) β put on its result (core.SortClaimName),
// made the typing mark (#is "S" a body "def" "i"): the claim is the type
// checker's, which no decider of a `where` reads (ADR 0154).
func TypingWheresAsMarks(t *core.Term) *core.Term {
	if t == nil || (t.Kind != core.KApp && t.Kind != core.KFn) {
		return t
	}
	if t.Kind == core.KFn {
		b := t.Closed()
		nb := TypingWheresAsMarks(b)
		if nb == b {
			return t
		}
		return core.FnClosed(t.Params, nb)
	}
	if core.IsRequireWhere(t) && core.IsSortClaim(t.Kids[2]) {
		c := t.Kids[2]
		body := TypingWheresAsMarks(t.Kids[3])
		// A TABLE'S ELEMENTS ARE OWED BESIDE ITS SORT (elemclaim.go): the
		// checker decides the sort, and the formula is decided by the IR and
		// the logic, with every other where-mark
		for _, phi := range ElementsClaims(c.Kids[1].Str, c.Kids[2]) {
			body = &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name(core.RequireWhereName), t.Kids[1], phi, body}}
		}
		if core.IsBuffer(c.Kids[1].Str) {
			return body
		}
		return &core.Term{Kind: core.KApp, Kids: []*core.Term{core.Name(core.TypingName), c.Kids[1], c.Kids[2],
			body, t.Kids[1], c.Kids[3]}}
	}
	var kids []*core.Term
	for i, k := range t.Kids {
		nk := TypingWheresAsMarks(k)
		if nk != k && kids == nil {
			kids = append([]*core.Term(nil), t.Kids...)
		}
		if kids != nil {
			kids[i] = nk
		}
	}
	if kids == nil {
		return t
	}
	return &core.Term{Kind: core.KApp, Kids: kids}
}

// HasTypingMarks says whether t holds a typing mark (core.TypingName, ADR 0137).
func HasTypingMarks(t *core.Term) bool {
	if t == nil {
		return false
	}
	if isTypingMark(t) {
		return true
	}
	for _, k := range t.Kids {
		if HasTypingMarks(k) {
			return true
		}
	}
	return false
}

// EraseTypingMarks is t with each typing mark replaced by its body, the value
// it is: what every pass after the type checker reads.
func EraseTypingMarks(t *core.Term) *core.Term {
	if t == nil || (t.Kind != core.KApp && t.Kind != core.KFn) {
		return t
	}
	if t.Kind == core.KFn {
		return core.FnClosed(t.Params, EraseTypingMarks(t.Closed()))
	}
	if isTypingMark(t) {
		return EraseTypingMarks(t.Kids[3])
	}
	kids := make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = EraseTypingMarks(k)
	}
	return &core.Term{Kind: core.KApp, Kids: kids}
}

// TypingMarksAsLets is t with each typing mark (#is S e body) read as what it
// claims, the binding (let (the S e) (fn (#_) body)) nothing reads, core.Fn moving body
// under the binder, so the type
// checker decides e against S where it was written (ADR 0137).
func TypingMarksAsLets(t *core.Term) *core.Term {
	if t == nil || (t.Kind != core.KApp && t.Kind != core.KFn) {
		return t
	}
	if t.Kind == core.KFn {
		return core.FnClosed(t.Params, TypingMarksAsLets(t.Closed()))
	}
	if len(t.Kids) == 6 && isTypingMark(t) {
		// A CALL'S CLAIM (ADR 0154), decided as the call's: in argument i of def.
		claim := core.App(core.Name(claimAtName), t.Kids[1], TypingMarksAsLets(t.Kids[2]), t.Kids[4], t.Kids[5])
		return core.App(core.Name("let"), claim, core.Fn([]string{"#_"}, TypingMarksAsLets(t.Kids[3])))
	}
	if isTypingMark(t) {
		claim := core.App(core.Name(core.AscribeName), t.Kids[1], TypingMarksAsLets(t.Kids[2]))
		return core.App(core.Name("let"), claim, core.Fn([]string{"#_"}, TypingMarksAsLets(t.Kids[3])))
	}
	kids := make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = TypingMarksAsLets(k)
	}
	return &core.Term{Kind: core.KApp, Kids: kids}
}

// AscribeParams is t, a definition's residual (fn (x̄) body), with each
// parameter's declared set ascribed at the body's head, (let (the S x) (fn (#_)
// body)): the type checker learns a parameter's type from its uses, and a
// typing mark may be a parameter's one use, so the header's set must be one
// of them (ADR 0137).
func AscribeParams(sig *core.Sig, t *core.Term) *core.Term {
	if sig == nil || t == nil || t.Kind != core.KFn || len(t.Params) != len(sig.Params) {
		return t
	}
	body := t.Closed()
	for i := len(sig.Params) - 1; i >= 0; i-- {
		ty := sig.Params[i].Type
		if ty == "" || ty == "any" {
			continue
		}
		body = core.App(core.Name("let"), core.App(core.Name(core.AscribeName), core.Str(ty), core.Bound(0, i)),
			core.Fn([]string{"#_"}, body))
	}
	return core.FnClosed(t.Params, body)
}

// KeepSortAscriptions is the residual the type checker reads: ranges erased as

// KeepSortAscriptions is the residual the type checker reads: ranges erased as
// EraseAscriptions and EraseWordAscriptions erase them, and a buffer's sort
// kept, `(the "buffer bool" b)`, which `(table n false)` writes (spec/local.md
// §1). The zero-filled buffer is build's core form, whose element is open; the
// ascription keeps the literal's sort a checked claim. It is read only by the
// checker, and every pass after it reads the residual with it erased.
func KeepSortAscriptions(w core.Word, big bool, t *core.Term) *core.Term {
	if t == nil {
		return nil
	}
	if t.Kind == core.KFn {
		return core.FnClosed(t.Params, KeepSortAscriptions(w, big, t.Closed()))
	}
	if t.Kind != core.KApp {
		return t
	}
	if op := t.Op(); op.Kind == core.KName && op.Name == core.AscribeName && len(t.Args()) == 2 {
		a := t.Args()
		sort := a[0].Kind == core.KStr && strings.HasPrefix(a[0].Str, "buffer ")
		if !sort && !(big && ascribedBig(w, a)) {
			return KeepSortAscriptions(w, big, a[1])
		}
	}
	kids := make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = KeepSortAscriptions(w, big, k)
	}
	return &core.Term{Kind: core.KApp, Kids: kids}
}

// EraseWordAscriptions removes every ascription but one above the word, which is
// a DEMAND the IR's selection reads (ir.SelectBig) and then erases, and A CLAIM
// INSIDE THE WORD, a proven fact (EraseAscriptionsButClaims) whatever else the
// program holds exactly. It was erased while a declared result was believed; a
// claim has been decided where it is written since ADR 0069, and a program that
// printed an integer, whose renderer is ℤ's, lost every one it had proven (the
// book's finding 152).
func EraseWordAscriptions(w core.Word, t *core.Term) *core.Term {
	if t == nil {
		return nil
	}
	if t.Kind == core.KFn {
		return core.FnClosed(t.Params, EraseWordAscriptions(w, t.Closed()))
	}
	if t.Kind != core.KApp {
		return t
	}
	if op := t.Op(); op.Kind == core.KName && op.Name == core.AscribeName &&
		len(t.Args()) == 2 && !ascribedBig(w, t.Args()) && (!claimInWord(w, t.Args()[0]) || PlantClaimErasedBesideZ) {
		return EraseWordAscriptions(w, t.Args()[1])
	}
	kids := make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = EraseWordAscriptions(w, k)
	}
	return &core.Term{Kind: core.KApp, Kids: kids}
}
