package build

import (
	"debug/buildinfo"
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A PROGRAM RUNS AS THE GO ITS DECLARATIONS SAY (goline-2026-12-22, found declaring net/http): built as a module of Go 1.21 it had 1.21's defaults, some twenty behaviours of the library that the declarations, read from 1.27, do not describe.
// A program Go gives an older release's behaviour carries the list of them in its build information.
func TestAProgramRunsAsTheGoItsDeclarationsSay(t *testing.T) {
	planted.Beside(t)
	defaults := func() string {
		dir := t.TempDir()
		src, out := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
		if err := os.WriteFile(src, []byte("use go/fmt\nexport fn main() { fmt.Println(1) }\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", src, "go", out, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		info, err := buildinfo.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range info.Settings {
			if s.Key == "DefaultGODEBUG" {
				return s.Value
			}
		}
		return ""
	}
	if d := defaults(); d != "" {
		t.Errorf("the program is given another release's behaviour: %s", d)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantOldGoLine = true
	defer func() { emit.PlantOldGoLine = false }()
	if defaults() == "" {
		t.Error("PlantOldGoLine: a program of Go 1.21 has 1.21's defaults, and none are said; the plant unseen")
	}
}
