package build

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// tarls (examples/os/tarls.oro) LISTS THE WORD A TAR IS: an archive of every type of entry and of a fresh seed, in each format, against the headers written, plain, gzipped and on
// standard input; a name past USTAR's hundred bytes, one line and not PAX's two entries. One that breaks off is listed as far as it goes, and says so.
func TestTarlsListsTheWordATarIs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "tarls.exe")
	if err := run("../../targets", "../../examples/os/tarls.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	ask := func(in []byte, args ...string) (string, string, int) {
		c := program(exe, args...)
		c.Dir = dir
		var out, said bytes.Buffer
		c.Stdin, c.Stdout, c.Stderr = bytes.NewReader(in), &out, &said
		_ = c.Run()
		return out.String(), said.String(), c.ProcessState.ExitCode()
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	for _, format := range []tar.Format{tar.FormatUnknown, tar.FormatPAX, tar.FormatGNU} {
		var b bytes.Buffer
		w := tar.NewWriter(&b)
		want, sum, n := "", new(big.Int), 0
		for i, c := range "0520134670" {
			h := &tar.Header{Typeflag: byte(c), Name: fmt.Sprintf("e%d", i), Mode: int64(r.Intn(0o1000)), ModTime: time.Unix(int64(r.Intn(1<<31)), 0), Format: format, Uid: r.Intn(3000), Gid: r.Intn(3000)}
			size, to := "0", ""
			switch c {
			case '0', '7':
				h.Size = int64(300 + r.Intn(3000)) // past the cut below, which else falls in the padding, and Go forgives a last entry's
				size = fmt.Sprint(h.Size)
			case '5':
				h.Name += "/"
			case '2':
				h.Linkname, to = "e0", " -> e0"
			case '1':
				h.Linkname, to = "e0", " link to e0"
			case '3', '4':
				h.Devmajor, h.Devminor = int64(r.Intn(200)), int64(r.Intn(200))
				size = fmt.Sprintf("%d,%d", h.Devmajor, h.Devminor)
			}
			user, group := fmt.Sprint(h.Uid), fmt.Sprint(h.Gid)
			if i%2 == 0 {
				h.Uname, h.Gname = "ann", "staff"
				user, group = "ann", "staff"
			}
			if i == 9 {
				h.Name = strings.Repeat("long", 40) + "/e"
			}
			if err := w.WriteHeader(h); err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write(make([]byte, h.Size)); h.Size > 0 && err != nil {
				t.Fatal(err)
			}
			want += fmt.Sprintf("%s %s/%s %10s %s %s%s\n", h.FileInfo().Mode(), user, group, size, h.ModTime.UTC().Format("2006-01-02 15:04"), h.Name, to)
			if c == '0' {
				sum.Add(sum, big.NewInt(h.Size))
			}
			n++
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		want += fmt.Sprintf("%d entries, %s bytes\n", n, sum)
		if err := os.WriteFile(filepath.Join(dir, "a.tar"), b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		var z bytes.Buffer
		gz := gzip.NewWriter(&z)
		if _, err := gz.Write(b.Bytes()); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
		for name, c := range map[string]struct {
			in   []byte
			args []string
		}{"a file": {nil, []string{"a.tar"}}, "standard input": {b.Bytes(), nil}, "gzipped": {z.Bytes(), nil}} {
			if out, said, code := ask(c.in, c.args...); out != want || said != "" || code != 0 {
				t.Fatalf("seed %d, %v, %s: %d %q\n%swant\n%s", seed, format, name, code, said, out, want)
			}
		}
		out, said, code := ask(b.Bytes()[:700])
		if first := want[:strings.Index(want, "\n")+1]; !strings.HasPrefix(out, first) || !strings.Contains(said, "the archive:") || code != 1 {
			t.Errorf("one that breaks off: %d %q\n%s", code, said, out)
		}
	}
	if out, said, code := ask(nil); out != "0 entries, 0 bytes\n" || said != "" || code != 0 {
		t.Errorf("the empty archive: %d %q %q", code, out, said)
	}
	if out, said, code := ask(nil, "none"); out != "" || !strings.Contains(said, "none") || code != 2 {
		t.Errorf("no file: %d %q %q", code, out, said)
	}
}
