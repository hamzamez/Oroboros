package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// AN `if` WHOSE VALUE IS IN THE DOUBLE WORD IS A JOIN (docs/eshapes-research.md §1; cmd/build's TestAnIfInTheDoubleWordIsAJoin
// runs it): at an export over full words, x = a + b or a − b read back by x / 2 compiles on Go, the JVM and windows, held in E,
// no integer of any size; without the join it is computed in them.
func TestAnIfInTheDoubleWordIsAJoinAtAnExport(t *testing.T) {
	const src = "export fn g(a ∈ -2^63..2^63-1, b ∈ -2^63..2^63-1, k ∈ 0..1) (-2^63..2^63-1) {\n" +
		"    x = if k == 0 { a + b } else { a - b }\n" +
		"    x / 2\n" +
		"}\n"
	for _, tg := range []string{"go", "java", "windows"} {
		code, err := surfaceGen(t, tg, map[string]string{"p.oro": src})
		if err != nil || strings.Contains(code, "math/big") || strings.Contains(code, "BigInteger") {
			t.Errorf("%s: want the join in the double word, got %v\n%s", tg, err, code)
		}
	}
	ir.PlantDoubleNoIfJoins = true
	code, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
	ir.PlantDoubleNoIfJoins = false
	if err == nil && !strings.Contains(code, "math/big") {
		t.Error("with PlantDoubleNoIfJoins, the export should be computed in integers of any size, so the witness can fail")
	}
}
