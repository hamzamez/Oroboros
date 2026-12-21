package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// WHAT IS ASSUMED AT A SITE IS WHAT THE SITE HAS SHOWN (ir/assumed.go, whereShown): a body's assumption of a parameter is put in where the argument's fact keeps it, and left out where it does not, with the names that say the set.
func TestWhatIsAssumedAtASiteIsShownThere(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/windows")
	if err != nil {
		t.Fatal(err)
	}
	made := func() *Func {
		f := &Func{Name: "f", Params: []V{0, 1}, Types: []string{"int 0 +inf", "int 1 16", "int 0 +inf", "bool"}, Results: []string{"int"}, Body: &Region{
			Stmts: []Stmt{{Op: OLe, Args: []V{0, 1}, Res: []V{3}}}, T: TBranch, Cond: 3,
			Then: &Region{Pis: []Pi{{V: 2, Of: 0, Other: 1, Rel: "le"}}, T: TYield, Args: []V{2}}, Else: &Region{T: TYield, Args: []V{1}}}}
		AssumeParams(tg, f)
		return f
	}
	facts := func(a, b iv) []fact { return []fact{{v: a}, {v: b}} }
	open := iv{lo: ei(-5), hi: ei(5)}
	for _, c := range []struct {
		what    string
		a, b    iv
		assumed int
		name    string
	}{
		{"both shown", rangeIV(0, 9), rangeIV(1, 8), 3, "int 0 +inf"},
		{"the first not", open, rangeIV(1, 8), 2, "int"},
		{"the second not", rangeIV(0, 9), rangeIV(0, 8), 1, "int 0 +inf"},
		{"neither", ivTop, ivTop, 0, "int"},
		{"of no run", ivBot, ivBot, 3, "int 0 +inf"},
	} {
		g := made().whereShown(&Stmt{Op: OCall, Args: []V{0, 1}}, facts(c.a, c.b))
		n := 0
		for _, s := range g.Body.Stmts {
			if s.Op == OAssume {
				n++
			}
		}
		if n != c.assumed || g.Types[2] != c.name {
			t.Errorf("%s: %d assumptions and a name in %q; want %d and %q", c.what, n, g.Types[2], c.assumed, c.name)
		}
	}
	PlantAssumedUnshown = true
	g := made().whereShown(&Stmt{Op: OCall, Args: []V{0, 1}}, facts(open, open))
	PlantAssumedUnshown = false
	if s := Print(&Program{Target: "windows", Funcs: []*Func{g}}); strings.Count(s, "(assume") != 3 {
		t.Errorf("with every one put in:\n%s", s)
	}
}

// A PROVEN CLAIM GOES WITH ITS CALL (ir/assumed.go, claimsToCalls): what was owed of an argument, and is proven, is known of it where the call's body is put, though no interval says it.
func TestAProvenClaimGoesWithItsCall(t *testing.T) {
	tg, err := emit.LoadTarget("../targets/windows")
	if err != nil {
		t.Fatal(err)
	}
	made := func(asked bool) *Func {
		p := All(Cmp("ge", &Expr{K: EArg}, Const(0)), Cmp("gt", Const(100), &Expr{K: EArg}))
		f := &Func{Name: "f", Params: []V{0, 1, 2}, Types: []string{"array int 0 127", "int", "int", "string"}, Results: []string{"string"}, Body: &Region{
			Stmts: []Stmt{{Op: ORequire, Claim: &Claim{P: p, Asked: asked}, Args: []V{1}}, {Op: OCall, Name: "ascii", Args: []V{0, 1, 2}, Res: []V{3}}}, T: TYield, Args: []V{3}}}
		f.claimsToCalls(tg)
		return f
	}
	c := &Func{Name: "c", Params: []V{0, 1, 2}, Types: []string{"array int 0 127", "int 0 1000", "int 0 1000"}, Results: []string{"int"}, Body: &Region{T: TYield, Args: []V{1}}}
	AssumeParams(tg, c)
	assumed := func(f *Func) (n int) {
		for _, s := range c.whereShown(&f.Body.Stmts[1], []fact{topFact, topFact, topFact}).Body.Stmts {
			if s.Op == OAssume {
				n++
			}
		}
		return
	}
	if n := assumed(made(false)); n != 2 {
		t.Errorf("the second argument is proven in 0..99 and the third is not: %d assumptions, want its two", n)
	}
	if n := assumed(made(true)); n != 0 {
		t.Errorf("a question shows nothing: %d assumptions", n)
	}
	PlantClaimForgotten = true
	n := assumed(made(false))
	PlantClaimForgotten = false
	if n != 0 {
		t.Errorf("with the claim forgotten: %d assumptions", n)
	}
}
