package core

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
)

// Reduction per core-0 §3: β on application of an abstraction, δ on unfolding a
// global definition, and a normal form parameterised by the target's primitive
// set P.
//
// β is call-by-need: it refuses to substitute where doing so would duplicate
// runtime work, and binds instead. The criterion came from measurement, not
// taste — see gauntlet/results/wordcount-2026-08-14.md:
//
//   - Duplicating a *pure* expression costs nothing; the host's CSE hoists it.
//     A duplicated a[i] compiled to byte-identical machine code.
//   - Duplicating an *allocating* expression costs 615x on Go and is quadratic,
//     because no host can hoist an allocation.
//
// Effects are handled by a side condition on β, specified in docs/spec/effects.md:
// an impure argument is never substituted, but normalised and let-bound at the
// application site, in argument order, whatever its occurrence count. The three
// clauses deny contraction, exchange and weakening respectively, which is what
// g5 §5 called the ordering discipline.

type Program struct {
	// keptCells are the cells a kept λ captures, by definition and name (kept.go).
	// hostCells are the cells whose address a host keeps, each with its C type
	// (core/keptstruct.go).
	hostCells map[string]string
	keptCells map[string]bool
	// products are the record views of definitions with several results (record.go).
	products map[string]bool
	Defs     map[string]*Term
	// Slots are the cells a λ at a callback's field captures, each its static
	// slot, by name, with its set (ADR 0133, core/slot.go).
	Slots map[string]string
	// Variadic are the variadic declarations whose calls the loader read as
	// variadic, by qualified name (spec/variadic.md §3). A target's Env refuses
	// a program that mentions a variadic declaration not in it: loaded without
	// the target's forms, a call's arguments were never read as the list.
	Variadic map[string]int
	// Cells are the declarations with cell parameters, by qualified name
	// (spec/local.md §5). A target's Env refuses a program that mentions one
	// not in it, as it does a variadic declaration.
	Cells map[string]CellDecl
	// ascribed is set once AscribeWide has run — see there.
	ascribed bool
	Order    []string // definition order, for stable diagnostics

	// Exports are the program's entry points, fully qualified, in declaration
	// order. A backend emits one function per export, named after it — which is
	// what replaced naming them by position (modules.md §1).
	Exports []string

	// Sigs are declared signatures, by fully qualified name. A signature is a
	// claim about a name that is checked against BOTH the library's definition
	// and any target's native implementation — which is the one job no host
	// compiler can do, since the two live on different targets.
	Sigs map[string]*Sig

	// Sums are the declared sum types, by name. A sum is Σ over a finite index
	// set, and its VALUES are ordinary products of a tag and a payload — so this
	// table is consulted for exhaustiveness and for signatures, and by nothing
	// in the reducer (sums-research.md, docs/spec/sums.md).
	Sums map[string]*Sum

	// TargetDefined are the names a library defines AND the target redefines in
	// `D_T`, so the build can say which one it used — `▷`, said out loud.
	TargetDefined []string

	// Unresolved are `use` paths that found no file on the search path. That is
	// not an error — it is how a target-provided module looks (modules.md §4) —
	// but it is also how a MISSPELLED path looks, and the two were
	// indistinguishable until the name failed to resolve much later.
	Unresolved []string
}

// Env is a program viewed through one target: which names reduce, and which are
// the irreducible floor.
type Env struct {
	// SumDecls are the program's variants, by key: a structured claim's shape (setclaim.go).
	SumDecls map[string]*Sum
	// tailDepth is how many binders mapTails has gone under.
	tailDepth int
	// LiftedWheres are the contracts ir's Keep strengthened, as they were, nil
	// where there was none, so a rebuild restores them.
	LiftedWheres map[string]*WhereContract

	// header is the sets of the parameters of the definition being reduced (NormalizeUnder).
	header map[string]string

	// marked are the heads of the kept calls that stand under their marks (keptCall).
	marked map[*Term]bool
	// Callbacks are the callback types' claims, by qualified name, and Lifted
	// the λs a program puts at their fields, by lifted name; Slots the cells
	// such a λ captures, with their sets (ADR 0133).
	Callbacks map[string]CallbackDecl
	// CallbackArgs are, per host operation with a callback parameter, the
	// claim at each argument, "" where the argument is no callback (ADR 0143).
	CallbackArgs map[string][]string
	Lifted       map[string]Lifted
	Slots        map[string]string
	Defs         map[string]*Term
	Prim         map[string]bool
	Pure         map[string]bool // names whose APPLICATION is pure; see pureName
	// Observe names the host calls that may read a live buffer at a table
	// parameter (ADR 0069): pure, with scalar results. An application of one to
	// a bound variable is a read of a table through it, as `(b i)` is (§7c).
	Observe map[string]bool
	Rec     map[string]bool // recursive definitions are never δ-reduced
	// Kept names the definitions kept as functions (ADR 0113, P8): never
	// δ-reduced at a call, each normalized once as its own function. Which
	// they are is the compiler's choice and changes no answer (ADR 0102,
	// Theorem 1).
	Kept map[string]bool
	// Callable are the primitives that take arguments: a function, where a
	// nullary one may be a host's constant (ADR 0116, a statement's value)
	Callable map[string]bool
	// Unfolds, when not nil, counts each δ by name: π(f), the paths from the
	// root to f in the call graph, as the reducer takes them (a measurement,
	// specialization-research.md §4; nil in every compile).
	Unfolds map[string]int
	// Bottom names the operations into ∅, the initial object (ADR 0090): the
	// language's `abandon` and every host operation declared with result ∅.
	// Such a call never returns, so it absorbs its strict context: k ∘ h = h.
	Bottom map[string]bool

	// Word is the target's word (ADR 0026): constant folding stays inside it,
	// because that is where the target's run time computes the same integer.
	Word Word
	// initHole says the value firstUse places may go in a loop's initializer:
	// it holds no loop (reduce.go, headUse).
	initHole bool
	// floatSeq numbers the placeholders let-floating names a floated binder by
	// until β chooses its name (core/work.go).
	floatSeq int

	// fresh numbers the binders the n-ary let conversion introduces. Per Env,
	// so a compile is deterministic.
	fresh int

	// depth is how deep reduction has recursed (MaxDepth).
	depth int
	// noClaims is set while a claim's copy of an argument reduces (claimed):
	// the copy marks no claim of its own.
	noClaims int
	// delta is N, the definitions' normal forms of the Normalize that is running
	// (delta.go).
	delta map[deltaKey]*Term
	// consumed caches consumes for a definition's parameter (spec/errors.md
	// §7.2).
	consumed map[string]bool

	// Requires are the contracts whose parameter ranges are obligations at
	// their calls (ADR 0028). For each name in it — its entry lists a declared
	// range per parameter, "" for none — every direct call has each ranged
	// argument wrapped in a mark, `(#req "def" "param" "type" a)`, whose value
	// is a. The marks change no reduction decision: an argument is an integer,
	// and the only rule that inspects one's shape — duplicable — looks through
	// the mark.
	//
	// THE OBLIGATIONS OF A PROGRAM ARE IN ITS RESIDUAL, and nowhere else
	// (hazard-2026-10-02). A mark whose argument reduces to a literal is
	// decided here by InRange: one inside the range is dropped, and one outside
	// it STAYS, a mark no decider can prove. It used to go to a callback that
	// only a driver installed, and with no callback there were no marks at all,
	// so which obligations a program had depended on who compiled it.
	Requires map[string][]string
	// InRange decides a literal against a declared range. nil decides nothing,
	// and every literal mark stays.
	InRange func(ty string, v int64) bool
	// ReqParams names the parameters of a name in Requires that is not a
	// definition — a host function, whose declared parameter ranges are
	// obligations at its calls as a definition's are (ADR 0028,
	// gotarget-2026-09-30) — for the report.
	ReqParams map[string][]string

	// Wheres are the definitions whose `where` is an obligation at their calls
	// (ADR 0028). At β the clause is instantiated with the arguments as β
	// passes them — an impure one already bound to a name, so nothing is
	// duplicated — and reduced: `true` leaves nothing, and anything else marks
	// the call's result, `(#reqw "def" cond body)`, for the analyses to decide.
	// A clause that reduced to `false` is marked with the clause as written, so
	// the refusal can show it.
	Wheres map[string]WhereContract
	// Sorts are the definitions whose parameters' sets that are no range are
	// claims at their calls (ADR 0028, ADR 0154): for each, a set per
	// parameter, "" for one the other marks carry or none. At β each is a
	// where-mark on the call's result whose condition is the membership
	// (#in "S" a "i") (markSorts), decided by the type checker.
	Sorts map[string][]string
	// Arrows are each definition's parameters whose set is a pure arrow, by
	// position (ADR 0178): a λ given for one owes its purity at the call.
	Arrows map[string]map[int]string
	// Lent are each definition's buffer parameters, by position (ADR 0020):
	// storage the callee writes, so a rule given for one is its extension,
	// allocated, and is no reason to inline a kept call (keptCall, ADR 0187).
	Lent map[string]map[int]bool

	// unresolvedPaths carries Program.Unresolved through to diagnostics.
	unresolvedPaths map[string]bool
	// Misplaced are the fragments of a module found out of its package (ADR
	// 0184), by module, for the diagnostic of a path found unbound.
	Misplaced map[string][]string

	// TYPES ARE STATIC VALUES (spec/typevalues.md, ADR 0063). Sets are the names
	// that denote a set: scope accepts one, β substitutes it, and a residual
	// that still holds one is refused (Law S: a set has no run-time value).
	// Static gives each declaration with static parameters their number, and
	// Instantiate makes its instance at sets, f#[T̄], the δ-rule of a static
	// application: (f T̄) ⟶ f#[T̄].
	Sets map[string]bool
	// UnfoldSet is a target's set name read as its definition, where a target
	// made this environment: zero(T) of a C type's record (ADR 0128).
	UnfoldSet func(string) string
	// InStructs are a host declaration's `_In_` struct parameters, by its name:
	// each argument, a record, passed as a reference to a fresh copy of its
	// encoding (llvm.md §6b, record.go's inStructArgs).
	InStructs map[string][]InStruct
	// Segments are a C declaration's segment variants, by its name: a call
	// whose table argument is a segment b[lo:hi] takes the variant over
	// (b, lo, hi), before the segment is formed (ADR 0132).
	Segments    map[string][]SegmentArg
	Static      map[string]int
	Instantiate func(f string, args []string) (string, error)
}

// WhereContract is a definition's `where`, over its signature's parameter names.
type WhereContract struct {
	Params []string
	Cond   *Term
}

// SetUnresolved records the imports that found no file, for importHint.
func (e *Env) SetUnresolved(paths []string) {
	e.unresolvedPaths = map[string]bool{}
	for _, p := range paths {
		e.unresolvedPaths[p] = true
	}
}

// AscribeWide moves every declared widening onto its definition's body, for a
// target whose word is w.
func (p *Program) AscribeWide(w Word) {
	// ONCE PER PROGRAM: a second Env over the same program must not wrap a body
	// twice, and a program is only ever built for one target.
	if p.ascribed {
		return
	}
	p.ascribed = true
	// ═══ A DECLARED WIDENING SURVIVES INLINING, BECAUSE IT IS A DIRECTIVE
	//
	// A range has three effects (scalarrange-2026-08-31): it is a type, it is a
	// premise, and it is a representation. Reduction inlines every non-exported
	// call, and the first two survive that — the checker re-derives the type,
	// and dropping the premise is a STRENGTHENING, since the body's obligations
	// then land on the caller's concrete values (refinements.md §6b).
	//
	// THE THIRD DOES NOT SURVIVE, and the difference is that it is not a fact.
	// A range above the word does not assert something the compiler checks; it
	// REQUESTS arbitrary precision. Inlining gives more information about values
	// and none about intent, so removing the boundary removes the only record of
	// the instruction — and the interval analysis cannot supply it, because a
	// multiplicative loop widens to [-inf, +inf] and a factorial's bound is not
	// expressible in the domain at all.
	//
	// So the declaration is moved onto the TERM, where reduction preserves it:
	// `(the "int 0 …" body)`. `the` is a structural name the compiler injects
	// into every target, exactly as `if`, `let` and `loop` are, and it is erased
	// at emission — it carries a range and nothing else.
	//
	// Only a range ABOVE THE TARGET'S WORD is wrapped. Below it the analysis
	// derives what it needs and an ascription would be noise; above it there is
	// nothing to derive. That is the same line `Word.Exceeds` draws everywhere
	// else: a refinement on one side, a widening on the other.
	//
	// IT RUNS WHEN THE TARGET IS KNOWN, not while modules are resolved, because
	// under ADR 0026 the line is the target's: `(int 0 (pow 2 60))` is a word on
	// Go and arbitrary precision on JavaScript. Loading is resolution (ADR 0011)
	// and knows no target; the target's Env is where this belongs.
	// A RESULT DECLARED `Int` is a claim, ℤ, and no demand: a helper's
	// `(Int)` wrapped as ℤ's ascription demanded every value it returns above
	// the signed word into the rung, ahead of the unsigned word, wherever a
	// library helper was called (midpoint-2026-11-21); the consent at a
	// binder, `x ∈ Int = e`, is the author's at one place (desugar.go)
	for q, sig := range p.Sigs {
		body, ok := p.Defs[q]
		if !ok || sig == nil || w.ValueType(sig.Result) != BigType { // above the word, ℤ included
			continue
		}
		// A RESULT BESIDE BUFFERS LENT is a component of the tuple its body gives, and
		// the ascription would be of the whole; its claim is decided (ADR 0072), and ρ
		// chooses from the facts (ADR 0150)
		if len(sig.Results) == 0 && lendsBuffer(sig) && !PlantLentAscribedWhole {
			continue
		}
		p.Defs[q] = ascribeResult(body, sig.Result)
	}
}

// PlantLentAscribedWhole ascribes a result past the word beside a lent buffer to the tuple
// of the two: `fn take(b ∈ Array(0..9) linear) (r ∈ 0..)` is refused
// (TestOneResultBesideALentBuffer).
var PlantLentAscribedWhole bool

func lendsBuffer(sig *Sig) bool {
	for _, p := range sig.Params {
		if IsBuffer(p.Type) {
			return true
		}
	}
	return false
}

// RequireName marks an argument with the range its parameter declares — a
// measurement, see Env.Requires. `#` is not an identifier character, so no
// program can write one.
const RequireName = "#req"

// ClaimName is a binder's claim whose set is not yet canonical, (#claim "b" S e):
// the reducer normalizes S and makes it (#req ClaimDef "b" "ty" e) when S is a
// range, or e when it is not (desugar.go).
const ClaimName = "#claim-set"

// ClaimDef is the def a binder's claim marks carry, `b ∈ S = e` (desugar.go):
// no definition, the claim itself.
const ClaimDef = "#claim"

// TypingName is a TYPING MARK, (#is "S" e body) (ADR 0137): the claim e ∈ S of
// a binding nothing reads, S a set that is no range, kept on the body when β
// drops the binding. Its value is body's; the type checker decides e against
// S as the ascription (the S e) it was, and ir.Entry erases it before any
// other pass reads the residual. A range's claim is a mark of its own (#req).
const TypingName = "#is"

// PlantTypingClaimDropped drops an unread binding's typing claim with its
// value, as before ADR 0137: `s ∈ String = n; 0` compiles again
// (TestAnUnreadTypingClaimIsChecked).
var PlantTypingClaimDropped bool

// typingClaim says whether t is an ascription whose set is no range, a binder's
// typing claim (desugar.go): (the "S" e) with S a set's canonical name, not a
// range and not a buffer's sort.
func typingClaim(t *Term) bool {
	if t == nil || t.Kind != KApp || len(t.Kids) != 3 || t.Kids[0].Kind != KName ||
		t.Kids[0].Name != AscribeName || t.Kids[1].Kind != KStr {
		return false
	}
	ty := t.Kids[1].Str
	if _, _, isRange := IntRangeBig(ty); isRange || strings.HasPrefix(ty, "buffer ") || ty == "" || ty == "any" {
		return false
	}
	return true
}

// markRequires wraps each ranged argument of a direct call to a measured
// definition. An argument already marked for the same range is left alone, so a
// call reduced twice is marked once.
func (e *Env) markRequires(t *Term) *Term {
	def := t.Op().Name
	tys, ok := e.Requires[def]
	if !ok {
		return t
	}
	kids := append([]*Term(nil), t.Kids...)
	changed := false
	for i, ty := range tys {
		if ty == "" || i+1 >= len(kids) || e.coversWord(ty) {
			continue
		}
		a := kids[i+1]
		if IsRequire(a) && a.Kids[3].Str == ty {
			continue
		}
		kids[i+1] = &Term{Kind: KApp, Kids: []*Term{Name(RequireName), Str(def), Str(e.paramName(def, i)), Str(ty), a}}
		changed = true
	}
	if !changed {
		return t
	}
	return &Term{Kind: KApp, Kids: kids}
}

// coversWord reports a declared range holding the whole signed word, which was read as
// vacuous: "every `int` is held in the word" (ADR 0026), and since ADR 0147 and 0150 an
// `Int` is ℤ and ρ alone chooses. So a call owes it as any other: unowed, 2⁶³ + n went to a
// parameter in -2^63..2^63-1, and what its definition ensures of the word's integers was
// assumed of one that is none, a read past a table's end proven by it.
func (e *Env) coversWord(ty string) bool {
	if !PlantWholeWordUnowed {
		return false
	}
	lo, hi, ok := IntRangeBig(ty)
	return ok && lo.IsInt64() && hi.IsInt64() && lo.Int64() <= e.Word.Lo && hi.Int64() >= e.Word.Hi
}

// PlantWholeWordUnowed marks no call for a range that covers the word
// (TestAWholeWordIsAClaimAtTheCall).
var PlantWholeWordUnowed bool

// paramName is a measured definition's i-th parameter, for the report.
func (e *Env) paramName(def string, i int) string {
	if d, ok := e.Defs[def]; ok && d.Kind == KFn && i < len(d.Params) {
		return d.Params[i]
	}
	if ns := e.ReqParams[def]; i < len(ns) && ns[i] != "" {
		return ns[i]
	}
	return fmt.Sprint(i)
}

// IsRequire recognises a measurement mark.
func IsRequire(t *Term) bool {
	return t != nil && t.Kind == KApp && len(t.Kids) == 5 && t.Kids[0].Kind == KName && t.Kids[0].Name == RequireName
}

// RequireFalseName wraps the condition of a where-mark that reduced to false:
// `(#false cond)`, where cond is the clause as instantiated, kept for the
// refusal. It is not a primitive of any target, so no prover reads through it.
const RequireFalseName = "#false"

// IsRequireFalse recognises that condition, and returns the clause.
func IsRequireFalse(t *Term) (*Term, bool) {
	if t != nil && t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == RequireFalseName {
		return t.Kids[1], true
	}
	return nil, false
}

// SegmentName is the segment former, `(#segment b lo hi)`, J's `b[lo:hi]`:
// structural, a name a program cannot write.
const SegmentName = "#segment"

// SegmentDef labels a segment's formation obligation.
const SegmentDef = "a segment b[lo:hi]"

// segment is δ for the segment former. A segment is its table restricted and
// translated: (b[lo:hi])(k) = b(lo + k) on [0, hi − lo), the function ADR 0074
// gave a host's restricted parameter, now wherever a table is (ADR 0084):
//
//	(#segment b lo hi)  ⟶  (#reqw "segment" (0 ≤ lo ≤ hi ≤ len b) (table (− hi lo) (fn (k) (b (+ lo k)))))
//
// The formation obligation makes its length hi − lo a natural number, and the
// rule's own domain (betaTab) keeps every read inside it, so neither a read
// past hi nor a negative length can be written. It is a rule, so it fuses: a
// segment that is only indexed and measured is erased, with no copy and no
// representation, on every target. An impure operand is bound first (ADR 0010).
func (e *Env) segment(args []*Term, fuel *int) (*Term, error) {
	for _, a := range args {
		if !e.pureTerm(a, map[string]bool{}) {
			ns := e.freshNames(3, args...)
			inner := App(Name(SegmentName), Name(ns[0]), Name(ns[1]), Name(ns[2]))
			return normalize(App(Fn(ns, inner), args...), e, fuel)
		}
	}
	b, lo, hi := args[0], args[1], args[2]
	k := e.freshNames(1, args...)[0]
	// 0 ≤ lo is a range on lo, decided where lo is computed, inside the rule;
	// the rest a relation, the where-mark (betaTab).
	marked := lo
	if e.Word != (Word{}) {
		marked = e.nonnegative(SegmentDef, "lo", lo)
	}
	rule := App(Name("table"), App(Name("-"), hi, lo), Fn([]string{k}, App(b, App(Name("+"), marked, Name(k)))))
	plain := lo
	cond := App(Name("if"), App(Name("<="), plain, hi), App(Name("<="), hi, App(Name("len"), b)), Bool(false))
	if e.Word == (Word{}) {
		cond = App(Name("if"), App(Name("<="), Int(0), plain), cond, Bool(false))
	}
	c, err := normalize(cond, e, fuel)
	if err != nil {
		return nil, err
	}
	body, err := normalize(rule, e, fuel)
	if err != nil {
		return nil, err
	}
	switch {
	case c.Kind == KBool && c.IsTrue():
		return body, nil
	case c.Kind == KBool:
		return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(SegmentDef), App(Name(RequireFalseName), cond), body}}, nil
	}
	return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(SegmentDef), c, body}}, nil
}

// RuleIndexDef labels the obligation an index into a table given by a rule
// carries, 0 ≤ i < n (betaTab).
const RuleIndexDef = "an index into a table given by a rule"

// RequireWhereName marks a call's result with its definition's instantiated
// `where` (ADR 0028): `(#reqw "def" cond body)`, whose value is body.
const RequireWhereName = "#reqw"

// SortClaimName is MEMBERSHIP IN A SET THAT IS NO RANGE, a call's claim on its
// argument (ADR 0154): (#in "S" a "i"), a ∈ S for the definition's i-th
// parameter, the condition of a where-mark on the call's result. f : S → R
// applied to a owes ⟦a⟧ ∈ S (ADR 0028); a range's membership is the argument's
// mark (#req) and a `where` the result's, and a set the type checker decides
// (Int, String, a variant, a table's sort) is this. It stands as a where does,
// so every rule that moves a where-mark moves it; DischargeRequires turns it into
// a typing mark (TypingName) the type checker decides at the call, before any
// decider reads the residual. A name of the marks, not of Σ_L.
const SortClaimName = "#in"

// PlantSortClaimDropped marks no call's sort claim, as before ADR 0154: `f(3)`
// against `fn f(s ∈ String)` compiles again, and `io.print_int(0.5 + 0.5)` is
// refused inside its body (TestACallsSortClaimIsDecidedAtTheCall).
var PlantSortClaimDropped bool

// IsSortClaim recognises a sort claim, (#in "S" a "i").
func IsSortClaim(t *Term) bool {
	return t != nil && t.Kind == KApp && len(t.Kids) == 4 && t.Kids[0].Kind == KName &&
		t.Kids[0].Name == SortClaimName && t.Kids[1].Kind == KStr && t.Kids[3].Kind == KStr
}

// markSorts marks body, a call of def's result, with each parameter's sort
// claim: (#reqw "def" (#in "S" a "i") body), the argument as markWhere passes
// it, a pure one as itself and an impure one as the name β bound it to, so the
// condition runs nothing and reads nothing twice. A literal of the sort's own
// kind is the claim decided, by its kind (an integer literal is in ℤ, a string
// literal a string, a Boolean literal a Boolean), and a λ is a callback's, whose
// claim W16 and ADR 0143 decide.
func (e *Env) markSorts(def string, subs, args []*Term, body *Term, fuel *int) (*Term, error) {
	tys := e.Sorts[def]
	if PlantSortClaimDropped || e.noClaims > 0 || len(tys) != len(subs) || len(args) != len(subs) {
		return body, nil
	}
	for i := len(tys) - 1; i >= 0; i-- {
		ty := tys[i]
		if ty == "" {
			continue
		}
		// a pure argument as itself, reduced in the claim, an impure one the name
		// β bound it to
		a := subs[i]
		if e.pureTerm(args[i], map[string]bool{}) {
			a = StripRequires(args[i])
		}
		if a.Kind == KFn {
			continue
		}
		// A COPY THAT DOES NOT REDUCE ALONE is left to the body: a record read
		// through a table rule is erased at the binder that curries the table
		// (ADR 0128), which the copy is not under, and the body's demands decide
		// that argument, as before this mark.
		na, err := e.claimed(a, fuel)
		if err != nil {
			continue
		}
		if na.Kind == KFn || literalOfSort(na, ty) {
			continue
		}
		claim := &Term{Kind: KApp, Kids: []*Term{Name(SortClaimName), Str(ty), na, Str(fmt.Sprint(i + 1))}}
		body = &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(def), claim, body}}
	}
	return body, nil
}

// PureArrows are the positions of def's parameters whose set is a pure arrow.
func PureArrows(sig *Sig) map[int]string {
	if sig == nil {
		return nil
	}
	var out map[int]string
	for i, p := range sig.Params {
		if p.Arrow == nil {
			continue
		}
		if _, _, pure := ArrowParts(p.Arrow); pure {
			if out == nil {
				out = map[int]string{}
			}
			out[i] = p.Name
		}
	}
	return out
}

// pureArrowArgs refuses a λ that writes a place it captures, `(set x …)` with
// x free in it, given for a parameter whose set is a pure arrow (ADR 0178):
// the arrow claims c(x̄) is a function of x̄, and a λ writing state answers by
// the state, its two applications at one argument two values.
func pureArrowArgs(t *Term, sigs map[string]*Sig) error {
	if PlantArrowArgPurityUnowed {
		return nil
	}
	// outer are the binders' names around t, innermost last, so a captured
	// index is named as the program wrote it
	var outer [][]string
	var walk func(t *Term) error
	walk = func(t *Term) error {
		if t == nil {
			return nil
		}
		if t.Kind == KFn {
			outer = append(outer, t.Params)
			err := walk(t.Body())
			outer = outer[:len(outer)-1]
			return err
		}
		if t.Kind == KApp && len(t.Kids) > 1 && t.Kids[0].Kind == KName {
			for i, name := range PureArrows(sigs[t.Kids[0].Name]) {
				if i+1 < len(t.Kids) && t.Kids[1+i].Kind == KFn {
					if x, up, ok := writesFree(t.Kids[1+i]); ok {
						shown := "a cell it captures"
						if x.Kind == KName {
							shown = ShowName(x.Name)
						} else if j := len(outer) - 1 - up; j >= 0 && x.Index < len(outer[j]) {
							shown = ShowName(outer[j][x.Index])
						}
						return fmt.Errorf("the argument for %s of %s writes %s, and %s's set is a pure arrow (ADR 0178): "+
							"a pure function's two applications at one argument are one value, and a λ writing state "+
							"answers by the state. Drop `pure` from the arrow, or pass a λ that writes nothing",
							ShowName(name), ShowName(t.Kids[0].Name), shown, ShowName(name))
					}
				}
			}
		}
		for _, k := range t.Kids {
			if err := walk(k); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(t)
}

// writesFree is a place t writes that t does not bind: a `(set x …)` whose x is
// a name, or an index past the binders between it and t (the term is locally
// nameless, so a captured cell is #d.i with d at least that count), with how
// many binders outside t its own is (0 the nearest).
func writesFree(t *Term) (*Term, int, bool) {
	var walk func(u *Term, depth int) (*Term, int, bool)
	walk = func(u *Term, depth int) (*Term, int, bool) {
		if u == nil {
			return nil, 0, false
		}
		if u.Kind == KFn {
			return walk(u.Body(), depth+1)
		}
		if headIs(u, "set") && len(u.Kids) >= 3 {
			if x := u.Kids[1]; x.Kind == KName || x.Kind == KBound && x.Depth >= depth {
				return x, x.Depth - depth, true
			}
		}
		for _, k := range u.Kids {
			if x, up, ok := walk(k, depth); ok {
				return x, up, true
			}
		}
		return nil, 0, false
	}
	return walk(t, 0)
}

// provenClaims is t with each loop invariant and assertion it carries marked
// decided: an invariant its proven mark, an assertion a proven fact.
func provenClaims(t *Term) *Term {
	if t == nil || (t.Kind != KApp && t.Kind != KFn) {
		return t
	}
	kids := make([]*Term, len(t.Kids))
	changed := false
	for i, k := range t.Kids {
		kids[i] = provenClaims(k)
		changed = changed || kids[i] != k
	}
	if IsRequireWhere(t) && t.Kids[1].Kind == KStr {
		switch t.Kids[1].Str {
		case LoopInvariantDef:
			kids[1], changed = Str(LoopInvariantProven), true
		case AssertDef:
			kids[1], changed = Str(ProvenFactDef), true
		}
	}
	if !changed {
		return t
	}
	out := *t
	out.Kids = kids
	return &out
}

// PlantInstanceRedecided decides an instance's claims again, as before: the
// sorted copy's invariant, proven at the definition, is refused in main
// (TestASortedCopysFaults).
var PlantInstanceRedecided bool

// PlantArrowArgPurityUnowed accepts a λ writing a cell for a pure arrow's
// parameter: max3's comparator counting its calls then compiles
// (TestAComparatorIsAPureArrow).
var PlantArrowArgPurityUnowed bool

// contracted is the name of a definition whose calls β marks, with a `where`
// (Wheres) or a sort claim (Sorts), or "". Out of line, as keptCall is, so
// normalizeStep's recursive frame stays small (MaxDepth's stack).
func (e *Env) contracted(op *Term) string {
	if op.Kind != KName {
		return ""
	}
	if _, ok := e.Wheres[op.Name]; ok {
		return op.Name
	}
	if len(e.Sorts[op.Name]) > 0 || len(e.Arrows[op.Name]) > 0 {
		return op.Name
	}
	return ""
}

// markCall marks a call of def's result with its `where` and its sort claims.
func (e *Env) markCall(def string, subs, args []*Term, body *Term, fuel *int) (*Term, error) {
	var err error
	// HOARE'S PROCEDURE RULE (ADR 0177 item 1): a definition over a pure arrow is
	// proven once, for every c its `where` admits, so an instance owes the
	// `where`, marked below, and its body's own claims are true of it by
	// substitution: its invariants proven, its assertions facts
	if len(e.Arrows[def]) > 0 && !PlantInstanceRedecided {
		body = provenClaims(body)
	}
	// A PURE ARROW'S ARGUMENT IS PURE (ADR 0178): a λ whose body runs an
	// effect answers by the effect's order, not by its arguments alone. A λ
	// writing a captured cell was refused before the state translation
	// (pureArrowArgs); this is the effect discipline's own: an impure call.
	for i, name := range e.Arrows[def] {
		if i >= len(args) || PlantArrowArgPurityUnowed {
			continue
		}
		// a definition's name passed for the parameter is its λ
		arg := args[i]
		if arg.Kind == KName {
			if d, ok := e.Defs[arg.Name]; ok && d.Kind == KFn {
				arg = d
			}
		}
		if arg.Kind == KFn {
			b := arg
			for b.Kind == KFn {
				b = b.Body()
			}
			if !e.pureTerm(b, map[string]bool{}) {
				return nil, fmt.Errorf("the argument for %s of %s runs an effect, %s, and %s's set is a pure arrow "+
					"(ADR 0178): a pure function's two applications at one argument are one value. Drop `pure` "+
					"from the arrow, or pass a λ that runs none", ShowName(name), ShowName(def), ShowTerm(args[i]), ShowName(name))
			}
		}
	}
	if _, ok := e.Wheres[def]; ok {
		if body, err = e.markWhere(def, subs, args, body, fuel); err != nil {
			return nil, err
		}
	}
	return e.markSorts(def, subs, args, body, fuel)
}

// discarded is ignore(v) for a pure v: THE DISCARD IS A DEAD VALUE, and its
// obligations stay (the book's 81, ADR 0154): `ignore(g(30))` owes g's
// parameter as `x = g(30); ()` does, so each moves onto the unit.
func (e *Env) discarded(v *Term, fuel *int) *Term {
	if PlantDeadClaimDropped {
		return Unit()
	}
	return e.hoistObligations(v, Unit(), fuel)
}

// StripSortClaims is t without its calls' sort claims (ADR 0154), each
// where-mark whose condition is one replaced by the value it marks.
func StripSortClaims(t *Term) *Term {
	if t == nil || (t.Kind != KApp && t.Kind != KFn) {
		return t
	}
	if IsRequireWhere(t) && IsSortClaim(t.Kids[2]) {
		return StripSortClaims(t.Kids[3])
	}
	var kids []*Term
	for i, k := range t.Kids {
		nk := StripSortClaims(k)
		if nk != k && kids == nil {
			kids = append([]*Term(nil), t.Kids...)
		}
		if kids != nil {
			kids[i] = nk
		}
	}
	if kids == nil {
		return t
	}
	c := *t
	c.Kids = kids
	return &c
}

// claimed is a claim's copy of an argument reduced, with no claim of its own:
// the calls inside it are the body's copy's too, whose reduction marks them,
// so the copy marks nothing and is stripped of what reducing it marked. Each
// argument is reduced once for the body and once for its claim; with the
// copy's own claims, k nested calls were reduced 2^k times.
func (e *Env) claimed(a *Term, fuel *int) (*Term, error) {
	e.noClaims++
	na, err := normalize(a, e, fuel)
	e.noClaims--
	if err != nil {
		return nil, err
	}
	return StripRequires(na), nil
}

// literalOfSort says whether t is a literal of ty's own kind: an integer in ℤ
// or the word, a string literal a string, a Boolean literal a Boolean.
func literalOfSort(t *Term, ty string) bool {
	switch t.Kind {
	case KInt:
		return ty == BigType || ty == "int"
	case KStr:
		return ty == "string"
	case KBool:
		return ty == "bool"
	}
	return false
}

// THE LOGIC'S FORMERS (ADR 0145, logic-research §1–§2): a formula's bounded
// quantifiers, (#forall S (fn (x) φ)) and (#exists S (fn (x) φ)), and its
// connectives, (#implies φ ψ) and (#iff φ ψ). They occur only in a claim's
// condition, which is logic, decided and never run; ε removes them with the
// claim before anything is printed.
const (
	ForallName  = "#forall"
	ExistsName  = "#exists"
	ImpliesName = "#implies"
	IffName     = "#iff"
)

// AssertDef labels an assertion's mark, (#reqw AssertDef φ rest): φ decided at
// its point and assumed in rest (ADR 0145, spec/abstract.md §7).
const AssertDef = "an assertion"

// IsFormulaHead reports one of the logic's four formers.
func IsFormulaHead(n string) bool {
	return n == ForallName || n == ExistsName || n == ImpliesName || n == IffName
}

// HasFormula reports whether a term holds one of the logic's formers: a
// claim the quantifier-free route does not decide.
func HasFormula(t *Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName && IsFormulaHead(t.Kids[0].Name) {
		return true
	}
	for _, k := range t.Kids {
		if HasFormula(k) {
			return true
		}
	}
	return false
}

// IsRequireWhere recognises a where-mark.
func IsRequireWhere(t *Term) bool {
	return t != nil && t.Kind == KApp && len(t.Kids) == 4 && t.Kids[0].Kind == KName && t.Kids[0].Name == RequireWhereName
}

// withWhere rebuilds a where-mark around a new body.
func withWhere(mark, body *Term) *Term {
	return &Term{Kind: KApp, Kids: []*Term{mark.Kids[0], mark.Kids[1], mark.Kids[2], body}}
}

// peelWheres strips the where-marks around a term, outermost first.
func peelWheres(t *Term) (*Term, []*Term) {
	var ms []*Term
	for IsRequireWhere(t) {
		ms = append(ms, t)
		t = t.Kids[3]
	}
	return t, ms
}

// wrapWheres puts peeled marks back around a term, keeping their order.
func wrapWheres(t *Term, ms []*Term) *Term {
	for i := len(ms) - 1; i >= 0; i-- {
		t = withWhere(ms[i], t)
	}
	return t
}

// markWhere instantiates def's `where` with the call's arguments, reduces it,
// and either discharges it (a literal `true`), reports it refuted (`false`), or
// marks body with it.
//
// A PURE argument goes in as itself, an impure one as the name β bound it to.
// The condition is erased, so copying a pure term into it costs nothing and runs
// nothing — and it is what lets `(len (array 123 …))` fold to 20 where β, seeing
// a table used twice, bound it to a name whose length nothing knows.
func (e *Env) markWhere(def string, subs, args []*Term, body *Term, fuel *int) (*Term, error) {
	w := e.Wheres[def]
	if len(w.Params) != len(subs) || len(args) != len(subs) {
		return body, nil
	}
	m := make(map[string]*Term, len(subs))
	// An argument's own range mark is not part of this obligation — its mark
	// checks it — so the condition reads the argument without it.
	for i, p := range w.Params {
		if e.pureTerm(args[i], map[string]bool{}) {
			m[p] = StripRequires(args[i])
		} else {
			m[p] = StripRequires(subs[i])
		}
	}
	cond, err := normalize(subst(w.Cond, m), e, fuel)
	if err != nil {
		return nil, err
	}
	// AN OBLIGATION INSIDE THE CONDITION IS ITS OWN: a static argument's
	// where-mark (a codec's, lib/bytes) is hoisted to stand around the body
	// beside this one, and its value is what the condition reads.
	var inner []*Term
	cond = hoistWheres(cond, &inner)
	body = wrapWheres(body, inner)
	if len(inner) > 0 {
		if cond, err = normalize(cond, e, fuel); err != nil {
			return nil, err
		}
	}
	if cond.Kind == KBool {
		if cond.IsTrue() {
			return body, nil
		}
		// FALSE AT THIS CALL. The mark carries the false literal, which nothing
		// proves, and the instantiated clause for the message.
		return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(def),
			App(Name(RequireFalseName), subst(w.Cond, m)), body}}, nil
	}
	return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(def), cond, body}}, nil
}

// StripRequires erases every measurement mark, leaving the argument it wrapped.
// A loop's invariant, decided, stays as its proven mark (LoopInvariantProven).
func StripRequires(t *Term) *Term { return stripMarks(t, !PlantInvariantErased, false) }

// StripDecided is StripRequires of a residual every mark of which has been decided, and no
// other: what it leaves are facts. An assertion, once decided, joins Γ after its point for
// every obligation there (spec/abstract.md §7), as a proven claim does, a definition's
// `ensure` at its caller (ensured.go). StripRequires reads terms in the middle of
// reduction too, where a copy's assertion is not decided, and drops it.
func StripDecided(t *Term) *Term {
	return stripMarks(t, !PlantInvariantErased, !PlantProvenErased)
}

// PlantElementFactErased erases a decided element claim with the other marks,
// so the call's body no longer assumes it: TestADefinitionIsABuffersHost must
// see the histogram's store refused inside an inlined call.
var PlantElementFactErased bool

// PlantProvenErased erases a proven claim and an assertion with the other marks, as
// before: an index obligation after it does not know it (TestAnEnsureIsItsCallersFact).
var PlantProvenErased bool

// PlantInvariantErased erases a decided invariant with the other marks, so the
// refinement layer's walk no longer assumes it in the loop's body.
var PlantInvariantErased bool

