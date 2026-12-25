package ir

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// One place, s, an object of the function's own, and calls that ask it and change it.
const sPlace = StateOwn

func sk(k int32) []State { return []State{{sPlace, k}} }

func asks(k int32, arg V) Stmt { return Stmt{Op: OCall, Name: "has", Args: []V{arg}, At: sk(k)} }
func alters(k int32) Stmt      { return Stmt{Op: OCall, Name: "add", At: sk(k), To: sk(k + 1)} }

func yields(ss ...Stmt) *Region { return &Region{Stmts: ss, T: TYield} }

func TestAnOrderIsRightByItsStates(t *testing.T) {
	planted.Beside(t)
	iff := func(to []State, th, el *Region) Stmt { return Stmt{Op: OIf, Sub: []*Region{th, el}, To: to} }
	loop := func(in, to []State, end Term, ss ...Stmt) Stmt { // a loop that leaves, or does ss and goes round
		return Stmt{Op: OLoop, In: in, To: to, Sub: []*Region{{T: TBranch, Then: &Region{T: TBreak}, Else: &Region{Stmts: ss, T: end}}}}
	}
	const f = V(9)
	fn := func(in []State, ss ...Stmt) Stmt {
		return Stmt{Op: OFn, Res: []V{f}, In: in, Sub: []*Region{yields(ss...)}}
	}
	call := func(at, to []State) Stmt { return Stmt{Op: OCall, Name: "each", Args: []V{f}, At: at, To: to} }
	cases := []struct {
		what, why string
		body      []Stmt
	}{
		{"asked, changed, asked", "", []Stmt{asks(0, 1), alters(0), asks(1, 1)}},
		{"asked after the change of what it was before", "reads what (call add)", []Stmt{alters(0), asks(0, 1)}},
		{"changed twice from one state", "reads what (call add)", []Stmt{alters(0), {Op: OCall, Name: "add", At: sk(0), To: sk(2)}}},
		{"one state made twice", "made already", []Stmt{alters(0), {Op: OCall, Name: "add", At: sk(1), To: sk(1)}}},
		{"an arm that changes it", "", []Stmt{iff(sk(5), yields(alters(0)), yields(asks(0, 1))), asks(5, 1)}},
		{"an arm that changes it, unsaid", "does not say so", []Stmt{iff(nil, yields(alters(0)), yields())}},
		{"what an arm made, read after", "reads what (if )", []Stmt{iff(sk(5), yields(alters(0)), yields()), asks(1, 1)}},
		{"the other arm does not see it", "", []Stmt{iff(sk(5), yields(alters(0)), yields(asks(0, 1)))}},
		{"a loop that asks", "", []Stmt{loop(nil, nil, TContinue, asks(0, 1)), asks(0, 1)}},
		{"a loop that changes", "", []Stmt{loop(sk(3), sk(5), TContinue, asks(3, 1), alters(3)), asks(5, 1)}},
		{"a loop that changes, and asks of what was before it", "reads what (loop )", []Stmt{loop(sk(3), sk(5), TContinue, asks(0, 1), alters(3))}},
		{"a loop that changes, and says it of no round", "goes round with a place changed", []Stmt{loop(nil, sk(5), TContinue, alters(0))}},
		{"a loop that changes on its way out, unsaid", "is left with a place changed", []Stmt{loop(nil, nil, TBreak, alters(0))}},
		{"a loop's rounds, and nothing after", "leaves it at none", []Stmt{loop(sk(3), nil, TContinue, alters(3))}},
		{"a function that asks, given to a call", "", []Stmt{fn(nil, asks(0, 1)), call(nil, nil), alters(0)}},
		{"a function that asks, given to a call after a change", "reads what (call add)", []Stmt{fn(nil, asks(0, 1)), alters(0), call(nil, nil)}},
		{"a function that asks what its call changes", "", []Stmt{fn(sk(3), asks(3, 1)), call(sk(0), sk(5)), asks(5, 1)}},
		{"a function that asks of before its call, which changes it", "reads what (fn )", []Stmt{fn(sk(3), asks(0, 1)), call(sk(0), sk(5))}},
		{"a function that changes, and its call does not say so", "is given a function that ends with a place changed", []Stmt{fn(sk(3), alters(3)), call(sk(0), nil)}},
	}
	order := func(ss []Stmt) error { return statesKept(&Func{Name: "f", Body: yields(ss...)}, nil) }
	for _, c := range cases {
		err := order(c.body)
		if (err == nil) != (c.why == "") || err != nil && !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: %v; want %q", c.what, err, c.why)
		}
	}
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"reads what (call add)": &PlantStateUnread, "does not say so": &PlantStateUnsaid, "made already": &PlantStateMadeTwice} {
		*p = true
		seen := false
		for _, c := range cases {
			seen = seen || c.why == name && order(c.body) == nil
		}
		*p = false
		if !seen {
			t.Errorf("the fault is not seen: %s", name)
		}
	}
}
