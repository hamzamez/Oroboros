package emit

import "github.com/hamzamez/oroboros/core"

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

// HostDouble is the host's double where the target declares one, or "".
func (tg *Target) HostDouble() string {
	for _, i := range tg.Implements[core.F64Name] {
		if tg.IsHostDouble(i) && tg.Memory[i] == "" {
			return i
		}
	}
	return ""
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
	return tg.IsHostDouble(ty) || tg.Memory[ty] != "" && !PlantCellOfADoubleUntyped
}

// PlantCellOfADoubleUntyped takes C's `float` for an interface, since F64 is below it, so the cell a call writes one in has no type (TestACFunctionTakesAFloat).
var PlantCellOfADoubleUntyped bool
