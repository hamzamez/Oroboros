package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A BLOCK OUT OF A MEMBER OF A FAMILY OVER SETS IS NAMED BY THE FAMILY (ir/outline.go): the member of `sort.by` at Int is `sort.by#[int]`, and a block made a function of its own had that in its name,
// which no symbol of the IR's text has. The text is the printers' whole input (ADR 0038), so what is written is read back.
func TestAMembersFunctionIsNamed(t *testing.T) {
	planted.Beside(t)
	text := func() string {
		dir := t.TempDir()
		at := filepath.Join(dir, "p.ir")
		src, err := os.ReadFile("../../gauntlet/differential/cases/sort-places.oro")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "p.oro"), src, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := compile(Options{Targets: "../../targets", Path: "../../lib", Src: filepath.Join(dir, "p.oro"), Target: "windows", Out: filepath.Join(dir, "p.ll"), IR: at, Name: "p", Package: "gauntlet"}, func() {}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(at)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	good := text()
	if !strings.Contains(good, "sort.by~") {
		t.Fatal("no block of sort.by is a function of its own, so nothing is seen")
	}
	if _, err := ir.Read(good); err != nil {
		t.Errorf("the IR's text is not read back: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantOutlineNamesSets = true
	defer func() { ir.PlantOutlineNamesSets = false }()
	if _, err := ir.Read(text()); err == nil {
		t.Error("with the sets in its name the text is read back all the same")
	}
}
