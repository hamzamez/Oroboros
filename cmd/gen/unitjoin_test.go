package main

import (
	"fmt"
	"strings"
	"testing"

	"oroboros/core"
)

// A STATEMENT'S CONDITIONAL IS A JOIN (core/unitjoin.go): what follows it is one continuation, so n in a row are n and not
// 2ⁿ. With the unit's eliminator pushed into each arm, eight were 1,541 lines of Go.
func TestAStatementsConditionalIsAJoin(t *testing.T) {
	src := func(n int) string {
		var b strings.Builder
		b.WriteString("use io\nexport fn f(n ∈ 0..1000) (Int) {\n")
		for i := 1; i <= n; i++ {
			fmt.Fprintf(&b, "    if n > %d { ignore(io.print_int(%d)) } else { () }\n", i, i)
		}
		b.WriteString("    n\n}\n")
		return b.String()
	}
	lines := func(n int) int {
		text, err := onGo(t, src(n))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(text, "\n")
	}
	two, four, sixteen := lines(2), lines(4), lines(16)
	if d := four - two; sixteen-four != 6*d {
		t.Errorf("2, 4 and 16 conditionals are %d, %d and %d lines: want as many more for each", two, four, sixteen)
	}
	if text, _ := onGo(t, src(2)); strings.Contains(text, "else") {
		t.Errorf("an arm that does nothing is printed:\n%s", text)
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantUnitPushed = true
	defer func() { core.PlantUnitPushed = false }()
	if n := lines(8); n < 1000 {
		t.Errorf("with the continuation pushed into each arm eight are %d lines: the case cannot fail", n)
	}
}
