package emit

import (
	"fmt"
	"math"
	"math/big"
	"strings"

	"oroboros/core"
)

// The type checker, specified in docs/spec/types.md.
//
// It runs on the RESIDUAL, before emission. That is the cheap place: reduction
// has already specialised every generic definition and every backend refuses an
// escaping closure, so the term is monomorphic, first-order and closed. No type
// schemes, no generalisation, no unification beyond the trivial.
//
// It is not a backend. `targets/js.oro` declares argument types it never uses,
// and said why: "they document the primitive and a future checker could use
// them regardless of target". That is what lets one checker serve three targets
// — including the one that would otherwise catch nothing at all, and which today
// compiles `(f64.add "hello" 1.0)` into a program that prints `hello1`.

type checker struct {
	tails []*productTails // the producers being walked (componentTypes); nil for a walk that is none of their tails
	tgt   *Target
	types map[string]string // name -> the type demanded of it
	// widened is set when an `again` passed a value larger than its loop
	// variable's type, which then takes the join (iterate).
	widened bool
	// nums, when not nil, collects every name a binder or a demand gives sort N
	// (NumNames): the names the refinement layer's ℤ must not reason about.
	nums map[string]bool
	// maybe caches maybeNum on an application, so the test is linear in the
	// term however deep its arithmetic nests.
	maybe map[*core.Term]bool
	// cbuf, when not nil, collects each call of a C declaration whose C-string
	// argument is a byte table, by the arguments' mask, keyed by the call's head:
	// opening a binder copies the applications under it and keeps each name's
	// node, so the head is what the residual and the walk share (CStringBuffers,
	// ADR 0168)
	cbuf map[*core.Term]uint
}

// bottom is the type of a binder no tail gives a value: a component every tail
// fills with the unconstrained value (or leaves by a crash or a back edge).
// It agrees with every demand and learns nothing, so a conditional's other
// branch types it, as abandon's 0 is typed. A name the checker knows nothing of
// is another thing: a parameter, whose demand is its type.
const bottom = "#0"

