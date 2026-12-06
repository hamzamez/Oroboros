package emit

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"oroboros/core"
)

// The decidable fragment of docs/spec/refinements.md §4: linear integer
// arithmetic over difference constraints, which is what every bounds obligation
// actually is.
//
// Deliberately incomplete OVER THE INTEGERS, and not an SMT solver. `entails`
// tries the one- and two-fact certificates first and then `farkas`, which is
// Fourier–Motzkin elimination on the goal's negation: complete for every
// entailment a rational certificate proves, and sound over ℤ because a system with
// no rational solution has no integer one (split-2026-09-16's successor, loopsum).
// What it misses is what only integrality proves, and being incomplete is safe
// because an undischarged obligation is REPORTED rather than assumed.

// linear is a linear expression: coefficients over opaque variables, plus a
// constant. A variable is a parameter name, or a length term like "alen(a)"
// which is opaque and never inspected.
type linear struct {
	coef  map[string]int64
	konst int64
	// bad marks a term whose arithmetic left int64: a coefficient or the
	// constant wrapped, so the term is no linear form of the value it was
	// read from. Such a term is outside the fragment: asLinear and an
	// obligation's reading refuse it, and an assumption of it is dropped
	// (ADR 0179: `p = 2^200` read as its wrapped Horner form let the logic
	// prove −p − p ≥ −2²⁰⁰).
	bad bool
	// hk is the term's hash under the entailment table's two seeds, computed
	// once: a term is not changed after it is stored (entailmemo.go)
	hk     [2]uint64
	hashed bool
}

func constant(k int64) *linear { return &linear{coef: map[string]int64{}, konst: k} }

func variable(name string) *linear {
	return &linear{coef: map[string]int64{name: 1}}
}

func (l *linear) clone() *linear {
	c := &linear{coef: make(map[string]int64, len(l.coef)), konst: l.konst, bad: l.bad}
	for k, v := range l.coef {
		c.coef[k] = v
	}
	return c
}

func (l *linear) addScaled(o *linear, s int64) *linear {
	out := l.clone()
	out.bad = out.bad || o.bad
	for k, v := range o.coef {
		p, ok1 := mulInt64(v, s)
		q, ok2 := addInt64(out.coef[k], p)
		if !ok1 || !ok2 {
			out.bad = true
		}
		out.coef[k] = q
		if out.coef[k] == 0 {
			delete(out.coef, k)
		}
	}
	p, ok1 := mulInt64(o.konst, s)
	q, ok2 := addInt64(out.konst, p)
	if (!ok1 || !ok2) && !PlantLinearWraps {
		out.bad = true
	}
	out.konst = q
	return out
}

// mulInt64 and addInt64 are int64's product and sum, and whether they are
// exact.
func mulInt64(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	p := a * b
	return p, p/b == a && !(a == -1 && b == math.MinInt64) && !(b == -1 && a == math.MinInt64)
}

func addInt64(a, b int64) (int64, bool) {
	s := a + b
	return s, (a >= 0) != (b >= 0) || (s >= 0) == (a >= 0)
}

// PlantLinearWraps lets a linear term's constant wrap, as before: `p = 2^200;
// 0 - p - p` is then proven in −2²⁰⁰..2²⁰⁰ (TestAClaimAboveTheWordIsDecided).
var PlantLinearWraps bool

func (l *linear) String() string {
	parts := make([]string, 0, len(l.coef)+1)
	names := make([]string, 0, len(l.coef))
	for k := range l.coef {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		switch l.coef[k] {
		case 1:
			parts = append(parts, k)
		case -1:
			parts = append(parts, "-"+k)
		default:
			parts = append(parts, fmt.Sprintf("%d*%s", l.coef[k], k))
		}
	}
	if l.konst != 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%+d", l.konst))
	}
	return strings.Join(parts, " + ")
}

