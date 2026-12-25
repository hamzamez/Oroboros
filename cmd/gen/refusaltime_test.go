package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A REFUSAL ASKS OF ONE CLAIM (refusaltime-2026-12-13): which part of it fails, and whether it is false. Each was asked by proving the whole function again, so a function of n claims
// asked n more for each, and their loops' invariants searched with them. The refusal is the same either way.
func TestARefusalAsksOneClaim(t *testing.T) {
	src := "fn need(a ∈ Int, b ∈ Int) (Int) where a >= 0 && b <= a && b >= 5 { a - b }\nexport fn f(t ∈ Array(0..9), k ∈ 0..100) (Int) where len(t) == 10 {\n" +
		strings.Repeat("    assert k * 2 <= 200\n", 12) + "    need(k, k % 4)\n}\n"
	ask := func() (int, string) {
		ir.ClaimsAsked.Zero()
		_, err := genGo(t, src)
		if err == nil {
			t.Fatal("need's b >= 5 should be refused")
		}
		return ir.ClaimsAsked.Get(), err.Error()
	}
	one, said := ask()
	ir.PlantEveryClaimAsked = true
	all, same := ask()
	ir.PlantEveryClaimAsked = false
	if one >= all || all < 2*one {
		t.Errorf("%d claims asked, and %d with the function proven again for each question: want less than half", one, all)
	}
	if said != same {
		t.Errorf("the refusal changed:\n%s\n%s", said, same)
	}
}

// A REFUSAL IS DECIDED ONCE WHERE ONE ANSWER IS GIVEN, AND EXPLAINED WHERE IT IS TOLD (the raylib session's wall 8). On windows an entry is staged, decided, and staged again with its definitions kept; and compiled
// again without the size dial, whose refusal is the program's: a refused program was proven four times over, and why it is refused was sought in each. The refusal is the same whichever way.
func TestARefusalIsDecidedOnce(t *testing.T) {
	src := "fn put(b ∈ Array(0..99) inout, i ∈ 0..9, k ∈ 0..99) where len(b) == 10 { b[i] := k }\nexport fn f(m ∈ 0..95) (Int) {\n    var b := array { 0 : _ ∈ 0..9 }\n" +
		"    loop i = 0 { i >= 10 -> (); else -> { put(b, i, m + i); again(i + 1) } }\n    put(b, 3, 7)\n    b[3]\n}\n"
	ask := func(p *bool) (int, string) {
		ir.HardTries.Zero()
		if p != nil {
			*p = true
			defer func() { *p = false }()
		}
		_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
		if err == nil {
			t.Fatal("m + i is in 0..104, and put's k in 0..99")
		}
		return ir.HardTries.Get(), err.Error()
	}
	once, said := ask(nil)
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"decided again": &eval.PlantRefusedAgain, "explained to nobody": &eval.PlantUntoldExplained} {
		if n, same := ask(p); n <= once || same != said {
			t.Errorf("%s: %d attempts beside %d, and it says\n%s\nand\n%s", name, n, once, same, said)
		}
	}
}

// AN EXPLANATION COSTS NO MORE THAN WHAT IT EXPLAINS: the statements before a claim are asked about until as many attempts are made as the proof took, and a claim is asked to be false of the invariants found.
func TestAnExplanationCostsNoMore(t *testing.T) {
	defer ir.ExplainLeast(ir.ExplainLeast(1))
	ask := func(src string) (int, string) {
		ir.HardTries.Zero()
		_, err := genGo(t, src)
		if err == nil {
			t.Fatal("accepted")
		}
		return ir.HardTries.Get(), err.Error()
	}
	const head = "export fn f(n ∈ 0..9, m ∈ 0..9) (Int) {\n    var b := array { 0 : _ ∈ 0..9 }\n    loop i = 0 { i >= 10 -> (); else -> { b[i] := i; again(i + 1) } }\n"
	stores := strings.Repeat("    b[n] := m\n    b[m] := n\n", 4)
	for _, c := range []struct{ what, claim, says string }{
		{"one that nothing said ended", "b[3] == 8", "does not follow"},
		{"one that is false", "b[3] > 9", "is false"},
	} {
		src := head + stores + "    assert " + c.claim + "\n    b[3]\n}\n"
		few, said := ask(src)
		if !strings.Contains(said, c.says) {
			t.Errorf("%s: it says\n%s", c.what, said)
		}
		if !planted.Due(t) {
			continue
		}
		ir.PlantExplainsForEver = true
		many, all := ask(src)
		ir.PlantExplainsForEver = false
		if few > many || few == many && c.says != "is false" || strings.SplitN(said, "\n", 2)[0] != strings.SplitN(all, "\n", 2)[0] {
			t.Errorf("%s: %d attempts beside %d, and it says\n%s\nand\n%s", c.what, few, many, said, all)
		}
	}
}
