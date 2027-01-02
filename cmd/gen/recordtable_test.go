package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE THAT A PLACE HOLDS, WHOLE OR A PART OF A RECORD, IS WRITTEN IN PLACE: one table made, where its store was into a new copy, at each round of a loop, or after each choice that had written it on one way.
func TestARecordsTableIsWrittenInPlace(t *testing.T) {
	planted.Beside(t)
	const head = `set List = record { t ∈ Array(Int), n ∈ Nat }
fn four(k ∈ Int) (l ∈ List) ensure len(l.t) == 4 { record { t : array { k * i : i ∈ 0..3 }, n : 0 } }
fn table(k ∈ Int) (t ∈ Array(Int)) ensure len(t) == 4 { array { k * i : i ∈ 0..3 } }
fn put(b ∈ Array(Int) inout, i ∈ Nat, x ∈ Int) () where i < len(b) { b[i] := x }
fn mark(l ∈ List inout, i ∈ Nat, x ∈ Int) () where i < len(l.t) { put(l.t, i, x) }
fn odd(l ∈ List inout, i ∈ Nat, x ∈ Int) () where i < len(l.t) { if i % 2 == 1 { mark(l, i, x) } else { () } }
export fn f(k ∈ 0..99, c ∈ 0..9) (Int) {
`
	made := func(body string) int {
		out, err := genGo(t, head+body+"\n}\n")
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(out, "make(")
	}
	const (
		round = `    var l := four(k)
    loop i = 0 { i >= 4 -> (); else -> { mark(l, i, i); again(i + 1) } }
    l.t[0] + l.t[3]`
		way = `    var l := four(k)
    if c > 3 { l.t[0] := 1 } else { () }
    l.t[1] := 2
    l.t[0] + l.t[1] + l.t[2]`
		called = `    var l := table(k)
    if c > 3 { put(l, 0, 1) } else { () }
    put(l, 1, 2)
    l[0] + l[1] + l[2]`
		// lent to a function that only lends it on, which writes on one way of its own
		onward = `    var l := four(k)
    loop i = 0 { i >= 4 -> (); else -> { odd(l, i, i); again(i + 1) } }
    l.t[0] + l.t[3]`
		given = `    var l := four(k)
    l.t[0] := 1
    l.t := table(l.t[0] + c)
    loop i = 0 { i >= 4 -> (); else -> { l.t[i] := i; again(i + 1) } }
    l.t[0] + l.t[3]`
	)
	for body, want := range map[string]int{round: 1, way: 1, called: 1, onward: 1, given: 2} {
		if n := made(body); n != want {
			t.Errorf("%d tables made and not %d:\n%s", n, want, body)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant *bool
		name  string
		body  string
		want  int
	}{{&eval.PlantWriteUnforeseen, "PlantWriteUnforeseen", way, 1}, {&eval.PlantWriteUnforeseen, "PlantWriteUnforeseen", called, 1}} {
		*c.plant = true
		if n := made(c.body); n <= c.want {
			t.Errorf("%s: %d tables made, no more than without it:\n%s", c.name, n, c.body)
		}
		*c.plant = false
	}
	// and a loop that is given the part by a function: what it is of is known in the loop where its copy is made in front of it, and a queue's set was asked of who took from it
	desk, err := os.ReadFile("../../examples/containers/desk.oro")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := genGo(t, string(desk)); err != nil {
		t.Error(err)
	}
	eval.PlantPartOwnEachRound = true
	if _, err := genGo(t, string(desk)); err == nil {
		t.Error("PlantPartOwnEachRound: the queue in a loop is compiled as with the rule")
	}
	eval.PlantPartOwnEachRound = false
}
