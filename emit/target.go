package emit

import (
	"fmt"
	"io/fs"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/hamzamez/oroboros/core"
)

// A target, declared as data rather than as Go source.
//
// This exists because requirements 3 and 4 were false: adding a host function
// meant editing three Go files and rebuilding the compiler. What a target
// declaration has to carry was not designed — it was read off what three
// backends turned out to need, and corrected twice along the way (a *kind*
// rather than an expression/statement boolean; types optional, because JS has
// none).
//
// The boundary is deliberate. **Expression and statement primitives are pure
// data** — a template, an arity, types, and an optional import. **Structural
// primitives are named in data and implemented in code**: a loop binds
// variables and emits a header, and no template expresses that. So adding
// `fmt.Println` needs no Go; adding a new control structure does.

type Prim struct {
	// key is the name the target holds the primitive under, set by spelled for
	// a search that needs it (realizations); never read elsewhere.
	key  string
	Name string
	Args []string // our type names; empty when the target is untyped

	// Results is populated ONLY when the primitive gives back more than one —
	// `(prim Open ((p string)) (ptr error) …)`. One result stays in `Result`,
	// exactly as `core.Sig` does it, so every existing path is untouched.
	// See parsePrim for why this field is worth 19.8% of an ecosystem.
	Results []string
	Result  string
	Kind    string // expr | stmt | cond | let | build | iterate
	Form    string // template with %s holes; empty for structural kinds
	Import  string
	// Externs are the further names a template's clause gives, `import "flag" "time"`: an LLVM template's further module
	// lines, a Go template's further packages, each imported (flag.Duration's `time.Duration(${value})`). A JavaScript or
	// Java template names one module or package (checkExterns refuses a second there).
	Externs []string
	// CSym is a C function's symbol, `host expr call F` (ADR 0094): its call
	// is derived by the C ABI from the declaration's sets on the triple, so Form
	// is empty. CConv is its convention, "stdcall", "cdecl" or "".
	CSym, CConv string
	// CAt, of a call through an address, `call p[0][12](p, …)`: the words of memory followed from the parameter COf, each by its place, to the
	// function's address. CSym is then the path as it is written, and names no export: nothing is imported for it.
	CAt []int
	COf int
	// CArgs are the C arguments as terms over the parameters, when the
	// declaration writes them as C does, `call F(h, s, len(s), &got, NULL)`: the
	// C ABI's in is then no product of per-parameter maps, a segment's address
	// being two parameters' (cPrototypes resolves cargs into them).
	CArgs        []CArg
	cargs        []*core.Term
	cargsWritten bool
	// Lib is the import library that RESOLVES Import on a host that links —
	// `(lib "user32")`. Collected exactly as Import is, from primitives the
	// program uses, so the link line is computed rather than a constant that
	// silently reached 666 of 4,093 callable Win32 names (target-files.md §6a).
	Lib  string
	Pure bool // declared `pure`; DEFAULTS TO FALSE, deliberately — see below
	// Throws: the host signals failure by throwing (ADR 0222). The declaration is a Kleisli arrow A → B + E, its Form the
	// call alone until the finished target composes it with the target's run (composeThrows); Call keeps the call, which
	// the host checks compare.
	Throws bool
	// Implicit says the compiler may write the call: how a value of a kind ends, or how it is had twice (ADR 0292, implicit.go)
	Implicit bool
	Call     string
	// Spec is a symbol of the logic, with no form and computed by nothing (ADR 0200);
	// SpecBool says its set is Bool, read as 0..1 by χ.
	Spec, SpecBool bool
	// Program is a function of the program, an IR function the program's text
	// holds (ADR 0101, ir.md §2.5): a library instance called, not inlined. Its
	// arguments are borrowed and its result is a birth (the frame rule).
	Program bool
	// Body is that it is a definition's body, compiled once for one program (eval/bodies.go): it goes with that attempt, where a function kept for every program stays.
	Body bool
	// Made says, of each result of a program function, that the function makes it on every path, so the caller owns what it is answered (ownheap-2026-12-15): a text is a birth of
	// the call only where its callee says so, since another may answer a literal, which is static data.
	Made []bool
	// Words says, of each result of a program function that is a table of texts, that every word in it is the table's own (ir's answersWords).
	Words []bool
	// Holds says, of each parameter of a program function, that the function may keep it or a part of it, having given it to one that does (ir's holdsOf); nil where it keeps none.
	Holds []bool
	// Unit says a program function's declared result is `()`: the IR's is 0, the unit's
	// one value, and in the residual the call is the unit, as the definition was.
	Unit bool
	// Msg is, of a process's operation, how its messages are held (process.go).
	Msg *Message
	// Variadic is declared `variadic`: the host function takes a LIST as its
	// last parameter, f : X × T* → B, the parameter a table and the template
	// spreading it (`%s...`). A call's trailing arguments are the list, and
	// `(spread xs)` passes one (spec/variadic.md).
	Variadic bool
	Index    bool // declared `index`: argument 0 is a container indexed by argument 1

	// A CONTAINER'S LENGTH IS A POSTCONDITION, `(ensures (= (len result) n))` for
	// a count and `(ensures (= (len result) (len c)))` for a pass-through
	// (theories.md §7.9, §8.4). It was two positional attributes, `(length N)` and
	// `(length-of N)`, beside the one clause that already says what a call
	// guarantees. refine.go's `lengthContract` reads it back; the reasons it is
	// declared rather than read off an argument's type — `targets/js/` types every
	// argument `any` — are unchanged.

	// Checked is the primitive to use when the compiler CANNOT prove this
	// operation's result stays inside the portable window — the representation
	// a declared range selects (sct-2026-08-19, data-model.md §1.5).
	//
	// A target that declares none simply cannot do exact arithmetic for that
	// operation, and the covering check says which targets those are. That is
	// ADR 0002 answering, not a special case.
	Checked string

	// Ensures is a POSTCONDITION: what the call GUARANTEES about its result,
	// over the parameter names and `result`. It is the only kind of contract a
	// primitive cannot have derived for it, because a primitive has no body —
	// which is why postconditions live here and are redundant on an internal
	// definition (postconditions.md §3).
	//
	// It is ASSUMED at a call site, and only where the primitive's own `Where`
	// was DISCHARGED. A contract is an implication: with the precondition
	// unproven the guarantee says nothing, and assuming it anyway puts a false
	// fact into a conjunctive fragment, from which everything follows.
	Ensures *core.Term

	// Unwritten are the parameters, by name, whose table the call leaves as it
	// was, `ensure x' == x` (unwritten.go, ADR 0191).
	Unwritten map[string]bool

	// New are the results, by component, whose memory the call gives, `ensure r ↦
	// _`: no other name has it (lent.go, ADR 0191). −1 is the whole result.
	New []int
	// Endless is said of a function of the program with a loop not proven to end, its own or one it calls (ir.StepsEnd)
	Endless bool
	// Sends is said of a function of the program that sends, starts or watches, itself or by one it calls (ir.fromOutside)
	Sends bool
	// WritesHeld is said of a function of the program that gives a call a reference to a cell of an object it was given (ir/lent.go)
	WritesHeld bool
	// Back are the parameters, by name, whose view the call gives back, `ensure
	// x' ↦ _`: it keeps no part of x after it returns (lent.go).
	Back map[string]bool
	// Holding are the parameters an answer holds, `ensure k ↦ x`, each with k's component, −1 for the whole result: x's view is out until a call takes k (ADR 0292).
	Holding map[int]int
	// OutNew are the results a C call leaves in a cell, `&q`, that are said to be new, `ensure q ↦ _` or `ensure q ↦ x`: each cell's argument, and what it holds.
	OutNew map[int][]string
	// OutWhen are those of them given under a condition on the answer, `ensure (r != 0 ⇒ q ↦ _)`, and When a step's own, of its last argument (givenwhen.go).
	OutWhen map[int]When
	// NewUnder says of an answer that is new that another of the answers tells where it is there, as a sum's tag does of its slot: a body of the program's alone, read off its text (ir/bodygives.go).
	NewUnder map[int]Under
	// TakesUnder says of a parameter that is taken (Takes) that another of them tells where it is: `named(h)`, h an `Option`, takes the handle where the tag says there is one. A body of the program's alone (ir/bodygives.go).
	TakesUnder map[int]Under
	When       When
	// Parts are what is said of a part of a C struct it answers or is given, `ensure t.l ↦ _` and `where t.l ↦ _` (parts.go).
	Parts []StructPart
	// Takes are the parameters whose view the call takes and does not give back, `where x ↦ _` with no `ensure x' ↦ _` (ADR 0191 item 1): what
	// GlobalLock gave, GlobalUnlock takes (ir/taken.go).
	Takes map[int]bool
	// Alone are the parameters the call needs to itself while it runs, `where x ↦ _` and `ensure x' ↦ _` both, of a type in `Shared` (ADR 0267 item 2): Go's Regexp is
	// safe to share "except for configuration methods" (ir/shared.go).
	Alone map[int]bool

	// InPlace are the components of the threaded result that are a write-borrow's
	// buffer handed back as THE SAME STORAGE (ADR 0070): component Result is the
	// argument Arg itself. The header says so by naming no `p'` among its results
	// for a `linear` parameter p; a primed result `p'` is storage the host hands
	// back. The core sees the threaded result; the IR calls Host, the primitive
	// with the host's own results, and binds each in-place component to its
	// argument (ir/lower.go). Empty for every other primitive.
	InPlace []InPlace
	// SegForm is the declaration's call over a segment of its argument SegAt, the two
	// ends the arguments after it, `segment "…"` (ADR 0190 item 1); "" for none.
	SegAt   int
	SegForm string
	// Value is the argument a host statement's value is, 0 for one that lends no
	// buffer, and the lent one's position where it lends one (inplace.go).
	Value int
	// Host names the primitive the IR calls in this one's place when InPlace is
	// not empty: the same template and arguments, its results the threaded ones
	// without the in-place components (Target.hostPrims).
	Host string
	// LendOf names the operation a lending variant F#lend derives from, and
	// LendArg its lent buffer's argument (lend.go): "" and 0 for every other.
	LendOf  string
	LendArg int
	// LendN is how many buffers it is lent, at LendArg and after, handed back as its first results (ADR 0171, several: dups-2026-12-20); 0 is one
	LendN int
	// Over is, for a callback parameter whose arrow writes `x ∈ elems(a)`, the
	// table each claim parameter is an element of, −1 for none; CallsLen, for
	// one whose arrow writes `calls lo..len(a)`, the tables whose length bounds
	// its count (j.md §2.4, ADR 0175). Nil for every other.
	Over, CallsLen map[int][]int

	// Where is a refinement: a boolean term over the primitive's parameter
	// names, discharged at every call site (docs/spec/refinements.md).
	Where *core.Term
	// Bounds are the ranges a `where` states for single parameters by constants,
	// lo ≤ x ≤ hi, taken out of Where and decided as a ranged parameter's are
	// (wherebounds.go, ADR 0062's bounds in binder sets); "" for the others.
	Bounds []string
	// Unions are the `where` conjuncts a union of ranges in Bounds was read
	// from, by parameter: a disjunction of constant bounds, in the parameter's
	// name. When the IR's interval does not prove the union, the refinement
	// layer is handed this condition itself, as before (whereUnions).
	Unions map[int]*core.Term
	// Names are the parameter names, which a Where refers to. Empty unless the
	// declaration used the named form.
	Names []string
	// Retract is a declared result that is the host's product composed with a
	// retraction (spec/errors.md §4): a marked variant, an option, or a tuple
	// with one of them as a factor. The loader replaces such a declaration
	// with the raw host call and a definition applying the retraction
	// (retract.go), so no printer sees it.
	Retract *core.Term
	// RetractIn is the module that declared Retract, where its variant's alias
	// resolves: an included copy of the declaration lives in another module.
	RetractIn string
	// CellParams are the parameters the host writes through, `(cell T)`
	// (spec/local.md §5), and CellList the index a variadic list of cells
	// starts at, -1 when none; Arity is the declared result's, which `(out τ)`
	// spreads after the cells. Read before the retraction (cellParams).
	CellParams []int
	// InStructs are the parameters whose set is a C type with a layout, passed
	// `_In_` (llvm.md §6b): a reference to a fresh copy the host only reads,
	// typed `cell T` and no cell of the program's.
	InStructs []int
	// ByValue are those of InStructs passed by value (ADR 0129): the call
	// passes the fresh copy's bytes as the triple's ABI does, where an _In_
	// struct, `in T`, passes its address.
	ByValue []int
	// Rows are the parameters whose set is a table of C structs, given as C's array of them (ctable.go, ADR 0323).
	Rows map[int]Rows
	// Kept are the callback parameters the host keeps (ADR 0191, 0193): it takes the
	// function's view and does not give it back, so the function runs after the call,
	// whenever the host calls it (ADR 0193).
	Kept map[int]bool
	// Outs are the cell parameters a C call writes `&r` for a result r (ADR
	// 0131): the declaration's results, appended after its parameters, which a
	// caller omits and the state translation fills with `out T`.
	Outs []int
	// Said is each result's name in the header, by the claims' name of it (core.Sig.Said).
	Said map[string]string
	// InTurn are the parameters whose methods the host calls one after another on the caller's thread, `w ∈ Writer ordered` (ADR 0284).
	// Objs are the objects a call is given as their functions (OverObject).
	Objs   []Made
	InTurn map[int]bool
	// StructRet says that the last of Outs is no `&r` of the call's but the struct C answers (ADR 0291).
	StructRet bool
	// OutOpts are those of Outs declared of an Option(K), K a handle: the host writes K's address, and NULL is none (ADR 0131, 0164).
	OutOpts  []int
	CellList int
	Arity    int

	// Static are the declaration's STATIC PARAMETERS (spec/typevalues.md §4,
	// ADR 0063): `(sig (AsType (E (subsets error))) …)` is a function from sets,
	// AsType ∈ Π(E ∈ 𝒫(⟦error⟧)). …, and its types and template mention each
	// parameter by name. Such a declaration is never called as it stands: a
	// static application `(AsType T)` reduces to its instance (Instantiate).
	Static []StaticParam
	// TypeArgs is an instance's static arguments, qualified type names, in
	// order; empty on every other primitive. TypeImports are the packages they
	// name, which the printer imports beside Import.
	TypeArgs    []string
	TypeImports []string
	// CommaOk is `(host … (comma-ok))`: the host gives a declared (option E) as
	// Go's pair (v, ok), so H = [E, bool] and r(e, b) = some e if b, else none
	// (spec/typevalues.md §7).
	CommaOk bool
	// OptArgs are the positions of the arguments declared `Option(K)`: the host
	// takes K, none its NULL (ADR 0146 item 5); Args holds K.
	OptArgs []int
	// Niche is `(host … (niche NULL))` or `(niche -1)`: the host value a failed
	// call returns, the none of its `Option` result (ADR 0146 item 4), the
	// declaration's own where no niche is its type's.
	Niche string
}

// StaticParam is one static parameter: its name, and the type T when it ranges
// over (subsets T), 𝒫(⟦T⟧); "" when it ranges over every set.
type StaticParam = core.StaticParam

type Target struct {
	Name  string
	Types map[string]string // our type name -> the target's spelling

	// powerErr is the language power's declaration failing (addCore)
	powerErr error

	// ambiguous are the bare uses two scopes on their chain declare (ADR 0218), each refused naming both
	ambiguous map[string]error
	// definitions are its modules' definitions, while its claims are read (spec.go)
	definitions map[string]bool

	// Misplaced are the fragments found out of their module's package (ADR
	// 0184), by the module they provide: not read, named where it is unbound.
	Misplaced map[string][]string

	// Implements is the SUBSUMPTION relation this host declares: which concrete
	// types it accepts where an interface is wanted. Keyed by the concrete type,
	// the value being every interface it satisfies, closed transitively at load.
	//
	// AN INTERFACE IS AN EXISTENTIAL TYPE and PACKING one is manufacturing a
	// closure, which callbacks.md tier 3 refuses. But `io.Copy(dst, f)` does not
	// ask us to pack one -- it asks us to hand over a `*os.File`, and the HOST
	// inserts the coercion. So what is missing is not a value, a runtime or a
	// representation: it is a fact the type CHECKER needs and the backend does not.
	// The denotation of the coercion is the IDENTITY and it costs zero emitted
	// characters (docs/interfaces.md).
	//
	// DECLARED rather than derived. Derived, the relation is `methods(I) subset of
	// methods(T)` -- Cardelli's record subtyping over method sets -- and a method
	// signature may mention an interface, so it is recursive and wants coinduction
	// (Amadio & Cardelli 1993); it is also fragile against us, since our `error` is
	// opaque and our `int` is a range, so two signatures Go calls equal need not
	// survive `spell`. Declared, it is a preorder on GROUND names decided by
	// lookup. Pierce's undecidable F<: is about BOUNDED QUANTIFICATION and after
	// staging nothing is quantified, so none of that arises.
	//
	// And unusually the claim is checkable BY THE HOST: `var _ io.Reader =
	// (*os.File)(nil)` is one line per edge and `go build` decides.
	Implements map[string][]string

	// Underlying records a named host type whose underlying type is an integer:
	// `(underlying fs-FileMode (int 0 4294967295))`, Go's `type FileMode uint32`.
	// A fact about the host, which the generator justifies from the manifest
	// (ADR 0023) and which lets the hand-declaration checker confirm a hand file
	// that takes such a type's value as an integer of its set and converts it
	// in the template (target-files.md §2a, gotarget-2026-09-30). The compiler
	// reads nothing from it.
	Underlying map[string]string

	// part is whether files of the target that the program mentions nothing of were left out (loadpart.go)
	part bool
	// cut are the modules it left out one by one (loadpart.go): what stands above one gives it nothing, for no name of it is said
	cut map[string]bool
	// base names what every program loads of this target, "" where it is loaded whole: what an instance's build reads of it (ir/instcache.go)
	base string
	// own are the words that name a declaration only this program's part has
	own map[string]bool

	// Interface is each target module's interface, the names it marks `pub` (ADR 0078, as every module's): a member
	// not in it is the target's own, which its definitions use and no program may name (Hides). A module that marks
	// none hides every member, as a program's library does.
	Interface map[string]map[string]bool
	// Members is each target module's members, what its block declares that a program may name; a declaration outside
	// every module block is the target's realization or a type named by its whole path, no module's member here
	Members map[string]map[string]bool
	// recordNames is every declaration of a product's module, of a part of a target the ones left out too (MembersOf); nil on the whole, which has them
	recordNames map[string][]string

	// Formers are the target's own set formers (ADR 0220 item 4): a static function from sets to a host set, declared
	// `set F(A, …) = host "…${A}…"` in any module, keyed by its qualified name, its spelling a template of one hole a
	// parameter in order. `F(A₁, …, Aₙ)`, the canonical spelling of an applied set (core.TypeTerm), is spelled by filling the
	// template with the arguments' spellings. The language's own formers, Array, Map and cell, are the three fields below.
	Formers map[string]string

	// ArrayType is how this target spells an array of something — `[]%s` on Go,
	// `%s[]` on Java. One declaration replaces an entry per element type.
	// Empty means the target has no types to spell (JavaScript, windows).
	ArrayType string
	// CellType spells `(cell T)`, the address a host writes through
	// (spec/local.md §5): `*%s` on Go. Empty on a target no host of which takes
	// one.
	CellType string

	// MapType is how this target spells a map from something to something —
	// `map[%s]%s` on Go, `java.util.HashMap<%s,%s>` on Java. One declaration
	// replaces an entry per (K, V) pair, which is the suffix explosion squared:
	// `targets/java/util.oro` says so in as many words, having had to declare
	// `Map<String,Long>` and nothing else.
	// Empty means the target has no types to spell (JavaScript, windows).
	MapType string

	// Boxed is how this target spells a type when it must be an OBJECT rather
	// than a primitive — `Long` for `long` on the JVM. Declared, not hardcoded:
	// which types a host boxes and what it calls them is a host fact, and host
	// facts live in target files.
	//
	// Only Java declares any. Everywhere else a boxed type is the type, so
	// `boxed` falls through to `ty` and nothing changes.
	Boxed map[string]string

	// Reprs are the integer representations this target can store, narrowest
	// first, declared as `(int-repr LO HI "spelling")`. A range type selects
	// the first one that CONTAINS it — ADR 0003's "the compiler selects the
	// representation that fits", moved out of Go and into the target file where
	// every other host fact lives.
	//
	// A target that declares none stores every integer the one way it already
	// does, which is the right answer for JavaScript: it has no integers, and a
	// plain packed Array measured FASTER than a Uint8Array
	// (jsontok-2026-08-26).
	// MaxLen is the largest number of elements a table can have on this
	// target, or 0 for "no tighter than the language's own bound".
	//
	// A LENGTH IS BOUNDED WITHOUT ANY DECLARATION. `(len t)` returns an `int`,
	// which this target holds in its word (ADR 0026); a table with more elements
	// than the word holds has a length the target cannot count, so every
	// guarantee about indexing it has already failed. So the analysis may assume
	// `(len t) ≤ Word.Hi` everywhere. See MaxLenOf and docs/spec/tables.md §2.3.
	//
	// A target may say something TIGHTER, and one of them can: a Java array
	// holds at most 2^31−1 elements because `arraylength` returns an `int`.
	// That is the same shape as `int-repr` — the host declaring what it can
	// hold — and it is the fact indextype-2026-08-25 hardcoded in Go.
	MaxLen int64

	// BigRepr is how this target stores a value whose declared range is above
	// the target's word but FINITE — "limbs" or "host". Empty means the
	// obvious default: the host's own bignum where it has one, fixed limbs
	// where it does not.
	//
	// IT IS A REPRESENTATION AND NOT A MEANING, which is the whole reason it is
	// declared here rather than read off the range. `(int 0 (pow 2 1300))` says
	// the value is a mathematical integer in that interval — a fact about the
	// program, true on every target — and ADR 0003 has said since the beginning
	// that mathematical semantics and machine representation are two different
	// things. `int-repr` already works this way one rung down: the programmer
	// writes `(int 0 255)` and Go picks `[]byte`, the JVM picks `short[]`
	// (its byte is signed) and JavaScript picks nothing at all.
	//
	// The reason this exists is that the same rule was NOT followed at the top
	// of the ladder. A finite range selected limbs and `+inf` selected the
	// host's bignum, so the SHAPE of a declaration chose a representation —
	// which cost 100x on V8, where BigInt is C++ with 64-bit limbs and ours is
	// portable Oroboros with 24-bit ones (biglimb-2026-09-02).
	//
	// There is no total order to select from the way `int-repr` has one, so
	// this cannot be derived: bigarith-2026-08-28 measured ours winning where
	// the operation is LINEAR and the host winning where it is QUADRATIC. A
	// target declares what somebody measured, and when the limb library gets
	// faster the thing that changes is a target file and no program moves.
	BigRepr string

	// Orders, where it is not nil, has a program of processes run in an order drawn from a seed (ir/orders.go): no target says it, who builds the program does.
	Orders *Orders

	// ShiftWidth is the largest N for which this host's `>>` and `&` are exact
	// on every value in [0, 2^N). Zero means the target declares nothing and
	// the compiler will not rewrite a division into a shift there.
	//
	// It exists because `x / 2^k` on a SIGNED value is not a shift: truncation
	// toward zero needs a rounding correction, and Go, the JVM and x86 all emit
	// one. Measured on our own fixed-limb factorial, replacing `/` and `%` by a
	// constant power of two with a shift and a mask is worth **2.39x** — the
	// dominant term in that program by a distance, larger than the clamp, the
	// element mask and the buffer clear put together, which are together inside
	// the noise floor (limbcost, gauntlet/results/shiftdiv-2026-09-03.md).
	//
	// The rewrite is licensed by a PROOF — the interval analysis showing the
	// dividend non-negative and inside 2^N — rather than by a declaration, so
	// it needs no new operator in the language and it applies to any program,
	// not only a bignum. What the target declares is the host fact the proof is
	// checked against, and the four disagree: Go, the JVM and x86 shift 64-bit
	// values, and **V8 coerces both operands of `>>` and `&` to int32**, which
	// is the same divergence integers.md §0a keeps bitwise operators out of the
	// language for. So JavaScript declares 31 and gets the rewrite on values
	// that provably fit, rather than being excluded.
	ShiftWidth int64
	// ShiftBy are the two host operations it states for them, the shift and the mask.
	ShiftBy [2]string

	// WrapWidth is W, the width at which this host's integer operators wrap:
	// they compute the signed W-bit residue of ℤ's result (ADR 0082 item 3).
	// A term under `mod 2ⁿ` with n ≤ W is computed in them, fused, its
	// intermediates exempt from the word. Go's, the JVM's and x86's plain
	// operators wrap at 64; JavaScript declares 32 and its `*_wrap` forms
	// (`Math.imul`), since its own `+` and `*` do not wrap at all. Zero: no
	// fusion, and a term under `mod` is computed exactly.
	WrapWidth int64

	// DoubleWidth is 128 on a target that computes an intermediate above the
	// word in a double word (ADR 0103): a term whose intermediates the decision
	// proves in E = (−2¹²⁶, 2¹²⁶), read back into the word by a quotient,
	// remainder or shift by a constant or a comparison, is computed in i128,
	// since the residue map ℤ → ℤ/2¹²⁸ is injective on E. Zero: none.
	DoubleWidth int64

	// DoubleDivide is "host" on a target whose printer divides the double
	// word by a word itself, the quotient proven in the word: Go's bits.Div64,
	// the JVM's Knuth division (ir/java/double.go). A target whose ISA has the
	// 2-by-1 division declares it as ir.TwoByOne instead (x86-64's divq). A
	// quotient of E by a d that is not a power of two is that division on the
	// magnitude, so without either it is not computed in E (ir/double.go).
	// "emulated" is a printer's division that is no instruction (the JVM's
	// Knuth), where a quotient by a constant is its reciprocal's product
	// (emit/double.oro's divqr, ir/expanddouble.go).
	DoubleDivide string

	// ScalarWidth is 32 on a target whose preferred register width for a
	// scalar is narrower than the word (ADR 0127, ADR 0083 item 2): a value
	// whose proven range lies in S₃₂ = [−2³¹, 2³¹) is held in an i32, the
	// residue map ℤ → ℤ/2³² being injective there, and an operation is
	// printed at 32 bits where its operands, its result and its 32-bit domain
	// are proven. Zero: every integer is held in the word.
	ScalarWidth int64

	// Word is the widest interval this target's native integer arithmetic is
	// exact on — ADR 0026, declared as `(repr (int LO HI) word)`. It is the
	// realization of `int`, and it decides, ON THIS TARGET, what the window used
	// to decide on all of them: which operations are proven, which declared
	// ranges are arbitrary precision, and what folds. There is no default: a
	// target that realizes `int` says what interval that realization holds.
	Word core.Word

	Reprs []IntRepr
	Prims Overlay[Prim]
	Names []string // every primitive name, for core.Env

	// Glue is the targets whose fragments this one glues in, found beside it on
	// the same layer (ADR 0093): Δ = Δ_NAME ⊔ Δ_self, §2.1's agreement, never an
	// override. Resolved when the fragment is loaded (glueIn).
	Glue []string
	// Triple is the LLVM target triple the printer writes (ADR 0093 item 5),
	// target data, never a default.
	Triple string
	// CPU is the LLVM CPU the triple's ISA is taken at (ADR 0142): `cpu
	// "x86-64-v3"`, printed as every function's "target-cpu". Empty is the
	// triple's baseline, the default.
	CPU string
	// WindowCalls and ConsoleCalls are the calls that wait for a window's messages and those that use the console, `window NAME …` and `console NAME …` (ADR 0264): a program that makes one of the first and none of the second is a window's, and its host opens no console for it.
	WindowCalls, ConsoleCalls []string
	// Runtime is the LLVM module the triple's code generator calls into
	// (ADR 0123): `runtime "rt/i686.ll"`, a file under a library directory,
	// generated from the language by `gen -runtime` and compiled and linked
	// into every program, as a C runtime would be. Empty where the triple
	// calls nothing (x86_64: llvm.md §2).
	Runtime string
	// RuntimeDLL is the rest of Σ_RT(t), the symbols the triple's code generator
	// leaves free whose definition is a DLL's export and not the language's
	// (ADR 0194): `runtime "__chkstk" lib "ntdll"`, each symbol's DLL by the
	// export's name.
	RuntimeDLL map[string]string
	// Realized is what a target STATES about the language's names (ADR 0088,
	// `realize OP = A, B wrap W checked C`): each name's realizations, in order of
	// preference, and its checked form, as JoinRealized encodes them (a host's
	// name may hold any printable character: Go's `big|`). A target that states any
	// states all, and none of its language names is found by spelling: a host
	// operation is declared as it is, and which one realizes `<<` is said, not
	// guessed from a name.
	Realized map[string]string
	// Narrow is a template `dst = src[:n]` that restricts a container to a
	// known length. A target that declares one gets bounds-check elimination
	// in loops (bce-2026-08-15.md); one that does not simply gets none, which
	// is right for JS (no bounds checks) and Java (fixed-length arrays).
	Narrow string
	// Segment is the host's value for a table's segment b[lo:hi], the same storage, with
	// holes ${b}, ${lo} and ${hi}: Go's `b[lo:hi:hi]`, JavaScript's `b.subarray(lo, hi)`,
	// of its typed arrays alone (ADR 0190 item 1). "" where the host has none, as the JVM,
	// and there a declaration states its call over a segment (Prim.SegForm).
	Segment string
	// SegmentRead is Segment as it is written for a host that only reads it, where that is
	// another text: Go's needs no limit on the part's room. "" is Segment.
	SegmentRead string
	// Niches are the types whose host values encode an absence in their own
	// value space, `(repr error (niche (host expr "%s == nil")))`: the
	// template tests for the absent point (spec/errors.md §4.1).
	Niches map[string]string
	// Memory is `repr S host "H"` of a set of numbers S held as a double: what S is in memory and at a C call, LLVM's `float` (ADR 0291). S is a binary format, or the host's own set of that type's values.
	Memory map[string]string
	// Objects are the interfaces a program's own record of functions may be, each with its methods (object.go).
	Objects objects
	// Products are the host's sets whose elements a record of their members makes, `repr D record` (ADR 0285).
	Products map[string]bool
	sizesOf  map[string]string // sizes, kept for the calls (OverObject)
	// Runs are how the target runs a monad its host signals out of band, by name: "throws", the exception monad's run
	// Kl(T)(A, B) ≅ Set(A, B + E), `repr throws host expr "try { ${r}0 = ${call}; … }"` (ADR 0222).
	Runs map[string]string
	// retracted is each raw call's declaration (retract.go), for its lending
	// variant's definition
	retracted map[string]retracted
	// laws are the equations the declarations state of the host's conversions
	// (hostlaw.go)
	laws hostLaws
	// LibDirs are the library directories this target was loaded with, where
	// a retraction finds the variant a declaration names (retract.go).
	LibDirs []string
	// OwnLibs is where what the target itself names is found: the `lib` beside each of its layers' `targets`, and then LibDirs.
	//
	// A TARGET'S TERM IS OVER THE TARGET'S OWN MODULES (ADR 0161: a program and its target share Σ_L and nothing else). A realization
	// (`==` at a table is `eq.of_table`), the variant a declaration answers, the triple's runtime: each names a module of the library
	// the target was written against, and LibDirs begins at the program's folder. A file eq.oro beside a program was then its `==`, and two
	// tables that differ were equal (ownlib-2026-12-12). PlantProgramsLibFirst reads LibDirs alone.
	OwnLibs []string
	// Dirs are the folders of targets this one was loaded from, where another is found (eval/notation.go's machine).
	Dirs []string
	// libForms memoizes readVariant: a library module's forms by its path, read
	// once per load. Within one load the files are fixed, so readVariant is a
	// function of (LibDirs, path, name) and the memo changes no answer; before
	// it, lib/result.oro was read and parsed once per declaration with a
	// result.Result(…) result, hundreds of times a Go compile (golibtime-2026-11-28).
	libForms map[string]libModule
	// dom is the target's domain as loaded, for its value's digest (loaddigest.go)
	dom *loadDom
	// digest is LoadedDigest's last answer, kept until a write to a name of the load's domain (version.go)
	digest string
	// load is the memoized load this target is a copy of, nil where it is none's; fieldDigests is a load's own fields' digests, each made once
	load         *Target
	fieldDigests sync.Map
	// version is the number the last write of a declaration left (version.go)
	version int64
	// cache is what the compiler has computed of this load, freed with it
	// (version.go's Cache)
	cache sync.Map

	// printed is what the compile has printed beside its functions (host.go)
	printed *Printed

	// Backend names the CODE GENERATOR that compiles this target — the `B` of
	// target-system.md's `T = (B, Δ)`, made explicit.
	//
	// It is a finite closed set, because a backend is compiler code: it emits
	// control flow and binds variables, which no template can do. `Δ` is data
	// and anyone may write it; `B` is not.
	//
	// Empty means the target did not say, and `ResolveBackend` then falls back
	// to the target's own NAME when that names a backend — so `(target go …)`
	// need not also write `(backend go)`. When neither resolves, that is an
	// ERROR rather than a default, which is the whole point of this field:
	// `cmd/build` used to switch on the -target FLAG and fall through to the Go
	// backend for any name it did not recognise, so a target directory called
	// anything of its own was compiled by the wrong backend, silently, and the
	// first sign of it was MASM refusing a file full of Go control flow
	// (win32-2026-09-06 §6).
	Backend string

	// PrinterFile is the program in the language that writes this target's code, where its Backend is OwnPrinter (ADR 0315): `printer "../toglsl.oro"`, its place from the file that says it.
	PrinterFile string

	// Artifact is the emitted filename that IS the deliverable when the host
	// has no compile step. JavaScript is such a host: `node main.mjs` runs the
	// source, so there is nothing to build and the artifact is a copy.
	Artifact string

	// Data is host storage the target itself owns — a scratch buffer, an
	// out-parameter cell. Every host so far could allocate from within an
	// expression, so no target had ever needed to declare storage; Win32
	// `WriteFile` takes an out-pointer, and there is nowhere in the LANGUAGE to
	// put one. Emitted verbatim into the artifact's data section.
	Data []string

	// Link is the libraries EVERY program is linked against on a host that
	// resolves imports at link time — what the backend's own code needs and
	// what the target's hand-written runtime assumes. A primitive's `lib` adds
	// to it only when the program uses that primitive (target-files.md §6a).
	// It was a constant in the build script, which is a host fact living in Go.
	Link []string

	// Build is the host toolchain command: %s is the artifact path, %s the
	// directory holding the emitted source. A target that declares none can
	// still emit source, which is what cmd/gen does (build.md §4).
	Build string

	// Defs are `D_T` — the definitions this target contributes, in Oroboros,
	// keyed by module path (target-system.md §6.2, theories.md §5.4). A target
	// has always been able to say how a host SPELLS a name; this lets it say
	// that the host DEFINES one. Handed to core.LoadWithDefs, where δ unfolds
	// them exactly as it unfolds a library's.
	//
	// A TARGET LIBRARY MAY NOT DECLARE — `def` and `use`, never `sig`, `type` or
	// `structural` — and that is a stratification rather than a taste: `P_T` is
	// reduction's parameter, so it may not depend on reduction.
	Defs map[string][]core.Form

	// Aliases are the MANIFEST types — `(type NAME τ)`, a type with a definiens
	// and no realization (theories.md §2 at the type level). Unfolded on the
	// glued target, after which no alias name occurs anywhere: emit/alias.go.
	Aliases map[string]string
	// Layouts are the C types' layouts, `repr NAME c(l…) pack(p)` (llvm.md §6b,
	// ADR 0128 item 8): the representation of the record set NAME at a C
	// boundary, by NAME qualified, its fields in the C definition's order.
	// Segments are the C declarations' derived segment variants (ADR 0132).
	Segments []SegmentVariant
	Layouts  map[string]CLayout
	// CStrVariants are the C declarations' buffer variants (ADR 0168), by the
	// declaration's name.
	CStrVariants map[string][]CStrVariant
	// Callbacks are the named claims a header declares as callback types,
	// `set Q = fn(x ∈ S, …) (r ∈ R)` with `repr Q c(x, …) stdcall` (ADR 0133,
	// llvm.md §6c), by Q qualified. Q's set is `callback Q`.
	Callbacks map[string]CallbackSig

	// Deferred are the declarations whose types name a CONSTANT as a range
	// endpoint, carried unparsed through the glue and elaborated once the target
	// is whole — emit/constend.go. Empty after a successful load.
	Deferred []deferred
}

