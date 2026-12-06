package ir

import (
	"strings"

	"oroboros/core"
	"oroboros/emit"
)

// A PROGRAM'S DEFINITIONS KEPT AS FUNCTIONS (ADR 0113, ADR 0102's P8).
//
// Keeping a definition is an extension by definitions, so no answer changes
// (Theorem 1), and a definition is kept only where its contract proves it, so
// no verdict does (P4): one its contract cannot prove, or whose call a program
// cannot make, is inlined, which is how every definition was compiled before.
// What keeping buys is Proposition A's and B's: inlined, a sequence of calls
// nests each continuation at the previous body's tails, so depth adds, and a
// sum's consumer is copied into every constructor site; kept, depth takes a
// maximum and the consumer is written once (p8-research.md §2).
//
// K is the compiler's, per program and target: the source names nothing.

// KeptCount is a kept definition's decision: its operations and loops,
// proven once for the program (ADR 0113), so a driver reports them once, as
// it reports an entry's, and a count of the program's proofs keeps them.
type KeptCount struct {
	Name string
	*Legality
}

// PlantKeptNumeralAsTable registers a kept definition's numeral result by its
// carrier, as before keptnum-2026-11-22: big-bits with unknown inputs must fail
// W5 on windows.
var PlantKeptNumeralAsTable bool

// keptNumeral says a call is of a kept definition whose result is a numeral.
func keptNumeral(tg *emit.Target, name string) bool {
	p, ok := tg.Prims[name]
	if !ok || !p.Program || strings.HasPrefix(name, natPrefix) {
		return false
	}
	if p.Result == core.BigType {
		return true
	}
	for _, r := range p.Results {
		if r == core.BigType {
			return true
		}
	}
	return false
}