func stripMarks(t *Term, keepInv, decided bool) *Term {
	if t == nil {
		return nil
	}
	switch t.Kind {
	case KApp:
		if IsRequire(t) {
			return stripMarks(t.Kids[4], keepInv, decided)
		}
		if IsInvariantMark(t) && keepInv {
			return &Term{Kind: KApp, Kids: []*Term{t.Kids[0], Str(LoopInvariantProven), t.Kids[2], stripMarks(t.Kids[3], keepInv, decided)}}
		}
		// AN ELEMENT CLAIM, decided (every mark left at StripRequires is), is a
		// fact of the call's body (ProvenFactDef)
		if IsRequireWhere(t) && keepInv && !PlantElementFactErased {
			_, _, _, elems := ElementsOf(t.Kids[2])
			if elems || decided && (IsProvenFact(t) || t.Kids[1].Kind == KStr && t.Kids[1].Str == AssertDef) {
				return &Term{Kind: KApp, Kids: []*Term{t.Kids[0], Str(ProvenFactDef), t.Kids[2], stripMarks(t.Kids[3], keepInv, decided)}}
			}
		}
		if IsRequireWhere(t) {
			return stripMarks(t.Kids[3], keepInv, decided)
		}
		kids := make([]*Term, len(t.Kids))
		changed := false
		for i, k := range t.Kids {
			kids[i] = stripMarks(k, keepInv, decided)
			changed = changed || kids[i] != k
		}
		if !changed {
			return t
		}
		c := *t
		c.Kids = kids
		return &c
	case KFn:
		b := stripMarks(t.Kids[0], keepInv, decided)
		if b == t.Kids[0] {
			return t
		}
		c := *t
		c.Kids = []*Term{b}
		return &c
	}
	return t
}

// freshNames returns n binder names free in none of avoid.
//
// FRESH FOR WHAT THE BINDERS WILL CLOSE OVER, not merely new: Fn abstracts every
// free occurrence of its parameters, so a binder spelled like a free name of an
// eliminator argument captures it. The prefix is the conversion's own — `#m` is
// `match`'s loop variables (read.go), and the first spelling used here collided
// with them — and the counter alone is not enough, because it restarts with each
// Env while a residual carries its binders' spellings into the next reduction.
func (e *Env) freshNames(n int, avoid ...*Term) []string {
	free := map[string]bool{}
	for _, t := range avoid {
		for v := range freeVars(t) {
			free[v] = true
		}
	}
	out := make([]string, n)
	for i := range out {
		for {
			e.fresh++
			out[i] = fmt.Sprintf("#nl%d", e.fresh)
			if !free[out[i]] {
				break
			}
		}
	}
	return out
}

func NewProgram() *Program {
	return &Program{Defs: map[string]*Term{}, Sigs: map[string]*Sig{}, Sums: map[string]*Sum{}}
}

// A module is a scope: a path, what it imports, what it exports, and what it
// defines. It is NOT a unit of compilation and NOT a unit of reduction — by the
// time Load returns, every module has been flattened into one qualified
// namespace and the reducer cannot tell modules existed (modules.md §5, R1).
//
// That flattening is the whole design. Resolution happens before reduction, so
// `P_T` and `Defs` are keyed the same way and the four cells still work.
type Module struct {
	Path    string
	Uses    map[string]string // alias -> module path
	Exports map[string]bool   // its entry points: compiled when this module is (ADR 0078)
	// Pub is its interface, the names an importer may use, and HasPub whether it
	// has one: a module read from J always does, and an empty one hides every
	// name. One with none (a core term written by hand) shows everything.
	Pub    map[string]bool
	HasPub bool
	Defs   map[string]*Term // unqualified name -> body, before resolution
	Order  []string
	Sigs   map[string]*Sig
	Sums   map[string]*Sum

	// glued is whether a target's library was glued into this module; apart the
	// definitions renamed off the target's realization, and hidden that
	// realization for a module that may not name it (ADR 0161, core/apart.go)
	glued  bool
	apart  map[string]bool
	hidden func(string) bool
}

// qualify joins a module path to a local name. The root module has no path, so
// a program that never says `(module …)` behaves exactly as before.

// bindName picks the name a call-by-need binding may safely use.
//
// Reduction's invariant is stated at the KFn case of normalize: it works on
// CLOSED bodies and never reopens one, so a bound variable can never be
// mistaken for a global. Call-by-need is the one place that breaks the
// invariant on purpose — when β declines to substitute, it puts the parameter's
// own NAME back into the body and wraps a `let` around it.
//
// That is safe only if δ will not unfold the name it puts back. It usually is,
// because `resolve` qualifies every definition with its module path. It is not
// in the MAIN module, where `qualify("", n)` leaves definitions bare: a
// parameter spelled like a top-level `def` in the program being compiled was
// replaced by that definition, silently and with no error.
//
//	(def d1 (array 7 8 9))
//	(def run (fn (k) ((fn (d1) (go.+ d1 d1)) (go.+ k 100))))
//	→ (let (go.+ k 100) (fn (d1) (go.+ (array 7 8 9) (array 7 8 9))))
//
// One occurrence substituted and compiled correctly; two occurrences reached
// this path and did not. Found by a JSON tree builder with a local `d1` and a
// document named `d1` (json-tree-2026-08-26).
func (e *Env) bindName(p string, params []string, used map[string]bool) string {
	clash := func(n string) bool {
		if used[n] {
			return true
		}
		if _, ok := e.Defs[n]; ok {
			return true
		}
		return false
	}
	if !clash(p) {
		return p
	}
	taken := map[string]bool{}
	for _, q := range params {
		taken[q] = true
	}
	for i := 1; ; i++ {
		n := fmt.Sprintf("%s%d", p, i)
		if !clash(n) && !taken[n] {
			return n
		}
	}
}

func qualify(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

// A Resolver finds the source of a module by path. It returns found=false for a
// path the target provides rather than a library — `go/strings` has no file.
//
// This is the whole of multi-file support: resolution already turns every name
// into a fully qualified one, so loading more modules only means having more of
// them in scope. Nothing downstream can tell whether a module came from the
// entry file or from disk.
//
// It returns the module's forms, read by the rendering its source is written in
// (J; spec/j.md): core reads no source itself.
type Resolver func(path string) (forms []Form, found bool, err error)

// Load reads one source with no file resolution — every module it uses must be
// declared in the same text, or provided by the target.
func Load(forms []Form) (*Program, []*Term, error) { return LoadWith(forms, nil) }

// TargetDefs is `D_T` — the definitions a TARGET contributes, keyed by module
// path, in the order they were declared (target-system.md §6.2).
//
// A target has always been able to say *this host spells that name like this*;
// `D_T` lets it say *this host DEFINES that name, in Oroboros*. It is the third
// source of an implementation, and selection is the same `▷` used everywhere
// else:
//
//	impl  =  P_T  ▷  D_T  ▷  D
//
// Nothing in the reducer changes. A name in `D_T` is more entries in the
// definition environment, δ unfolds it exactly as it unfolds a library's, and
// covering already reports a name that reaches no primitive.
type TargetDefs map[string][]Form

// LoadWithDefs is LoadWith plus `D_T`.
//
// The defs are injected AFTER the import fixpoint, and that is not an
// implementation detail: declaring the module up front would put its path in
// `seen`, and the library file that really defines it would never be read.
//
// It takes the target's theory and not its library alone, so no caller can load a
// program for a target and forget which names are that target's realization
// (ADR 0161, core/apart.go).
func LoadWithDefs(forms []Form, resolve Resolver, th TargetTheory) (*Program, []*Term, error) {
	return loadWith(forms, resolve, th)
}

// LoadWith reads an entry source and follows its imports, transitively.
//
// Only the ENTRY file contributes entry points: a library's bare terms and
// exports are not the program's. That is what makes `(use …)` a dependency
// rather than an inclusion.
func LoadWith(forms []Form, resolve Resolver) (*Program, []*Term, error) {
	return loadWith(forms, resolve, nil)
}

func loadWith(forms []Form, resolve Resolver, th TargetTheory) (*Program, []*Term, error) {
	r, err := LoadResolved(forms, resolve, th)
	if err != nil {
		return nil, nil, err
	}
	return r.lower(th)
}

// Resolved is a program whose every name is a definition's, a target's or the language's (ADR 0011), and nothing more: its state, its
// records and its claims as they were written. Staging begins here (spec/eval.md).
type Resolved struct {
	*Program
	Terms     []*Term
	Variadic  map[string]int
	Cells     map[string]CellDecl
	Borrows   map[string]BorrowDecl
	Callbacks map[string][]CallbackArg
	Segments  map[string][]SegmentArg
	// trusted are the target's own definitions, which may have addresses (address.go)
	trusted map[string]bool
	// paths are the modules, and spread those that define the language's `spread`
	spread []string
}

// LoadResolved reads a program and its imports and resolves it.
func LoadResolved(forms []Form, resolve Resolver, th TargetTheory) (*Resolved, error) {
	p, terms, rest, err := loadResolved(forms, resolve, th)
	if err != nil {
		return nil, err
	}
	rest.Program, rest.Terms = p, terms
	return rest, nil
}

func loadResolved(forms []Form, resolve Resolver, th TargetTheory) (*Program, []*Term, *Resolved, error) {
	var dt TargetDefs
	if th != nil {
		dt = th.Library()
	}
	mods, entries, err := partition(forms)
	if err != nil {
		return nil, nil, nil, err
	}
	entryPaths := map[string]bool{}
	for _, m := range mods {
		entryPaths[m.Path] = true
	}
	var unresolved []string

	// Fixpoint over imports. A module already in scope is never re-read, which
	// is also what terminates on a cycle. It is a closure, called again once
	// D_T is glued in: a target's library may `use` a library module itself
	// (retract.go's definitions use `result`), and a module's imports are
	// those of the module WITH its target library, so the closure is taken
	// after the gluing. A second call finds nothing new where nothing was added.
	seen := map[string]bool{}
	for _, m := range mods {
		seen[m.Path] = true
	}
	closeImports := func() error {
		if resolve == nil {
			return nil
		}
		for {
			var want string
			for _, m := range mods {
				for _, path := range m.Uses {
					if !seen[path] {
						want = path
						break
					}
				}
				if want != "" {
					break
				}
			}
			if want == "" {
				return nil
			}
			seen[want] = true
			sub, found, err := resolve(want)
			if err != nil {
				return fmt.Errorf("use %s: %w", want, err)
			}
			// A CHILD MODULE IS A BLOCK OF ITS PARENT'S FILE (ADR 0166): paths are
			// a tree, Seg* under the prefix order (ADR 0025), and a file is a node
			// of it, so a block `module X { … }` in the file of P is the child
			// P/X. A path names one module, so P/X is the file P/X.oro or the
			// block X of P.oro, never both.
			file := want
			if !found {
				if k := strings.LastIndex(want, "/"); k > 0 && !PlantChildUnresolved {
					psub, pfound, perr := resolve(want[:k])
					if perr != nil {
						return fmt.Errorf("use %s: %w", want, perr)
					}
					if pfound && hasBlock(psub, want[k+1:]) {
						sub, found, file = psub, true, want[:k]
						seen[file] = true
					}
				}
			}
			if !found {
				unresolved = append(unresolved, want)
				continue // provided by the target, not by a library
			}
			subMods, _, err := partition(sub)
			if err != nil {
				return fmt.Errorf("%s: %w", file, err)
			}
			// THE FILE'S OWN MODULE, its top-level definitions with no header, and
			// its blocks, each the child file/X. The entry file has no path (a
			// program is no module, ADR 0025), so its blocks are absolute.
			// Absolute in a library, a block's visibility depended on LOAD ORDER,
			// `use inner` working only after another `use` had read the file
			// holding it, which a qualified import exists to prevent; relative,
			// `use holder/inner` names the file it reads.
			declared := false
			for _, m := range subMods {
				switch {
				case m.Path == "" && len(m.Defs) == 0:
					// the empty anonymous scope every file starts with
				case m.Path == file:
					declared = true
					mods = append(mods, m)
				case m.Path != "":
					child := file + "/" + m.Path
					if PlantChildAbsolute {
						child = m.Path
					}
					// THE PATH IS A FUNCTION: a child that is also a file is two
					// modules under one path, refused naming both
					if !PlantChildTwiceUnchecked {
						if _, both, err := resolve(file + "/" + m.Path); err == nil && both {
							return fmt.Errorf("%s is two modules: the file %s.oro, and the block `module %s { … }` in %s.oro. "+
								"A path names one module (ADR 0166); rename the block or the file", file+"/"+m.Path, file+"/"+m.Path, m.Path, file)
						}
					}
					m.Path = child
					seen[child] = true
					declared = true
					mods = append(mods, m)
				}
			}
			// and from the other side: a file P/X.oro whose parent P.oro holds
			// a block X
			if file == want && !PlantChildTwiceUnchecked {
				if k := strings.LastIndex(want, "/"); k > 0 {
					if psub, pfound, perr := resolve(want[:k]); perr == nil && pfound && hasBlock(psub, want[k+1:]) {
						return fmt.Errorf("%s is two modules: the file %s.oro, and the block `module %s { … }` in %s.oro. "+
							"A path names one module (ADR 0166); rename the block or the file", want, want, want[k+1:], want[:k])
					}
				}
			}
			if !declared {
				return fmt.Errorf("%s defines nothing: a module reached by `use` is its file's definitions, and this file has none", want)
			}
		}
	}
	if err := closeImports(); err != nil {
		return nil, nil, nil, err
	}
	// `D_T` — the target's own definitions, injected once every library the
	// program uses has been read.
	//
	// A name the library ALSO defines is `▷`: the target's wins, and the program
	// records it so the build can say so, exactly as it says so for a native
	// primitive shadowing a definition. A module the program never uses gets
	// nothing — covering is demand-driven, and a `provides` for a module nobody
	// imports contributes no more than a `prim` for one does.
	// GLUING AND CLOSING ALTERNATE TO A JOINT FIXPOINT. A target's library may
	// `use` a module, which closing the imports then reads or finds provided by
	// the target, and that module may have a target library of its own to glue.
	// Each pass glues every module present or wanted that is not yet glued, then
	// closes the imports; it stops when a pass glues nothing, which it must,
	// since each pass glues at least one of finitely many paths.
	var overridden []string
	trusted := map[string]bool{} // the target's own definitions, which may have addresses (address.go)
	glued := map[string]bool{}
	// A VARIADIC DECLARATION's fixed parameter count, by the qualified name a
	// call resolves to (spec/variadic.md §3): the target's `variadic` forms.
	variadic := map[string]int{}
	cells := map[string]CellDecl{}
	borrows := map[string]BorrowDecl{}
	cbs := map[string][]CallbackArg{}
	segs := map[string][]SegmentArg{}
	for len(dt) > 0 {
		byPath := map[string]*Module{}
		for _, m := range mods {
			byPath[m.Path] = m
		}
		wanted := map[string]bool{}
		for _, u := range unresolved {
			wanted[u] = true
		}
		paths := make([]string, 0, len(dt))
		for path := range dt {
			paths = append(paths, path)
		}
		sort.Strings(paths)
		progress := false
		for _, path := range paths {
			if glued[path] {
				continue
			}
			m, ok := byPath[path]
			if !ok {
				// A TARGET-PROVIDED MODULE: no file declares it, so the target's
				// definitions ARE it (modules.md §4). This is the shape that lets
				// one program pick up a different host binding on each target.
				//
				// ONLY IF THE PROGRAM ASKED FOR IT. A `use` that found no file is
				// exactly how such a module looks, and a path nothing imported is
				// a module this program does not have — injecting it anyway put
				// every library's host binding into every program, and
				// `CheckProgram` reads EVERY definition, so `hello.oro` was
				// refused for a name in tally's Go binding.
				if !wanted[path] {
					continue
				}
				m = newModule(path)
				mods = append(mods, m)
				byPath[path] = m
			}
			glued[path] = true
			m.glued = true
			progress = true
			for _, f := range dt[path] {
				switch f.Kind {
				case "use":
					if prev, dup := m.Uses[f.Alias]; dup && prev != f.Name {
						return nil, nil, nil, fmt.Errorf("a target's `provides … %s { … }` binds %s to %s, "+
							"and the module binds it to %s", path, ShowName(f.Alias), f.Name, prev)
					}
					m.Uses[f.Alias] = f.Name
				case "def":
					trusted[qualify(path, f.Name)] = !f.Fragment || PlantFragmentIsTarget
					if _, dup := m.Defs[f.Name]; dup {
						overridden = append(overridden, qualify(path, f.Name))
					} else {
						m.Order = append(m.Order, f.Name)
					}
					m.Defs[f.Name] = f.Term
				case "sig":
					// A DEFINITION'S HEADER (ADR 0089's terms carry their domain
					// in one), as a module's own `sig` is.
					m.Sigs[f.Name] = f.Sig
				case "variadic":
					variadic[qualify(path, f.Name)] = int(f.Term.Int)
				case "cells":
					d, err := readCellDecl(f.Term)
					if err != nil {
						return nil, nil, nil, fmt.Errorf("%s: %w", qualify(path, f.Name), err)
					}
					cells[qualify(path, f.Name)] = d
				case "segments":
					// a C declaration's segment variant (ADR 0132): (segments
					// "F#seg" same i …), its restricted parameters, of one buffer
					// where same
					if t := f.Term; t.Kind == KApp && len(t.Kids) >= 4 && t.Kids[1].Kind == KStr && t.Kids[2].Kind == KBool {
						sa := SegmentArg{Variant: t.Kids[1].Str, Same: t.Kids[2].IsTrue()}
						for _, k := range t.Kids[3:] {
							sa.Index = append(sa.Index, int(k.Int))
						}
						segs[qualify(path, f.Name)] = append(segs[qualify(path, f.Name)], sa)
					}
				case "callbacks":
					// a host operation's callback parameters (ADR 0143):
					// (callbacks i ordered …), each its index and promise
					for k := 1; k+1 < len(f.Term.Kids); k += 2 {
						cbs[qualify(path, f.Name)] = append(cbs[qualify(path, f.Name)],
							CallbackArg{Index: int(f.Term.Kids[k].Int),
								Ordered: f.Term.Kids[k+1].Int&1 != 0, Kept: f.Term.Kids[k+1].Int&2 != 0})
					}
				case "borrows":
					d, err := readBorrowDecl(f.Term)
					if err != nil {
						return nil, nil, nil, fmt.Errorf("%s: %w", qualify(path, f.Name), err)
					}
					borrows[qualify(path, f.Name)] = d
				default:
					return nil, nil, nil, fmt.Errorf("a target's `provides … %s { … }` may hold `use` and "+
						"definitions; got a %s", path, f.Kind)
				}
			}
		}
		if !progress {
			break
		}
		if err := closeImports(); err != nil {
			return nil, nil, nil, err
		}
	}

	// An `export` or a `sig` naming nothing was silently dropped, because both
	// were read off m.Order — the list of DEFINITIONS. A misspelled export left
	// a program with no entry points, and build then reported the absence of a
	// `main` it could see two lines above.
	for _, m := range mods {
		var noDef []string
		for n := range m.Exports {
			if _, ok := m.Defs[n]; !ok {
				noDef = append(noDef, n)
			}
		}
		if len(noDef) > 0 {
			sort.Strings(noDef)
			return nil, nil, nil, fmt.Errorf("%s exports %s, which it does not define",
				modLabel(m.Path), strings.Join(noDef, ", "))
		}
		for n := range m.Pub {
			if _, ok := m.Defs[n]; !ok && !isSumMember(m, n) {
				noDef = append(noDef, n)
			}
		}
		if len(noDef) > 0 {
			sort.Strings(noDef)
			return nil, nil, nil, fmt.Errorf("%s makes %s `pub`, which it does not define",
				modLabel(m.Path), strings.Join(noDef, ", "))
		}
		noDef = nil
		for n := range m.Sigs {
			if _, ok := m.Defs[n]; !ok {
				noDef = append(noDef, n)
			}
		}
		if len(noDef) > 0 {
			sort.Strings(noDef)
			return nil, nil, nil, fmt.Errorf("%s states a header for %s but gives no body: %s",
				modLabel(m.Path), ShowName(noDef[0]), strings.Join(ShowNames(noDef), ", "))
		}
	}

	// `case` expands here, before name resolution, and with EVERY module in
	// scope. That is the reason it is not reader sugar like `match`: the reader
	// sees one file, and an error type is declared in another. Its patterns are
	// resolved in the module that wrote them (sumRef).
	byPath := map[string]*Module{}
	sums := map[string]*Sum{}
	for k, s := range langSums {
		sums[k] = s
	}
	for _, m := range mods {
		byPath[m.Path] = m
		for _, sum := range m.Sums {
			k := sumKey(m.Path, sum)
			if _, own := langSums[k]; own {
				return nil, nil, nil, fmt.Errorf("%s declares the variant %s, which is the language's "+
					"own. The main module's names are unqualified, like the language's, so they "+
					"would be one name; declare it in a `module … { … }`, where it shadows the "+
					"language's", modLabel(m.Path), ShowSet(sum.Name))
			}
			sums[k] = sum
		}
	}
	for _, m := range mods {
		look := func(sp string) (ctorRef, error) { return m.constructor(sp, byPath, mods) }
		for n, body := range m.Defs {
			x, err := expandCase(body, look)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("%s: %w", qualify(m.Path, n), err)
			}
			m.Defs[n] = x
		}
	}
	// AND OVER BARE ENTRY TERMS, which this loop did not reach. A `case` inside
	// a `(def …)` expanded and the identical `case` written at top level did
	// not — it stayed an application of an unbound name and reduced to a stuck
	// term rather than an error. A construct that works in one position and
	// silently does not in another is the shape of bug this repository keeps
	// finding; every real program puts its code in a `def`, which is why it was
	// never seen.
	for i := range entries {
		m := entries[i].mod
		look := func(sp string) (ctorRef, error) { return m.constructor(sp, byPath, mods) }
		x, err := expandCase(entries[i].term, look)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("%s: %w", modLabel(entries[i].mod.Path), err)
		}
		entries[i].term = x
	}

	// A PROGRAM CANNOT YET NAME ITS OWN SET (spec/typevalues.md §1). A type in a
	// sig that names one of the program's definitions has no set to denote
	// before step 2, and the checker read it as an opaque type: refused at its
	// first use, or printed as an unknown host type (du-2026-10-14). Refused
	// here, at the sig, by its own name.
	for _, m := range mods {
		for n, sig := range m.Sigs {
			for _, ty := range sigTypes(sig) {
				if def, ok := m.definitionNamed(ty, byPath); ok {
					return nil, nil, nil, fmt.Errorf("%s: its header names %s, a definition, as a set; "+
						"a program cannot yet name its own set (spec/typevalues.md §1, step 2 of §10), "+
						"so write the set where it is used, as 0..255", ShowName(qualify(m.Path, n)), ShowName(def))
				}
			}
		}
	}

	// A SUM IN A SIGNATURE is the product of its tag and its payload, which is
	// the whole representation story: `(sig f ((n int)) result)` becomes two
	// results, and two results are already Go's multiple return, Java's record,
	// JavaScript's object and x86's rax/rdx (values.md). Nothing new is emitted
	// on any target, and Go's own `(T, error)` idiom IS this shape.
	for _, m := range mods {
		for n, sig := range m.Sigs {
			q := qualify(m.Path, n)
			// A SUM AT AN ENTRY POINT'S PARAMETER is not built: there the tag
			// crosses to a caller of another language, as the tag and its slots
			// curried into several parameters, an ABI of its own (sums.md §6).
			// A definition that is no entry point is reduced away, and a sum
			// with it, as any value is: its parameter's set is a membership claim
			// at each call (ADR 0154), and a sum needs no representation there.
			for _, pm := range sig.Params {
				if _, _, applied := Applied(pm.Type); applied && (m.Exports[n] || PlantSumParamRefused) {
					return nil, nil, nil, fmt.Errorf("%s's parameter %s ∈ %s is a variant, and %s is an entry point: a "+
						"variant crosses an entry point as a result, its tag and its slots, and as a parameter it is "+
						"not built. Inside the program a definition may take one", ShowName(q), ShowName(pm.Name),
						ShowSet(pm.Type), ShowName(q))
				}
			}
			if len(sig.Results) > 0 {
				// A PRODUCT WITH A SUM AMONG ITS FACTORS: each sum is its tag and
				// its slots, and a product of products is their concatenation
				// (products.md, flattened by currying), so the factors are
				// flattened in order (ADR 0112's windows ReadAt, (n, r)).
				var flat []string
				var tags []*TagSet
				changed := false
				places := map[string]string{} // a claim's component, by its place once flattened
				for j, r := range sig.Results {
					inst, err := m.instance(q, r, byPath)
					if err != nil {
						return nil, nil, nil, err
					}
					places[ResultComponent(j)] = ResultComponent(len(flat))
					if inst != nil && mentionsName(sig.Ensures, ResultComponent(j)) {
						return nil, nil, nil, fmt.Errorf("%s's `ensure` names a result that is a variant, %s, whose value is its "+
							"tag and its slots: a claim on it is not built", ShowName(q), ShowSet(r))
					}
					if inst == nil {
						flat = append(flat, r)
						tags = append(tags, nil)
						continue
					}
					changed = true
					flat = append(append(flat, "int"), inst.slots...)
					tags = append(append(tags, inst.sum.TagSet(inst.key)), make([]*TagSet, len(inst.slots))...)
				}
				if changed {
					sig.Results, sig.Tags = flat, tags
					sig.Ensures = renameFree(sig.Ensures, places)
				}
				continue
			}
			inst, err := m.instance(q, sig.Result, byPath)
			if err != nil {
				return nil, nil, nil, err
			}
			if inst == nil {
				continue
			}
			// A SUM CROSSING A BOUNDARY is its tag and its slots (data.md
			// §5.5.5), one result each: the representation every constructor
			// already builds, with a slot its tag does not select holding the
			// zero of that slot's type.
			sig.Result = ""
			sig.Results = append([]string{"int"}, inst.slots...)
			sig.Tags = []*TagSet{inst.sum.TagSet(inst.key)}
		}
	}

	// A HOST SET WRITTEN THROUGH ITS IMPORT is the set of the module the alias
	// names, `strings.Replacer` ↦ `go/strings.Replacer`: ρ_m for a set atom, as
	// for a term (spec/typevalues.md §1a, ADR 0073). After the step above,
	// which resolved a variant crossing a boundary into its tag and slots.
	for _, m := range mods {
		// and A CLAIM IN A BODY, (the "windef.RECT" e), names its set through
		// the same import: resolved, a record set a target declares is found
		// by its definition (splitRecordClaim), where the alias's spelling was
		// no set at all and `box ∈ windef.RECT = record { … }` reached a C call
		// as a claimed tuple (book-2026-11-20)
		if !PlantClaimAliasUnresolved {
			for n, d := range m.Defs {
				m.Defs[n] = m.resolveAscriptions(d)
			}
		}
		for _, sig := range m.Sigs {
			res := func(ty string) string { return m.resolveSetAliases(ty) }
			sig.Result = res(sig.Result)
			for i := range sig.Results {
				sig.Results[i] = res(sig.Results[i])
			}
			for i := range sig.Params {
				sig.Params[i].Type = res(sig.Params[i].Type)
			}
		}
	}

	p := NewProgram()
	sort.Strings(unresolved)
	p.Unresolved = unresolved
	p.TargetDefined = overridden
	p.Sums = sums
	// The language's declarations are in the program ONCE, unqualified, which is
	// the spelling the compiler already produces — β on a map literal builds
	// `some` and `none` wherever the read occurs. A module finds them after its
	// own declarations because `resolve` leaves a name it does not define bare.
	// A DEFINITION INTRODUCES A FRESH NAME (a definitional extension: Shoenfield
	// 1967, §4.6). Σ_L, the language's signature, is the names J's reader emits
	// bare, so a module defining one does not extend the theory, it redefines a
	// symbol of it: resolution would capture every use of the construct in that
	// module (`if c { a } else { b }` reached the module's `if`, and a function
	// answered 7 whatever its argument), and in the root δ would ignore it beside
	// the target's (ADR 0002's ▷), a definition with no effect. Both are refused.
	for _, m := range mods {
		for _, n := range m.Order {
			if LanguageSignature[n] && !(PlantLiteralsDefinable && (n == "true" || n == "false")) {
				return nil, nil, nil, fmt.Errorf("%s defines %s, which is the language's own: J's reader "+
					"writes its constructs with these names (`if c { a } else { b }` is `if`, `a + b` is "+
					"`+`), so a definition would capture them in its module or be ignored beside the "+
					"target's. A definition introduces a fresh name; choose another",
					modLabel(m.Path), ShowName(n))
			}
		}
	}
	langOrder, langDefs := OptionSum().Defs("option")
	for _, n := range langOrder {
		p.Defs[n] = langDefs[n]
		p.Order = append(p.Order, n)
	}
	// THE PROGRAM'S SIGNATURE AND THE TARGET'S REALIZATION ARE KEPT APART (ADR 0161).
	for _, m := range mods {
		m.keepApart(th)
	}
	for _, m := range mods {
		for _, n := range m.Order {
			body, err := m.resolve(m.Defs[n], map[string]bool{}, mods)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("%s: %w", qualify(m.Path, n), err)
			}
			q := m.qualified(n)
			if _, own := langDefs[q]; own {
				return nil, nil, nil, fmt.Errorf("%s defines %s, which is the language's own. The main "+
					"module's names are unqualified, like the language's, so they would be one "+
					"name; define it in a `module … { … }`, where it shadows the language's",
					modLabel(m.Path), ShowName(q))
			}
			if _, dup := p.Defs[q]; dup {
				return nil, nil, nil, fmt.Errorf("%s is defined twice", q)
			}
			p.Defs[q] = body
			p.Order = append(p.Order, q)
		}
	}
	for _, m := range mods {
		for n, sig := range m.Sigs {
			p.Sigs[m.qualified(n)] = m.qualifySig(sig)
		}
	}
	for _, m := range mods {
		if !entryPaths[m.Path] {
			continue // a library's exports are not the program's entry points
		}
		for _, n := range m.Order {
			if m.Exports[n] {
				p.Exports = append(p.Exports, m.qualified(n))
				// AN ENTRY POINT'S HEADER IS THE HOST'S INTERFACE (integers-boundary
				// §2): its parameters are what the host passes, nothing proved
				if sig := p.Sigs[m.qualified(n)]; sig != nil {
					c := *sig
					c.Entry = true
					p.Sigs[m.qualified(n)] = &c
				}
			}
		}
	}
	terms := make([]*Term, 0, len(entries))
	for _, e := range entries {
		t, err := e.mod.resolve(e.term, map[string]bool{}, mods)
		if err != nil {
			return nil, nil, nil, err
		}
		terms = append(terms, t)
	}
	var spread []string
	for _, m := range mods {
		if _, ok := m.Defs[SpreadName]; ok {
			spread = append(spread, modLabel(m.Path))
		}
	}
	return p, terms, &Resolved{Variadic: variadic, Cells: cells, Borrows: borrows, Callbacks: cbs, Segments: segs, trusted: trusted, spread: spread}, nil
}

// CheckSpread refuses a module that defines the language's spread.
func (r *Resolved) CheckSpread() error {
	for _, m := range r.spread {
		return fmt.Errorf("%s defines %s, which is the language's: `f(xs...)` passes a "+
			"table as a variadic call's arguments (spec/variadic.md)", m, SpreadName)
	}
	return nil
}

// CheckAddresses refuses a program that has an address (ADR 0084, address.go).
func (r *Resolved) CheckAddresses(th TargetTheory) error {
	return noAddresses(r.Program, r.Terms, r.trusted, th)
}

// lower is the old compiler's: the passes that write state, records, segments and variadic calls in the term.
func (r *Resolved) lower(th TargetTheory) (*Program, []*Term, error) {
	p, terms := r.Program, r.Terms
	variadic, cells, borrows, cbs, segs := r.Variadic, r.Cells, r.Borrows, r.Callbacks, r.Segments
	var err error
	// A PROGRAM HAS NO ADDRESSES (ADR 0084, address.go)
	if err := r.CheckAddresses(th); err != nil {
		return nil, nil, err
	}
	// A SPEC IS THE LOGIC'S (ADR 0200, spec.go)
	if err := specClaims(p, terms, th); err != nil {
		return nil, nil, err
	}
	// A DEFINITION'S `ensure` IS A FACT OF ITS CALLER (ensured.go): as the program's
	// headers and bindings are written, before any of them is flattened.
	terms = ensuredCalls(p, terms)
	// A RECORD IN A HEADER IS CURRIED (ADR 0128 item 7, record.go): after
	// resolution, so a definition's name is its qualified one; before every
	// pass that reads a header, so none meets a record there.
	if terms, err = curryRecords(p, terms); err != nil {
		return nil, nil, err
	}
	// VARIADIC CALLS, once, after resolution (spec/variadic.md §3): a call's
	// trailing arguments become the list. Every definition and every entry term.
	if err := r.CheckSpread(); err != nil {
		return nil, nil, err
	}
	p.Variadic = variadic
	// CELLS, after the arms they flow through exist and after resolution,
	// where a call names the declaration whose cell parameters it fills
	// (core/cell.go, spec/local.md §3, §5); before the variadic rewrite, which
	// then gathers a call's references into its list like any arguments.
	p.Cells = cells
	// A TUPLE TAKEN APART WHERE IT IS WRITTEN IS ITS BINDINGS (core/place.go)
	for _, q := range p.Order {
		p.Defs[q] = tuplesOpened(p.Defs[q], new(int))
	}
	for i, t := range terms {
		terms[i] = tuplesOpened(t, new(int))
	}
	// BORROWS (spec/local.md §2.1): the target's declarations, and every
	// definition whose body is a borrow scope. Whether a body is a unit depends
	// on its callees', so the definitions' are a least fixpoint: a body starts
	// with a result and loses it once every tail is known to be a unit.
	borrowed := func() {
		for changed := true; changed; {
			changed = false
			for _, q := range p.Order {
				d, ok := BorrowsOf(p.Defs[q], borrows, p.declaresProduct(q))
				if !ok {
					continue
				}
				if old, seen := borrows[q]; !seen || old.Results != d.Results {
					borrows[q] = d
					changed = true
				}
			}
		}
	}
	borrowed()
	// A CELL A CALLBACK CAPTURES IS ITS SLOT (ADR 0133, core/slot.go), and a
	// definition's cell parameter a reference: before the state translation.
	if err := keptCells(p, cbs); err != nil {
		return nil, nil, p.unprovided("", nil, th, err)
	}
	if err := slotCells(p); err != nil {
		return nil, nil, p.unprovided("", nil, th, err)
	}
	borrowed() // and the value variants it made
	// A SEGMENT AT A DEFINITION IS THE DEFINITION RESTRICTED (core/segdef.go), first, since
	// its body hands the segment on to what a declaration's variant takes.
	terms = segmentDefs(p, borrows, terms)
	// A SEGMENT AT A C CALL IS ITS PROJECTIONS (ADR 0132), before the state
	// translation, so a borrowed buffer's segment is the buffer borrowed.
	if len(segs) > 0 && !PlantSegmentsLate {
		for _, q := range p.Order {
			p.Defs[q] = segmentCalls(p.Defs[q], segs)
		}
		for i, t := range terms {
			terms[i] = segmentCalls(t, segs)
		}
	}
	for _, q := range p.Order {
		if err := lentSegment(p.Defs[q], borrows); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", q, err)
		}
	}
	for _, t := range terms {
		if err := lentSegment(t, borrows); err != nil {
			return nil, nil, err
		}
	}
	// A PURE ARROW'S ARGUMENT IS PURE (ADR 0178), checked before the state
	// translation expands a definition applied to a λ that writes a cell
	// (ADR 0144), after which no λ is left to ask
	for _, q := range p.Order {
		if err := pureArrowArgs(p.Defs[q], p.Sigs); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", q, err)
		}
	}
	for _, t := range terms {
		if err := pureArrowArgs(t, p.Sigs); err != nil {
			return nil, nil, err
		}
	}
	for _, q := range p.Order {
		p.Defs[q] = arrowDomains(p.Defs[q], p.Sigs)
	}
	for i, t := range terms {
		terms[i] = arrowDomains(t, p.Sigs)
	}
	for _, q := range p.Order {
		t, err := translateCells(p.Defs[q], cells, borrows, cbs, p.Defs, p.declaresProduct(q))
		if err != nil {
			return nil, nil, p.unprovided(q, p.Defs[q], th, fmt.Errorf("%s: %w", q, err))
		}
		p.Defs[q] = t
	}
	for i, t := range terms {
		out, err := translateCells(t, cells, borrows, cbs, p.Defs, false)
		if err != nil {
			return nil, nil, p.unprovided("", t, th, err)
		}
		terms[i] = out
	}
	for _, q := range p.Order {
		t, err := variadicCalls(p.Defs[q], variadic, false)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", q, err)
		}
		p.Defs[q] = t
	}
	for i, t := range terms {
		out, err := variadicCalls(t, variadic, false)
		if err != nil {
			return nil, nil, err
		}
		terms[i] = out
	}
	return p, terms, nil
}

// SpreadName is the form that passes a table as a variadic call's list, Go's
// `xs...` (spec/variadic.md).
const SpreadName = "spread"

// variadicCalls rewrites every call of a variadic declaration in t, whose
// fixed parameter counts v holds by qualified name (spec/variadic.md §3):
//
//	(f x₁ … xₖ a₁ … aₙ)      ⟶  (f x₁ … xₖ (array a₁ … aₙ))     the word a₁⋯aₙ
//	(f x₁ … xₖ (spread xs))  ⟶  (f x₁ … xₖ xs)                  a word one has
//
// A variadic f is a function of a list, f : X × T* → B, and a call with
// arguments is f applied to the word they spell: Go's spec builds "a new slice
// … whose successive elements are the actual arguments". `spread` stands only
// as a variadic call's sole list argument; mayspread says this term is one.
func variadicCalls(t *Term, v map[string]int, mayspread bool) (*Term, error) {
	if t == nil {
		return t, nil
	}
	isSpread := func(x *Term) bool {
		return x.Kind == KApp && len(x.Kids) > 0 && x.Kids[0].Kind == KName && x.Kids[0].Name == SpreadName
	}
	if isSpread(t) {
		if !mayspread {
			return nil, fmt.Errorf("%s: `xs...` passes a table as a variadic call's list, and stands "+
				"only as that call's argument after its fixed ones (spec/variadic.md)", ShowTerm(t))
		}
		if len(t.Kids) != 2 {
			return nil, fmt.Errorf("%s: `xs...` spreads one table", ShowTerm(t))
		}
		return variadicCalls(t.Kids[1], v, false)
	}
	if len(t.Kids) == 0 {
		return t, nil
	}
	k, variadic := -1, false
	if t.Kind == KApp && t.Kids[0].Kind == KName {
		k, variadic = v[t.Kids[0].Name]
	}
	if !variadic {
		out := *t
		out.Kids = make([]*Term, len(t.Kids))
		for i, c := range t.Kids {
			x, err := variadicCalls(c, v, false)
			if err != nil {
				return nil, err
			}
			out.Kids[i] = x
		}
		return &out, nil
	}
	name, args := t.Kids[0].Name, t.Kids[1:]
	if len(args) < k {
		return nil, fmt.Errorf("%s takes %d argument(s) before its list, and is given %d", ShowName(name), k, len(args))
	}
	kids := []*Term{t.Kids[0]}
	for _, a := range args[:k] {
		x, err := variadicCalls(a, v, false)
		if err != nil {
			return nil, err
		}
		kids = append(kids, x)
	}
	rest := args[k:]
	if len(rest) == 1 && isSpread(rest[0]) {
		x, err := variadicCalls(rest[0], v, true)
		if err != nil {
			return nil, err
		}
		return &Term{Kind: KApp, Kids: append(kids, x)}, nil
	}
	word := []*Term{Name("array")}
	for _, a := range rest {
		if isSpread(a) {
			return nil, fmt.Errorf("%s: `xs...` is the whole list of %s, so it stands alone after "+
				"the fixed arguments (spec/variadic.md)", ShowTerm(t), ShowName(name))
		}
		x, err := variadicCalls(a, v, false)
		if err != nil {
			return nil, err
		}
		word = append(word, x)
	}
	return &Term{Kind: KApp, Kids: append(kids, &Term{Kind: KApp, Kids: word})}, nil
}

