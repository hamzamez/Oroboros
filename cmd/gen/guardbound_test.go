package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A GUARD IS WHAT A TURN LEAVES OF IT (ir/invariant.go's guardBounds): after `i < n` and i + 3, i ≤ n + 2. Each program asks it where the claim itself names nothing of the loop, so the claim is no candidate, and only the guard says the bound.
func TestAGuardIsWhatATurnLeavesOfIt(t *testing.T) {
	planted.Beside(t)
	past := func(loop, bound string) string {
		return "fn on(i ∈ Nat, n ∈ Nat) (j ∈ Nat) where i < n ensure i < j && j <= n { if i % 3 == 1 { n } else { i + 1 } }\n" +
			"export fn f(n ∈ 0..1000, m ∈ 1..1000) (Int) { r = " + loop + "\n if " + bound + " { assert 1 == 2; 0 } else { r } }\n"
	}
	const three = "loop i = 0 { i < n -> again(i + 3); else -> i }"
	logicAsk(t, []logicCase{
		{"by one", past("loop i = 0 { i < n -> again(i + 1); else -> i }", "r > n"), ""},
		{"by three", past(three, "r > n + 2"), ""},
		{"by three, and one less", past(three, "r > n + 1"), "1 == 2"},
		{"by one or by three", past("loop i = 0 { i >= n -> i; i % 2 == 0 -> again(i + 3); else -> again(i + 1) }", "r > n + 2"), ""},
		{"down by two", past("loop i = 1000 { i > n -> again(i - 2); else -> i }", "r < n - 1"), ""},
		{"down by two, and one less", past("loop i = 1000 { i > n -> again(i - 2); else -> i }", "r < n"), "1 == 2"},
		{"where it is not the end", past("loop i = 0 { i == n -> i; else -> again(i + 1) }", "r > n"), ""},
		{"by what a function says", past("loop i = 0 { i < n -> again(on(i, n)); else -> i }", "r > n"), ""},
		{"by one of two that move", past("loop i = 0, k = 0 { i + k < n -> again(i + 1, k + 1); else -> i + k }", "r > n + 1"), ""},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantGuardUnmoved, "the guard as it was before the turn", past(three, "r > n + 2"), "1 == 2")
}

// ONE THAT IS SET IS AT MOST ANOTHER (ir/invariant.go's candidates): a command line's backslashes pending are among the bytes written, both set anew at a quote, and no comparison names the two.
func TestOneThatIsSetIsAtMostAnother(t *testing.T) {
	planted.Beside(t)
	const src = `export fn f(b ∈ Array(0..255)) (Int) where len(b) <= 1000 {
    var o := array { 0 : _ ∈ 0..len(b) }
    loop i = 0, k = 0, ns = 0 {
        i >= len(b) -> o[0]
        b[i] == 92 -> { o[k] := 92; again(i + 1, k + 1, ns + 1) }
        b[i] == 34 -> { o[k - ns + ns / 2] := 34; again(i + 1, k - ns + ns / 2 + 1, 0) }
        else -> { o[k] := b[i]; again(i + 1, k + 1, 0) }
    }
}
`
	logicAsk(t, []logicCase{
		{"the backslashes are of what is written", src, ""},
		{"one less than those", strings.Replace(src, "o[k - ns + ns / 2] := 34", "o[k - ns - 1] := 34", 1), "o[k - ns - 1] := … is a store, defined only on its table's domain, and 0 <= k - ns - 1 does not follow"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantDifferenceUnasked, "with nothing asked of the difference", src, "0 <= k - ns + ns / 2")
}