// Kinds that the emitter implements in code rather than from a template.
var structuralKinds = map[string]bool{
	"cond": true, "build": true,
	// `iterate` is (loop (fn (x…) body) z…) — docs/spec/iteration.md
	"iterate": true,
}

// PlantProgramsLibFirst looks for what the target names along the program's path (TestATargetsTermIsItsOwnLibrarys).
var PlantProgramsLibFirst bool

// ownLibs sets OwnLibs, from the directories the layers were read from.
func (tg *Target) ownLibs(layers []string) {
	seen := map[string]bool{}
	add := func(ds []string) {
		for _, d := range ds {
			k := d
			if a, err := filepath.Abs(d); err == nil {
				k = a
			}
			if !seen[k] {
				seen[k] = true
				tg.OwnLibs = append(tg.OwnLibs, d)
			}
		}
	}
	if !PlantProgramsLibFirst {
		for _, d := range layers {
			add(siblingLib(d))
		}
	}
	add(tg.LibDirs)
}

// siblingLib is the library path a target loaded with none is given: the `lib`
// directory beside the `targets` directory the path lies in, the layout the
// drivers' own default (`-path lib`, from the repository's root) assumes. A
// fallible declaration reads its variant there (retract.go). Empty when the
// path is in no such tree.
func siblingLib(path string) []string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil
	}
	for d := abs; ; {
		parent := filepath.Dir(d)
		if parent == d {
			return nil
		}
		if filepath.Base(d) == "targets" {
			lib := filepath.Join(parent, "lib")
			if st, err := os.Stat(lib); err == nil && st.IsDir() {
				return []string{lib}
			}
			return nil
		}
		d = parent
	}
}

// finish takes a glued target to the one the compiler uses: constants, then
// names, then aliases, the core, companions and the checks. ONE SEQUENCE FOR
// BOTH LOADERS. LoadTarget and LoadTargetLayers each carried a copy, and the
// name resolution of names-2026-09-25 went into one and not the other — so a
// target loaded by directory named `bytestring` bare and one loaded by layers
// resolved it. `wrap` is how a loader labels an error; the constants' own
// messages already name their file.
func (tg *Target) finish(wrap func(error) error) error {
	tg.closeUses()
	if err := tg.resolveDeferred(); err != nil {
		return err
	}
	// A THEORY WITH A PARAMETER IS NOT A MODEL (ADR 0093): every header is defined.
	if err := tg.requirementsMet(); err != nil {
		return wrap(err)
	}
	// AN LLVM MODULE NAMES ITS TRIPLE, and no default is right (ADR 0093 item 5).
	if b, err := tg.ResolveBackend(); err == nil && b == "llvm" && tg.Triple == "" {
		return wrap(fmt.Errorf("target %s prints LLVM IR and names no `triple`", tg.Name))
	}
	// ONE NAMESPACE (spec/typevalues.md §2): a type is a value of the static
	// level, so a module's type and value names are one set of names.
	if err := tg.oneNamespace(); err != nil {
		return wrap(err)
	}
	// A BARE TYPE NAME RESOLVES IN ITS MODULE, on the glued target (names.go).
	if err := tg.resolveTypeNames(); err != nil {
		return wrap(err)
	}
	// A BARE NAME TWO SCOPES DECLARE IS REFUSED where it is written (ADR 0218)
	if err := tg.ambiguity(); err != nil {
		return wrap(err)
	}
	if err := tg.unfoldAliases(); err != nil {
		return wrap(err)
	}
	// A SPEC'S NAME IN A CLAIM IS ITS MODULE'S, and one in Bool its equation (spec.go)
	if err := tg.readSpecs(); err != nil {
		return wrap(err)
	}
	// A C FUNCTION'S PROTOTYPE IS ITS SETS (ADR 0094), each one a C type, read
	// through their definitions: Win32's DWORD is 0..2^32-1 (ADR 0112).
	tg.foldSetEnds()
	if err := tg.cPrototypes(); err != nil {
		return wrap(err)
	}
	tg.dropWholeTops()
	// A SEGMENT AT A C CALL IS ITS PROJECTIONS (ADR 0132): each declaration
	// taking a region as len(s) gets its variant over (b, lo, hi).
	tg.segmentVariants()
	tg.handleEqualities()
	if err := tg.checkRealized(); err != nil {
		return wrap(err)
	}
	tg.addCore()
	if tg.powerErr != nil {
		return wrap(tg.powerErr)
	}
	if err := tg.checkExterns(); err != nil {
		return wrap(err)
	}
	if err := tg.resolveEdges(); err != nil {
		return wrap(err)
	}
	if err := tg.expandCompanions(); err != nil {
		return wrap(err)
	}
	tg.settleKept()
	if err := tg.declareObjects(); err != nil {
		return wrap(err)
	}
	// A SEGMENT AT A HOST THAT WRITES IT (ADR 0190 item 1), after inclusion, so a companion's
	// copy has its own, and before the retraction, whose definition each variant gets.
	tg.hostSegmentVariants()
	// A FALLIBLE DECLARATION BECOMES ITS RAW CALL AND A DEFINITION (retract.go),
	// AFTER INCLUSION, so a companion that includes a fallible method gets its
	// own raw call and definition; and before the views, which compare the
	// host's methods, the raw calls.
	// CELL PARAMETERS are read off the declaration as written, before the
	// retraction replaces its result by the host's (spec/local.md §5).
	if err := tg.cellParams(); err != nil {
		return wrap(err)
	}
	if err := tg.retractions(); err != nil {
		return wrap(err)
	}
	// A THROWING DECLARATION'S RAW CALL, run by the target (ADR 0222), after the retraction made it its call with
	// destinations
	if err := tg.composeThrows(); err != nil {
		return wrap(err)
	}
	// The raw calls' derived types name manifest types (`go.int64`) the earlier
	// pass unfolded everywhere else; it is idempotent, so it runs again.
	if err := tg.unfoldAliases(); err != nil {
		return wrap(err)
	}
	if err := tg.checkKept(); err != nil {
		return wrap(err)
	}
	for _, n := range append(append([]string(nil), tg.WindowCalls...), tg.ConsoleCalls...) {
		_, ok := tg.Prims.Get(n)
		if _, raw := tg.Prims.Get(RawName(n)); !ok && !raw { // one that gives a place back is held by its raw call (retract.go)
			return fmt.Errorf("`window` and `console` name host calls the target declares, and it declares no %s", core.ShowName(n))
		}
	}
	tg.closeImplements()
	if err := tg.checkAlone(); err != nil {
		return wrap(err)
	}
	if err := tg.givenOuts(); err != nil {
		return wrap(err)
	}
	if err := tg.partSteps(); err != nil {
		return wrap(err)
	}
	if err := tg.checkHolding(); err != nil {
		return wrap(err)
	}
	if err := tg.checkGivenHasMemory(); err != nil {
		return wrap(err)
	}
	if err := tg.checkImplicit(); err != nil {
		return wrap(err)
	}
	if err := tg.checkViews(); err != nil {
		return wrap(err)
	}
	if err := tg.checkUnwritten(); err != nil {
		return wrap(err)
	}
	if err := tg.checkStatements(); err != nil {
		return wrap(err)
	}
	tg.inheritUnwritten()
	if err := tg.checkWord(); err != nil {
		return wrap(err)
	}
	tg.whereBounds()
	tg.readLaws()
	if err := tg.hostPrims(); err != nil {
		return wrap(err)
	}
	// a host's integer is held in a word (pastword.go)
	if err := tg.checkPastWord(); err != nil {
		return wrap(err)
	}
	// A BUFFER WRITTEN IN A λ UNDER AN ORDERED HOST (lend.go): each such
	// operation's lending variant, before its cell, borrow and callback forms
	if err := tg.lendVariants(); err != nil {
		return wrap(err)
	}
	tg.variadicForms()
	tg.cellForms()
	// AN OPTION LEAF'S PRIMITIVES, for every struct laid out, a cell's and an
	// `_In_` copy's alike (ADR 0164)
	for k := range tg.Layouts {
		if _, rec, ok := tg.CStruct(k); ok {
			tg.optionPrims(rec)
		}
	}
	tg.borrowForms()
	tg.callbackForms()
	// A BUFFER HOLDING A C STRING IS ONE (ADR 0168): each C-string
	// parameter's variant over a byte table, last, on the raw calls too
	tg.cstringVariants()
	if err := tg.ambiguity(); err != nil {
		return wrap(err)
	}
	return nil
}

// cellParams reads each declaration's cell parameters (spec/local.md §5). A
// `(cell X)` whose X is a box, `(cell go.Value)`, is a cell of any type passed
// in the box: the position is a cell parameter and its type is X, below which
// every `cell T` is derived (types.md §3.3). Any other `(cell T)` keeps its
// type, which the target must be able to spell.
func (tg *Target) cellParams() error {
	var names []string
	for n := range tg.Prims.All() {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		p.CellList = -1
		any := false
		for i, a := range p.Args {
			if containsInt(p.InStructs, i) {
				continue // an `_In_` struct: a value passed, no cell of the program's
			}
			list := p.Variadic && i == len(p.Args)-1
			elem := a
			if list {
				elem = core.ArrayElem(a)
			}
			x := core.CellElem(elem)
			if x == "" {
				continue
			}
			any = true
			if list {
				p.CellList = i
			} else {
				p.CellParams = append(p.CellParams, i)
			}
			switch {
			case containsInt(p.Outs, i) && !PlantOutIsItsKind: // what a C call leaves by its address, a cell of whatever kind, one with others below it (IUnknown) as well
			case tg.HasSubtypes(x) && !tg.isDouble(x): // an interface, which a cell's address is a value of; F64 is below the host's doubles and is no such value
				if list {
					p.Args[i] = "array " + x
				} else {
					p.Args[i] = x
				}
			case tg.CellType == "":
				return fmt.Errorf("%s: a parameter of type %s is the address of a cell, and this target "+
					"spells no cell type: `set cell(A) = host \"…${A}…\"` (spec/local.md §5)", core.ShowName(n), core.ShowSet(elem))
			}
		}
		if !any {
			continue
		}
		p.Arity = 1
		switch {
		case p.Retract != nil:
			if cs, ok := tupleComponents(p.Retract); ok {
				p.Arity = len(cs)
			}
		case len(p.Results) > 0:
			p.Arity = len(p.Results)
		case len(p.Outs) > 0 && p.Result == core.UnitType:
			// A VOID C FUNCTION ANSWERS NOTHING beside what it writes: the call's value
			// is the cells' values, A × 1 ≅ A (ADR 0200, 0131)
			p.Arity = 0
		}
		tg.SetPrim(n, p)
	}
	return nil
}

// cellForms hands the loader one `cells` form per declaration with cell
// parameters, under the name a program calls, as variadicForms does.
func (tg *Target) cellForms() {
	var names []string
	for n, p := range tg.Prims.All() {
		if len(p.CellParams) > 0 || p.CellList >= 0 && p.Arity > 0 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		declared := n
		if d, ok := DeclaredName(n); ok {
			declared = d
		}
		i := strings.LastIndex(declared, ".")
		if i < 0 {
			continue
		}
		mod, local := declared[:i], declared[i+1:]
		if tg.Defs == nil {
			tg.Defs = map[string][]core.Form{}
		}
		// A STRUCT'S CELL (llvm.md §6b): its set travels with the declaration, so
		// the loader writes and reads the struct's leaves.
		// A SCALAR'S CELL of a range (a DWORD's): its set, which a program's
		// cell passed there is claimed in (core/outcell.go).
		var ctypes, records, sets []string
		var lens []core.LenClaim
		some := false
		var params, kept []int
		var keptTypes, keptRecs []string
		for _, i := range p.CellParams {
			// A STRUCT THE HOST KEEPS (core/keptstruct.go): its slot is passed, not a copy
			if p.Kept[i] && i < len(p.Args) {
				if n, rec, ok := tg.CStruct(core.CellElem(p.Args[i])); ok {
					kept, keptTypes = append(kept, i), append(keptTypes, n)
					keptRecs = append(keptRecs, rec)
					tg.optionPrims(rec)
					continue
				}
			}
			params = append(params, i)
			c, r, s := "", "", ""
			if i < len(p.Args) {
				if n, rec, ok := tg.CStruct(core.CellElem(p.Args[i])); ok {
					c, r, some = n, rec, true
					// a determined length's claim (ADR 0136 item 1), made on the
					// table's copy at the call
					if lay, err := tg.Layout(n); err == nil {
						for _, k := range lay.Lens {
							lens = append(lens, core.LenClaim{Param: i, Leaf: k.Of, Set: k.Set})
						}
						// an inline array's length is its declarator's (ADR 0136 item 3)
						for j, lf := range lay.Leaves {
							if lf.Inline > 0 {
								lens = append(lens, core.LenClaim{Param: i, Leaf: j, Set: core.FixedLen(lf.Inline)})
							}
						}
					}
					tg.optionPrims(rec)
				} else if e := core.CellElem(p.Args[i]); e != "" {
					if _, _, ok := core.IntRangeBig(e); ok || tg.isDouble(e) {
						s, some = e, true // and a host's double, which what it writes there may be none of F64's
					}
				}
			}
			ctypes, records, sets = append(ctypes, c), append(records, r), append(sets, s)
		}
		if !some {
			ctypes, records, sets = nil, nil, nil
		}
		if len(p.OutOpts) > 0 {
			tg.optionLeafPrims(outSets(p))
		}
		tg.Defs[mod] = append(tg.Defs[mod], core.Form{Kind: "cells", Name: local,
			Term: core.CellDeclTerm(core.CellDecl{Params: params, Kept: kept, KeptTypes: keptTypes, KeptRecords: keptRecs, List: p.CellList, Arity: p.Arity,
				CTypes: ctypes, Records: records, Sets: sets, Outs: p.Outs, OutSets: outSets(p), NArgs: len(p.Args), Lens: lens})})
	}
}

// outSets are the sets of p's out-results' cells (ADR 0131), the element of
// each cell, a C type with a layout by its name.
func outSets(p Prim) []string {
	var out []string
	for _, i := range p.Outs {
		e := core.CellElem(p.Args[i])
		if slices.Contains(p.OutOpts, i) {
			e = "option(" + e + ")"
		}
		out = append(out, e)
	}
	return out
}

