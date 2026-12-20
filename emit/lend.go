package emit

import (
	"sort"
	"strings"

	"github.com/hamzamez/Oroboros/core"
)

// A BUFFER WRITTEN IN A λ UNDER AN ORDERED HOST (callbacks-buffer-research
// §3.3, step 4, T1-4). After the state translation S the λ is λ_S : B × A →
// B × R, the table threaded through it, and the host call is the left fold of
// λ_S over the host's sequence (Moggi's lift of a traversal), whose value is
// the last version and the host's result. So the call is a borrow, B ⊗ X →
// B ⊗ R, of a derived declaration F#lend: F's arguments and the buffer, its
// callback claim Q#lend taking the buffer after the claim's own parameters and
// handing it back before its result, its results the buffer's version, then
// F's. S threads it as any borrow (core/place.go), and the λ is a borrow scope
// over its last parameter (core/cell.go's callbackCells).
//
// The buffer is typed `any`: it is the λ's, never the host's, whose element
// representation a host's own buffer parameter would fix (W5). And b′ is the
// call's own result, not identified with b as an in-place write-borrow's is
// (InPlace): a host's writes are bounded by a constant, its declared set, and
// a λ's stores by a fixpoint the region's analysis computes, so the reads after
// the call need a value of their own (the note's §3.3, "why not the IR's
// write-borrow convention").

// LendSuffix names a declaration's lending variant.
const LendSuffix = "#lend"

// LentType is the lent buffer's type in a lending variant and its claim.
const LentType = "buffer any"

// lendVariants derives F#lend for each host operation with one callback
// parameter whose claim promises an order (ADR 0143: `ordered`, or a count of
// at most one), and its claim Q#lend. It runs before borrowForms and
// callbackForms, which hand the loader the variant's borrow and its callback.
func (tg *Target) lendVariants() error {
	if PlantNoLendVariant {
		return nil
	}
	var names []string
	for n, p := range tg.Prims.All() {
		// a raw call has its declaration's variant, over it (lendRetracted)
		if strings.Contains(n, "#") && (tg.retracted[n].shape == nil || PlantNoRetractedLend) {
			continue
		}
		k := 0
		for _, a := range p.Args {
			if strings.HasPrefix(a, CallbackPrefix) {
				k++
			}
		}
		if k == 1 {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		at := -1
		for i, a := range p.Args {
			if strings.HasPrefix(a, CallbackPrefix) {
				at = i
			}
		}
		q := strings.TrimPrefix(p.Args[at], CallbackPrefix)
		c, ok := tg.Callbacks[q]
		if !ok || !c.InOrder() || c.Lent || len(p.InPlace) > 0 || p.Retract != nil {
			continue
		}
		lq := q + LendSuffix
		lc := c
		lc.Params = append(append([]string(nil), c.Params...), "#lp")
		lc.Types = append(append([]string(nil), c.Types...), LentType)
		lc.Lent = true
		if c.Result == "" || c.Result == core.UnitType {
			lc.Result = LentType
		} else {
			lc.Result = "prod(" + LentType + ", " + c.Result + ")"
		}
		tg.Callbacks[lq] = lc
		v := p
		v.Name = n + LendSuffix
		v.LendOf, v.LendArg = n, len(p.Args)
		v.Args = append(append([]string(nil), p.Args...), LentType)
		v.Args[at] = CallbackPrefix + lq
		if len(p.Names) > 0 {
			v.Names = append(append([]string(nil), p.Names...), "#lent")
		}
		res := p.Results
		if len(res) == 0 && p.Result != "" {
			res = []string{p.Result}
		}
		v.Results = append([]string{LentType}, res...)
		v.Result = ""
		if p.Pure { // what it writes is the buffer it is lent, and no table it is given
			v.Unwritten = map[string]bool{}
			for i, x := range p.Names {
				if i < len(p.Args) && tableArg(p.Args[i]) {
					v.Unwritten[x] = true
				}
			}
		}
		v.Pure = false // it writes the buffer it is lent
		tg.SetPrim(v.Name, v)
		tg.Names = append(tg.Names, v.Name)
		if err := tg.lendRetracted(v, at); err != nil {
			return err
		}
	}
	return nil
}

// PlantNoRetractedLend derives no variant over a raw call: a λ given to WalkDir
// may then write no buffer (TestALentBufferThroughARetraction).
var PlantNoRetractedLend bool

// UnlentResult is a lending claim's own result, its first component, the lent
// buffer, taken off: the unit where the claim's result was the buffer alone,
// the second component of prod(buffer any, R) otherwise.
func UnlentResult(r string) string {
	if r == LentType {
		return core.UnitType
	}
	if strings.HasPrefix(r, "prod("+LentType+", ") && strings.HasSuffix(r, ")") {
		return r[len("prod("+LentType+", ") : len(r)-1]
	}
	return r
}

// PlantNoLendVariant derives no lending variant: a λ writing a buffer under an
// ordered host is refused as a closure again (TestABufferWrittenInAnOrderedHost).
var PlantNoLendVariant bool
