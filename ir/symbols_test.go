package ir

import (
	"reflect"
	"sort"
	"testing"

	"github.com/hamzamez/oroboros/presburger"
)

// A FORMULA'S SYMBOLS ARE KEPT WITH IT (prove.go, symbols and named; image-2026-12-12): what is kept is what walking it gives, a bound variable left
// out and a proposition among them, asked twice or once.
func TestAFormulasSymbolsAreItsOwn(t *testing.T) {
	t.Parallel()
	v := presburger.Var
	fs := []*presburger.Formula{
		presburger.And(presburger.Ge(v("a").Add(v("b"), -1)), presburger.Or(presburger.Prop("p"), presburger.Ge(v("c")))),
		presburger.Forall("a", presburger.Implies(presburger.Ge(v("a")), presburger.Ge(v("a").Add(v("d"), 1)))),
		presburger.Not(presburger.Prop("q")), presburger.And(),
	}
	x := &prover{}
	for round := 0; round < 2; round++ {
		for _, f := range fs {
			want := []string{}
			for s := range f.Free() {
				want = append(want, s)
			}
			sort.Strings(want)
			if got := x.symbols(f); !reflect.DeepEqual(append([]string{}, got...), want) {
				t.Errorf("%s: symbols %v, want %v", f, got, want)
			}
		}
	}
	if got := x.named(fs[0]); len(got) != 1 || got[0] != "p" {
		t.Errorf("%s: named %v, want p alone", fs[0], got)
	}
}
