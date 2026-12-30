package emit

import (
	"fmt"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// WHO MAY ASK FOR ARBITRARY PRECISION (ADR 0019, 0034, 0079): a program whose declared set is above the word, or that names an operation of the rung. Which values are held there is the least fixed point of supply and demand, on the IR (ir/big.go).

var bigOpNames = map[string]bool{
	"big+": true, "big-": true, "big*": true, "big/": true, "big%": true,
	"big<": true, "big<=": true, "big>": true, "big>=": true, "big=": true,
	"big-of": true, "big-of-small": true, "decimal": true, "big-word": true, "big-unsigned": true, "big-box": true, "big-of-u64": true,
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
	if _, ok := tgt.Prims.Get(fit); !ok {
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

// KeepSortAscriptions is the residual the type checker reads: ranges erased as
