package ir

import (
	"math/big"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// twoCopies is a function that owes `x < 10` of each of two calls' arguments, the parameter a ∈ 0..4 and a + 5, with a value before them nothing reads, so that its numbers move.
func twoCopies(t *testing.T) (*emit.Target, *Func, *[]string) {
	t.Helper()
	tg, err := emit.LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	claim := func(k int) *Claim {
		return &Claim{P: Cmp("lt", &Expr{K: EArg}, Const(10)), Of: "an assertion", What: "x < 10", Copy: k}
	}
	f := &Func{Name: "f", Params: []V{1}, Results: []string{"int"}, Types: []string{"int", "int 0 4", "int", "int"}, Body: &Region{T: TYield, Args: []V{3}, Stmts: []Stmt{
		{Op: ORequire, Args: []V{1}, Claim: claim(1)},
		{Op: OConst, Res: []V{2}, Lit: core.Int(5)},
		{Op: OAdd, Args: []V{1, 2}, Res: []V{3}},
		{Op: ORequire, Args: []V{3}, Claim: claim(2)},
	}}}
	asked := &[]string{}
	f.copies = &Copies{All: []Copy{{Of: "g", Set: []string{"\x00"}, Args: []V{1}, Consts: make([]*big.Int, 1)}, {Of: "g", Set: []string{"\x00"}, Args: []V{3}, Consts: make([]*big.Int, 1)}},
		ProveAt: func(_ string, sets []string) bool { *asked = append(*asked, sets[0]); return true }}
	return tg, f, asked
}

// A COPY SPEAKS OF ITS ARGUMENTS BY THEIR VALUES, whose numbers a pass may change: they go with them, or the hull is of other values and a claim is proven of what no call gives.
func TestACopysArgumentsAreItsOwn(t *testing.T) {
	hull := func() (string, int) {
		tg, f, asked := twoCopies(t)
		Canonicalize(f)
		f.facts = analyse(tg, f)
		was := CopiesTaken.Get()
		takeCopies(tg, f)
		if len(*asked) == 0 {
			return "", CopiesTaken.Get() - was
		}
		return (*asked)[0], CopiesTaken.Get() - was
	}
	if s, n := hull(); s != "int 0 9" || n != 2 {
		t.Errorf("0..4 and 5..9 are to be asked as one hull, 0..9, of two copies: %q, %d", s, n)
	}
	if !planted.Due(t) {
		return
	}
	PlantCopiesUnrenumbered = true
	defer func() { PlantCopiesUnrenumbered = false }()
	if s, _ := hull(); s == "int 0 9" {
		t.Error("with the copies left at their old numbers, the hull is to be of other values")
	}
}

// CODE MADE TWICE has other arguments than the ones its copy was recorded with in one of the two, so its claims are each its own.
func TestACopyMadeTwiceIsNotTaken(t *testing.T) {
	taken := func() int {
		tg, f, _ := twoCopies(t)
		last := f.Body.Stmts[3]
		last.Args = []V{4} // the second time of a value the hull does not know, 0..4 and 2^20
		f.Types = append(f.Types, "int")
		f.Body.Stmts = append(f.Body.Stmts, Stmt{Op: OConst, Res: []V{4}, Lit: core.Int(1 << 20)}, last)
		Canonicalize(f)
		f.facts = analyse(tg, f)
		was := CopiesTaken.Get()
		takeCopies(tg, f)
		return CopiesTaken.Get() - was
	}
	if n := taken(); n != 0 {
		t.Errorf("%d copies are taken where one's code is there twice, want none", n)
	}
	if !planted.Due(t) {
		return
	}
	PlantCopyTwice = true
	defer func() { PlantCopyTwice = false }()
	if n := taken(); n != 2 {
		t.Errorf("with that unread the claim false of 2^20 is to be taken with the others, got %d", n)
	}
}
