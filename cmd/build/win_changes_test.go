package build

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A DIRECTORY'S CHANGES SEEN (examples/win/changes.oro): files and a directory made, written, renamed and removed are told in their order, a name of no ASCII and one past U+FFFF among them, and the program ends at the file it was told to wait for.
func TestADirectorysChangesAreSeen(t *testing.T) {
	for _, target := range []string{"windows", "windows32"} {
		dir := t.TempDir()
		c := exec.Command(sysExe(t, "changes", target), dir, "stop")
		out, err := c.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		limit := time.AfterFunc(time.Minute, func() { c.Process.Kill() })
		must := func(err error) {
			if err != nil {
				c.Process.Kill()
				t.Fatal(err)
			}
		}
		lines := make(chan string, 1000)
		go func() {
			for s := bufio.NewScanner(out); s.Scan(); {
				lines <- s.Text()
			}
			close(lines)
		}()
		if l := <-lines; l != "watching" {
			t.Fatalf("%s: %q", target, l)
		}
		// it says so before its first wait, so directories are made until one is seen
		for i, seen := 0, false; !seen; i++ {
			must(os.Mkdir(filepath.Join(dir, fmt.Sprint("probe", i)), 0o755))
			select {
			case <-lines:
				seen = true
			case <-time.After(100 * time.Millisecond):
			}
		}
		at := func(p string) string { return filepath.Join(dir, p) }
		must(os.WriteFile(at("a.txt"), []byte("hello"), 0o644))
		must(os.Mkdir(at("été 夏"), 0o755))
		must(os.Rename(at("a.txt"), at("b😀.txt")))
		must(os.Rename(at("b😀.txt"), at(`été 夏\c`)))
		must(os.Remove(at(`été 夏\c`)))
		must(os.WriteFile(at("stop"), nil, 0o644))
		var got []string
		for l := range lines {
			if !strings.Contains(l, "probe") && !strings.HasPrefix(l, "written ") { // how often a write is told is Windows' own
				got = append(got, l)
			}
		}
		if err := c.Wait(); err != nil || !limit.Stop() {
			t.Errorf("%s: %v, or stopped after a minute", target, err)
		}
		want := []string{"made a.txt", "made été 夏", "renamed a.txt", "to b😀.txt", "removed b😀.txt", `made été 夏\c`, `removed été 夏\c`, "made stop"}
		if !slices.Equal(got, want) {
			t.Errorf("%s:\n%q\nwant\n%q", target, got, want)
		}
	}
}
