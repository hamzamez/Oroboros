package main

import (
	"os/exec"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/ir"
)

// A BUFFER OF PRODUCTS, OR A MAP OF THEM, WRITTEN IN AN ARM (ADR 0198; finding 210): what a conditional or a loop hands on is a
// version of it, its arity and its records' labels read off the tails, one value or a component of several.
func TestABufferOfProductsWrittenInAnArm(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	cases := []struct {
		what, src, want string
		plant           *bool
		refused         string
	}{
		{"a tuple stored in one arm", `export fn f(n ∈ 0..9) (Int) {
    var qs := array { (k, 2 * k) : k ∈ 0..9 }
    if n == 3 { qs[n] := (5, 6) } else { () }
    qs[n][0] * 10 + qs[n][1]
}
`, "56", &emit.PlantArmsHandNothing, "whose operator is an application"},
		{"a record stored in one arm beside another cell", `export fn f(n ∈ 0..9) (Int) {
    var qs := array { record { x : k, y : 2 * k } : k ∈ 0..9 }
    var a := 0
    if n == 3 { qs[n].x := 5; a := 2 } else { () }
    qs[n].x * 100 + qs[n].y * 10 + a
}
`, "562", &emit.PlantArmsHandNothing, "whose operator is an application"},
		{"records swapped in a loop beside other cells", `export fn f(n ∈ 0..9) (Int) {
    var b := 1
    var r := record { x : 3, y : 4 }
    var qs := array { record { x : k, y : 2 * k } : k ∈ 0..9 }
    loop i = 0 {
        i >= 4 -> ()
        else -> { qs[i], qs[b mod 10] := qs[b mod 10], qs[i]; b := (b + 1) mod 97; r.x := b; again(i + 1) }
    }
    qs[0].x * 100 + qs[4].y * 10 + r.x
}
`, "105", &core.PlantProductUnshaped, "record labels are not known"},
		{"a map of tuples written in one arm", `export fn f(n ∈ 0..9) (Int) {
    var m := map(8)
    m[1] := (4, 5)
    if n == 3 { m[2] := (6, n) } else { () }
    case m[2] { 'some((x, y)) -> x * 10 + y; 'none -> 0 }
}
`, "63", &emit.PlantArmsHandNothing, ""},
		{"a buffer of records and a number above the word", `use io
export fn f(n ∈ 0..9) (Int) {
    var qs := array { record { x : k, y : 2 * k } : k ∈ 0..9 }
    ignore(io.print_int(n))
    qs[n].x + qs[n].y
}
`, "3 9", &ir.PlantClaimUnflattened, "2 values where one is wanted"},
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	for _, c := range cases {
		if got, err := onNode(t, c.src); err != nil || got != c.want {
			t.Errorf("%s: %q, %v; want %s", c.what, got, err, c.want)
		}
		*c.plant = true
		_, err := onNode(t, c.src)
		*c.plant = false
		if err == nil || !strings.Contains(err.Error(), c.refused) {
			t.Errorf("%s: under its fault %v; want a refusal saying %q", c.what, err, c.refused)
		}
	}
}
