package emit

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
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

// LendSuffix names a declaration's lending variant of one buffer; LendName names one of n.
const LendSuffix = "#lend"

// LendMost is how many buffers a call may be lent: B₁ ⊗ … ⊗ Bₙ is one borrow, its components handed back in order (ADR 0171, several).
const LendMost = 4

// LendName is F's lending variant of n buffers: F#lend for one, F#lend2 … for more.
func LendName(f string, n int) string {
	if n <= 1 {
		return f + LendSuffix
	}
	return fmt.Sprintf("%s%s%d", f, LendSuffix, n)
}

// Lends is how many buffers a declaration is lent: 0 where it is no lending variant.
func (p Prim) Lends() int {
	switch {
	case p.LendOf == "":
		return 0
	case p.LendN <= 1:
		return 1
	}
	return p.LendN
}

// Lends is how many buffers a claim's λ is lent: 0 where it is no lending claim's.
func (c CallbackSig) Lends() int {
	switch {
	case !c.Lent:
		return 0
	case c.LentN <= 1:
		return 1
	}
	return c.LentN
}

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
		if !ok || !c.InOrder() || c.Lent || p.Kept[at] || len(p.InPlace) > 0 || p.Retract != nil {
			continue
		}
		for k := 1; k <= LendMost; k++ {
			if err := tg.lendVariant(n, p, []int{at}, k); err != nil {
				return err
			}
		}
	}
	return nil
}

// lendVariant derives F's variant of k buffers and the claims' of its functions, each of which is lent them all: what one writes the others read (sharedcell-2026-12-24).
func (tg *Target) lendVariant(n string, p Prim, ats []int, k int) error {
	lent := slices.Repeat([]string{LentType}, k)
	for _, at := range ats {
		tg.lendClaim(strings.TrimPrefix(p.Args[at], CallbackPrefix), k)
	}
	v := p
	v.Name = LendName(n, k)
	v.LendOf, v.LendArg, v.LendN = n, len(p.Args), k
	v.Args = append(append([]string(nil), p.Args...), lent...)
	for _, at := range ats {
		v.Args[at] = CallbackPrefix + LendName(strings.TrimPrefix(p.Args[at], CallbackPrefix), k)
	}
	if len(p.Names) > 0 {
		v.Names = append([]string(nil), p.Names...)
		for i := 0; i < k; i++ {
			v.Names = append(v.Names, fmt.Sprintf("#lent%d", i+1))
		}
	}
	res := p.Results
	if len(res) == 0 && p.Result != "" {
		res = []string{p.Result}
	}
	v.Results = append(append([]string(nil), lent...), res...)
	v.Result = ""
	if p.Pure { // what it writes is the buffers it is lent, and no table it is given
		v.Unwritten = map[string]bool{}
		for i, x := range p.Names {
			if i < len(p.Args) && tableArg(p.Args[i]) {
				v.Unwritten[x] = true
			}
		}
	}
	v.Pure = false // it writes the buffers it is lent
	tg.SetPrim(v.Name, v)
	tg.Names = append(tg.Names, v.Name)
	return tg.lendRetracted(v, ats[0])
}

// lendClaim is the claim q of a function lent k buffers.
func (tg *Target) lendClaim(q string, k int) {
	c := tg.Callbacks[q]
	lc := c
	lent := slices.Repeat([]string{LentType}, k)
	lc.Params = append([]string(nil), c.Params...)
	lc.Types = append(append([]string(nil), c.Types...), lent...)
	for i := range k {
		lc.Params = append(lc.Params, fmt.Sprintf("#lp%d", i+1))
	}
	lc.Lent, lc.LentN = true, k
	switch {
	case k == 1 && (c.Result == "" || c.Result == core.UnitType):
		lc.Result = LentType
	case c.Result == "" || c.Result == core.UnitType:
		lc.Result = "prod(" + strings.Join(lent, ", ") + ")"
	default:
		lc.Result = "prod(" + strings.Join(lent, ", ") + ", " + c.Result + ")"
	}
	tg.Callbacks[LendName(q, k)] = lc
}

// PlantNoRetractedLend derives no variant over a raw call: a λ given to WalkDir
// may then write no buffer (TestALentBufferThroughARetraction).
var PlantNoRetractedLend bool

// UnlentResult is a lending claim's own result, its lent buffers taken off its first components: the unit where the claim's
// result was the buffers alone, R of prod(buffer any, …, R) otherwise.
func UnlentResult(r string) string {
	if r == LentType {
		return core.UnitType
	}
	if !strings.HasPrefix(r, "prod("+LentType) || !strings.HasSuffix(r, ")") {
		return r
	}
	rest := r[len("prod(") : len(r)-1]
	for strings.HasPrefix(rest, LentType) {
		rest = strings.TrimPrefix(strings.TrimPrefix(rest, LentType), ", ")
	}
	if rest == "" {
		return core.UnitType
	}
	return rest
}

// PlantNoLendVariant derives no lending variant: a λ writing a buffer under an
// ordered host is refused as a closure again (TestABufferWrittenInAnOrderedHost).
var PlantNoLendVariant bool
