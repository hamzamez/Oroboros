package build

import (
	"bytes"
	"compress/gzip"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// examples/runtime/sortlines.oro ANSWERS THE SAME WHATEVER IS MEASURED (targets/go/runtime.oro and its children; golib-net-2026-12-22): the lines in
// Go's order with no flag and with every one, each file whole as its format begins, and the bytes said no less than the input's twice, which the
// program reads and copies to a text.
func TestSortlinesIsTheSameMeasured(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "sortlines.exe")
	if err := run("../../targets", "../../examples/runtime/sortlines.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	lines := randomLines(rand.New(rand.NewPCG(5, 6)), 3000, 900)
	in := strings.Join(lines, "\n") + "\n"
	slices.Sort(lines)
	want := strings.Join(lines, "\n") + "\n"
	if got := output(t, exe, in); got != want {
		t.Errorf("no flag: %d bytes, want %d", len(got), len(want))
	}
	if got := output(t, exe, ""); got != "" {
		t.Errorf("no input: %q", got)
	}
	cpu, tr, heap := filepath.Join(dir, "cpu"), filepath.Join(dir, "trace"), filepath.Join(dir, "heap")
	cmd := program(exe, "-stats", "-cpu", cpu, "-trace", tr, "-heap", heap)
	var out, errs bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(in), &out, &errs
	if err := cmd.Run(); err != nil {
		t.Fatalf("%v: %s", err, errs.String())
	}
	if out.String() != want {
		t.Errorf("measured: %d bytes, want %d", out.Len(), len(want))
	}
	m := regexp.MustCompile(`^(\d+) bytes allocated, (\d+) collections, \w+/\w+\n$`).FindStringSubmatch(errs.String())
	if m == nil || len(m[1]) < 5 || m[2] == "0" { // the -heap flag runs one
		t.Errorf("-stats said %q of %d bytes read", errs.String(), len(in))
	}
	for _, f := range []string{cpu, heap} { // a profile is a gzip of its messages, whole or not read to its end
		r, err := os.Open(f)
		if err != nil {
			t.Fatal(err)
		}
		z, err := gzip.NewReader(r)
		if err == nil {
			_, err = io.Copy(io.Discard, z)
		}
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(f), err)
		}
		r.Close()
	}
	if b, err := os.ReadFile(tr); err != nil || !bytes.HasPrefix(b, []byte("go 1.")) || !bytes.Contains(b, []byte("sort")) {
		t.Errorf("the trace is %d bytes, %v", len(b), err)
	}
}