type entry struct {
	mod  *Module
	term *Term
}

// OptionSum is the language's own `option`: ONE declaration, in `lang`, seen by
// every module after its own declarations (spec/data.md §5.5.1). It was a copy
// injected into every module, and the copies had to be reconciled by name
// wherever two met; with one declaration there is nothing to reconcile.
//
// A map read is `(option V)` (maps.md §4), and the compiler is what produces
// it — from β-tab on a literal, or from the host's own fallible read at a
// boundary. So `some` and `none` have to resolve in whatever module the read
// occurs in, and a program cannot be asked to import them any more than it can
// be asked to import `if`.
//
// It is an ORDINARY sum, so nothing downstream learns that maps exist: the
// constructors are definitions, and qualification, imports, δ, the occurrence
// counter and `case`'s reader desugaring all apply unchanged (sums.md).
//
// The Church encoding is polymorphic in the payload — `some = λp.λk. k 0 p` —
// so one declaration serves every V, and reduction has already made the term
// monomorphic by the time anything asks.
//
// It is `(variant (option T) (some T) none)`: a type constructor of one
// parameter, so a signature writes `(option int)` and the payload is found by
// substitution (spec/data.md §5.5.3). Inside a program the argument is never
// needed, because reduction inlines the constructor and the checker sees the
// payload's own type.
func OptionSum() *Sum {
	// `some` is the success constructor (spec/errors.md §2), so `try` reads a
	// map: (try (some v) (m k) …). Not relevant: a read may be ignored.
	return &Sum{Name: "option", Params: []string{"T"}, Variants: []Variant{
		{Name: "some", Payload: "T"},
		{Name: "none"},
	}, Success: "some"}
}

// LanguageSignature is Σ_L, the names the language owns: the ones J's reader and
// Load's expansions emit unqualified, so that no module may define one. It is
// the program's side of the rule a target file meets (emit's coreNames and
// langOps, which a test holds inside this set): a construct promoted to the
// language works on every target, and neither a target nor a program may
// declare it.
var LanguageSignature = map[string]bool{
	// the Boolean literals (ADR 0017): a term kind of their own, so a
	// definition of `true` is read by nothing, accepted and ignored (book
	// finding 20)
	"true": true, "false": true,
	// control and binding (ADR 0015, 0017). Not `and`, `or`, `not` or `cond`
	// (ADR 0160): J writes the connectives `&&`, `||` and `!`, which D makes
	// `if`, so no reader or expansion emits the names, nothing gives them a
	// meaning, and a program may define them as any fresh name
	"if": true, "let": true, "loop": true,
	// the integer operators and equality (ADR 0026, match.md)
	"=": true, "+": true, "-": true, "*": true, "/": true, "%": true,
	"<": true, "<=": true, ">": true, ">=": true,
	// the Boolean operations, the shifts and the Euclidean remainder (ADR 0082)
	"&": true, "|": true, "⊕": true, "~": true, "<<": true, ">>": true, "mod": true,
	// the power, the monoid homomorphism n ↦ xⁿ of (ℕ, +) into (ℤ, ·) (ADR 0185)
	"^": true,
	// the rounding and the real quotient at its root (ADR 0086, numbers.md §3)
	RoundName: true, QuoName: true,
	// tables, buffers and maps (tables.md, maps.md, ADR 0018)
	"array": true, "table": true, "len": true, "alloc": true, "build": true, "set": true,
	"map": true, "build-map": true, "insert": true, "keys": true,
	// strings (string-operations.md)
	"concat": true, "string-of": true, "nulfree": true, "ascii": true,
	// valid UTF-8 and its inclusion into Σ* (ADR 0112, strings.md §11)
	"utf8-valid": true, "utf8-decode": true, "utf8-encode": true,
	// a range on a term, the discard, and the crash `expect` expands into
	AscribeName: true, IgnoreName: true, "abandon": true, TypingName: true,
	// the least and greatest elements of a range, static (ADR 0084's build)
	"inf": true, "sup": true,
}

// declaresProduct reports a header whose result is a product of several
// factors, A₁ × … × Aₙ (ADR 0112).
func declaresProduct(s *Sig) bool { return s != nil && len(s.Results) > 1 }

// langSums are `lang`'s variant types, by key. The key of a `lang` declaration
// is its bare name, qualify("", name), which is why the main module — also
// unqualified — may not declare one.
var langSums = map[string]*Sum{"option": OptionSum()}

func newModule(path string) *Module {
	return &Module{Path: path, Uses: map[string]string{},
		Exports: map[string]bool{}, Pub: map[string]bool{}, Defs: map[string]*Term{},
		Sigs: map[string]*Sig{}, Sums: map[string]*Sum{}}
}

// partition splits a form list into module scopes. A file with no `(module …)`
// is one anonymous root module, which is why every existing program still loads.
func partition(forms []Form) ([]*Module, []entry, error) {
	root := newModule("")
	mods := []*Module{root}
	byPath := map[string]*Module{"": root}
	cur := root
	var entries []entry

	for _, f := range forms {
		switch f.Kind {
		case "module":
			m, ok := byPath[f.Name]
			if !ok {
				m = newModule(f.Name)
				mods = append(mods, m)
				byPath[f.Name] = m
			}
			cur = m
		case "use":
			if prev, ok := cur.Uses[f.Alias]; ok && prev != f.Name {
				return nil, nil, fmt.Errorf("%s binds %s to both %s and %s — "+
					"give one of them a different alias, `use … as …`",
					modLabel(cur.Path), ShowName(f.Alias), prev, f.Name)
			}
			cur.Uses[f.Alias] = f.Name
		case "sig":
			cur.Sigs[f.Name] = f.Sig
		case "export":
			for _, n := range f.Names {
				cur.Exports[n] = true
			}
		case "pub":
			cur.HasPub = true
			for _, n := range f.Names {
				cur.Pub[n] = true
			}
		case "def":
			if _, dup := cur.Defs[f.Name]; dup {
				return nil, nil, fmt.Errorf("%s is defined twice", qualify(cur.Path, f.Name))
			}
			cur.Defs[f.Name] = f.Term
			cur.Order = append(cur.Order, f.Name)
		case "provides":
			// A target fragment in a library file: read by emit.loadProvides, and
			// not part of the program (target-system.md §8).
		case "sum":
			// A sum declaration is DEFINITIONS. The constructors become ordinary
			// defs, so qualification, imports, delta and the occurrence counter
			// all apply without anything downstream learning that sums exist.
			if _, dup := cur.Sums[f.Name]; dup {
				return nil, nil, fmt.Errorf("sum %s is declared twice", qualify(cur.Path, f.Name))
			}
			cur.Sums[f.Name] = f.Sum
			order, defs := f.Sum.Defs(sumKey(cur.Path, f.Sum))
			for _, n := range order {
				if _, dup := cur.Defs[n]; dup {
					return nil, nil, fmt.Errorf("%s is defined twice — sum %s declares a "+
						"variant of that name", qualify(cur.Path, n), f.Name)
				}
				cur.Defs[n] = defs[n]
				cur.Order = append(cur.Order, n)
			}
		case "prim", "target":
			return nil, nil, fmt.Errorf(
				"a program cannot declare %s; primitives are declared in targets/NAME.oro", f.Kind)
		case "term":
			entries = append(entries, entry{mod: cur, term: f.Term})
		}
	}
	return mods, entries, nil
}

// resolve rewrites every name in a term to its fully qualified form.
//
// Three cases, and the third is the one that keeps λ-bound variables safe: a
// name bound by an enclosing abstraction is never qualified, however it is
// spelled.
func (m *Module) resolve(t *Term, bound map[string]bool, mods []*Module) (*Term, error) {
	switch t.Kind {
	case KInt, KDec, KStr, KBool, KBound:
		return t, nil

	case KName:
		if bound[t.Name] {
			return t, nil
		}
		// A RANGE IS A STATIC VALUE (spec/typevalues.md §1): it may be an
		// argument, consumed by staging, `inf` and `sup` (ADR 0084's build:
		// lib/bytes' codec). Law S refuses one a residual still holds (staged).
		if t.Name == ".." {
			return t, nil
		}
		if err := setInTerm(t.Name); err != nil {
			// A SET IS A VALUE OF THE LOGIC, which never prints (ADR 0049). Until
			// this, `..` was read as a path and refused as "`` is not imported".
			return nil, err
		}
		if i := strings.Index(t.Name, "."); i >= 0 {
			alias, rest := t.Name[:i], t.Name[i+1:]
			// THE BINDER DECIDES WHAT a.b IS (ADR 0128 item 3): a value bound by
			// an enclosing abstraction is projected, r.l is (#get "l" r), and a
			// module is qualified. One namespace (spec/typevalues.md §2), so a
			// local binder shadows an import's alias as it shadows any name.
			if bound[alias] && !PlantProjectionAsImport {
				r := Name(alias)
				for _, l := range strings.Split(rest, ".") {
					r = &Term{Kind: KApp, Kids: []*Term{Name(GetName), Str(l), r}}
				}
				return r, nil
			}
			path, ok := m.Uses[alias]
			if !ok {
				// A qualified name in SOURCE always names an import. Letting
				// this fall through silently made `(use …)` a no-op whenever
				// the alias happened to equal the module path — `io.print-line`
				// resolved to itself and worked with no import at all, which
				// is precisely the "meaning depends on what is in scope"
				// that qualified imports exist to prevent (modules.md §3).
				return nil, fmt.Errorf("%s is not imported: add `use %s` or `use PATH as %s`",
					ShowName(alias), alias, ShowName(alias))
			}
			if err := checkExported(mods, path, rest); err != nil {
				return nil, err
			}
			return Name(qualify(path, rest)), nil
		}
		if _, ok := m.Defs[t.Name]; ok {
			return Name(m.qualified(t.Name)), nil
		}
		if m.hidden != nil && m.hidden(t.Name) {
			// the same refusal on a target that holds the name and on one that
			// does not: R_T is not in the program's signature, so to the program
			// the two are one case
			return nil, fmt.Errorf("%s is not bound — it is not a parameter, not a definition, "+
				"and not a primitive on this target", ShowName(t.Name))
		}
		return t, nil // a primitive, or free

	case KFn:
		inner := make(map[string]bool, len(bound)+len(t.Params))
		for k := range bound {
			inner[k] = true
		}
		for _, p := range t.Params {
			inner[p] = true
		}
		b, err := m.resolve(t.Body(), inner, mods)
		if err != nil {
			return nil, err
		}
		return Fn(t.Params, b), nil
	}

	kids := make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		r, err := m.resolve(k, bound, mods)
		if err != nil {
			return nil, err
		}
		kids[i] = r
	}
	return &Term{Kind: KApp, Kids: kids}, nil
}

// constructor is ρ_m on a constructor's spelling — the rule `resolve` applies to
// every other name, applied to a `case` pattern (sumRef). `c` is looked up in
// m's own declarations, `alias.c` in the module the alias imports, and nothing
// else is in scope: a constructor another module declares is reachable only
// through a `use`, exactly as a function it defines is.
func (m *Module) constructor(sp string, byPath map[string]*Module, mods []*Module) (ctorRef, error) {
	owner, local, err := m.scope(sp, byPath)
	if err == nil && owner != m {
		err = checkExported(mods, owner.Path, local)
	}
	if err != nil {
		return ctorRef{}, err
	}
	for _, s := range owner.Sums {
		if s.has(local) {
			return ctorRef{ref: sumRef{key: sumKey(owner.Path, s), sum: s},
				local: local, tag: sp + "#tag"}, nil
		}
	}
	if owner == m {
		for k, s := range langSums {
			if s.has(sp) {
				return ctorRef{ref: sumRef{key: k, sum: s}, local: sp, tag: sp + "#tag"}, nil
			}
		}
		for _, other := range mods {
			for _, s := range other.Sums {
				if other != m && s.has(sp) {
					return ctorRef{}, fmt.Errorf("case: %s is not a constructor in %s; it is "+
						"declared by %s in %s — import that module and write the pattern "+
						"through its alias, as for any name it defines",
						sp, modLabel(m.Path), sumKey(other.Path, s), modLabel(other.Path))
				}
			}
		}
	}
	return ctorRef{}, fmt.Errorf("case: %s is not a constructor of any variant type in scope. "+
		"A variant type is declared `set S = 'c(T) ∪ …` (ADR 0064 item 7)", tagJ(sp))
}

// instance resolves a result type that may be a variant type INSTANCE: a bare
// name for a declaration of no parameters, `F(A⃗)` for one of |A⃗|. It returns
// nil for a type that is not a variant at all, and the substituted declaration
// keyed applicatively, `a.result(int, string)`, for one that is.
func (m *Module) instance(q, ty string, byPath map[string]*Module) (*sumRef, error) {
	head, args, applied := Applied(ty)
	if !applied {
		head = ty
	}
	ref, ok := m.sumType(head, byPath)
	switch {
	case !ok && applied:
		return nil, fmt.Errorf("%s returns %s, but %s is not a parameterised variant type in "+
			"scope. Several results are a product, A × B (spec/data.md §10)", ShowName(q), ShowSet(ty), ShowSet(head))
	case !ok:
		return nil, nil
	case len(args) != len(ref.sum.Params) && !applied:
		return nil, fmt.Errorf("%s returns %s, which takes %d type argument%s — write (%s %s) "+
			"with its argument%s (spec/data.md §5.5.3)", q, head, len(ref.sum.Params),
			plural(len(ref.sum.Params), "", "s"), head, strings.Join(ref.sum.Params, " "),
			plural(len(ref.sum.Params), "", "s"))
	case len(args) != len(ref.sum.Params):
		return nil, fmt.Errorf("%s returns %s, but %s takes %d type argument%s, not %d",
			q, ty, ref.key, len(ref.sum.Params), plural(len(ref.sum.Params), "", "s"), len(args))
	}
	if !applied {
		ref.slots = ref.sum.SlotTypes(nil)
		return &ref, nil
	}
	return &sumRef{key: ref.key + "(" + strings.Join(args, ", ") + ")",
		sum: ref.sum.instantiate(args), slots: ref.sum.SlotTypes(args)}, nil
}

// sumType is ρ_m on a type spelling that may name a variant type: `result` in
// m's own declarations, `alias.result` through a `use`.
func (m *Module) sumType(sp string, byPath map[string]*Module) (sumRef, bool) {
	owner, local, err := m.scope(sp, byPath)
	if err != nil {
		return sumRef{}, false
	}
	if s, ok := owner.Sums[local]; ok {
		return sumRef{key: sumKey(owner.Path, s), sum: s}, true
	}
	if s, ok := langSums[sp]; ok && owner == m {
		return sumRef{key: sp, sum: s}, true
	}
	return sumRef{}, false
}

// definitionNamed reports whether a name written in one of m's signatures as a
// type resolves to a definition of the program, m's own or, through a `use`, an
// imported module's, and that definition's qualified name. A name ρ_m cannot
// resolve is not this rule's to judge.
func (m *Module) definitionNamed(sp string, byPath map[string]*Module) (string, bool) {
	owner, local, err := m.scope(sp, byPath)
	if err != nil || owner == nil {
		return "", false
	}
	if _, ok := owner.Defs[local]; ok {
		return qualify(owner.Path, local), true
	}
	return "", false
}

// sigTypes lists the names a signature writes in its types, parameters and
// results: every word of a canonical type spelling (`array int 0 255`,
// `result(FileInfo, error)`) that is neither a number nor an open element.
func sigTypes(sig *Sig) []string {
	tys := []string{sig.Result}
	tys = append(tys, sig.Results...)
	for _, pm := range sig.Params {
		tys = append(tys, pm.Type)
	}
	var names []string
	for _, ty := range tys {
		for _, w := range strings.FieldsFunc(ty, func(r rune) bool {
			return r == ' ' || r == '(' || r == ')' || r == ','
		}) {
			if w[0] == '?' || w[0] == '-' || (w[0] >= '0' && w[0] <= '9') {
				continue
			}
			names = append(names, w)
		}
	}
	return names
}

// scope is the half of ρ_m every namespace shares: a spelling names a member of
// m itself, or `alias.x` a member of the module the alias imports.
func (m *Module) scope(sp string, byPath map[string]*Module) (*Module, string, error) {
	i := strings.Index(sp, ".")
	if i < 0 {
		return m, sp, nil
	}
	alias, local := sp[:i], sp[i+1:]
	path, ok := m.Uses[alias]
	if !ok {
		return nil, "", fmt.Errorf("%s is not imported: add `use %s` or `use PATH as %s`",
			ShowName(alias), alias, ShowName(alias))
	}
	if byPath[path] == nil {
		return nil, "", fmt.Errorf("%s names module %s, which has no source, so it declares "+
			"no variant types", sp, path)
	}
	return byPath[path], local, nil
}

// checkExported enforces the export list of a module we can see. A module we
// cannot see is one the TARGET provides, and its surface is the target file's
// business rather than ours.
//
// A constructor's tag, `c#tag`, is exported exactly when `c` is: `#` is not an
// identifier character, so no program can write the tag, and it exists only as
// what `case` expands a pattern into.
func checkExported(mods []*Module, path, name string) error {
	name = strings.TrimSuffix(name, "#tag")
	for _, m := range mods {
		if m.Path != path {
			continue
		}
		// A MODULE'S INTERFACE IS WHAT IT MARKS `pub` (ADR 0078). Until then an
		// empty interface read as "no signature yet", so a module that hid every
		// name hid none.
		if !m.HasPub {
			return nil
		}
		if !m.Pub[name] {
			if _, defined := m.Defs[name]; defined || isSumMember(m, name) {
				return fmt.Errorf("module %s defines %s and does not make it `pub`: a declaration is private "+
					"to its module unless marked `pub` (ADR 0078)", path, ShowName(name))
			}
			return fmt.Errorf("module %s has no member %s", path, ShowName(name))
		}
		return nil
	}
	return nil
}

// markRecursive finds definitions reachable from their own bodies. core-0 §6
// makes this the side condition on termination: δ on a recursive definition does
// not terminate, so recursive definitions stay in the residual as target
// functions. This is g3's "recursive functions cannot be rules", arriving as a
// proof obligation.
// MarkRecursive is exported so a Target can build an Env.
func (e *Env) MarkRecursive() { e.markRecursive() }

func (e *Env) markRecursive() {
	for name := range e.Defs {
		if e.Prim[name] {
			// The target provides this name natively, so δ never unfolds the
			// definition and its cycle is unreachable — ADR 0002's "compiling
			// up". Marking it recursive would reject a program that builds.
			continue
		}
		seen := map[string]bool{}
		if e.reaches(name, name, seen) {
			e.Rec[name] = true
		}
	}
}

func (e *Env) reaches(from, target string, seen map[string]bool) bool {
	body, ok := e.Defs[from]
	if !ok {
		return false
	}
	var walk func(t *Term) bool
	walk = func(t *Term) bool {
		switch t.Kind {
		case KName:
			if t.Name == target {
				return true
			}
			if e.Prim[t.Name] || seen[t.Name] {
				return false
			}
			seen[t.Name] = true
			return e.reaches(t.Name, target, seen)
		case KInt, KDec, KStr, KBool:
			return false
		}
		for _, k := range t.Kids {
			if walk(k) {
				return true
			}
		}
		return false
	}
	return walk(body)
}

// CheckDefs enforces the one restriction that makes δ safe without a side
// condition of its own (effects.md §4). Unfolding copies a definition's body to
// every occurrence, which is contraction; it is sound exactly when the body is a
// value. A λ is a value whatever its body does, so this rejects only a name
// bound to a computation — `(def x (print-line "a"))`, whose two occurrences
// would print twice. Every call-by-value language makes the same decision.
func (e *Env) CheckDefs() error {
	for _, name := range sortedKeys(e.Defs) {
		if e.pureTerm(e.Defs[name], map[string]bool{}) {
			continue
		}
		return fmt.Errorf("the body of %s is a computation, not a value, "+
			"so unfolding it would repeat its effects\n"+
			"  Give it an empty parameter list — fn %s() { … } — and apply it,\n"+
			"  or bind it in a block at the point of use.", ShowName(name), ShowName(name))
	}
	return nil
}

func sortedKeys(m map[string]*Term) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// pureTerm is the judgement of effects.md §3: may this term be copied, dropped,
// or moved without changing what the program does.
//
// The subtle case is the λ, and it is subtle in two directions at once.
//
// As an argument to a β-redex a λ is a VALUE — writing it does nothing, and its
// body's effects fire at each application, which the body already contains. So
// it stays opaque, and it must: `(fn (acc i) (print-line i))` judged impure
// would be let-bound as a bare λ and reach the emitter as an escaping closure.
//
// As an argument to a PRIMITIVE it is transparent, because the structural
// primitives — loop, loop2, cond, let — apply the λ they are given. Treating
// `(fold-range z n (fn (acc i) (print-line i)))` as pure because its third
// argument is a λ would license moving the whole loop into another loop.
// readsBoundTable reports whether a term reads a table through a BOUND
// variable — `(b i)` with `b` a parameter rather than a definition.
//
// That is the shape a buffer read has, and also the shape an array read has:
// nothing in the term distinguishes them, which is why the caller tests the
// destination rather than this. Recognising it at all is what keeps the rule
// narrow — an ordinary arithmetic argument is still substituted into an impure
// body, as it always was.
func (e *Env) readsBoundTable(t *Term) bool {
	if t == nil {
		return false
	}
	// NOT UNDER A λ. A read inside a λ runs where the λ is APPLIED, and
	// substituting the term moves no application, which is why β exempts an
	// argument that IS a λ. The same holds for a λ nested inside one: a sum's
	// constructor is `(fn (#k) (#k tag payload))`, whose `(#k …)` applies its
	// own parameter, and reading it as a table read let-bound every
	// conditional sum flowing into an arm with effects (sumofsums-2026-10-06).
	if t.Kind == KFn {
		return false
	}
	if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KBound {
		return true
	}
	// AN OBSERVER APPLIED TO A BOUND VARIABLE reads a table through it too
	// (ADR 0069): `(bytes.Count b sep)` reads b as `(b i)` does, and moved into an
	// impure body it would read b after a store there. Which argument is the
	// table is the target's knowledge, so every bound argument is taken for one:
	// conservative, as the rule is.
	if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName && e.Observe[t.Kids[0].Name] {
		for _, k := range t.Kids[1:] {
			if k.Kind == KBound {
				return true
			}
		}
	}
	for _, k := range t.Kids {
		if e.readsBoundTable(k) {
			return true
		}
	}
	return false
}

// PlantLoopReadMoved substitutes a loop, a table made by a rule, or a definition over a
// table past the store that follows it, where linearity refuses it
// (TestAValueComputedFromABufferIsBoundWhereItIsWritten).
var PlantLoopReadMoved bool

// outer says k is a variable bound outside d binders, or a name that is neither a
// primitive's nor a definition's, a variable of a normal form.
func (e *Env) outer(k *Term, d int) bool {
	switch k.Kind {
	case KBound:
		return k.Depth >= d
	case KName:
		// a mark's name (`#rec`, `again`) is no variable: one the reducer makes is a version
		// of a place, or a tuple's component
		if k.Name == "again" || strings.HasPrefix(k.Name, "#") &&
			!strings.HasPrefix(k.Name, VersionPrefix) && !strings.HasPrefix(k.Name, "#nl") {
			return false
		}
		_, def := e.Defs[k.Name]
		return !def && !e.Prim[k.Name] && !LanguageSignature[k.Name]
	}
	return false
}

// runsRead says evaluating t runs a read of a table through a variable bound outside it,
// depth binders down: in its own applications, under a λ a loop, an allocated rule or a
// redex applies, and in a definition it calls with a variable. readsBoundTable stops at
// every λ, since a λ is a value and its body runs where it is applied; these apply theirs
// where they stand. A λ handed back, a rule alone, `(table n λ)`, and a definition that
// answers one (a static pair over a table) run nothing: they are functions, and fuse.
func (e *Env) runsRead(t *Term, depth int, under bool, seen map[string]bool) bool {
	if t == nil || PlantLoopReadMoved || t.Kind != KApp || len(t.Kids) == 0 {
		return false
	}
	if isCbFn(t) || isSRef(t) {
		return false // a host's to apply, a slot's reference (core/slot.go): values
	}
	op := t.Kids[0]
	if under && e.outer(op, depth) && len(t.Kids) == 2 && t.Kids[1].Kind != KFn {
		return true // under a λ that runs: at the top readsBoundTable has it
	}
	args := t.Kids[1:]
	if op.Kind == KFn && e.runsRead(op.Closed(), depth+1, true, seen) {
		return true
	}
	if op.Kind == KName {
		switch op.Name {
		case "table":
			return len(args) > 0 && e.runsRead(args[0], depth, under, seen)
		case "loop", "let":
			for _, k := range args {
				if k.Kind == KFn && e.runsRead(k.Closed(), depth+1, true, seen) {
					return true
				}
			}
		case "keys":
			return len(args) == 1 && e.outer(args[0], depth)
		case "alloc":
			if len(args) == 1 {
				if e.outer(args[0], depth) {
					return true
				}
				if r := args[0]; r.Kind == KApp && len(r.Kids) == 3 && r.Kids[0].Kind == KName && r.Kids[0].Name == "table" {
					if r.Kids[2].Kind == KFn && e.runsRead(r.Kids[2].Closed(), depth+1, true, seen) || e.outer(r.Kids[2], depth) {
						return true
					}
				}
			}
		default:
			// A RULE OR A SEGMENT AT A HOST'S ARGUMENT is its extension (ADR 0176) or its
			// view, read where the call stands
			if e.Prim[op.Name] && !LanguageSignature[op.Name] && !PlantHostRuleMoved {
				for _, k := range args {
					if headIs(k, SegmentName) && len(k.Kids) == 4 && e.outer(k.Kids[1], depth) {
						return true
					}
					if headIs(k, "table") && len(k.Kids) == 3 &&
						(k.Kids[2].Kind == KFn && e.runsRead(k.Kids[2].Closed(), depth+1, true, seen) || e.outer(k.Kids[2], depth)) {
						return true
					}
				}
			}
			if under && e.Observe[op.Name] {
				for _, k := range args {
					if e.outer(k, depth) {
						return true
					}
				}
			}
			if body, ok := e.Defs[op.Name]; ok && !e.Prim[op.Name] && !seen[op.Name] {
				over := false
				for _, a := range args {
					over = over || e.outer(a, depth)
				}
				if over && body.Kind == KFn {
					seen[op.Name] = true
					runs := e.runsRead(body.Closed(), 0, true, seen)
					delete(seen, op.Name)
					if runs {
						return true
					}
				}
			}
		}
	}
	for _, k := range args {
		if e.runsRead(k, depth, under, seen) {
			return true
		}
	}
	return false
}

// PlantHostRuleMoved substitutes a host's call of a rule over a buffer past a store: the
// program is then refused as one that reads a buffer it has handed on
// (TestASegmentAHostReadsIsItsView).
var PlantHostRuleMoved bool

// PlantMapLengthMoved substitutes a map's length past an insert: the length it had
// before two of them is printed as the length after (TestAMapsLengthIsReadWhereItIsWritten).
var PlantMapLengthMoved bool

// readsLength says t reads `len` of a table or a map through a bound variable, itself or
// in a definition it calls. A TABLE'S LENGTH NO STORE CHANGES, len ∘ set = len ∘ π₁, so it
// moves anywhere; a MAP'S an insert does, |m ⊕ {k ↦ v}| = |dom m ∪ {k}|, so it is an
// observer of a live map (ADR 0069) and is bound where it was written when what follows
// inserts (insertsInto). The term cannot say which of the two its variable is, so the
// destination does, as it does for a read.
func (e *Env) readsLength(t *Term, seen map[string]bool) bool {
	if t == nil || PlantMapLengthMoved || t.Kind == KFn {
		return false
	}
	if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName {
		op := t.Kids[0].Name
		if op == "len" && len(t.Kids) == 2 {
			switch x := t.Kids[1]; x.Kind {
			case KBound:
				return true
			case KName:
				if _, def := e.Defs[x.Name]; !def && !e.Prim[x.Name] {
					return true
				}
			}
		}
		if body, ok := e.Defs[op]; ok && !e.Prim[op] && !seen[op] {
			seen[op] = true
			for body.Kind == KFn {
				body = body.Closed()
			}
			if e.readsLength(body, seen) {
				return true
			}
		}
	}
	for i, k := range t.Kids {
		if i == 2 && IsRequireWhere(t) {
			continue // an obligation is logic, never run
		}
		if e.readsLength(k, seen) {
			return true
		}
	}
	return false
}

// readCrosses says the i-th argument of a redex reads a table, or a map's length, that the
// redex's body may change before its use. Apart from normalizeStep, whose frame Ω's depth
// multiplies.
//
//go:noinline
func (e *Env) readCrosses(a, lam *Term, i int) bool {
	if a.Kind == KFn {
		return false
	}
	body := lam.Body()
	return !e.pureTerm(body, map[string]bool{}) && (e.readsBoundTable(a) || e.runsRead(a, 0, false, map[string]bool{}) ||
		e.lengthCrosses(a, body, lam.Closed(), i))
}

// lengthCrosses says t reads a length that body's inserts may change before the use of
// its j-th variable: unless that one use is evaluated first, as a guard's is, and so
// crosses nothing (firstUse). `len(m) < 16 -> { m[k] := 1; … }` is its own fact there.
func (e *Env) lengthCrosses(t, body, closed *Term, j int) bool {
	return e.readsLength(t, map[string]bool{}) && e.insertsInto(body, map[string]bool{}) &&
		!(boundOccurrences(closed, 0, j) == 1 && e.firstUse(closed, 0, j, t))
}

// crosses says t reads what body's effects may change: a table through a variable
// (readsTable), or a map's length its inserts do.
func (e *Env) crosses(t, body, closed *Term) bool {
	return e.readsTable(t) || e.runsRead(t, 0, false, map[string]bool{}) || e.lengthCrosses(t, body, closed, 0)
}

// insertsInto says t inserts into a map, itself or in a definition it calls.
func (e *Env) insertsInto(t *Term, seen map[string]bool) bool {
	if t == nil {
		return false
	}
	switch t.Kind {
	case KName:
		if e.Prim[t.Name] {
			return t.Name == "insert"
		}
		if body, ok := e.Defs[t.Name]; ok && !seen[t.Name] {
			seen[t.Name] = true
			return e.insertsInto(body, seen)
		}
	case KFn:
		return e.insertsInto(t.Closed(), seen)
	}
	for _, k := range t.Kids {
		if e.insertsInto(k, seen) {
			return true
		}
	}
	return false
}

func (e *Env) pureTerm(t *Term, seen map[string]bool) bool {
	switch t.Kind {
	case KName, KInt, KDec, KStr, KBool, KFn, KBound:
		return true // values
	case KApp:
		op := t.Op()
		// A λ AT A CALLBACK'S FIELD is the host's to apply, never the
		// program's (ADR 0133, core/slot.go): a value
		if isCbFn(t) || isSRef(t) {
			return true // and a slot's reference is a value, its name
		}
		// A SLOT'S READ AND WRITE are effects in program order (core/slot.go)
		if op.Kind == KName && (op.Name == SGetName || op.Name == SSetName || op.Name == DerefPName || op.Name == SetRefName) {
			return false
		}
		for _, a := range t.Args() {
			// A λ ARGUMENT MAY BE APPLIED, by a primitive or by a λ head that
			// calls its parameter, so its body counts as run, through every λ
			// it returns. Taken for a value under a λ head, ((fn (k) (k a a))
			// (fn (s a) (fn (#k) (#k (Println s) a)))) was pure: calling the
			// variable k is "a value, not a call", and the redex a discarded
			// cell scope reduces to was weakened, its Println with it
			// (outcells-2026-10-09).
			b := a
			for b.Kind == KFn {
				b = openRun(b)
			}
			if !e.pureTerm(b, seen) || e.latentArg(op, a, seen) {
				return false
			}
		}
		switch op.Kind {
		case KFn:
			return e.pureTerm(openRun(op), seen) // applying a λ runs its body
		case KName:
			return e.pureCall(op.Name, len(t.Args()), seen)
		}
		// a call of a function not yet known has its latent effect (latent.go)
		if isFnCall(op) && e.unknownFn(op.Kids[1]) {
			return false
		}
		return e.pureTerm(op, seen)
	}
	return false
}

// pureName answers "does calling this thing do something", which is a different
// question from "is this name safe to move" — a name is always a value. Keeping
// the two apart is what makes the λ rule above sound.
func (e *Env) pureName(n string, seen map[string]bool) bool {
	if e.Prim[n] {
		return e.Pure[n]
	}
	body, ok := e.Defs[n]
	if !ok {
		return true // a free variable is a value, not a call
	}
	if seen[n] {
		return true // recursion contributes nothing new to a least fixed point
	}
	seen[n] = true
	for body.Kind == KFn {
		body = openRun(body)
	}
	return e.pureTerm(body, seen)
}

// pureCall is pureName of a definition applied to k arguments: one that answers a λ, a static pair, runs none of it.
func (e *Env) pureCall(n string, k int, seen map[string]bool) bool {
	body, ok := e.Defs[n]
	if e.Prim[n] || !ok || seen[n] {
		return e.pureName(n, seen)
	}
	seen[n] = true
	for body.Kind == KFn && (k > 0 || len(body.Params) == 0) {
		k -= max(len(body.Params), 1)
		body = openRun(body)
	}
	return e.pureTerm(body, seen)
}

// unfoldable reports whether δ applies to this name under this environment.
// langFoldable is which of the language's integer operators fold on two
// literals. Bitwise and shifts are not the language's at all (JavaScript
// truncates them to int32), and no float operator is here — ADR 0009 is the
// whole reason: Go folds `0.1+0.2` to `0.3` at compile time and
// `0.30000000000000004` at run time, because its untyped constants are
// arbitrary-precision.
var langFoldable = map[string]bool{
	"+": true, "-": true, "*": true, "/": true, "%": true,
	"<": true, "<=": true, ">": true, ">=": true, "=": true,
	// ℤ's 2-adic operations, the shifts and the Euclidean remainder (ADR 0082)
	"&": true, "|": true, "⊕": true, "<<": true, ">>": true, "mod": true,
	// the power (ADR 0185)
	"^": true,
}

// Evaluate decides a closed obligation by evaluation, the third route an
// obligation has (refinements.md §3a): the goal with its arguments
// substituted, reduced by the reducer's own folding and nothing else — `len`
// of a table written as its graph, the language's integer operators on
// literals inside the word w (ADR 0009), `=`, `if`, and the connectives. It
// answers (value, true) when the goal reduces to a boolean literal, and
// (false, false) when it does not, which leaves the goal to the prover.
//
// A host declaration's `where` is decided on the residual by the refinement
// layer, whose fragment is linear: until this route it never saw
// `(len (array …))` as 6, nor `(% 6 2)` as 0, so NewReplacer's even count was
// refused on a literal (variadic-2026-10-08). A definition's `where` already
// had the route, through markWhere's normalisation.
func Evaluate(goal *Term, w Word) (bool, bool) {
	e := &Env{Defs: map[string]*Term{}, Prim: map[string]bool{}, Pure: map[string]bool{}, Word: w}
	for n := range langFoldable {
		e.Prim[n], e.Pure[n] = true, true
	}
	for _, n := range []string{"if", "len", "array", "let"} {
		e.Prim[n], e.Pure[n] = true, true
	}
	if !e.pureTerm(goal, map[string]bool{}) {
		return false, false
	}
	v, err := Normalize(goal, e, DefaultFuel)
	if err != nil || v.Kind != KBool {
		return false, false
	}
	return v.IsTrue(), true
}

// foldExact is the language's integer operators on two closed integers, folded
// as the equations of ℤ they are (ADR 0114, ADR 0156): a literal is an element
// of ℤ, the initial ring, and 2^62 · 4 = 2^64 holds as 7 · 7 = 49 does, so no
// fold at any size changes an answer (ADR 0009). Inside the word it is foldInt,
// as before. Past it, its operands and its value are integers of any size, a
// value past int64 the numeral the reader writes for a literal (bigLiteral),
// which is its normal form: a numeral's own applications fold to themselves.
// Division by zero is not folded: it is an obligation, refused by the decision
// (integers.md §5); the quotient truncates and the remainder takes the
// dividend's sign, as foldInt's.
func (e *Env) foldExact(op string, a, b *Term) (*Term, bool) {
	if a.Kind == KInt && b.Kind == KInt {
		if out, ok := foldInt(op, a.Int, b.Int, e.Word); ok {
			return out, true
		}
	}
	if e.Word == (Word{}) || PlantFoldInWord {
		return nil, false
	}
	x, xok := closedInt(a, e.Word)
	y, yok := closedInt(b, e.Word)
	if !xok || !yok {
		return nil, false
	}
	v := new(big.Int)
	switch op {
	case "+":
		v.Add(x, y)
	case "-":
		v.Sub(x, y)
	case "*":
		v.Mul(x, y)
	case "/", "%":
		if y.Sign() == 0 {
			return nil, false
		}
		if op == "/" {
			v.Quo(x, y)
		} else {
			v.Rem(x, y)
		}
	// THE BIT OPERATORS ARE ℤ'S (ADR 0082), 2-adic: x & y, x | y and x ⊕ y on
	// the infinite two's complement, which math/big's And, Or and Xor compute;
	// x << k = x·2ᵏ and x >> k = ⌊x / 2ᵏ⌋ for k ≥ 0; x mod m Euclidean for
	// m > 0. Each is an equation of ℤ, so the fold changes no answer (ADR
	// 0009, 0114). A negative count or modulus is an obligation, not folded;
	// a shift past 2²⁰ bits is left to the program, as a power past 10⁶ is.
	case "&", "|", "⊕":
		if PlantBitsUnfolded {
			return nil, false
		}
		switch op {
		case "&":
			v.And(x, y)
		case "|":
			v.Or(x, y)
		default:
			v.Xor(x, y)
		}
	case "<<", ">>":
		if PlantBitsUnfolded || y.Sign() < 0 {
			return nil, false
		}
		if op == ">>" {
			if !y.IsInt64() || y.Int64() > 1<<20 {
				// past every bit of x: ⌊x / 2ᵏ⌋ is 0 or −1
				if x.Sign() < 0 {
					v.SetInt64(-1)
				}
				break
			}
			v.Rsh(x, uint(y.Int64()))
			break
		}
		if !y.IsInt64() || y.Int64() > 1<<20 {
			return nil, false
		}
		v.Lsh(x, uint(y.Int64()))
	case "mod":
		if PlantBitsUnfolded || y.Sign() <= 0 {
			return nil, false
		}
		v.Mod(x, y)
	// THE POWER, xⁿ for n ≥ 0 (ADR 0185): the monoid homomorphism of (ℕ, +, 0)
	// into (ℤ, ·, 1), 0⁰ = 1. A negative exponent is an obligation, not
	// folded; a power past 2²⁰ bits is left to the program, as a shift's is.
	case "^":
		if y.Sign() < 0 {
			return nil, false
		}
		if x.CmpAbs(big.NewInt(1)) > 0 && (!y.IsInt64() || int64(x.BitLen())*y.Int64() > 1<<20) {
			return nil, false
		}
		if !y.IsInt64() {
			// |x| ≤ 1: 0ⁿ = 0 and 1ⁿ = 1 for n ≥ 1, and (−1)ⁿ by n's parity
			switch {
			case x.Sign() == 0:
				v.SetInt64(0)
			case x.Sign() > 0 || y.Bit(0) == 0:
				v.SetInt64(1)
			default:
				v.SetInt64(-1)
			}
			break
		}
		v.Exp(x, y, nil)
	default:
		return nil, false
	}
	if v.IsInt64() {
		return Int(v.Int64()), true
	}
	return Numeral(v, e.Word), true
}

