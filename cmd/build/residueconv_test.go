package build

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// A CONSTANT IS ITS RESIDUE WHERE IT IS CONVERTED (gauntlet/results/readonce-2026-12-03.md): once a value is written where it is
// read, Go meets constants it met only as variables before, and Go converts a variable by its residue but a constant exactly,
// refusing one outside the type. Two of the differential's programs, driven at literal inputs as the differential drives them:
//   - codecs: 3735928559 >> (8·k) written inside byte(…) is, by Go's shift rule, a byte's; the constant takes the shift's type;
//   - double-word: a folded constant's digits, uint64(c >> 63) of c = −2⁶³, are computed, its residue and its sign's extension.
//
// Each answers on Go as on the JVM; each rule's switch makes Go refuse to build it.
func TestAConstantIsItsResidueWhereItIsConverted(t *testing.T) {
	// the differential's drivers (gauntlet/differential/run.go): each target's own print
	drivers := map[string][2]string{"go": {"use go\nuse go/fmt\n", "fmt.Println"}, "java": {"use java\nuse java/System as sys\n", "sys.out_println"}}
	drive := func(file, call, tg string) string {
		src, err := os.ReadFile("../../gauntlet/differential/cases/" + file)
		if err != nil {
			t.Fatal(err)
		}
		return drivers[tg][0] + string(src) + "\nexport fn main() {\n    " + drivers[tg][1] + "(" + call + ")\n}\n"
	}
	cases := []struct {
		name, file, call string
		plant            *bool
	}{
		{"codecs", "codecs.oro", "run(7)", &golang.PlantShiftConstantUntyped},
		{"double-word", "double-word.oro", "run(1)", nil}, // its fault, golang.PlantConstantConvertedExactly, meets no program on the evaluator (5(e1))
	}
	for _, c := range cases {
		gow, err := runOn(t, drive(c.file, c.call, "go"), "go")
		jvm, err2 := runOn(t, drive(c.file, c.call, "java"), "java")
		if err != nil || err2 != nil || gow != jvm || gow == "" {
			t.Errorf("%s: Go %q (%v), the JVM %q (%v): want the same answer", c.name, gow, err, jvm, err2)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range cases {
		if c.plant == nil {
			continue
		}
		*c.plant = true
		_, err := runOnMayFail(t, drive(c.file, c.call, "go"), "go")
		*c.plant = false
		if err == nil || !strings.Contains(err.Error(), "go build") { // Go's message (an overflowing constant) is its output
			t.Errorf("%s: with its rule switched off, Go should refuse a constant outside its type, so the witness can fail: %v",
				c.name, err)
		}
	}
}