// agree is the whole of conflict detection: two different CONCRETE demands on
// the same thing. Unknown agrees with everything, and `any` demands nothing.
func (c *checker) agree(what, got, want string) error {
	if compatible(c.tgt, got, want) {
		return nil
	}
	// THE ORDER OF THE NUMBERS (ADR 0086, numbers.md §1), in the direction a
	// value flows: an integer goes where a number of N is wanted (ℤ ≤ N), and
	// a number of N where the host's double is, which the IR's typing decides
	// (only it tells a numeral, which a double may hold, from a decimal, which
	// none does). Here and not in `compatible`, which is symmetric and which W5
	// reads.
	gv, wv := c.tgt.ValueType(got), c.tgt.ValueType(want)
	if (wv == core.NumType && (gv == "int" || gv == "f64" || numeric(c.tgt, got))) || (gv == core.NumType && wv == "f64") {
		return nil
	}
	// AND A DECLARED SUBSUMPTION EDGE, which is the ONE direction `compatible`
	// cannot have: it is symmetric, and `*os.File` goes where an `io.Reader` is
	// wanted while the reverse is false. `agree` is where the direction exists
	// -- `got` flows into `want` -- so this is the only site that can ask.
	//
	// The coercion is the host's and its denotation is the identity, so nothing
	// downstream of here learns that it happened (docs/interfaces.md 3).
	// ONE HOST TYPE, TWO KEYS. A type is owned by its module now, so a hand file
	// and a generated one may name the same host type differently; what they
	// realize is what they mean (Target.SameHostType).
	if c.tgt.SameHostType(c.tgt.ValueType(got), c.tgt.ValueType(want)) {
		return nil
	}
	if c.tgt.Subsumes(c.tgt.ValueType(got), c.tgt.ValueType(want)) {
		return nil
	}
	// A TABLE OF INTEGERS GOES WHERE A TABLE OF INTEGERS IS WANTED: a table's
	// set is the formula ∀k : t(k) ∈ A (ADR 0170), so Array(A) ⊆ Array(B) iff
	// A ⊆ B, an element claim the call owes and the IR decides, not a sort
	// question; the storage is the class's, Theorem D′'s (a string's bytes,
	// Array(0..255), at order.compare's Array(Int), ADR 0187)
	if ge, we := core.ArrayElem(got), core.ArrayElem(want); ge != "" && we != "" && !strings.HasPrefix(got, "buffer ") &&
		isIntSort(c.tgt, ge) && isIntSort(c.tgt, we) && c.elemWithin(ge, we) && !PlantTableInvariant {
		return nil
	}
	// THE INTEGER SORT IS ℤ (ADR 0033). The signed word and the unsigned one are
	// two realizations of integers, and which one a value is held in is a
	// representation, chosen on the IR by ρ of its interval; that a value lies
	// in U where U is declared, or in S where `int` is, is an obligation the
	// IR's facts discharge or refuse (ir.SelectWords). Here there are no facts,
	// only sorts, so the two agree.
	if isWordSort(c.tgt, got) && isWordSort(c.tgt, want) {
		return nil
	}
	// AND ABOVE THE WORD (ADR 0033, ir/big.go): that a value is held exactly is
	// a representation too, chosen on the IR by its fact, and a value held
	// exactly reaching a word position is refused there. Only the capability
	// is a fact about sorts: a target with no bignum cannot hold ℤ at all.
	if intSortsAgree(c.tgt, got, want) {
		return nil
	}
	// A RANGE WIDER THAN THE WORD gets its own message, because "but int is
	// required here" is true and explains nothing. This is the rung above the
	// host's word, and two different things can go wrong there.
	//
	// THE TARGET HAS NO BIGNUM. Then it is not the program that is wrong; it is
	// the capability model answering, exactly as JavaScript answers for the
	// CHECKED primitive it does not declare. Naming the target is the whole value
	// of the message.
	// A FINITE range is served by the fixed-limb rung on EVERY target, including
	// the one with no bignum — that is what the rung is for. ℤ needs the host's
	// own or, where the target declares the limb rung, K(ℕ*) (ADR 0099), so only
	// a target with neither is refused for its absence.
	if c.tgt.ValueType(want) == core.BigType && !c.tgt.HoldsZ() &&
		(core.UnboundedRange(want) || want == core.BigType) {
		return fmt.Errorf("%s needs arbitrary precision — %s is above the word of "+
			"target %s, %s — and the target declares none.\n"+
			"  Go has math/big, the JVM has BigInteger and V8 has BigInt, so those three "+
			"parasitize the host's own. A target without one needs a bignum WRITTEN, in "+
			"Oroboros, the way win/map is (ADR 0019, docs/unbounded-rung.md).",
			what, core.ShowSet(want), c.tgt.Name, c.tgt.Word)
	}
	// THE UNSIGNED WORD WHERE THE SIGNED ONE IS REQUIRED (ADR 0026 (10)). The
	// value is a machine word on this target — just the other one, and the two
	// agree only modulo 2^64, so the program has to say which integer it means.
	if c.tgt.ValueType(got) == core.U64Type && c.tgt.ValueType(want) == "int" {
		return fmt.Errorf("%s is %s, which is outside target %s's signed word [%d, %d] and inside "+
			"[0, 18446744073709551615], so it is held in the UNSIGNED word, not an `Int` (ADR 0026).\n"+
			"  The two realizations agree only modulo 2^64: +, − and · convert freely where the result "+
			"is proven in one of them, and nothing else does. Prove the value back inside the signed "+
			"word (narrow it, or divide it down), or declare the destination 0..2^64-1.",
			what, core.ShowSet(got), c.tgt.Name, c.tgt.Word.Lo, c.tgt.Word.Hi)
	}
	if openTable(got) {
		return fmt.Errorf("%s is a %s, but %s is required here", what, constructorWord(got), core.ShowSet(want))
	}
	return fmt.Errorf("%s is %s, but %s is required here", what, core.ShowSet(got), core.ShowSet(want))
}

// compatible treats `any` and the unknown type as agreeing with anything, which
// is the same rule the term checker uses.
//
// AND A RANGE IS AN INT. `(int LO HI)` says which values the thing can take, not
// which operations accept it — `core.ValueType` is that distinction and this is
// the second site to consult it. Without this, `(sig sq ((n (int 0 1000))) int)`
// parses and is then refused at every use of `n`: a legal program rejected by
// its own declaration, which is what ADR 0019 recorded as owed.
//
// Normalising HERE is what makes it complete. This is the only place two types
// are compared — `agree` is defined in terms of it — so there is no second site
// to forget, which is the failure mode three separate bugs in this repository
// have had (a `compatible` that existed and was not called).
//
// `core.ValueType` strips only a TOP-LEVEL range, and that is load-bearing
// rather than incidental: `array int 0 255` does not begin with `int ` and so
// passes through unchanged, which keeps `(array (int 0 255))` and `(array int)`
// distinct. A target that declares `[]byte` still refuses an `[]int` program.
func compatible(tg *Target, a, b string) bool {
	a, b = tg.ValueType(a), tg.ValueType(b)
	if a == "" || b == "" || a == "any" || b == "any" || a == b {
		return true
	}
	// A TABLE WHOSE ELEMENT IS OPEN agrees with its own constructor, element
	// by element, and with nothing else; a language table agrees with a host
	// type that realizes it (types.md §3.1, tabletype.go). The IR's types never
	// carry an open element, and W5 compares host types itself, so W5, which
	// reads this relation, is unchanged.
	if openTable(a) || openTable(b) {
		return tg.openAgrees(a, b)
	}
	return tg.realizesTable(a, b) || tg.realizesTable(b, a)
}

