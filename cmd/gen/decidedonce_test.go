package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PROGRAM'S LOOPS ARE SEARCHED ONCE (ir/heads.go): what the first decision found of them, made on the copy whose marks carry their calls' arguments, is asked by the entry's, and by each decision before the verdict as by those after. The program is the
// same, and more of the asked hold than without. THE PLANTED FAULTS, each a part left out: PlantVerdictsHeadsUnasked, PlantCopysHeadsUnread. And whether a loop inside another ends is asked where the outer has settled, or by who reads it
// before, not in each of its rounds: PlantHaltsAskedEachRound.
func TestAProgramsLoopsAreSearchedOnce(t *testing.T) {
	const src = `fn sum(t ∈ Array(0..99), n ∈ 0..len(t)) (Int) { loop i = 0, s = 0 { i < n -> again(i + 1, (s + t[i]) mod 1000); else -> s } }
export fn f(t ∈ Array(0..99), m ∈ 0..50) (Int) where len(t) <= 1000 {
    loop k = 0, r = 0 { k < m -> again(k + 1, (sum(t, len(t)) + r) mod 1000); else -> r }
}
`
	defer func(was bool) { ir.NoCache, ir.HeadsAsked = was, nil }(ir.NoCache)
	ir.NoCache = true
	asked := func() (string, int) {
		held := 0
		ir.HeadsAsked = func(ok bool) {
			if ok {
				held++
			}
		}
		out, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
		ir.HeadsAsked = nil
		if err != nil {
			t.Fatal(err)
		}
		return out, held
	}
	text, n := asked()
	if n == 0 {
		t.Fatal("no invariant was asked, so the test sees nothing")
	}
	if !planted.Due(t) {
		return
	}
	ir.EndsAsked.Zero()
	asked()
	once := ir.EndsAsked.Get()
	ir.PlantHaltsAskedEachRound = true
	ir.EndsAsked.Zero()
	each, _ := asked()
	ir.PlantHaltsAskedEachRound = false
	if again := ir.EndsAsked.Get(); again <= once || once == 0 || each != text {
		t.Errorf("asked in each round, %d proofs that a loop ends; left to who reads it %d, want fewer, and one program: %v", again, once, each == text)
	}
	for name, p := range map[string]*bool{"the verdict's": &ir.PlantVerdictsHeadsUnasked, "the copy's": &ir.PlantCopysHeadsUnread} {
		*p = true
		text2, n2 := asked()
		*p = false
		if n2 >= n {
			t.Errorf("without %s, %d invariants held where asked; with it %d, want more", name, n2, n)
		}
		if text2 != text {
			t.Errorf("without %s the program is another:\n%s\nwas\n%s", name, text2, text)
		}
	}
}