// facts is a conjunction of `e <= 0`, plus equalities used for substitution.
type facts struct {
	le  []*linear
	eq  map[string]*linear // name -> the linear expression it equals
	log []string           // human-readable, for the diagnostic

	// opaque are assumptions OUTSIDE the fragment, kept as printed terms and
	// matched by syntactic identity — refinements.md §3's "propagated and
	// matched by name, never decided". They were being dropped, so a `where`
	// the solver could not read left the diagnostic saying `known: nothing`
	// while the program declared something.
	opaque []string

	// pure is the atom signature this fact set reasons in (atoms).
	pure atoms

	// content is F-D₁: for a table name, the φ over `#e` that hold of every slot
	// (emit/content.go). zero marks a `build` binder still holding its zero fill
	// until a loop threading it says otherwise.
	content map[string][]*core.Term
	zero    map[string]bool

	// formulas are the logic's formulas assumed in scope (ADR 0145): a `where`
	// or an assertion with a quantifier or a connective, read by the array
	// property fragment's procedure (arrays.go), a ∀ among them a schema
	formulas []*core.Term
	// guards are the path's guards that read a table, on the program's terms
	guards []*core.Term

	// finite is a name's EXACT value set, where every tail of its value is an
	// integer constant: the join in the lattice of finite sets, of which the
	// interval hull the inequalities hold is the over-approximation. A sum's
	// tag is the case: its value is one of the tags its producer's exits carry,
	// and a `case` arm whose tag is not among them is dead (sumrep-2026-10-06).
	finite map[string][]int64

	// failedAnd are the conjunctions a guard has refuted, ¬(a ∧ b), each the
	// binary clause ¬a ∨ ¬b, which the fragment cannot keep (refinements.md §3b).
	// When a later guard establishes one conjunct, unit resolution gives the
	// other's negation (refinements.md §5d).
	failedAnd [][2]*core.Term

	// sub caches le rewritten by eq, which entails needs on every call: sub[i] is
	// substitute(le[i]) under the equations as they stood at version subEq. An
	// equation invalidates it (eqVer moves); a new inequality only extends it.
	sub          []*linear
	eqVer, subEq int
}

// ---------------------------------------------------------------- reading terms

// asLinear interprets a term as a linear expression, or reports that it is
// outside the fragment. A length term is opaque: `(alen a)` becomes the variable
// "alen(a)", which is exactly what lets bounds reasoning work without the
// checker knowing anything about arrays.
// atoms is the ATOM SIGNATURE Σ of the linear fragment: which applications,
// beyond the ones asLinear interprets, may be read as variables. The fragment is
// a theory over a signature, and its atoms are the signature's uninterpreted
// terms.
//
// A PURE HOST CALL is a sound atom by referential transparency: two occurrences
// of one printed application in a closed residual denote one value. That is not
// true of a bare application in general — a buffer read `(b i)` is headed by a
// name too, is impure (ADR 0018), and two occurrences across a store differ — so
// Σ cannot be decided from the term alone, and is supplied by the target
// (refine.go, pureAtoms). nil is the fragment with no extra atoms.
type atoms func(op string) bool

// appVar names a pure application as a variable, by its printed form — exactly
// as divVar names a quotient and lengthVar a length.
func appVar(t *core.Term) string { return "app" + t.String() }

func asLinearIn(pure atoms, t *core.Term) (*linear, bool) {
	l, ok := asLinearIn0(pure, t)
	if ok && l.bad {
		return nil, false
	}
	return l, ok
}

