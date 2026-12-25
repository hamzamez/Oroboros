package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// AN OBJECT A CALL LEFT IN A CELL IS AN ANSWER OF ITS, and no declaration says that it is new: another call may change it, and what was asked of it before is not what is asked after (states-2026-12-25).
func TestAnObjectLeftInACellIsAnyones(t *testing.T) {
	planted.Beside(t)
	const reg = `provides go reg {
    pub set L = host "*bytes.Buffer"
    pub fn fill(c ∈ L inout) () { host stmt "reg.Fill(${c})" import "reg" }
    pub fn poke() () { host stmt "reg.Poke()" import "reg" }
    pub fn size(l ∈ L) (0..2^31) pure { host expr "${l}.Len()" }
}
`
	compile := func(between string) error {
		t.Helper()
		_, err := genTree(t, map[string]string{"reg/go.oro": reg, "p.oro": "use reg\nuse go/fmt\nfn same(a ∈ Int, b ∈ Int) where a == b { ignore(fmt.Println(a, b)) }\n" +
			"export fn main() {\n    (v, _) = reg.fill(out reg.L)\n    a = reg.size(v)\n" + between + "    same(a, reg.size(v))\n}\n"})
		return err
	}
	if err := compile(""); err != nil {
		t.Errorf("asked twice, nothing between: %v", err)
	}
	const poked = "    reg.poke()\n"
	if err := compile(poked); err == nil || !strings.Contains(err.Error(), "what it rests on ended at `reg.poke()`") {
		t.Errorf("asked before and after a call that may reach it: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLeftInACellIsNew = true
	defer func() { ir.PlantLeftInACellIsNew = false }()
	if err := compile(poked); err != nil {
		t.Errorf("under PlantLeftInACellIsNew it is to be proven: %v", err)
	}
}