// borrowForms hands the loader one `borrows` form per declaration that borrows
// a buffer (spec/local.md §2.1): its `(buffer V)` parameters, when its result
// hands them back first, B₁ × … × Bₘ × R, the write-borrow's shape and growth's
// (B × 1 ≅ B). A declaration taking a buffer and handing none back consumes it,
// which is no borrow and has no form.
func (tg *Target) borrowForms() {
	var names []string
	for n, p := range tg.Prims.All() {
		for _, a := range p.Args {
			if strings.HasPrefix(a, "buffer ") {
				names = append(names, n)
				break
			}
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		var params []int
		for i, a := range p.Args {
			if strings.HasPrefix(a, "buffer ") {
				params = append(params, i)
			}
		}
		var results []string
		switch {
		case p.Retract != nil:
			cs, ok := tupleComponents(p.Retract)
			if !ok {
				cs = []*core.Term{p.Retract}
			}
			for _, c := range cs {
				results = append(results, core.TypeName(c))
			}
		case len(p.Results) > 0:
			results = p.Results
		case p.Result != "":
			results = []string{p.Result}
		}
		if len(results) < len(params) {
			continue
		}
		handsBack := true
		for j := range params {
			if !strings.HasPrefix(results[j], "buffer ") {
				handsBack = false
			}
		}
		if !handsBack {
			continue
		}
		declared := n
		if d, ok := DeclaredName(n); ok {
			declared = d
		}
		i := strings.LastIndex(declared, ".")
		if i < 0 {
			continue
		}
		mod, local := declared[:i], declared[i+1:]
		if tg.Defs == nil {
			tg.Defs = map[string][]core.Form{}
		}
		tg.Defs[mod] = append(tg.Defs[mod], core.Form{Kind: "borrows", Name: local,
			Term: core.BorrowDeclTerm(core.BorrowDecl{Params: params, Results: len(results) - len(params)})})
	}
}

// callbackForms hands the loader one `callbacks` form per host operation with
// a callback parameter (ADR 0143): (callbacks i o …), each parameter's index
// and 1 where its host promises the order of its calls. The state translation
// reads it: a cell a λ there writes is threaded through the call only under
// such a promise (Theorem D).
func (tg *Target) callbackForms() {
	var names []string
	for n, p := range tg.Prims.All() {
		for _, a := range p.Args {
			if strings.HasPrefix(a, CallbackPrefix) {
				names = append(names, n)
				break
			}
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		kids := []*core.Term{core.Name("callbacks")}
		for i, a := range p.Args {
			if !strings.HasPrefix(a, CallbackPrefix) {
				continue
			}
			o := int64(0)
			if c, ok := tg.Callbacks[strings.TrimPrefix(a, CallbackPrefix)]; ok && c.InOrder() {
				o = 1
			}
			if p.Kept[i] {
				o |= 2
			}
			kids = append(kids, core.Int(int64(i)), core.Int(o))
		}
		declared := n
		if d, ok := DeclaredName(n); ok {
			declared = d
		}
		i := strings.LastIndex(declared, ".")
		if i < 0 {
			continue
		}
		mod, local := declared[:i], declared[i+1:]
		if tg.Defs == nil {
			tg.Defs = map[string][]core.Form{}
		}
		tg.Defs[mod] = append(tg.Defs[mod], core.Form{Kind: "callbacks", Name: local, Term: &core.Term{Kind: core.KApp, Kids: kids}})
	}
}

// variadicForms hands the loader one `variadic` form per variadic declaration,
// with its number of fixed parameters, in the module that declares it
// (spec/variadic.md §3). The loader rewrites each call by the name the program
// wrote, which for a fallible declaration is the definition the retraction
// made, not its raw call.
func (tg *Target) variadicForms() {
	var names []string
	for n, p := range tg.Prims.All() {
		if p.Variadic {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		declared := n
		if d, ok := DeclaredName(n); ok {
			declared = d
		}
		i := strings.LastIndex(declared, ".")
		if i < 0 {
			continue
		}
		mod, local := declared[:i], declared[i+1:]
		if tg.Defs == nil {
			tg.Defs = map[string][]core.Form{}
		}
		tg.Defs[mod] = append(tg.Defs[mod], core.Form{Kind: "variadic", Name: local,
			Term: core.Int(int64(len(tg.Prims.At(n).Args) - 1))})
	}
}

// checkWord holds a whole target to ADR 0026: a target says what interval its
// integers hold, and a declared table bound is a length the word can count.
func (tg *Target) checkWord() error {
	// EVERY TARGET, typed or not: `int` and its operators are the language's and
	// are injected into all of them, so every target computes integers and must
	// say which ones it computes exactly.
	if tg.Word.Lo == 0 && tg.Word.Hi == 0 {
		return fmt.Errorf("target %s does not say what interval its native integers hold exactly; "+
			"declare it as `repr LO..HI word` — `repr -2^63..2^63-1 word` "+
			"for a 64-bit two's-complement integer (ADR 0026)", tg.Name)
	}
	if tg.MaxLen > tg.Word.Hi {
		return fmt.Errorf("target %s: an array bound of %d is outside its word %s; a length the target "+
			"cannot count is not a length (ADR 0026)", tg.Name, tg.MaxLen, tg.Word)
	}
	return nil
}

// ValueType is what a range means ON THIS TARGET: `int` inside the word,
// arbitrary precision outside it (core.Word.ValueType).
func (tg *Target) ValueType(ty string) string { return tg.Word.ValueType(ty) }

// loadFragment is ONE LAYER: a directory whose `.oro` files are GLUED, or a
// single file. It does not inject the core, because `addCore` resolves the
// language's names by spelling and must therefore see the WHOLE target — run it
// per layer and a name would be resolved against a fragment.
func loadFragment(im *core.Imports, path string) (*Target, error) {
	// ONE RULE, both spellings: a layer's contribution for target T is the
	// DIRECTORY `L/T` or the FILE `L/T.oro`, and the caller may write either
	// with or without the extension. `targets/go` is a directory and
	// `targets/blas.oro` is a file, and nothing above here should have to know
	// which.
	base := strings.TrimSuffix(path, ".oro")
	// AN EXPLICIT EXTENSION NAMES THE FILE when both exist. A generated host
	// has `io.oro` beside `io/` (io/fs, io/ioutil), and loading "io.oro" gave
	// the directory — so an audit compared the wrong package (gotarget-2026-09-30).
	// THE TARGET IS ITS DIRECTORY, OR ITS FILE'S NAME (ADR 0064 item 9): a
	// target file in J writes no `(target T …)` header.
	name := filepath.Base(base)
	if base != path {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return loadTargetFile(im, path, name)
		}
	}
	for _, d := range []string{path, base} {
		if info, err := os.Stat(d); err == nil && info.IsDir() {
			return loadTargetDir(im, d)
		}
	}
	for _, f := range []string{path, base + ".oro"} {
		if info, err := os.Stat(f); err == nil && !info.IsDir() {
			return loadTargetFile(im, f, name)
		}
	}
	return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
}

// libFragment is one library file that declares a fragment, as the walk found it: its root's place on the path, its package, its forms.
type libFragment struct {
	root  int
	fp    string
	pkg   string
	forms []core.TargetForm
}

// placedAt is a module and the file, out of its package, that provides it.
type placedAt struct{ mod, fp string }

// libraryFragments walks a library's roots once, reading every fragment there is, whatever target each is of. ONE WALK SERVES EVERY NAME OF A
// CHAIN: a target reads its own name's fragments and each glued name's, and walking the library again for each made a glued layer cost a
// walk, 17 ms of a small windows compile for each of plan item 4's three (timing-2026-12-12).
func libraryFragments(im *core.Imports, libDirs []string) (found []libFragment, misplaced []placedAt, err error) {
	LibraryWalks.Add(1)
	// A FILE IS READ ONCE, HOWEVER MANY ROOTS REACH IT. The search path is a list
	// of module roots, and two may overlap: a driver puts the entry's own
	// directory first and `-path lib` after it, so an entry in lib/ gives
	// [lib, lib] and one in lib/num gives [lib/num, lib]. For modules both roots
	// mean something, each resolving paths from its own base; but each root is
	// walked whole here, and a fragment read twice is glued with itself, which
	// declares every name twice: lib/result.oro compiled alone was refused with
	// "io.print-line is declared twice" (jmsg-2026-10-20 §5).
	seen := map[string]bool{}
	for di, d := range libDirs {
		if d == "" {
			continue
		}
		err := fragmentsIn(im.Folders, d, func(fp, src string, err error) error {
			key := fp
			if abs, err := filepath.Abs(fp); err == nil {
				key = abs
			}
			if seen[key] {
				return nil
			}
			// A FILE THAT CANNOT BE READ, OR A FRAGMENT THAT DOES NOT PARSE, IS
			// REFUSED BY NAME. Both used to be skipped — "the loader's problem, not
			// ours" — but the module loader never reads a `provides`, so nobody
			// reported either, and the program was told `(use m)` matched no file.
			// A bad escape in lib/os/java.oro made every Java program say `os` did
			// not exist (hoststring-2026-09-24).
			if err != nil {
				return fmt.Errorf("%s: a library file on the search path cannot be read: %w", fp, err)
			}
			// A file that declares no `provides` is the module loader's to read and judge (fragmentsIn).
			// ITS PACKAGE, read off its header lines before any parse: a file out
			// of the package of every module it provides is no fragment of them
			pkg := filePackage(d, fp)
			mine := false
			for _, m := range core.FragmentModules(src) {
				switch {
				case PlantFragmentAnyPackage || modulePackage(m) == pkg:
					mine = true
				default:
					misplaced = append(misplaced, placedAt{m, fp})
				}
			}
			if !mine {
				return nil
			}
			seen[key] = true
			if PlantFragment != nil {
				src = PlantFragment(filepath.ToSlash(fp), src)
			}
			forms, err := core.ReadTargetFormsIn(im, src, fp, "")
			if err != nil {
				return fmt.Errorf("%s: a library fragment does not parse, so nothing it provides "+
					"exists: %w", fp, err)
			}
			// WHAT STANDS OUTSIDE THE BRACES IS OF NO TARGET, and was read and then forgotten: a `window` of a name that is nowhere, a `link`, a `triple` (the raylib session's wall 59)
			for _, form := range forms {
				if _, ok := form.(core.ModuleForm); !ok && !PlantOutsideForgotten {
					return outsideProvides(form, fp)
				}
			}
			found = append(found, libFragment{di, fp, pkg, forms})
			return nil
		})
		if err != nil {
			return nil, nil, err
		}
	}
	return found, misplaced, nil
}

// PlantOutsideForgotten reads what a library's file says outside its `provides` and forgets it, as before (TestALibrarySaysItsCallsWait).
var PlantOutsideForgotten bool

// outsideProvides refuses a form that a library's file has outside its `provides`, and says where it goes.
func outsideProvides(form core.TargetForm, fp string) error {
	f, ok := form.(core.SettingForm)
	if _, use := form.(core.UseForm); use {
		return fmt.Errorf("%s: a `use` stands outside the `provides`, whose declarations do not see it: write it inside the braces", fp)
	}
	switch {
	case ok && (f.Word == "window" || f.Word == "console"):
		return fmt.Errorf("%s: `%s` stands outside the `provides`, where it is not said of which target it is: write it inside the braces, before the calls it names", fp, f.Word)
	case ok:
		return fmt.Errorf("%s: `%s` is a target's, and a library says only what its own modules are: it is written in the target's own file", fp, f.Word)
	}
	return fmt.Errorf("%s: a form stands outside the `provides`, where it is of no target: a library says of a target what is inside the braces", fp)
}

// LibraryWalks counts the walks, so a test can see one serve a whole chain (TestALoadWalksTheLibraryOnce).
var LibraryWalks atomic.Int64

// loadProvides is the LIBRARY layer — target-system.md §8, and modules.md §6's
// `(provides …)`, specified since August and never parsed.
//
// ALGEBRAICALLY IT IS NOT A NEW THING. `(provides T M decl…)` is exactly
// `(target T (module M decl…))` written in a library file, so it needs no new
// operation, no new precedence and no new cell in the four-cell table: it is a
// target FRAGMENT, and §7.2 already says a target is the glue of its fragments.
// The only thing that changes is WHERE fragments are found.
//
// That is what makes a portable library with native fast paths a one-file job:
// `mylib/mylib.oro` holds the portable definitions, `mylib/go.oro` holds
// `(provides go …)`, and the library author never edits `targets/`.
//
// It is the LOWEST layer. A `provides` is a library's opinion about a host; the
// target's own files are the authority on that host, so if both name the same
// thing the target wins — which is `▷` with the library on the right.
//
// A FRAGMENT IS ITS PACKAGE'S (ADR 0184). The namespace is a forest of module
// paths (ADR 0025, 0166), each tree a package, the path's first segment; a
// file under a root r is the node of its path relative to r. A fragment
// `provides T M` belongs to M only where its file lies in M's package tree:
// `lib/io/go.oro` provides io, `lib/os/go.oro` os/host. A library may say what
// its own modules are on a host, and no other's. And between roots the
// nearer owns a package (▷, as the module resolver takes the first root that
// has a path). Walking each root whole and reading every fragment made the
// layer a function of the disk under the program's directory, not of the
// program: a copy of lib/ beside a source glued io twice, "io.print-line is
// declared twice" (templates-2026-11-26, the plan's item 3′). A fragment out
// of its package is not read, before it is parsed, and is named where its
// module is then found unbound (Misplaced).
func loadProvides(name string, found []libFragment, misplaced []placedAt) (*Target, []string, error) {
	out := &Target{Name: name, Types: map[string]string{}, Prims: OverlayOf(map[string]Prim{})}
	var from []string
	owner := map[string]int{} // a package's root, the nearest with a fragment of it
	for _, p := range misplaced {
		out.notePlaced(p.mod, p.fp)
	}
	for _, frag := range found {
		di, fp, pkg := frag.root, frag.fp, frag.pkg
		for _, form := range frag.forms {
			m, ok := form.(core.ModuleForm)
			if !ok || m.Target != name {
				continue
			}
			mod := m.Path
			if !PlantFragmentAnyPackage {
				if modulePackage(mod) != pkg {
					continue // another package's module: named by notePlaced
				}
				// the nearer root owns the package
				if r, ok := owner[modulePackage(mod)]; ok && r != di {
					continue
				}
				owner[modulePackage(mod)] = di
			}
			// A FRAGMENT IS A MODULE OF THE TARGET'S COLIMIT (ADR 0221): its forms are a module's, read by the module
			// table, so what a target's `module M { … }` may declare, `provides T M { … }` may. Its own loop took
			// host declarations, definitions and `use` and refused a set ("expected a host declaration").
			// A DECLARATION THAT DOES NOT LOAD IS AN ERROR HERE TOO (theories.md §10.1, D1).
			if PlantFragmentDispatch {
				for _, inner := range m.Items {
					out.noteMembers(inner, mod)
					switch f := inner.(type) {
					case *core.HostDecl:
						if err := out.declareHost(f, mod, fp); err != nil {
							return nil, nil, err
						}
					case core.DefForm:
						if err := out.defineIn(f.F, mod, fp); err != nil {
							return nil, nil, err
						}
					case core.PubForm:
						out.notePub(f, mod)
					case core.UseForm:
						if err := out.defineIn(f.F, mod, fp); err != nil {
							return nil, nil, err
						}
					default:
						return nil, nil, fmt.Errorf("%s: expected a host declaration", fp)
					}
				}
			} else if err := declareModuleForm(out, core.ModuleForm{Path: mod, Items: m.Items}, "", fp); err != nil {
				return nil, nil, err
			}
			from = append(from, fp)
		}
	}
	for m, fs := range out.Defs {
		for i := range fs {
			fs[i].Fragment = true
		}
		out.Defs[m] = fs
	}
	if out.Prims.Len() == 0 && len(out.Defs) == 0 {
		if len(out.Misplaced) > 0 {
			return &Target{Name: name, Types: map[string]string{}, Prims: OverlayOf(map[string]Prim{}),
				Misplaced: out.Misplaced}, nil, nil
		}
		return nil, nil, nil
	}
	return out, from, nil
}

// filePackage is the package of the node a file is under its root: its
// path's first segment, a top-level file's name without `.oro`.
func filePackage(root, fp string) string {
	rel, err := filepath.Rel(root, fp)
	if err != nil {
		return ""
	}
	rel = filepath.ToSlash(rel)
	if i := strings.Index(rel, "/"); i >= 0 {
		return rel[:i]
	}
	return strings.TrimSuffix(rel, ".oro")
}

// modulePackage is a module path's package, its first segment.
func modulePackage(m string) string {
	if i := strings.Index(m, "/"); i >= 0 {
		return m[:i]
	}
	return m
}

// notePlaced records a fragment of module m found out of its package, in
// file fp: not read, and named if m is found unbound.
func (tg *Target) notePlaced(m, fp string) {
	if tg.Misplaced == nil {
		tg.Misplaced = map[string][]string{}
	}
	tg.Misplaced[m] = append(tg.Misplaced[m], filepath.ToSlash(fp))
}

// PlantFragmentDispatch reads a fragment by its own loop, as before ADR 0221: a host declaration, a definition or `use`,
// and a set refused (TestAFragmentIsAModule).
var PlantFragmentDispatch bool

// PlantFragmentAnyPackage reads a fragment wherever it lies, as before: a copy
// of lib/ beside a source glues io twice (TestAFragmentIsItsPackages).
var PlantFragmentAnyPackage bool

// SearchPath is the layer chain a driver hands LoadTargetLayers — target-system.md
// §7.2, and deliberately the same shape a module search path has. NEAREST FIRST:
// the program's own directory, then the `-targets` entries.
//
// A LAYER NAMED ON THE COMMAND LINE MUST EXIST. The loader's rule is right for
// the algebra — an absent layer is the identity of the override chain ▷, and
// TestAnAbsentLayerIsTheIdentity keeps it so — but a directory a person TYPED
// that does not exist is a mistake, and the loader cannot tell typed from
// implied. It hid one (assessment-2026-09-23 §3.6): Git Bash converted only part
// of `-targets a;b`, the first layer named nothing, and a missing binding was
// diagnosed as an override bug that was not there. A layer that exists and lacks
// the target still contributes nothing, as before.
func SearchPath(entry, extra string) ([]string, error) {
	dirs := []string{filepath.Dir(entry)}
	for _, d := range filepath.SplitList(extra) {
		if d == "" {
			continue
		}
		if st, err := os.Stat(d); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("%q is named as a folder of targets and is not a directory; a layer named on the "+
				"command line must exist (an absent one would be skipped silently)", d)
		}
		dirs = append(dirs, d)
	}
	return dirs, nil
}

// LoadTargetLayers builds `Δ_T = L₁ ▷ L₂ ▷ … ▷ Lₖ` — target-system.md §7.2.
//
// A target used to be ONE directory: `filepath.Join(dir, name)`, while modules
// got a genuine search path that already included the source's own directory.
// So a library could live beside the program and a target could not, and
// pointing `-targets` elsewhere REPLACED the built-ins rather than adding to
// them. That was not a decision anywhere; it was one call to `filepath.Join`
// that was never generalised.
//
// The rule is the two operations used exactly once each: **glue within a layer,
// override between layers**. Within a directory the files must agree and their
// order cannot matter; between directories the nearer one wins and is allowed to
// disagree, which is what lets a project replace a built-in binding deliberately
// and say so.
//
// `dirs` is nearest first. A layer that does not have this target contributes
// nothing — an absent layer is the empty fragment, which is `⊔`'s identity, so
// there is no special case for it.
func loadTargetLayers(name string, dirs []string, libDirs ...[]string) (*Target, error) {
	return loadPart(nil, nil, name, dirs, libDirs...)
}

// loadPart is loadTargetLayers of what a part reads (loadpart.go), nil the whole.
func loadPart(on *core.Folders, of *part, name string, dirs []string, libDirs ...[]string) (*Target, error) {
	var out *Target
	var found []string
	im := core.NewImports() // one load: its reader's imports memoized (core.Imports)
	im.Folders = on
	if of != nil {
		im.Without, im.Text = of.without, of.text
	}
	for i, d := range dirs {
		if d == "" {
			continue
		}
		p := filepath.Join(d, name)
		frag, err := loadFragment(im, p)
		if err != nil {
			if os.IsNotExist(err) {
				continue // this layer does not have it
			}
			return nil, err
		}
		if err := frag.glueIn(im, dirs[i:], p, map[string]bool{name: true}); err != nil {
			return nil, err
		}
		found = append(found, p)
		if out == nil {
			out = frag
			continue
		}
		if frag.Name != out.Name {
			return nil, fmt.Errorf("%s declares target %q, but %s declares %q — the layers of "+
				"one target must agree on its name", p, frag.Name, found[0], out.Name)
		}
		if err := out.combine(frag, p, override); err != nil {
			return nil, err
		}
	}
	// THE LIBRARY LAYER, LAST. See loadProvides: a `(provides T M …)` block is a
	// target fragment that happens to live in a library file, so it joins the
	// same chain — at the bottom, because the target's own files are the
	// authority on the target.
	// A FRAGMENT OF A GLUED THEORY IS A FRAGMENT OF THE GLUING (ADR 0122;
	// target-system.md §2.1's ⊔): a library's `provides win32 M` serves every
	// member that glues win32, so the provides read are the target's own name's
	// and each glued name's.
	provNames := []string{name}
	if out != nil && !PlantProvidesOwnNameOnly {
		for _, g := range out.Glue {
			if g != name {
				provNames = append(provNames, g)
			}
		}
	}
	misplaced := map[string][]string{}
	walked := make([][]libFragment, len(libDirs))
	outOf := make([][]placedAt, len(libDirs))
	for li, lds := range libDirs {
		found, mis, err := libraryFragments(im, lds)
		if err != nil {
			return nil, err
		}
		walked[li], outOf[li] = found, mis
	}
	for _, pn := range provNames {
		for li := range libDirs {
			lib, _, err := loadProvides(pn, walked[li], outOf[li])
			if err != nil {
				return nil, err
			}
			if lib == nil {
				continue
			}
			lib.Name = name
			// A MODULE'S MISPLACED FRAGMENTS ARE A SET OF FILES: each layer name in the chain is told of the same ones, so a target
			// gluing a second layer (`glue theory`) named one twice
			for m, fs := range lib.Misplaced {
				for _, f := range fs {
					if !slices.Contains(misplaced[m], f) {
						misplaced[m] = append(misplaced[m], f)
					}
				}
			}
			if lib.Prims.Len() == 0 && len(lib.Defs) == 0 {
				continue
			}
			if out == nil {
				out = lib
				continue
			}
			if err := out.combine(lib, "a library's `provides "+pn+" … { … }`", override); err != nil {
				return nil, err
			}
		}
	}
	if out != nil {
		out.Misplaced = nil
		for m, fs := range misplaced {
			for _, f := range fs {
				out.notePlaced(m, f)
			}
		}
	}
	if out == nil {
		return nil, fmt.Errorf("no target %q on the search path: looked in %s",
			name, strings.Join(dirs, string(filepath.ListSeparator)))
	}
	sort.Strings(out.Names)
	for _, lds := range libDirs {
		out.LibDirs = append(out.LibDirs, lds...)
	}
	// And with none given, the `lib` beside a layer's `targets`, as LoadTarget
	// does: the library path only feeds a retraction here, since a library's
	// own (provides …) fragments are read from the directories the caller named.
	if len(out.LibDirs) == 0 {
		for _, d := range dirs {
			out.LibDirs = append(out.LibDirs, siblingLib(d)...)
		}
	}
	out.ownLibs(dirs)
	out.Dirs = slices.Clone(dirs)
	if of != nil {
		out.part, out.cut, out.base, out.own = true, of.cut, of.base, of.own
	}
	if err := out.finish(func(err error) error { return err }); err != nil {
		return nil, err
	}
	out.sealLoad()
	if err := out.declaredSets(); err != nil {
		return nil, err
	}
	return out, nil
}

// coreNames are the names the LANGUAGE owns. A target may not declare any of
// them, and `if` is injected into every target by addCore. The connectives
// are no names of the language's (ADR 0160): `&&`, `||` and `!` are `if`.
var coreNames = map[string]bool{
	"if": true,
	// A range on a TERM. A target may not declare it for the same reason it may
	// not declare `if`: it is the language's, and the compiler finds what it
	// means on each host — which here is nothing, since it is erased.
	core.AscribeName: true,
	// The discard, which the reducer erases (spec/errors.md §7.3).
	core.IgnoreName: true,
	// `let` and `loop` for the same reason `if` is here, generalised late.
	// A construct promoted to the LANGUAGE works on every target and the
	// compiler finds the implementation; a target neither declines it nor
	// declares it. The capability graph is for target-native names, where
	// "this target cannot do it" is a true answer a program can be told.
	"loop": true,
	// `=` is integer equality, and it is here because `match` desugars to it
	// (core/read.go). The language has no GENERAL equality — floats have NaN,
	// which is not an equivalence relation, and strings have no portable
	// comparison — but equality on a FINITE type is portable and total, and a
	// match guard is exactly that: an integer against a literal.
	//
	// It is `=` rather than `==`, and rather than the `tag=` it was first built
	// as.
	//
	// CORRECTION, 2026-08-25. The reason first recorded for rejecting `==` was
	// that JavaScript had already taken the name. That is FALSE and was never
	// checked: `tg.Prims` is keyed by the QUALIFIED name, so `js.==` and a bare
	// `==` are different keys and would coexist exactly as `=` and `go.==` do
	// today. There was no collision to avoid.
	//
	// What survives is a legibility argument, which is weaker and is stated as
	// such: a program holding both `==` (strict, the language's) and `js.==`
	// (loose, the host's) spells two different operations almost identically,
	// and `=` cannot be misread that way. `=` is also what Scheme, Clojure, SQL
	// and mathematics use for equality.
	//
	// Not `tag=`, and this reason is unaffected: a name should say what an
	// operation IS rather than what it is for — `(when (= (go.% v 2) 1))` is not
	// comparing a tag — and the honesty a narrow name was buying is better
	// bought by the REFUSAL, which can explain itself where a name cannot.
	"=": true,
	// TABLES. A table is a function with a known finite domain (tables.md), so
	// `array` and `table` are its two presentations — a graph and a rule — and
	// `len` is its domain bound. Indexing needs no name at all, because it is
	// APPLICATION.
	//
	// These are the language's for the same reason `if` is: a construct promoted
	// to the language works on every target and the compiler finds the
	// implementation. A target may not decline one and may not declare one.
	//
	// There is no collision with a host's own `len`. `tg.Prims` is keyed by the
	// QUALIFIED name, so `go.len` — which works on maps and channels too, and
	// stays reachable — and a bare `len` are different keys.
	"array": true, core.TableName: true, "len": true,
	// CONCATENATION, which is the free monoid's operation and therefore the
	// only string operation that is not derived from something else
	// (string-operations.md §1). `empty` needs no name at all: it is `""`, the
	// identity, and a literal already denotes it.
	//
	// A target may not declare it under this name for the reason it may not
	// declare `if`: the language owns it, and the compiler finds each host's own
	// spelling — which on three of the four is `+` on their string type.
	core.ConcatName: true,
	// AND THE GENERATOR INJECTION, η : Scalar → Scalar*, which the free monoid's
	// universal property is stated in terms of — `f*(⟨c⟩) = f(c)` mentions the
	// one-scalar string, so it is part of the structure rather than an extra
	// (string-operations.md §1).
	//
	// With `concat` and `""` it is enough to BUILD any string, which is what a
	// renderer does. Going the other way — a whole table of scalars at once — is
	// `alloc`'s inverse and is not built, because nothing has needed it.
	"string-of": true,
	// AND ¬ν, the C strings' predicate (ADR 0091): the kernel of the monoid
	// homomorphism ν : Σ* → (𝔹, ∨) true exactly on U+0000.
	"nulfree": true,
	// AND ι : (B₇)* ↪ Σ*, ASCII's inclusion (ADR 0095): the free monoid on
	// the scalars below 128 is a submonoid of Σ*, and its words are tables of
	// those scalars, so a renderer's digits become text at once.
	"ascii": true,
	// AND V, THE VALID UTF-8 (ADR 0112): V is recognized by the transition
	// monoid of Table 3-7's automaton. UTF-8 is an isomorphism of monoids
	// Σ* ≅ V (ADR 0187): utf8-encode is e : Σ* → V, injective and monotone,
	// and utf8-decode its inverse d = e⁻¹ : V → Σ*, partial on B*, V its domain.
	"utf8-valid":  true,
	"utf8-decode": true,
	"utf8-encode": true,
	// THE WRITE SIDE — ADR 0018. Values are immutable; mutation exists only
	// inside `build`, whose buffer is linear and is frozen on the way out.
	//
	//	(alloc t)               a rule, in memory. GATHER — pure, parallel.
	//	(build n (fn (b) …))    a scoped mutable buffer. SCATTER — sequential.
	//	(set b i v)             a store; consumes b, returns b.
	//
	// `(table n f)` is a gather and cannot express a scatter, so the sieve,
	// in-place sorting, histograms, union-find and general dynamic programming
	// are inexpressible portably AT ANY SPEED without this. That is what
	// decided ADR 0018 — expressiveness, not the 2.7x.
	"alloc": true, core.BuildName: true, "set": true,
	"map": true, "build-map": true, core.InsertName: true, "keys": true,
}

// coreStructural is what addCore injects: the language's own constructs, with
// the structural KIND each backend already implements.
var coreStructural = []Prim{
	{Name: "if", Kind: "cond", Pure: true},
	{Name: "loop", Kind: "iterate", Pure: true},
	// A RANGE ON A TERM (core.AscribeName). `(the "int 0 …" e)` says what set
	// the value of `e` is in, and it exists because a declaration on a signature
	// is a boundary that whole-program reduction removes: a range the analysis
	// cannot re-derive has nowhere else to live.
	//
	// It is ERASED at emission — it carries a range and nothing else, and the
	// runtime enforcement of a declared bound is `big-fit` and the limb rung's
	// `guard`, both of which already exist. Pure, because it is the identity on
	// every value it accepts.
	{Name: core.AscribeName, Kind: "ascribe", Args: []string{"string", "any"}, Pure: true},
	// A TYPING MARK (core.TypingName, ADR 0137): an unread binding's claim,
	// decided by the type checker and erased by ir.Entry before lowering.
	{Name: core.TypingName, Kind: "typing", Args: []string{"string", "any", "any"}, Pure: true},
	// A CELL A HOST WRITES (spec/local.md §5): a reference to a fresh copy of a
	// value, or to a type's zero, and the value a reference holds. IMPURE, so
	// the effect discipline keeps each on its side of the call that writes
	// through it (ADR 0010); the cell translation is the only thing that
	// writes them, and a program cannot (a `#` name).
	{Name: core.RefName, Kind: "cell-ref", Args: []string{"any"}},
	{Name: core.FreshName, Kind: "cell-fresh", Args: []string{"string"}},
	{Name: core.DerefName, Kind: "cell-get", Args: []string{"any"}},
	{Name: core.StoreRefName, Kind: "cell-set", Args: []string{"any", "any"}},
	// A table's two presentations and its domain bound (tables.md §2). Pure:
	// a table is a value, and reading one has no effect — which is what
	// separates `(array V)` from ADR 0018's `(buffer V)`, whose reads are impure
	// precisely so that stores stay ordered.
	{Name: "array", Kind: "array", Pure: true},
	{Name: core.TableName, Kind: "table", Pure: true},
	{Name: "len", Kind: "len", Pure: true},
	// A MAP LITERAL — a table given by its graph, where the index set is not
	// implicit so the graph carries both columns (maps.md §3.1).
	//
	// Pure, for `array`'s reason: it is a value and reading one has no effect.
	// It overloads `map` between the type language and the term language
	// exactly as `array` already does, disambiguated by position — a type only
	// ever appears in a `sig` or a `prim`, which read syntax rather than terms.
	{Name: "map", Kind: "map", Pure: true},
	// IMPURE, all three, and that is the sequencing mechanism rather than an
	// omission. ADR 0010 never substitutes an impure argument, which denies
	// contraction (no duplicated store), weakening (no dropped store) and
	// exchange (no reordered store) — the three properties a mutable buffer
	// needs, and they were built for `print-line`.
	//
	// `alloc` and `build` are impure because they ALLOCATE: duplicating one
	// duplicates the allocation. ADR 0018 calls `alloc` pure in the
	// referential-transparency sense, which is true and is not the property β
	// needs here.
	// THEIR LENGTHS: `build` makes a buffer as long as its count; `alloc` and `set`
	// pass their argument's length through. Without that a program cannot prove its
	// own index. The laws are the prover's, for the IR's operations (ir/prove.go's
	// lengths); these declarations stated them too until owedsweep-2026-12-10, and
	// removed nothing changed anywhere: one law, one statement.
	{Name: "alloc", Kind: "table-alloc", Names: []string{"t"}},
	{Name: core.BuildName, Kind: "table-build", Names: []string{"n", "f"}},
	{Name: "set", Kind: "table-set", Names: []string{"c", "i", "x"}},
	// A MAP BUFFER and its store (maps.md §3.3). Identical in discipline to
	// `build`/`set` and impure for the same reasons — allocation for the first,
	// sequencing for the second.
	//
	// arrays-revisited.md §6 derives rather than chooses this: the discipline
	// is about ALIASING, and aliasing does not care what the index set is. So a
	// growing map is ADR 0018's linear buffer with `I = S ⊆ K` instead of
	// `I = Fin n`, and `occurrences` is the check, unchanged.
	//
	// `build-map` takes a CAPACITY, and that is the load-bearing decision of
	// maps.md §6 rather than a performance hint: windows ships no map, a
	// growing hash table must rebuild into a larger allocation, and that is not
	// expressible. Letting three hosts grow and windows not is an OBSERVABLE
	// disagreement, which is a Tier 2 construct in the core.
	//
	// No LengthOf on `insert`: `|dom m|` after an insert is `|dom m|` or one
	// more, because whether the key was already present is a fact about the
	// input (growth.md §1.1). Append keeps an equation; insert keeps only an
	// interval, and claiming the equation here would be unsound.
	{Name: "build-map", Kind: "map-build"},
	// AN INSERT ADDS AT MOST ONE KEY, len(m) <= len(m′) <= len(m) + 1 (maps.md §6,
	// hamza's B′): the prover's own rule for the IR's insert (ir/prove.go), stated
	// there alone (readers-2026-12-10).
	{Name: core.InsertName, Kind: "map-insert", Names: []string{"m", "k", "v"}},
	// m[k ↦ ⊥], `remove(m, k)` (ADR 0279, 0288): len(m) - 1 <= len(m′) <= len(m)
	{Name: core.RemovedName, Kind: "map-remove", Names: []string{"m", "k"}},
	{Name: core.RemoveName, Kind: "remove-call", Names: []string{"m", "k"}},
	// `keys : Map K V → Array K`, IN ASCENDING KEY ORDER, and both halves are
	// derived rather than chosen (maps.md §7).
	//
	// The result is an `Array`, whose index set is `Fin n` and therefore
	// ORDERED, so producing one from an unordered index set requires supplying
	// an order — and the only order available canonically is the one on K
	// itself. A host's iteration order is not canonical: Go randomises on
	// purpose, JavaScript specifies its own, Java leaves it unspecified. So
	// sorting by ≤_K is what makes `keys` the same on four hosts, precisely
	// because it ignores all four.
	//
	// Insertion order is the other candidate and the algebra rules it out: a
	// map is a SET, it has no insertion order, and keeping one would mean
	// storing it.
	//
	// PURE — it is a value, like `array` and `len`.
	{Name: "keys", Kind: "map-keys", Pure: true},
}

// eqSpellings are how a target may spell integer equality, most preferred
// first. `addCore` finds one and gives `=` its emission — so `=` is the
// LANGUAGE's name for the equality the target already has, rather than a second
// implementation of it. JavaScript is why the list is ordered: it declares both
// `===` and `==`, and a tag test wants the strict one.
var eqSpellings = []string{"===", "==", "sete"}

// addCore gives every target the conditional.
//
// `if` was declared by each of eleven target files, identically, while
// `core/read.go` already emitted the name when desugaring a loop — so a target
// that spelled it anything else would have compiled straight-line code and
// failed on every loop. It is the language's (ADR 0017), and the backends still
// implement it: `cond` remains a structural KIND, it is just no longer a
// structural DECLARATION.
//
// `let` and `loop` are here for exactly that argument, generalised late. The
// reader desugars `let`, `seq` and `loop` into applications of those precise
// names, so a target spelling either differently breaks every program — the
// declaration could only ever be written one way and was a fiction. It was 22
// identical lines across eleven files that a third-party author could forget,
// and forgetting one made an ADR 0015 language construct silently unavailable.
//
// The general rule: a construct promoted to the language works on EVERY target
// and the compiler finds the implementation. A target may not decline one, and
// may not declare one either.
func (tg *Target) addCore() {
	for _, p := range coreStructural {
		if _, have := tg.Prims.Get(p.Name); have {
			continue
		}
		tg.SetPrim(p.Name, p)
		tg.Names = append(tg.Names, p.Name)
	}
	// `=` is integer equality, and it is injected because `match` desugars to
	// it (core/read.go). The language has no GENERAL equality — `==` is
	// target-native on all four and disagrees on floats and strings — but
	// equality on a FINITE type is portable and total, and a match guard is
	// exactly that: a tag against a literal.
	//
	// Its emission is the target's own, found rather than written twice.
	if _, have := tg.Prims.Get("="); !have {
		if eq, ok := tg.lookup("=", tg.findEq); ok {
			eq.Name = "="
			eq.Args = []string{"int", "int"}
			eq.Result = "bool"
			eq.Pure = true
			tg.SetPrim("=", eq)
			tg.Names = append(tg.Names, "=")
		}
	}
	// CONCATENATION, found the way `=` is found.
	//
	// It is the free monoid's operation (string-operations.md §1) and the only
	// string operation that does not factor through something else — `length`,
	// `=` and every encoding are folds, and `empty` is the literal `""`.
	//
	// A target that has no string type declares none, and a program using it
	// there is refused by name — the same answer JavaScript gives for the
	// `checked` primitive it does not declare.
	if _, have := tg.Prims.Get("string-of"); !have {
		if c, ok := tg.lookup("string-of", func() (Prim, bool) { return tg.findBySpelling("string-of", 1) }); ok {
			c.Name = "string-of"
			c.Args = []string{"int"}
			c.Result = "string"
			c.Pure = true
			tg.SetPrim("string-of", c)
			tg.Names = append(tg.Names, "string-of")
		}
	}
	if _, have := tg.Prims.Get("nulfree"); !have {
		if c, ok := tg.lookup("nulfree", func() (Prim, bool) { return tg.findBySpelling("nulfree", 1) }); ok {
			c.Name = "nulfree"
			c.Args = []string{"string"}
			c.Result = "bool"
			c.Pure = true
			tg.SetPrim("nulfree", c)
			tg.Names = append(tg.Names, "nulfree")
		}
	}
	if _, have := tg.Prims.Get("utf8-valid"); !have {
		if c, ok := tg.lookup("utf8-valid", func() (Prim, bool) { return tg.findBySpelling("utf8-valid", 1) }); ok {
			c.Name = "utf8-valid"
			c.Result = "bool"
			c.Pure = true
			tg.SetPrim("utf8-valid", c)
			tg.Names = append(tg.Names, "utf8-valid")
		}
	}
	if _, have := tg.Prims.Get("utf8-decode"); !have {
		if c, ok := tg.lookup("utf8-decode", func() (Prim, bool) { return tg.findBySpelling("utf8-decode", 1) }); ok {
			c.Name = "utf8-decode"
			c.Result = "string"
			c.Pure = true
			tg.SetPrim("utf8-decode", c)
			tg.Names = append(tg.Names, "utf8-decode")
		}
	}
	// e, the decode's inverse: total on Σ*, its image V its `ensure`
	if _, have := tg.Prims.Get("utf8-encode"); !have {
		if c, ok := tg.lookup("utf8-encode", func() (Prim, bool) { return tg.findBySpelling("utf8-encode", 1) }); ok {
			c.Name = "utf8-encode"
			c.Args = []string{"string"}
			c.Pure = true
			tg.SetPrim("utf8-encode", c)
			tg.Names = append(tg.Names, "utf8-encode")
		}
	}
	if _, have := tg.Prims.Get("ascii"); !have {
		if c, ok := tg.lookup("ascii", func() (Prim, bool) { return tg.findBySpelling("ascii", 3) }); ok {
			c.Name = "ascii"
			c.Result = "string"
			c.Pure = true
			tg.SetPrim("ascii", c)
			tg.Names = append(tg.Names, "ascii")
		}
	}
	if _, have := tg.Prims.Get(core.ConcatName); !have {
		if c, ok := tg.lookup(core.ConcatName, func() (Prim, bool) { return tg.findBySpelling("concat", 2) }); ok {
			c.Name = core.ConcatName
			c.Args = []string{"string", "string"}
			c.Result = "string"
			c.Pure = true
			tg.SetPrim(core.ConcatName, c)
			tg.Names = append(tg.Names, core.ConcatName)
		}
	}
	// AND THE REST OF INTEGER ARITHMETIC, on exactly `=`'s argument.
	//
	// `=` was promoted because equality on a finite type is portable and total.
	// So is addition inside ADR 0012's window, and so is every operator below —
	// [integers.md](../docs/spec/integers.md) asked the eleven questions on all
	// four hosts and found them to AGREE on everything inside it: division
	// truncates toward zero, the remainder takes the dividend's sign, and
	// `(a/b)*b + a%b == a`.
	//
	// Until this, `=` was the only integer operator the language owned, and
	// every "portable" claim in the repository was really a claim about `go.+`.
	// A program could not add two numbers without naming a host.
	//
	// Found rather than written twice, so the emission, the `where` on
	// division, and the `checked` variant ADR 0019 selects all come from the
	// target's own declaration.
	for _, op := range langOps {
		if _, have := tg.Prims.Get(op.name); have {
			continue
		}
		n := op.arity
		if n == 0 {
			n = 2
		}
		if p, ok := tg.lookup(op.name, func() (Prim, bool) { return tg.findOpBySpelling(op.spellings, op.result, n) }); ok {
			p.Name = op.name
			p.Args = []string{"int", "int"}[:n]
			if op.result != "" {
				p.Result = op.result
			}
			p.Pure = true
			tg.SetPrim(op.name, p)
			tg.Names = append(tg.Names, op.name)
		}
	}
	// THE POWER IS THE LANGUAGE'S (ADR 0185): xⁿ, the monoid homomorphism of
	// (ℕ, +, 0) into (ℤ, ·, 1), defined where n ≥ 0. No host's operation is
	// it on the integers (Go and the JVM have none, JavaScript's `**` rounds),
	// so no target declares it, as none declares `round`: the IR decides it as
	// one operation and expands it by square-and-multiply (ir/pow.go). Its
	// declaration here carries the `where` every call owes.
	tg.powerErr = tg.declareLanguagePower()
	// ARBITRARY PRECISION, THE RUNG ABOVE THE HOST'S WORD.
	//
	// ADR 0019's third escape: a range declared ABOVE the portable window
	// promotes that value to arbitrary precision. Found by spelling exactly the
	// way `=` and `+` are, so a target says how it does it in its own file and
	// nothing here learns that Go allocates a receiver or that Java's is
	// immutable.
	//
	// A TARGET MAY DECLINE THIS ONE, and that is not the exception to CLAUDE.md's
	// rule about language constructs. `int` is ADR 0012's window and every target
	// provides it; ABOVE the window there is no portability claim to keep, so a
	// missing bignum is the capability model answering — the same answer the
	// `checked` primitive already gives on JavaScript, which declares none.
	// windows declares none here, and ADR 0019 already says what it owes: a
	// bignum written in Oroboros, the way win/map is.
	// THE UNSIGNED WORD's operations (emit/wordsel.go), found by spelling the
	// way the bignum's are: a target that realizes U says how its host computes
	// on it, and nothing here learns that Go spells the conversion `uint64(x)`.
	for _, op := range wordOps {
		if _, have := tg.Prims.Get(op); have {
			continue
		}
		if p, ok := tg.lookup(op, func() (Prim, bool) { return tg.findBySpelling(op, wordOpArity(op)) }); ok {
			p.Name, p.Pure = op, true
			tg.SetPrim(op, p)
			tg.Names = append(tg.Names, op)
		}
	}
	// THE CRASH, `abandon` (spec/errors.md §8): crash : E → 0, which `expect`
	// expands into. Found by spelling like everything above, so each target
	// says how its host ends a process: panic, throw, ExitProcess. Impure, so
	// it is never moved, duplicated or dropped (ADR 0010).
	if _, have := tg.Prims.Get("abandon"); !have {
		if p, ok := tg.lookup("abandon", func() (Prim, bool) {
			for _, p := range tg.spelled("abandon") {
				if len(p.Args) == 1 {
					return p, true
				}
			}
			return Prim{}, false
		}); ok {
			p.Name, p.Pure = "abandon", false
			tg.SetPrim("abandon", p)
			tg.Names = append(tg.Names, "abandon")
		}
	}
	for _, op := range bigOps {
		if _, have := tg.Prims.Get(op.name); have {
			continue
		}
		if p, ok := tg.lookup(op.name, func() (Prim, bool) { return tg.findBySpelling(op.name, op.arity) }); ok {
			p.Name = op.name
			// PURITY IS NOT UNIFORM HERE, and forcing it was a bug the moment
			// the destination forms existed: `big+` allocates a fresh result and
			// reads nothing it can change, but `big+!` WRITES INTO its first
			// argument. Declaring that pure would let the reducer substitute one
			// call into two places, and both would write the same object — which
			// is exactly what ADR 0010's effect discipline exists to prevent.
			p.Pure = op.pure
			tg.SetPrim(op.name, p)
			tg.Names = append(tg.Names, op.name)
		}
	}
	sort.Strings(tg.Names)
}

// bigOps is the arbitrary-precision surface a target may declare. The names are
// the language's; each target spells the operation its own way.
//
// It is the SAME set as langOps plus `=`, plus two conversions — and the
// conversions go one way only. `big-of` widens a word to a bignum; there is no
// narrowing, because unbounded-rung.md §3 is that the promotion is a WIDENING
// and not a refinement, so a value that may leave the machine word cannot
// silently be used where an `int` is required. `decimal` exists because a value
// past 2^53 cannot be printed as an `int` on any of the four hosts.
// IsBigOp says a name is one of the IR's own bignum operations (bigOps), which
// the rung above the word introduces, as against a program's call of a host
// operation: a fit or a carry trap whose checked form is its meaning
// (ir/realize.go).
func IsBigOp(name string) bool {
	for _, b := range bigOps {
		if b.name == name {
			return true
		}
	}
	return false
}

var bigOps = []struct {
	name  string
	arity int
	pure  bool
}{
	{"big+", 2, true}, {"big-", 2, true}, {"big*", 2, true}, {"big/", 2, true}, {"big%", 2, true},
	{"big<", 2, true}, {"big<=", 2, true}, {"big>", 2, true}, {"big>=", 2, true}, {"big=", 2, true},
	{"big-of", 1, true}, {"decimal", 1, true},
	// and its retraction r : ℤ ⇀ S, used only where the value is proven in S
	// (ADR 0079 item 4): not a narrowing of a value that may leave the word,
	// which unbounded-rung.md §3 forbids, but the identity on S
	{"big-word", 1, true},
	// and the retraction onto the unsigned word, ℤ ⇀ U, where the value is proven in it (integers.md §1a)
	{"big-unsigned", 1, true},
	// and, on a target whose unsigned word is a pair (JavaScript's), a value of
	// U held exactly at a host's parameter of any type: its decimal string, as
	// `pair-box` gives it on the digits (ADR 0151)
	{"big-box", 1, true},
	// ADR 0082's operations on ℤ, 2-adic: and, or, xor, not, a·2ᵏ and ⌊a/2ᵏ⌋
	// with k a word, and the Euclidean remainder (ir/big.go's bigBit)
	{"big&", 2, true}, {"big|", 2, true}, {"big⊕", 2, true}, {"big~", 1, true},
	{"big<<", 2, true}, {"big>>", 2, true}, {"big-mod", 2, true},

	// `big-of-small` is deliberately NOT here. No target declares it: it is a
	// marker the representation pass writes and the fixed-limb lowering removes
	// before anything else looks, saying that a widened word is small enough to
	// be a limb multiplier (emit/bigrep.go's widenTo).

	// THE DESTINATION FORMS, where the first argument is the object written
	// into. A target that cannot mutate its bignum declares none of these, and
	// that is a fact about the host: `java.math.BigInteger` is immutable and
	// JavaScript's `BigInt` is a primitive, so on two of the three hosts that
	// HAVE a bignum the careful hand-written form does not exist either.
	{"big+!", 3, false}, {"big-!", 3, false}, {"big*!", 3, false},
	{"big/!", 3, false}, {"big%!", 3, false}, {"big-of!", 2, false},

	// THE REMAINDER BY A MACHINE WORD, WHOSE RESULT IS A WORD. `a % k` with
	// 0 <= a and 0 < k <= 2^53 is under k, so the answer fits the portable
	// window — that is a fact about the ARITHMETIC and not about anyone's
	// representation, so it must hold on all of them.
	//
	// Without it the two rungs disagreed about which programs type-check:
	// `(sig digit ((a (int 0 (pow 2 200)))) int)` with body `(% a 100000000)`
	// was accepted on the fixed-limb rung, where the loop naturally returns a
	// word, and refused on the host's bignum, where `big%` yields a bignum
	// against a declared `int`. Selecting a representation would then change
	// which programs are LEGAL, which is ADR 0009 at the representation
	// boundary — the same thing `big-fit` exists to prevent for the bound.
	//
	// It is not a new kind of thing: `big<` is already a big operation with a
	// non-big result. And it is what DECIMAL RENDERING is made of, since
	// printing needs each digit group as a word.
	{"big%-small", 2, true},

	// THE DECLARED BOUND, ENFORCED ON THE HOST'S OWN BIGNUM. `(big-fit x k)` is
	// x when x needs at most k bits and a trap otherwise.
	//
	// It exists because a bound is SEMANTICS and the representation is the
	// target's choice, so the two representations have to enforce the same
	// thing: the limb rung traps on its carry, and without this the host rung
	// would silently accept what the limb rung refuses. Then `(big-repr host)`
	// would not be a change of storage but a change of ANSWER, which is ADR
	// 0009's rule at the representation boundary.
	//
	// Bit length rather than the endpoint itself, because that is O(1) on all
	// three hosts that have a bignum where a full comparison costs what the
	// operation costs. See emit/biglimb.go's BigBound.
	//
	// The SIGN is part of the set (ADR 0029): `big-fit` is [0, 2ᵏ) and
	// `big-fit-signed` is (−2ᵏ, 2ᵏ), each exactly, on every host.
	{"big-fit", 2, false},
	{"big-fit-signed", 2, false},

	// THE FIXED-LIMB RUNG'S CARRY CHECK (targets/theory/limb.oro). Every target has it,
	// because every target can fail: `panic`, `throw`, `throw`, `ud2`. It is
	// IMPURE — an operation that can end the program is not one to duplicate or
	// elide, which is exactly what ADR 0010's discipline is for.
	{"trap-if", 1, false},

	// A TEXT THAT GROWS (ir/growtext.go), where the host has one that is written at its end: made empty, written into, and read.
	{"text-grow", 0, false}, {"concat!", 2, false}, {"concat-char!", 2, false}, {"text-grown", 1, false},
	// and the text that a table which changes no more is (ir/sharetext.go)
	{"text-shared", 1, false},
}

// findBySpelling returns the target's own primitive whose UNQUALIFIED name is
// `want`, at the given arity. It is findOpBySpelling without the result-kind
// discrimination, which the big operators do not need: their names already say
// which is a comparison.
// spelled returns every primitive whose UNQUALIFIED name is `want`, in a
// DETERMINISTIC and principled order.
//
// THE EMITTED FILE MUST BE A FUNCTION OF ITS INPUT, and it was not. Five
// lookups here iterated `tg.Prims` — a Go map, whose range order is randomised
// — and returned the first match, so when a target declared one operation twice
// the winner was decided per run. `targets/js/` declares `concat` three times
// (the language's `%s + %s`, `js/Array.concat`, `js/String.concat`), and six
// identical `cmd/gen` runs over `examples/big/render.oro` produced TWO different
// programs. Every "byte-identical across N programs" claim in this repository
// rests on this not happening.
//
// The order is LEAST-QUALIFIED FIRST, then by name. That is not merely stable,
// it is the right preference: a name in the target's own core module is the
// operation, and the same name in a sub-module is a HOST API binding that
// happens to share it — overloading.md §3's distinction between a concept name
// and a method. `js.concat` beats `js/String.concat` for that reason and not
// because `.` sorts before `/`.
//
// A target declaring one operation twice is arguably ambiguous and could be
// refused. It is not, because both spellings here are correct and a refusal
// would make `targets/js/` illegal for declaring the String method it binds.
func (tg *Target) spelled(want string) []Prim {
	type cand struct {
		name string
		p    Prim
	}
	var cs []cand
	for name, p := range tg.Prims.All() {
		seg := name
		if i := strings.LastIndex(seg, "."); i >= 0 {
			seg = seg[i+1:]
		}
		if seg == want {
			cs = append(cs, cand{name, p})
		}
	}
	sort.Slice(cs, func(i, j int) bool {
		qi, qj := strings.Count(cs[i].name, "/"), strings.Count(cs[j].name, "/")
		if qi != qj {
			return qi < qj
		}
		return cs[i].name < cs[j].name
	})
	out := make([]Prim, len(cs))
	for i, c := range cs {
		out[i] = c.p
		out[i].key = c.name
	}
	return out
}

func (tg *Target) findBySpelling(want string, arity int) (Prim, bool) {
	for _, p := range tg.spelled(want) {
		if len(p.Args) == arity && p.Kind == "expr" {
			return p, true
		}
	}
	return Prim{}, false
}

// HasBig reports whether this target declares arbitrary-precision integers.
func (tg *Target) HasBig() bool {
	_, ok := tg.Prims.Get("big+")
	return ok
}

// HoldsZ says the target has a representation of ℤ: its own bignum, or, on a
// target that declares the limb rung, K(ℕ*), numerals of any length written in
// the language (ADR 0099). A target with neither cannot hold an unbounded set.
func (tg *Target) HoldsZ() bool { return tg.HasBig() || tg.BigRepr == "limbs" }

// langOps are the integer operators the LANGUAGE owns, with how a host may
// spell each — most preferred first, so a target that has both keeps the one
// its own programmers would write.
//
// BITWISE AND SHIFTS ARE DELIBERATELY ABSENT, and the reason is measured rather
// than cautious: JavaScript coerces both operands to **int32** for `& | ^ << >>`
// (and to uint32 for `>>>`), so `(2^32) & -1` is **0** on V8 and 4294967296 on
// Go, Java and x86 — an OBSERVABLE disagreement INSIDE ADR 0012's window.
// `targets/js/builtin.oro` says so already. They stay target-native, where a
// program using one has chosen its host. Promoting them conditionally, when a
// declared range fits int32, is a real design and is not made here.
//
// `/` and `%` carry whatever precondition the target declared — division by
// zero is a precondition, not a behaviour (integers.md §5) — because the host
// prim is copied wholesale rather than rebuilt.
// THE RESULT IS THE LANGUAGE'S AND NOT THE HOST'S, and that is a correction
// rather than a tidy-up. `targets/js` declares everything `any` on purpose —
// JavaScript has one number type — so the language's `+` inherited `any` there,
// and `emit/interval.go`'s transfer function ignores any operation whose result
// is not `int`. The consequence was that the analysis counted ZERO integer
// operations on JavaScript, and `Unbounded` returns success when there is
// nothing to prove.
//
// So ADR 0019's bounded-by-default was enforced on three targets and VACUOUS on
// the fourth — the one whose failure mode is SILENT PRECISION LOSS, which is the
// case the ADR's own headline example is about: fib(100) wraps on Go and the JVM
// and comes back 354224848179262000000 on V8. The refusal fired everywhere
// except where it mattered most.
//
// It is sound to say `int` here because these names are the LANGUAGE's:
// `addCore` already declares their arguments `(int int)`, and integers.md
// measured all four hosts agreeing on their meaning inside the window. Only the
// result had been left to whatever the host happened to say.
var langOps = []struct {
	name      string
	spellings []string
	result    string // the LANGUAGE's result type, not the host's
	arity     int    // 0 is 2
}{
	{"+", []string{"+", "add"}, "int", 2},
	{"-", []string{"-", "sub"}, "int", 2},
	{"*", []string{"*", "imul", "mul"}, "int", 2},
	{"/", []string{"idiv", "/"}, "int", 2},
	{"%", []string{"irem", "%", "rem"}, "int", 2},
	{"<", []string{"<", "setl"}, "bool", 2},
	{"<=", []string{"<=", "setle"}, "bool", 2},
	{">", []string{">", "setg"}, "bool", 2},
	{">=", []string{">=", "setge"}, "bool", 2},
	// THE BOOLEAN OPERATIONS, THE SHIFTS AND THE EUCLIDEAN REMAINDER (ADR 0082),
	// the 2-adic operations on ℤ. A word spelling comes first, so a target whose
	// own operator means something else declares the language's under it:
	// JavaScript's `&` is π₃₂ˢ of the and, so its language `&` is `and`, with a
	// realization per result window (realizations); Java's `>>` masks its count
	// by 63, so its language `>>` is `sar`.
	{"&", []string{"and", "&"}, "int", 2},
	{"|", []string{"or", "|"}, "int", 2},
	{"⊕", []string{"xor", "^"}, "int", 2},
	{"~", []string{"not", "~"}, "int", 1},
	{"<<", []string{"shl", "<<"}, "int", 2},
	{">>", []string{"sar", ">>"}, "int", 2},
	{"mod", []string{"emod"}, "int", 2},
}

// PowerName is the language's power, x ^ n (ADR 0185).
const PowerName = "^"

// declareLanguagePower gives the target the language's `^`, x ∈ ℤ, n ∈ ℕ,
// read as any declaration is so its `where` is the program's obligation, with
// no template: the IR realizes it (ir/pow.go).
func (tg *Target) declareLanguagePower() error {
	if _, have := tg.Prims.Get(PowerName); have {
		return fmt.Errorf("a target declares `^`, the language's power (ADR 0185): a target may not declare a language construct")
	}
	forms, err := core.ReadTargetFormsIn(nil, "fn `^`(x ∈ Int, n ∈ Int) (Int) pure where n >= 0 { host expr \"pow\" }", "<the language>", tg.Name)
	if err != nil {
		return err
	}
	if err := tg.declareHost(forms[0].(*core.HostDecl), "", "<the language>"); err != nil {
		return err
	}
	p, ok := tg.Prims.Get(PowerName)
	if !ok {
		return fmt.Errorf("the language's `^` was not declared")
	}
	p.Form, p.Kind = "", "pow"
	tg.SetPrim(PowerName, p)
	return nil
}

// findOpBySpelling returns the target's own two-argument integer operator.
//
// It demands an INTEGER operator specifically: a host that declares `+` for
// both ints and floats (JavaScript does, as `any`) is fine, but Go's `f+` must
// never be picked for `+`, and it is not, because the segment compared is the
// whole unqualified name.
func (tg *Target) findOpBySpelling(spellings []string, result string, n int) (Prim, bool) {
	for _, want := range spellings {
		for _, p := range tg.spelled(want) {
			if len(p.Args) != n || p.Kind != "expr" {
				continue
			}
			// The host's own result must agree with what the language expects:
			// a comparison yields a boolean and arithmetic does not. A host that
			// types everything `any` (JavaScript, on purpose) says nothing and
			// is accepted.
			if result == "bool" && p.Result != "bool" && p.Result != "any" {
				continue
			}
			if result != "bool" && p.Result == "bool" {
				continue
			}
			return p, true
		}
	}
	return Prim{}, false
}

// findEq returns the target's own integer equality, by spelling.
func (tg *Target) findEq() (Prim, bool) {
	for _, want := range eqSpellings {
		for _, p := range tg.spelled(want) {
			if len(p.Args) == 2 && p.Kind == "expr" {
				return p, true
			}
		}
	}
	return Prim{}, false
}

func loadTargetFile(im *core.Imports, path, name string) (*Target, error) {
	src, err := core.ReadSource(path)
	if err != nil {
		return nil, err
	}
	if text, ok := im.Text[path]; ok {
		src = []byte(text)
	}
	// K(ℕ*)'S PLANTED FAULTS are edits of its theory, read here as any target file is (natFaults, theorylibs-research)
	if PlantNatBase64 && strings.HasSuffix(filepath.ToSlash(path), "windows32/model.oro") {
		old := "    dbits = 32\n    kd = 9\n    kdd = 10\n"
		if strings.Count(string(src), old) != 1 {
			return nil, fmt.Errorf("PlantNatBase64 does not find windows32's K(ℕ*) parameter once in %s", path)
		}
		src = []byte(strings.Replace(string(src), old, "    dbits = 64\n    kd = 18\n    kdd = 20\n", 1))
	}
	// THE DOUBLE WORD'S: its faults edits of its theory, and PlantPairKernelHost JavaScript's kernel read as a host's
	if strings.HasSuffix(filepath.ToSlash(path), "theory/double.oro") {
		text, err := doubleFaults(string(src))
		if err != nil {
			return nil, err
		}
		src = []byte(text)
	}
	if PlantPairKernelHost && strings.HasSuffix(filepath.ToSlash(path), "js/js.oro") {
		old := "    width = 32\n    kernel = false\n"
		if strings.Count(string(src), old) != 1 {
			return nil, fmt.Errorf("PlantPairKernelHost does not find JavaScript's double-word parameter once in %s", path)
		}
		src = []byte(strings.Replace(string(src), old, "    width = 32\n    kernel = true\n", 1))
	}
	if strings.HasSuffix(filepath.ToSlash(path), "llvm/nat.oro") {
		text, err := natFaults(string(src))
		if err != nil {
			return nil, err
		}
		src = []byte(text)
	}
	// A LIBRARY'S FRAGMENT IS NO TARGET FILE: `provides T M { … }` is read from
	// the library path (loadProvides), and a layer's `T.oro` that holds one is
	// a fragment found in the wrong place, refused by name.
	if core.IsFragment(string(src)) {
		return nil, fmt.Errorf("%s holds a library's fragment (`provides T M { … }`), not a target's own forms; "+
			"a fragment is read from the library path", path)
	}
	// THE FILE'S FORMS, its abstract syntax (core/targetforms.go): the model is named by its directory, and every form is
	// glued in by the homomorphism parseTarget folds with
	forms, err := core.ReadTargetFormsIn(im, string(src), path, name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return parseTarget(name, forms, path)
}

// PlantLeftOutIsEmpty takes a folder nothing of which the program says for an empty one (TestAProgramSaysNothingOfItsOwnDeclarations).
var PlantLeftOutIsEmpty bool

// Backends is the finite closed set of code generators — target-system.md §1's
// `𝔅`. A backend emits control flow and binds variables, which is why a target
// file may not add one and why `(structural …)` is closed for the same reason.
//
// `llvm` prints LLVM IR for a triple (ADR 0080); the native targets are its
// triples, and MASM's `x86-64` retired at parity (ADR 0080 item 5).
var Backends = []string{"go", "js", "java", "llvm"}

// OwnPrinter is the backend of a target whose code a program of its own writes, from the IR's text (ADR 0315). No target file says this name: it says the program's.
const OwnPrinter = "printer"

func isBackend(n string) bool {
	for _, b := range Backends {
		if b == n {
			return true
		}
	}
	return false
}

// Library is D_T, the definitions this target contributes.
func (tg *Target) Library() core.TargetDefs { return tg.Defs }

// PlantRealizationCaptures makes no name a target's realization, as before ADR
// 0161: `fn big_of(x) { x + 1 }` is then captured by the target's inclusion, and
// `decimal(big_of(5))` prints 5.
var PlantRealizationCaptures bool

// Realizes is R_T (ADR 0161): the bare names of a target that PRINTS, outside
// Σ_L. A printing target offers a program its host through module paths (ADR
// 0025), so what it declares bare is how it realizes the language, the operators
// ρ writes after the program's meaning is fixed. A target with no backend is a
// value of the normal form's parameter (ADR 0002): its bare names ARE what it
// offers, so a definition of one stays the fallback the book's §3.7 teaches.
func (tg *Target) Realizes(n string) bool {
	if PlantRealizationCaptures || core.LanguageSignature[n] || strings.HasPrefix(n, "#") {
		return false
	}
	if _, ok := tg.Prims.Get(n); !ok && !core.CompilerOps[n] {
		return false
	}
	_, err := tg.ResolveBackend()
	return err == nil
}

// noteMembers records what a module block's form declares that a program may name: the module's members.
func (tg *Target) noteMembers(f core.TargetForm, mod string) {
	for _, n := range f.Names() {
		if tg.Members == nil {
			tg.Members = map[string]map[string]bool{}
		}
		if tg.Members[mod] == nil {
			tg.Members[mod] = map[string]bool{}
		}
		tg.Members[mod][n] = true
	}
}

// notePub records what module mod marks `pub`: the module's interface (ADR 0078).
func (tg *Target) notePub(f core.PubForm, mod string) {
	if tg.Interface == nil {
		tg.Interface = map[string]map[string]bool{}
	}
	if tg.Interface[mod] == nil {
		tg.Interface[mod] = map[string]bool{}
	}
	for _, n := range f.Of {
		tg.Interface[mod][n] = true
	}
}

// Hides says name is a member of the target's module path, declared in its block, that the module does not make `pub`
// (ADR 0078, as every module's): the target's own, which no program may name. A module that marks nothing hides every
// member. A name that is no member is not hidden: it is unbound, or the target's top-level declaration. PlantTargetPubUnread hides nothing, as before.
func (tg *Target) Hides(path, name string) bool {
	if PlantTargetPubUnread || path == "" {
		return false
	}
	return tg.Members[path][name] && !tg.Interface[path][name]
}

// Denotes is the symbol a bare name of R_T stands for: the one declaration a stated realization names
// (`realize release = lang.release` is lang.release), else the name itself, an operator ρ chooses per instance.
// Two scopes that give one symbol are no ambiguity (ADR 0218).
func (tg *Target) Denotes(name string) string {
	r, ok := tg.Realized[name]
	if !ok {
		return name
	}
	names, wrap, checked := SplitRealized(r)
	if wrap != "" || checked != "" || len(names) != 1 || names[0] == "" {
		return name
	}
	return names[0]
}

// JoinRealized and SplitRealized encode a stated realization, its declarations in order, its residue's and its checked form, in
// one string, separated by characters no name of J holds (a control character is refused by the reader). It was "A,B|checked",
// and Go's declaration `big|` was cut at its own name (realize-research).
func JoinRealized(names []string, wrap, checked string) string {
	return strings.Join(names, realizedSep) + checkedSep + wrap + checkedSep + checked
}

func SplitRealized(r string) (names []string, wrap, checked string) {
	ns, rest, _ := strings.Cut(r, checkedSep)
	wrap, checked, _ = strings.Cut(rest, checkedSep)
	return strings.Split(ns, realizedSep), wrap, checked
}

// showRealized is a stated realization as its author writes it, `A, B wrap W checked C`.
func showRealized(r string) string {
	names, wrap, checked := SplitRealized(r)
	s := strings.Join(names, ", ")
	if wrap != "" {
		s += " wrap " + wrap
	}
	if checked != "" {
		s += " checked " + checked
	}
	return s
}

const (
	realizedSep = "\x1f"
	checkedSep  = "\x1e"
)

// PlantTargetPubUnread reads no target module's interface: every member is every program's, as before.
var PlantTargetPubUnread bool

// ResolveBackend answers which code generator compiles this target.
//
// Declared wins. Otherwise the target's own name, when that names a backend —
// `(target go …)` writing `(backend go)` would be noise. Otherwise an ERROR,
// which is the fix for the bug this field exists for: there is no default,
// because a wrong default here is a silent miscompilation rather than a
// missing feature.
func (tg *Target) ResolveBackend() (string, error) {
	if tg.Backend != "" {
		return tg.Backend, nil
	}
	if isBackend(tg.Name) {
		return tg.Name, nil
	}
	return "", fmt.Errorf("target %q does not say which backend compiles it, and its name is "+
		"not one, so it cannot emit code.\n"+
		"  Add `backend NAME` to the target file, where NAME is one of: %s\n"+
		"  Or `printer \"../FILE.oro\"`, a program in the language, beside the target's folder, that writes the code from the IR's text.\n"+
		"\n"+
		"  Declaring none is legitimate: a target is a capability set first, and one that only parameterises the normal\n"+
		"  form (ADR 0002) works with `oro stage` and has nothing to emit with (`blas`).",
		tg.Name, strings.Join(Backends, ", "))
}

// loadTargetDir glues every `.oro` file under `dir`, AT ANY DEPTH.
//
// It walks rather than reading one level because a module path is a word in the
// free monoid over segments and the directory tree is that monoid's trie: the
// declaration of `go/encoding/hex` belongs at `targets/go/encoding/hex.oro`, and
// with a single-level read there was nowhere for it to live
// (modpath-2026-09-20, ADR 0025). Nothing depends on the file NAME — a target
// file declares its own module path inside — so the layout is a picture of the
// trie rather than a mechanism, and the one mechanism this adds is that a
// deeper file is found at all.
//
// `loadProvides` has always walked the library layer, so this also makes the two
// halves of target loading agree.
//
// A FOLDER WHOSE FILES ARE ALL LEFT OUT IS A LAYER OF NOTHING, and no empty folder: a program with declarations of its own beside it that says none of them was refused, "a target directory needs at least one .oro file". The second load of the whole hid it
// until 2026-12-30. PlantLeftOutIsEmpty.
func loadTargetDir(im *core.Imports, dir string) (*Target, error) {
	var files []string
	left := "" // a file the load leaves out, its program saying nothing of it
	err := im.Folders.Walk(dir, func(fp string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !e.IsDir() && strings.HasSuffix(fp, ".oro") {
			if im.Without[fp] {
				left = fp
				return nil
			}
			files = append(files, fp)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)                                        // deterministic diagnostics; merging is order-independent
	if len(files) == 0 && left != "" && !PlantLeftOutIsEmpty { // the layer is there, and nothing of it is the program's
		return parseTarget(filepath.Base(dir), nil, left)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s: a target directory needs at least one .oro file", dir)
	}
	var out *Target
	for _, f := range files {
		part, err := loadTargetFile(im, f, filepath.Base(dir))
		if err != nil {
			return nil, err
		}
		if out == nil {
			out = part
			continue
		}
		if part.Name != out.Name {
			return nil, fmt.Errorf("%s declares target %q, but %s declares %q — a directory is "+
				"one target", f, part.Name, dir, out.Name)
		}
		if err := out.merge(part, f); err != nil {
			return nil, err
		}
	}
	sort.Strings(out.Names)
	// NO `addCore` HERE. A directory is one LAYER, and the core's names are
	// resolved by SPELLING against the whole target — inject them per layer and
	// `concat` would be resolved against a fragment. The callers that have the
	// finished target do it.
	return out, nil
}

// THE TWO OPERATIONS OF target-system.md §2, AS ONE FOLD.
//
// Composing targets is always one of exactly two things, and they differ ONLY in
// what happens when two fragments declare the same name:
//
//	⊔  GLUE, within a layer.     They must agree; a collision is an error.
//	                             Commutative, associative, idempotent — so the
//	                             order files are discovered in cannot matter.
//	▷  OVERRIDE, between layers. The nearer layer wins, silently. Ordered, and
//	                             licensing disagreement is its whole purpose.
//
// Writing them as one walk with a `combiner` is not tidiness: it is the reason
// the two can be reasoned about together. Everything else — which fields exist,
// how a map is folded, that representations append in order — is shared, and the
// single point of difference is `how`.
type combiner int

const (
	glue     combiner = iota // ⊔ — agreement required
	override                 // ▷ — the value already present wins
)

// combineOne folds a single-valued field. `zero` means "not declared here",
// which is what makes gluing a partial map rather than a total one.
func combineOne[T comparable](dst *T, src T, what, from string, how combiner) error {
	var zero T
	if src == zero || *dst == src {
		return nil
	}
	if *dst == zero {
		*dst = src
		return nil
	}
	if how == glue {
		return fmt.Errorf("%s: %s is declared as %v and as %v", from, what, *dst, src)
	}
	return nil // ▷ — the nearer layer already said, and it wins
}

// combineMap folds a keyed field. The sheaf condition is per name: two fragments
// may both mention a name so long as they say the same thing about it.
func combineMap[T comparable](dst, src map[string]T, what, from string, how combiner) error {
	for n, v := range src {
		have, dup := dst[n]
		if !dup {
			dst[n] = v
			continue
		}
		if have == v {
			continue
		}
		if how == glue {
			return fmt.Errorf("%s: %s %s is declared as %v and as %v", from, what, n, have, v)
		}
	}
	return nil
}

// merge is ⊔ — the operation `loadTargetDir` performs over the files of one
// directory, and the one whose commutativity its comment already observed.
func (tg *Target) merge(o *Target, from string) error {
	return tg.combine(o, from, glue)
}

func (tg *Target) combine(o *Target, from string, how combiner) error {
	if tg.Boxed == nil && len(o.Boxed) > 0 {
		tg.Boxed = map[string]string{}
	}
	if err := combineMap(tg.Types, o.Types, "type", from, how); err != nil {
		return err
	}
	if tg.Formers == nil && len(o.Formers) > 0 {
		tg.Formers = map[string]string{}
	}
	if err := combineMap(tg.Formers, o.Formers, "set former", from, how); err != nil {
		return err
	}
	if tg.Aliases == nil && len(o.Aliases) > 0 {
		tg.Aliases = map[string]string{}
	}
	for n, c := range o.Callbacks {
		if tg.Callbacks == nil {
			tg.Callbacks = map[string]CallbackSig{}
		}
		old := tg.Callbacks[n]
		if c.Params == nil {
			c.Params, c.Types, c.Result, c.Answer, c.Mod = old.Params, old.Types, old.Result, old.Answer, old.Mod
		}
		if c.Conv == "" {
			c.Order, c.Conv = old.Order, old.Conv
		}
		if c.Where == nil {
			c.Where = old.Where
		}
		tg.Callbacks[n] = c
	}
	for n, l := range o.Layouts {
		if old, ok := tg.Layouts[n]; ok && strings.Join(old.Fields, " ") != strings.Join(l.Fields, " ") {
			return fmt.Errorf("%s: %s's C layout is stated twice, differently", from, n)
		}
		if tg.Layouts == nil {
			tg.Layouts = map[string]CLayout{}
		}
		tg.Layouts[n] = l
	}
	if err := combineMap(tg.Aliases, o.Aliases, "manifest type", from, how); err != nil {
		return err
	}
	if err := combineMap(tg.Boxed, o.Boxed, "boxed", from, how); err != nil {
		return err
	}
	if tg.Memory == nil && len(o.Memory) > 0 {
		tg.Memory = map[string]string{}
	}
	if err := combineMap(tg.Memory, o.Memory, "repr", from, how); err != nil {
		return err
	}
	if tg.Niches == nil && len(o.Niches) > 0 {
		tg.Niches = map[string]string{}
	}
	if tg.RuntimeDLL == nil && len(o.RuntimeDLL) > 0 {
		tg.RuntimeDLL = map[string]string{}
	}
	if err := combineMap(tg.RuntimeDLL, o.RuntimeDLL, "runtime symbol", from, how); err != nil {
		return err
	}
	if err := combineMap(tg.Niches, o.Niches, "niche", from, how); err != nil {
		return err
	}
	for d := range o.Products {
		if tg.Products == nil {
			tg.Products = map[string]bool{}
		}
		tg.Products[d] = true
	}
	for i, ms := range o.Objects {
		if tg.Objects == nil {
			tg.Objects = objects{}
		}
		tg.Objects[i] = ms
	}
	if tg.Runs == nil && len(o.Runs) > 0 {
		tg.Runs = map[string]string{}
	}
	if err := combineMap(tg.Runs, o.Runs, "run", from, how); err != nil {
		return err
	}
	if tg.Realized == nil && len(o.Realized) > 0 {
		tg.Realized = map[string]string{}
	}
	// TWO REALIZATIONS OF ONE NAME are refused as they are written, never as they are stored (JoinRealized)
	if how == glue {
		for n, v := range o.Realized {
			if have, dup := tg.Realized[n]; dup && have != v {
				return fmt.Errorf("%s: %s is realized two ways, as `%s` and as `%s`", from, n, showRealized(have), showRealized(v))
			}
		}
	}
	if err := combineMap(tg.Realized, o.Realized, "realization", from, how); err != nil {
		return err
	}
	for _, f := range []struct {
		dst  *string
		src  string
		what string
	}{
		{&tg.ArrayType, o.ArrayType, "array-type"},
		{&tg.CellType, o.CellType, "cell-type"},
		{&tg.MapType, o.MapType, "map-type"},
		{&tg.Backend, o.Backend, "backend"},
		{&tg.PrinterFile, o.PrinterFile, "printer"},
		{&tg.BigRepr, o.BigRepr, "big-repr"},
		{&tg.DoubleDivide, o.DoubleDivide, "double-divide"},
		{&tg.Narrow, o.Narrow, "narrow"},
		{&tg.Segment, o.Segment, "segment"},
		{&tg.SegmentRead, o.SegmentRead, "segment(read)"},
		{&tg.Artifact, o.Artifact, "artifact"},
		{&tg.Build, o.Build, "build"},
		{&tg.Triple, o.Triple, "triple"},
		{&tg.CPU, o.CPU, "cpu"},
		{&tg.Runtime, o.Runtime, "runtime"},
	} {
		if err := combineOne(f.dst, f.src, f.what, from, how); err != nil {
			return err
		}
	}
	for _, f := range []struct {
		dst  *int64
		src  int64
		what string
	}{
		{&tg.ShiftWidth, o.ShiftWidth, "shift-width"},
		{&tg.WrapWidth, o.WrapWidth, "wrap-width"},
		{&tg.DoubleWidth, o.DoubleWidth, "double-width"},
		{&tg.ScalarWidth, o.ScalarWidth, "scalar-width"},
		{&tg.MaxLen, o.MaxLen, "max-len"},
	} {
		if err := combineOne(f.dst, f.src, f.what, from, how); err != nil {
			return err
		}
	}
	if err := combineOne(&tg.ShiftBy, o.ShiftBy, "shift", from, how); err != nil {
		return err
	}
	// THE SIGNED WORD GLUES LIKE ANY SCALAR; the unsigned realization is a
	// member of a SET of realizations, so two fragments may each say what they
	// know and the target realizes the union.
	signed := [2]int64{tg.Word.Lo, tg.Word.Hi}
	if err := combineOne(&signed, [2]int64{o.Word.Lo, o.Word.Hi}, "word", from, how); err != nil {
		return err
	}
	tg.Word.Lo, tg.Word.Hi = signed[0], signed[1]
	tg.Word.Unsigned = tg.Word.Unsigned || o.Word.Unsigned
	tg.Word.Pair = tg.Word.Pair || o.Word.Pair
	// ORDERED, so they append rather than folding by key — narrowest first is
	// the whole selection rule for `int-repr`. Nearest layer first, so a nearer
	// declaration is found before a built-in one.
	// A RELATION IS A SET, so glue and override are the same operation here and
	// a repeat is not a mistake: two layers may both know that `*os.File` reads.
	// That is why this is an append rather than a `combineMap` -- there is no
	// collision to detect, because there is no disagreement expressible.
	for mod, names := range o.Members {
		if tg.Members == nil {
			tg.Members = map[string]map[string]bool{}
		}
		if tg.Members[mod] == nil {
			tg.Members[mod] = map[string]bool{}
		}
		for n := range names {
			tg.Members[mod][n] = true
		}
	}
	for mod, names := range o.Interface {
		if tg.Interface == nil {
			tg.Interface = map[string]map[string]bool{}
		}
		if tg.Interface[mod] == nil {
			tg.Interface[mod] = map[string]bool{}
		}
		for n := range names {
			tg.Interface[mod][n] = true
		}
	}
	for sub, ifs := range o.Implements {
		if tg.Implements == nil {
			tg.Implements = map[string][]string{}
		}
		tg.Implements[sub] = append(tg.Implements[sub], ifs...)
	}
	for name, u := range o.Underlying {
		if tg.Underlying == nil {
			tg.Underlying = map[string]string{}
		}
		tg.Underlying[name] = u
	}
	tg.Reprs = append(tg.Reprs, o.Reprs...)
	tg.Data = append(tg.Data, o.Data...)
	// A deferred declaration is a declaration that has not been read yet, so it
	// travels with the fragment under BOTH operators and is elaborated once.
	tg.Deferred = append(tg.Deferred, o.Deferred...)
	// `D_T` composes per NAME like everything else: a repeat within a layer is a
	// mistake, and between layers the nearer one — already present, since layers
	// fold nearest first — wins.
	for path, fs := range o.Defs {
		if tg.Defs == nil {
			tg.Defs = map[string][]core.Form{}
		}
		have := map[string]bool{}
		headers := map[string]*core.Sig{}
		for _, g := range tg.Defs[path] {
			if g.Kind == "def" {
				have[g.Name] = true
			}
			if g.Kind == "sig" && g.Sig != nil {
				headers[g.Name] = g.Sig
			}
		}
		for _, f := range fs {
			// A HEADER IS A SECTION (ADR 0093, target-system.md §2.1): two of one
			// name agree when they are the same header, and under glue they
			// must; the definition's then completes the other.
			if f.Kind == "sig" && f.Sig != nil && headers[f.Name] != nil && how == glue && !PlantGlueFault {
				if a, b := sigText(headers[f.Name]), sigText(f.Sig); a != b {
					return fmt.Errorf("%s: %s's headers disagree: %s and %s", from, qualify(path, f.Name), a, b)
				}
			}
			// THE HEADER OF A DEFINITION IS ITS OWN. What is written last is read, and that was the farther layer's: a nearer definition's sets and `where` were asked of nobody, `f(x ∈ 0..5)`
			// over a base's `f(x ∈ Int)` called with 100 (claimends-2026-12-25). PlantFartherHeaderWins.
			if f.Kind == "sig" && have[f.Name] && headers[f.Name] != nil && !PlantFartherHeaderWins {
				continue
			}
			if f.Kind == "def" && have[f.Name] {
				if how == glue {
					return fmt.Errorf("%s: %s is defined twice in this target", from,
						qualify(path, f.Name))
				}
				continue
			}
			tg.Defs[path] = append(tg.Defs[path], f)
		}
	}
	// A library is a set member, so two layers naming one is not a collision.
	tg.Link = append(tg.Link, o.Link...)
	for _, s := range [][2]*[]string{{&tg.WindowCalls, &o.WindowCalls}, {&tg.ConsoleCalls, &o.ConsoleCalls}} {
		for _, n := range *s[1] {
			if !contains(*s[0], n) {
				*s[0] = append(*s[0], n)
			}
		}
	}
	for _, g := range o.Glue {
		if !contains(tg.Glue, g) {
			tg.Glue = append(tg.Glue, g)
		}
	}
	// A PRIMITIVE IS STRICTER THAN THE SHEAF CONDITION UNDER GLUE, deliberately:
	// two identical declarations of one name in a single layer are a mistake
	// rather than a coincidence, and saying so has caught real ones. Between
	// layers the nearer wins, which is what makes a project able to replace a
	// built-in binding.
	for n, p := range o.Prims.All() {
		if _, dup := tg.Prims.Get(n); dup {
			if how == glue {
				return fmt.Errorf("%s: %s is declared twice in this target", from, n)
			}
			continue
		}
		tg.SetPrim(n, p)
		tg.Names = append(tg.Names, n)
	}
	return nil
}

// PlantFartherHeaderWins reads a definition under the header a farther layer gives its name, as before (TestADefinitionsHeaderIsItsOwn).
var PlantFartherHeaderWins bool

// PlantFragment rewrites a library fragment's source as it is read, a test's
// planted fault in a cell written in J (ADR 0112's repair):
// TestTheRepairsGuardCatchesAWrongRepair sets it.
var PlantFragment func(path, src string) string

// PlantUnusedModuleUnsaid refuses a set of a module that is not used as no type of C's and says no more, as before (TestASetOfAModuleNotUsed).
var PlantUnusedModuleUnsaid bool

// noModule is what is wrong with a set `m.T` where m is no module the declaration uses: the name was left as it was written, and no set is called that (the raylib session's wall 58).
func (tg *Target) noModule(set string) string {
	m, name, of := strings.Cut(set, ".")
	if !of || PlantUnusedModuleUnsaid || m == "" || strings.ContainsAny(m, "/({ ") || m[0] >= '0' && m[0] <= '9' || m[0] == '-' {
		return ""
	}
	for t := range tg.Types {
		if strings.HasPrefix(t, m+".") {
			return "" // a module of that path, and it has no such set
		}
	}
	return ": no module used here as " + core.ShowName(m) + " has a set " + core.ShowName(name) + ", and one is used inside the braces of the `provides`, `use PATH/" + m + "`"
}

// hostsNumber is what a declaration writes for C's `double` or `float` where it wrote a set of numbers, which is none (the raylib session's GetTime, 2026-12-25).
func (tg *Target) hostsNumber(set, then string) string {
	if h := tg.Types[set]; h != "double" && h != "float" {
		return ""
	}
	return ": C's numbers with a point are the host's, `llvm.double` and `llvm.float`, NaN and the infinities among them (ADR 0291)" + then
}

// CType is the C type a set is (ADR 0094, llvm.md §6a): its LLVM type and how a
// value crosses, "trunc" for a narrow integer, "cstr" for a C string, "" as it
// is, and whether a narrow integer is signed. Over C's integer types the map
// from type to range is injective, so the set determines the type. ok is false
// for a set that is no C type.
func (tg *Target) CType(set string) (ll, cross string, signed, ok bool) {
	switch set {
	case "ptr":
		return "ptr", "", false, true
	case "string":
		return "ptr", "cstr", false, true
	case "empty":
		return "void", "", false, true
	}
	// C's `float` AND `double` ARE THE HOST'S SETS OF THEIR VALUES (ADR 0291), NaN and the infinities among them: a C function may answer any, and a set of numbers is no C type, as a subset of an integer's is none.
	// A double crosses as it is; a float is held as the double that is it, and is narrowed here, "float".
	if tg.IsHostDouble(set) {
		if m := tg.Memory[set]; m != "" {
			return m, "float", true, true
		}
		return tg.Types[set], "", true, true
	}
	// A CALLBACK IS A FUNCTION'S ADDRESS at a C boundary (llvm.md §6c).
	if strings.HasPrefix(set, CallbackPrefix) {
		return "ptr", "", false, true
	}
	// A C POINTER TYPE IS THE TRIPLE'S POINTER (ADR 0146 item 3): a host type
	// realized as `T*`, a handle kind `HWND__*` or HANDLE's `void*`, crosses a
	// C call as `ptr` does.
	if ll := tg.KindRep(set); ll != "" { // and a number that names a thing, as it is (ADR 0305 item 4)
		return ll, "", false, true
	}
	// AN OUT-PARAMETER IS A CELL (ADR 0048, 0112): T* for a C integer T, the
	// address of the slot the printer allocates.
	if core.IsCell(set) {
		if ll, _, _, ok := tg.CType(core.CellElem(set)); ok && ll != "ptr" && ll != "void" {
			return "ptr", "", false, true
		}
		// a handle's, HANDLE*: one word the host writes, as an integer is; a text's or a table's is an address the program would not know the bytes of
		if tg.KindRep(core.CellElem(set)) == "ptr" {
			return "ptr", "", false, true
		}
		// A STRUCT'S CELL is the address of its region (llvm.md §6b).
		if _, _, ok := tg.CStruct(core.CellElem(set)); ok {
			return "ptr", "", false, true
		}
		return "", "", false, false
	}
	// A TABLE OF BYTES IS C's ARRAY OF THEM, decayed to its first element's
	// address (C11 §6.3.2.1): s + 8, after the length (llvm.md §4), as a C
	// string's bytes are, with no NUL asked of it (ADR 0112).
	if e := core.ArrayElem(set); e != "" {
		if lo, hi, ok := core.IntRange(e); ok && (lo == 0 && hi == 255 || lo == -128 && hi == 127) {
			return "ptr", "elems", false, true
		}
		if n, _ := tg.CElem(e); n > 0 {
			return "ptr", "table", false, true
		}
		return "", "", false, false
	}
	// A C INTEGER TYPE'S SET IS ITS WHOLE VALUE SET (ADR 0126), at an argument
	// as at a result: a 64-bit unsigned type is 0..2^64-1, the unsigned word on
	// a target that realizes it (ADR 0083), and nowhere else a C type. A
	// subset is no type: at a result it would be a claim no C function makes
	// (HeapSize's (SIZE_T)−1), at an argument a domain, which is a `where`.
	if blo, bhi, ok := core.IntRangeBig(set); ok && tg.Word.Unsigned && blo.Sign() == 0 && bhi.Cmp(u64Max) == 0 {
		return "i64", "", false, true
	}
	lo, hi, isInt := core.IntRange(set)
	if !isInt {
		return "", "", false, false
	}
	// THE 64-BIT SIGNED TYPE is the word. The word's naturals, 0..2^63-1, were
	// a 64-bit unsigned type's argument set until ADR 0126, a planted fault now.
	if lo == tg.Word.Lo && hi == tg.Word.Hi {
		return "i64", "", true, true
	}
	if lo == 0 && hi == tg.Word.Hi && PlantNaturalsCType {
		return "i64", "", false, true
	}
	for _, w := range []uint{8, 16, 32} {
		if lo == -(int64(1)<<(w-1)) && hi == int64(1)<<(w-1)-1 {
			return fmt.Sprintf("i%d", w), "trunc", true, true
		}
		if lo == 0 && hi == int64(1)<<w-1 {
			return fmt.Sprintf("i%d", w), "trunc", false, true
		}
	}
	return "", "", false, false
}

// emptyProduct says a declared result is `()`, the product of no sets.
func emptyProduct(t *core.Term) bool {
	return t.Kind == core.KApp && len(t.Kids) == 0
}

// PlantRefByValue passes a struct under ref(x) by value: on i686 PtInRect's
// rectangle then goes on the stack where its address is read
// (TestAStructIsPassedByValue).
var PlantRefByValue bool

// PlantCStringFault accepts a C-string parameter with no `where nulfree`, the
// obligation dropped: TestACFunctionIsItsPrototype must catch it.
var PlantCStringFault bool

// cPrototypes checks every C function's prototype (ADR 0094): each set a C
// type, and each C string's parameter `where nulfree(p)`, since its bytes are
// C's string only on ν's kernel (ADR 0091).
func (tg *Target) cPrototypes() error {
	names := make([]string, 0, tg.Prims.Len())
	for n, q := range tg.Prims.All() {
		if q.CSym != "" {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		q := tg.Prims.At(n)
		if b, err := tg.ResolveBackend(); err != nil || b != "llvm" {
			return fmt.Errorf("%s: `host … call` is a C function, which only an LLVM target calls", core.ShowName(n))
		}
		if err := tg.rowsLaid(&q); err != nil {
			return fmt.Errorf("%s: %v", core.ShowName(n), err)
		}
		// THROUGH AN ADDRESS: what is read must be there, so the parameter is a kind whose value is an address, and never C's null
		if q.CAt != nil {
			if ll, cross, _, ok := tg.CType(q.Args[q.COf]); !ok || ll != "ptr" || cross != "" || containsInt(q.OptArgs, q.COf) {
				return fmt.Errorf("%s: %s reads a function's address from %s, whose set %s is no address that is always there: it is a kind's, `pub set K = host \"ptr\"`", core.ShowName(n), q.CSym, q.Names[q.COf], core.ShowSet(q.Args[q.COf]))
			}
		}
		// THE C ARGUMENTS AS TERMS (files' successor, ADR 0094's in): each a
		// parameter, elem(b, lo) or null, and every parameter in exactly one
		// of them, so the call's inputs are a function of all the declared
		// ones and of nothing else. elem's table is a table of bytes, C's
		// array of them, and its offset an integer: &b[lo], whose extent the
		// declaration's `where` states.
		if q.cargsWritten {
			args, err := tg.resolveCArgs(q)
			if err != nil {
				return fmt.Errorf("%s: %v", core.ShowName(n), err)
			}
			if err := tg.sizeArgs(q, args); err != nil {
				return fmt.Errorf("%s: %v", core.ShowName(n), err)
			}
			if err := tg.memberOfFamily(n, q, args); err != nil {
				return err
			}
			q.CArgs = args
			tg.SetPrim(n, q)
			for _, c := range args {
				switch c.Kind {
				case CElem:
					if _, cross, _, ok := tg.CType(q.Args[c.I]); !ok || cross != "elems" && cross != "table" {
						return fmt.Errorf("%s: elem's table %s is %s, not a table of a C type (ADR 0094, 0323)", core.ShowName(n), q.Names[c.I], core.ShowSet(q.Args[c.I]))
					}
					if lo, hi, ok := core.IntRange(q.Args[c.J]); !ok || lo < 0 || hi > tg.Word.Hi {
						return fmt.Errorf("%s: elem's offset %s is %s, not a natural inside the word", core.ShowName(n), q.Names[c.J], core.ShowSet(q.Args[c.J]))
					}
					// elem : Table(B) × ℕ ⇀ B*, &b[lo], is defined on lo ≤ len b (one
					// past the end included, C11 §6.5.6¶8), so the declaration's
					// `where` must state it, as lo ≤ len(b) or lo + m ≤ len(b) for a
					// natural m; its calls then decide it (ADR 0028).
					if !boundsElem(q, c.I, c.J) && !PlantElemUnbounded {
						return fmt.Errorf("%s: elem(%s, %s) is &%s[%s], defined for %s <= len(%s): the `where` must state it", core.ShowName(n), q.Names[c.I], q.Names[c.J], q.Names[c.I], q.Names[c.J], q.Names[c.J], q.Names[c.I])
					}
				case CLen:
					if _, cross, _, ok := tg.CType(q.Args[c.I]); !ok || cross != "elems" && cross != "table" {
						return fmt.Errorf("%s: len(%s) is a table of a C type's length, and %s is %s (ADR 0132)", core.ShowName(n), q.Names[c.I], q.Names[c.I], core.ShowSet(q.Args[c.I]))
					}
				case CRef:
					// ref(x) : S → ptr, &x of a fresh copy of x's encoding (ADR 0048,
					// Theorem P), defined where x's set is a C struct's: a scalar
					// the host writes is a cell, cell(T).
					if !containsInt(q.InStructs, c.I) {
						return fmt.Errorf("%s: ref(%s) is the address of a fresh copy of a C struct, and %s's set %s has no C layout; a scalar the host writes is a cell, cell(T)", core.ShowName(n), q.Names[c.I], q.Names[c.I], core.ShowSet(q.Args[c.I]))
					}
				case CParam:
					if _, cross, _, ok := tg.CType(q.Args[c.I]); !ok {
						return fmt.Errorf("%s: argument %s's set %s is no C type (ADR 0094)%s", core.ShowName(n), q.Names[c.I], core.ShowSet(q.Args[c.I]), tg.noModule(q.Args[c.I])+tg.hostsNumber(q.Args[c.I], ""))
					} else if cross == "cstr" && !hasConjunct(q.Where, "nulfree", q.Names[c.I]) && !PlantCStringFault {
						return fmt.Errorf("%s: %s is a C string, so it needs `where nulfree(%s)` (ADR 0091)", core.ShowName(n), q.Names[c.I], q.Names[c.I])
					}
				}
			}
			goto result
		}
		for i, a := range q.Args {
			_, cross, _, ok := tg.CType(a)
			if not := tg.noModule(a); !ok && not != "" {
				return fmt.Errorf("%s: argument %d's set %s is no C type%s", core.ShowName(n), i+1, core.ShowSet(a), not)
			}
			if !ok {
				return fmt.Errorf("%s: argument %d's set %s is no C type: a C integer's set is its type's full "+
					"range, −2^(w−1)..2^(w−1)−1 or 0..2^w−1 for w ∈ {8, 16, 32}, the word, or 0..2^64−1 where the target "+
					"realizes the unsigned word, and a "+
					"narrower domain is a `where`; a pointer is ptr; a C string is String (ADR 0094)",
					core.ShowName(n), i+1, core.ShowSet(a))
			}
			if cross == "cstr" && !PlantCStringFault {
				if i >= len(q.Names) || !hasConjunct(q.Where, "nulfree", q.Names[i]) {
					return fmt.Errorf("%s: argument %d is a C string, so it needs `where nulfree(%s)`: its bytes are "+
						"C's string only when it holds no NUL (ADR 0091)", core.ShowName(n), i+1, nameAt(q.Names, i))
				}
			}
		}
	result:
		// A STRUCT IS PASSED BY VALUE unless the call takes its address,
		// ref(x) (ADR 0129, 0130): its prototype's `T` is the value, and
		// `const T*` is &x, written where the call's arguments are.
		q.ByValue = nil
		for _, i := range q.InStructs {
			ref := false
			for _, c := range q.CArgs {
				if c.Kind == CRef && c.I == i {
					ref = !PlantRefByValue
				}
			}
			if !ref {
				q.ByValue = append(q.ByValue, i)
			}
		}
		tg.SetPrim(n, q)
		if q.Result != "" && q.Kind != "stmt" {
			if ll, cross, _, ok := tg.CType(q.Result); !ok || cross == "cstr" || ll == "void" && q.Result != "empty" {
				return fmt.Errorf("%s: its result's set %s is no C type it can return (ADR 0094)%s", core.ShowName(n), core.ShowSet(q.Result), tg.noModule(q.Result)+tg.hostsNumber(q.Result, ", and `num.of_double` reads a number out of it"))
			}
		}
	}
	return nil
}

func nameAt(names []string, i int) string {
	if i < len(names) {
		return names[i]
	}
	return fmt.Sprintf("argument %d", i+1)
}

// hasConjunct reports `pred(name)` among where's conjuncts, `a && b` being D's
// `if a { b } else { false }`.
func hasConjunct(where *core.Term, pred, name string) bool {
	if where == nil || where.Kind != core.KApp || len(where.Kids) == 0 || where.Kids[0].Kind != core.KName {
		return false
	}
	k := where.Kids
	switch {
	case k[0].Name == pred && len(k) == 2 && k[1].Kind == core.KName && k[1].Name == name:
		return true
	case k[0].Name == "and":
		for _, x := range k[1:] {
			if hasConjunct(x, pred, name) {
				return true
			}
		}
	case k[0].Name == "if" && len(k) == 4 && k[3].Kind == core.KBool && !k[3].IsTrue():
		return hasConjunct(k[1], pred, name) || hasConjunct(k[2], pred, name)
	}
	return false
}

// PlantGlueOneLayer looks for a glued target in its gluer's own layer alone, as before (TestAProjectsTargetGluesABuiltInOne).
var PlantGlueOneLayer bool

// PlantGlueFault glues two headers of one name without comparing them, the
// sheaf condition dropped: TestATargetIsTheGlueOfItsLayers must catch it.
var PlantGlueFault bool

// sigText is a header as its agreement is judged: each parameter's name and
// set, the result, the `where` and the `ensure`.
func sigText(s *core.Sig) string {
	var b strings.Builder
	for _, p := range s.Params {
		fmt.Fprintf(&b, "%s ∈ %s, ", p.Name, p.Type)
	}
	fmt.Fprintf(&b, "→ %s %v", s.Result, s.Results)
	if s.Where != nil {
		b.WriteString(" where " + core.ShowTerm(s.Where))
	}
	if s.Ensures != nil {
		b.WriteString(" ensure " + core.ShowTerm(s.Ensures))
	}
	return b.String()
}

// glueIn glues the fragments of the targets this one names (ADR 0093), each glued once; the glued targets' own `glue` lines are followed,
// and a cycle is refused. A GLUED NAME IS A TARGET'S, so it is what that target is on the search path from this fragment's layer on, the
// chain of its layers (target-system.md §7.2): a program's own target may say `glue go` beside the built-in one. It was looked for in
// this fragment's own layer alone (specj, 2026-12-12). PlantGlueOneLayer looks there alone again.
func (tg *Target) glueIn(im *core.Imports, dirs []string, from string, seen map[string]bool) error {
	if PlantGlueOneLayer {
		dirs = dirs[:1]
	}
	done := map[string]bool{}
	for {
		var next string
		for _, g := range tg.Glue {
			if !done[g] {
				next = g
				break
			}
		}
		if next == "" {
			return nil
		}
		done[next] = true
		if seen[next] {
			return fmt.Errorf("%s: `glue %s` is a cycle: %s glues itself", from, next, next)
		}
		inner := map[string]bool{}
		for k := range seen {
			inner[k] = true
		}
		inner[next] = true
		var frag *Target
		at := ""
		for i, d := range dirs {
			if d == "" {
				continue
			}
			p := filepath.Join(d, next)
			one, err := loadFragment(im, p)
			if os.IsNotExist(err) && (i < len(dirs)-1 || frag != nil) {
				continue // this layer does not have it
			}
			if err != nil {
				return fmt.Errorf("%s: `glue %s`: %w", from, next, err)
			}
			if err := one.glueIn(im, dirs[i:], p, inner); err != nil {
				return err
			}
			if frag == nil {
				frag, at = one, p
			} else if err := frag.combine(one, p, override); err != nil {
				return err
			}
		}
		for _, g := range frag.Glue {
			done[g] = true
		}
		if b, err := frag.ResolveBackend(); err == nil && !PlantGlueOneLayer {
			frag.Backend = b // a target's own, where it is the backend's by its name (`go`), is its gluer's too
		}
		if tg.Backend == OwnPrinter && frag.Backend != OwnPrinter {
			frag.Backend = "" // the declarations are glued, and what writes the code is said here (ADR 0315)
		}
		if err := tg.combine(frag, at, glue); err != nil {
			return err
		}
	}
}

// requirementsMet refuses a header no fragment defines (ADR 0093): a theory
// with a parameter is not a model until the parameter is given. One that a claim of the target speaks of is the logic's (ADR 0200, 0268): a symbol, known by
// what the claims say of it, and run by nothing.
func (tg *Target) requirementsMet() error {
	if err := tg.logicsSymbols(); err != nil {
		return err
	}
	var unmet []string
	for path, fs := range tg.Defs {
		defined := map[string]bool{}
		for _, f := range fs {
			if f.Kind == "def" {
				defined[f.Name] = true
			}
		}
		for _, f := range fs {
			if f.Kind == "sig" && !defined[f.Name] && !contains(unmet, qualify(path, f.Name)) {
				unmet = append(unmet, qualify(path, f.Name))
			}
		}
	}
	if len(unmet) == 0 {
		return nil
	}
	sort.Strings(unmet)
	return fmt.Errorf("target %s requires %s, and no fragment defines it: a header with no body is "+
		"an operation a glued layer must give (ADR 0093), or a symbol of the logic, which some declaration's claim speaks of (ADR 0268)", tg.Name, strings.Join(unmet, ", "))
}

func parseTarget(name string, forms []core.TargetForm, path string) (*Target, error) {
	if name == "" {
		return nil, fmt.Errorf("%s: target needs a name", path)
	}
	tg := newTarget(name)

	// A FILE IS THE GLUE OF ITS FORMS, exactly as a directory is the glue of its
	// files: each form elaborates to a fragment and `merge` folds them. That is the
	// homomorphism load(F₁ ++ F₂) = load(F₁) ⊔ load(F₂), so splitting a file in two
	// cannot change a target. Assigning fields as they were read did: a second
	// `(array-type …)` replaced the first in one file and was refused across two
	// (TestSplittingAFileChangesNothing).
	for _, form := range forms {
		frag := newTarget(tg.Name)
		if err := declareForm(frag, form, path); err != nil {
			return nil, err
		}
		if err := tg.merge(frag, path); err != nil {
			return nil, err
		}
	}
	sort.Strings(tg.Names)
	return tg, nil
}

// declareForm is a fragment of one form, written outside every module.
func declareForm(frag *Target, form core.TargetForm, path string) error {
	switch f := form.(type) {
	case core.ModuleForm:
		if f.Target == "" {
			return declareModuleForm(frag, f, "", path)
		}
		return fmt.Errorf("%s: `provides` is a library's own form: a file under lib gives a target what it lacks", path)
	case *core.HostDecl:
		return frag.declareHost(f, "", path)
	case core.SetForm:
		return parseType(f, frag, "", path)
	case core.ClaimForm:
		return fmt.Errorf("%s: a claim's set belongs to a module: write it inside `module PATH { … }`", path)
	case core.DefForm:
		return outOfModule("a definition", path)
	case core.UseForm:
		return outOfModule("`use …`", path)
	case core.InclusionForm:
		frag.Implements = map[string][]string{f.Sub: f.Of}
	case core.UnderlyingForm:
		frag.Underlying = map[string]string{f.Type: f.Set}
	case core.LengthForm:
		frag.MaxLen = f.Max
	case core.RealizeForm:
		frag.Realized = map[string]string{f.Op: JoinRealized(f.By, f.Wrap, f.Checked)}
	case core.ReprForm:
		return declareRepr(f, frag, path)
	case core.SettingForm:
		return declareSetting(f, frag, path)
	default:
		return fmt.Errorf("%s: a target file declares: `fn …`, `set …`, `repr …`, `module … { … }`", path)
	}
	return nil
}

// declareSetting records a word of the model's record.
func declareSetting(f core.SettingForm, frag *Target, path string) error {
	switch a := f.Args[0]; f.Word {
	case "backend": // which code generator compiles this target
		if !isBackend(a) {
			return fmt.Errorf("%s: %q is not a backend. A backend is compiler code, not data, so the set is closed: %s", path, a, strings.Join(Backends, ", "))
		}
		frag.Backend = a
	case "printer": // what writes this target's code is a program in the language (ADR 0315)
		p, err := filepath.Abs(filepath.Join(filepath.Dir(path), filepath.FromSlash(a)))
		if err != nil {
			return err
		}
		if st, err := os.Stat(p); err != nil || st.IsDir() || !strings.HasSuffix(p, ".oro") {
			return fmt.Errorf("%s: `printer %q`: there is no program of the language at %s", path, a, p)
		}
		frag.Backend, frag.PrinterFile = OwnPrinter, p
	case "artifact":
		frag.Artifact = a
	case "glue": // ADR 0093: these targets' fragments are this one's
		frag.Glue = f.Args
	case "window":
		frag.WindowCalls = f.Args
	case "console":
		frag.ConsoleCalls = f.Args
	case "triple":
		frag.Triple = a
	case "cpu": // an LLVM CPU (ADR 0142)
		frag.CPU = a
	case "runtime":
		if len(f.Args) == 2 { // a symbol a DLL defines (ADR 0194)
			frag.RuntimeDLL = map[string]string{a: f.Args[1]}
			break
		}
		frag.Runtime = a
	case "build":
		frag.Build = a
	case "data":
		frag.Data = f.Args
	case "link":
		frag.Link = f.Args
	}
	return nil
}

func newTarget(name string) *Target {
	return &Target{Name: name, Types: map[string]string{}, Prims: OverlayOf(map[string]Prim{})}
}

// declareRepr records a representation choice (theories.md §5.5–§5.9). It declares no name: it chooses how this model realizes something the language already has, so it composes by override like every other declaration.
func declareRepr(f core.ReprForm, frag *Target, path string) error {
	host := f.Host.Text
	switch f.Of {
	case "throws":
		// THE EXCEPTION MONAD'S RUN (ADR 0222): `repr throws host expr "try { ${r}0 = ${call}; ${r}1 = null; } catch …"`, the one natural transformation from a throwing call to the coproduct its declaration states
		key, dests := "throws", 2
		if f.Host.Kind == "stmt" { // a call of no value, T = 1: its error is all it gives
			key, dests = "throws stmt", 1
		}
		if f.Host.Kind == "" || !strings.Contains(host, "${call}") || !strings.Contains(host, "${r}0") || strings.Contains(host, "${r}1") != (dests == 2) {
			return fmt.Errorf("%s: %s", path, `repr throws host expr "…${r}0 = ${call}… ${r}1 …", the run of a throwing call into its value ${r}0 and its error ${r}1, or repr throws host stmt "…${call}… ${r}0 …", of a call of no value into its error`)
		}
		frag.Runs = map[string]string{key: host}
	case "record":
		if _, dup := frag.Objects[f.Name]; dup {
			return fmt.Errorf("%s: `repr %s record { … }` is said twice", path, core.ShowName(f.Name))
		}
		if len(f.Methods) == 0 {
			if frag.Products == nil {
				frag.Products = map[string]bool{}
			}
			frag.Products[f.Name] = true
			break
		}
		if frag.Objects == nil {
			frag.Objects = objects{}
		}
		frag.Objects[f.Name] = f.Methods
	case "niche":
		if f.Host.Kind != "expr" {
			return fmt.Errorf("%s: `repr %s niche host expr \"…\"`, the test of the host's absent value", path, core.ShowName(f.Name))
		}
		if frag.Niches == nil { // a module's forms fold into one fragment
			frag.Niches = map[string]string{}
		}
		if _, dup := frag.Niches[f.Name]; dup {
			return fmt.Errorf("%s: %s has a second niche", path, core.ShowName(f.Name))
		}
		frag.Niches[f.Name] = host
	case "int":
		// Signedness is not a concept here and does not need to be: a host that cannot store 0..255 in its byte, the JVM, whose `byte` is signed, simply does not declare that range for it, and the range selects the next one up. The declaration
		// says what the host CAN hold, and nothing else.
		// THE TOP RUNG IS THE WORD: `repr LO..HI word` says the host type realizing Int holds exactly [LO, HI], and native arithmetic is exact there (ADR 0026). It is a rung like the others, the interval a realization contains, and the one
		// every scalar is stored in. AND [0, 2^64−1] AT WORD WIDTH: the target realizes U too, natively (ADR 0026 (10)); AS A PAIR of 32-bit halves of the word, JavaScript's (ADR 0083, ir/pairs.go).
		u64 := f.Lo.Sign() == 0 && f.Hi.Cmp(new(big.Int).SetUint64(1<<64-1)) == 0
		if u64 && f.Choice != "" {
			frag.Word.Unsigned, frag.Word.Pair = f.Choice == "word", f.Choice == "pair"
			return nil
		}
		is := func(why string) error {
			return fmt.Errorf("%s: `repr %s`: %s", path, core.ShowSet(fmt.Sprintf("int %s %s", f.Lo, f.Hi)), why)
		}
		switch {
		case f.Choice == "pair":
			return is("the pair is of 0..2^64-1")
		case !f.Lo.IsInt64() || !f.Hi.IsInt64():
			return is("a host's integer is within the word, or 0..2^64-1")
		}
		lo, hi := f.Lo.Int64(), f.Hi.Int64()
		if f.Choice == "word" {
			if lo > 0 || hi < 0 {
				return is("a word must contain 0")
			}
			frag.Word.Lo, frag.Word.Hi = lo, hi
			return nil
		}
		if lo > hi {
			return is("the range is empty")
		}
		reading := func(t string) string { return strings.ReplaceAll(strings.ReplaceAll(t, "%", "%%"), "${x}", "%s") }
		frag.Reprs = append(frag.Reprs, IntRepr{Lo: lo, Hi: hi, Spell: host, Read: reading(f.Host.Read), Write: reading(f.Host.Write)})
	case "ref":
		frag.Boxed = map[string]string{f.Name: host}
	case "big":
		frag.BigRepr = f.Choice
	case "shift":
		frag.ShiftWidth, frag.ShiftBy = f.N, f.By
	case "wrap":
		frag.WrapWidth = f.N
	case "memory":
		if frag.Memory == nil {
			frag.Memory = map[string]string{}
		}
		if _, dup := frag.Memory[f.Name]; dup {
			return fmt.Errorf("%s: %s has a second `repr`", path, core.ShowSet(f.Name))
		}
		frag.Memory[f.Name] = host
		if !core.IsF64Set(f.Name) { // a number is given there as it is, where it is one of the type's own values, which the call owes (OwedAt)
			if frag.Implements == nil {
				frag.Implements = map[string][]string{}
			}
			frag.Implements[core.F64Name] = append(frag.Implements[core.F64Name], f.Name)
		}
	case "double":
		frag.DoubleWidth = f.N
	case "divide":
		frag.DoubleDivide = f.Choice
	case "scalar":
		frag.ScalarWidth = f.N
	case "narrow":
		frag.Narrow = host
	case "segment":
		// the host's value for b[lo:hi], the same storage (ADR 0190 item 1); of the tables held at a narrow representation alone where it says so, and as it is written for a host that only reads it
		switch f.Name {
		case "":
			frag.Segment = host
		case "narrow":
			frag.Segment = segmentOfNarrow + host
		case "read":
			frag.SegmentRead = host
		}
	}
	return nil
}

// parseType reads a sort declaration: `(type NAME (host "spelling"))`, and the
// two constructors `lang` owns which every typed target must realize,
// `(type (array A) …)` and `(type (map K V) …)` (theories.md §5.6).
//
// A MODULE IN A TARGET IS A SIGNATURE Σ = (S, Ω), AND ITS SORTS BELONG TO IT.
// Declared inside `(module PATH …)` a type is named `PATH.NAME`, so it has one
// owner and a base name two packages share is two types — measured: 3 of Go's
// 1,270 exported type names collide by base name, two of them distinct structs
// (theories.md §2.2, declaration-surface.md §4). A type constructor is the
// TARGET's, not a module's: `array` and `map` are `lang`'s own, realized once
// per target, so declaring one inside a module is refused.
func parseType(sf core.SetForm, frag *Target, modPath, path string) error {
	// `set NAME = τ` — A DEFINIENS RATHER THAN A REALIZATION, which is the
	// MANIFEST type of theories.md §2's four cells at the type level. It is
	// unfolded by δ on the glued target and the name then does not exist, which
	// is why it may not also carry a host spelling: emit/alias.go.
	if sf.Host == nil && !sf.Applied && sf.Name.Kind == core.KName {
		ty, err := aliasOf(sf.Name.Name, sf.Set, path)
		if err != nil {
			return err
		}
		n := sf.Name.Name
		if langTypes[n] || core.IsTypeFormer(n) {
			return fmt.Errorf("%s: `set %s = …`: %s is the language's own type and a target does not "+
				"get to say what it means (docs/spec/booleans.md's rule, one level up)", path, core.ShowSet(n), core.ShowSet(n))
		}
		if frag.Aliases == nil {
			frag.Aliases = map[string]string{}
		}
		frag.Aliases[qualify(modPath, n)] = ty
		return nil
	}
	s, ok := sf.Host.Spelling() // an applied definition, `set F(A) = T`, has none
	if !ok {
		return fmt.Errorf("%s: %s is given as `set NAME = host \"spelling\"` or `set NAME = S`", path, core.ShowName(sf.Name.Name))
	}
	switch n := sf.Name; {
	case !sf.Applied && n.Kind == core.KName:
		frag.Types[qualify(modPath, n.Name)] = s
	// A SET FORMER OF THE TARGET'S OWN (ADR 0220 item 4): a static function from sets to a host set, at any name in any module,
	// `set constructor(H) = host "func() ${H}"`; only the language's own three formers keep their place at the root.
	case n.Kind == core.KName && len(sf.Params) >= 1 && !languageFormer(n.Name) && !PlantModuleFormerRefused:
		if frag.Formers == nil {
			frag.Formers = map[string]string{}
		}
		frag.Formers[qualify(modPath, n.Name)] = s
	case modPath != "":
		return fmt.Errorf("%s: `set %s = …` in module %s: `Array` and `Map` are the language's own "+
			"type constructors and a target realizes each once, outside any module (theories.md §5.6)",
			path, core.ShowName(sf.Name.Name), modPath)
	case n.Name == "array" && len(sf.Params) == 1:
		frag.ArrayType = s
	case n.Name == "cell" && len(sf.Params) == 1:
		frag.CellType = s
	case n.Name == "map" && len(sf.Params) == 2:
		frag.MapType = s
	default:
		return fmt.Errorf("%s: `set NAME = host \"…\"`, `set Array(A) = host \"…\"` or "+
			"`set Map(K, V) = host \"…\"`, got %s of %d", path, core.ShowName(sf.Name.Name), len(sf.Params))
	}
	return nil
}

// qualify joins a module path to a member name, as resolution does.
func qualify(modPath, name string) string {
	if modPath == "" {
		return name
	}
	return modPath + "." + name
}

func outOfModule(w, file string) error {
	return fmt.Errorf("%s: %s is the target's own library and belongs to a module: write it inside `module PATH { … }` or `provides TARGET PATH { … }` (theories.md §5.4)", file, w)
}

// declareHost records one primitive under a module path. The name stored is the FULLY QUALIFIED one, because that is what resolution produces and R1 requires targets and libraries to key the same namespace (modules.md §5).
func (tg *Target) declareHost(d *core.HostDecl, modPath, file string) error {
	if d.Body == nil { // a header, whose definition is the target's own library's or another layer's
		if modPath == "" {
			return outOfModule("`fn "+core.ShowName(d.Name)+" …`", file)
		}
		fm, err := core.ToForm(d.Header())
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		return tg.defineIn(fm, modPath, file)
	}
	// A CONSTANT'S NAME AS A RANGE ENDPOINT needs the constant's value, which may be declared in another file or another layer, so the declaration waits for the finished target (emit/constend.go).
	if namesEndpoint(d) {
		tg.Deferred = append(tg.Deferred, deferred{decl: d, mod: modPath, file: file})
		return nil
	}
	p, err := primOf(d, file)
	if err != nil {
		return err
	}
	if p.Retract != nil {
		p.RetractIn = modPath
	}
	// A MODULE may declare `and` — that is `logic.and`, a qualified name like
	// any other. Only an unqualified declaration collides with the language.
	if modPath == "" && coreNames[p.Name] {
		return fmt.Errorf("%s: %s belongs to the language and cannot be declared by a target "+
			"(docs/spec/booleans.md)", file, p.Name)
	}
	if modPath != "" {
		p.Name = modPath + "." + p.Name
		// a qualified checked form names another module's declaration, a term
		// over this one's operations (templates-research §3), as LLVM's `lang`
		// is over `llvm`; an unqualified one is this module's
		if p.Checked != "" && !strings.Contains(p.Checked, ".") {
			p.Checked = modPath + "." + p.Checked
		}
	}
	if _, dup := tg.Prims.Get(p.Name); dup {
		return fmt.Errorf("%s: %s is declared twice", file, p.Name)
	}
	tg.SetPrim(p.Name, p)
	tg.Names = append(tg.Names, p.Name)
	return nil
}

// formWord is the head of `(word …)`, or a bare word itself, or "".
func formWord(t *core.Term) string {
	switch {
	case t.Kind == core.KName:
		return t.Name
	case t.Kind == core.KApp && len(t.Kids) > 0 && t.Kids[0].Kind == core.KName:
		return t.Kids[0].Name
	}
	return ""
}

// givesOption says whether a declared result is an Option, or a product with one.
func givesOption(t *core.Term) bool {
	if t == nil {
		return false
	}
	cs, _ := tupleComponents(t)
	return formWord(t) == "option" || slices.ContainsFunc(cs, func(c *core.Term) bool { return formWord(c) == "option" })
}

// primOf is the primitive a host declaration is.
func primOf(d *core.HostDecl, path string) (Prim, error) {
	// THE LANGUAGE'S LITERALS ARE NO TARGET'S (docs/spec/booleans.md)
	if d.Name == "true" || d.Name == "false" {
		return Prim{}, fmt.Errorf("%s: `%s` is a literal of the language, not a name a target "+
			"declares (docs/spec/booleans.md)", path, d.Name)
	}
	p := Prim{Name: d.Name, Static: d.Static, Pure: d.Pure, Variadic: d.Variadic, Throws: d.Throws, Implicit: d.Implicit, Where: d.Where, Ensures: d.Ensures, Said: d.Said, Outs: d.Outs, Over: d.Over, CallsLen: d.CallsLen}
	for _, i := range d.InTurn {
		if p.InTurn == nil {
			p.InTurn = map[int]bool{}
		}
		p.InTurn[i] = true
	}
	for _, b := range d.Params {
		p.Names = append(p.Names, b.Name)
		switch opt := b.Set; {
		case b.Set.Kind == core.KName:
			p.Args = append(p.Args, b.Set.Name)
		case core.TypeName(b.Set) != "": // a compound set, `Array(String)`
			p.Args = append(p.Args, core.TypeName(b.Set))
		case formWord(opt) == "cell" && len(opt.Kids) == 2 && formWord(opt.Kids[1]) == "option" && len(opt.Kids[1].Kids) == 2 && core.TypeName(opt.Kids[1].Kids[1]) != "":
			// WHAT A CALL WRITES THAT MAY BE NO HANDLE, `(token ∈ Option(winnt.HANDLE), r ∈ BOOL)`, `&token`: the cell is K's, NULL before the call and where the host wrote none, so what is read of it is the retraction's (ADR 0164)
			p.Args = append(p.Args, "cell "+core.TypeName(opt.Kids[1].Kids[1]))
			p.OutOpts = append(p.OutOpts, len(p.Args)-1)
		case formWord(opt) == "option" && len(opt.Kids) == 2 && core.TypeName(opt.Kids[1]) != "":
			// AN OPTIONAL ARGUMENT, `w ∈ Option(windef.HWND)` (ADR 0146 item 5): the host takes K, and none is its NULL, the section s : Option(K) → P the declaration's definition applies (retract.go). The raw call's argument is K.
			p.Args = append(p.Args, core.TypeName(opt.Kids[1]))
			p.OptArgs = append(p.OptArgs, len(p.Args)-1)
		case core.TypeTerm(b.Set) != "":
			// A NAMED PARAMETER'S SET APPLIED, F(A, …), a target's former's (ADR 0220 item 4): `h ∈ `go/hash`.constructor(H)`
			p.Args = append(p.Args, core.TypeTerm(b.Set))
		default:
			return Prim{}, fmt.Errorf("%s: %s has a bad argument: %s ∈ %s", path, p.Name, b.Name, core.ShowTerm(b.Set))
		}
	}

	// SEVERAL RESULTS, `fn Open(p ∈ String) (ptr, error)`.
	//
	// `Prim.Result` was a single string, and that one field was the largest
	// single obstacle to the whole parasite thesis: it refused **19.8% of Go's
	// callable standard library**, more than every language-level limitation
	// combined, and it compounds, because `(T, error)` is Go's CONSTRUCTOR
	// idiom — so every name it blocked also blocked every method on the type
	// that name would have returned (gostdlib-2026-09-06 §4a).
	//
	// The LANGUAGE has had several results since values.md: `(values a b)` is
	// reader sugar for `(fn (#k) (#k a b))`, the negative product, measured at
	// 0.99x on Go with zero allocations, and NO TARGET DECLARES IT. What was
	// missing was only the ability for a target to say a HOST call has that
	// shape — and the consuming form needs nothing new either, because
	// `((f x) (fn (a b) …))` is how a product is eliminated already.
	//
	// A result type may be COMPOUND: `(array string)`, the same spelling the
	// signature language uses. Without it a target's array types have to be
	// enumerated — `string-array`, `long-array`, `double-array` — which is the
	// suffix explosion `(array V)` exists to delete (tables.md §10), and it
	// showed up as `final /*unknown*/ w = ws[(int) i]` the first time a native
	// Java program indexed the result of `split`. And several results are a
	// TUPLE, `(tuple ptr error)`, exactly as in a program's sig (spec/data.md §3.3).
	switch rt := core.TypeName(d.Result); {
	case needsRetraction(d.Result):
		// A FALLIBLE HOST CALL (spec/errors.md §4): the result as written is
		// kept, and retract.go turns the declaration into the raw call and a
		// definition before anything reads it.
		p.Retract = d.Result
	case core.IsProd(rt):
		p.Results = core.ProdTypes(rt)
	case emptyProduct(d.Result):
		p.Result = core.UnitType
	case rt != "":
		p.Result = rt
	default:
		return Prim{}, fmt.Errorf("%s: %s has a result that is not a set; several results are "+
			"a product, A × B: %s", path, core.ShowName(p.Name), d.Result)
	}

	for _, ip := range d.InPlace {
		p.InPlace = append(p.InPlace, InPlace{Result: ip[0], Arg: ip[1]})
	}
	if d.Index && len(p.Args) != 2 {
		return Prim{}, fmt.Errorf("%s: %s is marked index but does not take a container and an index", path, p.Name)
	}
	p.Index = d.Index
	h := d.Body
	p.Kind, p.Form, p.Import, p.Externs, p.Lib, p.Checked, p.CommaOk, p.Niche = h.Kind, h.Template, h.Import, h.Externs, h.Lib, h.Checked, h.CommaOk, h.Niche
	if c := h.Call; c != nil { // a C function by its symbol (ADR 0094), its arguments terms over the parameters when written
		p.CSym, p.CConv = c.Sym, c.Conv
		if c.Path != nil {
			if p.CAt, p.COf = c.Path, slices.Index(p.Names, c.Sym); p.COf < 0 {
				return Prim{}, fmt.Errorf("%s: %s calls through %s, which is no parameter that C is given", path, core.ShowName(p.Name), c.Sym)
			}
			if p.Lib != "" {
				return Prim{}, fmt.Errorf("%s: %s is called through an address, so it is of no library: the `lib` is not read", path, core.ShowName(p.Name))
			}
			for _, k := range c.Path {
				p.CSym += fmt.Sprintf("[%d]", k)
			}
		}
		p.cargs, p.cargsWritten = c.Args, c.Written
	}
	if c := h.Segment; c != nil {
		p.SegAt, p.SegForm = c.At, c.Template
		if p.SegAt >= len(p.Args) || !core.IsBuffer(p.Args[p.SegAt]) {
			return Prim{}, fmt.Errorf("%s: %s states a segment call for a parameter that is lent no buffer: "+
				"a segment is of a table lent, `inout` (ADR 0190 item 1)", path, core.ShowName(p.Name))
		}
	}
	if p.CommaOk && !givesOption(p.Retract) {
		return Prim{}, fmt.Errorf("%s: %s: `comma_ok` says the host gives an Option(E) as (v, ok), "+
			"so the declared result is Option(E), or a component of it is (spec/typevalues.md §7)", path, core.ShowName(p.Name))
	}
	if err := checkVariadic(p, path); err != nil {
		return Prim{}, err
	}
	if err := takeUnwritten(&p, path); err != nil {
		return Prim{}, err
	}
	if err := takeTaken(&p, path); err != nil {
		return Prim{}, err
	}
	if err := lendingStatement(&p, path); err != nil {
		return Prim{}, err
	}
	return p, nil
}

// ListHole is the hole of a template's last argument, `%s`, or `%[2]s` where a template says one of its arguments twice.
func (p Prim) ListHole() string {
	if n := fmt.Sprintf("%%[%d]s", len(p.Args)); strings.Contains(p.Form, n) {
		return n
	}
	return "%s"
}

// checkVariadic is a variadic declaration's shape (spec/variadic.md §2): its
// last parameter is the list, a table, and its template spreads the last hole.
// A spread is how a host spells a variadic call, so a template that spreads is
// declared variadic, and one without the other is refused.
func checkVariadic(p Prim, path string) error {
	hole := p.ListHole()
	spreads := strings.Contains(p.Form, hole+"...") || strings.Contains(p.Form, "..."+hole) // Go's `f(xs...)`, and JavaScript's `f(...xs)`
	switch {
	case p.Variadic && (len(p.Args) == 0 || !strings.HasPrefix(p.Args[len(p.Args)-1], "array ")):
		return fmt.Errorf("%s: %s is variadic, so its last parameter is the list, a table Array(T); "+
			"got %v (spec/variadic.md)", path, core.ShowName(p.Name), showSets(p.Args))
	case p.Variadic && !spreads:
		return fmt.Errorf("%s: %s is variadic, so its template spreads the list into the host's call, "+
			"%%s... or ...%%s (spec/variadic.md)", path, p.Name)
	case !p.Variadic && spreads && p.Args[len(p.Args)-1] == "string": // a text is no list: `append(b, s...)` is given one value, its bytes (the Go specification, "Appending to and copying slices")
	case !p.Variadic && spreads:
		return fmt.Errorf("%s: %s's template spreads its last argument, %%s..., which is the host's "+
			"variadic call: declare it variadic (spec/variadic.md)", path, p.Name)
	}
	return nil
}

// declareModule reads `(module PATH decl…)` into `frag`, where `prefix` is the
// enclosing module's path, or "" at the top of a file.
//
// A MODULE MAY CONTAIN A MODULE (target-files.md §1a), and a child's path is
// its parent's path followed by its own:
//
//	(module go/encoding/hex … (module InvalidByteError …))
//	  ≡  (module go/encoding/hex …) and (module go/encoding/hex/InvalidByteError …)
//
// That is the trie written as a tree. A module path is a word in Seg* and a set
// of paths ordered by prefix IS a trie, so nesting adds no structure — it names
// the structure that was already there, and the loader erases it here by
// concatenation. Nothing below sees a nested form, so `Target.Prims` is keyed by
// the same fully qualified name either way.
//
// THE ABSOLUTE SPELLING STAYS LEGAL, and must: a target is the glue of its
// fragments, so a file in another layer has to be able to add to
// `go/io/Writer` without nesting inside a `go/io` it does not declare. This is
// the `def` shorthand's shape — sugar with a unique expansion, the long form
// still legal — and not two independent spellings of one construct.
func declareModuleForm(frag *Target, m core.ModuleForm, prefix, path string) error {
	mod := m.Path
	if prefix != "" {
		mod = prefix + "/" + mod
	}
	// An empty segment would make two paths that are not equal compare equal
	// once joined, which is the one thing concatenation must not do.
	for _, seg := range strings.Split(mod, "/") {
		if seg == "" {
			return fmt.Errorf("%s: module path %q has an empty segment; a child is written "+
				"without a leading or trailing `/` (spec/target-files.md §1a)", path, mod)
		}
	}
	for _, form := range m.Items {
		if sub, ok := form.(core.ModuleForm); ok && sub.Target == "" {
			if err := declareModuleForm(frag, sub, mod, path); err != nil {
				return err
			}
			continue
		}
		frag.noteMembers(form, mod)
		if sf, ok := form.(core.SetForm); ok {
			if err := parseType(sf, frag, mod, path); err != nil {
				return err
			}
			continue
		}
		if cf, ok := form.(core.ClaimForm); ok {
			if err := declareClaim(frag, cf, mod, path); err != nil {
				return err
			}
			continue
		}
		if d, ok := form.(*core.HostDecl); ok {
			if err := frag.declareHost(d, mod, path); err != nil {
				return err
			}
			continue
		}
		if df, ok := form.(core.DefForm); ok {
			if err := frag.defineIn(df.F, mod, path); err != nil {
				return err
			}
			continue
		}
		switch f := form.(type) {
		case core.PubForm:
			frag.notePub(f, mod)
		case core.UseForm:
			if err := frag.defineIn(f.F, mod, path); err != nil {
				return err
			}
		case core.ReprForm:
			// `repr T niche host expr "…"`: the absent point of the module's own host type T (spec/errors.md §4.1), by T's qualified name
			if f.Of != "niche" && f.Of != "record" {
				return fmt.Errorf("%s: in a module, `repr T niche host expr \"…\"`, `repr T record { … }` or a record's layout: another choice of representation is the target's, written outside", path)
			}
			if f.Of != "record" || len(f.Methods) > 0 || !strings.Contains(f.Name, ".") { // a product's repr stands in its companion, and names the set by its module
				f.Name = qualify(mod, f.Name)
			}
			if err := declareRepr(f, frag, path); err != nil {
				return err
			}
		case core.LayoutForm:
			frag.declareLayout(f, qualify(mod, f.Name))
		case core.SettingForm:
			if err := declareModulesCalls(f, frag, mod, path); err != nil {
				return err
			}
		case core.ModuleForm:
			return fmt.Errorf("%s: `provides` belongs to no module: a fragment is a file's own form", path)
		default:
			return fmt.Errorf("%s: module %s holds a form of the target's model, which is written outside every module", path, mod)
		}
	}
	return nil
}

// declareModulesCalls records which of a module's own calls wait for a window's messages, and which use the console (ADR 0264, item 5). A LIBRARY'S DLL MAY DO THE WAITING: raylib's does, so no program of it calls GetMessageA, and each opened a
// console. The line stands in the module because there it is said of which target it is, and a library says what its own modules are and no other's (ADR 0184).
func declareModulesCalls(f core.SettingForm, frag *Target, mod, path string) error {
	of := map[string]*[]string{"window": &frag.WindowCalls, "console": &frag.ConsoleCalls}[f.Word]
	if of == nil {
		return fmt.Errorf("%s: `%s` is of a target and of none of its modules: it is written in the target's own file, outside every module", path, f.Word)
	}
	for _, n := range f.Args {
		if !strings.Contains(n, ".") {
			n = qualify(mod, n)
		}
		if m := n[:strings.LastIndex(n, ".")]; m != mod {
			return fmt.Errorf("%s: `%s` in module %s names a call of its own, and %s is %s's", path, f.Word, mod, core.ShowName(n), m)
		}
		*of = append(*of, n)
	}
	return nil
}

// declareLayout records what `repr q c(…)` says of q at a C boundary.
func (tg *Target) declareLayout(f core.LayoutForm, q string) {
	// A CALLBACK'S C SIGNATURE, `repr Q c(x, …) stdcall` (llvm.md §6c): its parameters in C's order and its convention
	if f.Conv != "" {
		if tg.Callbacks == nil {
			tg.Callbacks = map[string]CallbackSig{}
		}
		c := tg.Callbacks[q]
		c.Order, c.Conv = nil, f.Conv
		for _, l := range f.Fields {
			c.Order = append(c.Order, l.Name)
		}
		tg.Callbacks[q] = c
		return
	}
	l := CLayout{Pack: f.Pack, ModelPack: f.ModelPack}
	for _, d := range f.Fields {
		l.Fields = append(l.Fields, d.Name)
		switch {
		case d.N > 0: // an inline array, N elements in the struct itself
			if l.Inline == nil {
				l.Inline = map[string]int64{}
			}
			l.Inline[d.Name] = d.N
		case d.ByPtr: // a nested struct, the field its address
			if l.ByPtr == nil {
				l.ByPtr = map[string]bool{}
			}
			l.ByPtr[d.Name] = true
		case d.Is != "": // a field the declaration determines
			if l.Det == nil {
				l.Det = map[string]Determined{}
			}
			l.Det[d.Name] = Determined{Type: d.Set, Kind: d.Is, Arg: d.Of}
		}
	}
	if tg.Layouts == nil {
		tg.Layouts = map[string]CLayout{}
	}
	tg.Layouts[q] = l
}

// fill applies a template to operands, cycling them to cover however many holes
// the template has. `%s[%s]++` names two operands once each; JS's dictionary
// increment names the same two twice; `fmt.Println(%s)` names its one operand
// once. Repeating a fixed number of times worked only while every stmt
// primitive was a dictionary update.
// Fill applies a template to string operands, ignoring any it does not use.
// `go build -o %s %s` wants both; `node --check %s` wants one.
func Fill(form string, args ...string) string {
	vals := make([]any, len(args))
	for i, a := range args {
		vals[i] = a
	}
	return fill(form, vals)
}

func fill(form string, vals []any) string {
	holes := strings.Count(form, "%s")
	if strings.Contains(form, "%[") || len(vals) == 0 || holes <= len(vals) { // indexed holes (core/jreadtarget.go)
		if form2, vals2, ok := heldWhole(form, vals); ok {
			form, vals = form2, vals2
		}
		if strings.Contains(form, "%[") {
			return fmt.Sprintf(form, vals...)
		}
		return fmt.Sprintf(form, vals[:min(strings.Count(form, "%s"), len(vals))]...)
	}
	out := make([]any, holes)
	for i := range out {
		out[i] = vals[i%len(vals)]
	}
	if form2, out2, ok := heldWhole(form, out); ok {
		form, out = form2, out2
	}
	return fmt.Sprintf(form, out...)
}

// heldWhole puts parentheses about the holes whose argument the host's grammar would read apart. A HOLE TAKES A PRIMARY EXPRESSION, and all a printer writes is one, a name, a call or what stands in parentheses, but for a number: `5` before
// a dot is the beginning of `5.0`, so `5.toFixed(2)` is none of JavaScript's sentences, and `-5` is a sign and a primary, so `--5`, `-2 ** 2` and `-2.5.toFixed(1)` are none, or another (the browser review of 2026-12-24, 1.3). A form is
// read only where an argument is a number. PlantLiteralPasted.
func heldWhole(form string, vals []any) (string, []any, bool) {
	if PlantLiteralPasted || !slices.ContainsFunc(vals, isNumeral) {
		return form, vals, false
	}
	var b strings.Builder
	next, wrapped := 0, false
	for rest := form; ; {
		i := strings.IndexByte(rest, '%')
		if i < 0 || i+1 >= len(rest) {
			b.WriteString(rest)
			return b.String(), vals, wrapped
		}
		b.WriteString(rest[:i])
		verb, k := "", 0
		switch {
		case rest[i+1] == 's':
			verb, k = "%s", next
			next++
		case rest[i+1] == '[':
			if e := strings.Index(rest[i:], "]s"); e > 0 {
				verb = rest[i : i+e+2]
				k, _ = strconv.Atoi(rest[i+2 : i+e])
				k--
			}
		}
		if verb == "" { // `%%`
			b.WriteString(rest[i : i+2])
			rest = rest[i+2:]
			continue
		}
		before, after := b.String(), rest[i+len(verb):]
		if k >= 0 && k < len(vals) && isNumeral(vals[k]) && readApart(before, vals[k].(string), after) {
			verb, wrapped = "("+verb+")", true
		}
		b.WriteString(verb)
		rest = after
	}
}

// PlantLiteralPasted fills a hole with a number as it is written (TestANumberInAHoleIsHeldWhole).
var PlantLiteralPasted bool

func isNumeral(v any) bool {
	s, _ := v.(string)
	if len(s) > 1 && s[0] == '-' {
		s = s[1:]
	}
	return s != "" && (s[0] >= '0' && s[0] <= '9' || s == "Infinity") // no name begins so
}

func readApart(before, n, after string) bool {
	trail := strings.TrimLeft(after, " ")
	if strings.HasPrefix(after, ".") && !strings.HasPrefix(after, "...") {
		return true
	}
	return n[0] == '-' && (strings.HasSuffix(before, "-") || strings.HasPrefix(trail, "**") || strings.HasPrefix(after, "[") || strings.HasPrefix(after, "("))
}

// MaxLenOf is the largest length a table can have on this target: what the
// target declared, or the language's own bound when it declared nothing.
//
// Failure is not a case here, which is the point. Before this, `(len a)` was
// `[0, +inf)` and every counter under a `len` guard was unbounded — 32 of the
// corpus's unproven operations, and every one of them is `(+ i 1)` under
// `(>= i (len a))`.
func (tg *Target) MaxLenOf() int64 {
	if tg.MaxLen != 0 {
		return tg.MaxLen
	}
	return tg.Word.Hi
}

// IntRepr is one integer representation a target can store.
type IntRepr struct {
	Lo, Hi int64
	Spell  string
	// Read and Write, where the host type holds [Lo, Hi] under a reading that
	// is not its own (ADR 0083, an abstraction function): `%s` is the stored
	// value, or the value to store. The JVM's `byte` holds 0..255 read
	// `(b & 0xFF)` and written `(byte) v`. Empty: the host's own reading.
	Read, Write string
}

// ElemRepr is the declared representation a table element of type e takes,
// with its reading (ADR 0083), or false where the element is no narrow range.
func (tg *Target) ElemRepr(e string) (IntRepr, bool) {
	lo, hi, ok := core.IntRange(e)
	if !ok {
		return IntRepr{}, false
	}
	for _, r := range tg.Reprs {
		if r.Lo <= lo && hi <= r.Hi {
			return r, true
		}
	}
	return IntRepr{}, false
}

// reprFor picks the narrowest declared representation that holds [lo,hi], or ""
// if the target declared none that does — in which case the caller falls back
// to the target's plain `int`, which is what it would have used anyway.
//
// Narrowest wins because the declarations are searched in order and a target
// lists them narrowest first. That is a convention rather than a sort, so a
// target author can put a wider one first deliberately and be believed.
func (tg *Target) reprFor(lo, hi int64) string {
	for _, r := range tg.Reprs {
		if r.Lo <= lo && hi <= r.Hi {
			return r.Spell
		}
	}
	return ""
}

// boxed spells a type as an object where the target says one is needed, and as
// itself everywhere else.
func (tg *Target) boxed(name string) string {
	if s, ok := tg.Boxed[tg.ValueType(name)]; ok {
		return s
	}
	return tg.ty(name)
}

// held is ty of a set as one value of it is held: a number of a range in its word, where a table's entries are as narrow as the range is. What a constructor or a declaration over sets writes of T is of one value.
func (tg *Target) held(set string) string {
	if _, _, ok := core.IntRangeBig(set); ok && !PlantHeldNarrow {
		return tg.ty(tg.ValueType(set))
	}
	return tg.ty(set)
}

// PlantProductUnspelled has no spelling of a product inside another set (TestAProcessKeepsAMapOfProducts).
var PlantProductUnspelled bool

// PlantFormersApart has no set of sets inside another (TestGosChannels).
var PlantFormersApart bool

// PlantHeldNarrow writes a range as a table's entries are: a channel of bytes given a word (TestGosChannels).
var PlantHeldNarrow bool

// ty spells one of our type names in the target's own language. An untyped
// target declares no types and this is never consulted.
func (tg *Target) ty(name string) string {
	if s, ok := tg.Types[name]; ok {
		return s
	}
	// A RANGE IN U AND OUTSIDE THE WORD is the unsigned realization (ADR 0026).
	if tg.Word.ValueType(name) == core.U64Type && name != core.U64Type {
		return tg.ty(core.U64Type)
	}
	// A RANGE ABOVE BOTH WORDS is held on the rung above (ADR 0019, 0034), so it
	// spells as the target's big representation. It fell through to `/*…?*/`
	// until defects of ADR 0079's build: no program had an entry point taking
	// one, the only place a declared set is its value's representation (ADR
	// 0079 item 3).
	if name != core.BigType && tg.ValueType(name) == core.BigType {
		if s := tg.ty(core.BigType); !strings.HasPrefix(s, "/*") {
			return s
		}
	}
	// A RANGE spells itself as the representation that holds it, and falls back
	// to the target's own integer when nothing narrower was declared.
	if lo, hi, ok := core.IntRange(name); ok {
		if spell := tg.reprFor(lo, hi); spell != "" {
			return spell
		}
		return tg.ty("int")
	}
	// `(array V)` resolves through ONE declaration — `(array-type "[]%s")` on
	// Go, `"%s[]"` on Java — instead of enumerating an entry per element type.
	//
	// That enumeration is what tables.md §10 called "the suffix explosion", and
	// it is the surface this construct deletes: Go declared seven `slice-*`
	// types and nineteen `at-*`/`make-*`/`set-*`/`len` primitives, and the four
	// targets together declared 54. They existed because the type language had
	// no constructor.
	// `(map K V)` resolves through ONE declaration, for `array`'s reason: the
	// alternative is an entry per (K, V) pair, and Java's collections showed
	// what that costs — `targets/java/util.oro` says the suffix explosion is
	// "the same limitation squared" there, one name per (container, K, V).
	if k, v, ok := core.MapTypes(name); ok {
		if tg.MapType != "" {
			// BOXED type arguments. A JVM generic cannot be instantiated at a
			// primitive, so `map int int` is `Map<Long,Long>` and not
			// `Map<long,long>`. On a host that boxes nothing this is `ty`.
			return Fill(tg.MapType, tg.boxed(k), tg.boxed(v))
		}
		// A target with no types — JavaScript, windows — spells a map nothing
		// at all, which is why neither declares one.
		return ""
	}
	// `(cell T)` resolves through ONE declaration too, `(type (cell A) (host
	// "*%s"))` on Go: the address a host writes through (spec/local.md §5). A
	// target that declares none has no host that takes one.
	if elem := core.CellElem(name); elem != "" {
		if tg.CellType != "" {
			return Fill(tg.CellType, tg.ty(elem))
		}
		return ""
	}
	// AN APPLIED FORMER OF THE TARGET'S, F(A₁, …, Aₙ), is its template filled with the arguments' spellings (ADR 0220 item 4)
	if ctor, args, ok := core.Applied(name); ok {
		if form, ok := tg.Formers[ctor]; ok {
			spelled := make([]string, len(args))
			for i, a := range args {
				spelled[i] = tg.held(a)
			}
			return Fill(form, spelled...)
		}
	}
	if elem := core.ArrayElem(name); elem != "" {
		if tg.ArrayType != "" {
			return Fill(tg.ArrayType, tg.ty(elem))
		}
		// A target with no types — JavaScript, windows — spells an array
		// nothing at all, which is why neither declares one.
		return ""
	}
	// A MAP'S PRODUCT VALUE (emit/mapprod.go) is on Go a struct, its fields the components in order, what a hand-written map of records holds: wherever the map stands, a table of a process's state among them
	if parts := core.ProdTypes(name); len(parts) >= 2 && !PlantProductUnspelled {
		if b, _ := tg.ResolveBackend(); b == "go" {
			fields := make([]string, len(parts))
			for j, c := range parts {
				fields[j] = fmt.Sprintf("c%d %s", j, tg.held(c))
			}
			return "struct{ " + strings.Join(fields, "; ") + " }"
		}
	}
	if name == "" {
		return "/*unknown*/"
	}
	return "/*" + name + "?*/"
}

// WriteProgram lays out a complete, buildable source tree for one entry point.
//
// Module structure does not survive into the artifact: reduction is
// whole-program and fusion crosses every boundary, so there is nothing smaller
// than the program to emit separately (build.md §3). One artifact, shaped by the
// target.
func (tg *Target) WriteProgram(dir, code, entry string) error {
	// A LAYOUT IS THE BACKEND'S, so a layer over `js` is one module (ADR 0193).
	layout, _ := tg.ResolveBackend()
	// A WINDOWS MEMBER'S LAYOUT IS ITS TRIPLE'S OS (ADR 0122): every member,
	// windows-v3 among them (ADR 0142), is one module and a batch file.
	if strings.HasSuffix(tg.Triple, "-windows-msvc") {
		layout = "windows"
	}
	switch layout {
	case OwnPrinter: // what it wrote is the artifact
		if tg.Artifact == "" {
			return fmt.Errorf("target %q writes its code by `printer`, and says no `artifact \"FILE\"` to put it in", tg.Name)
		}
		return os.WriteFile(filepath.Join(dir, tg.Artifact), []byte(code), 0o644)
	case "go":
		named := goFileNames(tg.Printed().Imports, map[string]string{entry: code})
		var b strings.Builder
		b.WriteString("// Code generated by oroboros. DO NOT EDIT.\n\npackage main\n\n")
		if len(tg.Printed().Imports) > 0 {
			b.WriteString("import (\n")
			for _, imp := range sortedSet(tg.Printed().Imports) {
				fmt.Fprintf(&b, "\t%s\n", named.spec(imp))
			}
			b.WriteString(")\n\n")
		}
		b.WriteString(tg.Printed().GoConstDecls())
		b.WriteString(named.write(code))
		// Go's entry point takes no arguments and returns nothing, so the
		// emitted function's value is discarded here rather than in the
		// language, which has no notion of discarding one.
		fmt.Fprintf(&b, "\nfunc main() {\n\t%s()\n}\n", export(entry))
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(b.String()), 0o644); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, "go.mod"),
			[]byte("module oroprog\n\ngo "+goLine(installedGo())+"\n"), 0o644)

	case "js":
		// One ES module. The entry is called at load, which is what running a
		// module means on this host: there is no separate entry convention to
		// honour, so there is nothing to wrap.
		var b strings.Builder
		b.WriteString("// Code generated by oroboros. DO NOT EDIT.\n\n")
		// A MODULE'S IMPORTS COME FIRST, AND THIS BACKEND HAD NONE.
		//
		// `(import ...)` is one field of the shared target format: Go collects it,
		// Java collects it, x86 turns it into an extern - and JavaScript DROPPED it,
		// silently, because no target file for this host had ever declared one. A
		// path nothing runs is a path nothing checks, and here that was a whole
		// backend: the first primitive on this target needing a module could not
		// have had one.
		//
		// Sorted, because backend-2026-09-06 found the emitter was not a function of
		// its input and the fix is an order rather than a hope.
		for _, imp := range sortedSet(tg.Printed().JSImports) {
			fmt.Fprintf(&b, "import * as %s from %q;\n", jsImportAlias(imp), imp)
		}
		if len(tg.Printed().JSImports) > 0 {
			b.WriteString("\n")
		}
		b.WriteString(tg.Printed().jsGlobals())
		b.WriteString(code)
		fmt.Fprintf(&b, "\n%s();\n", jsMangle(entry))
		return os.WriteFile(filepath.Join(dir, "main.mjs"), []byte(b.String()), 0o644)

	case "java":
		// One class. Java's entry is fixed by the JVM -- public static void
		// main(String[]) -- so the emitted function is called from it and its
		// value discarded, exactly as on Go.
		var b strings.Builder
		b.WriteString("// Code generated by oroboros. DO NOT EDIT.\n\n")
		for _, imp := range sortedSet(tg.Printed().JavaImports) {
			fmt.Fprintf(&b, "import %s;\n", imp)
		}
		if len(tg.Printed().JavaImports) > 0 {
			b.WriteString("\n")
		}
		b.WriteString("public final class Main {\n")
		b.WriteString(tg.Printed().JavaConstDecls())
		// THE RECORDS SHARED BY SHAPE, as JavaFile writes them: a map whose value
		// is a product holds one (emit/mapprod.go), and a built program that
		// declared none had written none.
		recs := make([]string, 0, len(tg.Printed().JavaRecords))
		for r := range tg.Printed().JavaRecords {
			recs = append(recs, r)
		}
		sort.Strings(recs)
		for _, r := range recs {
			b.WriteString(tg.Printed().JavaRecords[r])
		}
		// THE COMMAND LINE IS THE ONE THING A JVM PROGRAM CANNOT ASK FOR.
		//
		// Go has `os.Args` and Node has `process.argv`; the JVM hands its
		// arguments to `main` and offers no global, so `os.Args` on this target is
		// the only declaration in any target file that needs the program LAYOUT to
		// cooperate. It is emitted only when something reads it, which keeps every
		// program that does not byte-identical - and the test is the honest one,
		// since the name appearing in the code is exactly what makes the field
		// necessary.
		//
		// The empty string at index 0 is the parasite model rather than padding:
		// `os.Args` and `process.argv.slice(1)` both start with the program, so
		// prepending one here makes `(av 1)` the first argument on all three hosts.
		wantArgs := strings.Contains(code, "oroArgs")
		if wantArgs {
			b.WriteString("\tstatic String[] oroArgs = new String[0];\n")
		}
		b.WriteString(code)
		b.WriteString("\n\tpublic static void main(String[] args) {\n")
		if wantArgs {
			b.WriteString("\t\toroArgs = new String[args.length + 1];\n")
			b.WriteString("\t\toroArgs[0] = \"\";\n")
			b.WriteString("\t\tSystem.arraycopy(args, 0, oroArgs, 1, args.length);\n")
		}
		fmt.Fprintf(&b, "\t\t%s();\n\t}\n}\n", javaMangle(entry))
		return os.WriteFile(filepath.Join(dir, "Main.java"), []byte(b.String()), 0o644)

	case "windows", "windows32":
		// One module and one batch file: clang compiles the module
		// (docs/spec/llvm.md §2) and LLVM's lld-link links it with no C runtime. The
		// batch file exists because Build is split on whitespace and run without
		// a shell, and the Windows toolchains live under paths with spaces in
		// them (windows-target.md 6), so discovery moves into the script.
		if err := os.WriteFile(filepath.Join(dir, "main.ll"), []byte(code), 0o644); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "main.manifest"), []byte(Manifest), 0o644); err != nil {
			return err
		}
		// THE TRIPLE'S RUNTIME (ADR 0123), beside the program: what the code
		// generator calls for an instruction it does not expand.
		runtime := tg.Runtime != "" && !PlantRuntimeUnlinked
		if runtime {
			text, err := tg.RuntimeText()
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dir, "rt.ll"), text, 0o644); err != nil {
				return err
			}
		}
		// THE IMPORT LIBRARIES, from the module itself (ADR 0169): one `.def`
		// per DLL its declarations name
		defs, err := tg.ImportDefs(tg.Triple, code)
		if err != nil {
			return fmt.Errorf("target %s: %w", tg.Name, err)
		}
		for _, d := range defs {
			if err := os.WriteFile(filepath.Join(dir, d.DLL+".def"), []byte(d.DefText()), 0o644); err != nil {
				return err
			}
		}
		script, err := buildScript(tg.Triple, defs, runtime)
		if err != nil {
			return fmt.Errorf("target %s: %w", tg.Name, err)
		}
		return os.WriteFile(filepath.Join(dir, "build.bat"), []byte(script), 0o644)
	}
	return fmt.Errorf("target %q has no program layout", tg.Name)
}

