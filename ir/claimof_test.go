package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A SPEC'S SET IS IN ITS TEXT: that its values lie in it, and what it asks of the functions it is given, are read back, or a program proven by them would not be from its text alone (ADR 0038).
func TestASpecsSetIsReadBack(t *testing.T) {
	planted.Beside(t)
	v := func(x string) *Expr { return &Expr{K: EVar, X: x} }
	made := func(of, laws *Prop) string {
		s := &Spec{Name: "f", Params: []string{"n"}, In: Cmp("ge", v("n"), Const(0)), Of: of, Laws: laws}
		s.Body = &Expr{K: EIte, Cond: Cmp("le", v("n"), Const(0)), L: Const(0), R: &Expr{K: ESym, X: "f", Spec: s, Args: []*Expr{Binary(ESub, v("n"), Const(1))}}}
		return claimText(&Claim{P: Cmp("le", &Expr{K: ESym, X: "f", Spec: s, Args: []*Expr{{K: EArg}}}, Const(9)), What: "f(n) <= 9"})
	}
	back := func(text string) string {
		ts, err := core.ReadRaw(text)
		if err != nil || len(ts) != 1 {
			t.Fatalf("%s: %v", text, err)
		}
		c, err := readClaim(ts[0])
		if err != nil {
			return err.Error()
		}
		return claimText(c)
	}
	in, laws := Cmp("le", v(core.ResultName), Const(9)), Cmp("le", v("n"), Const(20))
	seen := map[string]bool{}
	for _, text := range []string{made(nil, nil), made(in, nil), made(in, laws), made(laws, in)} {
		if seen[text] {
			t.Errorf("two of them are written alike: %s", text)
		}
		seen[text] = true
		if got := back(text); got != text {
			t.Errorf("written %s\nread    %s", text, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantSpecsLawsUnwritten = true
	defer func() { PlantSpecsLawsUnwritten = false }()
	if made(in, laws) != made(in, nil) {
		t.Error("what it asks of its functions left out of the text, two specs should have been written alike")
	}
}
