package gen

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CHOICE OF PAIRS IS JOINED, AND WHAT FOLLOWS IT WRITTEN ONCE (eval.go's App; pairsjoined-2026-12-30): `(p, q) = if c { … } else { … }` put the rest of the block into each arm, so n such lines were 2ⁿ copies of the last.
func TestAChoiceOfPairsIsJoined(t *testing.T) {
	planted.Beside(t)
	lines := func(n int, arms func(i int) (string, string)) string {
		var b strings.Builder
		b.WriteString("export fn f(b ∈ 0..1000) (Int) {\n    p0 = b\n")
		for i := 1; i <= n; i++ {
			x, y := arms(i)
			fmt.Fprintf(&b, "    (p%d, q%d) = if b %% %d == 0 { %s } else { %s }\n", i, i, i+1, x, y)
		}
		fmt.Fprintf(&b, "    p%d + q%d\n}\n", n, n)
		return b.String()
	}
	plain := func(i int) (string, string) {
		return fmt.Sprintf("(p%d %% 1000 + %d, 1)", i-1, i), fmt.Sprintf("(p%d %% 1000, 2)", i-1)
	}
	// an arm that is a block, and one that is a choice of its own
	deep := func(i int) (string, string) {
		x, y := plain(i)
		return "z = b + " + fmt.Sprint(i) + "; if z % 7 == 0 { (z, 3) } else { " + x + " }", y
	}
	for _, c := range []struct {
		what string
		arms func(int) (string, string)
	}{{"two pairs", plain}, {"a block and a choice in an arm", deep}} {
		few, err := onGo(t, lines(4, c.arms))
		many, err2 := onGo(t, lines(8, c.arms))
		if err != nil || err2 != nil {
			t.Fatalf("%s: %v, %v", c.what, err, err2)
		}
		if a, b := strings.Count(few, "\n"), strings.Count(many, "\n"); b > 3*a {
			t.Errorf("%s: 4 lines are %d of Go and 8 are %d", c.what, a, b)
		}
	}
	// what takes a variant apart is decided in each arm, by its constructor, and nothing is left of it
	code, err := onGo(t, "set M = 'full(0..1000) ∪ 'empty\nexport fn f(b ∈ 0..1000) (Int) { case (if b > 5 { 'full(b) } else { 'empty }) { 'full(x) -> x; 'empty -> 0 } }\n")
	if err != nil || strings.Count(code, "if ") != 1 {
		t.Errorf("a case of a choice of constructors: %v\n%s", err, code)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantPairsArmsCopied = true
	defer func() { eval.PlantPairsArmsCopied = false }()
	if many, err := onGo(t, lines(8, plain)); err != nil || strings.Count(many, "\n") < 1000 {
		t.Errorf("with the rest copied into each arm, eight lines are to be a thousand of Go, so the witness can fail: %v, %d", err, strings.Count(many, "\n"))
	}
}