// foldNot is ~x on a closed integer, −x − 1, ℤ's complement (ADR 0082).
// foldUnary folds the language's unary operations on a closed operand: ℤ's
// complement, and UTF-8's encoding e of a string literal (ADR 0187), its bytes.
// A homomorphism is determined on its generators, and e's are each scalar's
// one to four bytes, the same on every host (UTF-8 is a standard, not a host's
// choice), so the fold changes no answer (ADR 0009).
func (e *Env) foldUnary(op string, a *Term) (*Term, bool) {
	if op == "utf8-encode" {
		if a.Kind != KStr || PlantEncodeUnfolded {
			return nil, false
		}
		return EncodeLiteral(a.Str), true
	}
	return e.foldNot(a)
}

// EncodeLiteral is e on a literal, the table of its bytes.
func EncodeLiteral(s string) *Term {
	kids := []*Term{Name("array")}
	for _, c := range []byte(s) {
		kids = append(kids, Int(int64(c)))
	}
	return &Term{Kind: KApp, Kids: kids}
}

// PlantEncodeUnfolded leaves utf8_encode of a literal to run, so an index into
// it owes a length nothing states (TestUTF8IsAnIsomorphism).
var PlantEncodeUnfolded bool

func (e *Env) foldNot(a *Term) (*Term, bool) {
	if e.Word == (Word{}) || PlantBitsUnfolded {
		return nil, false
	}
	x, ok := closedInt(a, e.Word)
	if !ok {
		return nil, false
	}
	v := new(big.Int).Not(x)
	if v.IsInt64() {
		return Int(v.Int64()), true
	}
	return Numeral(v, e.Word), true
}

// PlantBitsUnfolded leaves ℤ's bit operators on closed integers unfolded, as
// before: big-bits' `calc` on 3¹⁰⁰, −5⁶⁰ and −7⁵⁰ has no fact, and its claim
// −2³⁰⁰..2³⁰⁰ is refused (TestAClaimAboveTheWordIsDecided).
var PlantBitsUnfolded bool

// Numeral is the normal form of an integer v past int64 on the word w: the
// numeral the reader writes for its literal (bigLiteral), each of its
// applications folded where foldInt folds it, as reduction leaves a literal.
// Each of its subterms is again in normal form, so reducing it changes nothing.
func Numeral(v *big.Int, w Word) *Term {
	var fold func(t *Term) *Term
	fold = func(t *Term) *Term {
		if t.Kind != KApp || len(t.Kids) != 3 || t.Kids[0].Kind != KName {
			return t
		}
		a, b := fold(t.Kids[1]), fold(t.Kids[2])
		if a.Kind == KInt && b.Kind == KInt {
			if out, ok := foldInt(t.Kids[0].Name, a.Int, b.Int, w); ok {
				return out
			}
		}
		return App(t.Kids[0], a, b)
	}
	return fold(IntLiteral(v.String()))
}

// PlantFoldInWord folds integers only inside the word, as before ADR 0156:
// `2^62 * 4` stays an operation (TestAnIntegerConstantFoldsInTheIntegers).
var PlantFoldInWord bool

// closedInt is a closed integer's value: a literal, or the numeral a value
// past int64 is written as on the word w, in its normal form (Numeral) or as
// the reader writes it (bigLiteral).
func closedInt(t *Term, w Word) (*big.Int, bool) {
	if t.Kind == KInt {
		return big.NewInt(t.Int), true
	}
	if t.Kind != KApp {
		return nil, false
	}
	v, ok := EvalEndpoint(t)
	if !ok || v.IsInt64() {
		return nil, false
	}
	if s := t.String(); s != Numeral(v, w).String() && s != IntLiteral(v.String()).String() {
		return nil, false
	}
	return v, true
}

// foldInt evaluates one of the language's integer operators on two literals,
// reporting whether it was safe to do so at all.
//
// TWO SIDE CONDITIONS, and both are ADR 0009 — staging must not change an
// answer.
//
//  1. THE RESULT MUST STAY INSIDE THE WORD AND int64, here: a value past
//     either is foldExact's, exactly, as the integer it is (ADR 0156). The
//     window this condition once kept, run time computing another integer
//     past it, has been false since ADR 0026 and 0150.
//
//  2. DIVISION BY ZERO IS NOT FOLDED. It is a PRECONDITION, not a behaviour
//     (integers.md §5), and the refinement layer is what reports it with the
//     call site. Folding it would panic the compiler instead.
//
// The division semantics are the language's and were measured: truncation
// toward zero, and the remainder takes the DIVIDEND's sign. Go's own `/` and
// `%` on int64 are exactly that, so the fold and the emission agree by
// construction rather than by coincidence.
func foldInt(op string, a, b int64, w Word) (*Term, bool) {
	// AN ENV WITH NO WORD FOLDS NOTHING. A fold is a promise that compile time
	// and run time agree, and without a target there is no run time to agree
	// with (ADR 0009, per target since ADR 0026).
	if w == (Word{}) {
		return nil, false
	}
	lo, hi := w.Lo, w.Hi
	if a < lo || a > hi || b < lo || b > hi {
		return nil, false
	}
	switch op {
	case "<":
		return Bool(a < b), true
	case "<=":
		return Bool(a <= b), true
	case ">":
		return Bool(a > b), true
	case ">=":
		return Bool(a >= b), true
	case "=":
		return Bool(a == b), true
	}
	// EVERY OPERATION IS CHECKED, because a word can be all of int64: two
	// operands inside [−2^63, 2^63−1] can sum, differ or multiply to something
	// int64 cannot hold, and the range test below would then inspect a wrapped
	// value and pass. The window's 2^53 used to make + and − safe by width; a
	// target's word does not.
	var v int64
	switch op {
	case "+":
		v = a + b
		if (b > 0 && v < a) || (b < 0 && v > a) {
			return nil, false
		}
	case "-":
		v = a - b
		if (b < 0 && v < a) || (b > 0 && v > a) {
			return nil, false
		}
	case "*":
		// Checked by DIVIDING BACK, and MinInt64 · −1 separately: it is the one
		// product dividing back cannot see, since MinInt64 / −1 wraps too.
		v = a * b
		if (a != 0 && (v/a != b)) || (a == -1 && b == math.MinInt64) || (b == -1 && a == math.MinInt64) {
			return nil, false
		}
	case "/", "%":
		if b == 0 {
			return nil, false
		}
		// MinInt64 / −1 is 2^63, which no int64 holds.
		if a == math.MinInt64 && b == -1 {
			return nil, false
		}
		if op == "/" {
			v = a / b
		} else {
			v = a % b
		}
	default:
		return nil, false
	}
	if v < lo || v > hi {
		return nil, false
	}
	return &Term{Kind: KInt, Int: v}, true
}

func (e *Env) unfoldable(name string) bool {
	if e.Prim[name] || e.Rec[name] || e.Kept[name] {
		return false
	}
	_, ok := e.Defs[name]
	return ok
}

const DefaultFuel = 1_000_000

// FuelError is a reduction that did not end within the step limit. Term is the
// subterm being reduced when the fuel ran out, and Outer the outermost
// application on the path to it: the redex whose reduction has no end, as the
// program wrote it or as reduction had left it. Each is closed again under the
// binders it was opened beneath (reclose). The message quotes Outer: Term, the
// innermost, re-wrapped by its binders, is no term the program has. Ω's was
// `fn() { fn(k) { k } }`, the identity, and Y(f)'s `fn() { fn(k) { fn(a) { a } } }`.
type FuelError struct{ Term, Outer *Term }

// PlantFuelInnermost quotes the innermost subterm again (TestTheStepLimitQuotesItsRedex).
var PlantFuelInnermost bool

func (f *FuelError) Error() string {
	t := f.Outer
	if t == nil || PlantFuelInnermost {
		t = f.Term
	}
	s := ShowTerm(t)
	if r := []rune(s); len(r) > 160 {
		s = string(r[:157]) + "…"
	}
	return fmt.Sprintf("reduction did not terminate within the step limit, reducing %s", s)
}

func (f *FuelError) reclose(params []string) error {
	out := &FuelError{Term: FnClosed(params, f.Term)}
	if f.Outer != nil {
		out.Outer = FnClosed(params, f.Outer)
	}
	return out
}

// ArityError is application to the wrong number of arguments. It carries the
// term rather than a formatted string so that reclose can put names back.
// ArityError is a function applied to a number of arguments its parameters
// are not. App is the application, closed again under each binder it was
// opened beneath (reclose), Wraps of them: the message opens it back through
// them, so its variables print with the names the source used, and the term
// quoted is the application itself. Quoted closed, it was the function alone
// inside the export's binder, `fn() { fn(a, b) { h(a, b) } }`, no term the
// program has (the book's chapter 2 §2.8, chapter 3's exponentiation).
type ArityError struct {
	App         *Term
	Wraps       int
	Want, Given int
}

// PlantArityClosed quotes the application closed under its binders again
// (TestTheArityRefusalQuotesItsApplication).
var PlantArityClosed bool

func (a *ArityError) Error() string {
	t := a.App
	for i := 0; i < a.Wraps && t.Kind == KFn && !PlantArityClosed; i++ {
		t = t.Body()
	}
	// two variants of two shapes: the sets that differ are the reason (ADR 0196)
	if err := arityTags(t); err != nil {
		return err.Error()
	}
	s := ShowTerm(t)
	if r := []rune(s); len(r) > 160 {
		s = string(r[:157]) + "…"
	}
	return fmt.Sprintf("arity: a function of %d parameter(s) is applied to %d argument(s): %s", a.Want, a.Given, s)
}

func (a *ArityError) reclose(params []string) error {
	return &ArityError{App: FnClosed(params, a.App), Wraps: a.Wraps + 1, Want: a.Want, Given: a.Given}
}

// A recloser carries a term captured mid-reduction. Under a binder, that term's
// bound variables have no name yet and print as `#1.0`; each enclosing binder
// recloses as the stack unwinds, so the message that reaches the user is
// spelled with the names the source used.
type recloser interface{ reclose(params []string) error }

func head(t *Term) string {
	for t.Kind == KApp {
		t = t.Op()
	}
	return t.String()
}

// Normalize reduces t to normal form: no reducible β-redex and no name outside
// P. Reduction is normal order — leftmost-outermost, and under abstractions —
// which is what a partial evaluator needs: it must not get stuck on an argument
// it cannot evaluate, and it must reduce inside the function bodies that become
// loop bodies.
func Normalize(t *Term, e *Env, fuel int) (*Term, error) {
	f, steps := &fuel, fuel
	// N is this call's: between two the environment may change (ir's Keep)
	outer := e.delta
	e.delta = map[deltaKey]*Term{}
	defer func() {
		e.delta = outer
		mostSteps = max(mostSteps, steps-fuel)
	}()
	nf, err := normalize(t, e, f)
	if err != nil {
		return nil, err
	}
	// A RECORD STORED AS DATA is placed by its shape (recerase.go, data.md §4.7).
	if containsRecordForms(nf) {
		// BY ITS HINTS, which are no naming before they are made one: two binders of one hint, the
		// outer read under the inner, are one variable to a walk that opens them (hygiene.go)
		if !PlantRecordsUnhygienic {
			nf = hygienic(nf)
		}
		if nf, err = e.eraseRecords(nf, f); err != nil {
			return nil, err
		}
	}
	if err := e.staged(nf); err != nil {
		return nil, err
	}
	// TWO VARIANTS' TAGS MEET IN NO RESIDUAL (ADR 0196)
	if _, err := e.residualTags(nf, nil); err != nil {
		return nil, err
	}
	// Every consumer opens the residual by its hints, so the hints must be a
	// faithful naming of the indices — see hygiene.go.
	return hygienic(stripElim(nf)), nil
}

// PlantRecordsUnhygienic places a residual's records with its hints as reduction left them, as before: a
// program that stores a record reads a variable for another (TestAStoredRecordKeepsItsVariables).
var PlantRecordsUnhygienic bool

// stripElim removes the elimination marks left over a variable (see the
// #elim rule in normalizeStep): ((#elim x) a…) ⟶ (x a…).
func stripElim(t *Term) *Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	var kids []*Term
	if isFnCall(t) {
		return stripElim(t.Kids[1])
	}
	for i, k := range t.Kids {
		n := stripElim(k)
		if i == 0 && t.Kind == KApp && (isElimMark(n) || isPhi(n) || isFnCall(n)) {
			n = n.Kids[1]
		}
		if n != k && kids == nil {
			kids = append([]*Term(nil), t.Kids...)
		}
		if kids != nil {
			kids[i] = n
		}
	}
	if kids == nil {
		return t
	}
	c := *t
	c.Kids = kids
	return &c
}

// MaxDepth bounds how deep reduction recurses. Fuel bounds the number of
// steps, not their depth, and depth is what the stack pays for: Ω under a
// binder recursed about 210,000 frames before its fuel ran out, at the edge of
// Go's 1 GB stack, so 256 bytes more in normalize's frame overflowed it
// (local-2026-10-08). Exceeding the depth is the fuel's diagnosis, a reduction
// that does not end, and it bounds the stack whatever the frame's size.
var MaxDepth = 100_000

func normalize(t *Term, e *Env, fuel *int) (*Term, error) {
	e.depth++
	if e.depth > MaxDepth {
		e.depth--
		return nil, &FuelError{Term: t}
	}
	out, err := normalizeStep(t, e, fuel)
	e.depth--
	// THE OUTERMOST APPLICATION on the way back up is the step limit's redex
	if fe, ok := err.(*FuelError); ok && t.Kind == KApp {
		fe.Outer = t
	}
	return out, err
}

func normalizeStep(t *Term, e *Env, fuel *int) (*Term, error) {
	if *fuel <= 0 {
		return nil, &FuelError{Term: t}
	}
	*fuel--

	switch t.Kind {
	case KInt, KDec, KStr, KBool, KBound:
		return t, nil

	case KName:
		if e.unfoldable(t.Name) { // δ
			if e.Unfolds != nil {
				e.Unfolds[t.Name]++
			}
			return e.unfold(t.Name, fuel)
		}
		return t, nil

	case KFn:
		// The CLOSED body. Reduction never opens, so it never re-closes, so a
		// colliding hint can never merge two variables. That is what makes the
		// representation buy anything.
		b, err := normalize(t.Closed(), e, fuel)
		if err != nil {
			if rc, ok := err.(recloser); ok {
				return nil, rc.reclose(t.Params)
			}
			return nil, err
		}
		return FnClosed(t.Params, b), nil

	case KApp:
		// A BINDER'S CLAIM, ITS SET CANONICAL NOW: the mark a range claim needs, as
		// D makes it for a set it can spell (desugar.go).
		if t.Op().Kind == KName && t.Op().Name == ClaimName && (len(t.Kids) == 4 || len(t.Kids) == 5) && t.Kids[1].Kind == KStr {
			return e.claimSet(t, fuel)
		}
		// AN ASCRIPTION'S SET IS ITS CANONICAL SPELLING (desugar.go), once a
		// constant in it is unfolded.
		if t.Op().Kind == KName && t.Op().Name == AscribeName && len(t.Kids) == 3 && t.Kids[1].Kind != KStr {
			set, err := normalize(t.Kids[1], e, fuel)
			if err != nil {
				return nil, err
			}
			if ty := TypeTerm(set); ty != "" {
				return normalize(&Term{Kind: KApp, Kids: []*Term{t.Kids[0], Str(ty), t.Kids[2]}}, e, fuel)
			}
			// A RANGE WITH A TERM AT AN END HAS NO REPRESENTATION: its claim is
			// the where-mark above, logic, and the ascription is its value.
			if _, _, ok := termEnds(set); ok && !PlantClaimEndsDropped {
				return normalize(t.Kids[2], e, fuel)
			}
		}
		if e.Requires != nil && t.Op().Kind == KName {
			if t.Op().Name == RequireName && len(t.Kids) == 5 {
				if u, ok, err := e.structuredRequire(t.Kids[1:], fuel); ok || err != nil {
					return u, err
				}
				a, err := normalize(t.Kids[4], e, fuel)
				if err != nil {
					return nil, err
				}
				// A LITERAL IN ITS RANGE is the obligation discharged, by
				// evaluation. One outside it keeps its mark.
				if a.Kind == KInt && e.InRange != nil && e.InRange(t.Kids[3].Str, a.Int) {
					return a, nil
				}
				return &Term{Kind: KApp, Kids: []*Term{t.Kids[0], t.Kids[1], t.Kids[2], t.Kids[3], a}}, nil
			}
			t = e.markRequires(t)
		}
		callee := e.contracted(t.Op())
		// A KEPT CALL (ADR 0113): keptCall, out of line, so this recursive
		// frame stays small (Ω must exhaust its fuel before the stack).
		if t.Op().Kind == KName && e.Kept[t.Op().Name] {
			return e.keptCall(t, callee, fuel)
		}
		if IsRequireWhere(t) {
			b, err := normalize(t.Kids[3], e, fuel)
			if err != nil {
				return nil, err
			}
			if needsReduction(t.Kids[2]) || e.unfolds(t.Kids[2]) {
				return e.reduceCondition(t, b, fuel), nil
			}
			return withWhere(t, b), nil
		}
		op, err := normalize(t.Op(), e, fuel)
		if err != nil {
			return nil, err
		}
		args := t.Args()
		// A STATIC APPLICATION, (f T̄) with f a declaration over sets: δ to its
		// instance once every static argument has reduced to a set. One still a
		// variable waits for the β that gives it (Law 1 of spec/typevalues.md §5).
		if op.Kind == KName && e.Static[op.Name] > 0 && len(args) >= e.Static[op.Name] {
			if inst, rest, ok, err := e.instantiate(op.Name, args, fuel); err != nil {
				return nil, err
			} else if ok {
				if len(rest) == 0 {
					return inst, nil
				}
				return normalize(&Term{Kind: KApp, Kids: append([]*Term{inst}, rest...)}, e, fuel)
			}
		}
		// A WHERE-MARK IN OPERATOR POSITION is hoisted: the mark has no value of
		// its own, so `((#reqw d c M) a…)` is `(#reqw d c (M a…))`, and β, the
		// commuting conversions and every other rule then see M.
		if IsRequireWhere(op) {
			inner, err := normalize(&Term{Kind: KApp, Kids: append([]*Term{op.Kids[3]}, args...)}, e, fuel)
			if err != nil {
				return nil, err
			}
			return withWhere(op, inner), nil
		}

		// AN ELIMINATION A CELL'S TRANSLATION CLAIMED, ((#elim op) λ): op's
		// normal form must be data, so that λ runs once, now (core/cell.go).
		// A function instead is a closure over the scope's cells, refused.
		if isPhi(op) {
			return e.phiJoin(op, args, fuel)
		}
		if isFnCall(op) || op.Kind == KName && op.Name == FnCallName {
			return e.fnCall(op, args, fuel)
		}
		if isElimMark(op) {
			// A VARIABLE IS NOT DECIDED YET: a λ's body is normalized before
			// the λ is applied, and β renormalizes it once the variable has a
			// value. One left at the end is a parameter or an impure let's
			// value, which a first-order residual holds only as data, and
			// Normalize strips its mark (stripElim).
			if v := op.Kids[1]; v.Kind == KBound || (v.Kind == KName && !e.Prim[v.Name]) {
				kids := []*Term{op}
				for _, a := range args {
					na, err := normalize(a, e, fuel)
					if err != nil {
						return nil, err
					}
					kids = append(kids, na)
				}
				return &Term{Kind: KApp, Kids: kids}, nil
			}
			if !e.isData(op.Kids[1]) {
				return nil, fmt.Errorf("a function that mentions a cell is passed to %s, which is "+
					"a function and may run it any number of times, or later, so the cell's order "+
					"would not be the program's. A cell may be read and written in the scope, a case "+
					"arm, a loop and the elimination of a value; callbacks over a scope's cells are "+
					"tier 1, not built (spec/local.md §3)", ShowTerm(op.Kids[1]))
			}
			return normalize(&Term{Kind: KApp, Kids: append([]*Term{op.Kids[1]}, args...)}, e, fuel)
		}

		// β-tab — THE SECOND CLAUSE OF β, not a fourth rule.
		//
		//	((array 10 20 30) 2)  ⟶  30      a function given by its GRAPH
		//	((table n f) i)       ⟶  (f i)   a function given by a RULE
		//
		// A function can be written down two ways, so application has two cases.
		// Ordinary β handles the intensional presentation — substitute into the
		// body. β-tab handles the extensional one — look the argument up. Same
		// judgement, *apply this function to this argument*, and calling it "the
		// extensional counterpart of β" is not a flourish: extensionality is
		// precisely that a function is determined by its input/output pairs
		// (tables.md §4.1).
		//
		// It needs NO constant folder. Looking up element k of a literal table
		// is not arithmetic and cannot disagree with anything at runtime, so
		// ADR 0009 has nothing to say about it — which is why this is the easy
		// path and folding waits for integers to need it (tables.md §4.3).
		if idx, ok := e.betaTab(op, args, fuel); ok {
			return normalize(idx, e, fuel)
		}
		// A FUNCTION UNDER AN OBLIGATION IS STILL THAT FUNCTION: applying
		// (#reqw c t) is applying t, under c, as `len` reads through one. A
		// segment's formation obligation stands around its rule (segment), and
		// a codec's around its tuple, which is eliminated by applying it.
		if IsRequireWhere(op) {
			if out, ok, err := e.applyMarked(op, args, fuel); ok || err != nil {
				return out, err
			}
		}
		if op.Kind == KName && op.Name == SegmentName && len(args) == 3 {
			return e.segment(args, fuel)
		}
		if op.Kind == KName && op.Name == AdoptName && len(args) == 2 && args[1].Kind == KFn {
			return e.adopt(args, fuel)
		}
		if op.Kind == KName && op.Name == OwnedName && len(args) == 1 {
			return e.owned(args[0], fuel)
		}

		// `ignore` IS !_A : A → 1, the unique arrow into the terminal object
		// (spec/errors.md §7.3). A relevant calculus cannot define it, since
		// `(fn (x) (tuple))` is the λ relevance refuses, so the language has it
		// as a constant, and its reduction is the universal property: any two
		// arrows into 1 are equal, so on a value whose tails are tuples it is
		// the eliminator with a constant body, and otherwise the value's
		// effects followed by the unit.
		//
		//	(ignore e)  ⟶  (e (fn (x̄) (tuple)))      e's tails n-tuples
		//	(ignore e)  ⟶  (tuple)                   e pure
		//	(ignore e)  ⟶  (let e (fn (_) (tuple)))  e impure (ADR 0010)
		if op.Kind == KName && op.Name == IgnoreName && e.Prim[IgnoreName] {
			if len(args) != 1 {
				return nil, fmt.Errorf("ignore takes one term, the value it discards; got %d", len(args))
			}
			v, err := normalize(args[0], e, fuel)
			if err != nil {
				return nil, err
			}
			if n, ok := e.tupleTails(v, false); ok {
				return normalize(App(v, Fn(e.freshNames(n, v), Unit())), e, fuel)
			}
			if e.pureTerm(v, map[string]bool{}) {
				return e.discarded(v, fuel), nil
			}
			out := App(Name("let"), v, Fn(e.freshNames(1, v), Unit()))
			if ab, ok := e.absorb(out.Kids); ok {
				return ab, nil
			}
			return out, nil
		}

		// CASE-OF-CASE, and it is what makes a DYNAMIC sum cost nothing.
		//
		//	((if c A B) k…)  ⟶  (if c (A k…) (B k…))
		//
		// Prawitz's commuting conversion; GHC's case-of-case; and for us the
		// rule sums-research.md §0.1 said was one step away from free. A sum
		// whose tag is known reduces away by β alone, but one whose tag depends
		// on runtime data gets STUCK as `((if c A B) F G)` — the constructor is
		// under the branch and the eliminator is outside it, so neither can see
		// the other. Pushing the eliminator INTO both branches reunites each
		// constructor with it, and then β finishes the job: no tag, no closure,
		// no allocation, and no runtime dispatch that the `if` was not already
		// doing.
		//
		// Only when every argument is PURE. The rule duplicates the arguments
		// into both branches, and ADR 0010 denies contraction for an impure
		// term — duplicating one would run an effect twice. Left stuck, an
		// impure eliminator is reported by the emitter rather than silently
		// mis-ordered.
		//
		// The known hazard is code growth: `k` appears twice, so nested cases
		// multiply. GHC's answer is join points, and `again` IS one
		// (types-direction.md §6) — which is the direction if this ever bites.
		// The LET companion, and the nested test is what demanded it:
		//
		//	((let v (fn (x) B)) k…)  ⟶  (let v (fn (x) (B k…)))
		//
		// The same commuting conversion, one constructor over. It is needed
		// because β itself puts a `let` between a constructor and its
		// eliminator: a shared subterm that is not duplicable gets let-bound
		// (ADR 0010), and the eliminator then sits outside a binder rather than
		// outside an `if`. Handling only `if` reduced two levels of a
		// three-level nest and stopped.
		//
		// So the rule is not "case-of-case" so much as: PUSH AN ELIMINATOR
		// THROUGH ANYTHING β CAN LEAVE IN OPERATOR POSITION, which in this
		// language is `if`, `let` — and a host call with several results,
		// below, which was missed.
		// A CRASH IN OPERATOR POSITION IS ITS OWN VALUE (ADR 0090, 0119):
		//
		//	((h w) k…)  ⟶  (h w)      h into ∅, every k pure
		//
		// the commuting conversion at the empty coproduct, k ∘ h = h, at the
		// head where `absorb` takes it at an argument. The state translation hands
		// a crash the continuation that takes a buffer's next version apart,
		// ((abandon w) (fn (b′ v) …)), and stuck there b′ was read from a crash:
		// a borrowed buffer's code with an `abandon` arm was refused as a store
		// into a frozen table. A pure k is weakened as β weakens it; an impure
		// one is not moved past the crash.
		if e.crashAtHead(op, args) {
			return op, nil
		}
		if isLetApp(op, e) && allPure(args, e) {
			lam := op.Kids[2]
			// THE BINDER KEEPS ITS NAME unless that would capture a free name of
			// what moves under it: hygiene asks no more, and the analyses key a
			// binding's facts on its name, so a program's `c` renamed `#c` lost
			// them and freq's digit count was summarised six times over
			// (storeorder-2026-10-15). A version keeps its mark (VersionPrefix).
			c := apartFrom(lam.Params, append([]*Term{lam}, args...)...)[0]
			inner := lam.OpenWith([]*Term{Name(c)})
			app := append([]*Term{inner}, args...)
			out := &Term{Kind: KApp, Kids: []*Term{op.Kids[0], op.Kids[1],
				Fn([]string{c}, &Term{Kind: KApp, Kids: app})}}
			return normalize(out, e, fuel)
		}

		// THE N-ARY LET: a host call with several results, eliminated by its
		// continuation (values.md, multiPrimCall), IS a let binding each result:
		//
		//	(((p a…) (fn (x̄) M)) k…)  ⟶  ((p a…) (fn (x̄) (M k…)))
		//
		// It is the let rule above at arity n, and it was missing, so a function
		// that returned a tuple BUILT from such a call could not be taken apart by
		// its caller: `(def split (x) (let (tuple h l) (b.Mul64 x 3) (tuple l h)))`
		// left `(((Mul64 …) (fn (h l) (tuple l h))) (fn (a c) …))` stuck
		// (u128-2026-09-23). The same conditions hold for the same reasons: the
		// host call still runs once and first, the eliminator is pure so moving
		// it inside reorders no effect (ADR 0010), and the binders are fresh.
		if isMultiApp(op, e) && allPure(args, e) {
			return normalize(e.multiPush(op, args), e, fuel)
		}

		if isIfApp(op, e) && allPure(args, e) {
			br := func(b *Term) *Term {
				kids := make([]*Term, 0, len(args)+1)
				return normalizeLater(append(append(kids, b), args...))
			}
			out := &Term{Kind: KApp, Kids: []*Term{
				op.Kids[0], op.Kids[1], br(op.Kids[2]), br(op.Kids[3])}}
			return normalize(out, e, fuel)
		}

		// A RESIDUAL LET OF A DUPLICABLE VALUE IS β: (let v k) is (k v), and a
		// residual `let` exists only to keep an effect in place or to share a
		// computation (ADR 0010). A literal, a name or a λ needs neither. The
		// commuting conversions build a `let` directly, so a value that folds
		// afterwards, (+ 1 1) to 2, was left bound (local-2026-10-08).
		// (Each rule below is a function of its own, so normalize's frame does
		// not grow: reduction recurses as deep as its fuel.)
		if isResidualLet(op, args, e) {
			return e.reduceLet(op, args, fuel)
		}
		// A SELECTION OF A LOOP: ((loop F z…) (fn (x₁ … xₙ) σ)), σ a variable xⱼ
		// or a tuple of the λ's own variables, ⟶ the loop with σ at each exit.
		// A loop's value is its taken exit's, so σ ∘ loop = loop with σ at its
		// exits. Only a selection moves: its body is variables, so it holds no
		// `again` the loop would capture and no code the loop would repeat; any
		// other eliminator stays where it is, ADR 0031's join point. A state
		// scope's translation selects its own state off a loop this way: the
		// outermost keeps the value (πⱼ), an inner one drops its binders and
		// keeps the outer state (spec/local.md §2.1, §4).
		if len(args) == 1 && isLoopTerm(op, e) {
			if sel, n, ok := selection(args[0]); ok {
				if body, ok := e.selectTails(op.Kids[1].Closed(), sel, n); ok {
					lam := op.Kids[1]
					loop := &Term{Kind: KApp, Kids: append([]*Term{op.Kids[0],
						{Kind: KFn, Params: lam.Params, Kids: []*Term{body}}}, op.Kids[2:]...)}
					return normalize(loop, e, fuel)
				}
			}
		}
		if t, ok := e.recordExits(op, args, fuel); ok {
			return normalize(t, e, fuel)
		}
		// A SELECTION OF A REGION, ((build n F) σ) ⟶ build with σ at its body's
		// tails: a region's value is its body's, with its buffer frozen, which
		// a selection does not touch. A buffer's scope inside an outer state
		// scope yields the outer state with its value, and this takes it off.
		if len(args) == 1 && op.Kind == KApp && len(op.Kids) == 3 && op.Kids[0].Kind == KName &&
			(op.Kids[0].Name == "build" || op.Kids[0].Name == "build-map") && e.Prim[op.Kids[0].Name] &&
			op.Kids[2].Kind == KFn {
			if sel, n, ok := selection(args[0]); ok {
				if moved, ok := e.selectTails(op, sel, n); ok {
					return normalize(moved, e, fuel)
				}
			}
		}

		if op.Kind == KFn { // β
			if len(op.Params) != len(args) {
				return nil, &ArityError{App: &Term{Kind: KApp, Kids: append([]*Term{op}, args...)}, Want: len(op.Params), Given: len(args)}
			}
			// A RECORD ARGUMENT IS ITS COMPONENTS (ADR 0128), the currying
			// isomorphism at β, as at a let (reduceLet).
			if t, ok := curryRecordArgs(op, args); ok && !PlantRecordLetWhole {
				return normalize(t, e, fuel)
			}
			subs := make([]*Term, len(args))
			var bound []struct {
				name string
				val  *Term
			}
			// recount marks the bindings made ONLY because a pure value occurred
			// more than once: the impure and the table-read bindings are not in
			// it, and never will be substituted.
			recount := map[string]bool{}
			// deadClaims are the arguments no evaluation reads that hold a
			// claim, normalized so their obligations can move onto the body.
			var deadClaims []*Term
			// Names already chosen for bindings of THIS application, so two
			// parameters cannot be renamed onto each other.
			used := map[string]bool{}
			// RELEVANCE (spec/errors.md §7.2): a program's binder that meets a
			// value of a relevant type must use it on every path of the body
			// as written, which is the λ before reduction.
			src := t.Op()
			if src.Kind == KName && e.unfoldable(src.Name) {
				src = e.Defs[src.Name]
			}
			if src.Kind != KFn || len(src.Params) != len(op.Params) {
				src = op
			}
			// Which arguments are λs: a parameter holding one, applied to a λ,
			// is a static function, not an eliminator (core/work.go).
			fnArgs := make([]bool, len(args))
			for i, a := range args {
				fnArgs[i] = a.Kind == KFn
			}
			// A STATEMENT WHOSE VALUE IS A FUNCTION (ADR 0116): a statement is
			// a binding whose name is discarded (ADR 0054), and a function has
			// no effect until it is applied, so discarding one is dead code no
			// program can mean (`io.print_line` on a line of its own, book
			// finding 22). ignore(f) is the discard that says so.
			for i, p := range op.Params {
				if strings.HasPrefix(p, "#_") && e.isFunctionValue(args[i]) && !PlantFunctionStatement {
					return nil, fmt.Errorf("a statement's value is a function, %s, which does nothing until it is "+
						"applied: call it, `f(…)`, or discard it on purpose with ignore(…) (ADR 0116)",
						ShowTerm(args[i]))
				}
			}
			relevant := func(i int, val *Term) error {
				p := op.Params[i]
				if !programBinder(p) || strings.HasSuffix(p, IgnoredSuffix) || !e.relevant(val, false) ||
					e.usedOnEveryPath(src.Closed(), 0, i) {
					return nil
				}
				return relevanceError(p, args[i])
			}
			for i, p := range op.Params {
				if e.pureTerm(args[i], map[string]bool{}) {
					if err := relevant(i, args[i]); err != nil {
						return nil, err
					}
				}
				// Impure: never substituted. Bound here, at the application
				// site, which is where the programmer wrote it — at its
				// original loop depth and under its original guards. Binding
				// at the USE site instead would be the bug. (effects.md §4)
				// A TABLE READ IS NOT SUBSTITUTED INTO AN IMPURE BODY.
				//
				// `pureTerm` answers "value" for every bound variable, so
				// `(b 0)` — a buffer read — is judged pure and may be moved.
				// ADR 0018 says a buffer read is IMPURE and ADR 0010 says an
				// impure argument is never substituted, precisely so that
				// exchange is denied; without this a swap
				//
				//	(let (b 0) (fn (vx) (let (b 1) (fn (vy)
				//	  (set (set b 0 vy) 1 vx)))))
				//
				// emits as `b[0] = b[1]; b[1] = b[0]` and silently copies.
				//
				// The term cannot say which bound variables are buffers — an
				// ARRAY read has the identical shape and is genuinely pure — so
				// the test is on the DESTINATION instead: a read may move freely
				// into a body that has no effects to be reordered against, and
				// not into one that has. That is exactly the property at stake,
				// and it is decidable here because the body is in hand.
				//
				// Testing the OPERAND instead — "any application of a bound
				// variable is impure" — was tried and is wrong: a rule-table's
				// rule reads its parameter table, so `(table n f)` becomes
				// impure, is no longer substituted, and reaches the backend
				// unfused. `dot` and `smooth` on Java stop compiling.
				//
				// A λ IS EXEMPT, for the reason pureTerm gives: as an argument it
				// is a VALUE, and the read inside it runs at each APPLICATION,
				// which the body already contains at the place the programmer
				// wrote it. Substituting a λ moves no evaluation, so it cannot
				// move a read across a store. Without the exemption a
				// comparator `(fn (u v) (< (cmp (cs u) (cs v)) 0))` handed to a
				// sort that fills a buffer was let-bound as a bare λ — and so
				// was the continuation handed to a dictionary of host
				// operations, which reached the emitter as an "escaping
				// closure" (tally-2026-09-11). freq.oro escaped only because
				// its comparator hides the read behind a call to `wcmp`.
				if e.readCrosses(args[i], op, i) {
					na, err := normalize(args[i], e, fuel)
					if err != nil {
						return nil, err
					}
					nm := e.bindName(p, op.Params, used)
					used[nm] = true
					bound = append(bound, struct {
						name string
						val  *Term
					}{nm, na})
					subs[i] = Name(nm)
					continue
				}
				// A VERSION USED ONCE, FIRST: let x = e in E[x] is E[e] when E
				// evaluates its hole first and unconditionally, with nothing
				// impure before it, Moggi's let-β for a linear use in evaluation
				// position. It neither contracts, weakens nor exchanges, so it
				// holds of an impure e too (ADR 0010), and a table read moves
				// across no store. It is applied to the versions the state
				// translation binds as it threads a buffer, a store's or a
				// borrow's (spec/local.md §2.1), named VersionPrefix: a program's
				// own binding of an impure value keeps its name, which is what the
				// analyses key a postcondition and an exit's bound on
				// (storeorder-2026-10-15 §3).
				if strings.HasPrefix(p, VersionPrefix) && boundOccurrences(op.Closed(), 0, i) == 1 &&
					e.firstUse(op.Closed(), 0, i, args[i]) {
					if err := relevant(i, args[i]); err != nil {
						return nil, err
					}
					subs[i] = args[i]
					continue
				}
				if !e.pureTerm(args[i], map[string]bool{}) {
					na, err := normalize(args[i], e, fuel)
					if err != nil {
						return nil, err
					}
					if err := relevant(i, na); err != nil {
						return nil, err
					}
					// a function its call answered is a value, whatever it does when it is called
					if na.Kind == KFn && !isTupleLam(na) && !PlantLatentUnread {
						subs[i] = na
						continue
					}
					nm := e.bindName(p, op.Params, used)
					used[nm] = true
					bound = append(bound, struct {
						name string
						val  *Term
					}{nm, na})
					subs[i] = Name(nm)
					continue
				}
				// One evaluation or none: substituting duplicates neither code nor
				// work. An occurrence under a λ applied many times, a loop's body
				// or a table's rule, is ω: there e would run per iteration where
				// the program wrote it once (ADR 0071, core/work.go), so it takes
				// the many-occurrence path below, which substitutes a value and
				// binds anything else where it was written.
				if n := e.workOccurrences(op.Closed(), 0, i, fnArgs); n <= 1 {
					// NONE, AND A CLAIM IN IT: the value goes, its claim stays
					// (the book's 81, hoistObligations below).
					// A CALL WITH A CONTRACT IN IT too (the claims step's "dead
					// call's contract"): `x = f(-1); 0` owes f's parameter and
					// `where` as a read call does, the obligations of P being P's.
					// The call is marked only as it reduces, so it is reduced here,
					// and only where it names a contract: no other dead argument
					// is normalized.
					// ANY MARK IN IT, not only a binder's claim: a mark is logic,
					// decided and never run (ADR 0049), so β's weakening of an
					// unread argument drops its computation and keeps its marks,
					// as the IR's L7 removes only an operation with no obligation
					// left. A definition's parameter range on an argument it never
					// reads, `fn g(x ∈ 0..15) { 0 }` at g(20), and a rule's
					// index range on a binder it never reads, `array { 0 : k ∈
					// 0..15 }` at 20, each rode their argument and went with it
					// (callbacks-buffer-research §2's probes).
					if n == 0 && (holdsClaim(args[i]) || !PlantDeadMarkDropped && holdsMark(args[i]) ||
						e.callsContract(args[i]) && !PlantDeadCallContractDropped) && !PlantDeadClaimDropped {
						na, err := normalize(args[i], e, fuel)
						if err != nil {
							return nil, err
						}
						deadClaims = append(deadClaims, na)
					}
					subs[i] = args[i]
					continue
				}
				// More than one. Normalise the argument to find out what it is —
				// this is the only place reduction is not lazy, and it is what
				// makes the classification possible at all.
				na, err := normalize(args[i], e, fuel)
				if err != nil {
					return nil, err
				}
				// LET-FLOATING TO EXPOSE A VALUE: (let a (fn (x) V)), V a value,
				// is bound as x := a here, where the argument is evaluated, and V
				// substituted (Peyton Jones, Partain and Santos 1996, §3.1). A
				// static pair whose length is computed, (let (alen p) (fn (n)
				// (fn (sel) …))), is a λ once its length is bound, and fuses; the
				// length is computed once, where the program wrote it. A floated
				// binder is pure, so the recount substitutes it back when it is
				// left with one evaluation, as β's one-occurrence rule would.
				if v, fl, ok := e.floatToValue(na); ok {
					for _, f := range fl {
						nm := e.freshFor(f.hint, op, args, used)
						used[nm] = true
						recount[nm] = true
						bound = append(bound, struct {
							name string
							val  *Term
						}{nm, f.val})
						v = subst(v, map[string]*Term{f.name: Name(nm)})
					}
					na = v
				}
				if duplicable(na) || e.duplicableTable(na) || e.tagTree(na) {
					subs[i] = na
					continue
				}
				nm := e.bindName(p, op.Params, used)
				used[nm] = true
				recount[nm] = true
				bound = append(bound, struct {
					name string
					val  *Term
				}{nm, na})
				subs[i] = Name(nm)
			}
			body, err := normalize(op.OpenWith(subs), e, fuel)
			if err != nil {
				return nil, err
			}
			for _, d := range deadClaims {
				body = e.hoistObligations(d, body, fuel)
			}
			// THE RECOUNT. The occurrences above were counted in the body BEFORE
			// it was normalised, and normalising can remove some: a sum's
			// eliminator names its payload in every arm, and folding the known
			// tag keeps one arm. So a pure value bound for occurring twice may
			// occur once, or not at all, in the body that is left. Then binding
			// it serves nothing, and it is in the way: with the payload a
			// conditional, `(let (if c A B) (fn (p) (p k…)))` leaves an
			// eliminator applied to a VARIABLE, which neither commuting
			// conversion reaches, and a sum of sums stops reducing
			// (sumofsums-2026-10-06). So substitute it, which is β's own
			// one-occurrence rule applied after the fact, and normalise again so
			// the conversions see the `if` in operator position. Sound for the
			// reason that rule is: the value is pure, and one occurrence
			// duplicates nothing (ADR 0010).
			again := map[string]*Term{}
			kept := bound[:0]
			for _, b := range bound {
				if recount[b.name] {
					switch programOccurrences(body, b.name) {
					case 0:
						// pure and unread: dropped, as β drops an unused pure
						// argument, but not its obligations (the book's 81):
						// they are statements of the program, owed where written
						// whoever reads the value, so each moves onto the body,
						// whose value a mark leaves alone.
						body = e.unread(b.name, b.val, body, fuel)
						continue
					case 1:
						// Once in the text, and once in evaluation: not under a
						// loop's body or a table's rule (ADR 0071).
						if e.workNamed(body, b.name) <= 1 {
							again[b.name] = b.val
							continue
						}
					}
				}
				kept = append(kept, b)
			}
			bound = kept
			if len(again) > 0 {
				if body, err = normalize(subst(body, again), e, fuel); err != nil {
					return nil, err
				}
			}
			if callee != "" {
				if body, err = e.markCall(callee, subs, args, body, fuel); err != nil {
					return nil, err
				}
			}
			// Wrap innermost-last so the bindings nest in source order.
			for i := len(bound) - 1; i >= 0; i-- {
				// η FOR PRODUCTS: a value whose every tail is an n-tuple is
				// taken apart where it is bound, so each `(r k)` in the body is
				// a β-redex rather than an eliminator applied to a variable.
				// Read or not: r = (π₁ r, …, πₙ r) holds of every r, so an
				// unread binding keeps its value's effects and drops its
				// components, where it reached lowering as a closure.
				//
				// n = 0 is η FOR THE TERMINAL OBJECT: r = () for every r : 1,
				// so a binding of a unit, `ignore`'s value under `seq`, is
				// taken apart into no components (spec/errors.md §7.3).
				// a sum of atoms is its uses, and one at the end of a host
				// call's continuation is bound there (sumatoms.go)
				if t, ok := e.tailSum(bound[i].val, Fn([]string{bound[i].name}, body)); ok {
					if body, err = normalize(t, e, fuel); err != nil {
						return nil, err
					}
					continue
				}
				// A STATEMENT'S CONDITIONAL IS A JOIN (unitjoin.go): its value is the unit in each
				// arm, so what follows it is one continuation and not one an arm
				if t, ok := e.unitBound(bound[i].name, bound[i].val, body); ok {
					body = t
					continue
				}
				if n, ok := e.tupleTails(bound[i].val, false); ok && n != 1 {
					cs := e.freshNames(n, body, bound[i].val)
					comps := []*Term{Name(TupleBinder)}
					for _, c := range cs {
						comps = append(comps, Name(c))
					}
					tup := Fn([]string{TupleBinder}, &Term{Kind: KApp, Kids: comps})
					k := Fn(cs, subst(body, map[string]*Term{bound[i].name: tup}))
					if body, err = normalize(App(bound[i].val, k), e, fuel); err != nil {
						return nil, err
					}
					continue
				}
				// η FOR RECORDS, the same law: a bound record is the lets of its
				// components (reduceLet, ADR 0128).
				if _, ok := e.recordTails(bound[i].val, false); ok && !PlantRecordLetWhole {
					if body, err = e.reduceLet(Name("let"), []*Term{bound[i].val, Fn([]string{bound[i].name}, body)}, fuel); err != nil {
						return nil, err
					}
					continue
				}
				body = App(Name("let"), bound[i].val, Fn([]string{bound[i].name}, body))
				if out, ok := e.absorb(body.Kids); ok {
					body = out
				}
			}
			return body, nil
		}
		// The conditional on a known condition. It was the ONLY evaluation
		// reduction performed until `=` on two integer literals joined it above
		// (2026-08-22, for sums) — so the pair of them is now the whole of it,
		// and it is worth being exact about why neither violates "no primitive
		// is ever evaluated" (state.md §3): `if` and `=` are the LANGUAGE's
		// names, injected into every target, and `true`/`false` are not
		// primitive applications. Nothing about the target is being decided
		// here (booleans.md §4.3). `(go.+ 1 2)` still does not fold.
		//
		// Sound for an IMPURE untaken branch, and for a different reason than
		// β's. β may not drop an impure argument because the argument would
		// have run; here the branch genuinely does not run. The structural
		// rules are not involved.
		//
		// ADR 0009 is satisfied trivially: boolean algebra is exact, so there
		// is no compile-time/runtime discrepancy to preserve.
		// `=` ON TWO INTEGER LITERALS folds, and this is the first entry in the
		// constant-folding table tables.md predicted — where `((array 1 2 3) 1)
		// → 2` and `(go.+ 1 2) → 3` are the same kind of step, not new rules.
		//
		// It is here because SUMS need it. A sum's tag is a literal after
		// reduction, so `(case (ok n) …)` reduced to `(if (= 0 0) … …)` — the
		// sum had vanished and left a tautological test behind, which is a
		// static cost the two-level language says should not exist.
		//
		// Narrow deliberately: integers only, `=` only. ADR 0009 permits it
		// because integer equality inside the portable window is bit-identical
		// on every target — the thing that is NOT true of float arithmetic,
		// which is why Go folds `0.1+0.2` two different ways and why nothing
		// here folds a float.
		//
		// GENERALISED to the rest of integer arithmetic once the operators
		// became the LANGUAGE's. That order matters: folding `go.+` would have
		// meant assuming a particular host's semantics, and `+` has semantics
		// the language defines and integers.md verified on all four.
		// ONLY A PURE ONE (ADR 0010): an effectful application is not its
		// value, so folding it erased its effect. A target declaring `*` impure
		// had `1 * 2` folded to 2 and `fn(n) { 7 }(3 * 4)` left binding 12, the
		// call gone and its binding kept (book, the 10-06 pass's finding 3).
		if op.Kind == KName && (op.Name == "~" || op.Name == "utf8-encode") && e.Prim[op.Name] && (e.Pure[op.Name] || PlantFoldImpure) && len(args) == 1 {
			a, err := normalize(args[0], e, fuel)
			if err != nil {
				return nil, err
			}
			if out, ok := e.foldUnary(op.Name, a); ok {
				return out, nil
			}
			return &Term{Kind: KApp, Kids: []*Term{op, a}}, nil
		}
		if op.Kind == KName && langFoldable[op.Name] && e.Prim[op.Name] && (e.Pure[op.Name] || PlantFoldImpure) && len(args) == 2 {
			a, err := normalize(args[0], e, fuel)
			if err != nil {
				return nil, err
			}
			b, err := normalize(args[1], e, fuel)
			if err != nil {
				return nil, err
			}
			// A where-mark on an operand is hoisted, so the fold still sees the
			// literal the mark wraps (ADR 0028).
			if IsRequireWhere(a) || IsRequireWhere(b) {
				ia, ma := peelWheres(a)
				ib, mb := peelWheres(b)
				inner, err := normalize(&Term{Kind: KApp, Kids: []*Term{op, ia, ib}}, e, fuel)
				if err != nil {
					return nil, err
				}
				return wrapWheres(wrapWheres(inner, mb), ma), nil
			}
			if err := literalTags(op.Name, a, b); err != nil {
				return nil, err
			}
			if out, ok := e.foldExact(op.Name, a, b); ok {
				return out, nil
			}
			// EQUALITY AT A SORT THE TERM SHOWS (ADR 0186), outside this frame,
			// which Ω's depth leaves no room to grow (eqDiagonal)
			if op.Name == "=" {
				if r, err := e.eqDiagonal(a, b, fuel); r != nil || err != nil {
					return r, err
				}
			}
			// A COMPARISON OF CLOSED INTEGERS FOLDS EXACTLY, a literal past the
			// word included (2^64 − 1 is staged as 18446·10¹⁵ + …): its value is
			// a Boolean, which every target holds, so no answer can change
			// (ADR 0009 governs integers a fold would produce, and this produces
			// none). lib/bytes' width of a 64-bit codec is decided so.
			if e.Word != (Word{}) {
				if out, ok := foldClosedComparison(op.Name, a, b); ok {
					return out, nil
				}
			}
			if out, ok := e.absorb([]*Term{op, a, b}); ok {
				return out, nil
			}
			// A DIFFERENCE COMPARED WITH 0 IS ITS TERMS COMPARED: ℤ is an ordered
			// group, < invariant under translation, so x − y R 0 ⇔ x R y and
			// 0 R x − y ⇔ y R x for R among < <= > >= =, exactly, an equation
			// between pure terms (ADR 0114). The difference need not exist: a
			// comparator's x − y past the word was the double word on Go and a
			// BigInt per comparison on JavaScript, where x < y is the word's
			if out, ok := e.differenceCompared(op.Name, a, b); ok {
				return normalize(out, e, fuel)
			}
			return &Term{Kind: KApp, Kids: []*Term{op, a, b}}, nil
		}
		// inf and sup ARE A RANGE'S ENDS: on lo..hi with literal ends, the least
		// and the greatest element, the order's infimum and supremum, which a
		// finite range attains. Static: a range has no run-time value, so either
		// folds here or the residual is refused (Law S, staged).
		if op.Kind == KName && (op.Name == "inf" || op.Name == "sup") && e.Prim[op.Name] && len(args) == 1 {
			return e.infSup(op, args[0], fuel)
		}
		// A CALLBACK'S STATE, ITS SLOT (ADR 0133, core/slot.go): a reference's
		// read and write, and the slot's loads and stores.
		if op.Kind == KName && op.Name == GetName && len(e.Slots) > 0 {
			// a projection of a struct a host keeps reads that field alone (core/keptstruct.go)
			if n, path, ok := hostPath(t); ok && path != "" {
				return normalize(App(Name(SGetName), Str(n), Str(path)), e, fuel)
			}
		}
		if op.Kind == KName && op.Name == SExtName && len(args) == 1 {
			return e.slotExt(args[0], fuel)
		}
		if op.Kind == KName && (op.Name == SGetName || op.Name == SSetName || op.Name == DerefPName || op.Name == SetRefName || op.Name == SAddrName) {
			if v, ok, err := e.slotStep(op, args); err != nil {
				return nil, err
			} else if ok {
				return normalize(v, e, fuel)
			}
		}
		// A SEGMENT AT A C CALL IS ITS PROJECTIONS (ADR 0132): F(…, b[lo:hi], …)
		// is F#seg(…, b, lo, hi, …), the region passed as &b[lo] and hi − lo.
		if op.Kind == KName && e.Segments[op.Name] != nil {
			if v, ok := segmentCall(op, args, e.Segments[op.Name]); ok {
				return normalize(v, e, fuel)
			}
		}
		// AN `_In_` STRUCT'S ARGUMENT IS A REFERENCE TO ITS ENCODING (record.go).
		if op.Kind == KName && e.InStructs[op.Name] != nil {
			if t, ok, err := e.inStructArgs(op, args, fuel); ok || err != nil {
				return t, err
			}
		}
		// A RECORD'S OBLIGATION IS ITS COMPONENTS' (record.go): r ∈ Π S_l iff
		// each r.l ∈ S_l, split where the argument is seen.
		if op.Kind == KName && op.Name == RequireName && len(args) == 4 && args[2].Kind == KStr && IsRecord(args[2].Str) {
			if t, ok, err := e.splitRecordRequire(op, args, fuel); ok || err != nil {
				return t, err
			}
		}
		// A LOOP OVER A RECORD IS A LOOP OVER ITS COMPONENTS (record.go, curryLoop).
		if op.Kind == KName && op.Name == "loop" && e.Prim["loop"] && len(args) >= 2 && args[0].Kind == KFn && !PlantRecordLetWhole {
			if c, ok, err := e.loopVars(op, args, fuel); ok || err != nil {
				return c, err
			}
		}
		// A CLAIM ON A RECORD IS A CLAIM ON EACH COMPONENT (ADR 0128, data.md
		// §4.2): e ∈ Π_l S_l iff e.l ∈ S_l for every l, so `p ∈ Point = record { … }`
		// is the record of its components' claims, which projection and the
		// binders' currying then read as any record value.
		if op.Kind == KName && op.Name == AscribeName && len(args) == 2 && args[0].Kind == KStr && !PlantClaimHidesRecord {
			if t, ok, err := e.recordClaim(args, fuel); ok || err != nil {
				return t, err
			}
		}
		// A RECORD'S PROJECTION AND OVERRIDE, the lens laws as δ-rules (record.go,
		// ADR 0128).
		if op.Kind == KName && len(args) >= 2 && args[0].Kind == KStr &&
			(op.Name == GetName && len(args) == 2 || op.Name == WithName && len(args) == 3) {
			if t, ok, err := e.recordRule(op, args, fuel); ok || err != nil {
				return t, err
			}
		}
		// zero(T), A RECORD SET'S ZERO (data.md §4.6): the language's where no
		// definition of the program's is named `zero` (a module's own is found
		// first, as `some` and `none` are).
		if op.Kind == KName && op.Name == ZeroName && len(args) == 1 && e.Defs[ZeroName] == nil && !e.Prim[ZeroName] {
			ty := TypeName(args[0])
			if e.UnfoldSet != nil {
				ty = e.UnfoldSet(ty) // a target's set, its definition (records-research §3.5)
			}
			z, err := zeroOf(ty)
			if err != nil {
				return nil, err
			}
			return normalize(z, e, fuel)
		}
		// `len` on a table whose length is known. See tableLen.
		if op.Kind == KName && op.Name == "len" && e.Prim["len"] && len(args) == 1 {
			// The ARGUMENT has to be normalised first: `(len a)` where `a` is a
			// definition arrives as a name, and δ is what turns it into the
			// `(array …)` whose length is visible.
			na, err := normalize(args[0], e, fuel)
			if err != nil {
				return nil, err
			}
			if IsRequireWhere(na) {
				in, ms := peelWheres(na)
				inner, err := normalize(&Term{Kind: KApp, Kids: []*Term{op, in}}, e, fuel)
				if err != nil {
					return nil, err
				}
				return wrapWheres(inner, ms), nil
			}
			if n, ok := e.tableLen([]*Term{na}); ok {
				return normalize(n, e, fuel)
			}
			if out, ok := e.absorb([]*Term{op, na}); ok {
				return out, nil
			}
			return &Term{Kind: KApp, Kids: []*Term{op, na}}, nil
		}

		var cond *Term
		if op.Kind == KName && op.Name == "if" && e.Prim["if"] && len(args) == 3 {
			c, err := normalize(args[0], e, fuel)
			if err != nil {
				return nil, err
			}
			if IsRequireWhere(c) {
				in, ms := peelWheres(c)
				inner, err := normalize(&Term{Kind: KApp, Kids: []*Term{op, in, args[1], args[2]}}, e, fuel)
				if err != nil {
					return nil, err
				}
				return wrapWheres(inner, ms), nil
			}
			if c.Kind == KBool {
				if c.IsTrue() {
					return normalize(args[1], e, fuel)
				}
				return normalize(args[2], e, fuel)
			}
			cond = c
		}
		out := make([]*Term, 0, len(t.Kids))
		out = append(out, op)
		for i, a := range args {
			if i == 0 && cond != nil { // already normalised above
				out = append(out, cond)
				continue
			}
			na, err := normalize(a, e, fuel)
			if err != nil {
				return nil, err
			}
			out = append(out, na)
		}
		if ab, ok := e.absorb(out); ok {
			return ab, nil
		}
		// TWO LAWS OF THE CONDITIONAL, on bool = 1 + 1 (ADR 0017):
		//
		//	(if c true false)  ⟶  c       η: the eliminator applied to the
		//	                               constructors is the identity
		//	(if c a a)         ⟶  a       idempotence, for a c with no effect
		//
		// The second needs c pure: dropping its evaluation is weakening, which
		// ADR 0010 allows only for a pure term. Both arrive with the error model,
		// where `(case o none true (some e) false)` and a discard that fails
		// the same way on both arms reduce to exactly these (oskinds-2026-10-06).
		if cond != nil && len(out) == 4 {
			var err error
			if out[2], out[3], err = e.given(cond, out[2], out[3], fuel); err != nil {
				return nil, err
			}
			a, b := out[2], out[3]
			if a.Kind == KBool && b.Kind == KBool && a.IsTrue() && !b.IsTrue() {
				return cond, nil
			}
			if a.Equal(b) && e.pureTerm(cond, map[string]bool{}) {
				return a, nil
			}
		}
		return e.constantVars(e.factsOut(out), fuel)
	}
	return nil, fmt.Errorf("unknown term kind %d", t.Kind)
}