// buildBat finds LLVM's clang, llvm-dlltool and lld-link, then runs them:
// where the official LLVM release installs them, or else on PATH. The
// toolchain is a function of the triple (ADR 0167) and the import libraries a
// function of the program (ADR 0169): each DLL's is made from its `.def`, which
// WriteProgram derives from the module, so nothing installed but LLVM is read.
const buildBat = `@echo off
setlocal enabledelayedexpansion
set "LLVM=%LOCALAPPDATA%\Programs\LLVM\bin"
set "CLANG=!LLVM!\clang.exe"
if not exist "!CLANG!" set "CLANG=clang"
set "LLD=!LLVM!\lld-link.exe"
if not exist "!LLD!" set "LLD=lld-link"
set "DLLTOOL=!LLVM!\llvm-dlltool.exe"
if not exist "!DLLTOOL!" set "DLLTOOL=llvm-dlltool"
"!CLANG!" --target={{TRIPLE}} -O2 -Wno-override-module -c -o main.obj main.ll || exit /b 1
{{RUNTIME}}{{IMPLIBS}}"!LLD!" -nologo -subsystem:console -entry:main -manifest:embed -manifestinput:main.manifest main.obj {{OBJS}}{{LIBS}} -out:main.exe || exit /b 1
`

// Manifest declares UTF-8 the process's code page (llvm.md §2): Win32's `A`
// functions read their bytes in it, and the language's strings are UTF-8, so
// with it a string's bytes are the text the program means. Windows 10 1903 and
// later read it; GetACP answers 65001 (gauntlet/stdlib/acceptance/code-page.oro).
const Manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly manifestVersion="1.0" xmlns="urn:schemas-microsoft-com:asm.v1">
  <application xmlns="urn:schemas-microsoft-com:asm.v3">
    <windowsSettings>
      <activeCodePage xmlns="http://schemas.microsoft.com/SMI/2019/WindowsSettings">UTF-8</activeCodePage>
    </windowsSettings>
  </application>
