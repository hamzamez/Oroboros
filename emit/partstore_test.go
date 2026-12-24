package emit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// WHAT IS KNOWN OF A FILE IS KNOWN OF ITS TEXT (partindex.go): a file's modules are read once and written down, and read again where the file has changed. THE PLANTED FAULT knows a file by its path alone, and answers the modules it had.
func TestTheIndexOfModulesIsOfTheFilesAsTheyAre(t *testing.T) {
	t.Setenv("ORO_NOCACHE", "")
	ask := func() (first, again, edited string) {
		t.Setenv("ORO_CACHE_DIR", t.TempDir())
		dir := t.TempDir()
		p := filepath.Join(dir, "a.oro")
		read := func() (string, bool) {
			es, err := os.ReadDir(dir)
			if err != nil || len(es) != 1 {
				t.Fatal(err, es)
			}
			ix := indexOf([]string{dir})
			ms, _, _ := ix.modules(p, es[0])
			ix.save()
			return strings.Join(ms, " "), ix.new
		}
		write := func(s string) {
			if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		write("module w/one {\n    pub fn f() (Int) pure { host expr \"f()\" }\n}\n")
		first, _ = read()
		partIndexes.Clear() // another process reads what this one wrote down
		var anew bool
		if again, anew = read(); anew {
			t.Error("a file that has not changed is read again")
		}
		write("module w/one {\n    pub fn f() (Int) pure { host expr \"f()\" }\n}\nmodule w/two {\n    pub fn g() (Int) pure { host expr \"g()\" }\n}\n")
		partIndexes.Clear()
		edited, _ = read()
		partIndexes.Clear()
		return
	}
	if a, b, c := ask(); a != "w/one" || b != "w/one" || c != "w/one w/two" {
		t.Errorf("a file's modules: %q, %q, and %q where a second was written; want w/one, w/one, and both", a, b, c)
	}
	if !planted.Due(t) {
		return
	}
	PlantIndexOldTime = true
	defer func() { PlantIndexOldTime = false }()
	if _, _, c := ask(); c != "w/one" {
		t.Errorf("PlantIndexOldTime answers %q of the file edited, so the test cannot fail", c)
	}
}

// AN INSTANCE OF THE TARGET'S OWN THEORIES IS ONE FOR EVERY PROGRAM (DigestFor): two programs load two parts, and what every part has is the same, so an instance that names nothing of either is kept once; one that names what a part alone has is kept with that part. THE PLANTED FAULTS key by the part whatever is named, and
// by what every part has whatever is named, and each is seen by one of the two.
func TestAnInstanceIsStoredForEveryPart(t *testing.T) {
	planted.Beside(t)
	load, _, _ := partLoader(t, "windows")
	a, _, err := load("windows/fileapi", "fileapi.FlushFileBuffers")
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := load("windows/fileapi", "fileapi.GetFileType")
	if err != nil {
		t.Fatal(err)
	}
	if a.LoadedDigest() == b.LoadedDigest() {
		t.Fatal("two programs' parts are one, so nothing is asked")
	}
	shared := func() bool { return a.DigestFor("") == b.DigestFor("") && a.DigestFor("") != "" }
	apart := func() bool { return a.DigestFor("fileapi.FlushFileBuffers(h)") != a.DigestFor("") }
	if !shared() {
		t.Error("what every part has is not one of the two parts")
	}
	if !apart() {
		t.Error("a text that names what the part alone has is keyed as one that names nothing")
	}
	if !planted.Due(t) {
		return
	}
	PlantPartOutsideKey = true
	if shared() {
		t.Error("PlantPartOutsideKey: the two parts still share, so the test cannot fail")
	}
	PlantPartOutsideKey = false
	PlantBaseForEveryText = true
	if apart() {
		t.Error("PlantBaseForEveryText: the two texts are still apart, so the test cannot fail")
	}
	PlantBaseForEveryText = false
}
