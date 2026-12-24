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

// Message is how a set's elements are held as messages: the constructors of a variant, each its number in the set and which of the call's parts are its payload's, or one of no number, all of whose parts are its own. The first part of
// a variant's is its number.
type Message struct {
	Of    string
	Parts int
	Ctors []Ctor
}

// Ctor is one: Key names it in the whole program, since an address is given where fewer messages are sent (contravariance), and who sends and who takes read it alike.
type Ctor struct {
	Key  string
	Tag  int64 // −1 for the one of a set that is no variant
	Took []int
}
