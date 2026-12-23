package build

import (
	"archive/zip"
	"bytes"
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

// unzip (examples/os/unzip.oro) WRITES OUT THE MAP AN ARCHIVE IS: archives of a fresh seed, a name repeated and folders among their entries, read back from the directory as the map
// where a later entry wins; its listing is each header in order and the sum of the sizes, past 2^64 too; -t finds content that is not its checksum's, and says which. NO NAME WRITES
// OUTSIDE THE DIRECTORY: each that climbs or begins at a root is refused by name, the entries after it written still, and nothing is beside the directory.
func TestUnzipWritesTheMapAnArchiveIs(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "unzip.exe")
	if err := run("../../targets", "../../examples/os/unzip.oro", "go", exe, "../../lib", false, false, ""); err != nil {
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
	type entry struct {
		name string
		text []byte
	}
	when := time.Date(2026, 12, 20, 4, 30, 0, 0, time.UTC)
	write := func(name string, es []entry) {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		for i, e := range es {
			f, err := w.CreateHeader(&zip.FileHeader{Name: e.name, Method: uint16(8 * (i % 2)), Modified: when})
			if err != nil {
				t.Fatal(err)
			}
			if len(e.text) > 0 {
				if _, err := f.Write(e.text); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tree := func(root string) map[string]string {
		m := map[string]string{}
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				t.Fatal(err)
			}
			if !d.IsDir() {
				b, _ := os.ReadFile(p)
				r, _ := filepath.Rel(root, p)
				m[filepath.ToSlash(r)] = string(b)
			}
			return nil
		})
		return m
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	for k := 0; k < 12; k++ {
		var es []entry
		want, list, sum := map[string]string{}, "", 0
		for i := r.Intn(9); i >= 0; i-- {
			e := entry{name: []string{"a.txt", "b/c.txt", "b/d/e", "é/ü.bin", "long/" + strings.Repeat("x", 60)}[r.Intn(5)], text: make([]byte, r.Intn(70000))}
			r.Read(e.text[:len(e.text)/2])
			if r.Intn(6) == 0 {
				e = entry{name: "folder/in/"}
			} else {
				want[e.name] = string(e.text)
			}
			es = append(es, e)
			list += fmt.Sprintf("%10d  2026-12-20 04:30  %s\n", len(e.text), e.name)
			sum += len(e.text)
		}
		a, out := fmt.Sprintf("a%d.zip", k), fmt.Sprintf("out%d", k)
		write(a, es)
		if got, said, code := ask("-l", a); got != list+fmt.Sprintf("%10d  %d entries\n", sum, len(es)) || said != "" || code != 0 {
			t.Errorf("seed %d, -l: %d %q\n%s", seed, code, said, got)
		}
		if got, said, code := ask("-t", a); got+said != "" || code != 0 {
			t.Errorf("seed %d, -t: %d %q %q", seed, code, got, said)
		}
		if got, said, code := ask(a, out); got+said != "" || code != 0 {
			t.Errorf("seed %d, written out: %d %q %q", seed, code, got, said)
		}
		got := tree(filepath.Join(dir, out))
		if len(got) != len(want) {
			t.Errorf("seed %d: %d files written, want %d", seed, len(got), len(want))
		}
		for n, w := range want {
			if got[n] != w {
				t.Errorf("seed %d: %s is not the content of its last entry", seed, n)
			}
		}
		for _, e := range es {
			if i, err := os.Stat(filepath.Join(dir, out, e.name)); err != nil || !i.IsDir() && !i.ModTime().Equal(when) {
				t.Errorf("seed %d: %s: its time, or no such file: %v", seed, e.name, err)
			}
		}
	}

	outside := []string{"../up.txt", "in/../../up.txt", "/up.txt", "..\\up.txt", "C:/up.txt", "C:up.txt", "../evil/up.txt"}
	var es []entry
	for _, n := range outside {
		es = append(es, entry{n, []byte("out")}, entry{"good" + fmt.Sprint(len(es)), []byte("in")})
	}
	write("evil.zip", es)
	before := tree(dir)
	got, said, code := ask("evil.zip", "evil")
	after := tree(dir)
	if got != "" || code != 1 {
		t.Errorf("names that leave the directory: %d %q", code, got)
	}
	for _, n := range outside {
		if !strings.Contains(said, "unzip: "+n+": ") {
			t.Errorf("%s is not said: %s", n, said)
		}
	}
	for n := range after {
		if _, old := before[n]; !old && !strings.HasPrefix(n, "evil/good") {
			t.Errorf("%s was written", n)
		}
	}
	if len(after) != len(before)+len(outside) {
		t.Errorf("%d files written, want the %d good ones", len(after)-len(before), len(outside))
	}

	// two entries of content that says it has 2^64 - 1 bytes: their sum is past a uint64
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	most := ^uint64(0)
	for _, n := range []string{"x", "y"} {
		if _, err := w.CreateRaw(&zip.FileHeader{Name: n, UncompressedSize64: most, Method: 8}); err != nil {
			t.Fatal(err)
		}
	}
	w.Close()
	_ = os.WriteFile(filepath.Join(dir, "big.zip"), b.Bytes(), 0o644)
	two := new(big.Int).Lsh(new(big.Int).SetUint64(most), 1).String()
	if got, _, code := ask("-l", "big.zip"); code != 0 || !strings.Contains(got, two+"  2 entries") {
		t.Errorf("the sum of two sizes of 2^64-1: %d\n%s", code, got)
	}

	// content that is not its checksum's: an entry stored as it is, one of its bytes changed
	write("bent.zip", []entry{{"one", []byte("the content of one")}, {"two", []byte("the content of two, and two, and two")}})
	bent, _ := os.ReadFile(filepath.Join(dir, "bent.zip"))
	i := bytes.Index(bent, []byte("content of one"))
	bent[i] ^= 1
	_ = os.WriteFile(filepath.Join(dir, "bent.zip"), bent, 0o644)
	if got, said, code := ask("-t", "bent.zip"); got != "" || code != 1 || said != "unzip: one: zip: checksum error\n" {
		t.Errorf("content changed: %d %q %q", code, got, said)
	}
	for _, args := range [][]string{{}, {"a0.zip"}, {"-l", "none.zip"}, {"unzip.exe.zip", "o"}} {
		if got, said, code := ask(args...); got != "" || said == "" || code != 2 {
			t.Errorf("%v: %d %q %q, want status 2 and a word of why", args, code, got, said)
		}
	}
}
