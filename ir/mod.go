package ir

import (
	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/emit"
)

// `mod` IS THE LANGUAGE'S DEFINITION OVER `%` (ADR 0182, assessment-2026-11-26
// §5 item 3, the book's §7.2).
//
// For m > 0, Euclid's remainder is the truncating one moved up where it is
// negative:
//
//	a mod m = r + m·[r < 0],   r = a % m,
//
// since a % m ∈ (−m, m) takes a's sign and r + m ∈ (0, m) is ≡ a (mod m). So
// `mod` is a derived operation of Σ_L, a definitional extension, eliminable,
// and the same term on every target: nothing about it is a host's. It stays an
// operation of the IR for the analyses, which read it before this pass: the
// decision's exact rule [0, m − 1] and fusion's residue map under `mod 2ⁿ`
// (ADR 0082). After them it is replaced by its definition, per instance by the
// facts:
//
//   - a ≥ 0 proven: r ≥ 0, so a mod m = a % m, the remainder alone;
//   - otherwise the term, `%`, a comparison and a conditional add, which each
//     target prints by its own `%`, `<` and `+`: no host template, no closure.
//
// A statement the target states a realization for (windows' `lang.emod`) is
// the target's to interpret (ADR 0089), and a trapped, wrapped or paired one,
// or one of a double word (the printer's), keeps its form. The term's statements are FromTerm and an ascription
// carries the site's fact, as ι's are (RealizeOps): the program's counted
// operation is the `mod` it wrote.
func ExpandMod(tg *emit.Target, f *Func) int {
	if PlantModPrimitive {
		return 0
	}
	if names, _, ok := tg.RealizedNames("mod"); ok && len(names) > 0 {
		return 0
	}
	// THE DOUBLE WORD'S OPERATIONS are the printer's (ADR 0103), as they are
	// ι's exception (RealizeOps): a `mod 2³²` of a double word is one mask on
	// its low digit there, and as a remainder a quotient's three operations
	dbl := Doubles(f)
	var fs []fact
	analysed := false
	count := 0
	ren := map[V]V{}
	isWord := func(v V) bool {
		t := f.Types[v]
		return t == "int" || len(t) > 4 && t[:4] == "int "
	}
	var region func(r *Region)
	region = func(r *Region) {
		var out []Stmt
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, sub := range s.Sub {
				region(sub)
			}
			if s.Op != OMod || len(s.Args) != 2 || len(s.Res) != 1 || s.Via != "" ||
				(s.Mode != MNone && s.Mode != MExact) || !isWord(s.Args[0]) || !isWord(s.Args[1]) || !isWord(s.Res[0]) ||
				dbl[s.Args[0]] || dbl[s.Args[1]] {
				out = append(out, *s)
				continue
			}
			if !analysed {
				fs = analyse(tg, f)
				analysed = true
			}
			count++
			site := fs[s.Res[0]].v
			t := V(len(f.Types))
			f.Types = append(f.Types, f.Types[s.Res[0]])
			if a := fs[s.Args[0]].v; PlantModFoldUnproven || !a.bot && !a.nlo && !a.lo.lt(ei(0)) {
				// a ≥ 0: the remainder alone
				out = append(out, Stmt{Op: ORem, Mode: MExact, Args: []V{s.Args[0], s.Args[1]}, Res: []V{t}, Src: s.Src, FromTerm: true})
			} else {
				out = inlineInto(f, out, modTerm(), s.Args, []V{t}, ren)
			}
			// Counted where it stood as the decision counts `mod` (an operation of
			// ADR 0082's), the site's fact ascribed: ι's homomorphism (RealizeOps)
			out = append(out, Stmt{Op: OThe, Type: factType(tg, site), Args: []V{t}, Res: s.Res, Src: s.Src,
				Mode: s.Mode, Realized: s.Op.IsBit()})
		}
		r.Stmts = out
		if r.T == TBranch {
			region(r.Then)
			region(r.Else)
		}
	}
	region(f.Body)
	if count == 0 {
		return 0
	}
	f.rename(ren)
	Canonicalize(f)
	f.facts = nil
	return count
}

// modTerm is the definition as a function of (a, m): r = a % m; if r < 0 { r +
// m } else { r }, every statement a term's.
func modTerm() *Func {
	c := &Func{Name: "mod", Types: []string{"int", "int", "int", "int", "bool", "int"}}
	a, m, r, zero, neg, up := V(0), V(1), V(2), V(3), V(4), V(5)
	c.Params = []V{a, m}
	then := &Region{Stmts: []Stmt{{Op: OAdd, Args: []V{r, m}, Res: []V{up}, FromTerm: true}}, T: TYield, Args: []V{up}}
	els := &Region{T: TYield, Args: []V{r}}
	c.Body = &Region{
		Params: []V{a, m},
		Stmts: []Stmt{
			{Op: ORem, Mode: MExact, Args: []V{a, m}, Res: []V{r}, FromTerm: true},
			{Op: OConst, Lit: core.Int(0), Res: []V{zero}, FromTerm: true},
			{Op: OLt, Args: []V{r, zero}, Res: []V{neg}, FromTerm: true},
		},
		T: TBranch, Cond: neg, Then: then, Else: els,
	}
	return c
}

// PlantModPrimitive leaves `mod` the host's primitive, as before ADR 0182: Go
// and JavaScript print an immediately applied closure (TestModIsTheLanguagesDefinition).
var PlantModPrimitive bool

// PlantModFoldUnproven takes the remainder alone for every instance, its
// dividend's sign unproven: −7 mod 2 is then −1 (TestModIsTheLanguagesDefinition).
var PlantModFoldUnproven bool
