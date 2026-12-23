package eval

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A DEFINITION DOES IS FOUND TWICE, of its tree before it is staged (deedsOf: a rule's body, a pure arrow's argument, a claim's call) and of its code after (ir.Effect,
// ADR 0269), and the first has to be no less than the second: a tree said to do nothing whose code calls the world is an effect that a rule runs as often as it is read.
// The other way is staging's own, a choice known while compiling, and is counted.
func TestATreesEffectIsNoLessThanItsCodes(t *testing.T) {
	asked, both, more, missed, fault := 0, 0, 0, 0, planted.Due(t)
	defer func() { onUnknowns = nil }()
	err := filepath.WalkDir(filepath.Join("..", "examples"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".oro") {
			return err
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		layers, err := emit.SearchPath(p, "../targets")
		if err != nil {
			return nil
		}
		emit.ResetImports()
		libs := []string{filepath.Dir(p), "../lib"}
		tg, err := emit.LoadTargetLayers("go", layers, libs)
		if err != nil {
			return nil
		}
		forms, err := core.ReadModule(string(src), p, core.ModulePath(p, []string{"../lib"}))
		if err != nil {
			return nil
		}
		r, err := core.LoadResolved(forms, core.SearchPath(libs), tg)
		if err != nil {
			return nil // not a Go program, or one meant to be refused
		}
		onUnknowns = func(e *ev, n string, f *ir.Func) {
			asked++
			tree := e.deedsOf(glob{n}, map[string]bool{})
			code := ir.EffectsOf(tg, f.Body).Region(f.Body)
			does := code.Calls != "" || code.Out&ir.Abandons != 0
			if does && fault {
				PlantDeedsOfItsOwn = true
				if e.deedsOf(glob{n}, map[string]bool{}).runs == "" {
					missed++
				}
				PlantDeedsOfItsOwn = false
			}
			switch {
			case does && tree.runs == "":
				t.Errorf("%s: %s does nothing by its tree, and its code calls %q", p, n, code.Calls)
			case does:
				both++
			case tree.runs != "":
				more++
			}
		}
		Compile(tg, r, "a", false, nil)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d definitions, %d with an effect by both, %d by the tree alone", asked, both, more)
	if asked < 400 || both < 60 {
		t.Errorf("%d definitions asked and %d with an effect: too few to say that the two agree", asked, both)
	}
	if fault && missed == 0 {
		t.Error("with a definition called read as doing nothing, some tree is to be said to do nothing whose code calls the world")
	}
}
