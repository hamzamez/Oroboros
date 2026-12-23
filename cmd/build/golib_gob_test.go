package build

import (
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// THE DECLARATIONS OF encoding/gob that changed.oro does not call, each called and its answer Go's. The register is a process's, so Go's side says of an unregistered type what gob does
// before this test registers it: no other test of the package registers a time.
func TestGobIsGos(t *testing.T) {
	side := os.Getenv("ORO_GOB_SIDE")
	if side == "" {
		// GO'S SIDE RUNS ALONE: gob numbers the types of a process as it meets them, and the numbers are written, so beside another test's gob they were others
		side = filepath.Join(t.TempDir(), "go.txt")
		c := exec.Command(os.Args[0], "-test.run=^TestGobIsGos$")
		c.Env = append(os.Environ(), "ORO_GOB_SIDE="+side)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("Go's side: %v\n%s", err, out)
		}
		want, err := os.ReadFile(side)
		if err != nil {
			t.Fatal(err)
		}
		sameLines(t, golibEncoding(t, "testdata/golib-data/gob.oro")(""), string(want))
		return
	}
	var o strings.Builder
	said := func(e error) {
		if e == nil {
			fmt.Fprintln(&o, "ok")
		} else {
			fmt.Fprintln(&o, e, errors.Is(e, io.EOF), errors.Is(e, io.ErrUnexpectedEOF))
		}
	}
	var b bytes.Buffer
	w := gob.NewEncoder(&b)
	fields := map[string]any{"n": 3}
	for _, v := range []any{-7, true, 2.5, "é", []byte{1, 2}, time.UnixMilli(5), []int{5, 300, -1 << 63}, fields, int16(9)} {
		said(w.Encode(v))
	}
	timed := map[string]any{"n": time.UnixMilli(5)}
	said(gob.NewEncoder(io.Discard).Encode(timed))
	gob.Register(time.UnixMilli(0))
	said(gob.NewEncoder(io.Discard).Encode(timed))
	fmt.Fprintln(&o, b.Len(), hex.EncodeToString(b.Bytes()))
	r := gob.NewDecoder(&b)
	var discard any
	var n, y, k int
	var x float64
	var z []byte
	var at time.Time
	var l []int
	var m map[string]any
	e := r.Decode(&n)
	fmt.Fprintln(&o, n)
	said(e)
	said(r.Decode(discard))
	e = r.Decode(&x)
	fmt.Fprintln(&o, x)
	said(e)
	e = r.Decode(&y)
	fmt.Fprintln(&o, y)
	said(e)
	e = r.Decode(&z)
	fmt.Fprintln(&o, z)
	said(e)
	e = r.Decode(&at)
	fmt.Fprintln(&o, at.UnixMilli())
	said(e)
	e = r.Decode(&l)
	fmt.Fprintln(&o, len(l), l[2])
	said(e)
	e = r.Decode(&m)
	fmt.Fprintln(&o, m)
	said(e)
	e = r.Decode(&k)
	fmt.Fprintln(&o, k)
	said(e)
	said(r.Decode(discard))
	g, err := time.UnixMilli(5).GobEncode()
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(&o, len(g))
	if err := os.WriteFile(side, []byte(o.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

// examples/os/changed.oro SAYS THE DIFFERENCE OF TWO WALKS, and what it keeps is a gob another Go program reads.
func TestChangedSaysTheDifference(t *testing.T) {
	t.Parallel()
	prog := golibEncoding(t, "../../examples/os/changed.oro")
	root := t.TempDir()
	dir, state := filepath.Join(root, "d"), filepath.Join(root, "state")
	put := func(name, text string, at int64) {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o755), os.WriteFile(p, []byte(text), 0o644), os.Chtimes(p, time.Unix(at, 0), time.Unix(at, 0))); err != nil {
			t.Fatal(err)
		}
	}
	// the state a walk of dir has now, and the lines that tell it from the one before
	type stamp struct{ size, at int }
	last := map[string]stamp{}
	step := func(what string) {
		now := map[string]stamp{}
		var order []string
		if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			i, err := d.Info()
			q, _ := filepath.Rel(dir, p)
			order = append(order, filepath.ToSlash(q))
			now[filepath.ToSlash(q)] = stamp{int(i.Size()), int(i.ModTime().UnixNano())}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		all := slices.Clone(order)
		for p := range last {
			if _, ok := now[p]; !ok {
				all = append(all, p)
			}
		}
		slices.SortFunc(all, func(a, b string) int { return slices.Compare(strings.Split(a, "/"), strings.Split(b, "/")) })
		var want strings.Builder
		for _, p := range all {
			was, had := last[p]
			is, has := now[p]
			switch {
			case !had:
				want.WriteString("+ " + p + "\n")
			case !has:
				want.WriteString("- " + p + "\n")
			case was != is:
				want.WriteString("~ " + p + "\n")
			}
		}
		if want.Len() > 0 {
			want.WriteString("exit status 1\n")
		}
		if got := prog("", dir, state); got != want.String() {
			t.Fatalf("%s: got\n%swant\n%s", what, got, want.String())
		}
		f, err := os.Open(state)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		var format string
		var paths []string
		var sizes, times []int
		r := gob.NewDecoder(f)
		if err := errors.Join(r.Decode(&format), r.Decode(&paths), r.Decode(&sizes), r.Decode(&times)); err != nil || format != "changed 1" || !slices.Equal(paths, order) {
			t.Fatalf("%s: the state is %q of %q: %v", what, format, paths, err)
		}
		for i, p := range paths {
			if now[p] != (stamp{sizes[i], times[i]}) {
				t.Errorf("%s: %s is kept as %d %d", what, p, sizes[i], times[i])
			}
		}
		last = now
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	step("an empty directory")
	// a-b comes after a by name and before a/x by bytes
	put("a/x", "one", 1000)
	put("a-b/y", "two", 1000)
	put("z", "three", 1000)
	step("three files")
	step("nothing changed")
	put("a/x", "eno", 1001)  // the same size
	put("z", "threes", 1000) // the same time
	put("a/w", "", 1000)
	put("zz/deep/q", "q", 1000)
	if err := os.RemoveAll(filepath.Join(dir, "a-b")); err != nil {
		t.Fatal(err)
	}
	step("one of each")
	if err := os.RemoveAll(filepath.Join(dir, "a")); err != nil {
		t.Fatal(err)
	}
	step("a directory gone")

	kept, err := os.ReadFile(state)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		state []byte
		says  string
	}{{kept[:len(kept)-1], "changed: the state: unexpected EOF\nexit status 2\n"}, {nil, "changed: the state: EOF\nexit status 2\n"}, {bytes.Replace(kept, []byte("changed 1"), []byte("changed 2"), 1), "changed: the state: of no directory\nexit status 2\n"}} {
		if err := os.WriteFile(state, c.state, 0o644); err != nil {
			t.Fatal(err)
		}
		if got := prog("", dir, state); got != c.says {
			t.Errorf("%q, want %q", got, c.says)
		}
		if now, err := os.ReadFile(state); err != nil || !bytes.Equal(now, c.state) {
			t.Errorf("a state that cannot be read is not left as it was: %v", err)
		}
	}
}
