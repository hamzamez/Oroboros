package emit

import (
	"os"
	"path/filepath"
	"testing"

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
	k0 := loadKey("w", []string{dir})
	write("a.oro", "x = 12\n")
	k1 := loadKey("w", []string{dir})
	write("b.oro", "y = 2\n")
	k2 := loadKey("w", []string{dir})
	if k0 == k1 || k1 == k2 {
		t.Error("a file rewritten or added should change the load's key")
	}
	if !planted.Due(t) {
		return
	}
	PlantLoadKeyWithoutFiles = true
	defer func() { PlantLoadKeyWithoutFiles = false }()
	before := loadKey("w", []string{dir})
	write("c.oro", "z = 3\n")
	if loadKey("w", []string{dir}) != before {
		t.Error("with the files unkeyed, a file added should leave the key, so the witness can fail")
	}
}
