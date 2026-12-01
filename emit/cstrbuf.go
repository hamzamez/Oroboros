package emit

import (
	"fmt"
	"sort"
	"strings"

	"oroboros/core"
)

// A BUFFER HOLDING A C STRING IS A C STRING (ADR 0168).
//
// A C-string parameter's set is K = (B ∖ 0)*, the bytes before the first NUL,
// passed as their address. The language reaches K from two places, and both
// pass the same address, the table's s + 8 (llvm.md §4):
//
//   e_S : {s ∈ String : nulfree(s)} → K,  s ↦ enc(s), the NUL after its length;
//   e_B : {b ∈ Array(0..255) : ∃ i ∈ 0..len(b)−1 : b[i] = 0} → K,
//         b ↦ b[0, μ(b)), μ(b) the first NUL's index.
//
// e_B is total on its domain and copies nothing; the bytes after the NUL are
// the buffer's and not the string's. So a C declaration with a C-string
// parameter has a variant for each subset of those parameters given a buffer,
// its parameter's set the byte table and its `where`'s nulfree(p) the
// existential, decided by the logic (ADR 0145). Which variant a call takes is
// its argument's sort, known once the residual is typed: CStringBuffers.

// CStrVariant is a C declaration's variant over a subset of its C-string
// parameters given buffers, by the subset's mask (bit i, argument i).
type CStrVariant struct {
	Mask    uint
	Variant string
}

// maxCStrParams bounds the subsets derived: a declaration with more C-string
// parameters than this has variants over its first ones only.
const maxCStrParams = 3

// cstringVariants derives each C declaration's buffer variants. It runs last,
// on the declarations as every other pass left them, the retractions' raw calls
// among them: a fallible CreateFileA's definition calls #raw:…:CreateFileA.
func (tg *Target) cstringVariants() {
	if PlantNoCStringVariant {
		return
	}
	names := make([]string, 0, len(tg.Prims))
	for n, q := range tg.Prims {
		if q.CSym != "" && !strings.Contains(n, "#nul") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		q := tg.Prims[n]
		var at []int
		for i, a := range q.Args {
			if a == "string" && i < len(q.Names) && q.Names[i] != "" && hasConjunct(q.Where, "nulfree", q.Names[i]) {
				at = append(at, i)
			}
		}
		if len(at) > maxCStrParams {
			at = at[:maxCStrParams]
		}
		for m := 1; m < 1<<len(at); m++ {
			v := q
			v.Args = append([]string(nil), q.Args...)
			var mask uint
			where := q.Where
			for k, i := range at {
				if m&(1<<k) == 0 {
					continue
				}
				mask |= 1 << i
				v.Args[i] = "array int 0 255"
				// a C string is `const char *`, so the buffer holding one is left as
				// it was (unwritten.go)
				u := map[string]bool{q.Names[i]: true}
				for x := range v.Unwritten {
					u[x] = true
				}
				v.Unwritten = u
				where = replaceConjunct(where, "nulfree", q.Names[i], holdsNul(q.Names[i]))
			}
			v.Where = where
			v.Name = n + "#nul" + fmt.Sprint(mask)
			tg.SetPrim(v.Name, v)
			if tg.CStrVariants == nil {
				tg.CStrVariants = map[string][]CStrVariant{}
			}
			tg.CStrVariants[n] = append(tg.CStrVariants[n], CStrVariant{Mask: mask, Variant: v.Name})
		}
	}
}

// PlantNoCStringVariant derives no buffer variant: a buffer the dialog wrote
// is then refused at CreateFileA as a table where a String is required
// (TestABufferHoldingACStringIsOne).
var PlantNoCStringVariant bool

// holdsNul is ∃ i ∈ 0..len(b)−1 : b[i] == 0, the domain of e_B.
func holdsNul(b string) *core.Term {
	if PlantNulUnclaimed {
		return core.Bool(true)
	}
	dom := core.App(core.Name(".."), core.Int(0), core.App(core.Name("-"), core.App(core.Name("len"), core.Name(b)), core.Int(1)))
	return core.App(core.Name(core.ExistsName), dom,
		core.Fn([]string{"i"}, core.App(core.Name("="), core.App(core.Name(b), core.Name("i")), core.Int(0))))
}

// PlantNulUnclaimed owes nothing of a buffer at a C-string parameter: one with
// no NUL then reaches CreateFileA, which reads past its end
// (TestABufferHoldingACStringIsOne).
var PlantNulUnclaimed bool

