package build

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// gz (examples/io/gz.oro) IS GZIP'S CODE AND ITS INVERSE: random inputs of a fresh seed, empty, runs, text and noise, compressed by
// it and read back by Go's own gzip, and Go's stream expanded by it, each the bytes it began as (D ∘ C = id, RFC 1952). A stream
// that is no gzip, or whose payload is corrupted, is said, and the status is 1.
func TestGzIsGzipsCodeAndItsInverse(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "gz.exe")
	if err := run("../../targets", "../../examples/io/gz.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	gz := func(in []byte, args ...string) ([]byte, string, int) {
		c := program(exe, args...)
		c.Stdin = bytes.NewReader(in)
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return out.Bytes(), said.String(), c.ProcessState.ExitCode()
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	for round := 0; round < 8; round++ {
		var in []byte
		switch round % 4 {
		case 1:
			in = bytes.Repeat([]byte{byte(r.Intn(256))}, r.Intn(200000))
		case 2:
			in = []byte(strings.Repeat("the files of a tree that are the same\n", r.Intn(5000)))
		case 3:
			in = make([]byte, r.Intn(300000))
			r.Read(in)
		}
		z, said, st := gz(in)
		if st != 0 {
			t.Fatalf("seed %d, round %d: compressing, status %d: %s", seed, round, st, said)
		}
		zr, err := gzip.NewReader(bytes.NewReader(z))
		if err != nil {
			t.Fatalf("seed %d, round %d: Go reads no gzip stream: %v", seed, round, err)
		}
		back, err := io.ReadAll(zr)
		if err != nil || !bytes.Equal(back, in) {
			t.Fatalf("seed %d, round %d: Go's expansion of it is not the input (%d bytes of %d): %v", seed, round, len(back), len(in), err)
		}
		var goz bytes.Buffer
		w := gzip.NewWriter(&goz)
		w.Write(in)
		w.Close()
		if out, said, st := gz(goz.Bytes(), "-d"); st != 0 || !bytes.Equal(out, in) {
			t.Fatalf("seed %d, round %d: Go's stream expanded, status %d, %d bytes of %d: %s", seed, round, st, len(out), len(in), said)
		}
		if len(z) >= 18 {
			bad := append([]byte{}, z...)
			// the trailer's CRC-32, its first byte: a flip in the payload may fall in a final block's unused bits, which no decoder
			// reads (seed 1797822966975286800, a run of one byte), where the checksum of the bytes is always asked
			bad[len(bad)-8] ^= 0xff
			if _, said, st := gz(bad, "-d"); st != 1 || !strings.HasPrefix(said, "gz: ") {
				t.Fatalf("seed %d, round %d: a corrupted stream gave status %d, %q", seed, round, st, said)
			}
		}
	}
	if _, said, st := gz([]byte("no gzip"), "-d"); st != 1 || !strings.HasPrefix(said, "gz: ") {
		t.Errorf("a stream that is no gzip: status %d, %q", st, said)
	}
	if _, _, st := gz(nil, "-x"); st != 2 {
		t.Errorf("a usage it does not know: status %d", st)
	}
}

// tarc (examples/os/tarc.oro) WRITES A TREE AS AN ARCHIVE: random trees of a fresh seed, read back by Go's archive/tar, every regular
// file a member named by its path from the root with `/`, in the walk's lexical order, its bytes the file's, and no other member.
func TestTarcWritesATreeAsAnArchive(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "tarc.exe")
	if err := run("../../targets", "../../examples/os/tarc.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	for round := 0; round < 5; round++ {
		root := filepath.Join(dir, fmt.Sprintf("t%d", round))
		folders := []string{""}
		for i := 0; i < r.Intn(5); i++ {
			f := filepath.Join(folders[r.Intn(len(folders))], []string{"a", "b c", "é"}[r.Intn(3)]+fmt.Sprint(i))
			if err := os.MkdirAll(filepath.Join(root, f), 0o755); err != nil {
				t.Fatal(err)
			}
			folders = append(folders, f)
		}
		os.MkdirAll(root, 0o755)
		want := map[string][]byte{}
		for i := 0; i < r.Intn(15); i++ {
			name := filepath.ToSlash(filepath.Join(folders[r.Intn(len(folders))], fmt.Sprintf("f %d", i)))
			b := make([]byte, []int{0, 1, 511, 512, 513, 5000}[r.Intn(6)])
			r.Read(b)
			if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), b, 0o644); err != nil {
				t.Fatal(err)
			}
			want[name] = b
		}
		c := program(exe, root)
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		if err := c.Run(); err != nil {
			t.Fatalf("seed %d, round %d: %v %s", seed, round, err, said.String())
		}
		tr := tar.NewReader(&out)
		var names []string
		for {
			h, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("seed %d, round %d: Go reads no archive: %v", seed, round, err)
			}
			b, _ := io.ReadAll(tr)
			if w, ok := want[h.Name]; !ok || !bytes.Equal(w, b) {
				t.Fatalf("seed %d, round %d: member %q is not the file (%d bytes, known %v)", seed, round, h.Name, len(b), ok)
			}
			names = append(names, h.Name)
		}
		if len(names) != len(want) || !sort.SliceIsSorted(names, func(i, j int) bool { return lexicalWalk(names[i], names[j]) }) {
			t.Fatalf("seed %d, round %d: members %q, want the %d files in the walk's order", seed, round, names, len(want))
		}
	}
}

// lexicalWalk is WalkDir's order of two paths: by their elements, each compared as a string.
func lexicalWalk(a, b string) bool {
	x, y := strings.Split(a, "/"), strings.Split(b, "/")
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return x[i] < y[i]
		}
	}
	return len(x) < len(y)
}