func asLinearIn0(pure atoms, t *core.Term) (*linear, bool) {
	switch t.Kind {
	case core.KInt:
		return constant(t.Int), true
	case core.KName:
		return variable(t.Name), true
	case core.KApp:
		op := t.Op()
		// A REDEX'S VALUE IS ITS BODY'S, ((fn (x) b) v), as a let's (below)
		if op.Kind == core.KFn && len(op.Params) == 1 && len(t.Args()) == 1 && !PlantClaimOpaque {
			return asLinearIn(pure, op.Body())
		}
		if op.Kind != core.KName {
			return nil, false
		}
		args := t.Args()
		switch {
		case (op.Name == "u64-of" || op.Name == "int-of-u64") && len(args) == 1:
			return asLinearIn(pure, args[0]) // the identity on every value it converts
		case op.Name == core.AscribeName && len(args) == 2 && args[0].Kind == core.KStr:
			// (the S e) is e's value: a claim is decided apart (desugar.go).
			if l, ok := asLinearIn(pure, args[1]); ok || PlantClaimOpaque {
				return l, ok
			}
			// AND WHERE e IS NO LINEAR TERM (m · m), the claim is the atom
			// it names, in S by the claim itself (claimBounds): decided apart,
			// or the program is refused (book finding 23)
			return variable(claimAtom(t)), true
		case op.Name == "let" && len(args) == 2 && args[1].Kind == core.KFn && len(args[1].Params) == 1 &&
			!PlantClaimOpaque:
			// A LET'S VALUE IS ITS BODY'S: the binder is named apart (ADR
			// 0036), so the body's form with it free assumes nothing of it
			return asLinearIn(pure, args[1].Body())
		case op.Name == core.RequireWhereName && len(args) == 3:
			// AN OBLIGATION'S WHERE-MARK IS ITS BODY'S VALUE, (#reqw "def" cond body):
			// cond is decided apart, and an undecided one refuses the program, so
			// reading the value through it is sound. Opaque, it hid a claim's value,
			// the piece's end in examples/lines/shape.oro, from the facts that decide
			// the claim (observer-2026-10-21).
			return asLinearIn(pure, args[2])
		case isOp(op.Name, "add") && len(args) == 2:
			a, ok1 := asLinearIn(pure, args[0])
			b, ok2 := asLinearIn(pure, args[1])
			if ok1 && ok2 {
				return a.addScaled(b, 1), true
			}
		case isOp(op.Name, "sub") && len(args) == 2:
			a, ok1 := asLinearIn(pure, args[0])
			b, ok2 := asLinearIn(pure, args[1])
			if ok1 && ok2 {
				return a.addScaled(b, -1), true
			}
		case isOp(op.Name, "mul") && len(args) == 2:
			// Linear only when one side is a literal.
			if args[0].Kind == core.KInt {
				if b, ok := asLinearIn(pure, args[1]); ok {
					return constant(0).addScaled(b, args[0].Int), true
				}
			}
			if args[1].Kind == core.KInt {
				if a, ok := asLinearIn(pure, args[0]); ok {
					return constant(0).addScaled(a, args[1].Int), true
				}
			}
			// A SQUARE IS AN ATOM, keyed by its operand's linear form as a
			// quotient is, so lang's square fact (F12: 0 <= x·x and x <= x·x)
			// can conclude about it: the sieve's crossing loop starts at
			// j = i·i, and 0 <= j at its entry is that fact (a store owes its
			// index since the book's finding 70).
			if args[0].String() == args[1].String() && !PlantSquareOpaque {
				if a, ok := asLinearIn(pure, args[0]); ok {
					return variable(quotVar("sq", a, 2)), true
				}
			}
		case isLenOp(op.Name) && len(args) == 1:
			// A TABLE WRITTEN AS ITS GRAPH has its element count as its
			// length, a constant (tables.md §2); a buffer initialized from one
			// indexes it in its fill loop (local-2026-10-08).
			if a := args[0]; a.Kind == core.KApp && len(a.Kids) > 0 && a.Kids[0].Kind == core.KName &&
				a.Kids[0].Name == "array" {
				return constant(int64(len(a.Kids) - 1)), true
			}
			return variable(lengthVar(op.Name, args[0])), true

		// A DIVISION BY A POSITIVE LITERAL IS AN ATOM, and it was outside the
		// fragment entirely — not opaque, ABSENT — so a guard mentioning one
		// bounded nothing at all. `(< w (/ (len sp) 2))` is a perfectly linear
		// fact about the unknown `(len sp)/2`; what is nonlinear is the
		// RELATION between that unknown and `(len sp)`, and that relation is a
		// declared axiom rather than a search (decidability-map.md).
		//
		// Naming the atom by the whole term is what makes two occurrences of
		// one quotient the same variable, exactly as `lengthVar` does for a
		// length — and for the same reason: two spellings of one quantity must
		// key alike or nothing composes.
		case isOp(op.Name, "div") && len(args) == 2 && positiveLit(args[1]) > 0:
			if a, ok := asLinearIn(pure, args[0]); ok {
				return variable(quotVar("div", a, positiveLit(args[1]))), true
			}

		// AND SO IS A REMAINDER, for the same reason — and without it the
		// language's remainder facts (F6–F8, lang-facts.oro) were dead here:
		// seedFacts matched `(% a k)`, read the conclusion, found it outside the
		// fragment, and assumed nothing. So `(< (% h k) k)`, which is F6's upper
		// half, could not discharge a precondition — Div64's `hi < y`, with the
		// high word reduced mod y, was noted "propagated, not proven" and emitted
		// (u128-2026-09-23).
		case isOp(op.Name, "rem") && len(args) == 2 && positiveLit(args[1]) > 0:
			if a, ok := asLinearIn(pure, args[0]); ok {
				return variable(quotVar("rem", a, positiveLit(args[1]))), true
			}
			// A DIVIDEND OUTSIDE THE FRAGMENT is an atom, and its remainder by a
			// literal k still lies in (−k, k), F6–F8's law for every integer: a
			// hex digit `(h >> 4k) % 16` is bounded though its shift is not
			// (examples/hash).
			return variable(quotVar("rem", variable(appVar(args[0])), positiveLit(args[1]))), true

		// THE LANGUAGE'S `&` IS AN ATOM (ADR 0082), so F9's mask facts
		// (lang-facts.oro) can conclude about it: `(crc ⊕ b) & 255` is an index
		// in [0, 255]. Without it the facts' conclusions were outside the
		// fragment, and assumed nothing (examples/hash/crc32).
		// `|` and `⊕` likewise, for F13's sign (popcount's m ⊕ t).
		case (op.Name == "&" || op.Name == "|" || op.Name == "⊕") && len(args) == 2:
			return variable(appVar(t)), true
		}
		// AN APPLICATION IN Σ IS AN ATOM — a pure host call, so its contract can
		// be a fact about it (theories.md §7.9) rather than an opaque string that
		// discharges only an identical one.
		if pure != nil && pure(op.Name) {
			return variable(appVar(t)), true
		}
		// A TABLE'S READ IS AN ATOM too (refinements.md §5e): the value of an
		// immutable table at a point, named by the table and the index's linear
		// form, so two spellings of one index (`(+ (* 2 u) 1)` and `(+ 1 (* 2 u))`)
		// are one atom and a guard on a read is a linear fact. A name denotes one
		// value wherever the facts reach (ADR 0036), and a buffer's next version
		// is another name, so the atom is a function of the name and the index.
		if pure != nil && len(args) == 1 && pure(readQuery+op.Name) {
			if idx, ok := asLinearIn(pure, args[0]); ok {
				return variable(readVar(op.Name, idx)), true
			}
		}
	}
	return nil, false
}

