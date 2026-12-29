package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// TestARangeIsOfATablesEntries: what is known of every entry of a table is known of no index past its end. Known there, a table written whole was at least 61 where the zeros it was made with had stayed, and from that any
// claim followed: the letters of any text were below 128 (wholefill-2026-12-29).
func TestARangeIsOfATablesEntries(t *testing.T) {
	const src = `use base64
export fn f(x ∈ Array(0..255), s ∈ String) (String) where len(x) <= 2^40 && len(utf8_encode(s)) == 64 {
    t = utf8_encode(s)
    y = base64.encode_by(x, fn(d) { t[d] })
    ascii(y, 0, len(y))
}
`
	const why = "argument 1 of ascii is in Array(0..127), which is not proven here"
	logicAsk(t, []logicCase{{"letters of any text", src, why}})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &ir.PlantRangePastItsEnd, "a range past its table's end", src, "")
}
