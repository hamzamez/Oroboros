package emit

import (
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// THE HOST'S DOUBLE IS A SET OF ITS OWN (ADR 0086, numbers.md §6.3): `go.float64`, `js.number` and `java.double` hold NaN, ±∞ and two zeros beside F64's values, so F64 ⊆ it, an
// axiom of the target's file, and the way back is a decode that may fail, `num.of_double`. It is held as F64 is, so to give a number where the host's is wanted is the identity.
//
// IsHostDouble says that ty is that set: another than F64, above it, and spelled alike.
func (tg *Target) IsHostDouble(ty string) bool {
	if ty == "" || ty == core.F64Name || tg.Types[ty] == "" || tg.Types[ty] != tg.Types[core.F64Name] {
		return false
	}
	for _, i := range tg.Implements[core.F64Name] {
		if i == ty {
			return true
		}
	}
	return false
}

// OwedAt is the format a number must lie in to be given where ty is wanted, the host's set of a narrower type's values: C's `float`, every element of binary32 (ADR 0291). It is "" of any other set: a double is given to the host's double as it is.
func (tg *Target) OwedAt(ty string) string {
	h := tg.Memory[ty]
	if h == "" || core.IsF64Set(ty) || PlantFloatUnowed {
		return ""
	}
	for k, m := range tg.Memory {
		if m == h && core.IsF64Set(k) {
			return k
		}
	}
	return ""
}

// PlantFloatUnowed gives any double where a C `float` is wanted, rounded in silence (TestACFunctionTakesAFloat).
var PlantFloatUnowed bool

// isDouble says that ty is one of the host's floating sets, the double's or a narrower one's.
func (tg *Target) isDouble(ty string) bool {
	return tg.IsHostDouble(ty) && !PlantCellOfADoubleUntyped
}

// PlantCellOfADoubleUntyped takes C's `float` for an interface, since F64 is below it, so the cell a call writes one in has no type (TestACFunctionTakesAFloat).
var PlantCellOfADoubleUntyped bool

// ELEMENTS OF A FORMAT IN A TABLE (ADR 0291 item 5). ρ is by place, as an integer's is: an element of F is held in a table in what the target's `repr F host "H"` says, and in a double everywhere else. The step between the two is exact both ways, ι : F ↪ F64 and its
// inverse on F, so it is one only where every element is proven to lie in F, which whoever chooses the width owes.
//
// FloatIn is the narrowest format the target states a memory for that holds every number of the set ty, by its canonical type, and the bytes an element takes; "" and 0 where a double does.
//
// C's OWN SET IS HELD SO TOO (ADR 0322), `llvm.float` in a float: what is in a table of it are that type's values, each its own rounding, NaN and the infinities with them, and it stays that set, no set of numbers.
func (tg *Target) FloatIn(ty string) (set string, bytes int) {
	if w := floatBytes[tg.Memory[ty]]; w > 0 && tg.IsHostDouble(ty) && !PlantFloatTableWide && !PlantHostFloatWide {
		return ty, w
	}
	g, ok := core.FloatGrid(ty)
	if !ok || g == core.GridF64 || PlantFloatTableWide {
		return "", 0
	}
	for k, h := range tg.Memory {
		w := floatBytes[h]
		in, ok := core.FloatGrid(k)
		if !ok || w == 0 || g.P > in.P || g.Emin-g.P < in.Emin-in.P || g.Emax > in.Emax {
			continue
		}
		if t := core.FloatType(in, nil, nil); set == "" || w < bytes || w == bytes && t < set {
			set, bytes = t, w
		}
	}
	return set, bytes
}

// floatBytes is the size of each of LLVM's formats narrower than a double's.
var floatBytes = map[string]int{"half": 2, "bfloat": 2, "float": 4}

// PlantHostFloatWide holds a table of C's own floats in a double an element, as before, and C reads the halves of doubles (TestATableIsCsArray).
var PlantHostFloatWide bool

// PlantFloatTableWide holds a table of C's `float` in a double an element, as before (TestATableOfFloatsIsHeldInFloats).
var PlantFloatTableWide bool

// FloatTable is a table's type with its elements in the memory of their format, `array float 24 -126 127`, or "" where they are no such numbers.
func (tg *Target) FloatTable(ty string) string {
	for _, prefix := range []string{"array ", "buffer "} {
		if e, ok := strings.CutPrefix(ty, prefix); ok {
			if set, w := tg.FloatIn(e); w > 0 {
				return prefix + set
			}
		}
	}
	return ""
}