// readQuery asks an atom signature whether a name is a table's (pureAtoms).
const readQuery = "#read:"

// readVar names the read of table t at the index whose linear form is idx.
func readVar(t string, idx *linear) string {
	if plantReadKeyFault {
		return "read(" + t + ")"
	}
	return "read(" + t + ", " + idx.String() + ")"
}

// plantReadKeyFault is a planted fault for TestRecordFacts: a read keyed by its
// table alone, so every read of one table would be one atom.
var plantReadKeyFault = false

// isLenOp recognises every spelling of "how long is this".
//
// It was `alen` and `slen` only — the names the RETIRED portable layer used —
// so tables.md's structural `len`, which is what every program written since
// has said, was opaque to the whole refinement and interval layer. A guard of
// `(go.>= i (len src))` therefore bounded nothing, and a `where` on `(len src)`
// propagated nothing.
//
// Found while re-measuring after the fixpoint fix: `-assume`, which bounds
// lengths directly, took the JSON tokeniser to 100%, and a real declared bound
// on `(len src)` only reached 46.7% (fixpoint-2026-08-27 §5).
func isLenOp(name string) bool {
	return isOp(name, "alen") || isOp(name, "slen") ||
		name == "len" || strings.HasSuffix(name, ".len")
}

// quotVar names a quotient or a remainder by a positive literal k opaquely, keyed
// by WHAT IT DENOTES: the operation, the dividend's linear form and k. Two
// spellings of one quantity must key alike or nothing composes, and a quotient
// has more spellings than one since the unsigned word (wordsel.go): the goal
// says `(u64% h (u64-of k))` where the fact instantiated on it says
// `(% h (u64-of k))`, and keyed by printed term those were two unknowns. Keying
// by the linear form also makes `(/ (+ i 1) 2)` and `(/ (+ 1 i) 2)` one.
func quotVar(kind string, a *linear, k int64) string {
	return fmt.Sprintf("%s(%s, %d)", kind, a, k)
}

