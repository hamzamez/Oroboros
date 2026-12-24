package emit

import "github.com/hamzamez/oroboros/core"

// AddressWithin is Address(N) ⊆ Address(M), which is M ⊆ N (spec/processes.md §2): who takes all of N takes all of M.
func (tg *Target) AddressWithin(got, want string) bool {
	n, ok := core.AddressOf(got)
	m, too := core.AddressOf(want)
	if !ok || !too {
		return false
	}
	if n == m || m == core.EmptyType || tg.AddressWithin(m, n) {
		return true
	}
	if PlantAddressCovariant {
		n, m = m, n
	}
	lo, hi, ranged := core.RangeEnds(n)
	l, h, too := core.RangeEnds(m)
	if ranged && too {
		return (lo == nil || l != nil && lo.Cmp(l) <= 0) && (hi == nil || h != nil && h.Cmp(hi) <= 0)
	}
	return ranged && !too && m == "int" && lo == nil && hi == nil || too && n == "int" || tg.Subsumes(m, n)
}

// PlantAddressCovariant gives an address where more is sent than its process takes (TestAnAddressIsContravariant).
var PlantAddressCovariant bool

// ProcessKind is the kind of a process's operation, `#receive:M` and the others (eval/process.go): a call no host has, which the cut takes away before a printer.
const ProcessKind = "process"
