package build

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// dups (examples/os/dups.oro) GROUPS THE FILES THAT ARE THE SAME: random trees of a fresh seed, files of a few contents and sizes among them, a size
// shared by files that differ, empty ones, and names with spaces, against the groups made by hand: the walk in lexical order, the files sorted by
// size stably, each run of one size split by the digests in the order of the run. A root that is no folder is said, and the status is 1.
func TestDupsGroupsTheFilesThatAreTheSame(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "dups.exe")
	if err := run("../../targets", "../../examples/os/dups.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	contents := []string{"", "a", "b", "hello\n", "hellp\n", strings.Repeat("x", 5000), strings.Repeat("y", 5000)}
	for round := 0; round < 6; round++ {
		root := filepath.Join(dir, fmt.Sprintf("t%d", round))
		folders := []string{root}
		for i := 0; i < 1+r.Intn(5); i++ {
			f := filepath.Join(folders[r.Intn(len(folders))], []string{"d", "e f", "g"}[r.Intn(3)]+fmt.Sprint(i))
			if err := os.MkdirAll(f, 0o755); err != nil {
				t.Fatal(err)
			}
			folders = append(folders, f)
		}
		for i := 0; i < r.Intn(25); i++ {
			p := filepath.Join(folders[r.Intn(len(folders))], fmt.Sprintf("f %d.txt", i))
			if err := os.WriteFile(p, []byte(contents[r.Intn(len(contents))]), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		// the groups, by hand
		type file struct {
			path string
			size int64
			sum  [32]byte
		}
		var files []file
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() {
				b, _ := os.ReadFile(p)
				files = append(files, file{p, int64(len(b)), sha256.Sum256(b)})
			}
			return nil
		})
		sort.SliceStable(files, func(i, j int) bool { return files[i].size < files[j].size })
		var want strings.Builder
		for i := 0; i < len(files); {
			j := i + 1
			for j < len(files) && files[j].size == files[i].size {
				j++
			}
			done := map[int]bool{}
			for a := i; a < j; a++ {
				if done[a] {
					continue
				}
				g := 0
				for b := a + 1; b < j; b++ {
					if !done[b] && files[b].sum == files[a].sum {
						if g == 0 {
							fmt.Fprintln(&want, files[a].path)
						}
						fmt.Fprintln(&want, files[b].path)
						done[b] = true
						g++
					}
				}
				if g > 0 {
					fmt.Fprintln(&want)
				}
			}
			i = j
		}
		c := program(exe, root)
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		err := c.Run()
		if got := strings.ReplaceAll(out.String(), "\r\n", "\n"); err != nil || got != want.String() {
			t.Fatalf("seed %d, round %d: %v %s\n--- got\n%s--- want\n%s", seed, round, err, said.String(), got, want.String())
		}
	}
	c := program(exe, filepath.Join(dir, "none"))
	var said bytes.Buffer
	c.Stderr = &said
	if err := c.Run(); err == nil || c.ProcessState.ExitCode() != 1 || !strings.HasPrefix(said.String(), "dups: ") {
		t.Errorf("a root that is not there: %v, %q; want status 1 and it said", err, said.String())
	}
}
