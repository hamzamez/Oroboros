package build

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// grep (examples/lines/grep.oro) IS THE FILTER OF A FILE'S LINES BY A PATTERN, Go's regexp: random files and patterns from a fresh seed against the filter written here, every set of flags; and the laws that make it one, that two files'
// answer is their answers one after the other, and that a pattern and its complement part the lines between them.
func TestGrepIsAFilterOfLines(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "grep.exe")
	if err := run("../../targets", "../../examples/lines/grep.oro", "go", exe, "../../lib", false, false, ""); err != nil {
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
	lines := func(s string) []string {
		if s == "" {
			return nil
		}
		return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	}
	want := func(flags, pattern string, files []string, text map[string]string) (string, int) {
		if strings.Contains(flags, "i") {
			pattern = "(?i)" + pattern
		}
		re, b, found := regexp.MustCompile(pattern), strings.Builder{}, 1
		for _, f := range files {
			name, k := "", 0
			if len(files) > 1 {
				name = f + ":"
			}
			for i, l := range lines(text[f]) {
				if re.MatchString(l) == strings.Contains(flags, "v") {
					continue
				}
				k, found = k+1, 0
				switch {
				case strings.Contains(flags, "c"):
				case strings.Contains(flags, "n"):
					fmt.Fprintf(&b, "%s%d:%s\n", name, i+1, l)
				default:
					fmt.Fprintf(&b, "%s%s\n", name, l)
				}
			}
			if strings.Contains(flags, "c") {
				fmt.Fprintf(&b, "%s%d\n", name, k)
			}
		}
		return b.String(), found
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	text := map[string]string{"none.txt": "", "empty.txt": "\n\n", "last.txt": "a\nno end"}
	pieces := []string{"a", "b", "ab", " ", "", "Beta", "9", "é", "\r", "."}
	for _, f := range []string{"x.txt", "y.txt"} {
		var b strings.Builder
		for range 40 {
			for range r.Intn(5) {
				b.WriteString(pieces[r.Intn(len(pieces))])
			}
			b.WriteByte('\n')
		}
		text[f] = b.String()
	}
	var files []string
	for f, s := range text {
		files = append(files, f)
		if err := os.WriteFile(filepath.Join(dir, f), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	patterns := []string{"a", "^$", "a.*b", "(b|9)$", "[^a ]", "beta", `\.`, "", "zz"}
	for range 60 {
		flags, args := "", []string(nil)
		for _, f := range "vnci" {
			if r.Intn(3) == 0 {
				flags += string(f)
				args = append(args, "-"+string(f))
			}
		}
		p, fs := patterns[r.Intn(len(patterns))], files[:0:0]
		for range 1 + r.Intn(3) {
			fs = append(fs, files[r.Intn(len(files))])
		}
		w, code := want(flags, p, fs, text)
		if got, said, c := ask(append(append(args, p), fs...)...); got != w || said != "" || c != code {
			t.Fatalf("seed %d: grep %v %q %v: status %d, %q\n got %q\nwant %d, %q", seed, args, p, fs, c, said, got, code, w)
		}
	}
	// a filter and its complement part the lines
	a, _, _ := ask("-c", "a", "x.txt")
	b, _, _ := ask("-v", "-c", "a", "x.txt")
	var m, n int
	if _, err := fmt.Sscan(a+b, &m, &n); err != nil || m+n != len(lines(text["x.txt"])) {
		t.Errorf("%d lines have a and %d have not, of %d", m, n, len(lines(text["x.txt"])))
	}
	for _, c := range []struct {
		args      []string
		out, said string
		code      int
	}{
		{[]string{"(", "x.txt"}, "", "grep: error parsing regexp", 2},
		{[]string{"end", "nofile", "last.txt"}, "last.txt:no end\n", "grep: open nofile", 2},
		{[]string{"a"}, "", "usage: grep", 2},
		{[]string{"-n"}, "", "usage: grep", 2},
	} {
		if out, said, code := ask(c.args...); out != c.out || !strings.Contains(said, c.said) || code != c.code {
			t.Errorf("grep %v: status %d, %q, said %q; want %d, %q, %q", c.args, code, out, said, c.code, c.out, c.said)
		}
	}
	// NO LINE IS COPIED: each is lent to the matcher and to the writer, a part of the file's bytes
	if n := strings.Count(lastCode, "make([]byte"); n != 0 {
		t.Errorf("%d tables are made by the program, want none: a line is a part of its file", n)
	}
}