</assembly>
`

// buildScript fills the build: clang told the triple, each import library made
// from its DLL's `.def` by llvm-dlltool at the triple's machine (`-k` on i686,
// the stdcall decoration killed in the export's name), and lld-link given
// them, sorted, so the script is a function of the program and the target.
//
// THE TOOLCHAIN IS A FUNCTION OF THE TRIPLE (ADR 0167, amending ADR 0122 item
// 6): clang told the triple, since its default target overrides the module's
// own (the warning -Wno-override-module silences; triple-research §2 item 1).
//
// A RUNTIME (ADR 0123) is compiled by the same clang and linked first.
func buildScript(triple string, defs []ImportDef, runtime bool) (string, error) {
	if triple == "" {
		triple = "x86_64-pc-windows-msvc"
	}
	machine, kill, err := DlltoolMachine(triple)
	if err != nil {
		return "", err
	}
	var libs []string
	var imp strings.Builder
	for _, d := range defs {
		k := ""
		if kill {
			k = " -k"
		}
		fmt.Fprintf(&imp, "\"!DLLTOOL!\" -m %s%s -d %s.def -l %s.lib || exit /b 1\n", machine, k, d.DLL, d.DLL)
		libs = append(libs, d.DLL+".lib")
	}
	s := strings.Replace(buildBat, "{{LIBS}}", strings.Join(libs, " "), 1)
	rt, objs := "", ""
	if runtime {
		rt = "\"!CLANG!\" --target={{TRIPLE}} -O2 -Wno-override-module -c -o rt.obj rt.ll || exit /b 1\n"
		objs = "rt.obj "
	}
	s = strings.Replace(s, "{{RUNTIME}}", rt, 1)
	s = strings.Replace(s, "{{IMPLIBS}}", imp.String(), 1)
	s = strings.Replace(s, "{{OBJS}}", objs, 1)
	return strings.ReplaceAll(s, "{{TRIPLE}}", triple), nil
}

// DlltoolMachine is llvm-dlltool's name for a triple's ISA, and whether its
// stdcall decoration is killed in the export's name (i686, whose symbols are
// F@N where the DLL exports F): a function of the triple's first component, as
// DigitBits is. A triple whose ISA it does not know is refused rather than
// given another ISA's libraries.
func DlltoolMachine(triple string) (string, bool, error) {
	isa, _, _ := strings.Cut(triple, "-")
	switch isa {
	case "x86_64":
		return "i386:x86-64", false, nil
	case "i686", "i386":
		return "i386", true, nil
	case "aarch64":
		return "arm64", false, nil
	}
	return "", false, fmt.Errorf("the triple %q names an ISA whose import libraries are not known (ADR 0169)", triple)
}

// DigitBits is the bits of K(ℕ*)'s digit on this target (ADR 0124): the
// triple's native word, whose double word the machine multiplies into and
// divides, the largest base ADR 0106's theorem allows. It is a function of
// the triple's ISA, 64 on x86_64 and 32 on i686; a triple whose ISA this
// does not know has no digit, and a program needing one is refused.
func (tg *Target) DigitBits() (int, error) {
	arch, _, _ := strings.Cut(tg.Triple, "-")
	switch arch {
	case "x86_64":
		return 64, nil
	case "i686", "i386":
		return 32, nil
	}
	return 0, fmt.Errorf("target %s: K(ℕ*) needs its digit, the triple's native word, and the "+
		"triple %q names an ISA whose word is not known (ADR 0124)", tg.Name, tg.Triple)
}

// RuntimeText is the triple's runtime module, `runtime`'s file found under the
// target's library directories (ADR 0123).
func (tg *Target) RuntimeText() ([]byte, error) {
	for _, d := range tg.OwnLibs {
		if b, err := core.ReadSource(filepath.Join(d, filepath.FromSlash(tg.Runtime))); err == nil {
			return b, nil
		}
	}
	return nil, fmt.Errorf("target %s: `runtime %q` is under none of its library directories %v; "+
		"it is written by `bash gauntlet/regen.sh` (ADR 0123)", tg.Name, tg.Runtime, tg.OwnLibs)
}

// PlantRuntimeUnlinked builds a program without its triple's runtime:
// TestTheTriplesRuntimeDivides must see the link refuse __aulldiv.
var PlantRuntimeUnlinked bool

func sortedSet(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// PlantUnsaidGivenBack takes a function whose giving back is not said for one the call gives back, as before ADR 0268 item 3 (TestAFunctionUnsaidIsKept).
var PlantUnsaidGivenBack bool

// settleKept: OF A FUNCTION GIVEN TO A HOST, WHAT IS UNSAID IS THE TOP (ADR 0268 item 3): it may be kept, unless the declaration gives it back, `ensure f' ↦ _`.
func (tg *Target) settleKept() {
	var names []string
	for n, p := range tg.Prims.All() {
		for i, a := range p.Args {
			if strings.HasPrefix(a, CallbackPrefix) && !p.Kept[i] && !(i < len(p.Names) && p.Back[p.Names[i]]) && !PlantUnsaidGivenBack {
				names = append(names, n)
				break
			}
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		kept := map[int]bool{}
		for i := range p.Kept {
			kept[i] = true
		}
		for i, a := range p.Args {
			if strings.HasPrefix(a, CallbackPrefix) && !(i < len(p.Names) && p.Back[p.Names[i]]) {
				kept[i] = true
			}
		}
		p.Kept = kept
		tg.SetPrim(n, p)
	}
}

// checkKept holds `kept` to a callback parameter, whose function it is of, and to a host
// whose own closure lives as long as something holds it. On LLVM a function a C call
// keeps needs its code lifted and its storage static (llvm.md §6c), at a parameter not
// built; the JVM has the closure, and no declaration needs it there.
func (tg *Target) checkKept() error {
	b, _ := tg.ResolveBackend()
	var names []string
	for n, p := range tg.Prims.All() {
		if len(p.Kept) > 0 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		for i := range p.Kept {
			if i < len(p.Args) && core.IsCell(p.Args[i]) {
				// a struct it keeps the address of (core/keptstruct.go)
				if _, _, ok := tg.CStruct(core.CellElem(p.Args[i])); ok && p.CSym != "" {
					continue
				}
			}
			if i >= len(p.Args) || !strings.HasPrefix(p.Args[i], CallbackPrefix) {
				return fmt.Errorf("%s keeps its parameter %d, which is no function and no C struct's cell: a "+
					"host keeps a function, or the address of a struct it is lent (ADR 0191, 0268)", core.ShowName(n), i+1)
			}
			if b != "js" && b != "go" && b != "" {
				f := "f"
				if i < len(p.Names) && p.Names[i] != "" {
					f = core.Spell(p.Names[i])
				}
				return fmt.Errorf("%s may keep the function it is given past the call, which is not built on target %s (ADR 0193): it is JavaScript's and Go's, whose "+
					"closure lives as long as the host holds it. If the call gives it back, its header says so, `ensure %s' ↦ _` (ADR 0268)", core.ShowName(n), tg.Name, f)
			}
		}
	}
	return nil
}

// resolveEdges reads an edge's sets where the axiom stands, lexically, as every set
// of a declaration is: `axiom Element ⊆ Node` in module browser is of browser.Node.
// An edge to a set that is declared nowhere would say nothing, so it is refused.
func (tg *Target) resolveEdges() error {
	if PlantEdgesBare {
		return nil
	}
	for _, s := range slices.Sorted(maps.Keys(tg.Memory)) {
		if !core.IsF64Set(s) && (tg.Types[s] == "" || tg.Types[s] != tg.Types[core.F64Name]) {
			return fmt.Errorf("`repr %s host …` chooses how a range, a set of floating numbers or the host's own set of them is held, and %s is none", core.ShowSet(s), core.ShowSet(s))
		}
	}
	var subs []string
	for s := range tg.Implements {
		subs = append(subs, s)
	}
	sort.Strings(subs)
	for _, sub := range subs {
		// AN AXIOM'S SUBJECT IS A SET TOO: inside a module it is the module's own, so another module's type written there
		// named a set nothing declares, and its edge was dropped in silence (`axiom `go/image`.RGBA ⊆ draw.Image` inside
		// go/image/draw, golibdraw-2026-12-09). PlantAxiomSubjectUnchecked leaves it unchecked.
		_, former := tg.Formers[sub]
		if _, ok := tg.Types[sub]; !ok && !former && sub != "any" && !PlantAxiomSubjectUnchecked {
			return fmt.Errorf("`axiom %s ⊆ …`: no set %s is declared; inside a module an axiom's subject is that module's own, "+
				"so another module's type goes at the file's root", core.ShowSet(sub), core.ShowSet(sub))
		}
		for j, i := range tg.Implements[sub] {
			if i == SharedSet { // what every process may hold at once (ADR 0267): no type of a host's
				continue
			}
			if former {
				q := tg.named(moduleOf(sub), i, func(n string) bool { _, ok := tg.Formers[n]; return ok })
				if q == "" {
					return fmt.Errorf("`axiom %s(…) ⊆ %s(…)`: no set of sets %s is declared", core.ShowSet(sub), core.ShowSet(i), core.ShowSet(i))
				}
				tg.Implements[sub][j] = q
				continue
			}
			r := tg.setNamed(moduleOf(sub), i)
			if _, ok := tg.Types[r]; !ok {
				return fmt.Errorf("`axiom %s ⊆ %s`: no set %s is declared", core.ShowSet(sub), core.ShowSet(i), core.ShowSet(i))
			}
			tg.Implements[sub][j] = r
		}
	}
	return nil
}

// IsShared says every value of ty may be held by two processes at once. A language's value never changes, so a number, a text, a table and a product of them are; a
// buffer and a cell are written, and by whom is not said; a host's own type is where an axiom says so.
func (tg *Target) IsShared(ty string) bool {
	for _, mode := range []string{"buffer ", "cell ", CallbackPrefix} {
		if strings.HasPrefix(ty, mode) {
			return false
		}
	}
	if _, ok := core.AddressOf(ty); ok && !PlantAddressByItsMessages {
		return true // a process's name, whatever it may be sent: `Address(result.Result(Int, Int))` was read as a type of a module's
	}
	if x := core.ArrayElem(ty); x != "" {
		return tg.IsShared(x)
	}
	if x := core.OptionElem(ty); x != "" {
		return tg.IsShared(x)
	}
	if _, v, ok := core.MapTypes(ty); ok {
		return tg.IsShared(v)
	}
	switch ty { // a language's sort is among the types a target gives a host's
	case "int", "bool", "string", "u64", core.F64Name, core.NumType, core.BigType, core.UnitType:
		return true
	}
	if head, _, ok := core.Applied(ty); ok { // a set for each T, of every one of which the axiom is
		if _, former := tg.Formers[head]; former {
			ty = head
		}
	}
	if _, host := tg.Types[ty]; !host && tg.Formers[ty] == "" {
		return !strings.Contains(ty, ".") // a module's name that names no type is no language's sort
	}
	for _, i := range tg.Implements[ty] {
		if i == SharedSet {
			return true
		}
	}
	return false
}

// PlantAddressByItsMessages reads an address for what may be sent to it, as before (TestAnAddressIsSharedWhateverItsMessages).
var PlantAddressByItsMessages bool

// PlantTextHolds counts a text among what a value is put in, so the calls that take a text and any value are refused (TestWhatASharedObjectHoldsIsShared).
var PlantTextHolds bool

// handsKey is the target's cache of the shared types a value can be got out of.
type handsKey struct{}

// HandsOut says that ty is a host's object every process may hold and some call answers the host's empty interface from one: sync.Map's Load, a Context's Value. What is
// put in it is then held by whoever holds it (ADR 0267; sharedcontents-2026-12-23). A Logger answers none, and what it holds is its own.
func (tg *Target) HandsOut(ty string) bool {
	if v, ok := tg.Cache().Load(handsKey{}); ok {
		return v.(map[string]bool)[ty]
	}
	out := map[string]bool{}
	for _, p := range tg.Prims.All() {
		box := false
		if p.Kind == "stmt" || p.Program && !PlantProgramsHandsOut { // its value is what it was given, not one got out; and what a function of the program answers it got of the host's by a call of its own
			continue
		}
		for _, r := range append([]string{p.Result}, p.Results...) {
			if x := core.OptionElem(r); x != "" {
				r = x
			}
			box = box || r != "" && tg.IsEmptyInterface(r)
		}
		for _, a := range p.Args {
			if box && a != "" && strings.Contains(a, ".") && !strings.Contains(a, " ") && tg.IsShared(a) && (tg.Types[a] != "string" || PlantTextHolds) {
				out[a] = true // not of a text, whose value never changes: nothing is put in one
			}
		}
	}
	tg.Cache().Store(handsKey{}, out)
	return out[ty]
}

// PlantProgramsHandsOut reads a function of the program as a host's (TestABodyIsNoCallOfTheHosts).
var PlantProgramsHandsOut bool

// SharedSet is the values the right to use which may be duplicated and is the same in every process (ADR 0267 item 2): the language's values, and a host's type
// where `axiom T ⊆ Shared` says it, on the host's own sentence (TestEverySharedTypeIsItsHostsSentence).
const SharedSet = "Shared"

// PlantAxiomSubjectUnchecked lets an axiom's subject name no declared set, its edge dropped in silence
// (TestAnAxiomsSubjectIsADeclaredSet).
var PlantAxiomSubjectUnchecked bool

// PlantEdgesBare leaves an axiom's bare names unresolved: the edge is to a set nothing
// has, and an Element is refused where a Node is wanted (TestAnAxiomsNamesAreItsModules).
var PlantEdgesBare bool

// closeImplements makes the declared edges a PREORDER: reflexive by
// `compatible`'s own equality, and transitive here.
//
// Transitivity is not decoration. `io.ReadCloser` embeds `io.Reader`, so a type
// declared to satisfy the first satisfies the second -- and a target file that
// had to spell out every consequence would be stating a closure by hand and
// getting it wrong. The relation is finite and small, so the closure is the
// obvious fixed point rather than anything clever.
//
// ANTISYMMETRIC RATHER THAN SYMMETRIC, which is the whole difference from
// `compatible`: a `*os.File` goes where an `io.Reader` is wanted and an
// `io.Reader` does not go where a `*os.File` is wanted. Subsumption FORGETS
// (every method but the interface's own), and forgetting has a direction.
func (tg *Target) closeImplements() {
	if len(tg.Implements) == 0 {
		return
	}
	for {
		grew := false
		for sub, ifs := range tg.Implements {
			have := map[string]bool{}
			for _, i := range ifs {
				have[i] = true
			}
			for _, i := range ifs {
				for _, up := range tg.Implements[i] {
					if up == sub || have[up] {
						continue
					}
					have[up] = true
					tg.Implements[sub] = append(tg.Implements[sub], up)
					grew = true
				}
			}
		}
		if !grew {
			break
		}
	}
	for sub, ifs := range tg.Implements {
		seen := map[string]bool{}
		out := ifs[:0]
		for _, i := range ifs {
			if !seen[i] {
				seen[i] = true
				out = append(out, i)
			}
		}
		sort.Strings(out)
		tg.Implements[sub] = out
	}
}

// Subsumes reports whether a value of type `got` may stand where `want` is
// declared. It is a LOOKUP: the relation is ground, finite and declared, so
// there is no inference, no variance and no fixed point to run here.
//
// The emitted text is unchanged either way -- see the Implements field. This
// answers a question the type checker asks and nothing else.
// JoinSameRepr is the join of two types under the declared subsumption, taken
// only where they are COMPARABLE and have ONE REPRESENTATION: A ≤ B with
// ρ(A) = ρ(B) gives B. It is what a value has when either of two values flows
// into it, a conditional's result or a function's (types.md §3.2), and the
// checker and the IR's typing both read it here.
//
// Comparable, because a least upper bound of two incomparable types need not
// exist or be unique, and choosing one would be inference the relation does
// not license. One representation, because the coercion is then the identity
// on the stored value as well as in meaning: ADR 0030's string ≤ bytestring,
// both Go's `string`. A concrete type below its interface is a different host
// type, and holding the join there is not built.
func (tg *Target) JoinSameRepr(a, b string) (string, bool) {
	va, vb := tg.ValueType(a), tg.ValueType(b)
	if ha, hb := tg.Types[va], tg.Types[vb]; ha == "" || ha != hb {
		return "", false
	}
	// STRICTLY below: two names of one host type subsume each other, and a
	// join that picked either would have a fixed point iteration swap them
	// forever.
	up, down := tg.Subsumes(va, vb), tg.Subsumes(vb, va)
	switch {
	case up && !down:
		return b, true
	case down && !up:
		return a, true
	}
	return "", false
}

// Between is a declared type T with every one of from below it and it below every one of uses (types.md §3.2): the join of host types a value of
// two is held at. The declared order is no lattice, so where several lie between, the one with no other above it, the first by name; "" for none.
// The host's empty interface, which holds everything and answers nothing, only where a use takes that alone.
func (tg *Target) Between(from, uses []string) string {
	below := func(a, b string) bool { return a == b || tg.SameHostType(a, b) || tg.Subsumes(a, b) }
	fits := func(t string) bool {
		for _, s := range from {
			if !below(s, t) {
				return false
			}
		}
		for _, u := range uses {
			if u != "any" && !below(t, u) {
				return false
			}
		}
		return true
	}
	seen := map[string]bool{}
	var found []string
	add := func(t string) {
		if !seen[t] && !tg.IsEmptyInterface(t) {
			seen[t] = true
			if fits(t) {
				found = append(found, t)
			}
		}
	}
	for _, s := range from {
		add(s)
		for sub, ups := range tg.Implements {
			if sub != "any" && (sub == s || tg.SameHostType(sub, s)) {
				for _, t := range ups {
					add(t)
				}
			}
		}
	}
	sort.Strings(found)
	for _, t := range found {
		top := true
		for _, u := range found {
			top = top && (u == t || tg.SameHostType(u, t) || !tg.Subsumes(t, u))
		}
		if top {
			return t
		}
	}
	for _, u := range uses {
		if tg.IsEmptyInterface(u) && fits(u) {
			return u
		}
	}
	return ""
}

// IsEmptyInterface says ty is the host's empty interface, Σ_T T (ADR 0045, 0190): every type that is one host value is below it.
func (tg *Target) IsEmptyInterface(ty string) bool {
	if tg == nil || ty == "" {
		return false
	}
	for _, i := range tg.Implements["any"] {
		if i == ty || tg.SameHostType(i, ty) {
			return true
		}
	}
	return false
}

func (tg *Target) Subsumes(got, want string) bool {
	if tg == nil || got == "" || want == "" || got == want {
		return got == want && got != ""
	}
	// OF EVERY T, `axiom Chan(T) ⊆ RecvChan(T)`: at one T each, so of the same
	if f, as, ok := core.Applied(got); ok {
		if g, bs, ok := core.Applied(want); ok && slices.Equal(as, bs) && slices.Contains(tg.Implements[f], g) && !PlantFormersApart {
			return true
		}
	}
	// THE EMPTY INTERFACE, `(implements any I)`: an interface with no methods
	// is satisfied by every type, since methods(I) = ∅ ⊆ methods(T) holds
	// vacuously, so it is the top of the host's interface order (Go's `any`,
	// ∃X. X). Every type, that is, whose value is ONE host value, which is what
	// a box holds (oneHostValue). It is the one edge whose subject is not a
	// ground name, and the derivation the Implements field declines is trivial
	// here: there is no method signature to compare (spec/types.md §3.3).
	if ifs, ok := tg.Implements["any"]; ok && tg.oneHostValue(got) {
		for _, i := range ifs {
			if i == want || tg.SameHostType(i, want) {
				return true
			}
		}
	}
	// BY REALIZATION ON BOTH ENDS, because a type owned by its module means one
	// host type may have two keys — a hand file's `go/io.Writer` and a generated
	// `io-Writer` (SameHostType).
	for subj, ifs := range tg.Implements {
		if subj == "any" {
			continue
		}
		if subj != got && !tg.SameHostType(subj, got) {
			continue
		}
		for _, i := range ifs {
			if i == want || tg.SameHostType(i, want) {
				return true
			}
		}
	}
	return false
}

// HasSubtypes reports whether some type stands below t by a declared or derived
// subsumption: t is an interface something implements, or the empty interface.
func (tg *Target) HasSubtypes(t string) bool {
	for _, ifs := range tg.Implements {
		for _, i := range ifs {
			if i == t || tg.SameHostType(i, t) {
				return true
			}
		}
	}
	return false
}

// oneHostValue reports whether a value of type t is ONE host value, which is
// what the empty interface boxes (spec/types.md §3.3): an integer, a float, a
// boolean, a string, a host type, or a frozen table. Not a tuple or a
// sum, which are several values at a boundary; not a live buffer, which a box
// would let the host alias while the program still writes it (ADR 0018); not a
// function, which may not escape staging; not `any`, which is no type.
func (tg *Target) oneHostValue(t string) bool {
	switch {
	case t == "" || t == "any" || core.IsBuffer(t):
		return false
	case t == "int" || t == "bool" || t == "f64" || t == "string":
		return true
	case core.IsCell(t): // an address
		return true
	}
	if _, _, ok := core.IntRangeBig(t); ok {
		return true
	}
	// A FROZEN TABLE IS ONE HOST VALUE, whatever its element, open included:
	// an element is one value by construction, since a table of tuples is
	// flattened before the checker runs (products.md), a buffer may not be an
	// element (ADR 0020), and a function cannot be stored.
	//
	// WHOSE HOST TYPE ITS SET SAYS (ADR 0190 item 4). What enters a box enters at a host
	// type, and a table's of integers is chosen (Theorem D′): `[97, 98, 99]` went into
	// json.Marshal as the `[]int` that prints `[97,98,99]` or the `[]byte` that prints
	// "YWJj", by what else the program stored. So one enters by a declaration that fixes
	// its class and names its type (`go.ints`), and one of a single representation as it is.
	if e, ok := strings.CutPrefix(t, "array "); ok {
		if PlantTableEntersBox {
			return true
		}
		if _, _, ok := core.IntRangeBig(e); ok || e == "int" || e == core.U64Type || e == core.BigType || openTable(t) {
			return false
		}
		return tg.oneHostValue(e)
	}
	if i := strings.IndexByte(t, '('); i > 0 && !PlantConstructedUnboxed { // a set a constructor makes, `unique.Handle(go.bytestring)`, is one type of the host's
		_, made := tg.Formers[t[:i]]
		return made
	}
	_, host := tg.Types[t]
	return host
}

// PlantConstructedUnboxed keeps a value of a set a constructor makes out of the host's empty interface, as before (TestAConstructedSetEntersABox).
var PlantConstructedUnboxed bool

// PlantTableEntersBox lets a table of integers into the host's box, as before, at whichever
// representation was chosen for it (TestATableEntersABoxByItsHostType).
var PlantTableEntersBox bool

// SameHostType reports whether two of OUR names denote ONE host type: they
// realize the same spelling.
//
// A TYPE'S IDENTITY IS ITS REALIZATION. The pool maps a name to the host's own
// spelling, and for an opaque host type that spelling IS the type — so two names
// realizing "io.Writer" name one thing however each is keyed. Nothing had to ask
// while one flat pool per target gave every host type exactly one name; a type
// owned by its module (theories.md §3.2) means a hand-written file and a
// generated one may key it differently, and a program that uses both must still
// pass a value from one to the other (ownedtypes-2026-09-16).
func (tg *Target) SameHostType(a, b string) bool {
	if tg == nil || a == "" || b == "" {
		return false
	}
	if a == b {
		return true
	}
	// A LANGUAGE TYPE IS NEVER A HOST TYPE BY REALIZATION (ADR 0030). `string` is
	// Σ*, stored on Go as a Go `string`; `go.bytestring` is every Go `string`, B*.
	// One spelling, one set inside another — so the identity by realization,
	// right for an opaque host type named under two keys, would let host bytes
	// pass as ours in both directions. The direction that holds is a declared
	// edge (`implements`), and the way back is a decode, not a coercion.
	// langTypes (alias.go) are the types the language defines, which a target
	// REALIZES and does not own: their realization is their representation, not
	// their identity (ADR 0003).
	if langTypes[a] || langTypes[b] {
		return false
	}
	sa, oka := tg.Types[a]
	sb, okb := tg.Types[b]
	return oka && okb && sa != "" && sa == sb && (PlantTypeByItsSpelling || !twoPackages(a, b, sa))
}

// PlantTypeByItsSpelling takes two packages' types of one spelling for one, as before (TestTwoPackagesTypesAreTwo).
var PlantTypeByItsSpelling bool

// twoPackages says a and b, both spelled so, are types of two packages of one name: `*rand.Rand` is math/rand's in math/rand and v2's in math/rand/v2, and a package gives a name to its own types alone. A module that names another
// package's, os.PathError's `*fs.PathError`, is no such package, and its set is the other's.
func twoPackages(a, b, spelled string) bool {
	pa, pb := hostPackage(a), hostPackage(b)
	if pa == pb {
		return false
	}
	q, _, ok := strings.Cut(strings.TrimLeft(spelled, "*[]"), ".")
	return ok && GoPackageName(pa) == q && GoPackageName(pb) == q
}

// allocSpellings are how a target may spell "give me n bytes", most preferred
// first. Found the way findEq finds equality — by the LAST SEGMENT of a
// declared name — so a target that already declares an allocator declares
// nothing new to get tables.
//
// This is the shape of the answer ADR 0002 gives generally: `alloc` and `build`
// are the LANGUAGE's, and where the memory comes from on this host is the
// TARGET's. Go, JavaScript and Java have allocation as syntax and their
// backends emit it directly; x86 has a call, and the target says which.
var allocSpellings = []string{"VirtualAlloc", "malloc", "HeapAlloc"}

// findAlloc returns the target's own allocator: the one it states as
// `realize alloc = …` (ADR 0088), or the one found by spelling.
func (tg *Target) findAlloc() (Prim, bool) {
	if tg.States() {
		return tg.stated("alloc")
	}
	for _, want := range allocSpellings {
		for _, p := range tg.spelled(want) {
			if len(p.Args) == 1 && p.Kind == "expr" {
				return p, true
			}
		}
	}
	return Prim{}, false
}

// reprBytes is how many bytes the declared representation for [lo,hi] occupies,
// or 0 if this target declared none that holds it.
//
// The width comes from the DECLARED range rather than from the spelling,
// because the spelling is the host's word and the width is arithmetic. A target
// that says it can hold -128..127 has said one byte, whatever it calls it.
func (tg *Target) reprBytes(lo, hi int64) int {
	for _, r := range tg.Reprs {
		if r.Lo <= lo && hi <= r.Hi {
			switch {
			case r.Lo >= -128 && r.Hi <= 255:
				return 1
			case r.Lo >= -32768 && r.Hi <= 65535:
				return 2
			case r.Lo >= -2147483648 && r.Hi <= 4294967295:
				return 4
			}
			return 8
		}
	}
	return 0
}

// ShiftNames are the host operations the target states for a quotient and a remainder by 2^k of a natural inside its
// `repr shift N by SHR, AND`: on [0, 2^N) the host's shift is the floor and its mask the remainder (ADR 0226). They were found by
// spelling, `>>`, `shr` or `sar` and `&` or `and` in whichever module came first.
func (tg *Target) ShiftNames() (shr, and string, ok bool) {
	for _, n := range tg.ShiftBy {
		if _, have := tg.Prims.Get(n); !have {
			return "", "", false
		}
	}
	return tg.ShiftBy[0], tg.ShiftBy[1], true
}

// checkExterns refuses an (import …) of several names where the printer reads one: a JavaScript or Java template names one
// module or package, and a printer that read only the first would drop the rest silently. An LLVM template's imports are
// module lines, several by design; a Go template's are packages, each imported (golang's importsOf), since Go's text names
// two packages as plainly as one. PlantGoOneImport refuses a second on Go, as before.
func (tg *Target) checkExterns() error {
	b, err := tg.ResolveBackend()
	if err != nil || b == "llvm" || b == "go" && !PlantGoOneImport {
		return nil
	}
	names := make([]string, 0, tg.Prims.Len())
	for n := range tg.Prims.All() {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if p := tg.Prims.At(n); len(p.Externs) > 0 {
			return fmt.Errorf("%s: `import` names %d things; on backend %s a template names one "+
				"package, and only an assembly template calls several externs", n, 1+len(p.Externs), b)
		}
	}
	return nil
}

// showSets renders a list of sets as J writes them, for a message.
func showSets(ts []string) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = core.ShowSet(t)
	}
	return out
}

