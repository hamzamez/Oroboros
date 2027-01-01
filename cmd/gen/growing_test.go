package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A TABLE THAT GROWS IS NOT COPIED AT EACH STORE. `if n >= len(t) { t := array { … } }` gave the `var` a value where it held a buffer, the two joined were a value, and each store after them was into a new copy: 40,000 stores took 1.15 s on Go, and 0.06. The larger
// table is made by a rule or by a function; either is one table more, and no other is made. A table something else holds is still copied before it is written.
func TestATableThatGrowsIsNotCopied(t *testing.T) {
	src := func(larger string) map[string]string {
		return map[string]string{"p.oro": `fn longer(t ∈ Array(0..9), n ∈ Nat) (r ∈ Array(0..9)) where n <= len(t) ensure len(r) > n {
    var u := array { 0 : _ ∈ 0..2 * len(t) }
    loop i = 0 { i >= n -> (); else -> { u[i] := t[i]; again(i + 1) } }
    u
}
export fn grown(k ∈ 0..1000, a ∈ Array(0..9)) (Array(0..9)) {
    var t := array { 0 : _ ∈ 0..0 }
    loop i = 0 {
        i >= k -> ()
        else -> {
            if i >= len(t) && i <= len(t) { t := ` + larger + ` } else { () }
            if i < len(t) { t[i] := i % 7 } else { () }
            again(i + 1)
        }
    }
    t
}
`}
	}
	made := func(larger string) int {
		out, err := surfaceGen(t, "go", src(larger))
		if err != nil {
			t.Fatal(err)
		}
		_, body, ok := strings.Cut(out, "\nfunc GenGrown(")
		if !ok {
			t.Fatalf("no function to read in\n%s", out)
		}
		return strings.Count(body, "make([]") + strings.Count(body, "append([]") // a copy is an append (copyfree-2027-01-01)
	}
	const rule, fun = "array { if k < i { t[k] } else { 0 } : k ∈ 0..2 * len(t) }", "longer(t, i)"
	for _, larger := range []string{rule, fun} {
		if n := made(larger); n != 2 {
			t.Errorf("t := %s: %d tables are made in it, want the first and the larger", larger, n)
		}
	}
	if n := made("a"); n != 2 {
		t.Errorf("t := a: %d tables are made in it, want the first, and a's copy where it is written", n)
	}
	for _, f := range []struct {
		plant  *bool
		larger string
	}{{&eval.PlantAssignedIsAValue, rule}, {&eval.PlantPromisedIsCopied, fun}} {
		planting(t, []*bool{f.plant}, func() {
			if n := made(f.larger); n <= 2 {
				t.Errorf("t := %s: with its fault %d tables are made, so this test sees nothing", f.larger, n)
			}
		})
	}
}
