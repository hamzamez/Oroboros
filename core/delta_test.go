package core

import (
	"fmt"
	"strings"
)

// deltaTower is n definitions, each applying the one below it on both arms of a
// conditional: its normal form has one node, and reduced afresh at every
// occurrence it costs 2ⁿ.
func deltaTower(n int) string {
	var b strings.Builder
	b.WriteString("f0 = fn(c, x) { x }\n")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "f%d = fn(c, x) { if c { f%d(c, x) } else { f%d(x, x) } }\n", i, i-1, i-1)
	}
	fmt.Fprintf(&b, "t = fn(c, x) { f%d(c, x) }\n", n)
	return b.String()
}