// PlantSpellingFault finds a stating target's names by spelling too, the
// conflation ADR 0088 removed: LLVM's `shl` taken for the language's `<<`.
var PlantSpellingFault bool

// States reports a target that states its realizations of the language's names
// (ADR 0088). On it nothing is found by spelling.
func (tg *Target) States() bool { return len(tg.Realized) > 0 }

// lookup is the declaration that realizes the language's name: the one the
// target states, on a target that states them, and otherwise the one found
// by spelling (java, which predates ADR 0088).
func (tg *Target) lookup(name string, spell func() (Prim, bool)) (Prim, bool) {
	if tg.States() && !PlantSpellingFault {
		if p, ok := tg.stated(name); ok {
			return p, true
		}
		// A DERIVED OPERATION IS ITS DEFINITION where the target does not realize it: `mod` over ℤ, its domain m > 0, with no
		// host form, replaced by r + m·[r < 0] over `%` per instance (ADR 0182, ir/mod.go). A name left out of a stating
		// target was absent, and every Go program with a `mod` was refused, "mod is not bound" (realize-research).
		if name == "mod" && !PlantDerivedUnbound {
			return Prim{Name: "mod", Kind: "expr", Pure: true, Names: []string{"a", "m"}, Args: []string{"int", "int"}, Result: "int",
				Where: core.App(core.Name(">"), core.Name("m"), core.Int(0))}, true
		}
		return Prim{}, false
	}
	return spell()
}

