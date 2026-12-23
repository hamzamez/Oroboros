package build

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"testing/iotest"
	"time"
)

// examples/testing/fscheck.oro SAYS WHAT GO'S TestFS SAYS (targets/go/testing/fstest.oro; golib-http-2026-12-22), of a directory and of a set of names,
// where the answer is also computed by the definition: a right path each, and none above another.
func TestFscheckAgreesWithTestFS(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe, tree := filepath.Join(dir, "fscheck.exe"), filepath.Join(dir, "tree")
	if err := run("../../targets", "../../examples/testing/fscheck.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	for _, p := range []string{"a.txt", "d/b", "d/e/c"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(tree, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tree, p), []byte(p), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Windows writes a directory's time in its parent's listing later than in the directory, a law TestFS finds broken until it has: said once here
	for _, d := range []string{"d/e", "d", "."} {
		if err := os.Chtimes(filepath.Join(tree, d), time.Time{}, time.Unix(1e9, 0)); err != nil {
			t.Fatal(err)
		}
	}
	owed := func(err error) (string, int) {
		if err == nil {
			return "", 0
		}
		return err.Error() + "\n", 1
	}
	for _, names := range [][]string{{"a.txt"}, {"d/e/c", "a.txt", "d"}, {"none"}, {"a.txt", "d/none"}, nil} {
		want, code := owed(fstest.TestFS(os.DirFS(tree), names...))
		if out, errs, status := ranFor(t, exe, "", append([]string{tree}, names...)...); out != want || status != code {
			t.Errorf("%q: status %d and %q, want %d and %q (stderr %q)", names, status, out, code, want, errs)
		}
	}
	for _, names := range [][]string{{"a"}, {"a", "b/c", "b/d"}, {"a", "a/b"}, {"x/y/z", "x/y"}, {"../a"}, {"/a"}, {"a//b"}, {"a b", "ü/π"}, {"ab", "a/b"}} {
		m, tree := fstest.MapFS{}, true
		for _, n := range names {
			m[n] = &fstest.MapFile{Mode: 0o644}
			tree = tree && n == filepath.ToSlash(filepath.Clean(n)) && n[0] != '/' && n[0] != '.'
			for _, o := range names {
				tree = tree && !strings.HasPrefix(o, n+"/")
			}
		}
		_, code := owed(fstest.TestFS(m, names...))
		if tree != (code == 0) {
			t.Fatalf("%q: a tree is %v and Go says %d", names, tree, code)
		}
		if out, errs, status := ranFor(t, exe, strings.Join(names, "\n")+"\n", "-"); status != code || (out == "") != tree {
			t.Errorf("- %q: status %d and %q, want %d (stderr %q)", names, status, out, code, errs)
		}
	}
	if _, _, status := ranFor(t, exe, ""); status != 2 {
		t.Errorf("no directory: status %d, want 2", status)
	}
}

// examples/testing/cuts.oro FINDS GO'S gzip INDEPENDENT OF THE CUT (targets/go/testing/iotest.oro): each line is the digest of the text compressed here, and a
// file that is cut short or changed is refused.
func TestCutsReadsTheSameWordHoweverItIsCut(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "cuts.exe")
	if err := run("../../targets", "../../examples/testing/cuts.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	if err := iotest.TestReader(strings.NewReader("ab"), []byte("ab")); err != nil {
		t.Fatal(err)
	}
	for i, text := range []string{"", "a", strings.Repeat("a line of text\n", 5000)} {
		var z bytes.Buffer
		w := gzip.NewWriter(&z)
		w.Write([]byte(text))
		w.Close()
		file := filepath.Join(dir, fmt.Sprint(i))
		check := func(b []byte, want string, code int) {
			if err := os.WriteFile(file, b, 0o644); err != nil {
				t.Fatal(err)
			}
			if out, errs, status := ranFor(t, exe, "", file); out != want || status != code {
				t.Errorf("text %d: status %d and %q, want %d and %q (stderr %q)", i, status, out, code, want, errs)
			}
		}
		want := ""
		for _, name := range []string{"whole", "a byte at a time", "halves", "the end beside the data"} {
			want += fmt.Sprintf("%x %d %s\n", sha256.Sum256([]byte(text)), len(text), name)
		}
		check(z.Bytes(), want, 0)
		check(z.Bytes()[:z.Len()-1], "", 1)
		broken := bytes.Clone(z.Bytes())
		broken[len(broken)-5] ^= 1 // the checksum's
		check(broken, "", 1)
	}
}

// examples/testing/speed.oro MEASURES WHAT IT SAYS (targets/go/testing.oro): the count is the one asked of the host, the MB/s the bytes over
// the time, and a digest kept allocates nothing, which testing.AllocsPerRun says here too. Of the times themselves nothing is asked.
func TestSpeedRunsEachDigestAsOftenAsItSays(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "speed.exe")
	if err := run("../../targets", "../../examples/testing/speed.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	h, data := sha256.New(), make([]byte, 100000)
	allocs := testing.AllocsPerRun(100, func() { h.Reset(); h.Write(data) })
	out, errs, status := ranFor(t, exe, "", "-n", "100000", "-test.benchtime", "37x")
	want := `^BenchmarkCRC32 +37\t +[\d.]+ ns/op\t *([\d.]+) MB/s +0 B/op\t +0 allocs/op
BenchmarkMD5 +37\t +[\d.]+ ns/op\t *([\d.]+) MB/s +0 B/op\t +0 allocs/op
BenchmarkSHA256 +37\t +[\d.]+ ns/op\t *([\d.]+) MB/s +0 B/op\t +0 allocs/op
BenchmarkSHA512 +37\t +[\d.]+ ns/op\t *([\d.]+) MB/s +0 B/op\t +0 allocs/op
` + fmt.Sprint(allocs) + ` allocations
$`
	if status != 0 || !regexp.MustCompile(want).MatchString(out) {
		t.Errorf("status %d and\n%s(stderr %q)", status, out, errs)
	}
	if _, _, status := ranFor(t, exe, "", "-n", "-1"); status != 2 {
		t.Errorf("-n -1: status %d, want 2", status)
	}
}
