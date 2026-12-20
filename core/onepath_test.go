package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/Oroboros/planted"
)

// THE READER FINDS WHAT THE LOADER FINDS (onPath, onepath-2026-12-19): what a file's `use` lines bring into its reading, a notation's keyword, a set's name and a set-valued function, is read of the module the loader will read,
// along the search path it is given. The library here is under no repository, and a module of one name stands in two directories of the path.
func TestTheReaderFindsWhatTheLoaderFinds(t *testing.T) {
	prog, first, second := t.TempDir(), t.TempDir(), t.TempDir()
	write := func(dir, name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(first, "far/shape.oro", "pub set Shape = 'round ∪ 'flat\npub set Below(n) = 0..n\npub notation k(w ∈ String) { 1 }\n")
	write(second, "far/shape.oro", "pub fn other() (Int) { 2 }\n")
	write(second, "late.oro", "pub notation late(w ∈ String) { 3 }\n")
	// a library that itself uses one, read by the loader
	write(first, "between.oro", "use late (late)\npub fn b() (Int) { late { x } }\n")
	path := []string{first, second}
	read := func() error {
		file := filepath.Join(prog, "p.oro")
		_, err := ReadCompiled("use far/shape (k)\nuse late\n\nfn f(s ∈ shape.Shape, i ∈ shape.Below(9)) (Int) { i }\nexport fn main() (Int) { k { any } + late.late { text } }\n", file, path)
		if err == nil {
			_, _, err = SearchPath(append([]string{prog}, path...))("between")
		}
		return err
	}
	if err := read(); err != nil {
		t.Fatal(err)
	}
	if !planted.Due(t) {
		return
	}
	PlantReaderFindsItsOwn = true
	defer func() { PlantReaderFindsItsOwn = false }()
	if err := read(); err == nil {
		t.Error("with the reader looking where it always did, the modules are still found: the test cannot see it")
	}
}