// duplicable reports whether a normalised term may be copied freely.
//
// Literals and variables are obviously free. Abstractions are the interesting
// case: a duplicated λ MUST be substituted or fusion dies — in the dot product
// the two copies of the zip term reduce to *different* small things, (alen p)
// and a multiply, and that is the entire mechanism. Duplicating a λ that does
// not reduce away costs code size, which is the measured specialize-versus-
// outline tradeoff, not a correctness problem.
//
// Everything else is an application of a primitive, which may allocate, and
// allocation is what no host can hoist.
func duplicable(t *Term) bool {
	if IsRequire(t) {
		return duplicable(t.Kids[4]) // a measurement mark is its argument
	}
	if IsRequireWhere(t) {
		return duplicable(t.Kids[3]) // a where-mark is its body
	}
	switch t.Kind {
	case KInt, KDec, KStr, KBool, KName, KFn, KBound:
		return true
	}
	// A SLOT'S REFERENCE is its name, a constant (core/slot.go), and a variable handed on a variable (latent.go)
	if isSRef(t) || isFnCall(t) {
		return true
	}
	// A CLOSED INTEGER ONE WORD HOLDS is a constant, a literal past the signed
	// word staged as closed arithmetic (2^64 − 1 is 18446·10¹⁵ + …): free to
	// copy, as a literal is. Past the unsigned word it is a bignum computed at
	// run time, work that stays where it was written (ADR 0071): big-sign's
	// 2^200 copied into each branch was refused by the emission check.
	if t.Kind == KApp {
		if v, ok := closedBig(t); ok && v.CmpAbs(wordBound) <= 0 {
			return true
		}
	}
	// A RANGE IS A STATIC VALUE with no run-time existence, so copying it costs
	// nothing, as copying a λ does: lo..hi with copyable ends.
	if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == ".." {
		_, closedLo := closedBig(t.Kids[1])
		_, closedHi := closedBig(t.Kids[2])
		return (duplicable(t.Kids[1]) || closedLo) && (duplicable(t.Kids[2]) || closedHi)
	}
	// A TUPLE OF COPYABLE COMPONENTS is a function too, eliminated by applying
	// it, so copying it copies a description: a codec, (k, lo, hi, order).
	if t.Kind == KApp && len(t.Kids) > 1 && t.Kids[0].Kind == KName && t.Kids[0].Name == "tuple" {
		for _, k := range t.Kids[1:] {
			if !duplicable(k) {
				return false
			}
		}
		return true
	}
	// A RECORD OF COPYABLE COMPONENTS, a projection or an override of one, is a
	// tuple under a bijection (ADR 0128), so it copies as a tuple does: each
	// copy is erased by a δ-rule or placed as one access (record.go).
	if _, ok := isRecValue(t); ok || isRecForm(t, GetName, 2) || isRecForm(t, WithName, 3) {
		for _, k := range t.Kids[2:] {
			if !duplicable(k) {
				return false
			}
		}
		return true
	}
	return false
}

// VersionPrefix begins the name of a version the state translation binds
// (core/cell.go): a store's new table, or a borrow's handed-back buffer.
const VersionPrefix = "#v"

// firstUse reports whether the bound variable (depth, index) of t is the first
// thing t evaluates, unconditionally: reached through an application's
// operator and arguments in order, a let's value, a loop's initializers or an
// if's condition, with only pure terms evaluated before it, and not under a λ, a
// loop's body or a branch.
func (e *Env) firstUse(t *Term, depth, index int, value *Term) bool {
	e.initHole = !containsLoop(value)
	found, _ := e.headUse(t, depth, index)
	return found
}

// containsLoop reports a loop in t.
func containsLoop(t *Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName && t.Kids[0].Name == "loop" {
		return true
	}
	for _, k := range t.Kids {
		if containsLoop(k) {
			return true
		}
	}
	return false
}

// headUse walks t in evaluation order: found when it reaches the variable,
// stop when it reaches an effect, a branch or a body first.
func (e *Env) headUse(t *Term, depth, index int) (found, stop bool) {
	switch t.Kind {
	case KBound:
		if t.Depth == depth && t.Index == index {
			return true, true
		}
		return false, false
	case KName, KInt, KDec, KStr, KBool:
		return false, false
	case KFn:
		// A value: its body runs where it is applied, later or never.
		return false, boundOccurrences(t, depth, index) > 0
	}
	if len(t.Kids) == 0 {
		return false, false
	}
	op := t.Kids[0]
	args := t.Kids[1:]
	seq := func(ts ...*Term) (bool, bool) {
		for _, k := range ts {
			if f, s := e.headUse(k, depth, index); f || s {
				return f, true
			}
			if !e.settled(k) {
				return false, true
			}
		}
		return false, false
	}
	if op.Kind == KName {
		switch {
		case op.Name == "if" && len(args) == 3:
			if f, _ := seq(args[0]); f {
				return true, true
			}
			return false, true
		case op.Name == "loop" && len(args) >= 1:
			// A LOOP'S INITIALIZER is a hole for a value that holds no loop: a
			// store chain there is what the content facts induct on (array-
			// facts.md), and a loop there would be analysed again for every
			// candidate invariant Houdini checks against the initializer
			// (freq compiled 1.5× slower; storeorder-2026-10-15 §3).
			if !e.initHole {
				return false, true
			}
			if f, s := seq(args[1:]...); f || s {
				return f, true
			}
			return false, true
		case op.Name == "let" && len(args) == 2 && args[1].Kind == KFn:
			if f, s := seq(args[0]); f || s {
				return f, true
			}
			return e.headUse(args[1].Kids[0], depth+1, index)
		}
		return seq(args...)
	}
	if op.Kind == KFn && len(op.Params) == len(args) {
		// A β-redex: its arguments, then its body.
		if f, s := seq(args...); f || s {
			return f, true
		}
		return e.headUse(op.Kids[0], depth+1, index)
	}
	if len(args) == 1 && args[0].Kind == KFn && op.Kind == KApp {
		// An elimination: the eliminated term, then the continuation.
		if f, s := seq(op); f || s {
			return f, true
		}
		return e.headUse(args[0].Kids[0], depth+1, index)
	}
	// AN OPERATOR IS NO HOLE: a table read and a call keep a variable there,
	// and lowering takes no other application as an operator.
	if op.Kind == KBound && op.Depth == depth && op.Index == index {
		return false, true
	}
	return seq(t.Kids...)
}

// boundOccurrences counts uses of ONE bound variable, saturating at 2. No
// shadowing check: an inner binder simply sits at a different depth.
func boundOccurrences(t *Term, depth, index int) int {
	switch t.Kind {
	case KBound:
		if t.Depth == depth && t.Index == index {
			return 1
		}
		return 0
	case KName, KInt, KDec, KStr, KBool:
		return 0
	case KFn:
		return boundOccurrences(t.Kids[0], depth+1, index)
	}
	n := 0
	for _, k := range t.Kids {
		n += boundOccurrences(k, depth, index)
		if n >= 2 {
			return 2
		}
	}
	return n
}

// occurrences counts free occurrences of name in t, saturating at 2 — the
// decision only needs to distinguish "at most once" from "more than once".
// programOccurrences is occurrences outside the calls' sort claims (ADR
// 0154): a claim's copy of an argument is logic, erased once decided, so the
// program reads a name only where it is evaluated, and β's one-use rule counts
// those. A claim reading a name takes its value with the body wherever β
// substitutes it (subst reaches inside), and where the binding is dropped
// (unread).
func programOccurrences(t *Term, name string) int {
	if PlantClaimCounted {
		return occurrences(t, name)
	}
	switch t.Kind {
	case KName:
		if t.Name == name {
			return 1
		}
		return 0
	case KInt, KDec, KStr, KBool, KBound:
		return 0
	case KFn:
		return programOccurrences(t.Kids[0], name)
	}
	if IsRequireWhere(t) && IsSortClaim(t.Kids[2]) {
		return programOccurrences(t.Kids[3], name)
	}
	n := 0
	for _, k := range t.Kids {
		n += programOccurrences(k, name)
		if n >= 2 {
			return 2
		}
	}
	return n
}

// PlantClaimCounted counts a claim's copy as the program's occurrence, as
// before: a binding read once and copied by a claim stays a binding
// (TestAClaimsCopyIsNoUse).
var PlantClaimCounted bool

// unread drops the binding of name to a pure val nothing evaluates: its
// obligations move onto body (the book's 81), and a claim's copy reading name
// takes the value (programOccurrences).
func (e *Env) unread(name string, val, body *Term, fuel *int) *Term {
	if !PlantDeadClaimDropped {
		body = e.hoistObligations(val, body, fuel)
	}
	if occurrences(body, name) > 0 {
		body = subst(body, map[string]*Term{name: val})
	}
	return body
}

func occurrences(t *Term, name string) int {
	switch t.Kind {
	case KName:
		if t.Name == name {
			return 1
		}
		return 0
	case KInt, KDec, KStr, KBool, KBound:
		return 0
	case KFn:
		// The CLOSED body, as subst reads it: a bound variable is an index, so
		// every name inside is free and no parameter shadows one. Opening the
		// body by its hints and reading a parameter of this spelling as a
		// shadow counted no occurrence of a name β had put under such a λ, and
		// the recount dropped a binding that was read
		// (TestABindingIsKeptUnderABinderOfItsSpelling).
		return occurrences(t.Kids[0], name)
	}
	n := 0
	for _, k := range t.Kids {
		n += occurrences(k, name)
		if n >= 2 {
			return 2
		}
	}
	return n
}

// Occurs reports whether name is used in t. Backends need this to recognise a
// residual `let` whose binder is used zero times: that is a sequencing point
// (effects.md §5), the binding has no reader, and Go rejects the program if one
// is emitted anyway.
func Occurs(t *Term, name string) bool { return occurrences(t, name) > 0 }

// subst replaces FREE NAMES, in the locally nameless representation (core-0,
// concerns.md §1.3): a binder holds indices, so inside a closed body every name
// is free, and substitution needs no opening, no shadowing test and no
// freshening. Capture is unrepresentable, not merely avoided.
//
// A substituend may itself hold indices: a value normalised inside a λ's closed
// body refers to that λ's parameters, and to every binder around it, by depth.
// Put under k more binders, each such index must count k more, so it is shifted
// by the depth it lands at, as openWith shifts β's arguments. That is the whole
// difference from the substitution this replaced, which opened each λ it passed
// and put the value in unshifted: sound only for a value with no index in it.
// β's recount handed it one, a loop variable inside a `try`'s payload, and the
// result referred to a binder one level out (sumloop-2026-10-06).
//
// It rests on the representation's invariant (CLAUDE.md, "Body() and openFresh
// rebuild terms"): a λ's closed body never contains a free name equal to its own
// parameter. So no binder below can mean a name in m.
func subst(t *Term, m map[string]*Term) *Term {
	if len(m) == 0 {
		return t
	}
	return substAt(t, m, 0)
}

func substAt(t *Term, m map[string]*Term, depth int) *Term {
	switch t.Kind {
	case KName:
		if r, ok := m[t.Name]; ok {
			return shift(r, 0, depth)
		}
		return t
	case KInt, KDec, KStr, KBool, KBound:
		return t
	case KFn:
		return &Term{Kind: KFn, Params: t.Params, Kids: []*Term{substAt(t.Kids[0], m, depth+1)}}
	case KApp:
		kids := make([]*Term, len(t.Kids))
		for i, k := range t.Kids {
			kids[i] = substAt(k, m, depth)
		}
		return &Term{Kind: KApp, Kids: kids}
	}
	return t
}

func occupied(name string, danger map[string]bool, params []string) bool {
	if danger[name] {
		return true
	}
	for _, p := range params {
		if p == name {
			return true
		}
	}
	return false
}

func freeVars(t *Term) map[string]bool {
	out := map[string]bool{}
	var walk func(t *Term, bound map[string]bool)
	walk = func(t *Term, bound map[string]bool) {
		switch t.Kind {
		case KName:
			if !bound[t.Name] {
				out[t.Name] = true
			}
		case KInt, KDec, KStr, KBool, KBound:
		case KFn:
			inner := make(map[string]bool, len(bound)+len(t.Params))
			for k := range bound {
				inner[k] = true
			}
			for _, p := range t.Params {
				inner[p] = true
			}
			walk(t.Body(), inner)
		default:
			// A CASE NOT YET EXPANDED binds its patterns' names in its arm
			if headIs(t, "case") && len(t.Kids) >= 4 && len(t.Kids)%2 == 0 {
				walk(t.Kids[1], bound)
				for i := 2; i+1 < len(t.Kids); i += 2 {
					inner := make(map[string]bool, len(bound)+1)
					for k := range bound {
						inner[k] = true
					}
					pat := t.Kids[i]
					if headIs(pat, PatIfMark) {
						patternNames(pat.Kids[1], inner)
						walk(pat.Kids[2], inner)
					} else {
						patternNames(pat, inner)
					}
					walk(t.Kids[i+1], inner)
				}
				return
			}
			for _, k := range t.Kids {
				walk(k, bound)
			}
		}
	}
	walk(t, map[string]bool{})
	return out
}

// patternNames adds the names a case's pattern binds to out.
func patternNames(p *Term, out map[string]bool) {
	switch {
	case headIs(p, PatNameMark), headIs(p, PatInMark):
		out[p.Kids[1].Name] = true
	case headIs(p, PatTagMark):
		if len(p.Kids) == 3 {
			if p.Kids[2].Kind == KName {
				out[p.Kids[2].Name] = true
			} else {
				patternNames(p.Kids[2], out)
			}
		}
	case headIs(p, PatTupleMark):
		for _, k := range p.Kids[1:] {
			if k.Kind == KName {
				out[k.Name] = true
			} else {
				patternNames(k, out)
			}
		}
	case p.Kind == KApp && len(p.Kids) == 2 && !headIs(p, PatLitMark):
		if p.Kids[1].Kind == KName {
			out[p.Kids[1].Name] = true
		} else {
			patternNames(p.Kids[1], out)
		}
	}
}

