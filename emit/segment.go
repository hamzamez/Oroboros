package emit

import (
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A SEGMENT AT A C CALL IS THE CALL RESTRICTED (ADR 0132, 0084 item 6). b[lo:hi] is
// b's function on [lo, hi), and a C declaration F over a table s has, derived and
// not written, the declaration over (b, lo, hi) in s's place: s is &b[lo], len(s) is
// hi − lo, its domain the segment's, 0 ≤ lo ≤ hi ≤ len b, and F's claims read by the
// restriction. A program writes F(…, b[lo:hi], …); the variant is taken before the
// segment is formed as a table, so nothing is copied.
//
// Restriction at two parameters is restriction twice, F|ᵢ|ⱼ. TWO SEGMENTS OF ONE
// BUFFER are its pullback along the splitting law,
//
//	b ↦ v  ⊣⊢  b[0:m] ↦ v₁ ∗ b[m:n] ↦ v₂,
//
// (x, y) = (b[lo₁:hi₁], b[lo₂:hi₂]): a declaration over one buffer and two ranges,
// its domain their disjointness. So the buffer is lent once, and the rule that a call
// is lent a place once (ADR 0191 item 5) has no exception: x ↦ _ ∗ y ↦ _ is b ↦ _
// split, exactly where the ranges are disjoint. Where neither parameter is written
// the two are reads, any ranges', and no pullback is needed.

// SegmentVariant is a derived declaration: Prim's, its table parameters Index
// restricted, the last two to one buffer where Same.
type SegmentVariant struct {
	Prim    string
	Index   []int
	Same    bool
	Variant string
}

// PlantNoSegmentPair derives no declaration at two parameters, so a second segment
// is copied, or read after its buffer was lent (TestTwoSegmentsOfOneBuffer).
var PlantNoSegmentPair bool

// restrictable are the table parameters of a C declaration a segment may take: a
// byte table's address, once among the arguments, whose extent the declaration
// states, by its length among them or in the `where`.
func (tg *Target) restrictable(q Prim) []int {
	var out []int
	for i, a := range q.Args {
		if _, cross, _, ok := tg.CType(a); !ok || cross != "elems" || i >= len(q.Names) || q.Names[i] == "" {
			continue
		}
		addr, measured := 0, mentionsLen(q.Where, q.Names[i])
		if q.CArgs == nil {
			addr = 1
		}
		for _, c := range q.CArgs {
			if c.Kind == CParam && c.I == i {
				addr++
			}
			measured = measured || c.Kind == CLen && c.I == i
		}
		if addr == 1 && measured {
			out = append(out, i)
		}
	}
	return out
}

func mentionsLen(t *core.Term, s string) bool {
	if t == nil {
		return false
	}
	if isApp(t, "len", 1) && t.Kids[1].Kind == core.KName && t.Kids[1].Name == s {
		return true
	}
	for _, k := range t.Kids {
		if mentionsLen(k, s) {
			return true
		}
	}
	return false
}

// restricted is F|ᵢ, F with (s, s#lo, s#hi) in parameter i's place; ok is false where F's `where` gives s itself to a function, utf8_valid(s): it is owed of the segment, and no claim over (s, lo, hi) says so. The segment is then a table of its own, and F is called on that.
func (tg *Target) restricted(q Prim, i int) (Prim, bool) {
	shift := func(j int) int {
		if j > i {
			return j + 2
		}
		return j
	}
	cargs := q.CArgs
	if cargs == nil {
		for k := range q.Args {
			cargs = append(cargs, CArg{Kind: CParam, I: k})
		}
	}
	v := q
	v.Value = shift(q.Value)
	s := q.Names[i]
	lo, hi := s+"#lo", s+"#hi"
	word := fmt.Sprintf("int 0 %d", tg.Word.Hi)
	v.Args = append(append(append([]string(nil), q.Args[:i+1]...), word, word), q.Args[i+1:]...)
	v.Names = append(append(append([]string(nil), q.Names[:i+1]...), lo, hi), q.Names[i+1:]...)
	v.CArgs = nil
	for _, c := range cargs {
		switch {
		case c.Kind == CParam && c.I == i:
			v.CArgs = append(v.CArgs, CArg{Kind: CElem, I: i, J: i + 1})
		case c.Kind == CLen && c.I == i:
			v.CArgs = append(v.CArgs, CArg{Kind: CDiff, I: i + 2, J: i + 1, K: c.J, Signed: c.Signed})
		case c.Kind == CElem || c.Kind == CDiff:
			v.CArgs = append(v.CArgs, CArg{Kind: c.Kind, I: shift(c.I), J: shift(c.J), K: c.K, Signed: c.Signed})
		default:
			d := c
			d.I = shift(c.I)
			v.CArgs = append(v.CArgs, d)
		}
	}
	if q.CSym == "" {
		v.CArgs = nil
		v.SegAt, v.SegForm = 0, ""
		if q.SegForm != "" && q.SegAt == i {
			v.Form = q.SegForm
		} else {
			form := strings.TrimPrefix(tg.Segment, segmentOfNarrow)
			if tg.SegmentRead != "" && !core.IsBuffer(q.Args[i]) {
				form = tg.SegmentRead
			}
			v.Form = restrictForm(q.Form, i, form)
		}
		for _, m := range []*map[int][]int{&v.Over, &v.CallsLen} {
			var out map[int][]int
			for k, ts := range *m {
				if out == nil {
					out = map[int][]int{}
				}
				for _, t := range ts {
					if t >= 0 {
						t = shift(t)
					}
					out[shift(k)] = append(out[shift(k)], t)
				}
			}
			*m = out
		}
	}
	remap := func(xs []int) []int {
		var out []int
		for _, x := range xs {
			out = append(out, shift(x))
		}
		return out
	}
	v.InStructs, v.ByValue, v.Outs, v.OptArgs = remap(q.InStructs), remap(q.ByValue), remap(q.Outs), remap(q.OptArgs)
	if PlantSegmentOptionLost {
		v.OptArgs = q.OptArgs
	}
	v.InPlace = nil
	for _, ip := range q.InPlace {
		v.InPlace = append(v.InPlace, InPlace{Result: ip.Result, Arg: shift(ip.Arg)})
	}
	diff := core.App(core.Name("-"), core.Name(hi), core.Name(lo))
	formed := core.App(core.Name("if"), core.App(core.Name("<="), core.Int(0), core.Name(lo)),
		core.App(core.Name("if"), core.App(core.Name("<="), core.Name(lo), core.Name(hi)),
			core.App(core.Name("<="), core.Name(hi), core.App(core.Name("len"), core.Name(s))), core.Bool(false)),
		core.Bool(false))
	// THE SEGMENT IS ITS FUNCTION RESTRICTED (ADR 0074): σ = s|[lo, hi), so
	// len σ = hi − lo and σ(e) = s(lo + e), and a claim over σ is one over s
	// by that homomorphism. GetWindowTextA's promise ∀ i < r : σ(i) ≠ 0 is
	// of s(lo + i) (logic3-2026-11-20); a length alone was every claim's
	// before, so the reads were latent.
	if q.Where != nil {
		where := restrictTo(q.Where, s, lo, diff)
		if where != nil && givesWhole(where, s) && !PlantSegmentClaimWhole {
			return Prim{}, false
		}
		v.Where = core.App(core.Name("if"), formed, where, core.Bool(false))
	} else {
		v.Where = formed
	}
	if q.Ensures != nil {
		v.Ensures = ofSegment(restrictTo(q.Ensures, s, lo, diff), s)
	}
	// WHAT IS HANDED BACK IS THE WHOLE BUFFER, and F's claims speak of its segment:
	// s' is b'|[lo, hi), so they are read by the same restriction. A lending
	// statement's length is then b's own, by the cancellation len b' − (hi − lo) =
	// len b − (hi − lo) (ADR 0074 item 3), where F's len(s') = len(s) has become
	// hi − lo on both its sides.
	if back := handedBack(q, i); back != "" {
		if v.Ensures != nil && !PlantSegmentBackUnrestricted {
			v.Ensures = ofSegment(restrictTo(v.Ensures, back, lo, diff), back)
		}
		if q.Kind == "stmt" {
			v.Ensures = conjTerm(v.Ensures, core.App(core.Name("="), core.App(core.Name("len"), core.Name(back)),
				core.App(core.Name("len"), core.Name(s))))
		}
	}
	return v, true
}

// THE RESTRICTION IS A HOMOMORPHISM OF WHAT a claim says of a table by its length, its reads and its elements. A table given whole to a function, `bytes_of_string(r) == s`, is not among them: left as it was it spoke of all of b, and not of b[lo:hi].
// So `utf8_decode(b[0:2])` asked that b be UTF-8, and decoded the first byte of an é as text; and `string_of_bytes(b[0:2])` had b's own bytes (segwhole-2026-12-22).

// givesWhole reports that a claim speaks of s other than by its length and its reads.
func givesWhole(t *core.Term, s string) bool {
	if t == nil || isApp(t, "len", 1) || isApp(t, core.SegmentName, 3) {
		return false
	}
	for i, k := range t.Kids {
		if k.Kind == core.KName && k.Name == s && (t.Kind != core.KApp || i > 0) || givesWhole(k, s) {
			return true
		}
	}
	return false
}

// ofSegment is what a promise restricted says of the segment: its conjuncts, but those that speak of s whole, which are not said. Less is promised, and nothing false. PlantSegmentClaimWhole says them of the whole buffer.
func ofSegment(t *core.Term, s string) *core.Term {
	if t == nil || PlantSegmentClaimWhole || !givesWhole(t, s) {
		return t
	}
	var out *core.Term
	for _, c := range conjuncts(t) {
		if !givesWhole(c, s) {
			out = conjTerm(out, c)
		}
	}
	return out
}

// PlantSegmentClaimWhole reads a claim of a table given whole to a function as the whole buffer's (TestAClaimOfAWholeTableIsNotItsSegments).
var PlantSegmentClaimWhole bool

// PlantSegmentBackByResults finds what a call hands back among its results alone, which a
// fallible one has not yet: Decode's len(dst') = len(dst) is then of the whole buffer and
// the segment, and everything follows (TestASegmentAtAHostThatWritesIt).
var PlantSegmentBackByResults bool

// PlantSegmentBackUnrestricted reads a writer's claims on what it hands back as the
// whole buffer's: ∀ i : s'(i) = t(i) is then of b' from its start, false where lo is
// not 0 (TestTwoSegmentsOfOneBuffer).
var PlantSegmentBackUnrestricted bool

// handedBack is the name a claim gives the buffer parameter i comes back as: the
// result's, or its component's, the k-th buffer among them for the k-th lent.
func handedBack(q Prim, i int) string {
	if !core.IsBuffer(q.Args[i]) {
		return ""
	}
	// AN IN-PLACE COMPONENT SAYS WHICH IT IS, the results of a fallible call being its
	// retraction's until it is taken (hostSegmentVariants)
	for _, ip := range q.InPlace {
		if ip.Arg == i && !PlantSegmentBackByResults {
			return core.ResultComponent(ip.Result)
		}
	}
	k := 0
	for _, a := range q.Args[:i] {
		if core.IsBuffer(a) {
			k++
		}
	}
	rs := q.Results
	if len(rs) == 0 && q.Result != "" {
		rs = []string{q.Result}
	}
	for j, r := range rs {
		if !core.IsBuffer(r) {
			continue
		}
		if k == 0 {
			if len(rs) == 1 {
				return core.ResultName
			}
			return core.ResultComponent(j)
		}
		k--
	}
	return ""
}

// together is F|ᵢ|ⱼ pulled back along the splitting of one buffer: the table at
// position of (the read one) is the table at position as (the written one), and the
// two ranges are disjoint, [l₁, h₁) ∩ [l₂, h₂) = ∅: one ends before the other begins,
// or is empty.
func together(q Prim, as, of int) Prim {
	v := q
	drop := func(j int) int {
		switch {
		case j == of:
			j = as
			fallthrough
		default:
			if j > of {
				return j - 1
			}
			return j
		}
	}
	v.Args = append(append([]string(nil), q.Args[:of]...), q.Args[of+1:]...)
	v.Names = append(append([]string(nil), q.Names[:of]...), q.Names[of+1:]...)
	v.CArgs = nil
	for _, c := range q.CArgs {
		d := c
		d.I = drop(c.I)
		if c.Kind == CElem || c.Kind == CDiff {
			d.J = drop(c.J)
		}
		v.CArgs = append(v.CArgs, d)
	}
	remap := func(xs []int) []int {
		var out []int
		for _, x := range xs {
			out = append(out, drop(x))
		}
		return out
	}
	v.InStructs, v.ByValue, v.Outs, v.OptArgs = remap(q.InStructs), remap(q.ByValue), remap(q.Outs), remap(q.OptArgs)
	v.Value = drop(q.Value)
	v.InPlace = nil
	for _, ip := range q.InPlace {
		v.InPlace = append(v.InPlace, InPlace{Result: ip.Result, Arg: drop(ip.Arg)})
	}
	x, y := q.Names[as], q.Names[of]
	same := map[string]*core.Term{y: core.Name(x)}
	v.Where = core.Rename2(q.Where, same)
	if q.Ensures != nil {
		v.Ensures = core.Rename2(q.Ensures, same)
	}
	return v
}

// segmentOfNarrow marks a target's segment as one of the tables its narrow
// representations hold (JavaScript's typed arrays), `repr segment(narrow)`.
const segmentOfNarrow = "narrow:"

// restrictForm is a host template over (b, lo, hi) in argument i's place, each hole of b
// the host's segment of it. Holes filled in order are indexed first (core's
// positionalHoles): a segment names one end twice on Go.
func restrictForm(form string, i int, seg string) string {
	var out strings.Builder
	next := 0
	hole := func(k int) {
		switch {
		case k == i:
			h := func(j int) string { return fmt.Sprintf("%%[%d]s", j+1) }
			out.WriteString(strings.NewReplacer("%", "%%", "${b}", h(i), "${lo}", h(i+1), "${hi}", h(i+2)).Replace(seg))
		case k > i:
			fmt.Fprintf(&out, "%%[%d]s", k+3)
		default:
			fmt.Fprintf(&out, "%%[%d]s", k+1)
		}
	}
	for p := 0; p < len(form); p++ {
		switch {
		case strings.HasPrefix(form[p:], "%%"):
			out.WriteString("%%")
			p++
		case strings.HasPrefix(form[p:], "%s"):
			hole(next)
			next++
			p++
		case strings.HasPrefix(form[p:], "%["):
			end := p + strings.Index(form[p:], "]s")
			var k int
			fmt.Sscanf(form[p+2:end], "%d", &k)
			hole(k - 1)
			p = end + 1
		default:
			out.WriteByte(form[p])
		}
	}
	return out.String()
}

// PlantNoHostSegment derives no call over a segment for a host that is no C function's
// (TestASegmentAtAHostThatWritesIt).
var PlantNoHostSegment bool

// hostSegmentVariants derives, for each host declaration that writes a lent buffer in
// place, its call over a segment of it: by the target's `repr segment` where the host has
// a value for one, and by the declaration's own `segment` call where it has not.
func (tg *Target) hostSegmentVariants() {
	var names []string
	for n, q := range tg.Prims.All() {
		if q.CSym == "" && moduleOf(n) != "" && len(tg.segmentsOf(q)) > 0 && !q.Variadic && !strings.Contains(n, "#") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		q := tg.Prims.At(n)
		for _, i := range tg.segmentsOf(q) {
			if PlantNoHostSegment || i >= len(q.Names) || q.Names[i] == "" || q.Kept[i] ||
				!tg.segmentable(q.Args[i]) && !(q.SegForm != "" && q.SegAt == i) {
				continue
			}
			if v, ok := tg.restricted(q, i); ok {
				tg.addSegment(n, v, fmt.Sprintf("#seg%d", i), false, i)
			}
		}
	}
}

// lentInPlace are the arguments a host declaration is lent and writes where they are: a
// result it hands back is storage of the host's own, and no part of a segment's table.
func lentInPlace(q Prim) []int {
	if q.Kind == "stmt" {
		if core.IsBuffer(q.Result) && q.Value < len(q.Args) && core.IsBuffer(q.Args[q.Value]) {
			return []int{q.Value}
		}
		return nil
	}
	var out []int
	for _, ip := range q.InPlace {
		if ip.Arg < len(q.Args) && core.IsBuffer(q.Args[ip.Arg]) {
			out = append(out, ip.Arg)
		}
	}
	return out
}

// segmentsOf are the arguments a declaration may be given a segment of b at: one it
// writes where it is, and one it reads and is done with when it returns, so that no name
// is left that could read b after the caller has written it again. A host whose result may
// be a part of what it read is given a copy of the segment, as a rule's extension is
// (ADR 0176): its result is read after, whatever is stored meanwhile.
func (tg *Target) segmentsOf(q Prim) []int {
	out := lentInPlace(q)
	if tg.Segment == "" || q.Kind != "expr" && q.Kind != "stmt" || PlantSegmentReadCopied {
		return out
	}
	for i, a := range q.Args {
		if !strings.HasPrefix(a, "array ") || i >= len(q.Names) {
			continue
		}
		if !q.Lent(i).Keeps || tg.Observer(q) || PlantSegmentReadKept {
			out = append(out, i)
		}
	}
	return out
}

// PlantSegmentReadCopied copies a segment a host reads, as before
// (TestASegmentAHostReadsIsItsView), and PlantSegmentReadKept gives its view to a host
// whose result may be a part of it: what is stored after is then read of the result.
var PlantSegmentReadCopied, PlantSegmentReadKept bool

// segmentable is whether the host has a value for a segment of such a buffer.
func (tg *Target) segmentable(buffer string) bool {
	if !strings.HasPrefix(tg.Segment, segmentOfNarrow) {
		return tg.Segment != ""
	}
	_, ok := tg.ElemRepr(strings.TrimPrefix(buffer, "buffer "))
	return ok
}

// addSegment gives the target a variant and the loader's form for it.
func (tg *Target) addSegment(n string, v Prim, suffix string, same bool, index ...int) {
	v.Name = n + suffix
	tg.SetPrim(v.Name, v)
	tg.Names = append(tg.Names, v.Name)
	tg.Segments = append(tg.Segments, SegmentVariant{Prim: n, Index: index, Same: same, Variant: v.Name})
	kids := []*core.Term{core.Name("segments"), core.Str(v.Name), core.Bool(same)}
	for _, i := range index {
		kids = append(kids, core.Int(int64(i)))
	}
	if tg.Defs == nil {
		tg.Defs = map[string][]core.Form{}
	}
	mod, local := moduleOf(n), baseOf(n)
	tg.Defs[mod] = append(tg.Defs[mod], core.Form{Kind: "segments", Name: local, Term: &core.Term{Kind: core.KApp, Kids: kids}})
}

// segmentVariants derives, for each C declaration, its variants: at one table
// parameter, at two, and at two of one buffer where one of them is written.
func (tg *Target) segmentVariants() {
	names := make([]string, 0, tg.Prims.Len())
	for n, q := range tg.Prims.All() {
		if q.CSym != "" && !strings.Contains(n, "#") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		q := tg.Prims.At(n)
		is := tg.restrictable(q)
		if len(is) == 0 || PlantNoSegmentVariant {
			continue
		}
		add := func(v Prim, suffix string, same bool, index ...int) {
			tg.addSegment(n, v, suffix, same, index...)
		}
		// a parameter's own length first: the variant every call took before
		// there was a second
		measured := func(i int) bool {
			for _, c := range q.CArgs {
				if c.Kind == CLen && c.I == i {
					return true
				}
			}
			return false
		}
		sort.SliceStable(is, func(a, b int) bool { return measured(is[a]) && !measured(is[b]) })
		for k, i := range is {
			suffix := "#seg"
			if k > 0 {
				suffix = fmt.Sprintf("#seg%d", i)
			}
			if v, ok := tg.restricted(q, i); ok {
				add(v, suffix, false, i)
			}
		}
		if PlantNoSegmentPair {
			continue
		}
		for a, i := range is {
			for _, j := range is[a+1:] {
				lo, hi := min(i, j), max(i, j)
				both, ok := tg.restricted(q, hi)
				if ok {
					both, ok = tg.restricted(both, lo)
				}
				if !ok {
					continue
				}
				add(both, fmt.Sprintf("#seg%d-%d", lo, hi), false, lo, hi)
				wl, wh := core.IsBuffer(q.Args[lo]), core.IsBuffer(q.Args[hi])
				if wl == wh {
					continue // two reads are no split; two writes of one buffer wait for a program
				}
				as, of, w, r := lo, hi+2, lo, hi // the positions after both restrictions
				if wh {
					as, of, w, r = hi+2, lo, hi, lo
				}
				add(together(both, as, of), fmt.Sprintf("#seg%d=%d", lo, hi), true, w, r)
			}
		}
	}
}

// foldSetEnds reads `sup(S)` and `inf(S)` in a host's claims, S a set of integers the
// target names, as the end it is: a C length's `where` states its type's top, and
// SIZE_T's is the data model's, 2⁶⁴ − 1 or 2³² − 1 (ADR 0126), so `len(s) <=
// sup(basetsd.SIZE_T)` is one declaration on both triples.
func (tg *Target) foldSetEnds() {
	var names []string
	for n, p := range tg.Prims.All() {
		if mentionsSetEnd(p.Where) || mentionsSetEnd(p.Ensures) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		p := tg.Prims.At(n)
		p.Where, p.Ensures = tg.setEnds(moduleOf(n), p.Where), tg.setEnds(moduleOf(n), p.Ensures)
		tg.SetPrim(n, p)
	}
}

func isSetEnd(t *core.Term) bool {
	return (isApp(t, "sup", 1) || isApp(t, "inf", 1)) && t.Kids[1].Kind == core.KName
}

func mentionsSetEnd(t *core.Term) bool {
	if t == nil {
		return false
	}
	if isSetEnd(t) {
		return true
	}
	for _, k := range t.Kids {
		if mentionsSetEnd(k) {
			return true
		}
	}
	return false
}

func (tg *Target) setEnds(mod string, t *core.Term) *core.Term {
	if !mentionsSetEnd(t) {
		return t
	}
	if isSetEnd(t) {
		if lo, hi, ok := core.IntRangeBig(tg.resolveSet(mod, t.Kids[1].Name)); ok {
			end := hi
			if t.Kids[0].Name == "inf" {
				end = lo
			}
			if end != nil {
				return core.IntLiteral(end.String())
			}
		}
		return t
	}
	out := *t
	out.Kids = make([]*core.Term, len(t.Kids))
	for i, k := range t.Kids {
		out.Kids[i] = tg.setEnds(mod, k)
	}
	return &out
}

// dropWholeTops removes a conjunct `len(s) <= C` every length satisfies, C past the
// word: the top of SIZE_T on x86-64, which states the argument's C type and claims
// nothing. Read after the prototypes, which take the type off it.
func (tg *Target) dropWholeTops() {
	var names []string
	for n, p := range tg.Prims.All() {
		if p.CSym != "" && p.Where != nil {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	top := big.NewInt(tg.Word.Hi)
	for _, n := range names {
		p := tg.Prims.At(n)
		var kept *core.Term
		changed := false
		for _, c := range conjuncts(p.Where) {
			if isApp(c, "<=", 2) && isApp(c.Kids[1], "len", 1) {
				if v, ok := core.EvalEndpoint(c.Kids[2]); ok && v.Cmp(top) >= 0 {
					changed = true
					continue
				}
			}
			kept = conjTerm(kept, c)
		}
		if changed {
			p.Where = kept
			tg.SetPrim(n, p)
		}
	}
}

// PlantSegmentOptionLost leaves an optional argument's place where it was before the segment's two ends were put in, as before (TestAnOptionalArgumentBesideACell).
var PlantSegmentOptionLost bool
