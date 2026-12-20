package library

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	oroboros "github.com/hamzamez/Oroboros"
)

func files(io string) fstest.MapFS {
	return fstest.MapFS{"lib/io.oro": {Data: []byte(io)}, "targets/go/lang.oro": {Data: []byte("x")}}
}

// THE LIBRARY IS WRITTEN ONCE, BY WHAT IT HOLDS: the same files are one folder whoever asks and however many at once, other files another, and one unread for a month goes.
func TestTheLibraryIsNamedByWhatItHolds(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	roots := make([]string, 8)
	for i := range roots {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := At(dir, files("a"))
			if err != nil {
				t.Error(err)
			}
			roots[i] = r
		}()
	}
	wg.Wait()
	for _, r := range roots {
		if r != roots[0] {
			t.Errorf("one library in two folders, %s and %s", roots[0], r)
		}
	}
	if b, err := os.ReadFile(filepath.Join(roots[0], "lib", "io.oro")); err != nil || string(b) != "a" {
		t.Errorf("read back: %q, %v", b, err)
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Errorf("%d folders, and no part is to stay beside the one", len(ents))
	}
	old := time.Now().Add(-40 * 24 * time.Hour)
	other := filepath.Join(dir, "a person's own")
	if err := os.Mkdir(other, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{roots[0], other} {
		if err := os.Chtimes(d, old, old); err != nil {
			t.Fatal(err)
		}
	}
	b, err := At(dir, files("b"))
	if err != nil || b == roots[0] {
		t.Errorf("another library is to be another folder: %s, %v", b, err)
	}
	if _, err := os.Stat(roots[0]); err == nil {
		t.Error("a library unread for a month is to go")
	}
	if _, err := os.Stat(other); err != nil {
		t.Error("a folder this package did not name is to stay")
	}
	if _, err := At(dir, fstest.MapFS{}); err == nil {
		t.Error("a compiler that carries none is to say so")
	}
}

// The compiler carries every file the tree has.
func TestTheLibraryIsTheTrees(t *testing.T) {
	for _, d := range []string{"lib", "targets"} {
		n := 0
		filepath.WalkDir(filepath.Join("..", d), func(p string, e os.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			want, _ := os.ReadFile(p)
			rel, _ := filepath.Rel("..", p)
			if got, err := oroboros.Library.ReadFile(filepath.ToSlash(rel)); err != nil || string(got) != string(want) {
				t.Errorf("%s: %v", rel, err)
			}
			n++
			return nil
		})
		if n < 10 {
			t.Errorf("%d files of %s read", n, d)
		}
	}
}
