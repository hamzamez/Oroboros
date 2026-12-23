package build

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// objects (examples/io/objects.oro) ASKS EVERY LOOSE OBJECT ITS NAME: a store of a fresh seed written here as Git's format is, listed whole in its ids' order; then with a content that is
// another's, a header that lies, a stream cut short and a file that is no stream, each said by its id and every object after it still read, so a reader put to the next one has nothing left of it.
func TestObjectsAsksEveryObjectItsName(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "objects.exe")
	if err := run("../../targets", "../../examples/io/objects.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	store := filepath.Join(dir, "objects")
	packed := func(b []byte) []byte {
		var z bytes.Buffer
		w := zlib.NewWriter(&z)
		if _, err := w.Write(b); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return z.Bytes()
	}
	put := func(id string, b []byte) {
		if err := os.MkdirAll(filepath.Join(store, id[:2]), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(store, id[:2], id[2:]), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lines, say := map[string]string{}, map[string]string{}
	object := func(head, body string) (string, []byte) {
		b := []byte(head + "\x00" + body)
		return fmt.Sprintf("%x", sha1.Sum(b)), b
	}
	for i := 0; i < 40; i++ {
		kind := []string{"blob", "tree", "commit", "tag"}[r.Intn(4)]
		body := strings.Repeat(string([]byte{byte(r.Intn(256)), byte(r.Intn(256))}), r.Intn(5000))
		id, b := object(fmt.Sprintf("%s %d", kind, len(body)), body)
		put(id, packed(b))
		lines[id] = fmt.Sprintf("%s %s %d\n", id, kind, len(body))
	}
	if err := os.WriteFile(filepath.Join(store, "info"), []byte("not an object"), 0o644); err != nil {
		t.Fatal(err)
	}
	ask := func(args ...string) (string, string, int) {
		c := program(exe, args...)
		c.Dir = dir
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return out.String(), said.String(), c.ProcessState.ExitCode()
	}
	sorted := func(m map[string]string) string {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		s := ""
		for _, k := range ks {
			s += m[k]
		}
		return s
	}
	if out, said, code := ask("objects"); out != sorted(lines) || said != "" || code != 0 {
		t.Fatalf("seed %d: %d %q\n%swant\n%s", seed, code, said, out, sorted(lines))
	}
	bad := func(id string, b []byte, what string) {
		put(id, b)
		delete(lines, id)
		say[id] = "objects: " + id + ": " + what + "\n"
	}
	id, b := object("blob 3", "abc")
	bad(id, packed([]byte("blob 3\x00abd")), "the content is not its id's")
	id, b = object("blob 4", "abc")
	bad(id, packed(b), "the header does not say the content's size")
	id, b = object("blob 5", "abcde")
	bad(id, packed(b)[:12], "unexpected EOF")
	id, _ = object("blob 1", "z")
	bad(id, []byte("not a stream"), "zlib: invalid header")
	id, _ = object("blob 1", "y")
	bad(id, nil, "unexpected EOF")
	if out, said, code := ask("objects"); out != sorted(lines) || said != sorted(say) || code != 1 {
		t.Errorf("seed %d, damaged: %d\n%swant\n%s\n%s", seed, code, said, sorted(say), out)
	}
	if out, said, code := ask("none"); out != "" || !strings.Contains(said, "the directory:") || code != 2 {
		t.Errorf("no directory: %d %q %q", code, out, said)
	}
}