// Residual reports names in a normalised term that the target cannot express —
// the ways in which it failed to reach normal form. An empty result means the
// term is fully in the target's vocabulary.
//
// A recursive definition is NOT a failure. δ deliberately does not unfold it
// (core-0 §6), so it survives as a target function, which is correct: `(def f
// (f))` denotes ⊥ and compiles to a function that calls itself. Reporting it
// here would flag the correct compilation of a well-defined term as an error.
func Residual(t *Term, e *Env) []string {
	found := map[string]bool{}
	// `again` is bound by the enclosing loop and by nothing else, so it is not
	// residual there — the same rule scope() applies, arriving here late.
	//
	// It arrived late because it was never reached: ADR 0015 was built and
	// benchmarked entirely through `gen`, which emits a function, and this
	// check lives in `build`, which makes a binary. Every loop program was
	// therefore refused by the one command that produces an artifact, and no
	// test noticed, because no test built one. Found writing the fourth target.
	var walk func(t *Term, bound map[string]bool, inLoop bool)
	walk = func(t *Term, bound map[string]bool, inLoop bool) {
		switch t.Kind {
		case KName:
			if bound[t.Name] || (t.Name == "again" && inLoop) {
				return
			}
			// the logic's formers live in a claim's condition, which ε
			// erases (ADR 0145): a proven invariant's mark keeps its
			// formula as a fact of its loop, and no printer reads it
			if !e.Prim[t.Name] && !e.Rec[t.Name] && !e.Kept[t.Name] && !IsFormulaHead(t.Name) && !openEnd(t.Name) {
				found[t.Name] = true
			}
		case KInt, KDec, KStr, KBool, KBound:
		case KFn:
			inner := make(map[string]bool, len(bound)+len(t.Params))
			for k := range bound {
				inner[k] = true
			}
			for _, p := range t.Params {
				inner[p] = true
			}
			walk(t.Body(), inner, inLoop)
		default:
			// (loop (fn (x…) body) z…): only the abstraction is under the
			// binder. The initial values are evaluated outside it.
			isLoop := t.Kind == KApp && t.Op().Kind == KName && t.Op().Name == "loop"
			for i, k := range t.Kids {
				walk(k, bound, inLoop || (isLoop && i == 1))
			}
		}
	}
	walk(t, map[string]bool{}, false)
	out := make([]string, 0, len(found))
	for n := range found {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// substPublic exposes capture-avoiding substitution for backends.
func substPublic(t *Term, m map[string]*Term) *Term { return subst(t, m) }

// CheckScope reports names that are bound nowhere.
//
// This is **name resolution**, and it is a separate question from the covering
// check even though both look at free names:
//
//	scope    — is this name bound anywhere at all?   A PROGRAM error.
//	covering — can THIS target provide it?           ADR 0001's portability property.
//
// Conflating them left three holes. `oro` printed a warning and exited 0; `gen`
// never checked at all; and a name that appears only in a definition the program
// never reaches was never looked at, so a typo in unused code was invisible.
// That last one is the classic reason name resolution walks EVERYTHING rather
// than only what reduction happens to visit.
//
// It runs before reduction, so the report names the definition the mistake is
// in rather than wherever substitution later carried it.
//
// It also rejects recursion, for the reason in ADR 0014. The two live in one
// method because they are the same question — can this target run this program
// — and because the two-call-site version of the recursion check drifted from
// the scope check within a day of being written.
func (e *Env) CheckProgram(terms []*Term) error {
	if err := e.checkScope(terms); err != nil {
		return err
	}
	return e.checkRecursion()
}

func (e *Env) checkScope(terms []*Term) error {
	for _, name := range sortedKeys(e.Defs) {
		if err := e.scope(e.Defs[name], map[string]bool{}, "in "+ShowName(name)); err != nil {
			return err
		}
	}
	for _, t := range terms {
		if err := e.scope(t, map[string]bool{}, "at the top level"); err != nil {
			return err
		}
	}
	return nil
}

func (e *Env) scope(t *Term, bound map[string]bool, where string) error {
	// zero(T)'S ARGUMENT IS A SET, a static value the reducer reads by its name
	// (a target's C type included, record.go), not a term whose names are bound.
	if t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == ZeroName &&
		e.Defs[ZeroName] == nil && !bound[ZeroName] {
		return nil
	}
	switch t.Kind {
	case KInt, KDec, KStr, KBool, KBound:
		return nil
	case KName:
		// `#any`, the unconstrained value, is the language's own (Theorem R,
		// data.md §5.5.5), on every target, and no source can write it; so is
		// `#elim`, the cell translation's claim the reducer decides; and
		// `#segment`, J's b[lo:hi], which δ rewrites to a rule (segment); and a
		// range, a static value Law S keeps out of the residual (staged).
		if bound[t.Name] || e.Prim[t.Name] || e.Sets[t.Name] || t.Name == AnyName || t.Name == ElimName || t.Name == FnCallName || t.Name == PhiName || t.Name == SegmentName ||
			t.Name == ".." || t.Name == AdoptName || t.Name == OwnedName ||
			openEnd(t.Name) || // of a claim's set, carried to its caller
			t.Name == RecName || t.Name == RecSetName || t.Name == GetName || t.Name == WithName ||
			t.Name == SGetName || t.Name == SSetName || t.Name == SAddrName || t.Name == SRefName || t.Name == DerefPName || t.Name == SetRefName ||
			t.Name == CbFnName || IsFormulaHead(t.Name) {
			// a callback's state, its slot and a cell parameter's reference
			// (ADR 0133, core/slot.go); and the logic's four formers (ADR 0145),
			// which only a claim's condition holds
			return nil
		}
		if _, ok := e.Defs[t.Name]; ok {
			return nil
		}
		if t.Name == ZeroName {
			return nil // the language's zero(T), where no definition takes the name (record.go)
		}
		return fmt.Errorf("%s: %s is not bound — it is not a parameter, not a definition, "+
			"and not a primitive on this target%s", where, ShowName(t.Name), e.importHint(t.Name))
	case KFn:
		inner := make(map[string]bool, len(bound)+len(t.Params))
		for k := range bound {
			inner[k] = true
		}
		for _, p := range t.Params {
			inner[p] = true
		}
		return e.scope(t.Body(), inner, where)
	}
	// `again` is bound by the enclosing loop, and only there. The reader has
	// already checked its arity and position (iteration.md §2); this is the
	// scope half, so an `again` outside any loop is reported like any other
	// unbound name rather than reaching the emitter.
	if t.Kind == KApp && t.Op().Kind == KName && t.Op().Name == "loop" && len(t.Args()) >= 1 {
		if lam := t.Args()[0]; lam.Kind == KFn {
			inner := make(map[string]bool, len(bound)+len(lam.Params)+1)
			for k := range bound {
				inner[k] = true
			}
			for _, p := range lam.Params {
				inner[p] = true
			}
			inner["again"] = true
			if err := e.scope(lam.Body(), inner, where); err != nil {
				return err
			}
			for _, a := range t.Args()[1:] {
				if err := e.scope(a, bound, where); err != nil {
					return err
				}
			}
			return nil
		}
	}
	for _, k := range t.Kids {
		if err := e.scope(k, bound, where); err != nil {
			return err
		}
	}
	return nil
}

// checkRecursion rejects a definition that is defined in terms of itself.
//
// Recursion REDUCES correctly — δ declines to unfold a cycle, which is the
// standard partial-evaluation answer — and no backend emits one. That gap was
// reported at the emitter for one day, which meant `oro` accepted a program
// that `build` refused. ADR 0014 closes it the other way: recursion is not in
// the language, so it must fail at the earliest honest point.
//
// That point is here rather than in the reader, because whether a name is
// recursive depends on the TARGET: a target that provides the name natively
// never unfolds the definition, and markRecursive already skips those.
func (e *Env) checkRecursion() error {
	names := make([]string, 0, len(e.Rec))
	for n := range e.Rec {
		names = append(names, n)
	}
	if len(names) == 0 {
		return nil
	}
	sort.Strings(names)
	if len(names) == 1 {
		return fmt.Errorf("%s is recursive: it is defined in terms of itself, and recursion "+
			"is not in the language, since δ unfolds a definition and a cycle has no normal form "+
			"(ADR 0014). Iteration is `loop` with `again` (ADR 0015).\n"+
			"  If the self-reference was not deliberate, this definition is shadowing "+
			"the %s you meant.", names[0], names[0])
	}
	return fmt.Errorf("%s are mutually recursive, and recursion is not in the language, since δ "+
		"unfolds a definition and a cycle has no normal form (ADR 0014). Iteration is `loop` with "+
		"`again` (ADR 0015)", strings.Join(names, ", "))
}

// Shadowed reports definitions the target provides natively.
//
// This is ADR 0002 working — δ declines to unfold a name in P_T, so the target's
// own implementation is used and the definition is a fallback for targets that
// lack it. It is the single most consequential thing the compiler decides about
// a program, it is decided by a file the program does not name, and it was
// silent. So it is reported as a note rather than left to be discovered.
//
// It is deliberately NOT an error and deliberately not extended to a general
// shadowing report — see def.md §11 for what is not reported and why.
func (e *Env) Shadowed() []string {
	var out []string
	for n := range e.Defs {
		if e.Prim[n] {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// importHint explains an unresolved qualified name when the cause is an import
// that matched nothing at all.
//
// `(use geometrie)` for a module spelled `geometry` is silent at the import —
// a path with no file is how a TARGET-provided module looks — and then fails on
// the first member with a message about the member. Which is the wrong half of
// the name to look at.
func (e *Env) importHint(name string) string {
	i := strings.LastIndex(name, ".")
	if i < 0 {
		return ""
	}
	path := name[:i]
	if !e.unresolvedPaths[path] {
		return ""
	}
	for p := range e.Prim {
		if strings.HasPrefix(p, path+".") {
			return "" // the target does provide this module, just not this member
		}
	}
	// A CHILD OF A FILE READ (ADR 0166): a block `module X { … }` in a
	// library file P.oro is P/X, so a bare `use X` names another module
	var children []string
	for d := range e.Defs {
		if k := strings.LastIndex(d, "."); k > 0 && strings.HasSuffix(d[:k], "/"+path) {
			children = append(children, d[:k])
		}
	}
	sort.Strings(children)
	if len(children) > 0 {
		child := children[0]
		return fmt.Sprintf("\n  `use %s` matched no file on the search path; the block `module %s { … }` "+
			"of %s.oro is the module %s, a child of its file (ADR 0166): write `use %s`.",
			path, path, child[:len(child)-len(path)-1], child, child)
	}
	if fs := e.Misplaced[path]; len(fs) > 0 {
		pkg := path
		if i := strings.Index(path, "/"); i >= 0 {
			pkg = path[:i]
		}
		return fmt.Sprintf("\n  `use %s` matched no file on the search path and this target "+
			"provides no module %s either. %s provides it, but a fragment is read only in its "+
			"module's package (ADR 0184): move it into %s/, beside the program or in lib/.",
			path, path, strings.Join(fs, ", "), pkg)
	}
	return fmt.Sprintf("\n  `use %s` matched no file on the search path and this target "+
		"provides no module %s either, so every name from it is unbound. Check the path.",
		path, path)
}

// modLabel names a module in a diagnostic. The entry file's anonymous scope has
// no path, and calling it "" reads as a bug.
func modLabel(path string) string {
	if path == "" {
		return "the program"
	}
	return "module " + path
}

// isIfApp reports whether t is a residual `if` — a conditional whose branches
// survived because the condition is not known. That is the only shape
// case-of-case applies to.
func isIfApp(t *Term, e *Env) bool {
	return t.Kind == KApp && len(t.Kids) == 4 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == "if" && e.Prim["if"]
}

// isResidualLet reports a residual `(let v (fn (x) b))`.
func isResidualLet(op *Term, args []*Term, e *Env) bool {
	return op.Kind == KName && op.Name == "let" && e.Prim["let"] && len(args) == 2 &&
		args[1].Kind == KFn && len(args[1].Params) == 1
}

// reduceLet is a residual let's whole rule: β when its value is duplicable
// (see normalize), and otherwise the generic application's.
// PlantLetTupleWhole leaves a residual let's tuple whole
// (TestTwoEtaEqualCellsAreOne).
var PlantLetTupleWhole bool

// eliminated says the binder depth levels up, a let's one, stands in operator
// position in t: an eliminator stuck on it. One only stored waits for the
// reader of what it is stored in.
func eliminated(t *Term, depth int) bool {
	if t.Kind == KFn {
		return eliminated(t.Kids[0], depth+1)
	}
	if t.Kind == KApp && len(t.Kids) > 1 && t.Kids[0].Kind == KBound && t.Kids[0].Depth == depth && t.Kids[0].Index == 0 {
		return true
	}
	for _, k := range t.Kids {
		if eliminated(k, depth) {
			return true
		}
	}
	return false
}

// tupleApart is (λx. b) v, v a value of n-tuples: v taken apart into its
// components, x their tuple.
func (e *Env) tupleApart(v *Term, n int, lam *Term) *Term {
	cs := e.freshNames(n, lam, v)
	comps := []*Term{Name(TupleBinder)}
	for _, c := range cs {
		comps = append(comps, Name(c))
	}
	tup := Fn([]string{TupleBinder}, &Term{Kind: KApp, Kids: comps})
	return App(v, Fn(cs, lam.OpenWith([]*Term{tup})))
}

func (e *Env) reduceLet(op *Term, args []*Term, fuel *int) (*Term, error) {
	v, err := normalize(args[0], e, fuel)
	if err != nil {
		return nil, err
	}
	if (duplicable(v) || e.tagTree(v)) && !IsRequire(v) && !IsRequireWhere(v) {
		return normalize(args[1].OpenWith([]*Term{v}), e, fuel)
	}
	// A RECORD'S LET IS THE LETS OF ITS COMPONENTS (ADR 0128): the currying
	// isomorphism at β, (λq. b)⟨e₁, …, eₙ⟩ = (λc₁…cₙ. b[⟨c₁, …, cₙ⟩/q]) e₁ … eₙ,
	// so each component is bound or substituted on its own merits and q is
	// the record of names, which copies and is erased by its projections.
	// Bound in canonical order: the reader bound any effect in written order
	// first (recordFormer), so a component here is a name or pure.
	// A LET WHOSE VALUE IS A LET ENDING IN A RECORD is reassociated first, bind's
	// associativity, (m >>= f) >>= g = m >>= (λx. f x >>= g): the record is then
	// the inner let's body, where the rule below sees it. Only there, so no other
	// residual's shape changes.
	if isRecordTail(v) && isForm(v, e, "let") && len(v.Kids) == 3 && v.Kids[2].Kind == KFn && len(v.Kids[2].Params) == 1 {
		x := fieldName(v.Kids[2].Params[0], "a", args[1], v.Kids[2])
		inner := App(Name("let"), v.Kids[2].OpenWith([]*Term{Name(x)}), args[1])
		return normalize(App(Name("let"), v.Kids[1], Fn([]string{x}, inner)), e, fuel)
	}
	// A VALUE WHOSE TAILS ARE RECORDS, a loop's or a conditional's, is a product
	// under the bijection, taken apart where it is bound (takeApart).
	if _, rec := isRecValue(v); !rec && !PlantRecordLetWhole {
		if labels, ok := e.recordTails(v, false); ok {
			return normalize(e.takeApart(v, labels, args[1]), e, fuel)
		}
	}
	if labels, ok := isRecValue(v); ok && !PlantRecordLetWhole {
		names := make([]*Term, len(labels))
		for i, l := range labels {
			names[i] = Name(fieldName(args[1].Params[0], l, args[1], v))
		}
		body := args[1].OpenWith([]*Term{App(Name(RecName), append([]*Term{v.Kids[1]}, names...)...)})
		for i := len(labels) - 1; i >= 0; i-- {
			body = App(Name("let"), v.Kids[2+i], Fn([]string{names[i].Name}, body))
		}
		return normalize(body, e, fuel)
	}
	// A VALUE UNDER AN OBLIGATION: the obligation is moved out, to stand
	// around the let, where it is decided once, and the value it guards is
	// bound: let x = (#reqw c v) in b is (#reqw c (let x = v in b)). A codec's
	// width under its `where` (lib/bytes) is then the literal it is.
	if IsRequireWhere(v) {
		in, ms := peelWheres(v)
		if duplicable(in) && !IsRequire(in) {
			inner, err := normalize(args[1].OpenWith([]*Term{in}), e, fuel)
			if err != nil {
				return nil, err
			}
			return wrapWheres(inner, ms), nil
		}
	}
	// β'S ONE-EVALUATION RULE, ON A RESIDUAL LET (ADR 0071). β binds a pure
	// value whose use, when it looked, sat under a λ that might run many times:
	// a λ handed to a definition. Once that λ is applied, by staging, the use
	// may be evaluated once, or not at all; then the binding serves nothing, and
	// β's own rule applies: substitute, or drop a pure value unread. A table
	// read stays bound before an impure body, as β binds it (effects.md §7c).
	if b := args[1].Closed(); !IsRequire(v) && !IsRequireWhere(v) &&
		e.pureTerm(v, map[string]bool{}) && e.workOccurrences(b, 0, 0, []bool{false}) <= 1 &&
		!(e.crosses(v, args[1].Body(), args[1].Closed()) && !e.pureTerm(args[1].Body(), map[string]bool{})) {
		return normalize(args[1].OpenWith([]*Term{v}), e, fuel)
	}
	// A VERSION USED ONCE, FIRST: β's own rule (normalize).
	if b := args[1].Closed(); strings.HasPrefix(args[1].Params[0], VersionPrefix) &&
		boundOccurrences(b, 0, 0) == 1 && e.firstUse(b, 0, 0, v) && !IsRequire(v) && !IsRequireWhere(v) {
		return normalize(args[1].OpenWith([]*Term{v}), e, fuel)
	}
	k, err := normalize(args[1], e, fuel)
	if err != nil {
		return nil, err
	}
	// AND AFTER THE BODY'S NORMAL FORM: the uses counted above were the body
	// as written, and normalizing it can remove every one (a pair's component
	// read under the selector its consumer applies). A pure value nothing reads
	// is then dropped, β's rule once more (book finding 12: `snd(pair(x(),
	// y()))` left `{ a = x(); y() }`).
	if b := k.Closed(); !PlantKeepDeadLet && !IsRequire(v) && !IsRequireWhere(v) &&
		e.pureTerm(v, map[string]bool{}) && boundOccurrences(b, 0, 0) == 0 {
		return k.OpenWith([]*Term{v}), nil
	}
	// η FOR PRODUCTS, AT A RESIDUAL LET AS AT β, and where nothing substitutes the
	// value. One whose every tail is an n-tuple is held by no variable. Under a
	// mark, the mark is moved out, (let x = (#reqw c v) in b) = (#reqw c (let x = v
	// in b)). Read once in the body's normal form it is substituted, β's recount,
	// so a conditional there is the reader's own; otherwise, where an eliminator is
	// stuck on it, it is taken apart where it is bound. A let whose value stood under a claimed call's mark was left a
	// tuple in a variable: a cell `fn p(e) { q(e) }` did not lower where `p = q`
	// did (sumbind-2026-11-29).
	if n, ok := e.tupleTails(v, false); ok && n != 1 && (eliminated(k.Closed(), 0) || handedOn(k.Closed(), 0) && !PlantLetTupleKept) && !PlantLetTupleWhole {
		if IsRequireWhere(v) {
			in, ms := peelWheres(v)
			inner, err := normalize(App(op, in, k), e, fuel)
			if err != nil {
				return nil, err
			}
			return wrapWheres(inner, ms), nil
		}
		if !IsRequire(v) && e.pureTerm(v, map[string]bool{}) && e.workOccurrences(k.Closed(), 0, 0, []bool{false}) <= 1 {
			return normalize(k.OpenWith([]*Term{v}), e, fuel)
		}
		if eliminated(k.Closed(), 0) || inPhi(k.Closed(), 0) {
			return normalize(e.tupleApart(v, n, k), e, fuel)
		}
		return normalize(e.tupleJoin(v, n, k), e, fuel)
	}
	// THE RIGHT UNIT LAW, m >>= return = m: `(let v (fn (x) x))` is v,
	// whatever v's effects, since they run once, in place, either way.
	if b := k.Closed(); b.Kind == KBound && b.Depth == 0 && b.Index == 0 {
		return v, nil
	}
	out := []*Term{op, v, k}
	if ab, ok := e.absorb(out); ok {
		return ab, nil
	}
	return &Term{Kind: KApp, Kids: out}, nil
}

// isMultiApp recognises a host call with several results applied to its
// continuation: ((p a…) (fn (x̄) M)) with p a primitive — the n-ary let.
func isMultiApp(t *Term, e *Env) bool {
	return t.Kind == KApp && len(t.Kids) == 2 && t.Kids[1].Kind == KFn &&
		t.Kids[0].Kind == KApp && len(t.Kids[0].Kids) >= 1 &&
		t.Kids[0].Kids[0].Kind == KName && (e.Prim[t.Kids[0].Kids[0].Name] || e.Kept[t.Kids[0].Kids[0].Name] || isPhi(t.Kids[0]))
}

// isLetApp reports whether t is a residual `let` — a binding β introduced
// because its value was shared and not duplicable.
func isLetApp(t *Term, e *Env) bool {
	return t.Kind == KApp && len(t.Kids) == 3 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == "let" && e.Prim["let"] &&
		t.Kids[2].Kind == KFn && len(t.Kids[2].Params) == 1
}

// allPure reports whether every term is safe to DUPLICATE. Case-of-case copies
// its arguments into both branches, and ADR 0010 denies contraction for an
// impure term, so an impure argument leaves the redex stuck rather than running
// an effect twice.
func allPure(ts []*Term, e *Env) bool {
	for _, t := range ts {
		if !e.pureTerm(t, map[string]bool{}) {
			return false
		}
	}
	return true
}

// THE CRASH ABSORBS ITS CONTEXT (spec/errors.md §8).
//
//	(f a₁ … aₖ₋₁ (abandon w) …)  ⟶  (let aᵢ (fn (_) … (abandon w)))   for each impure aᵢ, i < k
//
// `abandon` is crash : E → 0, and 0 is the initial object: there is exactly one
// arrow 0 → Y, so k ∘ abandon = abandon for every continuation k. It is the
// commuting conversion at arity 0: 0 is the empty coproduct, its eliminator the
// empty copairing, and K ∘ [g₁…gₙ] = [K∘g₁…K∘gₙ] at n = 0 is K ∘ [] = []. An application
// of a primitive evaluates its arguments in order, each one not a λ, and an
// `if` only its condition; so a crash in such a position is the whole
// application's value, after the effects evaluated before it, which stay, in
// order (ADR 0010). A pure one before it is dropped: it has no effect, and an
// unused pure term is weakened as β weakens it. `let` is a primitive whose
// value is its strict argument, so `(let (abandon w) k)` ⟶ `(abandon w)`, which
// is also `seq`'s case. A λ argument is a value and is never run here, so a
// crash inside one, and in an `if`'s branch, stays where it is.
//
// Without the rule the crash's "value", argument 0 by the statement rule, reached
// what followed it: a string flowed into the integer a driver printed (W5), and
// javac refused the statement after the throw as unreachable.
// differenceCompared is (R x y) for (R (- x y) 0), and (R y x) for
// (R 0 (- x y)), R a comparison and − the language's pure one; false otherwise.
func (e *Env) differenceCompared(op string, a, b *Term) (*Term, bool) {
	if PlantDifferenceKept {
		return nil, false
	}
	switch op {
	case "<", "<=", ">", ">=", "=":
	default:
		return nil, false
	}
	isZero := func(t *Term) bool { return t.Kind == KInt && t.Int == 0 }
	diff := func(t *Term) (*Term, *Term, bool) {
		if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "-" &&
			e.Prim["-"] && e.Pure["-"] {
			return t.Kids[1], t.Kids[2], true
		}
		return nil, nil, false
	}
	switch {
	case isZero(b):
		if x, y, ok := diff(a); ok {
			return App(Name(op), x, y), true
		}
	case isZero(a):
		if x, y, ok := diff(b); ok {
			return App(Name(op), y, x), true
		}
	}
	return nil, false
}

// PlantDifferenceKept leaves x − y R 0 as it is: a comparator's difference past
// the word is a BigInt again on JavaScript (TestADifferenceComparedIsItsTerms).
var PlantDifferenceKept bool

func (e *Env) absorb(kids []*Term) (*Term, bool) {
	if len(kids) < 2 || kids[0].Kind != KName || !e.Prim[kids[0].Name] {
		return nil, false
	}
	strict := kids[1:]
	if kids[0].Name == "if" {
		strict = strict[:1]
	}
	for i, a := range strict {
		if !isAbandon(a, e) {
			continue
		}
		out := a
		for j := i - 1; j >= 0; j-- {
			b := strict[j]
			if b.Kind == KFn || e.pureTerm(b, map[string]bool{}) {
				continue
			}
			out = App(Name("let"), b, Fn(e.freshNames(1, out, b), out))
		}
		return out, true
	}
	return nil, false
}

// tupleTails reports n when every tail of t is an n-tuple, `(fn (#k) (#k c₁ … cₙ))`:
// the value of a product, and of a sum, whose constructor is the tuple (tag,
// payload) (ADR 0041). It is what η for products needs: r = (π₁ r, …, πₙ r) for
// any r of a product type, so a binding of such a value may be taken apart,
// `(let V (fn (r) B))` ⟶ `(V (fn (c̄) B[r := (tuple c̄)]))`, which is ADR 0031's
// tuple pattern (a join point over a scope or a loop), and each `(r k)` in B is
// then a β-redex. Without it an eliminator applied to the variable was stuck:
// a sum read twice, and a variant out of a scope (sumloop-2026-10-06).
//
// The tails are walked through the forms a value's tails can sit under: `if`,
// a residual `let`, a host call's continuation, a `build` or `build-map` scope,
// a where-mark, and a `loop`'s exits, where an `again` is no tail. Any other
// shape answers no, so a form this walk does not know leaves the binding as it
// was: imprecise, never unsound. inLoop is set while walking a loop body, where
// `again` is a back edge.
func (e *Env) tupleTails(t *Term, inLoop bool) (int, bool) {
	const none = -1 // a subterm with no tail: an `again`
	join := func(a, b int, oka, okb bool) (int, bool) {
		switch {
		case !oka || !okb:
			return 0, false
		case a == none:
			return b, true
		case b == none || a == b:
			return a, true
		}
		return 0, false
	}
	if t.Kind == KFn && len(t.Params) == 1 && IsTupleBinder(t.Params[0]) {
		// n = 0 is the unit, `(fn (#k) (#k))`; n = 1 does not exist,
		// (tuple T) ≅ T (data.md §3.6).
		b := t.Closed()
		if b.Kind == KApp && len(b.Kids) != 2 && b.Kids[0].Kind == KBound &&
			b.Kids[0].Depth == 0 && b.Kids[0].Index == 0 {
			return len(b.Kids) - 1, true
		}
		return 0, false
	}
	if t.Kind != KApp || len(t.Kids) == 0 {
		return 0, false
	}
	// A host call's continuation: ((p a…) (fn (x̄) M)), which runs once, now.
	if op := t.Kids[0]; op.Kind == KApp && len(op.Kids) > 0 && op.Kids[0].Kind == KName &&
		(e.Prim[op.Kids[0].Name] || e.Kept[op.Kids[0].Name] || isPhi(op)) && len(t.Kids) == 2 && t.Kids[1].Kind == KFn {
		return e.tupleTails(t.Kids[1].Closed(), inLoop)
	}
	op := t.Kids[0]
	if op.Kind != KName {
		return 0, false
	}
	switch {
	case op.Name == "again" && inLoop:
		return none, true
	case op.Name == RequireWhereName && len(t.Kids) == 4:
		return e.tupleTails(t.Kids[3], inLoop)
	case !e.Prim[op.Name]:
		return 0, false
	case op.Name == "if" && len(t.Kids) == 4:
		a, oka := e.tupleTails(t.Kids[2], inLoop)
		b, okb := e.tupleTails(t.Kids[3], inLoop)
		return join(a, b, oka, okb)
	case op.Name == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == KFn:
		// A MAP READ is an option, (tag, payload): the name a map buffer's
		// value is bound to, applied to one key (maps.md §5)
		if b := t.Kids[2].Closed(); len(t.Kids[2].Params) == 1 && b.Kind == KApp && len(b.Kids) == 2 &&
			b.Kids[0].Kind == KBound && b.Kids[0].Depth == 0 && b.Kids[0].Index == 0 && isMapBuild(t.Kids[1]) && !PlantMapReadOpaque {
			return 2, true
		}
		return e.tupleTails(t.Kids[2].Closed(), inLoop)
	case (op.Name == "build" || op.Name == "build-map") && len(t.Kids) == 3 && t.Kids[2].Kind == KFn:
		return e.tupleTails(t.Kids[2].Closed(), inLoop)
	case op.Name == "loop" && len(t.Kids) >= 2 && t.Kids[1].Kind == KFn:
		n, ok := e.tupleTails(t.Kids[1].Closed(), true)
		if !ok || n == none {
			return 0, false // a loop with no exit has no value to take apart
		}
		return n, true
	}
	return 0, false
}

// eqDiagonal is (= a b) where the terms show its sort, or nil.
//
// EQUALITY ON A PRODUCT IS ITS COMPONENTS' (ADR 0186): Δ_{A×B} is Δ_A × Δ_B up
// to the swap, so (= a b) at an n-tuple is a(λx̄. b(λȳ. ⋀ᵢ xᵢ = yᵢ)), each
// component's equality its own sort's, decided again. A record is its tuple, a
// sum the tuple (tag, slots) of its constructor, whose unselected slots hold the
// zero (data.md §5.5.5), so its representation is the injective section s and
// Δ_S = s*Δ of the tuple. The unit's empty conjunction is true. A rule's is
// pointwise (ruleDiagonal).
//
// REFLEXIVITY: (x, x) ∈ Δ for every x, so one pure term on both sides is true.
//
// AN UNSELECTED SLOT IS NO PART OF THE VALUE: `#any` is written only where a
// constructor's tag selects no payload, and its equality arises only in a sum's
// diagonal, after the tags' (productDiagonal's order). There the tags differ,
// and the conjunction is false whatever the slot says, or they are equal, and
// the slot is unselected on both sides. Either way the conjunct is true, and no
// junk is compared.
//
// It is a function of its own, never inlined: normalizeStep's frame is within
// bytes of Ω's stack at MaxDepth, and this one's locals put Ω past it.
//
//go:noinline
func (e *Env) eqDiagonal(a, b *Term, fuel *int) (*Term, error) {
	if PlantProductEqualityUnexpanded {
		return nil, nil
	}
	if out, ok := e.productDiagonal(a, b); ok {
		return normalize(out, e, fuel)
	}
	if out, ok := e.ruleDiagonal(a, b); ok {
		return normalize(out, e, fuel)
	}
	if a.Equal(b) && e.pureTerm(a, map[string]bool{}) {
		return Bool(true), nil
	}
	if (isAny(a) || isAny(b)) && e.pureTerm(a, map[string]bool{}) && e.pureTerm(b, map[string]bool{}) && !PlantSlotJunkCompared {
		return Bool(true), nil
	}
	return nil, nil
}

// productDiagonal is (= a b) at a product, by its eliminator: n read off
// whichever side's tails show a tuple, the other taken apart by the same
// eliminator, as η does for a binding (a host call's product is its
// continuation form). Two arities that differ are no one sort's, left for the
// checker to refuse.
func (e *Env) productDiagonal(a, b *Term) (*Term, bool) {
	n, ok := e.tupleTails(a, false)
	if m, okb := e.tupleTails(b, false); okb {
		if ok && m != n {
			return nil, false
		}
		n, ok = m, true
	}
	if !ok || n == 1 {
		return nil, false
	}
	// a scalar literal is no product: two sorts, the checker's to refuse
	for _, x := range []*Term{a, b} {
		switch x.Kind {
		case KInt, KStr, KBool, KDec:
			return nil, false
		}
	}
	if n == 0 {
		// 1 has one element: equal, once each side has run
		if e.pureTerm(a, map[string]bool{}) && e.pureTerm(b, map[string]bool{}) {
			return Bool(true), true
		}
		return nil, false
	}
	names := e.freshNames(2*n, a, b)
	xs, ys := names[:n], names[n:]
	conj := Bool(true)
	for i := n - 1; i >= 0; i-- {
		eq := App(Name("="), Name(xs[i]), Name(ys[i]))
		if i == n-1 {
			conj = eq
		} else {
			conj = App(Name("if"), eq, conj, Bool(false))
		}
	}
	return App(a, Fn(xs, App(b, Fn(ys, conj)))), true
}

func isAny(t *Term) bool { return t.Kind == KName && t.Name == AnyName }

// isMapBuild reports a map buffer's value, `(build-map c (fn (m) …))`.
func isMapBuild(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "build-map"
}

// PlantMapReadOpaque leaves a map read's arity unread, so two reads compared
// are no product the reducer takes apart (TestEqualityIsTheDiagonal).
var PlantMapReadOpaque bool

// PlantSlotJunkCompared compares an unselected slot's zero with the other
// side's slot, as the componentwise reading would.
var PlantSlotJunkCompared bool

// ruleDiagonal is (= a b) where a side is a table's rule, (table n f): the
// sort is the table's, and a rule is a function f : [0, n) → V, so
// Δ(f, b) = (n = len b) ∧ ∀ i < n : f(i) = b(i), evaluated pointwise, the rule
// fused and no table stored to be compared (ADR 0186). b is bound once.
func (e *Env) ruleDiagonal(a, b *Term) (*Term, bool) {
	if !ruleTail(a) {
		a, b = b, a
	}
	// A RULE UNDER A `let` (the table it reads, bound): `=` commutes with
	// the binding, (= (let V λx.B) b) = (let V λx.(= B b)), b shifted under
	// the binder, and the rule meets `=` inside
	if ruleTail(a) && isLet(a) && !PlantRuleDiagonalUnfused {
		f := a.Kids[2]
		return App(Name("let"), a.Kids[1], FnClosed(f.Params, App(Name("="), f.Closed(), shift(b, 0, 1)))), true
	}
	if !isRule(a) || PlantRuleDiagonalUnfused {
		return nil, false
	}
	n, f := a.Kids[1], a.Kids[2]
	names := e.freshNames(3, a, b)
	y, i, m := names[0], names[1], names[2]
	step := App(Name("if"), App(Name("="), App(f, Name(i)), App(Name(y), Name(i))),
		App(Name("again"), App(Name("+"), Name(i), Int(1))), Bool(false))
	body := App(Name("if"), App(Name(">="), Name(i), Name(m)), Bool(true), step)
	loop := App(Name("loop"), Fn([]string{i}, body), Int(0))
	test := App(Name("if"), App(Name("="), Name(m), App(Name("len"), Name(y))), loop, Bool(false))
	return App(Name("let"), n, Fn([]string{m}, App(Name("let"), b, Fn([]string{y}, test)))), true
}

// isRule reports a table's rule, `(table n f)`: f a function on [0, n), a λ
// or, η-reduced, a table itself.
func isRule(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "table"
}

// ruleTail reports a rule, or a rule under single-binder `let`s.
func ruleTail(t *Term) bool {
	for isLet(t) {
		t = t.Kids[2].Closed()
	}
	return isRule(t)
}

func isLet(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "let" &&
		t.Kids[2].Kind == KFn && len(t.Kids[2].Params) == 1
}

// PlantRuleDiagonalUnfused leaves `=` on a rule for the IR, which has no table
// to compare: lowering refuses a rule never allocated.
var PlantRuleDiagonalUnfused bool

// PlantProductEqualityUnexpanded leaves `=` on a product to the checker, which
// refuses it as before (TestEqualityIsTheDiagonal).
var PlantProductEqualityUnexpanded bool

// projection reports πⱼ of an n-tuple, (fn (x₁ … xₙ) xⱼ), with n ≥ 2.
func projection(f *Term) (j, n int, ok bool) {
	if f.Kind != KFn || len(f.Params) < 2 {
		return 0, 0, false
	}
	if b := f.Closed(); b.Kind == KBound && b.Depth == 0 {
		return b.Index, len(f.Params), true
	}
	return 0, 0, false
}

// selection reports a λ over an n-tuple whose body selects components: one
// variable, πⱼ, or a tuple of its own variables, (fn (#k) (#k xᵢ …)). It returns
// the components' indices in order, a projection's alone.
func selection(f *Term) (sel []int, n int, ok bool) {
	if j, n, ok := projection(f); ok {
		return []int{j}, n, true
	}
	if f.Kind != KFn || len(f.Params) < 2 {
		return nil, 0, false
	}
	b := f.Closed()
	if b.Kind != KFn || len(b.Params) != 1 || !IsTupleBinder(b.Params[0]) {
		return nil, 0, false
	}
	t := b.Closed()
	if t.Kind != KApp || len(t.Kids) < 3 || t.Kids[0].Kind != KBound || t.Kids[0].Depth != 0 || t.Kids[0].Index != 0 {
		return nil, 0, false
	}
	for _, k := range t.Kids[1:] {
		if k.Kind != KBound || k.Depth != 1 {
			return nil, 0, false
		}
		sel = append(sel, k.Index)
	}
	return sel, len(f.Params), true
}

func isLoopTerm(t *Term, e *Env) bool {
	return t.Kind == KApp && len(t.Kids) >= 2 && t.Kids[0].Kind == KName &&
		t.Kids[0].Name == "loop" && e.Prim["loop"] && t.Kids[1].Kind == KFn
}

// projectTails replaces every tail of a loop body t, each an n-tuple, by its
// j-th component; an `again` is a back edge and stays. It walks the forms
// tupleTails walks, under the binders it meets without opening them, since a
// component is a term of the tuple's own scope. Any other tail answers no, and
// the projection stays outside.
func (e *Env) projectTails(t *Term, j, n int) (*Term, bool) {
	return e.selectTails(t, []int{j}, n)
}

// selectTails is projectTails for a selection: each n-tuple tail becomes its
// selected component, or the tuple of its selected components.
func (e *Env) selectTails(t *Term, sel []int, n int) (*Term, bool) {
	pick := picked(sel)
	return e.mapTails(t, n, func(comps []*Term) *Term { return e.evaluated(comps, pick) })
}

// columnTails is t's j-th component at each tail, to be read and not to be run.
func (e *Env) columnTails(t *Term, j, n int) (*Term, bool) {
	return e.mapTails(t, n, picked([]int{j}))
}

// picked is a selection of a tuple's components.
func picked(sel []int) func([]*Term) *Term {
	return func(comps []*Term) *Term {
		if len(sel) == 1 {
			return comps[sel[0]]
		}
		picked := make([]*Term, len(sel))
		for i, j := range sel {
			picked[i] = comps[j]
		}
		return Fn([]string{"#k"}, App(Name("#k"), picked...))
	}
}

// evaluated is f of a tuple's components, each with an effect evaluated once, in order, whatever f takes of them (the book's finding
// 227): a scalar is bound by β, a product and a record taken apart and given f again as what its parts made it. A tuple is a λ, and
// a λ is a value, so what one of its components does is asked of it here.
func (e *Env) evaluated(comps []*Term, f func([]*Term) *Term) *Term {
	if PlantSelectedEffectDropped {
		return f(comps)
	}
	var next func(j int, vals []*Term) *Term
	next = func(j int, vals []*Term) *Term {
		if j == len(comps) {
			return f(vals)
		}
		c := comps[j]
		vals = vals[:len(vals):len(vals)]
		if e.settled(c) {
			return next(j+1, append(vals, c))
		}
		if n, ok := e.tupleTails(c, false); ok && n > 0 {
			xs := e.freshNames(n, comps...)
			return App(c, Fn(xs, next(j+1, append(vals, tupleTerm(namesTerms(xs))))))
		}
		x := e.freshNames(1, comps...)[0]
		k := Fn([]string{x}, next(j+1, append(vals, Name(x))))
		if ls, ok := e.recordTails(c, false); ok && len(strings.Fields(ls)) > 0 {
			return e.takeApart(c, ls, k)
		}
		return App(k, c)
	}
	return next(0, nil)
}

// settled is whether a value does nothing, its components as it.
func (e *Env) settled(t *Term) bool {
	if t.Kind == KFn {
		return len(t.Params) != 1 || !IsTupleBinder(t.Params[0]) || e.settled(t.Closed())
	}
	if !e.pureTerm(t, map[string]bool{}) {
		return false
	}
	for i, k := range t.Kids {
		if i == 0 && t.Kind == KApp && k.Kind != KFn {
			continue
		}
		if k.Kind == KFn && !IsTupleBinder(k.Params[0]) {
			if !e.settled(k.Closed()) && isLet(t) {
				return false
			}
			continue
		}
		if !e.settled(k) {
			return false
		}
	}
	return true
}

// PlantSelectedEffectDropped takes a loop's exit for the component that is read, as before: `(fmt.Println("x"), 2)` at an exit prints nothing
// where the loop's second component alone is read (TestAnExitsComponentIsEvaluated).
var PlantSelectedEffectDropped bool

// mapTails is t with each tail, an n-tuple, made what f gives of its components.
func (e *Env) mapTails(t *Term, n int, f func(comps []*Term) *Term) (*Term, bool) {
	with := func(i int, k *Term) *Term {
		kids := append([]*Term(nil), t.Kids...)
		kids[i] = k
		return &Term{Kind: KApp, Kids: kids}
	}
	under := func(i int) (*Term, bool) { // t.Kids[i] is a λ whose body holds tails
		lam := t.Kids[i]
		e.tailDepth++
		b, ok := e.mapTails(lam.Closed(), n, f)
		e.tailDepth--
		if !ok {
			return nil, false
		}
		return with(i, &Term{Kind: KFn, Params: lam.Params, Kids: []*Term{b}}), true
	}
	if t.Kind == KFn && len(t.Params) == 1 && IsTupleBinder(t.Params[0]) {
		b := t.Closed()
		if b.Kind == KApp && len(b.Kids) == n+1 && b.Kids[0].Kind == KBound &&
			b.Kids[0].Depth == 0 && b.Kids[0].Index == 0 {
			// the component lives under the tuple's binder #k, which it does
			// not mention: opening drops that binder
			return f(t.OpenWith([]*Term{Name("#k")}).Kids[1:]), true
		}
		return nil, false
	}
	if t.Kind != KApp || len(t.Kids) == 0 {
		return nil, false
	}
	op := t.Kids[0]
	if op.Kind == KApp && len(op.Kids) > 0 && op.Kids[0].Kind == KName &&
		(e.Prim[op.Kids[0].Name] || e.Kept[op.Kids[0].Name] || isPhi(op)) && len(t.Kids) == 2 && t.Kids[1].Kind == KFn {
		return under(1) // a host call's continuation
	}
	if op.Kind != KName {
		return nil, false
	}
	switch {
	case op.Name == "again":
		return t, true
	case op.Name == "abandon" && e.Prim["abandon"] || e.Bottom[op.Name]:
		return t, true // π(h w) = h w for h into ∅: a crash absorbs a strict context
	case op.Name == RequireWhereName && len(t.Kids) == 4:
		k, ok := e.mapTails(t.Kids[3], n, f)
		if !ok {
			return nil, false
		}
		return with(3, k), true
	case !e.Prim[op.Name]:
		return nil, false
	case op.Name == "if" && len(t.Kids) == 4:
		a, oka := e.mapTails(t.Kids[2], n, f)
		b, okb := e.mapTails(t.Kids[3], n, f)
		if !oka || !okb {
			return nil, false
		}
		return with(3, b).withKid(2, a), true
	case op.Name == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == KFn:
		return under(2)
	case (op.Name == "build" || op.Name == "build-map") && len(t.Kids) == 3 && t.Kids[2].Kind == KFn:
		return under(2)
	case op.Name == "loop" && len(t.Kids) >= 2 && t.Kids[1].Kind == KFn:
		return under(1) // an inner loop's exits are this loop's; its agains are its own
	}
	return nil, false
}

// withKid returns a copy of the application t with kid i replaced.
func (t *Term) withKid(i int, k *Term) *Term {
	kids := append([]*Term(nil), t.Kids...)
	kids[i] = k
	return &Term{Kind: KApp, Kids: kids}
}

// crashAtHead is the head rule's premise: op an application into ∅, every
// argument pure. Out of normalizeStep, so its frame stays small: Ω's reduction
// recurses through that frame until the step limit, and the frame is within a
// few bytes of the stack at MaxDepth (recordClaim's reason).
//
//go:noinline
func (e *Env) crashAtHead(op *Term, args []*Term) bool {
	return isAbandon(op, e) && allPure(args, e) && !PlantCrashAtHeadStuck
}

// PlantCrashAtHeadStuck leaves a crash applied to a continuation, as before:
// `put` with an `abandon` arm beside its store is refused again
// (TestACrashBesideAStoreLeavesTheBufferAsItIs).
var PlantCrashAtHeadStuck bool

// isAbandon reports whether t is an application of an operation into ∅: the
// language's crash, or a host operation declared never to return (ADR 0090).
func isAbandon(t *Term, e *Env) bool {
	if t.Kind != KApp || len(t.Kids) < 1 || t.Kids[0].Kind != KName {
		return false
	}
	op := t.Kids[0].Name
	return op == "abandon" && e.Prim["abandon"] || e.Bottom[op]
}

// IgnoreName is the language's discard, !_A : A → 1 (spec/errors.md §7.3).
// Like `let`, it is the language's, never reaches a target, and a target may
// not declare it.
const IgnoreName = "ignore"

// relevant reports whether a tail of t is a value of a relevant type: a tuple
// built by a relevant variant's constructor, binder `#k!`, or a tuple with
// such a component, since a product discarded discards its components
// (spec/errors.md §7.2). In a typed program every tail has the one type, so
// one tail decides. The tails are walked through the forms tupleTails walks;
// on a term as written, a constructor applied, `(result.ok 1)`, is one too.
func (e *Env) relevant(t *Term, inLoop bool) bool {
	ctor := func(d *Term, args int) bool { // a constructor's definition
		for ; args > 0 && d.Kind == KFn && len(d.Params) == 1; args-- {
			d = d.Kids[0]
		}
		return args == 0 && d.Kind == KFn && len(d.Params) == 1 && IsRelevantBinder(d.Params[0])
	}
	switch t.Kind {
	case KFn:
		if len(t.Params) != 1 || !IsTupleBinder(t.Params[0]) {
			return false
		}
		if IsRelevantBinder(t.Params[0]) {
			return true
		}
		b := t.Closed()
		if b.Kind != KApp {
			return false
		}
		for _, c := range b.Kids[1:] {
			if e.relevant(c, false) {
				return true
			}
		}
		return false
	case KName:
		return e.unfoldable(t.Name) && ctor(e.Defs[t.Name], 0)
	case KApp:
	default:
		return false
	}
	op := t.Kids[0]
	if op.Kind == KApp && len(op.Kids) > 0 && op.Kids[0].Kind == KName &&
		(e.Prim[op.Kids[0].Name] || e.Kept[op.Kids[0].Name] || isPhi(op)) && len(t.Kids) == 2 && t.Kids[1].Kind == KFn {
		return e.relevant(t.Kids[1].Closed(), inLoop) // a host call's continuation
	}
	if op.Kind != KName {
		return false
	}
	switch {
	case !e.Prim[op.Name]:
		d, def := e.Defs[op.Name]
		if !def || !(e.unfoldable(op.Name) || e.Kept[op.Name]) {
			return false
		}
		if ctor(d, len(t.Kids)-1) {
			return true
		}
		// A CALL OF A DEFINITION HAS ITS BODY'S TYPE, so it is relevant when a
		// tail of the body is (book finding 2: `half(n); 0` dropped the Result
		// a definition of the program made, where a host's was refused). The
		// walk ends: no definition recurs (ADR 0014).
		if !PlantRelevanceShallow && d.Kind == KFn && len(d.Params) == len(t.Kids)-1 {
			return e.relevant(d.Closed(), inLoop)
		}
		return false
	case op.Name == RequireWhereName && len(t.Kids) == 4:
		return e.relevant(t.Kids[3], inLoop)
	case op.Name == "if" && len(t.Kids) == 4:
		return e.relevant(t.Kids[2], inLoop) || e.relevant(t.Kids[3], inLoop)
	case (op.Name == "let" || op.Name == "build" || op.Name == "build-map") &&
		len(t.Kids) == 3 && t.Kids[2].Kind == KFn:
		return e.relevant(t.Kids[2].Closed(), inLoop)
	case op.Name == "loop" && len(t.Kids) >= 2 && t.Kids[1].Kind == KFn:
		return e.relevant(t.Kids[1].Closed(), true)
	}
	return false
}

// usedOnEveryPath reports whether the variable bound at (depth, index) is used
// on every path of t (spec/errors.md §7.1). The eliminators are additive: [f, g]
// takes f and g in one context, so `(if c a b)` uses it when c does or both a
// and b do. `(abandon w)` uses it vacuously: 0 is initial, and a crash absorbs
// its context (§8). Everything else is strict in all it contains, a λ's body
// included: an eliminator runs its λ once, and a λ never applied is not checked
// (§7.4).
//
// `(again …)` USES A VARIABLE VACUOUSLY ONLY IF THE VARIABLE OUTLIVES THE JUMP:
// bound outside the loop the jump goes round, its path continues into the next
// iteration, and the loop uses it when each of its exits does. A variable bound
// INSIDE the iteration ends at the jump, so there `again` is an ordinary term,
// strict in its arguments (abstract.md §8.1). Until abstract2-2026-10-11 every
// `again` was vacuous, and `(loop … else (seq (write i) (again …)))` dropped a
// relevant value in silence that `(seq (write n) 1)` would have been refused for.
//
// HANDING IT ON is a use exactly when the receiver uses it: the variable passed
// bare to a λ, or to a definition, is used when that parameter is used on every
// path of the receiver's body as written (consumes). That is usage inference,
// a definition's parameter read off its body, and it terminates because no
// definition reaches itself (ADR 0014). It is needed because reduction under a
// λ runs a definition's β before the λ meets its argument, with the variable
// still abstract, so `(drop r)` has already become 0 when r is bound.
func (e *Env) usedOnEveryPath(t *Term, depth, index int) bool {
	return e.usedOn(t, depth, index, false)
}

// usedOn is usedOnEveryPath with outer set once the walk has entered a loop's
// body: the variable is then bound outside the loop its `again`s go round.
func (e *Env) usedOn(t *Term, depth, index int, outer bool) bool {
	switch t.Kind {
	case KBound:
		return t.Depth == depth && t.Index == index
	case KFn:
		return e.usedOn(t.Kids[0], depth+1, index, outer)
	case KApp:
	default:
		return false
	}
	if isIfApp(t, e) {
		return e.usedOn(t.Kids[1], depth, index, outer) ||
			e.usedOn(t.Kids[2], depth, index, outer) && e.usedOn(t.Kids[3], depth, index, outer)
	}
	if isAbandon(t, e) || outer && t.Kids[0].Kind == KName && t.Kids[0].Name == "again" {
		return true
	}
	op, args := t.Kids[0], t.Kids[1:]
	if op.Kind == KName && op.Name == "loop" && len(args) >= 1 && args[0].Kind == KFn {
		// A loop's initial values are evaluated here; its body is the loop's,
		// where the variable is bound outside the loop.
		for _, z := range args[1:] {
			if e.usedOn(z, depth, index, outer) {
				return true
			}
		}
		return e.usedOn(args[0], depth, index, true)
	}
	// A λ THE HOST MAY NEVER APPLY USES NOTHING (ADR 0143, 𝒰's clause): the
	// name's usage in h(ā, λȳ.e) is Σᵢ 𝒰(aᵢ) + k · 𝒰(e), so a use inside the
	// λ counts only where the host's count k is at least 1. A host under the
	// default count, 0.., may call it never.
	if qs, ok := e.CallbackArgs[op.Name]; ok && op.Kind == KName && !PlantCallbackUseCounted {
		for i, a := range args {
			if i < len(qs) && qs[i] != "" && a.Kind == KFn {
				if e.Callbacks[qs[i]].AtLeastOnce && e.usedOn(a, depth, index, outer) {
					return true
				}
				continue
			}
			if e.usedOn(a, depth, index, outer) {
				return true
			}
		}
		return false
	}
	var fn *Term // the receiver, when its parameters are known
	switch {
	case op.Kind == KFn:
		fn = op
	case op.Kind == KName && e.unfoldable(op.Name) && e.Defs[op.Name].Kind == KFn:
		fn = e.Defs[op.Name]
	}
	if fn == nil || len(fn.Params) != len(args) {
		for _, k := range t.Kids {
			if e.usedOn(k, depth, index, outer) {
				return true
			}
		}
		return false
	}
	for j, a := range args {
		if a.Kind == KBound && a.Depth == depth && a.Index == index {
			if e.consumes(op, fn, j) {
				return true
			}
			continue
		}
		if e.usedOn(a, depth, index, outer) {
			return true
		}
	}
	// a λ written in place sees the variable itself; a definition is closed
	return op.Kind == KFn && e.usedOn(op, depth, index, outer)
}

// PlantCallbackUseCounted counts a use inside a λ at a callback parameter as a
// use on every path, as before ADR 0143: a relevant value the host may never
// see is then accepted (TestACallbackDuringACallIsDecidedUnderItsClaim).
var PlantCallbackUseCounted bool

// consumes reports whether fn uses its parameter j on every path of its body
// as written: whether handing it a relevant value uses the value. A
// definition's answer is kept, per Env, since it is read at every call.
func (e *Env) consumes(op, fn *Term, j int) bool {
	if op.Kind != KName {
		return e.usedOnEveryPath(fn.Closed(), 0, j)
	}
	key := fmt.Sprintf("%s/%d", op.Name, j)
	if v, ok := e.consumed[key]; ok {
		return v
	}
	if e.consumed == nil {
		e.consumed = map[string]bool{}
	}
	v := e.usedOnEveryPath(fn.Closed(), 0, j)
	e.consumed[key] = v
	return v
}

// programBinder reports whether the program wrote p: a name, or `seq`'s and a
// pattern's `_` (binding.md). The binders the compiler makes, `case`'s slots,
// η's components and a conversion's continuation, bind values whose use the
// program already wrote.
func programBinder(p string) bool {
	return !strings.HasPrefix(p, "#") || strings.HasPrefix(p, "#_")
}

// relevanceError names what was discarded and how.
func relevanceError(p string, arg *Term) error {
	// A call is named by what the program called; a value that reached the
	// binder already reduced (a conversion's `if`, a tuple's component) by
	// the binder it reached.
	what := "the value bound to " + ShowName(p)
	if strings.HasPrefix(p, "#_") {
		what = "a value"
	}
	if h := head(arg); arg.Kind == KApp && arg.Op().Kind == KName && !strings.HasPrefix(h, "#") &&
		h != "if" && h != "let" && h != "loop" && h != "build" && h != "build-map" {
		what = "the result of " + ShowName(h)
	}
	how := "the binder " + ShowName(p) + " is not used on every path"
	if strings.HasPrefix(p, "#_") {
		how = "it is discarded"
	}
	return fmt.Errorf("%s is a value of a relevant type (spec/errors.md §7), and %s: use it, or "+
		"discard it with ignore(…)", what, how)
}

// normalizeLater builds the application case-of-case pushes into one branch.
func normalizeLater(kids []*Term) *Term { return &Term{Kind: KApp, Kids: kids} }

// isTableForm reports whether t is `(array e…)` or `(table n f)` — the two ways
// a table is written down.
func isForm(t *Term, e *Env, name string) bool {
	return t != nil && t.Kind == KApp && len(t.Kids) > 0 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == name && e.Prim[name]
}

// betaTab is β's second clause: application of a table to an index.
//
// The graph form needs the index to be a LITERAL, because looking up element k
// of `(array a b c)` is only possible when k is known. A dynamic index leaves
// the application alone and the backend emits the host's own indexing — which
// is the whole point of indexing being application: `(a i)` is the same text
// whether it reduces here or is emitted (tables.md §3.1).
//
// The rule form needs no literal: `((table n f) i)` is `(f i)`, which is what
// makes a table-of-a-rule FUSE, the mechanism `dot` runs on. But a table is a
// function on [0, n) (tables.md §1), and f may be defined beyond it: a segment
// `b[lo:hi]` is the rule k ↦ b[lo + k], defined wherever b is. So the
// application keeps its domain as an obligation, 0 ≤ i < n, a where-mark on
// (f i) decided like every other (DischargeRequires) and erased after. Without
// it an index past a rule's end read the function outside the table, a value
// the program never described (ADR 0084's build: examples/pe).
func (e *Env) betaTab(op *Term, args []*Term, fuel *int) (*Term, bool) {
	if len(args) != 1 {
		return nil, false
	}
	if isForm(op, e, "table") && len(op.Kids) == 3 {
		// A FILL IS THE CONSTANT RULE: (table n c), c a literal, is the table
		// k ↦ c (the reader's `array { c : _ ∈ 0..n-1 }`), so it is applied as
		// (fn (_) c). Read as a rule itself it was (c i), an application of 0
		// the lowering refused, on every target.
		if f := op.Kids[2]; !PlantFillApplied && (f.Kind == KInt || f.Kind == KDec || f.Kind == KStr || f.Kind == KBool) {
			op = &Term{Kind: KApp, Kids: []*Term{op.Kids[0], op.Kids[1], Fn([]string{"#fill"}, f)}}
		}
		body := &Term{Kind: KApp, Kids: []*Term{op.Kids[2], args[0]}}
		i := StripRequires(args[0])
		cond := App(Name("if"), App(Name("<="), Int(0), i), App(Name("<"), i, op.Kids[1]), Bool(false))
		if i.Kind == KInt && op.Kids[1].Kind == KInt {
			if i.Int >= 0 && i.Int < op.Kids[1].Int {
				return body, true
			}
			return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(RuleIndexDef),
				App(Name(RequireFalseName), cond), body}}, true
		}
		// TWO OBLIGATIONS OF TWO KINDS (ADR 0075's split): 0 ≤ i, a constant
		// bound, is a range on the index, decided by a literal, the IR's
		// intervals, then the refinement layer; i < n, a relation, is the
		// where-mark the refinement layer decides from the guards. Neither is
		// normalized here: the index is reduced where the body is, and reducing
		// it again for the condition doubled the work of every nested rule
		// (examples/os/wc.oro compiled 1.85× slower).
		if e.Word != (Word{}) {
			// A LITERAL LENGTH MAKES THE WHOLE DOMAIN A RANGE, i ∈ [0, n − 1],
			// with no relation left for the refinement layer, whose walk a
			// single where-mark runs over the whole program.
			if op.Kids[1].Kind == KInt && op.Kids[1].Int >= 1 {
				ty := fmt.Sprintf("int 0 %d", op.Kids[1].Int-1)
				idx := &Term{Kind: KApp, Kids: []*Term{Name(RequireName), Str(RuleIndexDef), Str("index"), Str(ty), args[0]}}
				return &Term{Kind: KApp, Kids: []*Term{op.Kids[2], idx}}, true
			}
			idx := e.nonnegative(RuleIndexDef, "index", args[0])
			body = &Term{Kind: KApp, Kids: []*Term{op.Kids[2], idx}}
			return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(RuleIndexDef),
				App(Name("<"), i, op.Kids[1]), body}}, true
		}
		return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(RuleIndexDef), cond, body}}, true
	}
	// A MAP LITERAL, which is β-tab with a SUM in the result position.
	//
	// `((map (1 10) (2 20)) 1)` is `(some 10)` and `((map (1 10)) 5)` is
	// `(none)`. Both need the index AND every literal key to be integer
	// literals, because the domain condition `k ∈ dom m` is decided by equality
	// and this is the only place equality can be decided by inspection.
	//
	// Absence is a RESULT here, not a stuck term — unlike an array, where an
	// out-of-range index is left alone for the refinement layer to report with
	// the bound and the call site. That difference IS the difference between
	// the two constructs: an array's domain condition is discharged statically
	// and a map's is discharged by the program (maps.md §1.1), so `none` is the
	// answer rather than an error.
	if isForm(op, e, "map") {
		k, err := normalize(args[0], e, fuel)
		if err != nil || k == nil || k.Kind != KInt {
			return nil, false
		}
		for _, row := range op.Kids[1:] {
			if row.Kind != KApp || len(row.Kids) != 2 {
				return nil, false
			}
			key, err := normalize(row.Kids[0], e, fuel)
			if err != nil || key == nil || key.Kind != KInt {
				return nil, false
			}
			if key.Int == k.Int {
				return &Term{Kind: KApp, Kids: []*Term{Name("some"), row.Kids[1]}}, true
			}
		}
		// A payload-less variant IS the constructor — its definition is the
		// encoded value, not a function — so absence is the NAME `none`, never
		// an application of it.
		return Name("none"), true
	}
	if isForm(op, e, "array") {
		i, err := normalize(args[0], e, fuel)
		if err != nil || i == nil {
			return nil, false
		}
		// A TABLE OF TABLES GIVEN BY ITS GRAPH, read at an index not known when
		// compiling (the book's finding 101). A function on [0, n) given by its
		// graph is, by extensionality, the n-way choice on its argument:
		//	((array r₀ … rₙ₋₁) i)  ⟶  let #i = i ∈ 0..n−1 in
		//	                           if #i = 0 then r₀ else … else rₙ₋₁
		// The domain 0 ≤ i < n stays an obligation, a range on the index as a
		// rule's is, so no index outside it reaches the last arm. Each arm is a
		// literal table, whose own reads are proven as any literal's: the row's
		// bound is the row's, which a flattening into one table would have to
		// carry as a fact the analysis cannot state (two reads of the offsets).
		if i.Kind != KInt && len(op.Kids) >= 2 && e.Word != (Word{}) && !PlantTableOfTablesStuck {
			rows := op.Kids[1:]
			all := true
			for _, r := range rows {
				if !isForm(r, e, "array") {
					all = false
				}
			}
			if all {
				x := e.freshNames(1, op, i)[0]
				ty := fmt.Sprintf("int 0 %d", len(rows)-1)
				idx := &Term{Kind: KApp, Kids: []*Term{Name(RequireName), Str(RuleIndexDef), Str("index"), Str(ty), i}}
				chain := rows[len(rows)-1]
				for j := len(rows) - 2; j >= 0; j-- {
					chain = App(Name("if"), App(Name("="), Name(x), Int(int64(j))), rows[j], chain)
				}
				return App(Name("let"), idx, Fn([]string{x}, chain)), true
			}
		}
		if i.Kind != KInt {
			return nil, false
		}
		elems := op.Kids[1:]
		if i.Int < 0 || i.Int >= int64(len(elems)) {
			// Out of the domain. NOT an error here — the refinement layer is
			// what reports it, with the bound and the call site. Reduction
			// leaves it alone so the diagnostic comes from the place that can
			// explain it (tables.md §6).
			return nil, false
		}
		return elems[i.Int], true
	}
	return nil, false
}

