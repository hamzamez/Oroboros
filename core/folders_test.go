package core

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A WALK OF WHAT WAS LISTED IS THE WALK (Folders): the same files in the same order, told the same errors, where the visitor goes on, leaves a folder from the folder and from a file in it, and ends; of a tree, of a
// file, of nothing. And a second walk of it lists no folder. Planted: each folder is listed each time.
func TestAWalkOfWhatWasListedIsTheWalk(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"b.oro", "a/z.oro", "a/b/c.oro", "a-b/d.oro", "c/x.txt", "c/y.oro"} {
		p := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	walked := func(walk func(string, fs.WalkDirFunc) error, at, stop string, with error) string {
		said := ""
		err := walk(at, func(p string, e fs.DirEntry, err error) error {
			size := int64(-1)
			if e != nil && !e.IsDir() {
				if i, err := e.Info(); err == nil {
					size = i.Size()
				}
			}
			said += fmt.Sprintf("%s dir=%v size=%d missing=%v\n", p, e != nil && e.IsDir(), size, os.IsNotExist(err))
			if filepath.Base(p) == stop {
				return with
			}
			return nil
		})
		return said + fmt.Sprint(err)
	}
	on, mine := NewFolders(), fmt.Errorf("the visitor's own")
	asked := 0
	for range 2 {
		for _, at := range []string{root, filepath.Join(root, "a"), filepath.Join(root, "b.oro"), filepath.Join(root, "none")} {
			for _, stop := range []string{"", "a", "z.oro", "x.txt", "b.oro", "none"} {
				for _, with := range []error{fs.SkipDir, fs.SkipAll, mine} {
					asked++
					if got, want := walked(on.Walk, at, stop, with), walked(filepath.WalkDir, at, stop, with); got != want {
						t.Errorf("%s, %v at %q:\n%s\nand filepath's\n%s", at, with, stop, got, want)
					}
				}
			}
		}
	}
	if asked != 144 {
		t.Errorf("%d asked", asked)
	}
	again := func() int64 {
		was := FoldersListed.Get()
		walked(on.Walk, root, "", nil)
		return int64(FoldersListed.Get() - was)
	}
	if n := again(); n != 0 {
		t.Errorf("walked again it lists %d folders", n)
	}
	if !planted.Due(t) {
		return
	}
	PlantFoldersListedEach = true
	defer func() { PlantFoldersListedEach = false }()
	if n := again(); n != 5 {
		t.Errorf("listed each time: %d folders, of 5", n)
	}
}