// PlantDerivedUnbound leaves a derived operation a stating target does not realize unbound (TestGoStatesItsRealizations).
var PlantDerivedUnbound bool

// realizedNames splits a stated realization into its declarations, in order,
// and its checked form.
func (tg *Target) realizedNames(name string) ([]string, string, bool) {
	r, ok := tg.Realized[name]
	if !ok {
		return nil, "", false
	}
	names, _, checked := SplitRealized(r)
	return names, checked, true
}

// Wrapping is the host operation the target states for the residue of the language's operation name, π_W ∘ op with W its
// wrap-width (`realize `*` = … wrap js.mul_wrap`, ADR 0226), or "" where its first realization wraps at W itself, as Go's `+` does.
func (tg *Target) Wrapping(name string) string {
	_, wrap, _ := SplitRealized(tg.Realized[name])
	return wrap
}

// stated is the first declaration a target states for the language's name,
// carrying the stated checked form.
func (tg *Target) stated(name string) (Prim, bool) {
	names, checked, ok := tg.realizedNames(name)
	if !ok {
		return Prim{}, false
	}
	p, ok := tg.Prims.Get(names[0])
	if !ok {
		if !tg.IsDefinition(names[0]) {
			return Prim{}, false
		}
		// A TERM REALIZES THE NAME (ADR 0089): the operation is the language's
		// with no template of its own; the IR substitutes the term's instance
		// for it (ir/realize.go), and a printer that meets it unsubstituted
		// has no form and says so.
		p = Prim{Name: name, Kind: "expr", Pure: true}
		// ITS DOMAIN IS THE DEFINITION'S HEADER: the language operation's
		// obligations at every site, as a declaration's `where` is on a target
		// realizing it by a host operation (`/`'s divisor ≠ 0).
		if sig := tg.defSig(names[0]); sig != nil {
			p.Where = sig.Where
			for _, sp := range sig.Params {
				p.Names = append(p.Names, sp.Name)
				p.Args = append(p.Args, sp.Type)
			}
			p.Result = sig.Result
		}
	}
	p.Checked = checked
	return p, true
}

// defSig is the header of a definition the target makes, or nil.
func (tg *Target) defSig(name string) *core.Sig {
	i := strings.LastIndex(name, ".")
	if i < 0 {
		return nil
	}
	for _, f := range tg.Defs[name[:i]] {
		if f.Kind == "sig" && f.Name == name[i+1:] && f.Sig != nil {
			return f.Sig
		}
	}
	return nil
}

// DecimalAtU is the target's rendering of a value of its unsigned word, the later realization of `decimal` whose parameter's set is that word, or "".
func (tg *Target) DecimalAtU() string {
	names, _, ok := tg.realizedNames("decimal")
	if !ok || !tg.Word.Unsigned {
		return ""
	}
	for _, n := range names[1:] {
		if q, ok := tg.Prims.Get(n); ok && len(q.Args) == 1 && tg.ValueType(q.Args[0]) == core.U64Type {
			return n
		}
		if sig := tg.defSig(n); sig != nil && len(sig.Params) == 1 && tg.ValueType(sig.Params[0].Type) == core.U64Type {
			return n
		}
	}
	return ""
}

// PlantBottomFault restores the rule as it was: only `abandon` never returns.
var PlantBottomFault bool

// IsBottom reports an operation into ∅, the initial object (ADR 0090): the
// language's `abandon`, or a declaration whose result is ∅. A call of one never
// returns: its region ends there, and 0 → Y types any branch it ends.
func (tg *Target) IsBottom(name string) bool {
	if name == "abandon" {
		return true
	}
	if PlantBottomFault {
		return false
	}
	p, ok := tg.Prims.Get(name)
	return ok && p.Result == core.EmptyType
}

// IsDefinition reports a name the target defines in the language (D_T,
// target-system.md §6.2), `module.local`, rather than declares as a host's.
func (tg *Target) IsDefinition(name string) bool {
	i := strings.LastIndex(name, ".")
	if i < 0 {
		return false
	}
	for _, f := range tg.Defs[name[:i]] {
		if f.Kind == "def" && f.Name == name[i+1:] {
			return true
		}
	}
	return false
}

// RealizedNames is what the target states for the language's name op (ADR
// 0088, 0089): its realizations in order, the first everywhere and each later
// one where its domain is proven, and its checked form.
func (tg *Target) RealizedNames(op string) ([]string, string, bool) { return tg.realizedNames(op) }

// StatedOp is the language's name a declaration realizes on a target that
// states its realizations: the language's own name for itself, and for a host
// operation the name whose stated list holds it. This is how the IR reads a
// host operation as the language's operation on its domain (ADR 0089): by
// the statement, never by the host's name.
// PlantNotEqualUnstated reads no host operation as ≠ though it is stated (ADR 0224, TestAHostsNotEqualIsAFact).
var PlantNotEqualUnstated bool

func (tg *Target) StatedOp(name string) (string, bool) {
	if !tg.States() {
		return "", false
	}
	if _, ok := tg.Realized[name]; ok {
		return name, true
	}
	// the derived operation's own name, where the target leaves it to its definition (lookup)
	if name == "mod" && !PlantDerivedUnbound {
		return name, true
	}
	ops := make([]string, 0, len(tg.Realized))
	for op := range tg.Realized {
		ops = append(ops, op)
	}
	sort.Strings(ops)
	for _, op := range ops {
		if op == "!=" && PlantNotEqualUnstated {
			continue
		}
		names, _, _ := tg.realizedNames(op)
		for _, n := range names {
			if n == name && !tg.IsDefinition(n) {
				return op, true
			}
		}
	}
	return "", false
}

// checkRealized refuses a stated realization that names a declaration the
// target does not have, or a name the language does not have.
func (tg *Target) checkRealized() error {
	// `!=` is ≠ = ¬ ∘ =, the one relation derived from a language operation a host declares as its own (ADR 0224)
	known := map[string]bool{"=": true, "!=": true, "string-of": true, core.ConcatName: true, "share-table": true, "release-strings-last": true, "alone": true, "nulfree": true, "ascii": true, "utf8-valid": true, "utf8-decode": true, "utf8-encode": true, "abandon": true, "alloc": true, "release": true, "release-keys": true, "release-strings": true, "release-numeral": true, "release-text": true, "release-word": true, "release-key": true, "share": true, "map-grow": true, "maps-grow": true, "texts-grow": true, "text-move": true, "reuse": true, "discard": true, "alloc-raw": true, "reuse-raw": true, "reuse-fit": true, "reuse-fit-raw": true, "decimal": true,
		// Δ at each sort whose equality a host computes or a target defines (ADR 0186, 0226)
		"eq-bool": true, "eq-string": true, "eq-table": true, "eq-map": true,
		// the map's operations, realized as terms over the table of its cells (ADR 0120)
		"build-map": true, core.InsertName: true, "read": true, "keys": true, "map-len": true, "map": true}
	for _, op := range langOps {
		known[op.name] = true
	}
	for _, op := range wordOps {
		known[op] = true
	}
	for _, op := range bigOps {
		known[op.name] = true
	}
	for _, n := range tg.ShiftBy {
		if _, ok := tg.Prims.Get(n); !ok && tg.ShiftWidth > 0 {
			return fmt.Errorf("`repr shift %d`: the target declares no %s", tg.ShiftWidth, core.ShowName(n))
		}
	}
	ops := make([]string, 0, len(tg.Realized))
	for op := range tg.Realized {
		ops = append(ops, op)
	}
	sort.Strings(ops)
	for _, op := range ops {
		if !known[op] {
			return fmt.Errorf("`realize %s`: %s is not a name of the language a target realizes", op, op)
		}
		names, checked, _ := tg.realizedNames(op)
		if checked != "" {
			names = append(names, checked)
		}
		// THE RESIDUE'S REALIZATION IS ONE OF THE TARGET'S WIDTH (ADR 0226): a host operation whose result's set is the signed
		// window of W bits, the representatives π_W answers
		if w := tg.Wrapping(op); w != "" {
			q, ok := tg.Prims.Get(w)
			if !ok {
				return fmt.Errorf("`realize %s`: the target declares no %s", op, w)
			}
			lo, hi, ranged := core.IntRange(q.Result)
			if tg.WrapWidth < 2 || tg.WrapWidth > 63 || !ranged || lo != -1<<(tg.WrapWidth-1) || hi != 1<<(tg.WrapWidth-1)-1 {
				return fmt.Errorf("`realize %s … wrap %s`: the residue at this target's %d bits is in -2^%d..2^%d-1, and %s declares its result %s",
					op, core.ShowName(w), tg.WrapWidth, tg.WrapWidth-1, tg.WrapWidth-1, core.ShowName(w), core.ShowSet(q.Result))
			}
		}
		for i, n := range names {
			if _, ok := tg.Prims.Get(n); ok {
				continue
			}
			// A TERM MAY BE THE FIRST REALIZATION OR THE CHECKED ONE (ADR 0089);
			// a later one is a host operation, chosen where its domain is proven.
			if tg.IsDefinition(n) && (i == 0 || n == checked) {
				continue
			}
			// AND RENDERING, ℤ's AT EVERY SORT (ADR 0095), is a term at each word: the later one is the unsigned word's (ADR 0234)
			if op == "decimal" && n == tg.DecimalAtU() {
				continue
			}
			return fmt.Errorf("`realize %s`: the target declares no %s", op, n)
		}
	}
	return nil
}

// CArg is one C argument of a call written as a term over its parameters
// (ADR 0094's in): CParam, parameter I by its C type; CElem, the address of
// element J of the byte table I, &I[J]; CNull, the null pointer; CRef, the
// address of a fresh copy of struct I's encoding, &x (ADR 0130); CLen, the
// length of byte table I as a C integer of J bits (ADR 0132).
type CArg struct {
	Kind    CArgKind
	I, J, K int
	Signed  bool // CLen, CDiff: the C integer is signed, its top 2^(w−1) − 1
	// Val is a CConst's value. Set is the C function's own parameter set at
	// this position, from its erased declaration (ADR 0141): a CConst's C
	// type, and for a CParam whose own C type is a pointer where the
	// prototype takes an integer, the integer carrying it (P5).
	Val int64
	Set string
	Str string // a CStr's text
}

// CArgKind is a C argument term's form.
type CArgKind int

const (
	CParam CArgKind = iota // a parameter, by its C type
	CElem                  // elem(b, lo), &b[lo]
	CNull                  // null, C's NULL
	CMore                  // the prototype's `...`: what stands before it is the prototype's, and what follows is the call's own
	CRef                   // &x, x a struct: &x of a fresh copy of its encoding
	CLen                   // len(s), s a byte table: its length as the C integer of J bits, Signed its type's sign
	CDiff                  // hi − lo, a segment's length, I hi, J lo, as the C integer of K bits, Signed as CLen's
	CConst                 // a constant, Val, of the prototype's type at its position, Set (ADR 0141)
	CStr                   // a C string constant, Str, where the prototype has a C string (ADR 0201)
	CSize                  // size(r), r a struct the call takes by its address: its layout's size, a constant (ADR 0200)
	CCtx                   // ctx(f), the address of callback parameter I's environment (ADR 0143)
)

// PlantCArgDropped accepts a C call whose argument terms leave a parameter
// out: TestACCallsArgumentsAreTermsOverItsParameters must catch it.
var PlantCArgDropped bool

// PlantNoArgumentsIsAll passes every parameter where a call is written with none, `call CoUninitialize()` of a token (TestATokenIsNoArgument).
var PlantNoArgumentsIsAll bool

// PlantUnpromotedTaken takes an argument after `...` of a type C never passes there (TestACFunctionOfAnyNumberOfArguments).
var PlantUnpromotedTaken bool

// promoted asks of what follows a prototype's `...` that it is of a type C passes there. The prototype says none of it, so C promotes a float to a double and what is narrower than an int to an int (C17 6.5.2.2 §6), and the function
// called reads it so.
func (tg *Target) promoted(q Prim, args []CArg) error {
	at := slices.IndexFunc(args, func(c CArg) bool { return c.Kind == CMore })
	if at < 0 || PlantUnpromotedTaken {
		return nil
	}
	for _, c := range args[at+1:] {
		if c.Kind != CParam {
			continue
		}
		ty := q.Args[c.I]
		if ll, _, _, _ := tg.CType(ty); ll == "float" || ll == "i8" || ll == "i16" {
			return fmt.Errorf("its parameter %s is %s, after the prototype's `...`, where C passes %s: declare it as one", core.ShowName(nameAt(q.Names, c.I)), core.ShowSet(ty), map[bool]string{true: "a double", false: "an int"}[ll == "float"])
		}
		if containsInt(q.InStructs, c.I) {
			return fmt.Errorf("its parameter %s is a struct given by its value after the prototype's `...`, which is not built: give its address, `&%s`", core.ShowName(nameAt(q.Names, c.I)), core.ShowName(nameAt(q.Names, c.I)))
		}
	}
	return nil
}

