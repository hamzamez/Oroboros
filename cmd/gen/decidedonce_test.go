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

// A TEXT HAS NO END TO FIND (fact.open): a loop that builds one, or fills a table of texts or of truths, is asked its invariant in the next decision as any other. Its text's fact says nothing, and was taken for a number whose ends are not known, so that such a loop, and all inside it, was searched from nothing in
// every decision: half the time of a program of two hundred lines. An end of a number not known is searched for still. PlantTextsEndOpen.
func TestATextHasNoEndToFind(t *testing.T) {
	const src = `use int
export fn f(n ∈ 0..50) (String) {
    var seen := array { false : _ ∈ 0..50 }
    loop i = 0, s = "" {
        i < n -> {
            k = loop j = 0, k = 0 { j < 40 -> again(j + 1, (k + i) mod 100); else -> k }
            seen[i] := k > 50
            again(i + 1, if seen[i] { s } else { s ++ int.decimal(k) })
        }
        else -> s
    }
}
`
	defer func(was bool) { ir.NoCache, ir.HeadsAsked = was, nil }(ir.NoCache)
	ir.NoCache = true
	asked := func() (string, int64) {
		ir.BodiesMade.Zero()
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
		if held == 0 {
			t.Fatal("no invariant was asked, so the test sees nothing")
		}
		return out, int64(ir.BodiesMade.Get())
	}
	text, n := asked()
	if !planted.Due(t) {
		return
	}
	ir.PlantTextsEndOpen = true
	text2, n2 := asked()
	ir.PlantTextsEndOpen = false
	if n2 < n*5/4 {
		t.Errorf("a text taken for a number: %d bodies evaluated, against %d, want a quarter more", n2, n)
	}
	if text2 != text {
		t.Errorf("the program is another:\n%s\nwas\n%s", text2, text)
	}
}

// A VALUE OF THE HOST'S OWN HAS NONE EITHER: a loop that hands on a line of a file, or a handle, was searched in every decision, and all inside it. PlantHostValuesEndOpen.
func TestAHostsValueHasNoEndToFind(t *testing.T) {
	const src = `use go
export fn f(n ∈ 0..50, s ∈ go.bytestring, u ∈ go.bytestring) (go.bytestring) {
    loop i = 0, r = s {
        i < n -> {
            k = loop j = 0, k = 0 { j < 40 -> again(j + 1, (k + i) mod 100); else -> k }
            again(i + 1, if k > 50 { r } else { u })
        }
        else -> r
    }
}
`
	defer func(was bool) { ir.NoCache = was }(ir.NoCache)
	ir.NoCache = true
	asked := func() (string, int64) {
		ir.BodiesMade.Zero()
		out, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return out, int64(ir.BodiesMade.Get())
	}
	text, n := asked()
	if !planted.Due(t) {
		return
	}
	ir.PlantHostValuesEndOpen = true
	text2, n2 := asked()
	ir.PlantHostValuesEndOpen = false
	if n2 < n*5/4 {
		t.Errorf("a host's value taken for a number: %d bodies evaluated, against %d, want a quarter more", n2, n)
	}
	if text2 != text {
		t.Errorf("the program is another:\n%s\nwas\n%s", text2, text)
	}
	t.Logf("%d bodies, %d with the fault", n, n2)
}
