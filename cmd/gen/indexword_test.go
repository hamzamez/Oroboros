package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// AN INDEX IS A WORD BY ITS OBLIGATION (indexword-2026-12-23): it is proven in [0, len(b)), whatever the interval of the sum it is. Beside each such index, one not proven, refused as an index and
// not for its word; and a size, which is asked of no table, is refused by its interval as before.
func TestAnIndexIsAWordByItsObligation(t *testing.T) {
	const head = "export fn pick(b ∈ Array(0..255), at ∈ 0..2^63-1, p ∈ 0..2^32) (Int) "
	apart := head + "{ if at <= len(b) && 3 * p < len(b) - at { b[at + 3 * p] } else { 0 } }"
	logicAsk(t, []logicCase{
		{"the room left asked", apart, ""},
		{"the sum asked", head + "{ if at + 3 * p < len(b) { b[at + 3 * p] } else { 0 } }", ""},
		{"a store", "export fn put(n ∈ 1..100, at ∈ 0..2^63-1, p ∈ 0..2^32) (Array(0..9)) { var b := array { 0 : _ ∈ 0..n-1 }; if at + p < n { b[at + p] := 7 } else { () }; b }", ""},
		{"one past", head + "{ if at <= len(b) && 3 * p <= len(b) - at { b[at + 3 * p] } else { 0 } }", "at + 3 * p < len(b) does not follow"},
		{"nothing asked", head + "{ b[at + 3 * p] }", "is an indexing"},
		{"a size", "export fn make(at ∈ 0..2^63-1, p ∈ 0..2^32) (Array(0..9)) { array { 0 : _ ∈ 0..at+p } }", "a size"},
	})
	logicPlanted(t, &ir.PlantIndexByInterval, "the index's interval asked", apart, "an index is [0, ")
}
