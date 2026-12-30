package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// STRINGS ARE IN ORDER, and a sort by them is proven one (ADR 0187 item 2, 0231): order.compare_strings promises of its two strings' bytes what order.compare promises of two tables, so where they first differ is
// known and the laws follow as they do there. Each host's own comparison says it, and windows' is proven from its loop.
//
// ｡ (U+FF61) is before 😀 (U+1F600), which UTF-16's order has the other way.
func TestStringsAreInOrder(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use order
use sort

export fn main() {
    ks = array { "pear", "\u{1F600}", "apple", "fig", "\u{E9}lan", "app", "\u{FF61}", "" }
    p = sort.by(array { i : i ∈ 0..len(ks) - 1 }, fn(i, j) { order.compare_strings(ks[i], ks[j]) })
    loop i = 0 { i >= len(p) -> (); else -> { io.print_int(p[i]); again(i + 1) } }
}
`
	const want = "7 5 2 3 0 4 6 1"
	for _, target := range []string{"go", "js", "java", "windows"} {
		if out, err := runOn(t, src, target); err != nil || out != want {
			t.Errorf("%s: printed %q, %v; want %s", target, out, err, want)
		}
	}
	// one that is no order is refused: every string before every other
	bad := strings.Replace(src, "order.compare_strings(ks[i], ks[j])", "order.compare_strings(ks[i], ks[j]) - 1", 1)
	if _, err := runOn(t, bad, "go"); err == nil || !strings.Contains(err.Error(), "sort.by(Int) requires") {
		t.Errorf("a comparison less one is no order: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTablesByWords = true
	_, err := runOn(t, src, "windows")
	ir.PlantTablesByWords = false
	if err == nil || !strings.Contains(err.Error(), "sort.by(Int) requires") {
		t.Errorf("a claim asked at the reads of one of two tables made alike: %v", err)
	}
	for _, f := range []struct {
		name string
		on   *bool
	}{{"a host's bytes of a text apart from the text's", &eval.PlantEncodingApart}, {"a host's promise unread in a claim", &eval.PlantHostPromiseUnread},
		{"a claim's table a name", &ir.PlantClaimsTableNamed}, {"a list of strings another at each reading", &ir.PlantLiteralIntsAlone}} {
		*f.on = true
		_, err := runOn(t, src, "go")
		*f.on = false
		if err == nil {
			t.Errorf("with %s the sort is to be refused, so the fault is seen", f.name)
		}
	}
}