// resolveCArgs is q's written C arguments, each name a parameter's index, and
// every parameter used exactly once among them.
func (tg *Target) resolveCArgs(q Prim) ([]CArg, error) {
	index := map[string]int{}
	for i, n := range q.Names {
		if n != "" {
			index[n] = i
		}
	}
	used := make([]int, len(q.Args))
	at := func(t *core.Term) (int, error) {
		if t.Kind != core.KName {
			return 0, fmt.Errorf("a C argument %s is no parameter", t)
		}
		i, ok := index[t.Name]
		if !ok {
			return 0, fmt.Errorf("a C argument names %s, which is no parameter", core.ShowName(t.Name))
		}
		used[i]++
		return i, nil
	}
	var out []CArg
	if !PlantNoArgumentsIsAll {
		out = []CArg{} // `call F()` gives C nothing, and is no call with nothing written
	}
	if q.StructRet {
		used[len(q.Args)-1]++ // answered, and no argument C is written
	}
	lens := make([]int, len(q.Args))
	for _, t := range q.cargs {
		switch {
		case t.Kind == core.KInt:
			out = append(out, CArg{Kind: CConst, Val: t.Int})
		case t.Kind == core.KStr:
			if strings.ContainsRune(t.Str, 0) {
				return nil, fmt.Errorf("a C string constant ends at its first NUL, and %q holds one", t.Str)
			}
			out = append(out, CArg{Kind: CStr, Str: t.Str})
		case t.Kind == core.KName && t.Name == "null":
			out = append(out, CArg{Kind: CNull})
		case t.Kind == core.KName && t.Name == "...":
			switch {
			case slices.ContainsFunc(out, func(c CArg) bool { return c.Kind == CMore }):
				return nil, fmt.Errorf("a C prototype says `...` once")
			case len(out) == 0:
				return nil, fmt.Errorf("C's `...` stands after an argument of the prototype's own")
			case q.CConv == "stdcall":
				return nil, fmt.Errorf("a function of any number of arguments is not stdcall: its caller, who alone knows how many there are, takes them off the stack")
			}
			out = append(out, CArg{Kind: CMore})
		case t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "amp":
			// &x: a struct parameter's const T*, the address of a fresh copy
			// (ADR 0130), or a cell's address, an out-result's or an _Inout_'s
			// (ADR 0131), decided by x's set.
			i, err := at(t.Kids[1])
			if err != nil {
				return nil, err
			}
			switch {
			case containsInt(q.InStructs, i):
				out = append(out, CArg{Kind: CRef, I: i})
			case core.IsCell(q.Args[i]):
				out = append(out, CArg{Kind: CParam, I: i})
			default:
				return nil, fmt.Errorf("&%s is a struct's const T* or a cell's address, and %s's set %s is neither: a scalar the host writes is a result or a cell", core.ShowName(t.Kids[1].Name), core.ShowName(t.Kids[1].Name), core.ShowSet(q.Args[i]))
			}
		case t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "size":
			// size(r): a struct's size, which goes with no argument (ADR 0200)
			i, ok := index[t.Kids[1].Name]
			if !ok {
				return nil, fmt.Errorf("size(%s) names no parameter and no result", core.ShowName(t.Kids[1].Name))
			}
			out = append(out, CArg{Kind: CSize, I: i})
		case t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "ctx":
			// ctx(f): the context word C passes back to the callback f, the
			// address of f's environment (ADR 0143); f itself is passed too
			if t.Kids[1].Kind != core.KName {
				return nil, fmt.Errorf("ctx(f) takes a callback parameter, got %s", t.Kids[1])
			}
			i, ok := index[t.Kids[1].Name]
			if !ok || !strings.HasPrefix(q.Args[i], CallbackPrefix) {
				return nil, fmt.Errorf("ctx(%s) names no callback parameter", core.ShowName(t.Kids[1].Name))
			}
			out = append(out, CArg{Kind: CCtx, I: i})
		case t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "len":
			// len(s): a byte table's length, the second projection of the
			// (address, length) a C function takes for a region (ADR 0132),
			// as the C integer its `where` bounds it in.
			if t.Kids[1].Kind != core.KName {
				return nil, fmt.Errorf("len(s) takes a parameter, got %s", t.Kids[1])
			}
			i, ok := index[t.Kids[1].Name]
			if !ok {
				return nil, fmt.Errorf("len(%s) names no parameter", core.ShowName(t.Kids[1].Name))
			}
			lens[i]++
			w, signed := lenWidth(q, t.Kids[1].Name)
			if w == 0 {
				return nil, fmt.Errorf("len(%s) is a C integer, and the `where` must state its type's top: len(%s) <= 2^32-1 for a DWORD", core.ShowName(t.Kids[1].Name), core.ShowName(t.Kids[1].Name))
			}
			out = append(out, CArg{Kind: CLen, I: i, J: w, Signed: signed})
		case t.Kind == core.KApp && len(t.Kids) == 3 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "elem":
			b, err := at(t.Kids[1])
			if err != nil {
				return nil, err
			}
			lo, err := at(t.Kids[2])
			if err != nil {
				return nil, err
			}
			out = append(out, CArg{Kind: CElem, I: b, J: lo})
		default:
			i, err := at(t)
			if err != nil {
				return nil, err
			}
			out = append(out, CArg{Kind: CParam, I: i})
		}
	}
	if err := tg.promoted(q, out); err != nil {
		return nil, err
	}
	ghost := ghosts(q, tg.Spec)
	for i, u := range used {
		if lens[i] > 1 {
			return nil, fmt.Errorf("its parameter %s's length appears %d times among the C arguments; a table's (address, length) is taken apart once (ADR 0132)", core.ShowName(nameAt(q.Names, i)), lens[i])
		}
		if lens[i] == 1 && u != 1 {
			return nil, fmt.Errorf("len(%s) is among the C arguments and %s's address is not: a table's length goes with its address (ADR 0132)", core.ShowName(nameAt(q.Names, i)), core.ShowName(nameAt(q.Names, i)))
		}
		if u != 1 && !(u == 0 && (PlantCArgDropped || ghost[i] || q.Takes[i] || q.heldToken(i))) {
			return nil, fmt.Errorf("its parameter %s appears %d times among the C arguments; each is used exactly once, so the call is a function of all of them and of nothing else", core.ShowName(nameAt(q.Names, i)), u)
		}
	}
	return out, nil
}

// restrictTo is a claim over s restricted to [lo, lo + n): each (len s) is n
// each read (s e) is (s (+ lo e)), and its elements are the segment's, elems(s[lo:lo + n]). PlantSegmentReadsUnshifted leaves the
// reads, as first built: GetWindowTextA's NUL into b[8:40] is then claimed at
// b[r], and a false `assert` is proven (TestATablesPropertyIsDecided).
func restrictTo(t *core.Term, s, lo string, n *core.Term) *core.Term {
	t = replaceLen(t, s, n)
	if PlantSegmentReadsUnshifted {
		return t
	}
	return shiftReads(segmentElems(t, s, core.App(core.Name(core.SegmentName), core.Name(s), core.Name(lo), core.App(core.Name("+"), core.Name(lo), n))), s, lo)
}

// PlantSegmentElemsWhole says of what sorts b[0:n] that it keeps b's elements (TestASortedTableHoldsWhatItWasGiven).
var PlantSegmentElemsWhole bool

// segmentElems is t with each elems(s) that of seg: what sorts b[0:n] keeps b[0:n]'s elements, and not some of b's (TestASortedTableHoldsWhatItWasGiven).
func segmentElems(t *core.Term, s string, seg *core.Term) *core.Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	out := *t
	out.Kids = make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = segmentElems(k, s, seg)
	}
	if !PlantSegmentElemsWhole && t.Kind == core.KApp && len(t.Kids) >= 2 && t.Kids[0].Kind == core.KName && (t.Kids[0].Name == "elems" || t.Kids[0].Name == core.ElemsName) && t.Kids[1].Kind == core.KName && t.Kids[1].Name == s {
		out.Kids[1] = seg
	}
	return &out
}

// PlantSegmentReadsUnshifted: see restrictTo.
var PlantSegmentReadsUnshifted bool

func shiftReads(t *core.Term, s, lo string) *core.Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	out := *t
	out.Kids = make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = shiftReads(k, s, lo)
	}
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == s {
		out.Kids[1] = core.App(core.Name("+"), core.Name(lo), out.Kids[1])
	}
	return &out
}

// replaceLen is t with each (len s) replaced by by.
func replaceLen(t *core.Term, s string, by *core.Term) *core.Term {
	if t == nil {
		return nil
	}
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "len" &&
		t.Kids[1].Kind == core.KName && t.Kids[1].Name == s {
		return by
	}
	if len(t.Kids) == 0 {
		return t
	}
	out := *t
	out.Kids = make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = replaceLen(k, s, by)
	}
	return &out
}

// PlantNoSegmentVariant derives no segment variant: a segment at a C call is
// then formed as a table and copied, as before ADR 0132 (TestASegmentIsACArgument).
var PlantNoSegmentVariant bool

// lenWidth is the bits of the C integer len(s) is passed as, and whether that
// type is signed (TextOutA's int, WriteFile's DWORD): the `where`'s
// conjunct len(s) <= 2^w - 1, w ∈ {8, 16, 32, 64}, a C unsigned integer's top
// (ADR 0126: a C integer's set is its type's whole value set). 0 when none.
func lenWidth(q Prim, name string) (int, bool) {
	var walk func(w *core.Term) (int, bool)
	walk = func(w *core.Term) (int, bool) {
		if w == nil || w.Kind != core.KApp || len(w.Kids) == 0 || w.Kids[0].Kind != core.KName {
			return 0, false
		}
		k := w.Kids
		switch {
		case k[0].Name == "<=" && len(k) == 3 && k[1].Kind == core.KApp && len(k[1].Kids) == 2 &&
			k[1].Kids[0].Kind == core.KName && k[1].Kids[0].Name == "len" &&
			k[1].Kids[1].Kind == core.KName && k[1].Kids[1].Name == name:
			if v, ok := core.EvalEndpoint(k[2]); ok {
				// an unsigned type's top 2^w − 1, or a signed one's 2^(w−1) − 1
				for _, b := range []int{8, 16, 32, 64} {
					top := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(b)), big.NewInt(1))
					stop := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(b-1)), big.NewInt(1))
					if v.Cmp(top) == 0 || v.Cmp(stop) == 0 {
						return b, v.Cmp(stop) == 0
					}
				}
			}
		case k[0].Name == "and" || k[0].Name == "if":
			for _, x := range k[1:] {
				if b, s := walk(x); b != 0 {
					return b, s
				}
			}
		}
		return 0, false
	}
	return walk(q.Where)
}

// PlantElemUnbounded accepts elem(b, lo) under a `where` that does not bound
// lo by len(b): TestACCallsArgumentsAreTermsOverItsParameters must catch it.
var PlantElemUnbounded bool

// boundsElem reports a conjunct of q's `where` stating lo ≤ len(b): lo <=
// len(b), or lo + m <= len(b) (either order) for a parameter m whose set is a
// natural's, so that lo ≤ lo + m.
func boundsElem(q Prim, b, lo int) bool {
	isName := func(t *core.Term, i int) bool {
		return t != nil && t.Kind == core.KName && i < len(q.Names) && t.Name == q.Names[i]
	}
	natural := func(t *core.Term) bool {
		if t == nil || t.Kind != core.KName {
			return false
		}
		for i, n := range q.Names {
			if n == t.Name {
				l, _, ok := core.IntRange(q.Args[i])
				return ok && l >= 0
			}
		}
		return false
	}
	var walk func(w *core.Term) bool
	walk = func(w *core.Term) bool {
		if w == nil || w.Kind != core.KApp || len(w.Kids) == 0 || w.Kids[0].Kind != core.KName {
			return false
		}
		k := w.Kids
		switch {
		case k[0].Name == "and":
			for _, x := range k[1:] {
				if walk(x) {
					return true
				}
			}
		case k[0].Name == "if" && len(k) == 4 && k[3].Kind == core.KBool && !k[3].IsTrue():
			return walk(k[1]) || walk(k[2])
		case k[0].Name == "<=" && len(k) == 3:
			r := k[2]
			if r.Kind != core.KApp || len(r.Kids) != 2 || r.Kids[0].Kind != core.KName || r.Kids[0].Name != "len" || !isName(r.Kids[1], b) {
				return false
			}
			l := k[1]
			if isName(l, lo) {
				return true
			}
			if l.Kind == core.KApp && len(l.Kids) == 3 && l.Kids[0].Kind == core.KName && l.Kids[0].Name == "+" {
				return isName(l.Kids[1], lo) && natural(l.Kids[2]) || isName(l.Kids[2], lo) && natural(l.Kids[1])
			}
		}
		return false
	}
	return walk(q.Where)
}

// PlantProvidesOwnNameOnly reads a library's `provides` for the target's own
// name alone, as before ADR 0122: a member gluing win32 then finds no `os` or
// `io` of the base's, and TestAGluedBasesProvidesServeItsMembers must see it.
var PlantProvidesOwnNameOnly bool

// PlantNaturalsCType restores 0..2^63-1 as a C type, ADR 0094's reading of a
// 64-bit unsigned argument before ADR 0126: TestACFunctionIsItsPrototype must
// see a result so declared load.
var PlantNaturalsCType bool

// u64Max is 2⁶⁴ − 1, the top of a 64-bit unsigned C type's set.
var u64Max = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))

func containsInt(xs []int, x int) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// memberOfFamily types a declaration that is one member of a family a C
// function indexes by a constant (ADR 0084's P5, ADR 0141): SendMessageA's
// message, each member `call SendMessageA(w, 1076, 0, &cr)`. Its C arguments
// are typed by the function's erased declaration, the one whose host clause
// calls the same symbol with its parameters in order: a constant by the
// prototype's parameter at its position, within that set; and a pointer where
// the prototype takes an integer, as SendMessageA's LPARAM, by that integer,
// the integer carrying it. So every member prints the one prototype the
// erased declaration does, and they agree as one `declare`. A declaration with
// no constant among its arguments is no member and is left as it is.
func (tg *Target) memberOfFamily(n string, q Prim, args []CArg) error {
	member := false
	for _, c := range args {
		if c.Kind == CConst || c.Kind == CStr {
			member = true
		}
	}
	if !member {
		return nil
	}
	if q.CAt != nil {
		return fmt.Errorf("%s: a constant among the arguments is typed by the declaration of the function it is given to, and a call through an address has no other declaration: make it a parameter, given by a definition", core.ShowName(n))
	}
	var base *Prim
	names := make([]string, 0)
	for m, b := range tg.Prims.All() {
		if b.CSym == q.CSym && strings.EqualFold(b.Lib, q.Lib) && !b.cargsWritten && !strings.HasSuffix(m, "#seg") {
			names = append(names, m)
		}
	}
	sort.Strings(names)
	if len(names) > 0 {
		b := tg.Prims.At(names[0])
		base = &b
	}
	if base == nil || PlantFamilyUntyped {
		return fmt.Errorf("%s: a constant among %s's arguments makes it a member of %s's family (ADR 0141), "+
			"typed by %s's own declaration, its parameters in order, and none is in scope", core.ShowName(n), q.CSym, q.CSym, q.CSym)
	}
	if len(args) != len(base.Args) {
		return fmt.Errorf("%s passes %d C arguments, and %s's declaration takes %d", core.ShowName(n), len(args), q.CSym, len(base.Args))
	}
	for i := range args {
		set := base.Args[i]
		bll, _, _, ok := tg.CType(set)
		if !ok {
			return fmt.Errorf("%s: %s's parameter %d, %s, is no C type", core.ShowName(n), q.CSym, i+1, core.ShowSet(set))
		}
		switch args[i].Kind {
		case CConst:
			lo, hi, isRange := core.IntRangeBig(set)
			v := big.NewInt(args[i].Val)
			if !isRange || v.Cmp(lo) < 0 || v.Cmp(hi) > 0 {
				return fmt.Errorf("%s: the constant %d at argument %d is not in %s's parameter set %s", core.ShowName(n), args[i].Val, i+1, q.CSym, core.ShowSet(set))
			}
			args[i].Set = set
		case CStr:
			if set != "string" {
				return fmt.Errorf("%s: the string %q at argument %d is where %s has %s", core.ShowName(n), args[i].Str, i+1, q.CSym, core.ShowSet(set))
			}
		case CParam, CRef:
			hll, _, _, ok := tg.CType(q.Args[args[i].I])
			if args[i].Kind == CRef || ok && hll == "ptr" {
				hll, ok = "ptr", true
			}
			if ok && hll == "ptr" && strings.HasPrefix(bll, "i") {
				// the integer carrying a pointer (P5): LPARAM holds &cr, or a
				// C string's bytes
				args[i].Set = set
			}
			if ok && bll == "ptr" && strings.HasPrefix(hll, "i") && !PlantAddressUncarried {
				// and the pointer an integer carries, a message's lParam (ADR 0200): an address, whatever the declaration asked holds there. It is the first by name of
				// those in scope, so its set was another in a part of the target than in the whole (nextrepairs-2026-12-26)
				args[i].Set = "ptr"
			}
		}
	}
	return nil
}

// PlantAddressUncarried passes the integer itself where the prototype takes a pointer (TestAWindowProcedureReadsWhatItIsLent).
var PlantAddressUncarried bool

// PlantFamilyUntyped refuses every member of a family, as if its C function's
// declaration were missing (TestAFamilyIsOneDeclarationPerMember).
var PlantFamilyUntyped bool

// HandleKind reports a host type that is a C pointer type, `HWND__*` or
// HANDLE's `void*` (ADR 0146): its values are names the host gives, and their
// one operation is equality within the kind.
func (tg *Target) HandleKind(ty string) bool { return tg.KindRep(ty) != "" }

// KindRep is what holds a kind's values at C and in a register alike: a pointer, or the number of C's that names the thing, a texture's `i32` (ADR 0305 item 4); "" for a set that is no kind.
func (tg *Target) KindRep(ty string) string {
	h, ok := tg.Types[ty]
	switch h = strings.TrimSpace(h); {
	case !ok || ty == "int" || ty == core.U64Type:
	case strings.HasSuffix(h, "*"):
		return "ptr"
	case (h == "i8" || h == "i16" || h == "i32" || h == "i64") && !PlantNumberNoKind:
		return h
	}
	return ""
}

// PlantNumberNoKind takes a kind that a number of C's names for no kind (TestANumberNamesAThing).
var PlantNumberNoKind bool

// PlantMadeSetNoHosts reads a set a constructor makes as no host set (TestAModulesOwnConstructorIsBare).
var PlantMadeSetNoHosts bool

// HostDiagonal is Δ at a host's set of its own (ADR 0186), where the target states it: `eq_S` in S's module, two arguments,
// as a language sort's is `eq_KEY`. A host set is opaque, so the language knows its diagonal only as the target states it: Go's
// string is its bytes, injective, and its `==` is `bytestring`'s diagonal, stated so (builtin.oro's `eq_bytestring`); a
// pointer's `==` is its identity, not its value's equality (two `*big.Int` of one integer are unequal), so a set stating none has
// no `==` (ir/lower.go's diagonals refuses it). host is false for a type that is no host set of the target's, a host's name of a
// language sort, or a handle kind, whose equality within its kind is ADR 0146's (HandleEq).
func (tg *Target) HostDiagonal(ty string) (name string, stated, host bool) {
	// A SET A HOST'S CONSTRUCTOR MAKES, `unique.Handle(go.bytestring)`, is one, and states none: it was no name of the target's, so its `==` stayed the integers' and the verifier refused it in its own words (formername-2026-12-23).
	if head, _, applied := core.Applied(ty); applied && !PlantMadeSetNoHosts {
		if _, ok := tg.Formers[head]; ok {
			return "", false, true
		}
	}
	if _, ok := tg.Types[ty]; !ok || tg.HandleKind(ty) || ty == core.BigType {
		return "", false, false
	}
	switch tg.ValueType(ty) {
	case "int", "bool", "f64", "ptr":
		return "", false, false
	}
	if _, under := tg.Underlying[ty]; under {
		return "", false, false
	}
	i := strings.LastIndex(ty, ".")
	if i < 0 {
		return "", false, true
	}
	name = ty[:i] + ".eq-" + strings.ReplaceAll(ty[i+1:], "_", "-")
	if p, ok := tg.Prims.Get(name); ok && len(p.Args) == 2 {
		return name, true, true
	}
	return "", false, true
}

// DiagonalOver is Δ of two values of A and of B (ADR 0283): where both lie in a set T whose diagonal the target states, x == y is Δ_T, since A ⊆ T and B ⊆ T are inclusions, the
// value itself, and Δ_T ∩ (A × B) is the pairs of one value. So a String and a host's text are compared as the host's text, and a set below one that states its diagonal
// states none. Two sets neither of which is within the other, and neither the language's String, have no value in common the target knows of: two enumerations are no pair to compare.
// "" where there is no such T, or neither is a host's set.
func (tg *Target) DiagonalOver(a, b string) string {
	_, _, ha := tg.HostDiagonal(a)
	_, _, hb := tg.HostDiagonal(b)
	within := func(x, y string) bool { return x == y || tg.Subsumes(x, y) }
	if a == "" || b == "" || !ha && !hb || !(within(a, b) || within(b, a) || a == "string" || b == "string") && !PlantAnyTwoCompared {
		return ""
	}
	above := []string{a, b}
	for _, x := range []string{a, b} {
		up := append([]string(nil), tg.Implements[x]...)
		sort.Strings(up)
		above = append(above, up...)
	}
	for _, t := range above {
		if name, stated, _ := tg.HostDiagonal(t); stated && within(a, t) && within(b, t) {
			return name
		}
	}
	if within(a, "string") && within(b, "string") { // two of the host's sets of Strings, a page's named states: the language's own
		if name, defined := tg.Diagonal("string"); !defined {
			return name
		}
	}
	return ""
}

// PlantAnyTwoCompared compares any two of the host's sets below one that states its diagonal (TestATextOfOursAndTheHostsAreCompared).
var PlantAnyTwoCompared bool

// HandleEq is the name of a handle kind's equality, the host operation `==`
// between two of its handles is (ADR 0146 item 2).
func HandleEq(ty string) string { return "#eq:" + strings.ReplaceAll(ty, ".", ":") }

// PlantKindNoOption gives a handle kind no Option but where a struct has one (TestAWindowsClassIsAKind).
var PlantKindNoOption bool

// handleEqualities declares each handle kind's equality, h == g at the kind,
// by the LLVM layer's own integer comparison's template, `icmp eq`, whose
// operand type is the pointer's: Tier 2, a host operation and no portability
// claim. The language's `=` stays ℤ's; the lowering calls this one where both
// operands are of one kind.
func (tg *Target) handleEqualities() {
	eq, ok := tg.Prims.Get("llvm.eq")
	if !ok {
		return
	}
	for ty := range tg.Types {
		if !tg.HandleKind(ty) {
			continue
		}
		// AND AN OPTION OF ITS KIND (ADR 0146, 0164), NULL its none: a kind no struct
		// declares an Option of is one a program's own state may hold (ADR 0201)
		if !PlantKindNoOption && tg.KindRep(ty) == "ptr" { // 0 may be a number's own
			tg.optionLeafPrims([]string{"option(" + ty + ")"})
		}
		n := HandleEq(ty)
		tg.SetPrim(n, Prim{Name: n, Args: []string{ty, ty}, Names: []string{"a", "b"}, Result: "bool", Kind: "expr", Form: eq.Form, Pure: true})
		tg.Names = append(tg.Names, n)
	}
	sort.Strings(tg.Names)
}

// EQUALITY IS THE DIAGONAL (ADR 0186): Δ_S at every first-order sort, by the
// sort's construction. A product's is its components' (core/reduce.go's
// productDiagonal), ℤ's the primitive; the rest are realized here.
//
// DiagonalKey names the sort of a value of type ty in its equality's
// spelling, eq_KEY: "bool", "string", a table's "table" (integer elements),
// "bools", "strings", a map's "map" (integer values), "map_bools",
// "map_strings", and "smap", "smap_bools", "smap_strings" where the key is a string
// (ADR 0189 item 7); "" for any other type.
func DiagonalKey(ty string) string {
	if strings.HasPrefix(ty, "buffer ") {
		ty = "array " + ty[len("buffer "):]
	}
	scalar := func(t string) string {
		switch {
		case t == "bool":
			return "bool"
		case t == "string":
			return "string"
		case t == "int" || t == "u64":
			return "int"
		}
		if _, _, ok := core.IntRangeBig(t); ok {
			return "int"
		}
		return ""
	}
	if k := scalar(ty); k == "bool" || k == "string" {
		return k
	}
	if e := core.ArrayElem(ty); e != "" {
		switch scalar(e) {
		case "int":
			return "table"
		case "":
			// ℤ's: one diagonal, whichever rung its elements are held in (ir.exactDiagonals)
			if (e == core.BigType || core.UnboundedRange(e)) && !PlantDiagonalOfWordsOnly {
				return "table"
			}
		case "bool", "string":
			return scalar(e) + "s"
		}
		return ""
	}
	if k, v, ok := core.MapTypes(ty); ok && (scalar(k) == "int" || scalar(k) == "string") {
		m := "map"
		if scalar(k) == "string" {
			m = "smap"
		}
		switch scalar(v) {
		case "int":
			return m
		case "bool", "string":
			return m + "_" + scalar(v) + "s"
		}
	}
	return ""
}

// PlantDiagonalSpelled finds a stating target's equality at a sort by its name, as before (TestAStatingTargetsFormsAreStated).
var PlantDiagonalSpelled bool

// Diagonal is Δ's realization at the sort key on this target. WHERE THE HOST'S
// EQUALITY COMPUTES IT: a representation d injective on the sort makes the
// carrier's equality the sort's, d(x) = d(y) ⇔ x = y, so the host's own is
// stated, `realize eq_KEY`, or the generic eq_table and eq_map (Go's
// slices.Equal and maps.Equal, the JVM's Arrays.equals and Map.equals). WHERE
// IT DOES NOT, the derived term: the target's definition eq_KEY (the LLVM
// layer's string, its UTF-8 table's equality), else the language's, lib/eq's
// of_KEY, a term over the sort's own operations. def says which.
func (tg *Target) Diagonal(key string) (name string, def bool) {
	// J's `eq_table` is the core's `eq-table` (σ_J)
	spelt := "eq-" + strings.ReplaceAll(key, "_", "-")
	try := []string{spelt}
	switch key {
	case "bools", "strings":
		try = append(try, "eq-table")
	case "map_bools", "map_strings", "smap", "smap_bools", "smap_strings":
		try = append(try, "eq-map")
	}
	// A TARGET THAT STATES ITS REALIZATIONS states each sort's (ADR 0226), `realize eq_table = go.eq_table`, a host operation or a
	// definition of its own; a sort it states none of is the language's term
	if tg.States() && !PlantDiagonalSpelled {
		for _, n := range try {
			names, _, ok := tg.RealizedNames(n)
			if ok && tg.IsDefinition(names[0]) {
				return names[0], true
			}
			if ok && (!PlantDiagonalDerivedEverywhere || key == "bool" || key == "string") {
				return names[0], false
			}
		}
		return "eq.of-" + strings.ReplaceAll(key, "_", "-"), true
	}
	for _, n := range try {
		for _, p := range tg.spelled(n) {
			if len(p.Args) == 2 && p.Kind == "expr" && p.Form != "" && (!PlantDiagonalDerivedEverywhere || key == "bool" || key == "string") {
				return p.Name, false
			}
		}
	}
	var mods []string
	for m := range tg.Defs {
		mods = append(mods, m)
	}
	sort.Strings(mods)
	for _, m := range mods {
		if tg.IsDefinition(m + "." + spelt) {
			return m + "." + spelt, true
		}
	}
	return "eq.of-" + strings.ReplaceAll(key, "_", "-"), true
}

// PlantDiagonalOfWordsOnly knows no diagonal at a table of ℤ, as before: `==` at two parameters in
// `Array(Int)` is refused by the IR's verifier (TestTheDiagonalOfAnExportsTableOfZ).
var PlantDiagonalOfWordsOnly bool

// PlantDiagonalDerivedEverywhere ignores the hosts' equalities of tables and
// maps, each realized by the language's term: still correct, so the selection
// is a measurement's (TestEqualityIsTheDiagonal). A string's stays the host's:
// the language has no term for Σ*'s, which no portable operation indexes.
var PlantDiagonalDerivedEverywhere bool

// PlantAliasNoValue leaves a target's set of another name nothing in a term (TestASetsNameIsAValueToo).
var PlantAliasNoValue bool

// EnvResolved is a resolved program viewed through the target: which names are its own (spec/eval.md).
func (tg *Target) EnvResolved(r *core.Resolved) (*core.Env, error) {
	p := r.Program
	for n, sig := range p.Sigs {
		p.Sigs[n] = hullSig(tg, sig)
	}
	e := &core.Env{Defs: p.Defs, Prim: map[string]bool{}, Pure: map[string]bool{}, Rec: map[string]bool{}, Word: tg.Word, Logic: p.Logic}
	e.SetUnresolved(p.Unresolved)
	e.Misplaced = tg.Misplaced
	e.Sets, e.Static = map[string]bool{}, map[string]int{}
	for n := range tg.Types {
		e.Sets[n] = true
	}
	for n := range tg.Aliases { // a target's own `set SIZE_T = ULONG_PTR`, a static value as its host's types are
		if !PlantAliasNoValue {
			e.Sets[n] = true
		}
	}
	e.Formers = map[string]bool{}
	for n := range tg.Formers {
		e.Formers[n] = true
	}
	for _, n := range tg.Names {
		e.Prim[n], e.Pure[n] = true, tg.Prims.At(n).Pure
		if k := len(tg.Prims.At(n).Static); k > 0 {
			e.Static[n] = k
		}
	}
	for _, n := range []string{"inf", "sup", "..", "set", core.RoundName, core.QuoName, core.AnyName, core.IgnoreName,
		core.CellName, core.PlaceName, core.MapPlaceName, core.BorrowName, core.SegmentName, core.OutName, core.SpreadName,
		core.RequireName, core.RequireWhereName, core.ClaimName, core.SortClaimName, core.TypingName, "#false"} {
		e.Prim[n], e.Pure[n] = true, true
	}
	e.InStructs = tg.inStructs
	if len(tg.Objects) > 0 {
		called, err := p.Makers(func(set string) bool { return tg.Objects[set] != nil })
		if err != nil {
			return nil, err
		}
		for i := range tg.Objects {
			e.Prim[core.ObjectPrefix+i] = true
		}
		for n := range called {
			e.Prim[n] = true // a function of the program, which no definition unfolds
		}
	}
	if err := e.LogicsOwn(p, TypeNames); err != nil {
		return nil, err
	}
	e.MarkRecursive()
	return e, e.CheckDefs()
}

// inStructs is what declaration n has of `_In_` struct parameters (llvm.md §6b): each argument, a record, is written into a fresh reference at the call, and nothing is read back. Asked of the one declaration called: an environment held every
// declaration's, and making it walked windows' ten thousand at each theory staged, a quarter of a small program's compile (checkmemory-2026-12-25).
func (tg *Target) inStructs(n string) (out []core.InStruct) {
	p := tg.Prims.At(n)
	for _, i := range p.InStructs {
		if k, rec, ok := tg.CStruct(core.CellElem(p.Args[i])); ok {
			in := core.InStruct{Index: i, CType: k, LeafTypes: core.RecordLeafTypes(rec), Rec: rec}
			if lay, err := tg.Layout(k); err == nil {
				for j, lf := range lay.Leaves {
					if lf.Inline > 0 {
						if in.Fixed == nil {
							in.Fixed = map[int]int64{}
						}
						in.Fixed[j] = lf.Inline
					}
				}
			}
			out = append(out, in)
		}
	}
	return out
}

// loadTarget reads a target from a FILE or a DIRECTORY (LoadTarget, memoized).
//
// A directory holds one `(target NAME …)` form per file, merged — which is what
// lets a target's surface be organised the way the host organises itself, one
// file per package, instead of one file that grows without bound. build.md §4
// and modules.md both recorded "a target is still one file rather than a
// directory" as not-yet-built; this is it.
//
// Merging is a union with no precedence: two files declaring the same primitive
// is an error, because silently taking one would make a target's meaning depend
// on filename order.
func loadTarget(path string) (*Target, error) {
	im := core.NewImports() // one load (core.Imports)
	tg, err := loadFragment(im, path)
	if err != nil {
		return nil, err
	}
	if err := tg.glueIn(im, []string{filepath.Dir(strings.TrimSuffix(path, string(filepath.Separator)))}, path,
		map[string]bool{filepath.Base(strings.TrimSuffix(path, ".oro")): true}); err != nil {
		return nil, err
	}
	tg.LibDirs = siblingLib(path)
	tg.ownLibs(nil)
	if err := tg.finish(func(err error) error { return fmt.Errorf("%s: %w", path, err) }); err != nil {
		return nil, err
	}
	tg.sealLoad()
	if err := tg.declaredSets(); err != nil {
		return nil, err
	}
	return tg, nil
}

// languageFormer says a former's name is the language's own, which a target realizes once at its root.
func languageFormer(w string) bool { return w == "array" || w == "map" || w == "cell" }

// PlantModuleFormerRefused refuses a former in a module, as before ADR 0220 (TestATargetsFormerIsAStaticFunction).
var PlantModuleFormerRefused bool

// declareClaim is a named claim (core.ClaimForm): `set Q = fn(x ∈ S, …) (r ∈ R)`, Q's set the operators of that shape (ADR 0053,
// 0133), with the host's promises (ADR 0143).
func declareClaim(frag *Target, cf core.ClaimForm, mod, path string) error {
	q := qualify(mod, cf.Name)
	c := CallbackSig{Mod: mod, Params: []string{}}
	if cf.Where != nil {
		c.Where = cf.Where
	}
	// the host's promises, each read; of two counts the first written stands
	for k := len(cf.Markers) - 1; k >= 0; k-- {
		m := cf.Markers[k]
		switch {
		case formWord(m) == "ordered":
			c.Ordered = true
		case formWord(m) == "calls" && len(m.Kids) == 2:
			c.Calls = core.TypeName(m.Kids[1])
			if k := m.Kids[1]; k.Kind == core.KInt && !PlantCallsLiteralUnread { // `calls 1`, a literal, which names no set
				c.Calls = strconv.FormatInt(k.Int, 10)
			}
			if n, err := strconv.ParseInt(c.Calls, 10, 64); err == nil {
				c.Calls = fmt.Sprintf("int %d %d", n, n) // a count is a set: 1 is {1}
			}
			// the count's set may have no top, `calls 0..`, as the refusal says: read by its ends, of which the high may be none,
			// where a finite range's reading refused it (rand.Shuffle's, programnames-2026-12-21)
			if lo, _, ok := core.RangeEnds(c.Calls); !ok || lo == nil || lo.Sign() < 0 {
				return fmt.Errorf("%s: %s's count is a set of naturals, `calls 1`, `0..1` or `0..` (ADR 0143), not %s", path, q, c.Calls)
			}
		}
	}
	for i, b := range cf.Binders {
		// an applied set is one, Option(E) (ADR 0190 item 2); a set the
		// reader does not know was the empty string, an unknown type,
		// which every λ has
		ty := core.TypeTerm(b.Set)
		if PlantClaimSetUnread {
			ty = core.TypeName(b.Set)
		} else if ty == "" {
			return fmt.Errorf("%s: in %s, %s is no set a claim can state", path, q, core.ShowTerm(b.Set))
		}
		if i == len(cf.Binders)-1 {
			c.Result, c.Answer = ty, b.Set
			break
		}
		c.Params = append(c.Params, b.Name)
		c.Types = append(c.Types, ty)
	}
	if frag.Callbacks == nil {
		frag.Callbacks = map[string]CallbackSig{}
	}
	old := frag.Callbacks[q]
	c.Order, c.Conv = old.Order, old.Conv
	frag.Callbacks[q] = c
	if frag.Aliases == nil {
		frag.Aliases = map[string]string{}
	}
	frag.Aliases[q] = CallbackPrefix + q
	return nil
}

// defineIn adds one form of the target's own library, D_T, to its module: a definition's form, with its tree where J's reader
// read one (core.DefForm), as a program's forms have theirs.
func (tg *Target) defineIn(fm core.Form, modPath, file string) error {
	if tg.Defs == nil {
		tg.Defs = map[string][]core.Form{}
	}
	for _, g := range tg.Defs[modPath] {
		if g.Kind == "def" && fm.Kind == "def" && g.Name == fm.Name {
			return fmt.Errorf("%s: %s is defined twice in this target", file, qualify(modPath, fm.Name))
		}
	}
	tg.Defs[modPath] = append(tg.Defs[modPath], fm)
	return nil
}

// PlantCallsLiteralUnread reads `calls 1` as no set, as before (TestTheLoadersChecksOfMeaningAreMet).
var PlantCallsLiteralUnread bool

// PlantGoOneImport refuses a Go template's second package (TestSeveralImportsWhereThePrinterReadsThem).
var PlantGoOneImport bool