// replaceConjunct is where with its conjunct pred(name) replaced by by, `a && b`
// being D's `if a { b } else { false }` (hasConjunct).
func replaceConjunct(where *core.Term, pred, name string, by *core.Term) *core.Term {
	if where == nil || where.Kind != core.KApp || len(where.Kids) == 0 || where.Kids[0].Kind != core.KName {
		return where
	}
	k := where.Kids
	switch {
	case k[0].Name == pred && len(k) == 2 && k[1].Kind == core.KName && k[1].Name == name:
		return by
	case k[0].Name == "and" || k[0].Name == "if" && len(k) == 4 && k[3].Kind == core.KBool && !k[3].IsTrue():
		out := *where
		out.Kids = append([]*core.Term(nil), k...)
		for j := 1; j < len(out.Kids); j++ {
			out.Kids[j] = replaceConjunct(out.Kids[j], pred, name, by)
		}
		return &out
	}
	return where
}

// cstrVariant is the variant of op for the arguments in mask given buffers.
func (tg *Target) cstrVariant(op string, mask uint) string {
	for _, v := range tg.CStrVariants[op] {
		if v.Mask == mask {
			return v.Variant
		}
	}
	return ""
}

// cstrParam reports that argument i of op is a C-string parameter with a
// buffer variant.
func (tg *Target) cstrParam(op string, i int) bool {
	for _, v := range tg.CStrVariants[op] {
		if v.Mask == 1<<uint(i) {
			return true
		}
	}
	return false
}

// isByteTable is a byte table's type, the domain of e_B.
func isByteTable(ty string) bool {
	e := core.ArrayElem(ty)
	if e == "" {
		return false
	}
	lo, hi, ok := core.IntRange(e)
	return ok && lo == 0 && hi == 255
}

// CStringBuffers sends each call of a C declaration whose C-string argument is
// a byte table to the declaration's buffer variant (ADR 0168): the residual is
// typed by the checker's own walk, twice as Check walks it, and each call it
// finds rebuilt with the variant at its head. A program with no such call is
// returned as it was.
func CStringBuffers(tg *Target, sig *core.Sig, t *core.Term) *core.Term {
	if t == nil || len(tg.CStrVariants) == 0 {
		return t
	}
	// each candidate call its own head, which the walk keys by: the reducer
	// shares a name's node between the copies of an inlined body
	t = freshHeads(tg, t)
	c := &checker{tgt: tg, types: map[string]string{}, cbuf: map[*core.Term]uint{}}
	// a parameter's sort is its declared set's, and the heads the walk keys by are t's own
	typed := t
	if !PlantCStrParamUnread {
		typed = AscribeParams(sig, t)
	}
	_, _ = c.walk(typed, "")
	c.maybe = nil
	_, _ = c.walk(typed, "")
	if len(c.cbuf) == 0 {
		return t
	}
	return retargetCStr(tg, t, c.cbuf)
}

// PlantCStrParamUnread chooses a C string's variant by the uses of a parameter alone, as before: a definition that hands its byte
// table to a host and reads none of it is inlined (TestAWindowKeepsATable).
var PlantCStrParamUnread bool

func retargetCStr(tg *Target, t *core.Term, at map[*core.Term]uint) *core.Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	kids := make([]*core.Term, len(t.Kids))
	changed := false
	for i, k := range t.Kids {
		kids[i] = retargetCStr(tg, k, at)
		changed = changed || kids[i] != k
	}
	if m, ok := at[t.Kids[0]]; ok && t.Kind == core.KApp && t.Kids[0].Kind == core.KName {
		if v := tg.cstrVariant(t.Kids[0].Name, m); v != "" {
			kids[0], changed = core.Name(v), true
		}
	}
	if !changed {
		return t
	}
	out := *t
	out.Kids = kids
	return &out
}

// freshHeads is t with each call of a declaration with buffer variants given a
// head node of its own.
func freshHeads(tg *Target, t *core.Term) *core.Term {
	if t == nil || len(t.Kids) == 0 {
		return t
	}
	kids := make([]*core.Term, len(t.Kids))
	changed := false
	for i, k := range t.Kids {
		kids[i] = freshHeads(tg, k)
		changed = changed || kids[i] != k
	}
	if h := t.Kids[0]; t.Kind == core.KApp && h.Kind == core.KName && len(tg.CStrVariants[h.Name]) > 0 {
		kids[0], changed = core.Name(h.Name), true
	}
	if !changed {
		return t
	}
	out := *t
	out.Kids = kids
	return &out
}

// cstrVariantOf is a buffer variant's declaration and its first buffer's
// argument, for a refusal said in the program's terms: CreateFileA, not
// CreateFileA#nul1, and the raw call's #raw: prefix taken off.
func cstrVariantOf(name string) (string, int, bool) {
	i := strings.LastIndex(name, "#nul")
	if i < 0 {
		return "", 0, false
	}
	var mask uint
	if _, err := fmt.Sscan(name[i+len("#nul"):], &mask); err != nil || mask == 0 {
		return "", 0, false
	}
	base := name[:i]
	if r, ok := strings.CutPrefix(base, "#raw:"); ok {
		if k := strings.LastIndex(r, ":"); k > 0 {
			base = r[:k] + "." + r[k+1:]
		}
	}
	arg := 0
	for mask&1 == 0 {
		mask >>= 1
		arg++
	}
	return base, arg, true
}
