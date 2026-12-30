package core

import (
	"fmt"
	"math"
	"math/big"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// A PROGRAM AS THE LOADER GIVES IT TO THE EVALUATOR: its definitions, D's core terms (desugar.go), resolved against its modules
// and its target by LoadResolved, with `case`, `try` and `expect` expanded (pattern.go, sum.go) and the cells, slots and
// variadic and cell declarations recorded. The β/δ reducer that once ran here was deleted at step 5 (reducerdel-2026-12-06);
// a program is staged by the evaluator (eval/, spec/eval.md, ADR 0203). Resolution on core terms, after D, is the old front
// end's half the plan moves to the trees (oldway-2026-12-10, item 2).

type Program struct {
	// Logic are the definitions that are the logic's, by qualified name: "spec" or "lemma" (ADR 0062, 0145).
	Logic map[string]string
	// ForOthers are the members of a family the compiler made at texts, for a proof there to be a proof at every sort (eval/family.go): no theorem of the program, and one that is not proven is refused nowhere but where it is used.
	ForOthers map[string]bool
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
	// Every is given each name that nothing binds, and what refuses it, where a refused program is asked for every refusal (eval/others.go); nil, the first is the program's
	Every func(name string, err error)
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
	Rec     map[string]bool   // recursive definitions are never δ-reduced
	Logic   map[string]string // the logic's definitions, which may mention themselves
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
	// Formers are the target's functions of sets, a constructor each (ADR 0220 item 4), by name.
	Formers map[string]bool
	// UnfoldSet is a target's set name read as its definition, where a target
	// made this environment: zero(T) of a C type's record (ADR 0128).
	UnfoldSet func(string) string
	// InStructs are a host declaration's `_In_` struct parameters, by its name:
	// each argument, a record, passed as a reference to a fresh copy of its
	// encoding (llvm.md §6b, record.go's inStructArgs).
	InStructs func(name string) []InStruct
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

// SegmentName is the segment former, `(#segment b lo hi)`, J's `b[lo:hi]`:
// structural, a name a program cannot write.
const SegmentName = "#segment"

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

// IsSortClaim recognises a sort claim, (#in "S" a "i").
func IsSortClaim(t *Term) bool {
	return t != nil && t.Kind == KApp && len(t.Kids) == 4 && t.Kids[0].Kind == KName &&
		t.Kids[0].Name == SortClaimName && t.Kids[1].Kind == KStr && t.Kids[3].Kind == KStr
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
	SuchName    = "#such" // (#such S (fn (x) φ)), the set { x ∈ S : φ } as what a law is given
)

// ElemsName is THE SET OF A TABLE'S ELEMENTS, elems(t) = {t[k] : k ∈ 0..len(t) - 1}, t's image (j.md §2.4, ADR 0231): (#elems t) the set, and
// (#elems t e) e's membership. The logic's: in a computation a set has no representation.
const ElemsName = "#elems"

// AssertDef labels an assertion's mark, (#reqw AssertDef φ rest): φ decided at
// its point and assumed in rest (ADR 0145, spec/abstract.md §7).
const AssertDef = "an assertion"

// IsFormulaHead reports one of the logic's four formers.
func IsFormulaHead(n string) bool {
	return n == ForallName || n == ExistsName || n == ImpliesName || n == IffName || n == MemberName || n == ElemsName || n == SuchName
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

func NewProgram() *Program {
	return &Program{Logic: map[string]string{}, Defs: map[string]*Term{}, Sigs: map[string]*Sig{}, Sums: map[string]*Sum{}}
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
	Logic   map[string]string // its definitions that are the logic's, "spec" or "lemma"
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
	// private says a target module's member is the target's own (TargetTheory.Hides): a module the target did not
	// contribute may not name it
	private func(path, name string) bool
	// named is what the target says a bare name is in this module (TargetTheory.Named), nil in the root and where there is no target
	named func(name string, own bool) (string, error)
	// record, where set, collects each name resolve rewrites to another (CompareTreeResolution)
	record *[]string
	// made are the target's definitions that encode a host's declaration (Form.Made)
	made map[string]bool
	// trees are the definitions' declaration trees, by unqualified name, where the reader made them (Form.Tree)
	trees map[string]Expr
	// ofSet are the definitions that are the values of the module's sets (Form.OfSet), whose names a header may write
	ofSet map[string]bool
	// written are the claims written in each definition (claimno.go), by unqualified name
	written map[string][]Written
}

// writes keeps the claims a definition writes, in place of those of the one it takes the name of.
func (m *Module) writes(f Form) {
	if f.Claims == nil && m.written[f.Name] == nil {
		return
	}
	if m.written == nil {
		m.written = map[string][]Written{}
	}
	m.written[f.Name] = f.Claims
}

// qualify joins a module path to a local name. The root module has no path, so
// a program that never says `(module …)` behaves exactly as before.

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
	// Written are the claims each definition writes, by its name (claimno.go)
	Written map[string][]Written
	own     map[string]bool // which of those are the program's own modules'
}

// Library is whether a definition that writes claims is of a module the program uses, and not of its own.
func (r *Resolved) Library(q string) bool { return !r.own[q] }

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
						if slices.ContainsFunc(dt[path], func(g Form) bool { return g.Kind == "use" && g.Alias == f.Alias && g.Name == prev }) { // both the target's
							return nil, nil, nil, fmt.Errorf("module %s, which the program uses, binds %s to both %s and %s: in the target's file of it, give one of them a different alias, `use … as …`", path, ShowName(f.Alias), prev, f.Name)
						}
						return nil, nil, nil, fmt.Errorf("a target's `provides … %s { … }` binds %s to %s, "+
							"and the module binds it to %s", path, ShowName(f.Alias), f.Name, prev)
					}
					m.Uses[f.Alias] = f.Name
				case "def":
					trusted[qualify(path, f.Name)] = !f.Fragment || PlantFragmentIsTarget
					if _, dup := m.Defs[f.Name]; dup {
						overridden = append(overridden, qualify(path, f.Name))
					} else {
						if f.Made {
							if m.made == nil {
								m.made = map[string]bool{}
							}
							m.made[f.Name] = true
						}
						m.Order = append(m.Order, f.Name)
					}
					m.Defs[f.Name] = f.Term
					m.writes(f)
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
		for n, sum := range m.Sums {
			sum = m.payloadsNamed(sum)
			m.Sums[n] = sum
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

	// A HEADER'S SET IS NAMED BY `set` (spec/typevalues.md §1). A type in a
	// sig that names one of the program's values has no set to denote, and the
	// checker read it as an opaque type: refused at its first use, or printed as
	// an unknown host type (du-2026-10-14). Refused here, at the sig, by its own
	// name, with what names a set.
	for _, m := range mods {
		for n, sig := range m.Sigs {
			for _, ty := range sigTypes(sig) {
				if (LangSetName(ty) != "" || IsTypeFormer(ty)) && !PlantLangSetTaken { // the core's word of a set of the language's, `String`, an `inout` or a pair: a program's own function may have the name
					continue
				}
				if def, ok := m.definitionNamed(ty, byPath); ok {
					return nil, nil, nil, fmt.Errorf("%s: its header names %s, a value, as a set: a name for a set is defined `set %s = …`, and is its value too "+
						"(spec/typevalues.md §1)", ShowName(qualify(m.Path, n)), ShowName(def), ShowName(def[strings.LastIndexByte(def, '.')+1:]))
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
			// NOR IS A TABLE OF ONE, as a parameter or a result: to a caller of another language it is a table for the tags and one for each slot (the book's finding 363).
			ofOne := func(ty string) bool {
				el := ArrayElem(ty)
				if el == "" || !m.Exports[n] || PlantVariantTableCrosses {
					return false
				}
				if _, _, applied := Applied(el); applied {
					return true
				}
				inst, err := m.instance(q, el, byPath)
				return err == nil && inst != nil
			}
			for _, r := range append(slices.Clone(sig.Results), sig.Result) {
				if ofOne(r) {
					return nil, nil, nil, fmt.Errorf("%s answers %s, a table of a variant, and is an entry point: such a table crosses none yet. Inside the program a definition may answer one", ShowName(q), ShowSet(r))
				}
			}
			for _, pm := range sig.Params {
				if ofOne(pm.Type) {
					return nil, nil, nil, fmt.Errorf("%s's parameter %s ∈ %s is a table of a variant, and %s is an entry point: such a table crosses none yet. Inside the program a definition may take one",
						ShowName(q), ShowName(pm.Name), ShowSet(pm.Type), ShowName(q))
				}
				// a program's own variant, `set Light = 'red ∪ 'green`, is one as Option(T) is: the evaluator's unknown of it,
				// its tag and slots, made it a pair of integers no caller was given (the book's finding 307). PlantOwnSumParam
				// reads only an applied set as a variant, as before.
				_, _, applied := Applied(pm.Type)
				if !applied && !PlantOwnSumParam && m.Exports[n] {
					if inst, err := m.instance(q, pm.Type, byPath); err == nil && inst != nil {
						applied = true
					}
				}
				if applied && (m.Exports[n] || PlantSumParamRefused) {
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
				var whole []string
				places := map[string]string{} // a claim's component, by its place once flattened
				for j, r := range sig.Results {
					inst, err := m.instance(q, r, byPath)
					if err != nil {
						return nil, nil, nil, err
					}
					places[ResultComponent(j)] = ResultComponent(len(flat))
					if inst != nil && !PlantVariantResultFlat { // a claim on a variant is on the value, whose tag and slots are its parts
						places[ResultComponent(j)] = ResultWhole(j)
					}
					if inst == nil {
						whole = append(whole, r)
						flat = append(flat, r)
						tags = append(tags, nil)
						continue
					}
					changed = true
					whole = append(whole, inst.key)
					flat = append(append(flat, "int"), inst.slots...)
					tags = append(append(tags, inst.sum.TagSet(inst.key)), make([]*TagSet, len(inst.slots))...)
				}
				if changed {
					sig.Results, sig.Tags, sig.Whole = flat, tags, whole
					sig.Ensures = renameFree(sig.Ensures, places)
					said := map[string]string{} // and what a refusal says of each
					for k, n := range sig.Said {
						if to, ok := places[k]; ok {
							k = to
						}
						said[k] = n
					}
					sig.Said = said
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
			sig.Whole = []string{inst.key}
		}
	}

	// A HOST SET WRITTEN THROUGH ITS IMPORT is the set of the module the alias
	// names, `strings.Replacer` ↦ `go/strings.Replacer`: ρ_m for a set atom, as
	// for a term (spec/typevalues.md §1a, ADR 0073). After the step above,
	// which resolved a variant crossing a boundary into its tag and slots.
	for _, m := range mods {
		for _, sig := range m.Sigs {
			// a header's set as a binder's is (claimSet): the module's own variant by its path, or `pub fn code(l ∈ Light)` beside `pub set Light` was no set once another file used it (finding 335)
			res := m.claimSet
			if PlantHeaderSetUnqualified {
				res = m.resolveSetAliases
			}
			sig.Result = res(sig.Result)
			sig.Takes = res(sig.Takes)
			for i := range sig.Results {
				sig.Results[i] = res(sig.Results[i])
			}
			for i := range sig.Whole {
				sig.Whole[i] = res(sig.Whole[i])
			}
			for i := range sig.Params {
				sig.Params[i].Type = res(sig.Params[i].Type)
				if a := sig.Params[i].Arrow; a != nil && !PlantHeaderSetUnqualified {
					sig.Params[i].Arrow = m.ownSets(a)
				}
			}
		}
	}

	if err := wellFounded(sums); err != nil {
		return nil, nil, nil, err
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
			// (a host's operation so named, a page's Cache.keys, is no definition of the program's: it is reached by its module, and inside it the bare name is the language's, resolveName)
			if LanguageSignature[n] && (!m.made[n] || PlantMadeRedefines) && !(PlantLiteralsDefinable && (n == "true" || n == "false")) {
				if n == "map" {
					return nil, nil, nil, fmt.Errorf("%s defines map, which is the language's own: `map(cap)` makes an empty map. A function of each entry of a table t is a rule, "+
						"`array { f(t[i]) : i ∈ 0..len(t)-1 }`, and a step of a fold is `mapping`; choose another name", modLabel(m.Path))
				}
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
	endOrder, endDefs := endingSum().Defs(EndingType)
	for _, n := range endOrder {
		p.Defs[EndingOf(n)] = endDefs[n]
		p.Order = append(p.Order, EndingOf(n))
	}
	// THE PROGRAM'S SIGNATURE AND THE TARGET'S REALIZATION ARE KEPT APART (ADR 0161).
	for _, m := range mods {
		m.keepApart(th)
	}
	for _, m := range mods {
		for _, n := range m.Order {
			body, err := m.resolve(m.Defs[n], map[string]bool{}, mods)
			if err != nil {
				// A REFUSAL SAYS WHERE (frontend-research): the definition's tree, resolved by the same rule, refuses at a node
				// that has its line
				if line := m.refusalLine(n, err, mods); line > 0 {
					return nil, nil, nil, fmt.Errorf("%s, line %d: %w", qualify(m.Path, n), line, err)
				}
				return nil, nil, nil, fmt.Errorf("%s: %w", qualify(m.Path, n), err)
			}
			if CompareTreeResolution {
				m.compareTree(n, mods)
			}
			markModule(body, m.Path)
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
			if k := m.Logic[n]; k != "" {
				p.Logic[q] = k
			}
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
	written, own := map[string][]Written{}, map[string]bool{}
	for _, m := range mods {
		for n, ws := range m.written {
			written[m.qualified(n)] = ws
			if entryPaths[m.Path] {
				own[m.qualified(n)] = true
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
	return p, terms, &Resolved{Variadic: variadic, Cells: cells, Borrows: borrows, Callbacks: cbs, Segments: segs, trusted: trusted, spread: spread, Written: written, own: own}, nil
}

// LogicsOwn marks what is the logic's of a program's definitions, once the target says which names are its own (ADR 0268 item 1).
//
// A DEFINITION THAT CALLS ITSELF is: its value is its equation's, a symbol of claims, and it is never run. A run of one is refused where it is called
// (eval/call.go), and an entry point is run, so it is refused as recursive (ADR 0014).
//
// ONE WRITTEN AS A THEOREM IS, unless its steps have an effect: it answers nothing and concludes something, and where it does something too it runs where it is
// called.
func (e *Env) LogicsOwn(p *Program, named func(string) []string) error {
	entry := map[string]bool{}
	for _, q := range p.Exports {
		entry[q] = true
	}
	for _, q := range p.Order {
		sig := p.Sigs[q]
		if p.Logic[q] != "" || sig == nil || entry[q] || e.Prim[q] || PlantSelfCallRefused || !statesItsSets(sig, named) || !namesIt(p.Defs[q], q) || PartsOnly(q, p.Defs[q]) {
			continue
		}
		if sig.Written != nil && !sig.Laws && !sig.OfSets || sig.Ensures != nil && !sig.InSet {
			return fmt.Errorf("%s calls itself, so it is a function of the logic, which has a value at every element of its sets: it takes no `where` or `ensure`, "+
				"and what is true of it past the set of its values is a theorem's to say, `fn L(…) () ensure φ { steps }` (ADR 0268)", ShowName(q))
		}
		p.Logic[q] = "spec"
	}
	var acts func(t *Term, seen map[string]bool) bool
	acts = func(t *Term, seen map[string]bool) bool {
		if t == nil {
			return false
		}
		if t.Kind == KName {
			switch {
			case e.Prim[t.Name]:
				return !e.Pure[t.Name]
			case seen[t.Name] || e.Defs[t.Name] == nil:
				return false
			}
			seen[t.Name] = true
			return acts(e.Defs[t.Name], seen)
		}
		for i, k := range t.Kids {
			if i == 2 && IsRequireWhere(t) { // a claim is never run
				continue
			}
			if acts(k, seen) {
				return true
			}
		}
		return false
	}
	for n, k := range e.Logic {
		if k == "lemma" && !PlantEffectInAProof && acts(e.Defs[n], map[string]bool{n: true}) {
			delete(e.Logic, n)
		}
	}
	return nil
}

// PlantLogicOfOneSet leaves a theorem and a function of the logic that are given a set definitions as others, which run (TestALawIsOfEachSet).
var PlantLogicOfOneSet bool

// PlantSelfCallRefused refuses a definition that calls itself wherever it is, as before ADR 0268 (TestAProofIsAFunction).
var PlantSelfCallRefused bool

// PlantEffectInAProof takes a theorem whose steps have an effect for a proof, which is never run (TestALemmaEndsAndDoesNothing).
var PlantEffectInAProof bool

// PlantLogicFirstOrder leaves a definition that calls itself and takes a function no function of the logic, as before ADR 0299 (TestAFoldHasItsLaws).
var PlantLogicFirstOrder bool

func statesItsSets(sig *Sig, named func(string) []string) bool {
	if sig.Unstated || sig.Result == "" || sig.Result == "any" || sig.Result == UnitType {
		return false
	}
	var at []int
	if !PlantLogicOfOneSet {
		at = FamilyAt(sig, named)
	}
	for i, q := range sig.Params {
		if q.Arrow == nil && (q.Type == "" || q.Type == "any") && !slices.Contains(at, i) || q.Arrow != nil && PlantLogicFirstOrder {
			return false
		}
	}
	return true
}

// namesIt is whether t names q.
func namesIt(t *Term, q string) bool {
	if t == nil {
		return false
	}
	if t.Kind == KName && t.Name == q {
		return true
	}
	return slices.ContainsFunc(called(t), func(k *Term) bool { return namesIt(k, q) })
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

// SpreadName is the form that passes a table as a variadic call's list, Go's
// `xs...` (spec/variadic.md).
const SpreadName = "spread"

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
// The names of four of the language's operations, which J writes `++`, `m[k] := v`, `var b := array {…}` and `array { e : k ∈ … }`, so that a program may define their plain names (ADR 0296):
// D writes them bare, and `#` begins no name of a program's.
const (
	ConcatName = "#concat"
	InsertName = "#insert"
	BuildName  = "#build"
	TableName  = "#table"
)

// PlantOperatorBare has the reader write `++` under the plain name, which a program may define (TestAProgramDefinesTheFiveNames).
var PlantOperatorBare = false

var LanguageSignature = map[string]bool{
	// the Boolean literals (ADR 0017): a term kind of their own, so a
	// definition of `true` is read by nothing, accepted and ignored (book
	// finding 20)
	"true": true, "false": true,
	// control and binding (ADR 0015, 0017). Not `and`, `or`, `not` or `cond`
	// (ADR 0160): J writes the connectives `&&`, `||` and `!`, which D makes
	// `if`, so no reader or expansion emits the names, nothing gives them a
	// meaning, and a program may define them as any fresh name
	"if": true, "loop": true,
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
	"array": true, TableName: true, "len": true, "alloc": true, BuildName: true, "set": true,
	"map": true, "build-map": true, InsertName: true, "keys": true,
	// strings (string-operations.md)
	ConcatName: true, "string-of": true, "nulfree": true, "ascii": true,
	// valid UTF-8 and its inclusion into Σ* (ADR 0112, strings.md §11)
	"utf8-valid": true, "utf8-decode": true, "utf8-encode": true,
	// a range on a term, the discard, and the crash `expect` expands into
	AscribeName: true, IgnoreName: true, "abandon": true, TypingName: true,
	// a notation's application, run while compiling (ADR 0251)
	NotationName: true, WrittenName: true,
	// the least and greatest elements of a range, static (ADR 0084's build)
	"inf": true, "sup": true,
}

// langSums are `lang`'s variant types, by key. The key of a `lang` declaration
// is its bare name, qualify("", name), which is why the main module — also
// unqualified — may not declare one.
var langSums = map[string]*Sum{"option": OptionSum(), EndingType: endingSum()}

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
		case "logic":
			if cur.Logic == nil {
				cur.Logic = map[string]string{}
			}
			for _, n := range f.Names {
				cur.Logic[n] = f.Name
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
			if f.OfSet {
				if cur.ofSet == nil {
					cur.ofSet = map[string]bool{}
				}
				cur.ofSet[f.Name] = true
			}
			if f.Tree != nil {
				if cur.trees == nil {
					cur.trees = map[string]Expr{}
				}
				cur.trees[f.Name] = f.Tree
			}
			cur.writes(f)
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
					return nil, nil, fmt.Errorf("%s is a constructor of two sets of one module, %s and another: a tag is of one set, so "+
						"name one of them apart, or declare the sets in two modules (ADR 0196)", ShowName(qualify(cur.Path, n)), SetJName(f.Name))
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
		r, err := m.resolveName(t, bound, mods)
		if err == nil && m.record != nil && r.Kind == KName && r.Name != t.Name {
			*m.record = append(*m.record, r.Name)
		}
		if err == nil && r != t && r.Line == 0 { // a fresh name, its line the one it resolves (D's attribute, copied)
			r.Line = t.Line
		}
		return r, err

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
		f := Fn(t.Params, b)
		f.Line = t.Line
		return f, nil
	}

	if IsWritten(t) {
		return m.resolveWritten(t, bound, mods)
	}
	kids := make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		r, err := m.resolve(k, bound, mods)
		if err != nil {
			return nil, err
		}
		kids[i] = r
	}
	if i := claimSetAt(t); i > 0 && !PlantBinderAliasUnresolved {
		kids[i] = Str(m.claimSet(kids[i].Str))
	}
	if IsMember(t) { // its set, and each separation's (lift.go)
		for i := 1; i < len(kids); i += 2 {
			if kids[i].Kind == KStr {
				kids[i] = Str(m.claimSet(kids[i].Str))
			}
		}
	}
	return &Term{Kind: KApp, Kids: kids, Line: t.Line}, nil
}

// PlantRoundedAtNoSet leaves the set of a rounding as the file or the definition names it (TestAnArmOfNumbersWithAPoint, TestARoundingOntoATargetsSet).
var PlantRoundedAtNoSet bool

// claimSetAt is the kid of a claim's mark in a body that is its set's spelling, 0 for any other term.
func claimSetAt(t *Term) int {
	at := 0
	if t.Kids[0].Kind == KName {
		switch t.Kids[0].Name {
		case AscribeName, SortClaimName, SetOfName:
			at = 1
		case RoundName: // the set rounded onto: `round(S, x)`, S a set the definition is given, and `round(g.F32, e)` where the file says `use glsl as g`
			if !PlantRoundedAtNoSet {
				at = 1
			}
		case RequireName:
			at = 3
		}
	}
	if at == 0 || at >= len(t.Kids) || t.Kids[at].Kind != KStr {
		return 0
	}
	return at
}

// claimSet is ρ_m on a binder's set, `r ∈ windef.RECT = e`, as a header's is resolved: a host set or a variant through its import, and the
// module's own variant, by its path. A body's were left as written, so a claim of one was read by nobody (specj-2026-12-12).
func (m *Module) claimSet(ty string) string {
	if m.Path != "" && len(m.Sums) > 0 {
		var b strings.Builder
		start := 0
		for i := 0; i <= len(ty); i++ {
			if i == len(ty) || strings.IndexByte(" (),", ty[i]) >= 0 {
				w := ty[start:i]
				if s, ok := m.Sums[w]; ok {
					w = sumKey(m.Path, s)
				} else if m.Sums[w+SetsSuffix] != nil { // named by an address
					w = qualify(m.Path, w)
				}
				b.WriteString(w)
				if i < len(ty) {
					b.WriteByte(ty[i])
				}
				start = i + 1
			}
		}
		ty = b.String()
	}
	return m.resolveSetAliases(ty)
}

// payloadsNamed is a variant with what its constructors carry named as a header's sets are, through the module's imports: `set R = 'a(bytes.Reader) ∪ 'b`
// at a parameter was refused, "names bytes.Reader, which is no set" (fixes-2026-12-24).
func (m *Module) payloadsNamed(s *Sum) *Sum {
	if PlantPayloadAliasRaw {
		return s
	}
	out := *s
	out.Variants = append([]Variant(nil), s.Variants...)
	for i, v := range out.Variants {
		if v.Payload != "" && !slices.Contains(s.Params, v.Payload) {
			out.Variants[i].Payload = m.claimSet(v.Payload)
		}
	}
	out.Instance = nil
	for _, t := range s.Instance {
		out.Instance = append(out.Instance, m.claimSet(t))
	}
	return &out
}

// PlantPayloadAliasRaw leaves a constructor's payload as it is written (TestAVariantCarriesAnImportedSet).
var PlantPayloadAliasRaw bool

// ownSets is an arrow with the module's own variants by their path, as a header's are.
func (m *Module) ownSets(t *Term) *Term {
	if t == nil || len(m.Sums) == 0 || m.Path == "" {
		return t
	}
	if t.Kind == KName {
		if s, ok := m.Sums[t.Name]; ok {
			u := *t
			u.Name = sumKey(m.Path, s)
			return &u
		}
		return t
	}
	if len(t.Kids) == 0 {
		return t
	}
	u := *t
	u.Kids = make([]*Term, len(t.Kids))
	for i, k := range t.Kids {
		u.Kids[i] = m.ownSets(k)
	}
	return &u
}

// PlantHeaderSetUnqualified leaves a module's own variant in a header as it is written (TestAModulesHeaderNamesItsOwnVariant).
var PlantHeaderSetUnqualified bool

// PlantBinderAliasUnresolved leaves a binder's set as it is written (TestABindersSetIsOwed).
var PlantBinderAliasUnresolved bool

// PlantMadeRedefines refuses a module of a host's whole where one of its operations is named as a word of the language is and answers an Option, as before (TestAHostsOperationNamedAsAWord).
var PlantMadeRedefines bool

// projected is r.l₁.….lₙ.
func projected(r *Term, labels string) *Term {
	for _, l := range strings.Split(labels, ".") {
		r = &Term{Kind: KApp, Kids: []*Term{Name(GetName), Str(l), r}}
	}
	return r
}

// PlantConstantNotProjected reads `r.l` of a module's own constant r as an import's, as it was (TestAConstantsFieldIsRead).
var PlantConstantNotProjected bool

// resolveName is resolve's rule for one name t, bound the names an enclosing binder binds: the term and the tree resolve
// by it alike (frontend-research step 3), so it is stated once.
func (m *Module) resolveName(t *Term, bound map[string]bool, mods []*Module) (*Term, error) {
	if bound[t.Name] {
		return t, nil
	}
	// A RANGE IS A STATIC VALUE (spec/typevalues.md §1): it may be an
	// argument, consumed by staging, `inf` and `sup` (ADR 0084's build:
	// lib/bytes' codec). Law S refuses one a residual still holds (staged).
	if t.Name == ".." {
		return t, nil
	}
	if strings.HasPrefix(t.Name, ObjectPrefix) { // a target's own word at an interface, resolved already (maker.go)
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
		if bound[alias] && !PlantProjectionAsImport && !(strings.HasPrefix(rest, "'") && !PlantTagIsALabel) { // no label is a tag: `result.'ok` in a claim is the module's
			return projected(Name(alias), rest), nil
		}
		// A qualified name in SOURCE always names an import. Letting this fall through silently made `(use …)` a no-op whenever the alias
		// happened to equal the module path — `io.print-line` resolved to itself and worked with no import at all, which is precisely the
		// "meaning depends on what is in scope" that qualified imports exist to prevent (modules.md §3).
		path, _, ok := m.through(t.Name)
		// A MODULE'S OWN CONSTANT IS BOUND TOO, by the module: r.l of it is its projection, where no import has the name; and so is a.r.l, of a constant r of the module a
		if _, own := m.Defs[alias]; !ok && own && !strings.HasPrefix(rest, "'") && !PlantConstantNotProjected {
			r, err := m.resolveName(Name(alias), bound, mods)
			if err != nil {
				return nil, err
			}
			return projected(r, rest), nil
		}
		if !ok {
			return nil, notImported(t.Name)
		}
		if head, labels, more := strings.Cut(rest, "."); more && !PlantConstantNotProjected {
			i := slices.IndexFunc(mods, func(o *Module) bool { return o.Path == path })
			if i >= 0 && mods[i].Defs[head] != nil && mods[i].Defs[rest] == nil {
				r, err := m.resolveName(Name(alias+"."+head), bound, mods)
				if err != nil {
					return nil, err
				}
				return projected(r, labels), nil
			}
		}
		if err := checkExported(mods, path, rest); err != nil {
			return nil, err
		}
		// A TARGET MODULE'S INTERFACE IS WHAT IT MARKS `pub` (ADR 0078): its other members are the target's own
		if m.private != nil && m.private(path, rest) {
			return nil, fmt.Errorf("module %s defines %s and does not make it `pub`: a declaration is private "+
				"to its module unless marked `pub` (ADR 0078); this one is the target's own", path, ShowName(rest))
		}
		if i := slices.IndexFunc(mods, func(o *Module) bool { return o.Path == path }); i >= 0 && mods[i].Defs[rest] == nil && mods[i].Sums[rest] != nil && !PlantVariantNoValue {
			return Name(SetMark + m.claimSet(t.Name)), nil
		}
		return Name(qualify(path, rest)), nil
	}
	_, own := m.Defs[t.Name]
	own = own && !(m.made[t.Name] && LanguageSignature[t.Name])
	// A MODULE'S OWN HOST OPERATION IS IN SCOPE INSIDE IT (ADR 0021: a module is one theory, its symbols its
	// definitions' and its declarations' alike): a target's definition names its sibling FindClose bare
	if m.named != nil && (own || !PlantOwnHostUnbound) {
		if q, err := m.named(t.Name, own); err != nil {
			return nil, err
		} else if q != "" {
			return Name(q), nil
		}
	} else if own {
		return Name(m.qualified(t.Name)), nil
	}
	if m.hidden != nil && m.hidden(t.Name) {
		// the same refusal on a target that holds the name and on one that
		// does not: R_T is not in the program's signature, so to the program
		// the two are one case
		return nil, fmt.Errorf("%s is not bound — it is not a parameter, not a definition, "+
			"and not a primitive on this target", ShowName(t.Name))
	}
	if t.Name == "elems" { // the set of a table's elements, where nothing else has the name
		return Name(ElemsName), nil
	}
	if w := processWords[t.Name]; w != "" { // the language's, where nothing nearer has the name (process.go)
		u := *t
		u.Name = w
		return &u, nil
	}
	if m.Sums[t.Name] != nil && !PlantVariantNoValue { // a variant's name is the set it is (family.go)
		return Name(SetMark + m.claimSet(t.Name)), nil
	}
	return t, nil // a primitive, or free
}

// PlantVariantNoValue leaves a variant's name nothing in a term, as before (TestAHeaderNamesASetItIsGiven).
var PlantVariantNoValue bool

// PlantLangSetUnbound refuses a language's set named in a term (TestALanguagesSetIsAStaticArgument).
var PlantLangSetUnbound bool

// PlantOwnHostUnbound leaves a module's own host operation unbound inside it, as before: a target's definition could not
// name its sibling declaration bare (TestATargetsDefinitionNamesItsSiblingBare).
var PlantOwnHostUnbound bool

// constructor is ρ_m on a constructor's spelling — the rule `resolve` applies to
// every other name, applied to a `case` pattern (sumRef). `c` is looked up in
// m's own declarations, `alias.c` in the module the alias imports, and nothing
// else is in scope: a constructor another module declares is reachable only
// through a `use`, exactly as a function it defines is.
func (m *Module) constructor(sp string, byPath map[string]*Module, mods []*Module) (ctorRef, error) {
	sp = TagWord(sp)
	owner, local, err := m.scope(sp, byPath)
	if err == nil && owner != m {
		err = checkExported(mods, owner.Path, TagSym(local))
	}
	if err != nil {
		return ctorRef{}, err
	}
	for _, s := range owner.Sums {
		if s.has(local) {
			return ctorRef{ref: sumRef{key: sumKey(owner.Path, s), sum: s},
				local: local, tag: TagSym(sp) + "#tag"}, nil
		}
	}
	if owner == m {
		for k, s := range langSums {
			if s.has(sp) {
				return ctorRef{ref: sumRef{key: k, sum: s}, local: sp, tag: TagSym(sp) + "#tag"}, nil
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
		return nil, fmt.Errorf("%s: its header says %s, which is a function of %d set%s: write %s(%s) with %s (spec/data.md §5.5.3)",
			ShowName(q), SetJName(head), len(ref.sum.Params), plural(len(ref.sum.Params), "", "s"), SetJName(head),
			strings.Join(ref.sum.Params, ", "), plural(len(ref.sum.Params), "its set", "its sets"))
	case len(args) != len(ref.sum.Params):
		return nil, fmt.Errorf("%s: its header says %s, and %s is a function of %d set%s, not %d (spec/data.md §5.5.3)",
			ShowName(q), ShowSet(ty), ref.key, len(ref.sum.Params), plural(len(ref.sum.Params), "", "s"), len(args))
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

// PlantLangSetTaken has a definition named by the core's word of a set take the language's: a module with `fn string` could not say String in a header.
var PlantLangSetTaken bool

// definitionNamed reports whether a name written in one of m's signatures as a
// type resolves to a definition of the program, m's own or, through a `use`, an
// imported module's, and that definition's qualified name. A name ρ_m cannot
// resolve is not this rule's to judge.
func (m *Module) definitionNamed(sp string, byPath map[string]*Module) (string, bool) {
	owner, local, err := m.scope(sp, byPath)
	if err != nil || owner == nil {
		return "", false
	}
	if _, ok := owner.Defs[local]; ok && !owner.ofSet[local] {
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

// through is `a.x` read by m's `use` whose alias is a: the module's path and x, ok false where a imports nothing.
func (m *Module) through(n string) (path, x string, ok bool) {
	a, x, dotted := strings.Cut(n, ".")
	path, ok = m.Uses[a]
	return path, x, ok && dotted // the claim's `result` is no import's, where the module says `use result`
}

func notImported(n string) error {
	a, _, _ := strings.Cut(n, ".")
	return fmt.Errorf("%s is not imported: add `use %s` or `use PATH as %s`", ShowName(a), a, ShowName(a))
}

// scope is the half of ρ_m every namespace shares: a spelling names a member of
// m itself, or `alias.x` a member of the module the alias imports.
func (m *Module) scope(sp string, byPath map[string]*Module) (*Module, string, error) {
	if !strings.Contains(sp, ".") {
		return m, sp, nil
	}
	path, local, ok := m.through(sp)
	if !ok {
		return nil, "", notImported(sp)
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
		// A SPEC OR A LEMMA MAY MENTION ITSELF (ADR 0145 L3): it is never unfolded by δ, and each mention is owed at a smaller argument
		// (eval/lemma.go). Through another definition it may not.
		if e.Logic[name] != "" {
			if e.reachesThroughAnother(name) {
				e.Rec[name] = true
			}
			continue
		}
		if e.Prim[name] {
			// The target provides this name natively, so δ never unfolds the
			// definition and its cycle is unreachable — ADR 0002's "compiling
			// up". Marking it recursive would reject a program that builds.
			continue
		}
		if PartsOnly(name, e.Defs[name]) && !e.reachesThroughAnother(name) {
			continue // at a part of its set alone (setcase.go)
		}
		seen := map[string]bool{}
		if e.reaches(name, name, seen) {
			e.Rec[name] = true
		}
	}
}

// reachesThroughAnother is whether name's body leads back to it other than by its own mentions of itself.
func (e *Env) reachesThroughAnother(name string) bool {
	found := false
	var walk func(t *Term)
	walk = func(t *Term) {
		if t.Kind == KName && t.Name != name && e.Defs[t.Name] != nil && !e.Prim[t.Name] && e.reaches(t.Name, name, map[string]bool{}) {
			found = true
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(e.Defs[name])
	return found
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
		for _, k := range called(t) {
			if walk(k) {
				return true
			}
		}
		return false
	}
	return walk(body)
}

// called is the parts of t a run of it computes. `start(f(x…))` computes x… and does not call f: what is begun is its own process, a function of the program and never unfolded,
// so a definition may begin another of itself, `fn down(n) { … start(down(n - 1)) … }`, and δ meets no cycle there (ADR 0014, 0276).
func called(t *Term) []*Term {
	if c := begun(t); c != nil && !PlantBegunIsCalled {
		if c.Kids[0].Kind == KName {
			return c.Kids[1:]
		}
	}
	if IsWritten(t) && !PlantWrittenAllAsked { // a word of a text is no call, `fn m() { unit { m } }`; one that is asked for is met by the evaluator (eval/written.go)
		return nil
	}
	return t.Kids
}

// begun is the call a `start` is given, nil where t is no start of one.
func begun(t *Term) *Term {
	if t.Kind != KApp || len(t.Kids) != 2 || t.Kids[0].Kind != KName || t.Kids[0].Name != StartName || t.Kids[1].Kind != KApp {
		return nil
	}
	return t.Kids[1]
}

// PlantBegunIsCalled takes what a process begins for what it calls, so a definition that begins another of itself is recursion (TestAProcessBeginsAnotherOfItself).
var PlantBegunIsCalled bool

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
		// A NOTATION'S APPLICATION IS A VALUE (ADR 0251): it is computed while compiling, by a run that refuses every host call,
		// so unfolding it repeats no effect
		if op.Kind == KName && op.Name == NotationName {
			// but what its text writes of the program is run with it (ADR 0304)
			if call := t.Args()[len(t.Args())-1]; call.Kind == KApp && len(call.Kids) > 0 {
				if of := call.Kids[len(call.Kids)-1]; of.Kind == KFn && IsWritten(of.Body()) {
					t, op = call, call.Op()
				}
			}
			if op.Name == NotationName {
				return true
			}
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

func head(t *Term) string {
	for t.Kind == KApp {
		t = t.Op()
	}
	return t.String()
}

// VersionPrefix begins the name of a version the state translation binds
// (core/cell.go): a store's new table, or a borrow's handed-back buffer.
const VersionPrefix = "#v"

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
		return &Term{Kind: KFn, Line: t.Line, Params: t.Params, Kids: []*Term{substAt(t.Kids[0], m, depth+1)}}
	case KApp:
		kids := make([]*Term, len(t.Kids))
		for i, k := range t.Kids {
			kids[i] = substAt(k, m, depth)
		}
		return &Term{Kind: KApp, Kids: kids, Line: t.Line}
	}
	return t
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

// setFormer says a name is a function of sets: a target's own, or one of the language's that make a value a call may be of.
func (e *Env) setFormer(n string) bool {
	return !PlantSetsNamedOnly && e.Defs[n] == nil && !e.Prim[n] && (e.Formers[n] || SetFormer(n))
}

// SetFormer is one of the language's functions of sets, as J writes it.
func SetFormer(n string) bool {
	return n == "Array" || n == "Option" || n == "Map" || (n == DecSetName || n == FixedSetName) && !PlantGridNoArgument
}

// PlantGridNoArgument takes a grid for no set at a call, `f(D(2, 0..9), x)`, as before (TestAnArmOfNumbersWithAPoint).
var PlantGridNoArgument bool

// PlantSetsNamedOnly applies a declaration over sets to one with a name alone, as before (TestGosChannels, TestAnOutCellOfAFormersSet).
var PlantSetsNamedOnly bool

// PlantClaimAsksTheHost has a name of the language bound by the target alone, a claim's with the program's, as before (TestAClaimNeedsNoRealization).
var PlantClaimAsksTheHost bool

func (e *Env) unbound(name string, err error) error {
	if e.Every == nil {
		return err
	}
	e.Every(name, err)
	return nil
}

func (e *Env) scope(t *Term, bound map[string]bool, where string) error {
	if IsWritten(t) && !PlantWrittenAllAsked { // most words of a notation's text are its own, and one it asks for is asked where it is (written.go)
		return nil
	}
	// zero(T)'S ARGUMENT IS A SET, a static value the reducer reads by its name
	// (a target's C type included, record.go), not a term whose names are bound.
	if t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == ZeroName &&
		e.Defs[ZeroName] == nil && !bound[ZeroName] {
		return nil
	}
	if t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && IsOut(t.Kids[0].Name) {
		return e.scope(t.Kids[1], bound, where)
	}
	if t.Kind == KApp && t.Kids[0].Kind == KName && e.setFormer(t.Kids[0].Name) && !bound[t.Kids[0].Name] { // a set made of sets, where a declaration over sets is applied to one
		for _, k := range t.Kids[1:] {
			if err := e.scope(k, bound, where); err != nil {
				return err
			}
		}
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
			t.Name == ".." || t.Name == AdoptName || t.Name == SetOfName || t.Name == IncludedName || caseOnSet[t.Name] || t.Name == NatSet || strings.HasPrefix(t.Name, SetMark) ||
			openEnd(t.Name) || // of a claim's set, carried to its caller
			t.Name == RecName || t.Name == RecSetName || t.Name == GetName || t.Name == WithName ||
			t.Name == SGetName || t.Name == SSetName || t.Name == SAddrName || t.Name == SRefName || t.Name == DerefPName || t.Name == SetRefName ||
			processNames[t.Name] ||
			t.Name == CbFnName || t.Name == QedName || t.Name == RemoveName || IsFormulaHead(t.Name) || t.Name == NotationName || t.Name == WrittenName {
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
		// A NAME OF Σ_L IS BOUND BY THE LANGUAGE, whatever the target has: what it means is the logic's, and a claim reads that and is never printed (ADR 0049). Whether the target
		// has a realization is the covering's question, asked where the operation is computed (eval's prim). `invariant s <= i` was refused on a target that realizes no `<=`. PlantClaimAsksTheHost.
		if LanguageSignature[t.Name] && !PlantClaimAsksTheHost {
			return nil
		}
		// A LANGUAGE'S SET IN A TERM IS THAT SET (spec/typevalues.md §1–2, ADR 0063): `F64` and `Bool` name the target's types
		// `f64` and `bool`, static values in one namespace, so `go.as(json.Token, F64)` applies a function from sets to one; J
		// spells a set by the convention where one is written, and in a term the name was refused here (golibtoken-2026-12-09).
		// PlantLangSetUnbound refuses it again.
		if w := LangSetWord(t.Name); w != "" && e.Sets[w] && !PlantLangSetUnbound {
			return nil
		}
		// at the name's line, D's attribute (set-aside-2026-12-10 §2)
		if t.Line > 0 {
			where = fmt.Sprintf("%s, %s", where, Where(t.Line, where))
		}
		if TagWord(t.Name) != t.Name {
			return e.unbound(t.Name, fmt.Errorf("%s: %s is no constructor of a set in scope: declare it, set S = %s ∪ …, or name the module it is of, "+
				"alias.%s (ADR 0059)", where, ShowName(t.Name), ShowName(t.Name), ShowName(t.Name[strings.LastIndexByte(t.Name, '.')+1:])))
		}
		return e.unbound(t.Name, fmt.Errorf("%s: %s is not bound — it is not a parameter, not a definition, "+
			"and not a primitive on this target%s", where, ShowName(t.Name), e.importHint(t.Name)))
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

// PlantHintPrimsOnly says a module the target provides by definitions alone is none (TestAModuleOfDefinitionsIsProvided).
var PlantHintPrimsOnly bool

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
	// A MODULE OF THE TARGET'S OWN LIBRARY PROVIDES IT TOO, D_T, by definitions (ADR 0221: a fragment calls its target's
	// declared API, so its members are definitions, no primitive): the browser's io, whose print_line is one, was said to
	// be no module at all beside a refusal of io.print (fraghost-research). PlantHintPrimsOnly looks at the primitives alone.
	if !PlantHintPrimsOnly {
		for d := range e.Defs {
			if strings.HasPrefix(d, path+".") && !strings.Contains(d[len(path)+1:], ".") {
				return ""
			}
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

// PlantDifferenceKept leaves x − y R 0 as it is: a comparator's difference past
// the word is a BigInt again on JavaScript (TestADifferenceComparedIsItsTerms).
var PlantDifferenceKept bool

// IgnoreName is the language's discard, !_A : A → 1 (spec/errors.md §7.3).
// Like `let`, it is the language's, never reaches a target, and a target may
// not declare it.
const IgnoreName = "ignore"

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

// resolveSetAliases rewrites each atom `alias.X` of the canonical set ty whose
// alias the module imports to that module's path, `strings.Replacer` ↦
// `go/strings.Replacer`: ρ_m for a set. Every other atom is kept.
func (m *Module) resolveSetAliases(ty string) string {
	if !strings.Contains(ty, ".") {
		return ty
	}
	var b strings.Builder
	word := func(w string) string {
		if path, x, ok := m.through(w); ok {
			return qualify(path, x)
		}
		return w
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
			if TagSym(v.Name) == name {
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
	// A LAW'S SET IS GIVEN IT, `associative(0..99, m.op)`: a function of the logic whose parameter is a set, which its body's quantifier ranges over (ADR 0308 item 4).
	// A range is a static value (ADR 0213), and what takes it for a number refuses it there.
	if t.Kind == KApp && len(kids) > 1 && kids[0].Kind == KName && isWord(kids[0].Name) && !PlantLawTakesNoRange {
		var rest []*Term
		for _, k := range kids[1:] {
			if k.Kind == KApp && len(k.Kids) == 3 && k.Kids[0].Kind == KName && k.Kids[0].Name == ".." {
				rest = append(rest, k.Kids[1:]...)
				continue
			}
			rest = append(rest, k)
		}
		kids = rest
	}
	for _, k := range kids {
		if n := setOperatorIn(k); n != "" {
			return n
		}
	}
	return ""
}

// isWord reports a name that is spelled as a word, and is no operator.
func isWord(n string) bool {
	r, _ := utf8.DecodeRuneInString(n)
	return unicode.IsLetter(r)
}

// PlantLawTakesNoRange refuses a range given to a function in a claim, as before (TestALawIsSaidOnce).
var PlantLawTakesNoRange bool

// PlantFieldInClaimUnread leaves p.lo a name nothing binds, as before (TestASetOfRecordsIsAPayload).
var PlantFieldInClaimUnread bool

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
	"⊆":     "inclusion, a relation between sets, which the condition of an `if` or of a case asks, and a binder `E ⊆ S` and an `axiom` state",
	"⊂":     "strict inclusion, a relation between sets",
}

// PlantOwnSymbolUnboundInAClaim finds a module's own definitions alone in its definitions' claims, as before (TestAModulesSymbolInItsOwnClaim).
var PlantOwnSymbolUnboundInAClaim bool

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
	var binders [][]string // around the term being read, outermost first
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
			// AND ITS HOST OPERATION OR ITS SYMBOL, as in a body (resolveName): a module of a target's that declares `fn kind(…)` had it unbound in its own definition's `where` (winvar-2026-12-28)
			if m.Path != "" && m.named != nil && !bound[t.Name] && !params[t.Name] && !strings.Contains(t.Name, ".") && !PlantOwnSymbolUnboundInAClaim {
				if o, err := m.named(t.Name, false); err == nil && o != "" {
					return Name(o)
				}
			}
			// A FIELD OF A NAME THE FORMULA ITSELF BINDS, `p.lo` in the claim of a set inside an `Option`, { p ∈ Pair : p.lo <= p.hi } lifted (lift.go): the binder decides what a.b is, as in a body
			if i := strings.Index(t.Name, "."); i > 0 && bound[t.Name[:i]] && !PlantFieldInClaimUnread {
				for d := len(binders) - 1; d >= 0; d-- {
					if j := slices.Index(binders[d], t.Name[:i]); j >= 0 {
						r := Bound(len(binders)-1-d, j)
						for _, l := range strings.Split(t.Name[i+1:], ".") {
							r = &Term{Kind: KApp, Kids: []*Term{Name(GetName), Str(l), r}}
						}
						return r
					}
				}
			}
			// AN IMPORTED NAME, `alias.f`, is the alias's module's f, as
			// `resolve` reads it in a body: a `where` reading llvm/os's
			// max_len through `use llvm/os as los` kept `los.max-len`, a
			// name nothing defines, and the obligation never reduced
			// (ADR 0122's readall).
			if !bound[t.Name] && !PlantSigAliasUnresolved {
				if path, x, ok := m.through(t.Name); ok {
					return Name(qualify(path, x))
				}
			}
			// and r.l of the module's own constant r its projection, as in a body (resolveName)
			if r, l, dotted := strings.Cut(t.Name, "."); dotted && m.Defs[r] != nil && !bound[r] && !params[r] && !strings.HasPrefix(l, "'") && !PlantConstantNotProjected {
				return projected(Name(m.qualified(r)), l)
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
			binders = append(binders, t.Params)
			body := q(t.Kids[0], inner)
			binders = binders[:len(binders)-1]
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
	return &out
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

// PlantFoldImpure folds the language's integer operators whatever their
// purity, as before: 1 * 2 on targets/tutorial-sloppy.oro is then 2
// (TestAnImpureApplicationIsNotFolded).
var PlantFoldImpure bool

// PlantLiteralsDefinable leaves `true` and `false` out of Σ_L, as before:
// `true = 1` must then be accepted (TestALiteralIsNotDefinable).
var PlantLiteralsDefinable bool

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

// PlantSigAliasUnresolved leaves an imported name in a signature's formula as
// written: TestAWhereReadsAnImportedName must see the obligation undecided.
var PlantSigAliasUnresolved bool

// SegmentArg is a C declaration's table parameters that segment arguments take to
// Variant (ADR 0132): one, or two, of one buffer where Same, the written one first
// (emit/segment.go).
type SegmentArg struct {
	Index   []int
	Same    bool
	Variant string
}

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

// PlantOpenEndUnbound refuses an open end of a set in a claim its caller assumes, `∃ j ∈ 0.. : r == j` (TestAClaimWithQuantifiersIsDecided).
var PlantOpenEndUnbound bool

// openEnd is an end of a set that has none there, a name of the logic's.
func openEnd(n string) bool { return (n == "+inf" || n == "-inf") && !PlantOpenEndUnbound }

// PlantOwnSumParam reads only an applied set at an entry point's parameter as a variant, as before: a program's own variant there
// compiled to its tag and slot, a representation no caller was given (TestAnEntryPointsVariantIsRefused).
var PlantOwnSumParam bool
