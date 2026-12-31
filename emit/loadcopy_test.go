package emit

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A COMPILE WRITES ONLY ITS OWN TARGET (loadmemo.go): two loads of one target in a process are two copies of one memoized load, and
// a declaration one compile makes, a map entry it adds, is not the next compile's. PlantLoadShared hands out the load itself.
func TestACompileWritesOnlyItsOwnTarget(t *testing.T) {
	planted.Beside(t)
	load := func() *Target {
		t.Helper()
		tg, err := LoadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		return tg
	}
	leaks := func() bool {
		a := load()
		a.SetPrim("zz-only-a", Prim{})
		a.Types["zz-only-a"] = "x"
		b := load()
		_, prim := b.Prims.Get("zz-only-a")
		_, ty := b.Types["zz-only-a"]
		return prim || ty
	}
	if leaks() {
		t.Error("one compile's declarations are the next one's target")
	}
	if a, b := load(), load(); a == b || a.Prims.Len() != b.Prims.Len() {
		t.Error("want two copies of one load: distinct, and alike")
	}
	if !planted.Due(t) {
		return
	}
	PlantLoadShared = true
	defer func() { PlantLoadShared = false }()
	if !leaks() {
		t.Error("with the load shared, a's declaration should be b's, so the witness can fail")
	}
}

// A LOAD IS KEYED ON ITS FILES (loadmemo.go's loadKey): a file rewritten, or one added, under what a load reads changes its key, so
// a test that writes a program's neighbour between two compiles is not answered by the first. PlantLoadKeyWithoutFiles keys on the
// arguments alone.
func TestALoadIsKeyedOnItsFiles(t *testing.T) {
	planted.Beside(t)
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.oro", "x = 1\n")
	k0 := loadKey(nil, "w", []string{dir})
	write("a.oro", "x = 12\n")
	k1 := loadKey(nil, "w", []string{dir})
	write("b.oro", "y = 2\n")
	k2 := loadKey(nil, "w", []string{dir})
	if k0 == k1 || k1 == k2 {
		t.Error("a file rewritten or added should change the load's key")
	}
	if !planted.Due(t) {
		return
	}
	PlantLoadKeyWithoutFiles = true
	defer func() { PlantLoadKeyWithoutFiles = false }()
	before := loadKey(nil, "w", []string{dir})
	write("c.oro", "z = 3\n")
	if loadKey(nil, "w", []string{dir}) != before {
		t.Error("with the files unkeyed, a file added should leave the key, so the witness can fail")
	}
}

// A LOAD READS THE FAULTS OF ITS OWN CODE (loadmemo.go's loadReads): a fault of a package above emit leaves a load's key, and one of core or emit changes it; and loadReads names each package emit imports that registers a fault.
func TestALoadReadsTheFaultsOfItsOwnCode(t *testing.T) {
	above, own := false, false
	core.RegisterPlants("above", map[string]any{"PlantOfTheProver": &above})
	core.RegisterPlants("emit", map[string]any{"PlantOfThisTest": &own})
	key := func(a, o bool) string {
		above, own = a, o
		defer func() { above, own = false, false }()
		return loadKey(nil, "w", nil)
	}
	none := key(false, false)
	if key(true, false) != none || key(false, true) == none {
		t.Error("a load's key names a fault its code cannot read, or leaves one it can")
	}
	seen, next := map[string]bool{}, []string{"emit"}
	for len(next) > 0 {
		p := next[0]
		next = next[1:]
		if seen[p] {
			continue
		}
		seen[p] = true
		files, _ := filepath.Glob(filepath.Join("..", filepath.FromSlash(p), "*.go"))
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			a, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, i := range a.Imports {
				if q, ok := strings.CutPrefix(strings.Trim(i.Path.Value, `"`), "github.com/hamzamez/oroboros/"); ok {
					next = append(next, q)
				}
			}
		}
		if _, err := os.Stat(filepath.Join("..", filepath.FromSlash(p), "plants_gen.go")); err == nil != slices.Contains(loadReads, p) {
			t.Errorf("%s: emit imports it and its faults are in no load's key, or it has none", p)
		}
	}
	if len(seen) < 2 {
		t.Error("emit imports core, and the reading found nothing")
	}
	if !planted.Due(t) {
		return
	}
	PlantLoadKeyedOnEveryFault = true
	if key(true, false) == none {
		t.Error("keyed on every fault, a fault above should change the key, so the witness can fail")
	}
	PlantLoadKeyedOnEveryFault = false
	PlantLoadKeyedOnNoFault = true
	if key(false, true) != key(false, false) {
		t.Error("keyed on none, a fault of emit should leave the key, so the witness can fail")
	}
	PlantLoadKeyedOnNoFault = false
}

// THE MEMO KEEPS WHAT IT HAS ROOM FOR (loadmemo.go's kept): the loads asked last, eight at most, 40,000 declarations between them, and the last whatever it has.
func TestTheMemoKeepsWhatItHasRoomFor(t *testing.T) {
	ask := func() (bad string) {
		for _, c := range []struct {
			decls []int
			want  int
		}{{[]int{400}, 1}, {[]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, 8}, {[]int{32804, 32803}, 1}, {[]int{32804, 400, 400}, 3}, {[]int{400, 96417}, 1}, {[]int{96417, 400}, 1}, {nil, 0}} {
			if got := kept(c.decls); got != c.want {
				bad = fmt.Sprintf("of loads of %v declarations %d are kept, want %d", c.decls, got, c.want)
			}
		}
		return bad
	}
	if bad := ask(); bad != "" {
		t.Error(bad)
	}
	if !planted.Due(t) {
		return
	}
	PlantLoadsKeptByCount = true
	defer func() { PlantLoadsKeptByCount = false }()
	if ask() == "" {
		t.Error("kept by their number, two whole targets should stand together, so the test can fail")
	}
}