// PlantTableOfTablesStuck leaves a table of tables read at an unknown index
// stuck, as before finding 101: it reaches the lowering as an application of
// an application.
var PlantTableOfTablesStuck bool

// tableLen folds `len` when the table's length is known: `(len (array a b c))`
// is 3 and `(len (table n f))` is n.
//
// This joins `if` on a boolean literal and `=` on two integers under the same
// rule — a construct decided by a literal it can see. `if` was already exactly
// that, so this is a widening of a rule that existed rather than a new one
// (tables.md §4.2), and the granularity change is stated rather than hidden.
func (e *Env) tableLen(args []*Term) (*Term, bool) {
	if len(args) != 1 {
		return nil, false
	}
	t := args[0]
	if isForm(t, e, "array") || isForm(t, e, "map") {
		return &Term{Kind: KInt, Int: int64(len(t.Kids) - 1)}, true
	}
	if isForm(t, e, "table") && len(t.Kids) == 3 {
		return t.Kids[1], true
	}
	return nil, false
}

// duplicableTable reports whether a term is a table given by a RULE, which is
// free to copy.
//
// `(table n f)` has no runtime existence: it is a length and a function, and
// copying it copies a description rather than data. That is the whole reason
// the rule form is free, and it is what makes fusion work — `sum` mentions its
// argument twice, as `(len v)` and as `(v i)`, so without this β let-binds the
// table and the intermediate survives to the residual instead of vanishing.
//
// It is exactly the argument that makes `KFn` duplicable, one constructor over:
// a rule-table is a lambda with a length attached. `(array e…)` is deliberately
// NOT included — a graph is data, and duplicating it duplicates the elements.
// `(alloc t)` is where memory happens, and it is not duplicable either.
//
// The condition is PURITY, not duplicability, and the reason is that copying a
// rule-table does not actually duplicate anything: substituting it puts
// `(len (table n f))` where `(len v)` was — which folds to `n` — and
// `((table n f) i)` where `(v i)` was — which is `(f i)`. The table is gone on
// both sides, so `n` still appears once. What looked like duplication is the
// step that ERASES the intermediate.
//
// Purity is still required, because β may not move an impure term at all
// (ADR 0010).
//
// A rule under an obligation, a segment's formation (segment), is still a
// description: copying it copies the obligation, which is decided at each copy
// and erased.
func (e *Env) duplicableTable(t *Term) bool {
	in, ms := peelWheres(t)
	for _, m := range ms {
		if !e.pureTerm(m.Kids[2], map[string]bool{}) {
			return false
		}
	}
	if isForm(in, e, "table") && len(in.Kids) == 3 {
		return e.pureTerm(in, map[string]bool{})
	}
	// A TABLE OF TABLES GIVEN BY ITS GRAPH has no value of its own to bind:
	// its meaning is its reads, each the n-way choice (betaTab, finding 101),
	// so it is substituted where it is read, as a rule is
	if isForm(in, e, "array") && len(in.Kids) >= 2 && !PlantTableOfTablesStuck {
		for _, r := range in.Kids[1:] {
			if !isForm(r, e, "array") {
				return false
			}
		}
		return e.pureTerm(in, map[string]bool{})
	}
	return false
}

// AscribeName is the structural name that carries a range on a TERM.
//
// `(the "int 0 1606938…" e)` says the value of `e` is in that set. It exists
// because a declaration on a signature is a BOUNDARY, and whole-program
// reduction removes every boundary that is not an entry point — so a range that
// the analysis cannot re-derive has nowhere to live once its `sig` is inlined
// away.
//
// The type is a STRING, canonicalised by TypeName exactly as a signature's is,
// so no new term kind is needed and every consumer uses the same IntRangeBig
// and ValueType it already uses on a signature. An endpoint may be an
// expression — `(int 0 (pow 2 200))` — and TypeName has already evaluated it at
// arbitrary precision, which is why the payload is a string and not a term.
const AscribeName = "the"

// ascribeResult wraps a definition's result in an ascription, under whatever
// binders it has. A `Fn` stores its body with de Bruijn indices, so wrapping
// that body disturbs nothing: the ascription introduces no binder and no free
// name.
func ascribeResult(body *Term, ty string) *Term {
	if body == nil || ty == "" {
		return body
	}
	if body.Kind == KFn {
		return FnClosed(body.Params, ascribeResult(body.Closed(), ty))
	}
	return App(Name(AscribeName), Str(ty), body)
}

// ParamUsed reports whether the definition `name` uses its parameter j on every
// path of its body as written: the usage inference the relevance check reads
// (consumes). abstract.md §8.1's tree usage is held to the same answer.
func (e *Env) ParamUsed(name string, j int) bool {
	fn, ok := e.Defs[name]
	if !ok || fn.Kind != KFn || j >= len(fn.Params) {
		return false
	}
	return e.consumes(Name(name), fn, j)
}

// instantiate is the δ-rule of a static application (spec/typevalues.md §5):
// f's first Static[f] arguments, normalized, must each be a set; then the
// result is f#[T̄] and the arguments after them. ok is false while one is not a
// set yet, a variable a later β fills.
func (e *Env) instantiate(f string, args []*Term, fuel *int) (*Term, []*Term, bool, error) {
	n := e.Static[f]
	sets := make([]string, n)
	for i := 0; i < n; i++ {
		a, err := normalize(args[i], e, fuel)
		if err != nil {
			return nil, nil, false, err
		}
		if a.Kind != KName || !e.Sets[a.Name] {
			if a.Kind == KName && !e.Prim[a.Name] && e.Defs[a.Name] == nil || a.Kind == KBound {
				return nil, nil, false, nil // a variable: not decided yet
			}
			return nil, nil, false, fmt.Errorf("%s's static argument %d is %s, which is not a set; a "+
				"declaration over sets is applied to types (spec/typevalues.md §5)", ShowName(declared(f)), i+1, ShowTerm(a))
		}
		sets[i] = a.Name
	}
	if e.Instantiate == nil {
		return nil, nil, false, fmt.Errorf("%s is applied to sets, and this environment instantiates none", declared(f))
	}
	inst, err := e.Instantiate(f, sets)
	if err != nil {
		return nil, nil, false, err
	}
	e.Prim[inst], e.Pure[inst] = true, e.Pure[f]
	if r, ok := e.Requires[f]; ok {
		e.Requires[inst], e.ReqParams[inst] = r, e.ReqParams[f]
	}
	return Name(inst), args[n:], true, nil
}

// declared is how a diagnostic names a primitive: a fallible declaration's raw
// call, #raw:MODULE:NAME (emit/retract.go), by the name the declaration wrote.
func declared(n string) string {
	if strings.HasPrefix(n, "#raw:") {
		return strings.ReplaceAll(strings.TrimPrefix(n, "#raw:"), ":", ".")
	}
	return n
}