// positiveLit is t's value when t is a positive literal, seen through the
// word conversions, which are the identity on the values they convert; 0
// otherwise.
func positiveLit(t *core.Term) int64 {
	for t.Kind == core.KApp && len(t.Args()) == 1 && t.Op().Kind == core.KName &&
		(t.Op().Name == "u64-of" || t.Op().Name == "int-of-u64") {
		t = t.Args()[0]
	}
	if t.Kind == core.KInt && t.Int > 0 {
		return t.Int
	}
	return 0
}

// lengthVar names a length term opaquely. Two occurrences of `(alen a)` must
// produce the same variable or nothing is provable.
func lengthVar(op string, arg *core.Term) string {
	// NORMALISED, so `alen(a)` and `len(a)` are the same variable. Two
	// spellings of one quantity must key alike or nothing composes.
	return "len(" + lengthSubject(arg).String() + ")"
}

// lengthSubject is the table whose length t has, by two laws: a store keeps a
// table's length, len ∘ set = len ∘ π₁ (tables.md, `set`'s postcondition), and a
// function commutes with a conditional, len(if c a b) = if c len(a) len(b), which
// is len(a) when the two agree; a claim or a mark is the identity on its value.
// So `len(if t > 0 { set(b, 0, v) } else { b })` is len(b): a program's guarded
// store before a read, whose law names its buffer argument, kept the buffer's
// length unknown (examples/os/wc.oro).
func lengthSubject(t *core.Term) *core.Term {
	for {
		if v, ok := transparent(t); ok {
			t = v
			continue
		}
		if t.Kind == core.KApp && len(t.Kids) == 4 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "set" {
			t = t.Kids[1] // (set b i v): b's length
			continue
		}
		if t.Kind == core.KApp && len(t.Kids) == 4 && t.Kids[0].Kind == core.KName && t.Kids[0].Name == "if" {
			if a, b := lengthSubject(t.Kids[2]), lengthSubject(t.Kids[3]); a.String() == b.String() {
				return a
			}
		}
		return t
	}
}

