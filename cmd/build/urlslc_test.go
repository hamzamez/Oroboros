package build

import (
	"bytes"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// urls (examples/net/urls.oro) IS RFC 3986's RESOLUTION: random references of a fresh seed, made of the RFC's own pieces (dots, a
// scheme, an authority, a query, a fragment, an empty path), resolved against random bases, against Go's ResolveReference; a line that
// is no reference is said with its number and the status is 1, and a base that is no absolute URL gives 2.
func TestUrlsIsRFC3986sResolution(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "urls.exe")
	if err := run("../../targets", "../../examples/net/urls.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	urls := func(in string, args ...string) (string, string, int) {
		c := program(exe, args...)
		c.Stdin = strings.NewReader(in)
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return strings.ReplaceAll(out.String(), "\r\n", "\n"), said.String(), c.ProcessState.ExitCode()
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	pick := func(xs ...string) string { return xs[r.Intn(len(xs))] }
	seg := func() string { return pick("a", "b", ".", "..", "g;x", "%41", "") }
	path := func() string {
		var p []string
		for i := 0; i < r.Intn(4); i++ {
			p = append(p, seg())
		}
		return pick("", "/") + strings.Join(p, "/") + pick("", "/")
	}
	for round := 0; round < 6; round++ {
		base := pick("http", "https", "ftp") + "://" + pick("a", "u@h:8080", "x.y") + "/" + strings.TrimPrefix(path(), "/") + pick("", "?q", "?q=1&r")
		var in, want strings.Builder
		wantSt, bad := 0, 0
		b, err := url.Parse(base)
		if err != nil {
			continue
		}
		for i := 0; i < 40; i++ {
			// an authority, "/"+"/h", written so that no reader of the check takes it for a comment
			ref := pick("", "http:", "g:", "/"+"/h") + path() + pick("", "?y", "?") + pick("", "#s", "#")
			if r.Intn(15) == 0 {
				ref = "http://%zz"
			}
			in.WriteString(ref + "\n")
			if u, err := url.Parse(ref); err == nil {
				want.WriteString(b.ResolveReference(u).String() + "\n")
			} else {
				wantSt, bad = 1, bad+1 // no reference to Go either, `//h%41/` among them: said, with its line
			}
		}
		got, said, st := urls(in.String(), base)
		if got != want.String() || st != wantSt || strings.Count(said, "urls: line ") != bad {
			t.Fatalf("seed %d, round %d, base %s: status %d (want %d), said %q\n--- got\n%s--- want\n%s--- in\n%s", seed, round, base, st, wantSt, said, got, want.String(), in.String())
		}
	}
	if _, said, st := urls("", "rel/path"); st != 2 || !strings.HasPrefix(said, "urls: ") {
		t.Errorf("a base that is no absolute URL: status %d, %q", st, said)
	}
}

// lc (examples/io/lc.oro) COUNTS LINES: random files of a fresh seed, empty, ending in a newline or not, with \r\n and long lines, each
// counted as POSIX's lines and one more where the last is incomplete, and the total their sum; a file that is not there is said by the
// Logger, `lc: NAME: …`, and the status is 1.
func TestLcCountsLines(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "lc.exe")
	if err := run("../../targets", "../../examples/io/lc.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	var args []string
	var want strings.Builder
	total := 0
	for i := 0; i < 8; i++ {
		var b bytes.Buffer
		for j := 0; j < r.Intn(30); j++ {
			b.WriteString(strings.Repeat("x", r.Intn(3)*400))
			b.WriteString([]string{"\n", "\r\n", "\n"}[r.Intn(3)])
		}
		if r.Intn(2) == 0 {
			b.WriteString("tail")
		}
		name := filepath.Join(dir, fmt.Sprintf("f%d.txt", i))
		if err := os.WriteFile(name, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		n := bytes.Count(b.Bytes(), []byte("\n"))
		if b.Len() > 0 && b.Bytes()[b.Len()-1] != '\n' {
			n++
		}
		args = append(args, name)
		fmt.Fprintf(&want, "%d %s\n", n, name)
		total += n
	}
	fmt.Fprintf(&want, "%d total\n", total)
	c := program(exe, args...)
	var out, said bytes.Buffer
	c.Stdout, c.Stderr = &out, &said
	if err := c.Run(); err != nil || strings.ReplaceAll(out.String(), "\r\n", "\n") != want.String() {
		t.Fatalf("seed %d: %v %s\n--- got\n%s--- want\n%s", seed, err, said.String(), out.String(), want.String())
	}
	c = program(exe, filepath.Join(dir, "none"))
	said.Reset()
	c.Stderr = &said
	if err := c.Run(); err == nil || c.ProcessState.ExitCode() != 1 || !strings.HasPrefix(said.String(), "lc: ") {
		t.Errorf("a file that is not there: %v, %q", err, said.String())
	}
}
