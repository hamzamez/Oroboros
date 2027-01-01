package emit

import (
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// AN OBSERVER is a host call that may READ a live buffer at a table parameter,
// for the length of the call, without consuming it (ADR 0069).
//
// THE ALGEBRA. ADR 0020 gave the program's own buffers Wadler's `let!` (1990)
// and Odersky's observers (1992): `(b i)` reads a buffer without consuming it,
// and that needs no calculus here because an observation produces a scalar or a
// frozen array, so it cannot ALIAS the buffer. A host call is the same
// observation when two things hold of its declaration:
//
//   - it is PURE: it writes nothing (effects.md §1), so it cannot write the
//     buffer, which host-buffers.md §4 types as aspect 3, "a read of B that does
//     not consume it";
//   - every result is a SCALAR (an integer, a boolean, a float, the unit): a
//     value with no extent, so it cannot share the buffer's (borrow-research.md
//     §3); or A TEXT OF A HOST WHOSE STRINGS ARE VALUES (byhour-2026-12-20), Go's and
//     JavaScript's `string` and the JVM's `String`, which no program can change, so
//     one made of a buffer's bytes is a copy of them. A declaration with a table or a host-object result may alias its
//     argument, host-buffers.md's aspect 2 (`bytes.TrimSpace`), and an aspect-2
//     parameter is "never B".
//
// Then the call's value is the same whether the argument is the live buffer or
// a frozen copy of it taken at the call (Theorem L, borrow-research.md, with the
// epoch the call itself: the call is pure, so nothing writes the buffer while it
// runs, and its result holds no part of it after it returns). So the observer is
// DERIVED from the declaration, never declared: nothing new is claimed about the
// host. A write-borrow (`linear`), a consume-and-return (`strconv.AppendInt`,
// G7) and an impure call keep their rules exactly: none of them is pure with
// scalar results.
func (tg *Target) Observer(p Prim) bool {
	// ι, ASCII'S INCLUSION (ADR 0095), IS ONE BY ITS MEANING: ι(b[lo, lo+n)) is
	// the element of Σ* those bytes spell at the call, a value, so its result
	// holds no part of the buffer whatever realizes it. Each realization copies
	// (strings.md §10), and the differential checks that it does. The name, not
	// the host's declaration, carries the claim, so no other string result
	// becomes an observer.
	//
	// utf8_valid, the predicate of V, answers a truth value, and where a target realizes it by a term of its own (LLVM's lang.v_accepts) no host form says so: on windows a live buffer asked
	// whether it is UTF-8 was handed on (winthree-2026-12-24).
	if (p.Name == "ascii" || p.Name == "utf8-valid") && p.Pure && !PlantObserverFault {
		return true
	}
	if !p.Pure || p.Kind != "expr" || p.Form == "" {
		return false
	}
	table := false
	for _, a := range p.Args {
		table = table || strings.HasPrefix(a, "array ")
	}
	if !table {
		return false
	}
	results := p.Results
	if len(results) == 0 {
		results = []string{p.Result}
	}
	for _, r := range results {
		if !tg.scalar(r) && (!tg.text(r) || PlantATextIsAView) {
			return false
		}
	}
	return true
}

// scalar reports a type whose values have no extent: the integer sort in any
// realization, the booleans, the floats and the unit.
func (tg *Target) scalar(ty string) bool {
	switch tg.ValueType(ty) {
	case "int", core.U64Type, core.BigType, "bool", "f64", core.UnitType:
		return true
	}
	return false
}

// PlantATextIsAView takes a host's text for a part of the table it was made of, as before: string(b[lo:hi]) is then made of a
// copy of the part (TestATextOfAPartIsOfThePart).
var PlantATextIsAView bool

// text reports a type that is a host's string where that is a value of the host's, by the host's name for it. A pointer to bytes, as
// the LLVM layer's, is none.
func (tg *Target) text(ty string) bool {
	switch tg.Types[ty] {
	case "string", "String":
		return true
	}
	return false
}

// observes reports whether argument i of p is a table parameter p observes:
// where a live buffer may stand for a frozen array.
func (tg *Target) observes(p Prim, i int) bool {
	return Holds(p, i) && (tg.Observer(p) || p.givesBack(i))
}

// Holds says argument i of p is storage the program may own, a table or a map.
func Holds(p Prim, i int) bool {
	return i < len(p.Args) && (strings.HasPrefix(p.Args[i], "array ") || strings.HasPrefix(p.Args[i], "map ") && !PlantMapNotHandedOn)
}

// PlantMapNotHandedOn marks no map as handed on, as before (TestAHostsWalkGivesItsBufferBack).
var PlantMapNotHandedOn bool

// Observes is observes: the call reads the table at argument i and keeps no part of it, a pure observer's or one that gives
// it back (ADR 0069, 0191), so a live buffer there is the program's still after the call.
func (tg *Target) Observes(p Prim, i int) bool { return tg.observes(p, i) }

// givesBack reports that a call that is not pure is the triple {x ↦ v} f {x ↦ v} at
// parameter i, its claims `x' == x && x' ↦ _` (ADR 0191): it leaves the table as it
// was and keeps no part of it, so what the program owned it owns still, and a live
// buffer there is a read, as at a pure observer. The theorem is the frame rule's: the
// post holds x ↦ v, so no result and no state of the host's holds a part of x, and
// ADR 0069's premises (pure, every result a scalar) are one way to have it.
//
// A PURE call writes nothing (ADR 0010), so x' == x is its meaning, and the loader refuses the claim written out
// (unwritten.go): a pure declaration's `ensure x' ↦ _` is the whole triple. PlantPureNotUnwritten asks a pure one for the
// claim it may not write, so it never gives a table back (TestAPureCallThatKeepsNothingGivesItsTableBack).
func (p Prim) givesBack(i int) bool {
	return !p.Writes(i) && p.Left(i) == LeftBack && !PlantGivenBackConsumed
}

// PlantPureNotUnwritten reads a pure declaration's table as written unless it says otherwise, which it may not.
var PlantPureNotUnwritten bool

// PlantGivenBackConsumed takes a live buffer given to a call that gives it back as
// handed on, as before: a buffer is then written to a file once
// (TestACallThatGivesATableBackReadsIt).
var PlantGivenBackConsumed bool

// PlantObserverFault takes ι's observer away: a second ι of one live buffer is
// then refused as a use after the buffer was handed on.
var PlantObserverFault = false
