package core

import (
	"fmt"
)

// CELLS ARE TRANSLATED AWAY BEFORE REDUCTION (spec/local.md §3).
//
// A cell is a local variable read and written in program order. Its meaning is
// the state-passing translation, Moggi's state monad compiled into the pure
// core, which read operationally is SSA construction at the source. The state
// is THE TUPLE OF EVERY CELL IN SCOPE, x₁ … xₖ, and each term that mentions one
// becomes a term whose value is the flat tuple (its value, x₁' … xₖ'): a write
// rebinds its cell for the rest of the path, an `if` joins its branches'
// tuples, a loop carries the cells it touches as more loop variables, and an
// inner scope pushes its cell on entry and projects it off at its end.
//
// FLAT, because products are associative only up to isomorphism, A × (B × C) ≅
// A × B × C, and the language takes apart one level of a product where a loop
// or a scope yields one (ADR 0031's join point). Translating each cell on its
// own nested the pairs, ((v, b), a), and a component that is a product is not a
// value (local-2026-10-08). So the outermost scope translates every cell
// inside it at once, as SSA construction handles all a function's variables.
//
// The reducer's η and β take the tuples apart, so nothing below the loader
// learns cells exist, and a cell costs what a loop variable costs. It runs after
// `case`, `try` and `expect` expand (expandCase), because their implicit arms
// are terms too and must carry the cells.

// PlantModedLambdaWrites lets a λ write a state binder at a call of a definition
// with a mode (M4 off): the write is lost (TestAModeIsKept).
var PlantModedLambdaWrites bool

// cellTr translates the cells of one outermost scope.
type cellTr struct {
	xs     []string        // the cells in scope, outermost first
	n      int             // fresh names
	locals map[string]bool // names bound inside the scope to a non-function value
	decls  map[string]CellDecl
	// places are the state binders whose value is a buffer, in program order
	// (spec/local.md §2.1), and borrows the callees that borrow one.
	places map[string]bool
	maps   map[string]bool // the places whose value is a map
	// caps are the map places' capacities, the c of their `map(c)`: a map of
	// capacity c is in {m : len(m) <= c} (maps.md §6, hamza's B′), so each
	// insert into one is marked with that claim.
	caps    map[string]*Term
	borrows map[string]BorrowDecl
	// cbs are the host operations with a callback parameter, by qualified
	// name: each callback's argument index, and whether its host promises the
	// order of its calls (ADR 0143)
	cbs map[string][]CallbackArg
	// defs are the program's definitions, by qualified name: one applied to a
	// λ that mentions a cell is expanded before the translation (expandHigher)
	defs map[string]*Term
	// product: the definition's header declares a product result, so its
	// borrow scope hands back the factors flat (ADR 0112)
	product bool
}

func (c *cellTr) fresh() string {
	c.n++
	return fmt.Sprintf("#s%d", c.n)
}

func mentionsName(t *Term, x string) bool {
	if t == nil {
		return false
	}
	if t.Kind == KName {
		return t.Name == x
	}
	for _, k := range t.Kids {
		if mentionsName(k, x) {
			return true
		}
	}
	return false
}

// hasOwnAgain reports an `again` that belongs to the enclosing loop: not one
// under a nested loop, which jumps to that loop.
func hasOwnAgain(t *Term) bool {
	if t == nil {
		return false
	}
	if isAgain(t) {
		return true
	}
	if headIs(t, "loop") {
		return false
	}
	for _, k := range t.Kids {
		if hasOwnAgain(k) {
			return true
		}
	}
	return false
}

func headIs(t *Term, name string) bool {
	return t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName && t.Kids[0].Name == name
}

// ElimName marks a claim the translation makes and the reducer decides: in
// ((#elim op) λ), that op's value is data, so the application is an
// elimination that runs λ once, now (spec/local.md §3).
const ElimName = "#elim"

// apartSuffix marks a binder of an expanded definition, what a message shows being the name before it.
const apartSuffix = "#'"

// MapCapacityDef labels the obligation an insert into a map carries, its
// binder's claim |dom m| < c before the insert (maps.md §6).
const MapCapacityDef = "a map's capacity"

// CallbackArg is a host operation's callback parameter (ADR 0143): its
// argument's index, and whether its host promises the order of its calls, by
// `ordered` or by a count of at most one.
type CallbackArg struct {
	Index   int
	Ordered bool
	// Kept says the host keeps the function past the call (core/kept.go).
	Kept bool
}

// LendSuffix names a host operation's lending variant (emit/lend.go): the
// operation with one more argument, the buffer its λ writes, lent to the call.
const LendSuffix = "#lend"

// PlantBufferLendRefused lends no buffer to an ordered host's λ: the
// histogram through forEach is refused as a closure again
// (TestABufferWrittenInAnOrderedHost).
var PlantBufferLendRefused bool
