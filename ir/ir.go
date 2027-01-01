// Package ir is the compiler's intermediate representation: structured SSA with
// π-parameters, specified in docs/spec/ir.md and decided in ADR 0032.
//
// It is a presentation of a distributive Freyd category with Elgot iteration
// (spec §1). A function is a region; a region is parameters, π-parameters, a
// sequence of operations and one terminator; an operation may own regions. The
// operation set Σ is closed (spec §1.2): a consumer that switches over Op or
// over Term with no default is told by the compiler when either grows.
package ir

import (
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// Version is the format's version (spec §10.2). It changes only when the
// meaning of an existing operation or the syntax changes.
const Version = 1

// V is a value: an id unique within its function (W1).
type V int32

// Op is an operation of Σ (spec §1.2).
type Op uint8

const (
	OConst Op = iota
	OGlobal
	OAdd
	OSub
	OMul
	ONeg
	ODiv
	ORem
	// The Boolean operations, the shifts and the Euclidean remainder (ADR
	// 0082): ℤ's 2-adic operations, which IsBit names.
	OAnd
	OOr
	OXor
	ONot
	OShl
	OShr
	OMod
	OPow // xⁿ, n ≥ 0 (ADR 0185): decided, then expanded (pow.go); never printed
	OEq
	ONe
	OLt
	OLe
	OGt
	OGe
	OCall
	OIndex
	OLen
	OArray
	OMap
	ORead
	OKeys
	OSet
	OInsert // m[k ↦ v…], and with no value m[k ↦ ⊥], a removal (ADR 0279)
	OIf
	OLoop
	OTabulate
	OThe
	ORequire
	ORestrict
	OAssume
	// OZero is the zero of its result's type: what a constructor writes into a
	// slot its tag does not select (Theorem R, data.md §5.5.5). Its type is the
	// slot's, solved by typing; a scalar one becomes an OConst after typing, so
	// only a non-scalar zero (a host's nil, null) reaches a printer.
	OZero
	// A CELL A HOST WRITES (spec/local.md §5): OCellRef is a reference to a
	// fresh copy of its operand, OCellFresh one to its Type's zero, and
	// OCellGet the value a reference holds. Each is ordered where it stands:
	// the call between a reference and its read writes through it.
	OCellRef
	OCellFresh
	OCellGet
	// OQuo is N's quotient a ÷ b (ADR 0188), b ≠ 0 its obligation. It exists
	// only between Lower and SelectNumbers, as ORound does.
	OQuo
	// ORound is a rounding r_S,m (ADR 0086, numbers.md §3): Type is the set S's
	// canonical type, Name the mode, and Args the term's one value, or the two
	// operands of the real quotient a ÷ b at its root. It exists only between
	// Lower and SelectNumbers (numbers.go), which realizes it, so the verifier
	// refuses one.
	ORound
	// OStorage is a table's storage, the region its `store` took (ADR 0092,
	// 0096): storage : Table → Region, the inverse projection of `store`, so
	// storage(t) = p for the table made at p. It exists only where a table is
	// released (ir/release.go), on a target whose tables are their regions.
	OStorage
	// OFn is a λ the host applies during one call (ADR 0143): its region is
	// the λ's body, its parameters the λ's, each exit a yield of the λ's
	// result, and its free values the caller's. Type is its callback type,
	// `callback Q`. Its value is second-class (W16): used once, as a callback
	// argument of a call later in the same region, which is where the region
	// runs, 0.. times. It is never yielded, stored, or passed anywhere else.
	OFn
	// OCellSet writes its second operand through its first, a reference
	// (ADR 0143): `(do (cell-set %r %v))`. Ordered where it stands, as a
	// cell's read is: a λ the host applies during a call writes a cell of the
	// caller's this way, and the read after the call sees the last write.
	OCellSet
	// A FRESH BUFFER AS A STATEMENT (spec/eval.md §7): `(new %n)` a buffer of n zeros, `(new-map %n)`
	// an empty map of capacity n, each live from where it stands, its versions threaded by `set` and
	// `insert` (W7) and found dead by liveness; `(freeze %b)` the table it holds, read and no more written.
	ONew
	ONewMap
	OFreeze
	// A MAP VALUE COPIED INTO A BUFFER (ADR 0216): `(copy-map %m)` a fresh map buffer holding m's pairs, the identity on the
	// abstraction, m read and not consumed; the host's clone where it has one, the table of its cells and its keys copied on
	// the LLVM layer (maps.go)
	OCopyMap
	numOps
)

var opNames = [numOps]string{
	OConst: "const", OGlobal: "global",
	OAdd: "add", OSub: "sub", OMul: "mul", ONeg: "neg", ODiv: "div", ORem: "rem",
	OAnd: "and", OOr: "or", OXor: "xor", ONot: "not", OShl: "shl", OShr: "shr", OMod: "mod", OPow: "pow",
	OEq: "eq", ONe: "ne", OLt: "lt", OLe: "le", OGt: "gt", OGe: "ge",
	OCall: "call", OIndex: "index", OLen: "len", OArray: "array", OMap: "map",
	ORead: "read", OKeys: "keys", OSet: "set", OInsert: "insert",
	OIf: "if", OLoop: "loop", OTabulate: "tabulate",
	OThe: "the", ORequire: "require", OZero: "zero",
	OCellRef: "cell-ref", OCellFresh: "cell-fresh", OCellGet: "cell-get",
	ORestrict: "restrict", OAssume: "assume", ORound: "round", OQuo: "quo", OStorage: "storage", OFn: "fn", OCellSet: "cell-set",
	ONew: "new", ONewMap: "new-map", OFreeze: "freeze", OCopyMap: "copy-map",
}

func (o Op) String() string {
	if o < numOps {
		return opNames[o]
	}
	return fmt.Sprintf("op%d", o)
}

// OpNamed is the operation spelled s, if Σ has one.
func OpNamed(s string) (Op, bool) {
	for i, n := range opNames {
		if n == s {
			return Op(i), true
		}
	}
	return 0, false
}

// IsArith and IsCmp partition the integer operations (spec §1.2).
func (o Op) IsArith() bool { return o >= OAdd && o <= OPow }

// IsBit names the operations ADR 0082 added to the integer ones: total on ℤ
// but for `<<`'s and `>>`'s count and `mod`'s divisor, each a declared
// `where`. Of them only `<<` can leave the word, so only it is counted.
func (o Op) IsBit() bool { return o >= OAnd && o <= OMod }
func (o Op) IsCmp() bool { return o >= OEq && o <= OGe }

// Mode is an integer operation's mode (spec §4.4). MNone is IR_A's undecided
// operation; IR_P has none (W9).
type Mode uint8

const (
	MNone Mode = iota
	MExact
	MTrap
	// MWrap is an operation fused under `mod 2ⁿ` (ADR 0082 item 3, Fuse): it
	// computes the signed residue, at the target's wrap width W, of ℤ's
	// result, and is read only through the `mod`, which no residue changes.
	MWrap
	// MWrapPair is fused under `mod 2ⁿ` with 32 < n ≤ 64 on a target that holds
	// U as a pair (JavaScript): the unsigned residue mod 2⁶⁴ of ℤ's result,
	// which ir/pairs.go expands into the halves' operations.
	MWrapPair
	// MDouble is an intermediate above the word computed in the double word
	// (ADR 0103, SelectDouble): ℤ's own result, which the decision proves in
	// E = (−2¹²⁶, 2¹²⁶), held in i128, and read only by operations whose
	// results are back in the word.
	MDouble
)

func (m Mode) String() string {
	switch m {
	case MExact:
		return "exact"
	case MTrap:
		return "trap"
	case MWrap:
		return "wrap"
	case MWrapPair:
		return "wrap64"
	case MDouble:
		return "double"
	}
	return ""
}

// Stmt is one operation applied: `(val RES… OP)` or `(do OP)` (spec §2.1).
type Stmt struct {
	Op   Op
	Mode Mode       // integer arithmetic only
	Name string     // OCall: the primitive; OGlobal: the global
	Lit  *core.Term // OConst: the literal
	Type string     // OThe: the ascribed type; OCellFresh: the cell's (canonical spelling)
	Args []V
	Res  []V
	Sub  []*Region
	// Scoped marks an ORound the scope round(S) { … } wrote: the identity on an
	// integer operand (numbers.md §3). In memory only, like ORound itself.
	Scoped bool
	// Via is the host operation that computes this integer operation, on a
	// target that states its realizations (ADR 0089): one of the operation's
	// stated realizations whose domain the facts prove, or the host operation a
	// realization's term names. Printed, `(shl exact via llvm.shl %1 %2)`: it
	// is the printer's input, as a mode is.
	Via string
	// Realized marks the ascription RealizeOps leaves where a realized
	// operation stood, its Mode the operation's; FromTerm a statement of a
	// realization's term. In memory only: the decision counts the program's
	// operations by them (ADR 0089), and `the` does not reach IR_P.
	Realized, FromTerm bool
	// Binder is the name the program bound the statement's first result to, `t` of `t = f(1)`, where the evaluator met one:
	// what a normal form read back in J calls it (ADR 0212, ir/reify.go). In memory only, never printed or read.
	Binder string
	// Held marks the program's operation as the decision proved it before an expansion into a proven theory (ExpandDouble):
	// the expansion changes no value, so legality, a statement about the program decided before ι is applied (ADR 0089), is
	// that decision's, and a later one, which reads the theory's digits where the program's term stood, does not undo it. In
	// memory only.
	Held bool
	// Halts marks an OLoop the decision proved ends (size-change termination, Decide): with no effect in it and no result read,
	// it is no computation, and the pruner after the decision erases it (a run table's fill, ADR 0177 item 4). In memory only.
	Halts bool
	// HaltsAsked says the decision has asked it, whatever the answer: an analysis for the facts alone takes that (interval.go).
	HaltsAsked bool
	// Lemma marks a term's product whose bound, Type, a theorem about the
	// term proves where the intervals cannot: a power's square-and-multiply,
	// each product x^k with k ≤ n (pow.go). In memory only, as FromTerm.
	Lemma bool
	// Digit marks a remainder whose quotient, which nothing computes, the prover says is a natural of the word (fit.go): the one
	// condition of a host's division of two words by one. Evidence, and written: `(rem digit %x %d)`, which W14 reads (spec §4.4).
	Digit bool
	// Shown is what claims proven before a call the target realizes by a term say of its arguments, each between two numbers, kept when the claims go (assumed.go), and of an operation, what they say of its value (ofResult). In memory only.
	Shown []Shown
	// heads is a loop's invariant as last found, which the next decision asks (heads.go). In memory only.
	heads *loopHeads
	// Claim is an ORequire's formula over its operands (prop.go), where it is not one truth value: the evaluator's claims. In memory only,
	// and gone once decided.
	Claim *Claim
	// Answers are the ends of what a function given to the host answers, a set each (CheckCallbackResults). In memory only.
	Answers *Ends
	// ForClaim is of a load made for a claim of the place alone (reread.go). In memory only.
	ForClaim bool
	// sized is one mark on this statement and on the copy of it in the function as it was with its claims (withClaims), by which what is proven of the one is found on the other. In memory only.
	sized *sized
	// Store is the storage of a table a build, a tabulate or an array makes,
	// on a target that realizes the allocator by a term (ADR 0092,
	// ir/storage.go): the value `alloc` answered, one or none. Printed
	// `store %p` after the operation's name, and renamed with Args.
	Store []V
	// RawW is the element width this table's region was asked at: W15 holds it to the table's final layout.
	RawW int64
	// Src is PROVENANCE: the application this statement lowers, which a
	// diagnostic names (a refusal says which source operation it could not
	// prove). It is in memory only, like the facts: never printed, never read,
	// and nothing a printer or a pass decides reads it (spec §12).
	Src *core.Term
	// Of is the source application a rewrite derived this statement from, where
	// the statement lowers none of its own (a scaled decimal's subtraction,
	// derived from its rounding): for a diagnostic only, as Src is, and kept
	// apart from Src because Src also says which name a statement lowers
	// (langOp reads it), and a derived statement is the language's
	// operation whatever its source was. provenance reads Src, then Of.
	Of *core.Term
	// Wrote is a store, or a call that may write, as the program says it: for a refusal of a claim it ended (ended.go). In memory only.
	Wrote *core.Term
	// Node is the application in the program's text a staged operation is an instance of, 0 where none is known: in memory only,
	// as Src is (5(c): a count is of the text's operations)
	Node int
	// At are the states it reads, To those it makes, and In those a body it has begins at (states.go, spec/states.md). In memory only: no printer reads one.
	At, To, In []State
	// Line is the source line the statement was staged at, its module in the high bits (core.Where), 0 where none is known: what
	// a refusal of it says. In memory only, as Src is, and nothing is decided by it.
	Line int32
}

// at is how a refusal of s opens: the function, and the line of the program s was staged at.
func (f *Func) at(s *Stmt) string {
	if s == nil || s.Line <= 0 || PlantStatementLineUnsaid {
		return f.Name
	}
	if f.Within != nil {
		if in := f.Within(s.Line); in != "" { // the definition its line is in, as the evaluator's own refusals say it (the book's finding 364)
			return core.ShowName(in) + ", " + core.Where(s.Line, in)
		}
	}
	return f.Name + ", " + core.Where(s.Line, strings.TrimPrefix(f.Name, "claim-")) // a definition's proof is named so (eval/define.go)
}

// PlantStatementLineUnsaid refuses a claim or an operation without the line it is written on, as all were until 2026-12-23
// (TestARefusedClaimSaysItsLine).
var PlantStatementLineUnsaid bool

// provenance is the source application a diagnostic names for s: the one it lowers,
// else the one a rewrite derived it from (Of); nil where neither is known.
func provenance(s *Stmt) *core.Term {
	if s.Src != nil {
		return s.Src
	}
	return s.Of
}

// Term is a region's terminator (spec §1.3).
type Term uint8

const (
	TYield Term = iota
	TBreak
	TContinue
	TBranch
	// TUnreachable ends a region that control never leaves: its last statement
	// is a call to `abandon`, crash : E → 0, a morphism into the initial object
	// (spec/errors.md §8). It yields nothing, and 0 → Y exists for every Y, so
	// an `if` with results may have an arm that ends here.
	TUnreachable
)

var termNames = [...]string{TYield: "yield", TBreak: "break", TContinue: "continue", TBranch: "branch",
	TUnreachable: "unreachable"}

func (t Term) String() string { return termNames[t] }

// Shown is that a call's argument Arg is between Lo and Hi, either nil where nothing is said.
type Shown struct {
	Arg    int
	Lo, Hi *big.Int
}

// Pi is a π-parameter (spec §6): V is Of renamed on this arm, where
// `Of Rel Other` holds, or `(len Of) Rel Other` when Len.
type Pi struct {
	V, Of, Other V
	Rel          string
	Len          bool
}

// Region is parameters, π-parameters, statements and a terminator.
type Region struct {
	Params     []V
	Binders    []string // each parameter's source name, a loop's variable's (ADR 0212, reify.go); in memory only
	Pis        []Pi
	Stmts      []Stmt
	T          Term
	Args       []V     // yield, break, continue
	At         []State // the states what it gives is at (Stmt.At)
	Cond       V       // branch
	Then, Else *Region
}

// Func is one exported definition.
type Func struct {
	unasked bool        // typed by what makes its values and not by what they are used as (Kinds)
	makes   []sortClaim // what each of its tables was made of, as it is typed (zeroKinds)
	onRung  bool        // it holds an integer past every word (selectBig)
	holds   []bool      // which of its parameters it may keep, asked there too: later a share is a call as another (holdsOf)
	words   []bool      // which of its results are tables of texts whose words are their own (answerwords.go)
	made    []bool      // which of its results it makes on every path, asked where its releases are placed (modes.go's answersMade)
	Name    string
	Params  []V
	// ParamNames are its parameters' names in the program, for a refusal's `known:` (known.go); in memory only
	ParamNames []string
	// EndsAsked are the loops of the text whose end the prover was asked where they are defined, and did not prove: a copy is not asked again (eval/endsof.go); in memory only
	EndsAsked []int
	Results   []string // canonical types
	Body      *Region
	// Unjoined says, in the program's words, that a value is of two of the host's types and no type stands for it (hostjoin.go). In memory only.
	Unjoined string
	// Unrun says the function is a lemma's proof, believed and never run (endsUnrun). In memory only.
	Unrun bool
	// ranNodes are the program's loops a closed loop's run ran, each counted proven to end, its run the proof (ADR 0250, 0217
	// item 5). In memory only.
	ranNodes []int
	// rows are, of a parameter that is a table of products, its columns' sets, which its type has as one (columns.go). In memory only.
	rows map[V][]string
	// numTables says the function holds a table of numerals (numeralTables), whose contents it keeps by ownnum.go's invariant. In memory only.
	numTables bool
	// born is what each object's place was at when it was made (statename.go). In memory only.
	born map[V]State
	// fusedMasks are the masks Fuse wrote of a `mod 2ⁿ`, by their results, which a later Fuse does not take as roots again. In memory only.
	fusedMasks map[V]bool
	// claims is how many claims the function was made with that it owes (claimsOwed), which the decision finds again or stops. In memory only.
	claims int
	// Process says it is what a process does, so its crash is the process's and no operation of the target's: the scheduler's jump (RealizeOps, schedule.go). In memory only.
	Process bool
	// Unsaid says a refusal of it is told to nobody, and is given no reasons (eval's untoldWith). In memory only.
	Unsaid bool
	// Within is the definition a line is written in, as a refusal names it: staging inlines, and what is refused in a definition is in the entry point that calls it. nil for one read from its text
	Within func(line int32) string
	// Every is given each claim not proven, where a refused program is asked for every refusal (eval/others.go); nil, the first is the function's
	Every func(error)
	// copies are the definitions' bodies staged in it, each at its call (copies.go). In memory only.
	copies *Copies
	// assumes are the sets a library's instance was proven under, and its operations' facts with them (fit.go). In memory only.
	assumes []string
	Types   []string // every value's type, canonical spelling, indexed by V
	// facts is the interval domain's answer from Decide, kept in memory so the
	// step to IR_P does not recompute it when nothing between has changed a
	// value (Finalize). Never printed.
	facts []fact
	// taken is how many of the program's counted operations an expansion into a theory took out (ExpandDouble), each proven
	// by the decision before it: every later decision counts them where they stood, as ι's are (ADR 0089). In memory only.
	taken int
	// exactDemand is D_A (exact.go), the operations past every word and E that
	// the rung holds exactly, set by the pipeline before it runs. In memory only.
	exactDemand map[V]bool
	// saidNew is what may be the memory an answer claims new, `r ↦ _` (given.go): no pass may make a table of it one of the pool's.
	saidNew map[V]bool
	// spared are the statements a question assumes leave all memory as it was (ended.go), of a refusal alone.
	spared map[*Stmt]bool
	// keyStride is, for each value that was a map keyed by strings before RealizeMaps made it the table of its cells, the
	// cells a slot spans, 2 + w: a key's address at slot s's cell (2 + w)·s + 1 (lang.oro's maps_claim). The release pass reads
	// it for the drop glue of a map that owns its keys (containment-research §3 item 4). In memory only; lost, a map's
	// release is shallow, a leak.
	keyStride map[V]int
	// exactResults are the results LowerLimbs held exactly, each by the rung it
	// lowered on (numeral says K(ℕ*), whose carrier has no width): what a kept
	// definition's callers read through (keep.go's keptNumerals). In memory only.
	exactResults map[int]bool
	// marks is, for each range mark the residual still carried when it was
	// lowered, the values its argument became (DischargeRanges). In memory
	// only; a value numbering dropped is −1, and decides nothing.
	marks map[*core.Term][]V
	// elemMarks is, for each element claim the decision's lowering met, the
	// values its table became (DischargeRanges). In memory only.
	elemMarks map[*core.Term][]V
	// undecided counts the contract marks, of either kind, the residual still
	// carried when it was lowered. A function with one is not printed (ToP):
	// lowering is transparent to a mark, so without this an obligation nothing
	// decided would be emitted as if it had been (hazard-2026-10-02).
	undecided int
	// unstated says the header states no result, so the results are the body's
	// and fix no representation of their own (final.go). In memory only.
	unstated bool
	// Callback is the claim Q a lifted callback is checked under (ADR 0133):
	// in the text as `(callback "Q")`, so a printer reads its C signature off
	// the target, and its address is the primitive `NAME~addr`. Empty for
	// every other function.
	Callback string
	// Internal marks a function its module keeps to itself in a library, beside the entry points that call it: a program
	// function the evaluator's entries call, an outlined block, named by its text, which another library may hold too
	// (llvm.FileOf's inner). In the text as `(internal)`, since the printer reads it (ADR 0038).
	Internal bool

	// pure is that a call of it does nothing but answer, as was found of a body before its tables' writes were the host's calls. In the text as `(pure)`: a printer puts such a call where it is read.
	pure bool
	// Long is the range of each table's length, where one is known, and the least of an unsigned word that is not 0 (NoMost); the text says it of those saidLengths are (long.go)
	Long map[V][2]int64
	// final says f is IR_P, taken there with its facts (Final): ToP leaves it as it is. In memory only.
	final bool
	// same says a parameter is another renamed at every call (Outline), as a π is its source: the verifier reads them as one. In memory only.
	same map[V]V
	// origin is, while RhoTrace is set, each value's number at the rung's input (−1 for one made since), carried through every
	// renumbering (Canonicalize). In memory only.
	origin []V
	// predictedE is the double word's selection predicted at the rung's input (doublesAfterTheRung), one solution read by D_A and
	// by the rung's demand alike; nil until asked, and dropped wherever the function changes before the rung. In memory only.
	predictedE map[V]bool
	// ResultTok is a token variant's two last parameters, (tok, k_tok): a dead
	// region its caller hands it and that region's element count, which its
	// result's storage takes by fit (ADR 0125). Empty for every other function.
	ResultTok []V
	// never are the values of any integer that the facts say no run makes, from the final types to the verifier (typeNever), renumbered with the rest. In memory only.
	never []V
	// last is its last analysis (lastfacts.go), kept while the representations are chosen, remembers. In memory only.
	last      *analysed
	remembers bool
	// bodies is what its last analysis found of its loops' bodies (carried.go), kept as last is. In memory only.
	bodies *carriedBodies
	// tag names this compile of the function, whose loops' invariants are its own, and carries says a decision asks them (heads.go). In memory only.
	tag     int64
	carries bool
	// nameless says a buffer a call wrote has one name for what it held before and holds after (eraseAfter). In memory only.
	nameless bool
}

// Tok is a token variant's token and its count, its two last parameters as they are numbered now: ResultTok marks the
// variant, and a pass that renumbers the function renumbers its parameters, where a pair held apart from them would name two
// other values (an instance the evaluator stages, its token's parameters appended after its body's values, step 5(e2)).
func (f *Func) Tok() (tok, k V, ok bool) {
	if len(f.ResultTok) != 2 || len(f.Params) < 2 {
		return 0, 0, false
	}
	if PlantTokHeldApart {
		return f.ResultTok[0], f.ResultTok[1], true
	}
	return f.Params[len(f.Params)-2], f.Params[len(f.Params)-1], true
}

// PlantTokHeldApart reads the token from ResultTok as it was set, as before: an instance whose values were renumbered then
// names two other values (TestKNStarsInstancesByTheEvaluator's token variants).
var PlantTokHeldApart bool

// NV is the number of values the function defines.
func (f *Func) NV() int { return len(f.Types) }

// Global is a closed constant graph named at module level (spec §2.4).
type Global struct {
	Name string
	Type string
	Lit  *core.Term
}

// Stage is IR_A or IR_P (spec §0, §7).
type Stage uint8

const (
	StageA Stage = iota
	StageP
)

func (s Stage) String() string {
	if s == StageP {
		return "P"
	}
	return "A"
}

// Program is one IR file.
type Program struct {
	Target  string
	Stage   Stage
	Header  []string // the `ops` a read file declared; nil for a program built in memory
	Globals []Global
	Funcs   []*Func
}

// Ops is the set of operations and terminators a program uses, in Σ's order:
// the header's `ops` (spec §10.2), which covering reads.
func (p *Program) Ops() []string {
	var used [numOps]bool
	var terms [len(termNames)]bool
	var walk func(r *Region)
	walk = func(r *Region) {
		for i := range r.Stmts {
			used[r.Stmts[i].Op] = true
			for _, s := range r.Stmts[i].Sub {
				walk(s)
			}
		}
		terms[r.T] = true
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	for _, f := range p.Funcs {
		walk(f.Body)
	}
	var out []string
	for i, u := range used {
		if u {
			out = append(out, opNames[i])
		}
	}
	for i, u := range terms {
		if u {
			out = append(out, termNames[i])
		}
	}
	return out
}

// PlantOwnCallAnInstance has a program's own function be looked for in the target's declarations, where its name ends as an instance's does (TestAMemberIsReadBackFromItsText).
var PlantOwnCallAnInstance bool

// Calls is the set of primitives p's statements call, sorted: what a reader of
// the text must find in the target's declarations, an instance re-derived from
// its name (spec/typevalues.md §5).
// A function of the program's is in the text, and none of them.
func (p *Program) Calls() []string {
	seen := map[string]bool{}
	for _, f := range p.Funcs {
		f.Walk(func(r *Region) {
			for _, s := range r.Stmts {
				if s.Op == OCall {
					seen[s.Name] = true
				}
			}
		})
	}
	if !PlantOwnCallAnInstance {
		for _, f := range p.Funcs {
			delete(seen, f.Name)
		}
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Walk visits every region of f, outermost first.
func (f *Func) Walk(visit func(r *Region)) {
	var walk func(r *Region)
	walk = func(r *Region) {
		visit(r)
		for i := range r.Stmts {
			for _, s := range r.Stmts[i].Sub {
				walk(s)
			}
		}
		if r.T == TBranch {
			walk(r.Then)
			walk(r.Else)
		}
	}
	walk(f.Body)
}

// A TABLE OF CONSTANTS IS STATIC DATA (consttables-research): `(global NAME (array c₀ … cₙ₋₁))` reads the program's one copy of
// the integers cᵢ, made never and released never. GlobalTable is that statement; GlobalInts its integers.
func GlobalTable(name string, xs []*big.Int) Stmt {
	var kids []*core.Term
	for _, x := range xs {
		kids = append(kids, intLit(x))
	}
	return Stmt{Op: OGlobal, Name: name, Lit: core.App(core.Name("array"), kids...)}
}

// GlobalInts are a table global's integers, where s is one.
func GlobalInts(s *Stmt) ([]*big.Int, bool) {
	if s.Op != OGlobal || s.Lit == nil || s.Lit.Kind != core.KApp || len(s.Lit.Kids) == 0 || s.Lit.Kids[0].Kind != core.KName ||
		s.Lit.Kids[0].Name != "array" {
		return nil, false
	}
	xs := make([]*big.Int, 0, len(s.Lit.Kids)-1)
	for _, k := range s.Lit.Kids[1:] {
		x, ok := ConstValue(k)
		if !ok {
			return nil, false
		}
		xs = append(xs, x)
	}
	return xs, true
}

// globalIntsOf is GlobalInts of a definition that may be absent.
func globalIntsOf(s *Stmt) ([]*big.Int, bool) {
	if s == nil {
		return nil, false
	}
	return GlobalInts(s)
}

// PlantGlobalFactsDeclared gives a table global only its declared type's facts, its length unknown: an index its literal's length
// proves is then refused (TestATableOfConstantsIsStaticData).
var PlantGlobalFactsDeclared bool

// Ident is a type's text as a part of an identifier: each character outside [A-Za-z0-9] an underscore.
func Ident(s string) string {
	b := []byte(s)
	for i, c := range b {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			b[i] = '_'
		}
	}
	return string(b)
}
