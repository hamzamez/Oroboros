package emit

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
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
	names := make([]string, 0, tg.Prims.Len())
	for n, q := range tg.Prims.All() {
		if q.CSym != "" && !strings.Contains(n, "#nul") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for _, n := range names {
		q := tg.Prims.At(n)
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
