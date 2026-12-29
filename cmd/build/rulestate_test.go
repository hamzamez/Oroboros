package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE BY A RULE IS OF THE STATE IT IS BOUND IN (ADR 0253, ruleAt): in a claim, and as a table of products, which each read its places as they had become.
func TestARuleIsOfWhereItWasMadeInAClaim(t *testing.T) {
	planted.Beside(t)
	in := func(rest string) string {
		return "use io\nuse os\nexport fn main() () { a = len(os.Args()); var x := a; " + rest + " }\n"
	}
	later := in("t = array { x + k : k ∈ 0..3 }; x := a + 50; assert t[0] == a + 50; io.print_int(t[0])")
	then := in("t = array { x + k : k ∈ 0..3 }; x := a + 50; assert t[0] == a; u = alloc(t); assert ∀ k ∈ 0..3 : u[k] == a + k; io.print_int(u[2])")
	pairs := in("t = array { (x, x + k) : k ∈ 0..3 }; x := a + 50; u = alloc(t); (p, q) = u[2]; io.print_int(p); io.print_int(q)")
	// what the buffer was filled with is said of the record it was read from, before the store
	const record = `use io
use os
fn f(l ∈ record { items ∈ Array(Int), size ∈ Nat } inout, x ∈ Int) () where l.size < len(l.items) && l.size < 2^20
    ensure ∀ k ∈ 0..l.size - 1 : l'.items[k] == l.items[k]
{
    l.items := array { if i < l.size { l.items[i] } else { x } : i ∈ 0..l.size }
    l.items[l.size] := x
}
export fn main() () { b = len(os.Args()); var l := record { items : array { 7 : _ ∈ 0..15 }, size : 2 }; f(l, b); io.print_int(l.items[1]); io.print_int(l.items[2]) }
`
	const isFalse = "!an `assert` is false: t(0) == a + 50"
	answersOn(t, later, isFalse, "go", "windows")
	answersOn(t, then, "3", "go", "windows")
	answersOn(t, pairs, "1 3", "go", "windows")
	answersOn(t, record, "7 1", "go", "windows")

	if !planted.Due(t) {
		return
	}
	sees := func(what string, p *bool, src, now string) {
		t.Helper()
		*p = true
		defer func() { *p = false }()
		if got, ok := answeredOn(t, src, now, "go"); !ok {
			t.Errorf("%s: %s, where %s is expected of it", what, got, now)
		}
	}
	sees("a claim reads the places as they are", &eval.PlantRuleReadsNowInClaims, later, "1")
	sees("and the record's old entries as they are", &eval.PlantRuleReadsNowInClaims, record, "!does not establish its `ensure`")
	sees("a table of products reads them as they are", &eval.PlantProductsRuleReadsNow, pairs, "51 53")
}