// isOp matches a qualified primitive name by its last segment, so `num/int.add`
// and a target that declares `add` unqualified are both recognised.
// opAlias maps a host's own operator spelling to the fragment's name for it.
//
// The decidable fragment was keyed to the portable layer — `int.le`, `logic.and`
// — so a target declaring Go's own `<=` and `&&` degraded every refinement to an
// opaque atom. The fragment is about the OPERATION, not about who named it.
var opAlias = map[string]string{
	"+": "add", "-": "sub", "*": "mul",
	// Division and remainder, in every spelling four hosts use. Their absence
	// here meant `go./` was not recognised as division AT ALL — so the digit
	// loop, exponentiation by squaring and every other geometric descent looked
	// like an unknown operation. Found by growing the corpus.
	"/": "div", "%": "rem", "idiv": "div", "irem": "rem",
	// x86 spells multiplication `imul`, and its absence here is the same bug
	// the division line above records: the sieve's `(setl (imul i i) n)` guard
	// was an OPAQUE ATOM, so the `x <= x*x` rule could not fire and a windows
	// program could not prove the index its own guard bounds. Found the moment
	// indexing became application on this target.
	"imul": "mul",
	// A LENGTH, in every spelling a target uses for one. Without this the
	// fragment knew `alen` — the retired portable layer's name — and nothing
	// else, so `(where (== (go.len p) (go.len q)))` became an opaque atom and
	// the gauntlet's oldest refinement stopped discharging the moment `dot`
	// moved to a native target. Found by moving it.
	"len": "alen", "strlen": "slen",
	"<": "lt", "<=": "le", ">": "gt", ">=": "ge", "==": "eq",
	// `=` is the LANGUAGE's equality, which every target now has injected
	// (docs/spec/match.md §6). Sums are what surfaced its absence here: an
	// error check is `(if (= b 0) (err …) (ok …))`, so the fact the else-branch
	// needs — `b != 0` — comes from negating the language's `=` and nothing
	// else. Without this line the division inside the ok-branch could not be
	// discharged even though the guard above it says exactly what is required.
	"=":   "eq",
	"===": "eq", "sete": "eq",
	"&&": "and", "||": "or", "!": "not",
	"!=": "ne", "ne": "ne", "setne": "ne", "!==": "ne",
	// x86's ORDERING comparisons, which were missing entirely. Only `sete` and
	// `setne` were here, and nothing noticed because this target's own indexing
	// — `x64.mov` — declares no bounds precondition, so no obligation had ever
	// needed to read an x86 guard. Making indexing APPLICATION generates the
	// obligation structurally, and then a windows program could not prove a
	// single one of its own indices.
	//
	// The SIGNED forms only. `setb`, `setbe`, `seta` and `setae` are unsigned
	// comparisons, which are a different relation on a signed value, and
	// mapping them here would let the fragment prove something false.
	"setl": "lt", "setle": "le", "setg": "gt", "setge": "ge",
	// LLVM's: `sdiv` and `srem` truncate as ℤ's `/` and `%` do (integers.md
	// §3), and `icmp`'s SIGNED predicates are the order; `ult` and kin are not
	// here, for the reason `setb` is not.
	"sdiv": "div", "srem": "rem", "slt": "lt", "sle": "le", "sgt": "gt", "sge": "ge",
	// The strict branchless connectives a target may declare under its own
	// name (ADR 0017 kept `x64.andb` for the Ada reason). As a PRECONDITION
	// they are conjunction and disjunction like any other, and a `where`
	// written with them should not degrade to an opaque atom.
	"andb": "and", "orb": "or", "notb": "not",
	"f<": "flt", "f<=": "fle", "f>": "fgt", "f>=": "fge",
	// THE UNSIGNED WORD'S OPERATIONS ARE THE LANGUAGE'S (wordsel.go): each is
	// emitted only where its result — or, for order and division, both of its
	// operands — is proven in U, and there it computes the integer itself. The
	// fragment is over ℤ, so reading them as +, −, ·, /, % and the comparisons
	// is exact, not an approximation. The two conversions are the identity on
	// the values they see, and asLinearIn reads them so.
	"u64+": "add", "u64-": "sub", "u64*": "mul", "u64/": "div", "u64%": "rem",
	"u64<": "lt", "u64<=": "le", "u64>": "gt", "u64>=": "ge", "u64=": "eq",
}

