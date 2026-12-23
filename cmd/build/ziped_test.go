package build

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// ziped (examples/os/ziped.oro) RESTRICTS AND OVERRIDES THE WORD AN ARCHIVE IS, and decompresses nothing that stays: each entry kept has the header and the stored bytes it had, byte for
// byte, one whose content is not its checksum's too, and the archive's comment; a file added is read back with its content, its time to the second and DEFLATE, in place of every entry of its name. A
// name the archive has not, a directory given as a file, an output that is there already and no archive each say so.
func TestZipedEditsTheWordAnArchiveIs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "ziped.exe")
	if err := run("../../targets", "../../examples/os/ziped.oro", "go", exe, "../../lib", false, false, ""); err != nil {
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
	put := func(name string, b []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// an archive's entries as they are stored: the header Go reads, the bytes, and the content where it is one
	read := func(name string) ([]string, []string, string) {
		z, err := zip.OpenReader(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer z.Close()
		var names, stored []string
		for _, f := range z.File {
			r, err := f.OpenRaw()
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			names = append(names, f.Name)
			stored = append(stored, fmt.Sprintf("%+v %x", f.FileHeader, b))
		}
		return names, stored, z.Comment
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	if err := w.SetComment("kept, é"); err != nil {
		t.Fatal(err)
	}
	for i, n := range []string{"a.txt", "d/", "d/b.txt", "wrong", "a.txt", "é.txt", "big"} {
		h := &zip.FileHeader{Name: n, Method: uint16(8 * (i % 2)), Modified: time.Unix(1700000000+int64(i), 0), Comment: "c" + n}
		h.SetMode(0o640)
		text := []byte(strings.Repeat(fmt.Sprint(r.Intn(1000)), r.Intn(300)))
		if n == "wrong" {
			h.CRC32, h.UncompressedSize64, h.CompressedSize64 = 1, 3, 3
			f, err := w.CreateRaw(h)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Write([]byte("abc")); err != nil {
				t.Fatal(err)
			}
			continue
		}
		f, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if n != "d/" {
			if _, err := f.Write(text); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	put("in.zip", b.Bytes())
	names, stored, _ := read("in.zip")
	without := func(gone ...string) (string, string) {
		var n, s []string
		for i, m := range names {
			keep := true
			for _, g := range gone {
				keep = keep && g != m
			}
			if keep {
				n, s = append(n, m), append(s, stored[i])
			}
		}
		return strings.Join(n, "|"), strings.Join(s, "\n")
	}
	same := func(archive string, more int, gone ...string) {
		t.Helper()
		n, s, c := read(archive)
		wn, ws := without(gone...)
		k := len(n) - more
		if k < 0 || strings.Join(n[:k], "|") != wn || strings.Join(s[:k], "\n") != ws || c != "kept, é" {
			t.Fatalf("seed %d, %s: %q, comment %q, want %s stored as they were:\n%s\nwant\n%s", seed, archive, n, c, wn, strings.Join(s, "\n"), ws)
		}
	}

	if said, code := ask("-d", "in.zip", "less.zip", "a.txt", "d/"); said != "" || code != 0 {
		t.Fatalf("-d: %d %q", code, said)
	}
	same("less.zip", 0, "a.txt", "d/")
	if said, code := ask("-d", "in.zip", "one.zip", "none", "big"); said != "ziped: no such entry: none\n" || code != 1 {
		t.Errorf("-d of a name that is not there: %d %q", code, said)
	}
	same("one.zip", 0, "big")

	when := time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)
	texts := map[string][]byte{"a.txt": []byte(strings.Repeat("new ", 500)), "empty": {}}
	for n, text := range texts {
		put(n, text)
		if err := os.Chtimes(filepath.Join(dir, n), when, when); err != nil {
			t.Fatal(err)
		}
	}
	if said, code := ask("-a", "in.zip", "more.zip", "a.txt", filepath.Join(dir, "empty")); said != "" || code != 0 {
		t.Fatalf("-a: %d %q", code, said)
	}
	same("more.zip", 2, "a.txt")
	z, err := zip.OpenReader(filepath.Join(dir, "more.zip"))
	if err != nil {
		t.Fatal(err)
	}
	for i, n := range []string{"a.txt", "empty"} {
		f := z.File[len(z.File)-2+i]
		c, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		text, err := io.ReadAll(c)
		if f.Name != n || err != nil || !bytes.Equal(text, texts[n]) || !f.Modified.Equal(when) || f.Method != zip.Deflate || !f.Mode().IsRegular() {
			t.Errorf("%s: %s %v %v method %d mode %v, %d bytes", n, f.Name, err, f.Modified, f.Method, f.Mode(), len(text))
		}
	}
	z.Close()

	if err := os.Mkdir(filepath.Join(dir, "folder"), 0o755); err != nil {
		t.Fatal(err)
	}
	put("text", []byte("no archive"))
	for _, c := range []struct {
		says string
		args []string
	}{
		{"folder: not a regular file", []string{"-a", "in.zip", "bad.zip", "folder"}},
		{"a file: open none", []string{"-a", "in.zip", "bad2.zip", "none"}},
		{"the output: open in.zip", []string{"-d", "in.zip", "in.zip", "big"}},
		{"the archive: zip: not a valid zip file", []string{"-d", "text", "bad3.zip", "big"}},
		{"usage:", []string{"-x", "in.zip", "bad4.zip", "big"}},
	} {
		if said, code := ask(c.args...); code != 2 || !strings.Contains(said, c.says) {
			t.Errorf("%v: %d %q, want it to say %q", c.args, code, said, c.says)
		}
	}
	if _, err := zip.OpenReader(filepath.Join(dir, "bad.zip")); err == nil {
		t.Error("an archive whose file failed reads as whole")
	}
	if now, err := os.ReadFile(filepath.Join(dir, "in.zip")); err != nil || !bytes.Equal(now, b.Bytes()) {
		t.Error("the archive read was written")
	}
}
