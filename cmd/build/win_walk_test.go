package build

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A DIRECTORY WALKED (examples/win/walk.oro) is filepath.WalkDir's: each file's size, time and path, in whatever order. A name of no ASCII, an empty file, an empty directory and one nested six deep are among them.
func TestADirectoryIsWalkedAsGoWalksIt(t *testing.T) {
	dir := t.TempDir()
	deep := filepath.Join(dir, "a", "b", "c", "d", "e", "f")
	for _, d := range []string{deep, filepath.Join(dir, "vide"), filepath.Join(dir, "été 夏")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, size := range map[string]int{"one.txt": 1, "a/none": 0, "a/b/c/d/e/f/last.bin": 70_000, "été 夏/冬.txt": 12, ".hidden": 5} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.WriteFile(p, make([]byte, size), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, time.Time{}, time.Date(1999+size%30, 2, 28, 23, 59, 58, 0, time.UTC)); err != nil {
			t.Fatal(err)
		}
	}
	var want []string
	files, bytes := 0, int64(0)
	err := filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		i, err := e.Info()
		if err != nil {
			return err
		}
		at, err := filepath.Rel(dir, p)
		want = append(want, fmt.Sprintf("%d %s %s", i.Size(), i.ModTime().UTC().Format("20060102150405"), at))
		files, bytes = files+1, bytes+i.Size()
		return err
	})
	if err != nil || files != 5 {
		t.Fatal(files, err)
	}
	slices.Sort(want)
	for _, target := range []string{"windows", "windows32"} {
		got := strings.Split(strings.TrimSpace(winRun(t, "walk", target, dir)), "\n")
		last := got[len(got)-1]
		got = got[:len(got)-1]
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s:\n%s\nwant\n%s", target, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
		if end := fmt.Sprintf("%d files, %d bytes, 0 not read", files, bytes); last != end {
			t.Errorf("%s: %q, want %q", target, last, end)
		}
	}
}