func isOp(name, want string) bool {
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[i+1:]
	}
	if a, ok := opAlias[name]; ok {
		name = a
	}
	return name == want
}

// obligation turns a boolean term into goals of the form `e <= 0`, or reports
// that it is outside the fragment and must be treated as an opaque atom.
func obligation(t *core.Term) ([]*linear, bool) { return obligationIn(nil, t) }

func obligationIn(pure atoms, t *core.Term) ([]*linear, bool) {
	gs, ok := obligationIn0(pure, t)
	for _, g := range gs {
		if g != nil && g.bad {
			return nil, false
		}
	}
	return gs, ok
}

func obligationIn0(pure atoms, t *core.Term) ([]*linear, bool) {
	if t.Kind != core.KApp || t.Op().Kind != core.KName {
		return nil, false
	}
	op := t.Op().Name
	args := t.Args()

	// Conjunction, in both spellings it can arrive in.
	//
	// A target that declares the host's own `&&` gives `(&& a b)`. The
	// language's `and` is sugar for a conditional (ADR 0017), so it arrives as
	// `(if a b false)` — and the fragment has to see through the desugaring or
	// a refinement written with `and` silently degrades to an opaque atom.
	//
	// Only conjunction needs this. `(if a true b)` is a DISJUNCTION and
	// `(if a false true)` a negation, and neither is in a fragment that is
	// conjunctions of linear inequalities — which is the same wall `d ≠ 0`
	// hits (assessment-2026-08-19 §3.2).
	conj := isOp(op, "and") && len(args) == 2
	if !conj && isOp(op, "if") && len(args) == 3 &&
		args[2].Kind == core.KBool && !args[2].IsTrue() {
		conj = true
		args = args[:2]
	}
	if conj {
		a, ok1 := obligationIn(pure, args[0])
		b, ok2 := obligationIn(pure, args[1])
		if ok1 && ok2 {
			return append(a, b...), true
		}
		return nil, false
	}
	if len(args) != 2 {
		return nil, false
	}
	l, ok1 := asLinearIn(pure, args[0])
	r, ok2 := asLinearIn(pure, args[1])
	if !ok1 || !ok2 {
		return nil, false
	}
	// Integers, so strict `<` is `<= -1`.
	switch {
	case isOp(op, "lt"): // l < r   ⟶  l - r + 1 <= 0
		return []*linear{l.addScaled(r, -1).addScaled(constant(1), 1)}, true
	case isOp(op, "le"): // l <= r  ⟶  l - r <= 0
		return []*linear{l.addScaled(r, -1)}, true
	case isOp(op, "gt"): // l > r   ⟶  r - l + 1 <= 0
		return []*linear{r.addScaled(l, -1).addScaled(constant(1), 1)}, true
	case isOp(op, "ge"): // l >= r  ⟶  r - l <= 0
		return []*linear{r.addScaled(l, -1)}, true
	case isOp(op, "eq"): // both directions
		return []*linear{l.addScaled(r, -1), r.addScaled(l, -1)}, true
	}
	return nil, false
}

// claimAtom names a claim (the S e) whose e is no linear term, as the atom
// the linear fragment reasons about.
func claimAtom(t *core.Term) string { return "the" + t.String() }

// PlantClaimOpaque reads a claim whose value is no linear term as nothing,
// as before: `0 <= the(Nat, m * m)` then does not follow
// (TestAClaimIsInItsSet).
var PlantClaimOpaque bool

// PlantSquareOpaque keeps a square outside the fragment, so F12 concludes
// nothing: TestASquareIsAtLeastItsRoot must catch it.
var PlantSquareOpaque bool
