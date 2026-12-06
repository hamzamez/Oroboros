package core

import (
	"os"
	"path/filepath"
	"testing"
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
