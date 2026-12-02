package core

import (
	"fmt"
	"sort"
)

// A PROGRAM HAS NO ADDRESSES (ADR 0084 item 3: no load or store without a view, and the only trusted code is a
// host declaration). `ptr` is the LLVM layer's set of addresses, and an operation over it has a domain no header
// states: which addresses are mapped, whose they are, how long. A target's own definitions are over it, the
// allocator's among them, and are the declarations' trust. A program's name of one is a claim nobody checks:
// `HeapFree` of a block twice corrupted the heap, and `inttoptr 1234567` was a String (finding 213). So the set
// is abstract outside the target's layers: a definition there, a library fragment's included, names no operation
// with an address among its parameters or results, and its header has no set of them. Whoever has no operation of
// a set has no value of it. An optional pointer, `Option(ptr)`, is a parameter's still (item 9, P2): 'none is its
// NULL, and nothing gives a program a 'some.

// Addresses says which operation of a target has an address in its header.
type Addresses interface {
	// Address is where q's header has one, "parameter p" or "result", or "".
	Address(q string) string
}

// PlantAddressesNamed lets a program name an operation over addresses, as before ADR 0084's item 3 was enforced
// (TestAProgramHasNoAddresses). The tests of the allocator's own terms name them under it.
var PlantAddressesNamed bool

// PlantAddressSetFree lets a program's header have the set of addresses.
var PlantAddressSetFree bool

// PlantFragmentIsTarget trusts a library's `provides` fragment as the target's own definitions are.
var PlantFragmentIsTarget bool

// noAddresses refuses an untrusted definition of p, or an entry term, that has an address.
func noAddresses(p *Program, terms []*Term, trusted map[string]bool, th TargetTheory) error {
	at, ok := th.(Addresses)
	if !ok {
		return nil
	}
	for _, q := range p.Order {
		if trusted[q] {
			continue
		}
		if err := addressIn(p.Defs[q], at); err != nil {
			return fmt.Errorf("%s: %w", ShowName(q), err)
		}
	}
	for _, t := range terms {
		if err := addressIn(t, at); err != nil {
			return err
		}
	}
	if PlantAddressSetFree {
		return nil
	}
	var qs []string
	for q := range p.Sigs {
		if !trusted[q] {
			qs = append(qs, q)
		}
	}
	sort.Strings(qs)
	for _, q := range qs {
		sig := p.Sigs[q]
		if sig == nil {
			continue
		}
		has := HasAddress(sig.Result, false)
		for _, r := range sig.Results {
			has = has || HasAddress(r, false)
		}
		for _, sp := range sig.Params {
			has = has || HasAddress(sp.Type, true)
		}
		if has {
			return fmt.Errorf("%s: its header has %s, the set of addresses, and a program has none "+
				"(ADR 0084): no call gives it one and no call takes one", ShowName(q), ShowSet("ptr"))
		}
	}
	return nil
}

func addressIn(t *Term, at Addresses) error {
	if t == nil {
		return nil
	}
	if t.Kind == KName && !PlantAddressesNamed {
		if where := at.Address(t.Name); where != "" {
			return fmt.Errorf("%s has an address (ptr) as its %s, and a program has none (ADR 0084: no load or "+
				"store without a view). Memory here is a table: lend a buffer `b` or a segment `b[lo:hi]`. A pointer "+
				"the host does not need is 'none. The address of memory the host keeps is the target's to handle, "+
				"by a declaration", ShowName(t.Name), where)
		}
	}
	for _, k := range t.Kids {
		if err := addressIn(k, at); err != nil {
			return err
		}
	}
	return nil
}

// HasAddress says the set ty has addresses in it; an optional one at a parameter is no address (P2).
func HasAddress(ty string, param bool) bool {
	if param && OptionElem(ty) == "ptr" {
		return false
	}
	return HasWord(ty, "ptr")
}

// HasWord says the set ty, as the loader spells it, names w.
func HasWord(ty, w string) bool {
	word := func(c byte) bool {
		return c == '_' || c == '-' || c == '.' || c == '/' || c == '#' || c == '*' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	for i := 0; i+len(w) <= len(ty); i++ {
		if ty[i:i+len(w)] == w && (i == 0 || !word(ty[i-1])) && (i+len(w) == len(ty) || !word(ty[i+len(w)])) {
			return true
		}
	}
	return false
}
