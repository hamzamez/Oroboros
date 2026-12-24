package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A MODULE PATH IS RESOLVED CASE-EXACTLY (finding 17, ADR 0025). Resolution is
// a function of the source: `use Geometry` names Geometry.oro, and on a file
// system that ignores case it read geometry.oro, where elsewhere the same
// program was refused. THE PLANTED FAULT asks the file system: on a
// case-insensitive one the wrong file is then found.
func TestAModulePathIsResolvedCaseExactly(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "geometry.oro"), []byte("pub fn area(w, h) { w * h }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	find := SearchPath([]string{dir})
	if _, ok, err := find("geometry"); !ok || err != nil {
		t.Fatalf("use geometry: found %v, %v", ok, err)
	}
	if _, ok, _ := find("Geometry"); ok {
		t.Errorf("use Geometry found geometry.oro; want no file")
	}
	_, blind := os.Stat(filepath.Join(dir, "GEOMETRY.oro"))
	PlantCaseBlind = true
	defer func() { PlantCaseBlind = false }()
	if _, ok, _ := find("Geometry"); blind == nil && !ok {
		t.Errorf("with the file system's comparison, on a case-insensitive one: Geometry not found; want geometry.oro")
	}
}

// THE NEAREST ROOT OWNS A MODULE (ADR 0184, item 4), whether by the module's file or by a fragment that provides it: what a library further off gains later takes no program's own name (the book's `clock` and lib/clock.oro, 2026-12-24).
func TestTheNearestRootOwnsAModule(t *testing.T) {
	near, far := t.TempDir(), t.TempDir()
	write := func(dir, rel, text string) {
		t.Helper()
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(near, "clock/go.oro", "provides go clock {\n    pub fn seconds() (Int) { host expr \"1\" }\n}\n")
	write(near, "sums/go.oro", "provides go sums/of {\n    pub fn a() (Int) { host expr \"1\" }\n}\n")
	for _, m := range []string{"clock", "sums", "io"} {
		write(far, m+".oro", "pub fn f(x) { x }\n")
	}
	read := func(m string) bool { _, ok := OnPath([]string{near, far}, m); return ok }
	if read("clock") {
		t.Error("clock is the near root's, by its fragment, and is read from the far one")
	}
	for _, m := range []string{"sums", "io"} { // a fragment of sums/of is not of sums, and io the near root does not name
		if !read(m) {
			t.Errorf("%s is the far root's alone, and is not found", m)
		}
	}
	if _, ok := OnPath([]string{far, near}, "clock"); !ok {
		t.Error("clock is the first root's, by its file, and is not found")
	}
	if !planted.Due(t) {
		return
	}
	defer func() { PlantFarModuleTakes = false }()
	PlantFarModuleTakes = true
	if !read("clock") {
		t.Error("planted, a file wherever it is, and clock is not read from the far root")
	}
}
