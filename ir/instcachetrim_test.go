package ir

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// THE STORE'S TRIM REMOVES WHAT IS OLD (instcache.go's trimCache): of a store holding seventy executables' entries, three
// untouched for three days, the trim keeps the keptExes most recently used and none older than two days; and where os.RemoveAll
// fails, as it does on every entry inside the desktop app, an entry is removed file by file (removeTree). Nothing tested the trim,
// and it removed nothing from 2026-12-09 to 2026-12-18. Planted: the trim removing nothing.
func TestTheStoresTrimRemovesWhatIsOld(t *testing.T) {
	store := func() (string, []string) {
		dir := t.TempDir()
		t.Setenv("ORO_CACHE_DIR", dir)
		var names []string
		for i := 0; i < 70; i++ {
			n := fmt.Sprintf("exe%02d", i)
			p := filepath.Join(dir, n, "ab")
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(p, "entry"), []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
			at := time.Now().Add(-time.Duration(i) * time.Minute)
			if i >= 67 {
				at = time.Now().Add(-72 * time.Hour)
			}
			os.Chtimes(filepath.Join(dir, n), at, at)
			names = append(names, n)
		}
		return dir, names
	}
	left := func(dir string, names []string) int {
		n := 0
		for _, x := range names {
			if _, err := os.Stat(filepath.Join(dir, x)); err == nil {
				n++
			}
		}
		return n
	}
	dir, names := store()
	trimNow(dir)
	if n := left(dir, names); n != keptExes {
		t.Errorf("%d executables' entries left of 70, three of them three days old; want the %d most recent", n, keptExes)
	}
	for _, old := range names[67:] {
		if _, err := os.Stat(filepath.Join(dir, old)); err == nil {
			t.Errorf("%s, untouched for three days, is kept", old)
		}
	}
	// where removing it whole fails, it is removed file by file
	p := filepath.Join(t.TempDir(), "entry", "ab")
	os.MkdirAll(p, 0o755)
	os.WriteFile(filepath.Join(p, "f"), []byte("x"), 0o644)
	removeTree(filepath.Dir(p), func(string) error { return errors.New("openfdat: too many levels of symbolic links") })
	if _, err := os.Stat(filepath.Dir(p)); err == nil {
		t.Error("an entry os.RemoveAll cannot remove is left")
	}
	if !planted.Due(t) {
		return
	}
	PlantTrimRemovesNothing = true
	defer func() { PlantTrimRemovesNothing = false }()
	dir, names = store()
	trimNow(dir)
	if n := left(dir, names); n != 70 {
		t.Errorf("with the trim removing nothing, %d of 70 are left; want all, so the witness can fail", n)
	}
}

// trimNow is the trim of a store, waited for.
func trimNow(dir string) {
	trimStore(dir, filepath.Join(dir, "trimmed"), exeDir(), PlantTrimRemovesNothing)
}

// NO COMPILE WAITS FOR THE TRIM (instcache.go): one whose removals do not end is begun, and its caller goes on; the stamp then says that it was begun and not done, so that another carries
// it on after trimAgain, and once it is done that nobody does for trimEvery.
func TestNoCompileWaitsForTheTrim(t *testing.T) {
	was := trimmedTree
	defer func() { trimmedTree = was }()
	// goesOn is whether the caller goes on while an entry is being removed, and how old the stamp is then and at the end
	goesOn := func() (on bool, during, after time.Duration) {
		dir := t.TempDir()
		t.Setenv("ORO_CACHE_DIR", dir)
		old := filepath.Join(dir, "old")
		if err := os.MkdirAll(old, 0o755); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-72 * time.Hour)
		os.Chtimes(old, at, at)
		age := func() time.Duration {
			st, err := os.Stat(filepath.Join(dir, "trimmed"))
			if err != nil {
				t.Fatal(err)
			}
			return time.Since(st.ModTime())
		}
		began, release, gone := make(chan bool), make(chan bool), make(chan bool)
		trimmedTree = func(p string) {
			began <- true
			<-release
			was(p)
		}
		go func() { trimCache(); gone <- true }()
		<-began
		during = age()
		select {
		case <-gone:
			on = true
		case <-time.After(time.Second):
		}
		release <- true
		if !on {
			<-gone
		}
		for k := 0; k < 500 && age() > trimEvery/2; k++ {
			time.Sleep(10 * time.Millisecond)
		}
		return on, during, age()
	}
	on, during, after := goesOn()
	if !on {
		t.Error("a compile waited for the trim")
	}
	if left := trimEvery - during; left <= 0 || left > trimAgain {
		t.Errorf("while a trim is being done another may begin it after %v; want within %v", left, trimAgain)
	}
	if after > trimEvery/2 {
		t.Errorf("a trim that is done is done again after %v", trimEvery-after)
	}
	if !planted.Due(t) {
		return
	}
	PlantTrimWaitedFor = true
	defer func() { PlantTrimWaitedFor = false }()
	if on, _, _ := goesOn(); on {
		t.Error("a compile that waits for the trim went unnoticed")
	}
}
