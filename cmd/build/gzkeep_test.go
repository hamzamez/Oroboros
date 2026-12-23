package build

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gzkeep (examples/io/gzkeep.oro) KEEPS A FILE'S NAME AND TIME IN ITS HEADER: what it writes read back by Go, and expanded elsewhere under another file name it is the same file at the
// same time. A header's name that climbs is its last element, in the stream's directory, and nothing is written over.
func TestGzkeepKeepsANameAndATime(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "gzkeep.exe")
	if err := run("../../targets", "../../examples/io/gzkeep.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	ask := func(args ...string) (string, int) {
		c := program(exe, args...)
		c.Dir = dir
		var said bytes.Buffer
		c.Stdout, c.Stderr = &said, &said
		_ = c.Run()
		return said.String(), c.ProcessState.ExitCode()
	}
	at := func(ns ...string) string { return filepath.Join(append([]string{dir}, ns...)...) }
	put := func(b []byte, ns ...string) {
		if err := os.MkdirAll(filepath.Dir(at(ns...)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at(ns...), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	when := time.Date(2020, 5, 6, 7, 8, 9, 0, time.UTC)
	text := []byte(strings.Repeat("a text that is kept\n", 400))
	put(text, "in", "notes.txt")
	if err := os.Chtimes(at("in", "notes.txt"), when, when); err != nil {
		t.Fatal(err)
	}
	if said, code := ask(filepath.Join("in", "notes.txt")); said != "" || code != 0 {
		t.Fatalf("%d %q", code, said)
	}
	b, err := os.ReadFile(at("in", "notes.txt.gz"))
	if err != nil {
		t.Fatal(err)
	}
	z, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(z); err != nil || !bytes.Equal(got, text) || z.Name != "notes.txt" || !z.ModTime.Equal(when) {
		t.Fatalf("%v, %d bytes, named %q at %v", err, len(got), z.Name, z.ModTime)
	}
	same := func(ns ...string) {
		t.Helper()
		got, err := os.ReadFile(at(ns...))
		if err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(at(ns...))
		if err != nil || !bytes.Equal(got, text) || !info.ModTime().Equal(when) {
			t.Errorf("%v: %d bytes at %v", ns, len(got), info.ModTime())
		}
	}
	put(b, "out", "other.gz")
	if said, code := ask("-d", filepath.Join("out", "other.gz")); said != "" || code != 0 {
		t.Fatalf("-d: %d %q", code, said)
	}
	same("out", "notes.txt")
	if said, code := ask("-d", filepath.Join("out", "other.gz")); !strings.Contains(said, "notes.txt") || code != 1 {
		t.Errorf("a file that is there: %d %q", code, said)
	}

	stream := func(name string) []byte {
		var b bytes.Buffer
		w := gzip.NewWriter(&b)
		w.Name, w.ModTime = name, when
		if _, err := w.Write(text); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	for i, name := range []string{"../../climb", `..\..\climb`, "/climb", ""} {
		put(stream(name), "c"+string(rune('0'+i)), "climb.gz")
		if said, code := ask("-d", filepath.Join("c"+string(rune('0'+i)), "climb.gz")); said != "" || code != 0 {
			t.Errorf("%q: %d %q", name, code, said)
			continue
		}
		same("c"+string(rune('0'+i)), "climb")
	}
	if _, err := os.Stat(at("climb")); err == nil {
		t.Error("a file was written outside the stream's directory")
	}
	put(stream(""), "bare")
	put(text, "text.gz")
	for _, c := range []struct {
		says string
		args []string
	}{{"the stream has no name", []string{"-d", "bare"}}, {"gzip: invalid header", []string{"-d", "text.gz"}}, {"open none", []string{"none"}}, {"usage:", []string{"-x", "bare"}}} {
		if said, code := ask(c.args...); !strings.Contains(said, c.says) || code == 0 {
			t.Errorf("%v: %d %q, want %q", c.args, code, said, c.says)
		}
	}
}
