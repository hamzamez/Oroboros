package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// AN IMPORT IS READ AS THE LOAD READS IT: of a file it has in part the part, of one it left out nothing, and of any other the whole.
func TestAnImportIsReadInThePart(t *testing.T) {
	const whole = "set Fruit = 'apple ∪ 'pear\nset Tree = 'oak ∪ 'elm\n"
	dir := t.TempDir()
	at := func(n string) string { return filepath.Join(dir, n+".oro") }
	for _, n := range []string{"part", "none", "all"} {
		if err := os.WriteFile(at(n), []byte(whole), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	read := func() string {
		im := NewImports()
		im.Text, im.Without = map[string]string{at("part"): "set Fruit = 'apple ∪ 'pear\n"}, map[string]bool{at("none"): true}
		var out []string
		for _, n := range []string{"part", "none", "all"} {
			out = append(out, strings.Join(im.variants(n, dir, dir), " "))
		}
		return strings.Join(out, "; ")
	}
	if got := read(); got != "Fruit; ; Fruit Tree" {
		t.Errorf("a file in part, one left out and a whole one have %q", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantImportsWhole = true
	defer func() { PlantImportsWhole = false }()
	if got := read(); got != "Fruit Tree; Fruit Tree; Fruit Tree" {
		t.Errorf("PlantImportsWhole reads %q, so the test cannot fail", got)
	}
}

// A FOLDER IS LISTED ONCE A LOAD, whatever is looked for in it, and a name is the file's as it is spelled.
func TestAFolderIsListedOnceALoad(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "geometry.oro"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	ask := func() (string, int64) {
		im, was := NewImports(), FoldersListed.Get()
		said := ""
		for _, q := range [][2]string{{dir, "geometry.oro"}, {dir, "Geometry.oro"}, {dir, "algebra.oro"}, {filepath.Join(dir, "none"), "geometry.oro"}, {filepath.Join(dir, "none"), "algebra.oro"}} {
			if im.holds(q[0], q[1]) {
				said += "y"
			} else {
				said += "n"
			}
		}
		return said, int64(FoldersListed.Get() - was)
	}
	if said, n := ask(); said != "ynnnn" || n != 2 {
		t.Errorf("five names in two folders: %s, listed %d times", said, n)
	}
	if !planted.Due(t) {
		return
	}
	PlantFolderAskedEach = true
	defer func() { PlantFolderAskedEach = false }()
	if said, n := ask(); said != "ynnnn" || n != 0 {
		t.Errorf("PlantFolderAskedEach: %s, and %d listed, so the test cannot fail", said, n)
	}
}
