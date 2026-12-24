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
		if tg.IsHostDouble(i) {
			return i
		}
	}
	return ""
}
