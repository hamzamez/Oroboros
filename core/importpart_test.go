package core

import (
	"fmt"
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

// A PACKAGE IS WALKED ONCE A LOAD, whatever number of its modules is sought (modulesonce-2026-12-31): the module a file names, one a fragment provides, which of two fragments is the first, and one nobody has are
// each found as a walk of its own finds it, on two roots, the nearer owning what both have.
func TestAPackageIsWalkedOnceALoad(t *testing.T) {
	near, far := t.TempDir(), t.TempDir()
	put := func(root, file, text string) {
		p := filepath.Join(root, filepath.FromSlash(file))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(near, "shape/round.oro", "pub fn f() (Int) { 1 }\n")
	put(near, "shape/a.oro", "provides go shape/clock {\n}\nprovides windows shape/clock {\n}\n")
	put(near, "shape/b.oro", "provides go shape/clock {\n}\nprovides go shape/far {\n}\n")
	put(far, "shape/far.oro", "pub fn g() (Int) { 2 }\n")
	put(far, "shape/only.oro", "pub fn h() (Int) { 3 }\n")
	put(far, "other.oro", "pub fn k() (Int) { 4 }\n")
	dirs := []string{near, far}
	ask := func() (string, int64) {
		im, was, said := ImportsOn(dirs), PackagesWalked.Get(), ""
		for _, m := range []string{"shape/round", "shape/clock", "shape/far", "shape/only", "Shape/round", "other", "none", "shape/none"} {
			file, ok := im.onPath(dirs, m)
			said += fmt.Sprintf("%s: %v %s, %s\n", m, ok, strings.TrimPrefix(strings.TrimPrefix(filepath.ToSlash(file), filepath.ToSlash(near)), filepath.ToSlash(far)), filepath.Base(im.fragmentOf(near, m)))
		}
		return said, int64(PackagesWalked.Get() - was)
	}
	const want = "shape/round: true /shape/round.oro, .\nshape/clock: false , a.oro\nshape/far: false , b.oro\nshape/only: true /shape/only.oro, .\nShape/round: false , .\n" +
		"other: true /other.oro, .\nnone: false , .\nshape/none: false , .\n"
	said, n := ask()
	if said != want {
		t.Errorf("want\n%sgot\n%s", want, said)
	}
	if n > 4 { // of shape on each root, and of Shape, which Windows' folders do not tell apart
		t.Errorf("%d walks of one package on two roots", n)
	}
	if !planted.Due(t) {
		return
	}
	PlantPackageWalkedEach = true
	defer func() { PlantPackageWalkedEach = false }()
	if again, n := ask(); again != want || n < 8 {
		t.Errorf("PlantPackageWalkedEach: %d walks, so the test cannot fail, and\n%s", n, again)
	}
}
