package ir

import (
	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
)

// A MAP READ AT A KEY OF ANY SIZE (the book's finding 111; ADR 0234 item 8). Every key enters a map as a word, so dom(m) ⊆ S, and m(k) = m(r(k)) where k ∈ S, else 'none. A read is
// then no use of its key as a word: it is the test of the key and the read of the name the test gives it, which is one. Refused until 2026-12-13, the key being held past the word.

// PlantReadKeyUntested reads at the key as it is (TestAMapIsReadAtAnyKey).
var PlantReadKeyUntested bool

// testKeys writes the test at each read whose key no fact puts in the word; f's facts are gone where it wrote one.
func testKeys(tg *emit.Target, f *Func) bool {
	fs := f.facts
	if PlantReadKeyUntested || len(fs) != f.NV() || !tg.HoldsZ() {
		return false
	}
	fresh := func(ty string) V {
		f.Types = append(f.Types, ty)
		return V(len(f.Types) - 1)
	}
	wrote := false
	f.Walk(func(r *Region) {
		for i := len(r.Stmts) - 1; i >= 0; i-- { // the last first, so each index holds; what is written is not asked again, its values past fs
			s := &r.Stmts[i]
			if s.Op != ORead || len(s.Res) < 2 {
				continue
			}
			k := s.Args[1]
			if int(k) >= len(fs) || !holdsAnInteger(tg, f, k) || fs[k].v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) {
				continue
			}
			none := func() *Region { // absent: a payload no program can observe, its set's zero, and 'none's tag
				n := &Region{T: TYield}
				for j, v := range s.Res {
					lit := core.Int(0)
					switch ty := tg.ValueType(f.Types[v]); {
					case j == 0:
						lit = core.Int(1)
					case ty == "string":
						lit = core.Str("")
					case ty == "bool":
						lit = core.Bool(false)
					case !holdsAnInteger(tg, f, v):
						return nil
					}
					z := fresh(f.Types[v])
					n.Stmts = append(n.Stmts, Stmt{Op: OConst, Lit: lit, Res: []V{z}})
					n.Args = append(n.Args, z)
				}
				return n
			}
			like := func() []V {
				var out []V
				for _, v := range s.Res {
					out = append(out, fresh(f.Types[v]))
				}
				return out
			}
			above, below := none(), none()
			if above == nil || below == nil {
				continue
			}
			hi, lo, c1, c2, k1, k2 := fresh("int"), fresh("int"), fresh("bool"), fresh("bool"), fresh(f.Types[k]), fresh(f.Types[k])
			got, in := like(), like()
			read := *s
			read.Args = []V{s.Args[0], k2}
			read.Res = got
			inside := &Region{Pis: []Pi{{V: k2, Of: k1, Other: lo, Rel: "ge"}}, Stmts: []Stmt{read}, T: TYield, Args: got}
			fits := &Region{Pis: []Pi{{V: k1, Of: k, Other: hi, Rel: "le"}}, T: TYield, Args: in, Stmts: []Stmt{
				{Op: OConst, Lit: core.Int(tg.Word.Lo), Res: []V{lo}},
				{Op: OGe, Args: []V{k1, lo}, Res: []V{c2}},
				{Op: OIf, Args: []V{c2}, Sub: []*Region{inside, below}, Res: in},
			}}
			// the three in the read's one place: a block of no test, its value the choice's
			*s = Stmt{Op: OIf, Args: []V{c1}, Sub: []*Region{fits, above}, Res: s.Res, Src: s.Src}
			r.Stmts = append(r.Stmts[:i:i], append([]Stmt{{Op: OConst, Lit: core.Int(tg.Word.Hi), Res: []V{hi}}, {Op: OLe, Args: []V{k, hi}, Res: []V{c1}}}, r.Stmts[i:]...)...)
			wrote = true
		}
	})
	if wrote {
		Canonicalize(f)
		f.facts = nil
	}
	return wrote
}