// intSortsAgree is the integer sort's agreement (ADR 0033): two integer types
// agree, since which realization holds a value is chosen on the IR, except
// where the target cannot hold the wanted one at all: ℤ on a target with no
// bignum, which is a capability and not a representation.
func intSortsAgree(tg *Target, got, want string) bool {
	return isIntSort(tg, got) && isIntSort(tg, want) &&
		!(tg.ValueType(want) == core.BigType && !tg.HoldsZ() &&
			(core.UnboundedRange(want) || want == core.BigType))
}

// isIntSort reports a type of the integer sort ℤ, in any realization: a word,
// or above it (ADR 0033).
func isIntSort(tg *Target, ty string) bool {
	return isWordSort(tg, ty) || (ty != "" && tg.ValueType(ty) == core.BigType)
}

// isWordSort reports an integer type realized at word width, in either
// realization: `int`, a range inside the signed word, or one in U.
func isWordSort(tg *Target, ty string) bool {
	switch tg.ValueType(ty) {
	case "int", core.U64Type:
		return ty != "" && ty != core.BigType
	}
	return false
}

// numeric reports a sort at or below N: ℤ (any integer sort), or N.
func numeric(tg *Target, ty string) bool {
	switch v := tg.ValueType(ty); {
	case ty == core.NumType || v == core.NumType || v == "int" || ty == "int":
		return true
	case v == core.U64Type || v == core.BigType:
		return true
	}
	_, _, ok := core.IntRangeBig(ty)
	return ok
}

// PlantTableInvariant refuses a table of narrower integers where a table of
// integers is wanted, as before ADR 0187 (TestUTF8IsAnIsomorphism).
var PlantTableInvariant bool

// elemWithin reports A ⊆ B for two tables' integer element sets, a table's
// element being stored in a word (integers.md §1a): `int` is the signed word S,
// U (`u64`) the unsigned one, a range its own ends. U is not inside S, so a
// K(ℕ*) numeral's digits are no table of `Int`.
func (c *checker) elemWithin(a, b string) bool {
	ends := func(t string) (*big.Int, *big.Int, bool) {
		if len(t) > 1 && t[0] == '?' {
			t = t[1:]
		}
		switch {
		case t == "int":
			return big.NewInt(c.tgt.Word.Lo), big.NewInt(c.tgt.Word.Hi), true
		case c.tgt.ValueType(t) == core.U64Type:
			return new(big.Int), new(big.Int).SetUint64(math.MaxUint64), true
		}
		if lo, hi, ok := core.IntRangeBig(t); ok && lo != nil && hi != nil {
			return lo, hi, true
		}
		return nil, nil, false
	}
	// ℤ IS ℤ: an entry point's `Array(Int)` is the host's integers of any size (ADR 0189
	// item 3), and a definition's takes any table of integers, an element held in a word
	// where the class holds it there, which Theorem D′ decides
	if core.UnboundedRange(a) && b == "int" {
		return true
	}
	alo, ahi, ok1 := ends(a)
	blo, bhi, ok2 := ends(b)
	return ok1 && ok2 && alo.Cmp(blo) >= 0 && ahi.Cmp(bhi) <= 0
}

// THE TYPES OF A PRODUCT'S COMPONENTS IN ONE WALK of the producer, each tail's components joined with the tails' before it. A
// projection walked for each component walks the producer m times, and n patterns one in another mⁿ times. It answers where the
// tails agree at once; where one does not, the projections say what is wrong.
type productTails struct {
	tys  []string
	seen int
	ok   bool
	// how many scopes the walk is inside of, whose value is frozen at its exit: a component there is a table, no buffer
	scopes int
}
