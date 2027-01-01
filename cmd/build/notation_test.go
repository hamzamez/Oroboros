package build

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A NOTATION'S VALUE IS COMPUTED WHILE COMPILING (ADR 0251): testdata/notation/main.oro's sum is folded by staging, and its
// histogram, which writes a buffer, by the IR's interpreter run on its region: the table is the program's constant data, and a read
// of it at a known index is a constant. effect.oro's notation prints, which no run while compiling may do, and is refused; noblock.oro
// writes a notation's keyword with no block. eval.PlantNotationLeftAsCode leaves the histogram as code; eval.PlantNotationEffectDropped
// takes a static value whatever the region holds, and the print is lost without a word.
func TestANotationIsComputedWhileCompiling(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "notation.exe")
	build := func() (string, string) {
		if err := run("../../targets", "testdata/notation/main.oro", "go", exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		out, err := program(exe, "a", "b").Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")), lastCode
	}
	const want = "21\n18\n3\n2\n10\n58"
	out, code := build()
	if out != want {
		t.Errorf("printed\n%s\nwant\n%s", out, want)
	}
	if !strings.Contains(code, `fmt.Println("3")`) || strings.Contains(code, "for ; ;") {
		t.Errorf("the histogram should be computed while compiling, h[5] a constant and no loop left:\n%s", code)
	}
	refused := func(src, why string) bool {
		err := run("../../targets", "testdata/notation/"+src, "go", filepath.Join(dir, "r.exe"), "../../lib", false, false, "")
		return err != nil && strings.Contains(err.Error(), why)
	}
	if !refused("effect.oro", "which only the program's run makes") {
		t.Error("effect.oro: a notation that prints should be refused, the run meeting the host's call")
	}
	if !refused("noblock.oro", "followed by its block") {
		t.Error("noblock.oro: a notation's keyword with no block should be refused")
	}
	if !planted.Due(t) {
		return
	}
	// the histogram's one loop is closed, so ADR 0250's run after the decision would fold it too: off, the notation's run is the
	// only one left to make it
	ir.ClosedLoopsRun = false
	eval.PlantNotationLeftAsCode = true
	_, code = build()
	eval.PlantNotationLeftAsCode = false
	ir.ClosedLoopsRun = true
	if !strings.Contains(code, "for ; ;") {
		t.Error("under PlantNotationLeftAsCode the histogram should be made at run time")
	}
	eval.PlantNotationEffectDropped = true
	lost := !refused("effect.oro", "which only the program's run makes")
	eval.PlantNotationEffectDropped = false
	if !lost {
		t.Error("under PlantNotationEffectDropped the print should be dropped and the program compiled")
	}
}