// staged is Law S of spec/typevalues.md §1: a residual holds no set, and no
// declaration over sets that was not applied to them.
func (e *Env) staged(t *Term) error {
	var walk func(t *Term) error
	walk = func(t *Term) error {
		if t.Kind == KName {
			switch {
			case t.Name == "..":
				return fmt.Errorf("`..` is a range, a set of integers: a static value, consumed by staging " +
					"(inf, sup, a definition over sets), with no representation at run time (Law S, " +
					"spec/typevalues.md §1); here it reaches the program as a value")
			case (t.Name == "inf" || t.Name == "sup") && e.Prim[t.Name]:
				return fmt.Errorf("%s takes a range with literal ends, lo..hi, and gives its %s element at "+
					"compile time; here its argument is not one, so it has no value", t.Name,
					map[string]string{"inf": "least", "sup": "greatest"}[t.Name])
			}
			switch {
			case e.Static[t.Name] > 0:
				return fmt.Errorf("%s takes %d static argument%s, a set for each, and is not applied to "+
					"them, so which function it is is not determined; a static argument is never defaulted "+
					"(spec/typevalues.md §3)", declared(t.Name), e.Static[t.Name], plural(e.Static[t.Name], "", "s"))
			case e.Sets[t.Name] && !e.Prim[t.Name]:
				return fmt.Errorf("%s is a set, a static value, and has no value at run time; a set is an "+
					"argument of a declaration's static parameter (spec/typevalues.md §1)", t.Name)
			}
			return nil
		}
		kids := t.Kids
		// A CLAIM'S SET is not a value: `(the S e)` ascribes e to S, and erasure
		// drops S (abstract.md §5, ε(the(S; e)) = ε(e)), so Law S does not
		// reach it. Only e is a value.
		if t.Kind == KApp && len(kids) == 3 && kids[0].Kind == KName && kids[0].Name == "the" {
			kids = kids[2:]
		}
		// A FORMULA IS LOGIC, a quantifier's set among it (ADR 0145): erasure
		// drops a claim's condition with the claim, ε(assert(φ; e)) = ε(e), so
		// Law S reaches only the value a mark guards
		if t.Kind == KApp && len(kids) == 4 && kids[0].Kind == KName && kids[0].Name == RequireWhereName &&
			HasFormula(kids[2]) {
			kids = kids[3:]
		}
		for _, k := range kids {
			if err := walk(k); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(t)
}

// resolveSetAliases rewrites each atom `alias.X` of the canonical set ty whose
// alias the module imports to that module's path, `strings.Replacer` ↦
// `go/strings.Replacer`: ρ_m for a set. Every other atom is kept.
// resolveAscriptions is t with every (the "S" e)'s S through the module's
// imports, as resolveSetAliases does a signature's sets.
func (m *Module) resolveAscriptions(t *Term) *Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	kids := t.Kids
	changed := false
	for i, k := range t.Kids {
		r := m.resolveAscriptions(k)
		if i == 1 && t.Kind == KApp && k.Kind == KStr && t.Kids[0].Kind == KName && t.Kids[0].Name == AscribeName && len(t.Kids) == 3 {
			if s := m.resolveSetAliases(k.Str); s != k.Str {
				r = Str(s)
			}
		}
		if r != k {
			if !changed {
				kids = append([]*Term(nil), t.Kids...)
				changed = true
			}
			kids[i] = r
		}
	}
	if !changed {
		return t
	}
	c := *t
	c.Kids = kids
	return &c
}

// recordClaim is (the S v) with S a record set, a target's by its name
// included (`windef.RECT`, read through its definition as zero(T) reads it,
// records-research §3.5): splitRecordClaim's. Out of normalizeStep, so its
// frame stays small: a deep reduction (the book's Y combinator) recurses
// through that frame until its fuel runs out, and a larger one overflowed the
// stack first.
//
//go:noinline
func (e *Env) recordClaim(args []*Term, fuel *int) (*Term, bool, error) {
	ty := args[0].Str
	if !IsRecord(ty) && e.UnfoldSet != nil {
		ty = e.UnfoldSet(ty)
	}
	if !IsRecord(ty) {
		return nil, false, nil
	}
	return e.splitRecordClaim([]*Term{Str(ty), args[1]}, fuel)
}

// PlantClaimAliasUnresolved leaves a body's claim spelled through its import,
// as before: `box ∈ windef.RECT = record { … }` handed to PtInRect fails again
// in the lowering (TestAClaimOnARecordKeepsItsLabels).
var PlantClaimAliasUnresolved bool

func (m *Module) resolveSetAliases(ty string) string {
	if !strings.Contains(ty, ".") {
		return ty
	}
	var b strings.Builder
	word := func(w string) string {
		i := strings.Index(w, ".")
		if i <= 0 {
			return w
		}
		path, ok := m.Uses[w[:i]]
		if !ok || path == w[:i] {
			return w
		}
		return path + w[i:]
	}
	start := 0
	for i := 0; i <= len(ty); i++ {
		if i == len(ty) || ty[i] == ' ' || ty[i] == '(' || ty[i] == ')' || ty[i] == ',' {
			b.WriteString(word(ty[start:i]))
			if i < len(ty) {
				b.WriteByte(ty[i])
			}
			start = i + 1
		}
	}
	return b.String()
}

// isSumMember reports whether name is a constructor of a variant m declares: a
// `pub` variant's tags are in its module's interface (ADR 0078 item 1).
func isSumMember(m *Module, name string) bool {
	for _, s := range m.Sums {
		for _, v := range s.Variants {
			if v.Name == name {
				return true
			}
		}
	}
	return false
}

// setInTerm refuses a set operator where a term is: a computation, which needs
// a representation, and no set has one (ADR 0049); or a claim's formula, where
// membership is not built and an atom over an unbound name would be assumed at
// an entry point and undecidable at a call.
func setInTerm(name string) error {
	why, ok := setOperators[name]
	if !ok {
		return nil
	}
	shown := ShowName(name)
	if name == SepName {
		shown = "set { x ∈ S : φ }"
	}
	return fmt.Errorf("%s is %s. A set stands in a set position, a binder `x ∈ S` or a binder's claim "+
		"`b ∈ S = e`; in a computation, or a claim's formula, a set has no representation (ADR 0049, "+
		"spec/j.md's status)", shown, why)
}

// setOperatorIn is the first set operator a term names, or "".
func setOperatorIn(t *Term) string {
	if t == nil {
		return ""
	}
	if t.Kind == KName {
		if _, ok := setOperators[t.Name]; ok {
			return t.Name
		}
	}
	kids := t.Kids
	// A QUANTIFIER'S SET IS A SET POSITION, its binder's (ADR 0145 L2):
	// (#forall S (fn (x) φ)), only φ is a formula's term
	if t.Kind == KApp && len(kids) == 3 && kids[0].Kind == KName && (kids[0].Name == ForallName || kids[0].Name == ExistsName) {
		kids = kids[2:]
	}
	for _, k := range kids {
		if n := setOperatorIn(k); n != "" {
			return n
		}
	}
	return ""
}

// setOperators are J's operators on sets, which D passes through as names
// wherever they were written; in a term they are refused with what each would
// be (resolve). Membership as a test is the characteristic function χ_S, not
// built: for a range it is the derived lo ≤ e ∧ e ≤ hi.
var setOperators = map[string]string{
	"∈":     "membership, the test χ_S(e), built for a set of integers: a range, or a union, intersection or difference of ranges",
	"∉":     "non-membership, ¬χ_S(e), built for a set of integers: a range, or a union, intersection or difference of ranges",
	"..":    "a range, a set of integers",
	SepName: "a separation, the set { x ∈ S : φ } of S's elements for which φ holds",
	"∪":     "union, an operation of the set algebra",
	"∩":     "intersection, an operation of the set algebra",
	"∖":     "difference, an operation of the set algebra",
	"×":     "the product of sets",
	"⊆":     "inclusion, a relation between sets, which a binder `E ⊆ S` and an `axiom` state",
	"⊂":     "strict inclusion, a relation between sets",
}

// qualifySig resolves a signature's formulas as its definition's body is
// resolved: a name its module defines, and no parameter binds, is that module's
// definition. A `where` calling a helper of its module, lib/bytes' width(c),
// was read as a bare name nothing defines, and the obligation never reduced
// (ADR 0084's build). The main module's names are unqualified already.
func (m *Module) qualifySig(sig *Sig) *Sig {
	if sig == nil {
		return sig
	}
	params := map[string]bool{ResultName: true}
	for j := 0; j < 16; j++ {
		params[ResultComponent(j)] = true
	}
	for _, p := range sig.Params {
		params[p.Name] = true
	}
	var q func(t *Term, bound map[string]bool) *Term
	q = func(t *Term, bound map[string]bool) *Term {
		if t == nil {
			return nil
		}
		switch t.Kind {
		case KName:
			if _, own := m.Defs[t.Name]; own && (m.Path != "" || m.apart[t.Name]) && !bound[t.Name] && !params[t.Name] {
				return Name(m.qualified(t.Name))
			}
			// AN IMPORTED NAME, `alias.f`, is the alias's module's f, as
			// `resolve` reads it in a body: a `where` reading llvm/os's
			// max_len through `use llvm/os as los` kept `los.max-len`, a
			// name nothing defines, and the obligation never reduced
			// (ADR 0122's readall).
			if i := strings.Index(t.Name, "."); i > 0 && !bound[t.Name] && !PlantSigAliasUnresolved {
				// THE BINDER DECIDES WHAT a.b IS in a claim as in a body (ADR 0128 item 3): a parameter's field is its projection
				if a := t.Name[:i]; (params[a] || bound[a]) && !PlantClaimsFieldName {
					r := Name(a)
					for _, l := range strings.Split(t.Name[i+1:], ".") {
						r = &Term{Kind: KApp, Kids: []*Term{Name(GetName), Str(l), r}}
					}
					return r
				}
				if path, ok := m.Uses[t.Name[:i]]; ok {
					return Name(qualify(path, t.Name[i+1:]))
				}
			}
			return t
		case KFn:
			inner := map[string]bool{}
			for k := range bound {
				inner[k] = true
			}
			for _, p := range t.Params {
				inner[p] = true
			}
			body := q(t.Kids[0], inner)
			if body == t.Kids[0] {
				return t
			}
			c := *t
			c.Kids = []*Term{body}
			return &c
		}
		var kids []*Term
		for i, k := range t.Kids {
			nk := q(k, bound)
			if nk != k && kids == nil {
				kids = append([]*Term(nil), t.Kids...)
			}
			if kids != nil {
				kids[i] = nk
			}
		}
		if kids == nil {
			return t
		}
		c := *t
		c.Kids = kids
		return &c
	}
	out := *sig
	out.Where = q(sig.Where, map[string]bool{})
	out.Written = q(sig.Written, map[string]bool{})
	out.Ensures = q(sig.Ensures, map[string]bool{})
	out.Claim = q(sig.Claim, map[string]bool{})
	out.ResultRange = q(sig.ResultRange, map[string]bool{})
	return &out
}

// hoistWheres replaces each where-mark inside t by its body, collecting the
// marks, outermost first, so an obligation a condition reached is kept as one.
func hoistWheres(t *Term, out *[]*Term) *Term { return hoistWheresUnder(t, out, false) }

// hoistWheresUnder is hoistWheres under a binder when under is set: A MARK
// LEAVES A λ ONLY IF ITS CONDITION READS NONE OF ITS VARIABLES. A λ's body is
// closed, its variables de Bruijn indices, so a condition reading one, moved
// out, read the next binder's (sortclaim-2026-11-22: a segment's bound in a
// claim's copy of a table rule read the pair `(n, r)` for n). Such a mark stays
// under its binder, where its condition means what it says.
func hoistWheresUnder(t *Term, out *[]*Term, under bool) *Term {
	if t == nil {
		return nil
	}
	if IsRequireWhere(t) && (!under || PlantWhereLeavesItsBinder || !readsLooseBound(t.Kids[2], 0)) {
		*out = append(*out, t)
		return hoistWheresUnder(t.Kids[3], out, under)
	}
	in := under || t.Kind == KFn
	var kids []*Term
	for i, k := range t.Kids {
		nk := hoistWheresUnder(k, out, in)
		if nk != k && kids == nil {
			kids = append([]*Term(nil), t.Kids...)
		}
		if kids != nil {
			kids[i] = nk
		}
	}
	if kids == nil {
		return t
	}
	c := *t
	c.Kids = kids
	return &c
}

// PlantSortClaimReducedAsWhere reduces a sort claim's condition as a `where`'s,
// its copy marking claims and its marks hoisted (TestAWhereMarkStaysUnderItsBinder
// reaches the binder rule through it).
var PlantSortClaimReducedAsWhere bool

// PlantWhereLeavesItsBinder hoists a where-mark out of a λ whatever its
// condition reads, as before: the claim's copy in sortclaim-2026-11-22's pe
// program reads a pair for an integer (TestAWhereMarkStaysUnderItsBinder).
var PlantWhereLeavesItsBinder bool

// readsLooseBound says whether t reads a de Bruijn index past its own inner
// binders: a variable of a λ t sits under.
func readsLooseBound(t *Term, inner int) bool {
	if t == nil {
		return false
	}
	switch t.Kind {
	case KBound:
		return t.Depth >= inner
	case KFn:
		for _, k := range t.Kids {
			if readsLooseBound(k, inner+1) {
				return true
			}
		}
		return false
	}
	for _, k := range t.Kids {
		if readsLooseBound(k, inner) {
			return true
		}
	}
	return false
}

// adopt is δ for a buffer whose region is given, (adopt e (fn (b) B)): a fresh
// region holding e's value, then B. Under the state-passing translation
// (Theorem V) a scope is a state transformer, so when e is itself a fresh
// region, a scope (build n (fn (r) R)) that hands back its buffer, the two
// compose into one region:
//
//	(adopt (build n (fn (r) R)) (fn (b) B))  ⟶  (build n (fn (r) ((fn (b) B) R)))
//
// the MOVE of a linear result (ADR 0084): one allocation, nothing copied, and
// nothing else can name the region, since only the producer's scope did. Any
// other e is a table something else may hold, and its value is copied into a
// fresh region, element by element, which is what `var b := e` means.
func (e *Env) adopt(args []*Term, fuel *int) (*Term, error) {
	v, err := normalize(args[0], e, fuel)
	if err != nil {
		return nil, err
	}
	in, ms := peelWheres(v)
	// A LET AROUND A FRESH REGION is still one: the adoption moves inside it,
	// under a fresh name, so nothing of the caller's is captured.
	// Built closed (locally nameless): the let's body stays under its binder,
	// and the caller's λ moves under it, shifted by one.
	if lam, val, ok := letClosed(in); ok && e.freshRegion(lam.Body()) {
		inner := App(Name(AdoptName), lam.Closed(), shift(args[1], 0, 1))
		out, err := normalize(App(FnClosed(lam.Params, inner), val), e, fuel)
		if err != nil {
			return nil, err
		}
		return wrapWheres(out, ms), nil
	}
	if isForm(in, e, "build") && len(in.Kids) == 3 && in.Kids[2].Kind == KFn && len(in.Kids[2].Params) == 1 {
		lam := in.Kids[2]
		moved := App(Name("build"), in.Kids[1], FnClosed(lam.Params, App(shift(args[1], 0, 1), lam.Closed())))
		out, err := normalize(moved, e, fuel)
		if err != nil {
			return nil, err
		}
		return wrapWheres(out, ms), nil
	}
	if !e.pureTerm(v, map[string]bool{}) {
		ns := e.freshNames(1, v, args[1])
		return normalize(App(Fn(ns, App(Name(AdoptName), Name(ns[0]), args[1])), v), e, fuel)
	}
	// THE COPY: element i of the fresh region is e's, by build's fill loop.
	ns := e.freshNames(3, v, args[1])
	i, x, n := ns[0], ns[1], ns[2]
	fill := App(Name("loop"),
		Fn([]string{i, x}, App(Name("if"), App(Name(">="), Name(i), Name(n)),
			Name(x),
			App(Name("again"), App(Name("+"), Name(i), Int(1)),
				App(Name("set"), Name(x), Name(i), App(v, Name(i)))))),
		Int(0), Name(x))
	copied := App(Fn([]string{n}, App(Name("build"), Name(n), Fn([]string{x}, App(args[1], fill)))),
		App(Name("len"), v))
	return normalize(copied, e, fuel)
}

// owned decides a linear result (ADR 0084 item 7): the definition moves out a
// region it owns, so its value is a fresh one, a buffer's scope that hands its
// buffer back, (build n (fn (b) …)). Anything else, a table it was lent, a
// parameter, a table something else names, would give the caller a writable
// name for a region another holds, and is refused. Decided where the
// definition is inlined, per instance, like its other claims.
func (e *Env) owned(body *Term, fuel *int) (*Term, error) {
	v, err := normalize(body, e, fuel)
	if err != nil {
		return nil, err
	}
	if e.freshRegion(v) {
		return v, nil
	}
	in, _ := peelWheres(v)
	return nil, fmt.Errorf("a definition whose result is linear moves out a region it owns, a buffer "+
		"its body makes (`var r := array { … }`, then `r`); this one returns %s, which it does not "+
		"own, so the caller would hold a writable name for a region another holds (ADR 0084)",
		ShowTerm(in))
}

// freshRegion reports a fresh region: a buffer's scope, (build n (fn (b) …)),
// under where-marks and lets.
func (e *Env) freshRegion(t *Term) bool {
	in, _ := peelWheres(t)
	if _, _, body, ok := letParts(in); ok {
		return e.freshRegion(body)
	}
	return isForm(in, e, "build") && len(in.Kids) == 3 && in.Kids[2].Kind == KFn && len(in.Kids[2].Params) == 1
}

// letParts reads a let, (let v (fn (x) b)) or ((fn (x) b) v): its binder, its
// value and its body, opened with the binder's name.
func letParts(t *Term) (string, *Term, *Term, bool) {
	if t.Kind != KApp || len(t.Kids) == 0 {
		return "", nil, nil, false
	}
	if t.Kids[0].Kind == KName && t.Kids[0].Name == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == KFn &&
		len(t.Kids[2].Params) == 1 {
		return t.Kids[2].Params[0], t.Kids[1], t.Kids[2].Body(), true
	}
	if t.Kids[0].Kind == KFn && len(t.Kids[0].Params) == 1 && len(t.Kids) == 2 {
		return t.Kids[0].Params[0], t.Kids[1], t.Kids[0].Body(), true
	}
	return "", nil, nil, false
}

// letClosed reads a let as its λ and its value, the λ's body still closed.
func letClosed(t *Term) (*Term, *Term, bool) {
	if t.Kind != KApp || len(t.Kids) == 0 {
		return nil, nil, false
	}
	if t.Kids[0].Kind == KName && t.Kids[0].Name == "let" && len(t.Kids) == 3 && t.Kids[2].Kind == KFn &&
		len(t.Kids[2].Params) == 1 {
		return t.Kids[2], t.Kids[1], true
	}
	if t.Kids[0].Kind == KFn && len(t.Kids[0].Params) == 1 && len(t.Kids) == 2 {
		return t.Kids[0], t.Kids[1], true
	}
	return nil, nil, false
}

// closedBig is the value of a closed integer term, literals under +, − and ·,
// exactly in ℤ: how staging leaves a literal past the word.
func closedBig(t *Term) (*big.Int, bool) {
	switch {
	case t.Kind == KInt:
		return big.NewInt(t.Int), true
	case t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName:
		a, ok1 := closedBig(t.Kids[1])
		b, ok2 := closedBig(t.Kids[2])
		if !ok1 || !ok2 {
			return nil, false
		}
		switch t.Kids[0].Name {
		case "+":
			return a.Add(a, b), true
		case "-":
			return a.Sub(a, b), true
		case "*":
			return a.Mul(a, b), true
		}
	case t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == "-":
		if a, ok := closedBig(t.Kids[1]); ok {
			return a.Neg(a), true
		}
	}
	return nil, false
}

// foldClosedComparison decides a comparison of two closed integer terms.
func foldClosedComparison(op string, a, b *Term) (*Term, bool) {
	x, ok1 := closedBig(a)
	y, ok2 := closedBig(b)
	if !ok1 || !ok2 {
		return nil, false
	}
	c := x.Cmp(y)
	switch op {
	case "<":
		return Bool(c < 0), true
	case "<=":
		return Bool(c <= 0), true
	case ">":
		return Bool(c > 0), true
	case ">=":
		return Bool(c >= 0), true
	case "=":
		return Bool(c == 0), true
	}
	return nil, false
}

// PlantClaimEqualityStuck leaves an equality of products in a mark's condition
// unreduced, as before: a correct program is refused
// (TestAClaimsEqualityIsComponentwise).
var PlantClaimEqualityStuck bool

// needsReduction reports a where-mark's condition holding an obligation of
// its own, or the length of a table that is no name, which normalization
// folds.
func needsReduction(t *Term) bool {
	if t == nil {
		return false
	}
	// A GROUND CONDITION is decided by evaluation, as markWhere decides one
	// at a call: a claim made under a binder becomes ground when its value is
	// substituted (the book's 81), and was then left to the refinement layer,
	// "0 <= 50 && 50 <= 5 does not follow".
	if _, decided := IsRequireFalse(t); decided {
		return false // decided false already, its condition as written kept
	}
	if t.Kind == KApp && ground(t) && !PlantClaimEndsDropped {
		return true
	}
	if IsRequireWhere(t) || IsRequire(t) {
		return true
	}
	if t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == "len" &&
		t.Kids[1].Kind == KApp {
		return true
	}
	// A PROJECTION OF A RECORD is its component: a claim that read a record's field while the record was a name meets it where the record
	// is taken apart
	if isRecForm(t, GetName, 2) && !PlantClaimsFieldStuck {
		if _, rec := isRecValue(t.Kids[2]); rec {
			return true
		}
	}
	// AN EQUALITY WITH A PRODUCT ON A SIDE is Δ's rule, componentwise (ADR 0186): a
	// claim's copy made while a record was a name meets its components where the
	// record is taken apart (claimeq-2026-11-29)
	if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == "=" && !PlantClaimEqualityStuck {
		for _, k := range t.Kids[1:] {
			if _, rec := isRecValue(k); rec || k.Kind == KFn && len(k.Params) == 1 && IsTupleBinder(k.Params[0]) {
				return true
			}
		}
	}
	for _, k := range t.Kids {
		if needsReduction(k) {
			return true
		}
	}
	return false
}

// unfolds reports a δ-redex in a where-mark's condition: the name of a definition
// the reducer unfolds. A claim's copy formed under a definition's binder takes
// the argument β substitutes as it was written (a pure argument read once is
// substituted before it is reduced), and a condition is normal only when no
// definition's name is left in it: `few = 3; show(k == few)` was refused as "not
// in normal form: few" (the book's 145, constclaim-2026-11-29).
func (e *Env) unfolds(t *Term) bool {
	if t == nil || PlantClaimConstantStuck {
		return false
	}
	if t.Kind == KName {
		return e.unfoldable(t.Name)
	}
	for _, k := range t.Kids {
		if e.unfolds(k) {
			return true
		}
	}
	return false
}

// PlantClaimConstantStuck leaves a definition's name in a mark's condition, as
// before: a correct program is refused
// (TestAConstantInAClaimsCopyIsItsValue).
var PlantClaimConstantStuck bool

// nonnegative marks a ≥ 0 as a range obligation, a ∈ [0, the word's top]:
// decided as a parameter's range is, the IR's intervals included, which know
// a table's element set and a loop's exit value where the refinement layer
// does not. A literal is decided here.
func (e *Env) nonnegative(def, param string, a *Term) *Term {
	if a.Kind == KInt && a.Int >= 0 {
		return a
	}
	ty := fmt.Sprintf("int 0 %d", e.Word.Hi)
	return &Term{Kind: KApp, Kids: []*Term{Name(RequireName), Str(def), Str(param), Str(ty), a}}
}

// wordBound is 2^64: a closed integer within it is held by one word, signed or
// unsigned, on every target with an unsigned word, or a pair of digits.
var wordBound = new(big.Int).Lsh(big.NewInt(1), 64)

// reduceCondition is a where-mark (#reqw def cond …) over its reduced body b,
// its condition reduced again: a value substituted into it after it was
// formed (β of a let whose name it read) left something to reduce, an
// obligation of its own, hoisted to stand beside this one, or the length of a
// table that is no name (a segment's, lib/bytes' get). Pure reasoning: the
// condition is erased once decided. Apart from normalizeStep, so its frame,
// which every step of a reduction stacks, stays as it was.
func (e *Env) reduceCondition(t, b *Term, fuel *int) *Term {
	// A SORT CLAIM'S CONDITION is its copy of an argument, reduced again as a
	// claim's copy is (claimed), with no claim of its own; one that became a
	// literal of its set's kind is decided.
	if c := t.Kids[2]; IsSortClaim(c) && !PlantSortClaimReducedAsWhere {
		a, err := e.claimed(c.Kids[2], fuel)
		if err != nil {
			return withWhere(t, b)
		}
		if literalOfSort(a, c.Kids[1].Str) {
			return b
		}
		nc := &Term{Kind: KApp, Kids: []*Term{c.Kids[0], c.Kids[1], a, c.Kids[3]}}
		return &Term{Kind: KApp, Kids: []*Term{t.Kids[0], t.Kids[1], nc, b}}
	}
	var inner []*Term
	cond := hoistWheres(t.Kids[2], &inner)
	written := cond
	if c, err := normalize(cond, e, fuel); err == nil {
		cond = c
	}
	// DECIDED BY EVALUATION, as markWhere decides a call's: true is the
	// body, false the mark of the condition as written, for its message.
	if pc := StripRequires(cond); pc.Kind == KBool && !PlantClaimEndsDropped {
		if pc.IsTrue() {
			return e.hoistObligations(cond, wrapWheres(b, inner), fuel)
		}
		m := &Term{Kind: KApp, Kids: []*Term{t.Kids[0], t.Kids[1], App(Name(RequireFalseName), StripRequires(written)), b}}
		return e.hoistObligations(cond, wrapWheres(m, inner), fuel)
	}
	// A RANGE MARK IN THE CONDITION (an argument substituted into it, as a
	// call's into a claim's end): the condition reads its value, and the mark
	// becomes its own formula's where-mark around this one, so the call's
	// obligation is kept and this one is not an opaque atom.
	var m *Term
	if c, marks := boundMarks(cond); c != cond && !PlantBoundMarkOpaque {
		m = &Term{Kind: KApp, Kids: []*Term{t.Kids[0], t.Kids[1], c, b}}
		for _, r := range marks {
			if !PlantBoundMarkUnowed {
				m = e.hoistObligations(r, m, fuel)
			}
		}
		return wrapWheres(m, inner)
	}
	if containsRequire(cond) && !PlantClaimEndsDropped {
		m = e.hoistObligations(cond, &Term{Kind: KApp, Kids: []*Term{t.Kids[0], t.Kids[1], StripRequires(cond), b}}, fuel)
	} else {
		m = &Term{Kind: KApp, Kids: []*Term{t.Kids[0], t.Kids[1], cond, b}}
	}
	return wrapWheres(m, inner)
}

// boundMarks is a condition with a mark under a binder, a loop's invariant (fn (x̄) I) or a ∀'s
// body: the condition over its marks' values, and the marks that are over none of its
// binders, a call's, each owed around it as one outside a binder is. One over a
// binder is the logic's own, of a term nothing computes.
func boundMarks(cond *Term) (*Term, []*Term) {
	var out []*Term
	under := false
	var walk func(t *Term, own []string)
	walk = func(t *Term, own []string) {
		if t == nil {
			return
		}
		if t.Kind == KFn {
			names := apartFrom(t.Params, cond)
			for i := range names {
				names[i] = fmt.Sprintf("#bm%d%s", len(own), names[i])
			}
			walk(t.OpenWith(namesTerms(names)), append(own[:len(own):len(own)], names...))
			return
		}
		if t.Kind != KApp {
			return
		}
		if IsRequire(t) {
			free, over := freeVars(t.Kids[4]), false
			for _, p := range own {
				over = over || free[p]
			}
			under = under || len(own) > 0
			if !over {
				out = append(out, t)
			}
		}
		for _, k := range t.Kids {
			walk(k, own)
		}
	}
	walk(cond, nil)
	if !under {
		return cond, nil
	}
	return StripRequires(cond), out
}

// PlantBoundMarkUnowed drops a call's argument mark under a claim's binder, where nothing decides it: n ∈ 0..10 that only an
// invariant, or a ∀, reads is owed by no call; and PlantBoundMarkOpaque leaves it there, a term no fact is of, so `a <= n` of the
// call's n is refused on entry (TestAnInvariantReadsThroughAMark).
var PlantBoundMarkUnowed, PlantBoundMarkOpaque bool

// applyMarked applies a function under an obligation: (#reqw c t) applied is
// t applied, under c, as `len` reads through one. A segment's formation stands
// around its rule, and a codec's `where` around its tuple, which is
// eliminated by applying it.
func (e *Env) applyMarked(op *Term, args []*Term, fuel *int) (*Term, bool, error) {
	in, ms := peelWheres(op)
	if in.Kind == KFn || isForm(in, e, "tuple") ||
		((isForm(in, e, "table") || isForm(in, e, "array")) && len(args) == 1) {
		inner, err := normalize(&Term{Kind: KApp, Kids: append([]*Term{in}, args...)}, e, fuel)
		if err != nil {
			return nil, true, err
		}
		return wrapWheres(inner, ms), true, nil
	}
	return nil, false, nil
}

// infSup is δ for inf and sup: on lo..hi with closed integer ends, the least
// and the greatest element, the order's infimum and supremum, which a finite
// range attains, compared exactly in ℤ. Static: a range has no run-time value,
// so either it folds here or the residual is refused (Law S, staged).
func (e *Env) infSup(op, arg *Term, fuel *int) (*Term, error) {
	na, err := normalize(arg, e, fuel)
	if err != nil {
		return nil, err
	}
	if na.Kind == KApp && len(na.Kids) == 3 && na.Kids[0].Kind == KName && na.Kids[0].Name == ".." {
		lo, err := normalize(na.Kids[1], e, fuel)
		if err != nil {
			return nil, err
		}
		hi, err := normalize(na.Kids[2], e, fuel)
		if err != nil {
			return nil, err
		}
		l, okl := closedBig(lo)
		h, okh := closedBig(hi)
		if okl && okh && l.Cmp(h) <= 0 {
			if op.Name == "inf" {
				return lo, nil
			}
			return hi, nil
		}
	}
	return &Term{Kind: KApp, Kids: []*Term{op, na}}, nil
}

// PlantKeptNoWhere leaves a kept call without its definition's `where`:
// TestAKeptCallCarriesItsWhere must then see a call outside it accepted.
var PlantKeptNoWhere bool

// PlantKeptImpureRefused marks a kept call of an argument with an effect false, as before: the program is inlined
// (TestAKeptCallIsTested).
var PlantKeptImpureRefused bool

// PlantKeptMarkedAgain marks a kept call each time it is reduced, as before: one with a `where`, tested, has no normal form, and the
// program is inlined whole (TestAKeptCallIsTested).
var PlantKeptMarkedAgain bool

// PlantKeptNoFold keeps a kept call on literals as a call: codecs' width_of is
// then no constant at its callers (TestAKeptCallOnLiteralsIsItsValue).
var PlantKeptNoFold bool

// PlantKeptRule keeps a call given a rule, and the rule reaches the function
// boundary with no table to pass (TestARuleIsFusedIntoAKeptDefinition).
var PlantKeptRule bool

// isLiteral is a closed value: a literal, or an integer past int64 as the
// reader spells it, a closed term over + − · (bigLiteral).
func isLiteral(t *Term) bool {
	if t == nil {
		return false
	}
	switch t.Kind {
	case KInt, KBool, KStr, KDec:
		return true
	case KApp:
		if op := t.Op(); op.Kind == KName && (op.Name == "+" || op.Name == "-" || op.Name == "*") {
			for _, a := range t.Args() {
				if !isLiteral(a) || a.Kind == KBool || a.Kind == KStr {
					return false
				}
			}
			return len(t.Args()) > 0
		}
	}
	return false
}

func allLiteral(ts []*Term) bool {
	for _, t := range ts {
		if !isLiteral(t) {
			return false
		}
	}
	return true
}

// keptCall normalizes a call of a kept definition (ADR 0113). It carries its
// definition's `where` (ADR 0028): the call is not unfolded, so the mark β
// would put around the body goes around the call, φ instantiated with the
// arguments, decided with the call's facts. An impure argument is no term a
// condition may copy (it would be read twice), so its mark is false and P4
// inlines the definition. callee is the name when it has a `where`, else "".
func (e *Env) keptCall(t *Term, callee string, fuel *int) (*Term, error) {
	name := t.Op().Name
	if _, ok := e.Wheres[name]; !ok {
		callee = "" // a sort claim's call: a kept call's arguments are typed as its declaration's
	}
	kids := []*Term{t.Op()}
	pure := true
	for _, a := range t.Args() {
		na, err := normalize(a, e, fuel)
		if err != nil {
			return nil, err
		}
		pure = pure && e.pureTerm(na, map[string]bool{})
		kids = append(kids, na)
	}
	call := &Term{Kind: KApp, Kids: kids}
	// A CALL ON LITERALS IS A CLOSED TERM, and staging evaluates it
	// (ADR 0009): `bytes.width_of(0, 2^64 - 1)` is 8 inlined, and kept it
	// was an unknown its callers' obligations could not read. It is
	// unfolded, and kept only if its normal form is no literal.
	// A CALL GIVEN A RULE TO READ is no call a program can make of a function:
	// a rule exists only where it is read, so at a boundary it would be a table
	// the program never wrote (ADR 0115). Keeping is a factoring that may change
	// no verdict (ADR 0102, P4), so the call is inlined, the rule fused into the
	// body, as every definition was compiled before ADR 0113 (order.compare of
	// two words, freq's comparator). A rule lent as a buffer is the initial
	// state of storage the callee writes, so it is allocated whatever is done,
	// and keeping keeps its parameter's width (os/host's readinto).
	rule := false
	for j, a := range kids[1:] {
		rule = rule || (ruleTail(a) && !e.Lent[name][j])
	}
	if (allLiteral(kids[1:]) && !PlantKeptNoFold) || (rule && !PlantKeptRule) {
		if def, ok := e.Defs[name]; ok && def.Kind == KFn && len(def.Params) == len(kids)-1 {
			v, err := normalize(&Term{Kind: KApp, Kids: append([]*Term{def}, kids[1:]...)}, e, fuel)
			if err == nil && (isLiteral(v) || rule) {
				if v, err = e.markSorts(name, kids[1:], kids[1:], v, fuel); err != nil {
					return nil, err
				}
				if callee == "" {
					return v, nil
				}
				return e.markWhere(callee, kids[1:], kids[1:], v, fuel)
			}
		}
	}
	if callee == "" || PlantKeptNoWhere {
		return call, nil
	}
	// AN ARGUMENT WITH AN EFFECT IS BOUND, f(e) = (fn (x) (f x)) e, and the mark reads its name: the condition is of the value the
	// call is given, which the term alone does not say. Marked as it stood, no call with one was ever proven.
	if !pure && !PlantKeptImpureRefused {
		var ps []string
		var as []*Term
		for i, a := range kids[1:] {
			if !e.pureTerm(a, map[string]bool{}) {
				n := fmt.Sprintf("#ka%d", i)
				ps, as, kids[i+1] = append(ps, n), append(as, a), Name(n)
			}
		}
		return normalize(App(Fn(ps, call), as...), e, fuel)
	}
	// A CALL IS MARKED ONCE: its normal form is the call under its mark, and the call inside it is its own. Marked each time it
	// was reduced, a rule that peels a mark and reduces what stood under it, `if`'s or an application's, met the mark again, and
	// the program had no normal form (finding 211). The head is the call's own, so it is known wherever the term is carried, with
	// its mark around it; a copy of the name is another call's, and is marked.
	if e.marked[t.Op()] && !PlantKeptMarkedAgain {
		return call, nil
	}
	kids[0] = Name(name)
	if e.marked == nil {
		e.marked = map[*Term]bool{}
	}
	e.marked[kids[0]] = true
	if !pure {
		return &Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(callee),
			App(Name(RequireFalseName), e.Wheres[callee].Cond), call}}, nil
	}
	return e.markWhere(callee, kids[1:], kids[1:], call, fuel)
}

// PlantFoldImpure folds the language's integer operators whatever their
// purity, as before: 1 * 2 on targets/tutorial-sloppy.oro is then 2
// (TestAnImpureApplicationIsNotFolded).
var PlantFoldImpure bool

// PlantLiteralsDefinable leaves `true` and `false` out of Σ_L, as before:
// `true = 1` must then be accepted (TestALiteralIsNotDefinable).
var PlantLiteralsDefinable bool

// PlantRelevanceShallow reads a call of a definition as relevant only when the
// definition is a constructor, as before: `half(n); 0` must then be accepted
// (TestADefinitionsRelevantResultIsNotDropped).
var PlantRelevanceShallow bool

// PlantKeepDeadLet keeps a pure binding its body's normal form no longer
// reads, as before (TestADeadPureBindingIsDropped).
var PlantKeepDeadLet bool

// isFunctionValue says t is a function: a λ that is no tuple (the unit and a
// tuple are λk. k v⃗), a definition that is one, or a primitive that takes
// arguments, named without them.
func (e *Env) isFunctionValue(t *Term) bool {
	switch t.Kind {
	case KFn:
		return len(t.Params) != 1 || !IsTupleBinder(t.Params[0]) && t.Params[0] != "#k"
	case KName:
		if e.Callable[t.Name] {
			return true
		}
		if d, ok := e.Defs[t.Name]; ok && e.unfoldable(t.Name) && d.Kind == KFn && len(d.Params) > 0 {
			return true
		}
	}
	return false
}

// PlantFunctionStatement accepts a statement whose value is a function, as
// before: it is then dropped without a word (TestAFunctionStatementIsRefused).
var PlantFunctionStatement bool

// termEnds reads a range (int lo hi) whose ends are terms, not both integer
// literals: a claim's set at a variable end. An omitted end is nil.
func termEnds(set *Term) (lo, hi *Term, ok bool) {
	if set == nil || set.Kind != KApp || len(set.Kids) != 3 || set.Kids[0].Kind != KName || set.Kids[0].Name != "int" {
		return nil, nil, false
	}
	end := func(t *Term) *Term {
		if t.Kind == KName && (t.Name == "inf" || t.Name == "-inf" || t.Name == "+inf") {
			return nil
		}
		return t
	}
	lo, hi = end(set.Kids[1]), end(set.Kids[2])
	if (lo == nil || lo.Kind == KInt) && (hi == nil || hi.Kind == KInt) {
		return nil, nil, false // constant: TypeTerm's, a #req mark
	}
	return lo, hi, true
}

// showEnds spells lo..hi in J, an omitted end left out.
func showEnds(lo, hi *Term) string {
	s := ""
	if lo != nil {
		s = ShowTerm(lo)
	}
	s += ".."
	if hi != nil {
		s += ShowTerm(hi)
	}
	return s
}

// hoistObligations wraps body in every obligation mark of v outside a λ: a
// range mark (#req d p ty a) as the where-mark of its formula, lo <= a <= hi,
// and a where-mark as itself. v is a pure value nothing reads, about to be
// dropped; its marks' conditions name only what is in scope at body, since v
// was bound there. Its ends may be of any size (the book's finding 224: a range
// past int64 was dropped, so n ∈ 0..2^64-1 read by nothing was owed by no call,
// and an `ensure` over n a false fact). A loop's invariant keeps nothing.
//
// A tuple's components are its own marks', and an arm's are under its condition: 'some(n) where n < 10 owes nothing
// where it is not, and the implication c ⇒ φ is (if c φ true).
func (e *Env) hoistObligations(v, body *Term, fuel *int) *Term {
	if v != nil && v.Kind == KFn && len(v.Params) == 1 && IsTupleBinder(v.Params[0]) && !PlantTupleMarkDropped {
		if t := v.OpenWith([]*Term{Name(TupleBinder)}); t.Kind == KApp {
			for _, k := range t.Kids[1:] {
				body = e.hoistObligations(k, body, fuel)
			}
		}
		return body
	}
	if v == nil || v.Kind != KApp {
		return body
	}
	if headIs(v, "if") && len(v.Kids) == 4 && (v.Kids[2].Kind == KFn || v.Kids[3].Kind == KFn) {
		for i, arm := range v.Kids[2:] {
			for m := e.hoistObligations(arm, Unit(), fuel); IsRequireWhere(m); m = m.Kids[3] {
				g := StripRequires(v.Kids[1])
				c := App(Name("if"), g, m.Kids[2], Bool(true))
				if i == 1 {
					c = App(Name("if"), g, Bool(true), m.Kids[2])
				}
				body = &Term{Kind: KApp, Kids: []*Term{m.Kids[0], m.Kids[1], c, body}}
			}
		}
		return e.hoistObligations(v.Kids[1], body, fuel)
	}
	for _, k := range v.Kids {
		body = e.hoistObligations(k, body, fuel)
	}
	switch {
	case typingClaim(v) && !PlantTypingClaimDropped:
		// A TYPING CLAIM (ADR 0137): kept on the body as a mark, decided by the
		// type checker as the ascription it is.
		return &Term{Kind: KApp, Kids: []*Term{Name(TypingName), v.Kids[1], v.Kids[2], body}}
	case IsRequire(v):
		cond := e.memberOf(v.Kids[3].Str, StripRequires(v.Kids[4]))
		if cond == nil {
			return body
		}
		label := ShowName(v.Kids[1].Str) + "'s parameter " + ShowName(v.Kids[2].Str) + ", declared in " + ShowSet(v.Kids[3].Str) + ","
		if v.Kids[1].Str == ClaimDef {
			label = "the claim " + ShowName(v.Kids[2].Str) + " ∈ " + ShowSet(v.Kids[3].Str)
		}
		return e.reduceCondition(&Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(label), cond, body}}, body, fuel)
	case IsRequireWhere(v) && !IsInvariantMark(v):
		return &Term{Kind: KApp, Kids: []*Term{v.Kids[0], v.Kids[1], v.Kids[2], body}}
	}
	return body
}

// memberOf is a ∈ S for a range of integers, or a union of them, as a formula, nil where S is
// neither.
func (e *Env) memberOf(ty string, a *Term) *Term {
	var cond *Term
	members := strings.Split(ty, "|")
	for i := len(members) - 1; i >= 0; i-- {
		lo, hi, ok := IntRangeBig(members[i])
		if !ok || PlantHoistedPastWord && (!lo.IsInt64() || !hi.IsInt64()) {
			return nil
		}
		m := App(Name("if"), App(Name("<="), intTerm(lo, e.Word), a), App(Name("<="), a, intTerm(hi, e.Word)), Bool(false))
		if cond == nil {
			cond = m
		} else {
			cond = App(Name("if"), m, Bool(true), cond)
		}
	}
	return cond
}

// intTerm is v in normal form, a literal or its numeral.
func intTerm(v *big.Int, w Word) *Term {
	if v.IsInt64() {
		return Int(v.Int64())
	}
	return Numeral(v, w)
}

// PlantHoistedPastWord drops a dropped value's range where an end is past int64, as before: f(x) with x ∈ -5..5 and
// f's n ∈ 0..2^64-1 read by nothing compiles, and its `ensure r <= n` proves x >= 0 (TestAnUnreadClaimIsOwedAtEverySize).
var PlantHoistedPastWord bool

// HoistedRange reads back a dropped value's range obligation, the where-mark
// hoistObligations made of (#req d p S a): its value a and S's ends, decided where the
// range would have been, on the IR's interval of a, as well as by the logic.
func HoistedRange(t *Term) (a *Term, lo, hi *big.Int, ok bool) {
	if !IsRequireWhere(t) || t.Kids[1].Kind != KStr || PlantHoistedRangeByLogic ||
		(!strings.Contains(t.Kids[1].Str, "'s parameter ") || !strings.HasSuffix(t.Kids[1].Str, ",")) &&
			(!strings.Contains(t.Kids[1].Str, "the claim ") || PlantHoistedClaimByLogic) {
		return nil, nil, nil, false
	}
	c := t.Kids[2]
	// an arm's is under the arm's condition, and holds where it holds without it
	for headIs(c, "if") && len(c.Kids) == 4 {
		if x := c.Kids[3]; x.Equal(Bool(true)) {
			c = c.Kids[2]
		} else if x := c.Kids[2]; x.Equal(Bool(true)) {
			c = c.Kids[3]
		} else {
			break
		}
	}
	if !headIs(c, "if") || len(c.Kids) != 4 || !headIs(c.Kids[1], "<=") || !headIs(c.Kids[2], "<=") {
		return nil, nil, nil, false
	}
	l, h := c.Kids[1], c.Kids[2]
	low, ok1 := closedBig(l.Kids[1])
	high, ok2 := closedBig(h.Kids[2])
	if !ok1 || !ok2 || !l.Kids[2].Equal(h.Kids[1]) {
		return nil, nil, nil, false
	}
	return h.Kids[1], low, high, true
}

// PlantTupleMarkDropped drops the marks of a tuple's components with a tuple nothing reads, as before: f('some(1000)) at a
// parameter nothing reads compiles (TestAClaimActsOnItsSetsComponents).
var PlantTupleMarkDropped bool

// PlantHoistedClaimByLogic decides a dropped value's own claim by the logic alone, as before: a lent record's component read by
// nothing is proven nowhere (TestAComponentsWriteIsItsOwn).
var PlantHoistedClaimByLogic bool

// PlantHoistedRangeByLogic decides a dropped value's range obligation by the logic alone:
// `ignore(os.WriteFile(…))` is then refused on windows, whose error is a loop's result
// (TestADroppedValuesRangeIsDecidedOnTheIR).
var PlantHoistedRangeByLogic bool

// ground says whether t is an application of operators to literals only.
func ground(t *Term) bool {
	switch t.Kind {
	case KInt, KBool:
		return true
	case KApp:
		if t.Kids[0].Kind != KName {
			return false
		}
		for _, k := range t.Kids[1:] {
			if !ground(k) {
				return false
			}
		}
		return true
	}
	return false
}

// containsRequire says whether t holds a range mark outside a λ.
func containsRequire(t *Term) bool {
	if t == nil || t.Kind != KApp {
		return false
	}
	if IsRequire(t) {
		return true
	}
	for _, k := range t.Kids {
		if containsRequire(k) {
			return true
		}
	}
	return false
}

// holdsClaim says whether t holds a binder's claim, made or still to be:
// the arguments whose obligations an unread binding must not take with it.
func holdsClaim(t *Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == KApp && len(t.Kids) > 1 && t.Kids[0].Kind == KName {
		switch {
		case t.Kids[0].Name == ClaimName,
			t.Kids[0].Name == RequireName && t.Kids[1].Kind == KStr && t.Kids[1].Str == ClaimDef:
			return true
		case typingClaim(t) && !PlantTypingClaimDropped:
			return true
		}
	}
	for _, k := range t.Kids {
		if holdsClaim(k) {
			return true
		}
	}
	return false
}

// PlantFillApplied reads a fill as a rule, as before: `array { 0 : _ ∈
// 0..15 }` read at an index the program computes fails to lower again
// (TestADroppedArgumentKeepsItsMarks).
var PlantFillApplied bool

// holdsMark says whether t holds an obligation mark outside a λ, a range mark
// (#req …) or a where-mark (#reqw …) other than a loop's invariant: what
// hoistObligations moves onto the body when t is dropped.
func holdsMark(t *Term) bool {
	if t == nil || t.Kind != KApp {
		return false
	}
	if IsRequire(t) || IsRequireWhere(t) && !IsInvariantMark(t) {
		return true
	}
	for _, k := range t.Kids {
		if holdsMark(k) {
			return true
		}
	}
	return false
}

// PlantDeadMarkDropped keeps only a binder's claim of an unread argument, as
// before: `array { 0 : k ∈ 0..15 }` read at 20 compiles to 0 again, and
// `fn g(x ∈ 0..15) { 0 }` accepts g(20) (TestADroppedArgumentKeepsItsMarks).
var PlantDeadMarkDropped bool

// PlantClaimEndsDropped drops a claim whose range has a term at an end, as
// before: `k ∈ 0..n = i` compiles again (TestEveryClaimIsDecidedWhereWritten).
var PlantClaimEndsDropped bool

// callsContract says whether t applies a name whose calls owe a contract: a
// definition's or a host's declared parameter ranges (Requires), or a `where`
// (Wheres), the obligations β marks at a call (ADR 0028).
func (e *Env) callsContract(t *Term) bool {
	if t == nil {
		return false
	}
	if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName {
		n := t.Kids[0].Name
		if _, ok := e.Requires[n]; ok {
			return true
		}
		if _, ok := e.Wheres[n]; ok {
			return true
		}
		if len(e.Sorts[n]) > 0 && !PlantSortClaimDropped {
			return true
		}
	}
	for _, k := range t.Kids {
		if e.callsContract(k) {
			return true
		}
	}
	return false // a λ's body is among its kids, its free names as written
}

// PlantDeadCallContractDropped drops an unread call's contract with its
// value, as before: `x = f(-1); 0` compiles again
// (TestAnUnreadCallOwesItsContract).
var PlantDeadCallContractDropped bool

// PlantDeadClaimDropped drops an unread binding's obligations with it, as
// before: `k ∈ 0..5 = n; 0` compiles again.
var PlantDeadClaimDropped bool

// claimSet is a binder's claim whose set is now canonical, (#claim-set "b" S e
// "spelling"): a constant range's mark, a range with a term at an end as its
// formula's where-mark, or e. Out of normalizeStep, so its frame stays small.
//
//go:noinline
func (e *Env) claimSet(t *Term, fuel *int) (*Term, error) {
	set, err := normalize(t.Kids[2], e, fuel)
	if err != nil {
		return nil, err
	}
	ty := TypeTerm(set)
	if _, _, isRange := IntRangeBig(ty); isRange {
		return normalize(&Term{Kind: KApp, Kids: []*Term{Name(RequireName), Str(ClaimDef), t.Kids[1], Str(ty), t.Kids[3]}}, e, fuel)
	}
	// A RANGE WHOSE ENDS ARE TERMS (the book's finding 80): x ∈ lo..hi is
	// the formula lo <= x && x <= hi, an obligation of its own as a
	// constant range's is, so it rides a where-mark on the value (as
	// residualRange's, emit/requires.go). Dropped, `k ∈ 0..n = i`
	// compiled and returned i.
	if lo, hi, ok := termEnds(set); ok && !PlantClaimEndsDropped {
		v, err := normalize(t.Kids[3], e, fuel)
		if err != nil {
			return nil, err
		}
		// THE CONDITION READS THE VALUES, not their marks: a mark is the
		// identity on its value and decided on its own, and in a
		// condition it is an opaque atom (residualRange). An end's own
		// marks move onto the value, so no obligation goes with them.
		pv := StripRequires(v)
		for _, end := range []*Term{lo, hi} {
			if end != nil {
				v = e.hoistObligations(end, v, fuel)
			}
		}
		var cond *Term
		if lo != nil {
			lo = StripRequires(lo)
			cond = App(Name("<="), lo, pv)
		}
		if hi != nil {
			hi = StripRequires(hi)
			c := App(Name("<="), pv, hi)
			if cond == nil {
				cond = c
			} else {
				cond = App(Name("if"), cond, c, Bool(false))
			}
		}
		if cond == nil {
			return v, nil
		}
		label := "the claim " + ShowName(t.Kids[1].Str) + " ∈ " + showEnds(lo, hi)
		if len(t.Kids) == 5 && t.Kids[4].Kind == KStr {
			label = "the claim " + ShowName(t.Kids[1].Str) + " ∈ " + t.Kids[4].Str
		}
		return e.reduceCondition(&Term{Kind: KApp, Kids: []*Term{Name(RequireWhereName), Str(label), cond, v}}, v, fuel), nil
	}
	return normalize(t.Kids[3], e, fuel)
}

// PlantSigAliasUnresolved leaves an imported name in a signature's formula as
// written: TestAWhereReadsAnImportedName must see the obligation undecided.
var PlantSigAliasUnresolved bool

// HoldsClaim says whether t holds a binder's claim, made or still to be: a
// top-level constant `half ∈ 0..cap = e` is one (ir.DecideConstantClaims).
func HoldsClaim(t *Term) bool { return holdsClaim(t) }

// SegmentArg is a C declaration's table parameters that segment arguments take to
// Variant (ADR 0132): one, or two, of one buffer where Same, the written one first
// (emit/segment.go).
type SegmentArg struct {
	Index   []int
	Same    bool
	Variant string
}

// segmentCalls rewrites each call F(…, b[lo:hi], …) of a C declaration with a
// segment variant to F#seg(…, b, lo, hi, …) (ADR 0132): the region passed by
// its projections, &b[lo] and hi − lo, and a borrowed buffer's segment the
// buffer itself borrowed, so the state translation threads b.
//
// segmentCall is the one rewrite, of a call whose head is op: kept out of
// normalizeStep, whose frame every reduction step stacks, so the slices it
// builds do not deepen the reducer's recursion (Ω must exhaust its fuel before
// the stack, TestDiagnosticsUnderABinderKeepTheirNames).
//
//go:noinline
func segmentCall(op *Term, args []*Term, sas []SegmentArg) (*Term, bool) {
	isSeg := func(i int) bool {
		if i >= len(args) {
			return false
		}
		a := args[i]
		return a.Kind == KApp && len(a.Kids) == 4 && a.Kids[0].Kind == KName && a.Kids[0].Name == SegmentName
	}
	// THE VARIANT AT THE MOST SEGMENTS the call writes, of one buffer first where
	// they are of one
	var best *SegmentArg
	for k := range sas {
		sa := &sas[k]
		ok := true
		for _, i := range sa.Index {
			ok = ok && isSeg(i)
		}
		if !ok || sa.Same && !args[sa.Index[0]].Kids[1].Equal(args[sa.Index[1]].Kids[1]) {
			continue
		}
		if best == nil || len(sa.Index) > len(best.Index) || len(sa.Index) == len(best.Index) && sa.Same && !best.Same {
			best = sa
		}
	}
	if best == nil {
		return nil, false
	}
	out := []*Term{Name(best.Variant)}
	for i, a := range args {
		restricted := false
		for _, k := range best.Index {
			restricted = restricted || i == k
		}
		switch {
		case !restricted:
			out = append(out, a)
		case best.Same && i != best.Index[0]:
			out = append(out, a.Kids[2:]...) // the one buffer is at the other's place
		default:
			out = append(out, a.Kids[1:]...)
		}
	}
	return &Term{Kind: KApp, Kids: out}, true
}

func segmentCalls(t *Term, segs map[string][]SegmentArg) *Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	kids := make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		kids[i] = segmentCalls(k, segs)
	}
	if op := kids[0]; op.Kind == KName && t.Kind == KApp {
		if v, ok := segmentCall(op, kids[1:], segs[op.Name]); ok {
			return v
		}
	}
	return &Term{Kind: t.Kind, Kids: kids, Name: t.Name, Int: t.Int, Dec: t.Dec, Str: t.Str, Params: t.Params, Index: t.Index, Depth: t.Depth}
}

// PlantSegmentsLate leaves a segment at a C call for the reducer, after the
// state translation: a borrowed buffer's segment then is not threaded
// (TestASegmentIsACArgument).
var PlantSegmentsLate bool

// PlantSumParamRefused refuses a sum at any definition's parameter, as before:
// TinyRetroPad's dialogs, which take the owner as an Option, are then refused
// (TestADefinitionTakesAnOption).
var PlantSumParamRefused bool

// hasBlock reports a block `module name { … }` among a file's forms.
func hasBlock(forms []Form, name string) bool {
	for _, f := range forms {
		if f.Kind == "module" && f.Name == name {
			return true
		}
	}
	return false
}

// PlantChildAbsolute names a library file's block absolutely, as before ADR
// 0166: `use holder/inner` then finds no module holder/inner, and a bare
// `use inner` works only after `use holder` read the file.
var PlantChildAbsolute bool

// PlantChildUnresolved never looks for a child in its parent's file: `use
// holder/inner` is then unresolved.
var PlantChildUnresolved bool

// PlantChildTwiceUnchecked admits a path that is both a file and a block: the
// one read first wins (TestAChildModuleIsABlockOfItsParent).
var PlantChildTwiceUnchecked bool

// PlantClaimsFieldName reads a parameter's field in a claim as a name of its own, `p.t`: no call proves it, and the body has a fact of nothing
// (TestAClaimReadsARecordsField).
var PlantClaimsFieldName bool

// PlantClaimsFieldStuck leaves a projection of a record written out in a mark's condition: a claim that reads a nested field is refused
// (TestAClaimReadsARecordsField).
var PlantClaimsFieldStuck bool

// PlantOpenEndUnbound refuses an open end of a set in a claim its caller assumes, `∃ j ∈ 0.. : r == j` (TestAClaimWithQuantifiersIsDecided).
var PlantOpenEndUnbound bool

// openEnd is an end of a set that has none there, a name of the logic's.
func openEnd(n string) bool { return (n == "+inf" || n == "-inf") && !PlantOpenEndUnbound }
