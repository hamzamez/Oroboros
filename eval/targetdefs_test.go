package eval

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// EVERY TARGET DEFINITION RESOLVES, ONCE A TARGET. A target's module is glued into a program only where the program reaches it
// (core.LoadResolved's `wanted`), so a definition no program reaches was resolved by nothing: `zzz.release` in LLVM's
// `lang.discard` compiled every program that did not stage a token's discard (scope-2026-12-09). A path nothing runs is a path
// nothing checks. Here a program uses every module a target's library defines, so each definition is resolved, on each target
// whose files hold definitions. THE PLANTED LAYER: a module whose one definition names an unimported module, refused.
func TestEveryTargetDefinitionResolves(t *testing.T) {
	layers := []string{filepath.Join("..", "targets")}
	for _, target := range []string{"go", "java", "browser", "windows", "windows32"} {
		mods, defs, err := targetDefinitionsResolve(target, layers)
		if err != nil {
			t.Errorf("%s: %v", target, err)
		}
		t.Logf("%s: %d definitions in %d modules resolved", target, defs, mods)
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go", "tq.oro"), []byte("module tq {\n    pub fn f(x ∈ 0..9) (0..9) { zzz.g(x) }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := targetDefinitionsResolve("go", append(append([]string{}, layers...), dir))
	if err == nil || !strings.Contains(err.Error(), "zzz is not imported") {
		t.Errorf("a definition naming an unimported module: %v; want it refused, so this test can see one", err)
	}
}

// targetDefinitionsResolve loads target over layers and resolves a program that uses every module its library defines: the
// modules and the definitions it reached.
func targetDefinitionsResolve(target string, layers []string) (int, int, error) {
	emit.ResetImports()
	tg, err := emit.LoadTargetLayers(target, layers, []string{filepath.Join("..", "lib")})
	if err != nil {
		return 0, 0, err
	}
	var paths []string
	defs := 0
	for p, forms := range tg.Library() {
		n := 0
		for _, f := range forms {
			if f.Kind == "def" && p != "" {
				n++
			}
		}
		if n > 0 {
			paths = append(paths, p)
			defs += n
		}
	}
	sort.Strings(paths)
	var src strings.Builder
	for i, p := range paths {
		fmt.Fprintf(&src, "use %s as m%d\n", p, i)
	}
	src.WriteString("export fn main() { () }\n")
	forms, err := core.ReadModule(src.String(), "x.oro", "x")
	if err != nil {
		return 0, 0, err
	}
	_, err = core.LoadResolved(forms, core.SearchPath([]string{filepath.Join("..", "lib")}), tg)
	return len(paths), defs, err
}
