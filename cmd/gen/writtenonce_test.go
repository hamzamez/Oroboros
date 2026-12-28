package gen

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// A FUNCTION IS WRITTEN ONCE in the program's text (ADR 0038), whoever calls it: with each definition's body a function of its own (ADR 0294), one that nine others call was written nine
// times, each printed again, and the check read them all.
func TestAFunctionIsWrittenOnce(t *testing.T) {
	planted.Beside(t)
	twice := func() (n int) {
		dir := t.TempDir()
		text := filepath.Join(dir, "p.ir")
		if err := Run(Options{Targets: "../../targets", Path: "../../lib", Src: "../../examples/win/parent.oro", Target: "windows", Name: "parent", Package: "parent", Out: filepath.Join(dir, "p.ll"), IR: text}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(text)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, f := range regexp.MustCompile(`(?m)^  \(func (\S+)`).FindAllSubmatch(b, -1) {
			if seen[string(f[1])] {
				n++
			}
			seen[string(f[1])] = true
		}
		if len(seen) < 10 {
			t.Fatalf("the program has %d functions: it asks nothing", len(seen))
		}
		return n
	}
	if n := twice(); n != 0 {
		t.Errorf("%d functions are written again", n)
	}
	if !planted.Due(t) {
		return
	}
	llvm.PlantCalleePrintedEach = true
	defer func() { llvm.PlantCalleePrintedEach = false }()
	if twice() == 0 {
		t.Error("PlantCalleePrintedEach: each is written once all the same")
	}
}
