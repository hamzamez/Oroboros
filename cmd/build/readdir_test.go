package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A DIRECTORY IS NOT AN EMPTY FILE (delta-2026-11-28): os.ReadAt of a directory
// fails on every host. Go's cell was a template that asked Stat for the size, 0
// for a directory here, read min(len b, 0) bytes and answered a success. Planted:
// that template, under another name, and it answers one.
func TestReadingADirectoryFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	isDir := filepath.ToSlash(filepath.Join(dir, "d"))
	if err := os.Mkdir(isDir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := func(use, call string) string {
		return `use io
use result
` + use + `
export fn main() {
    (b, read) = ` + call + `
    (n, r) = read
    case r {
        result.'ok(u) -> { io.print_line("read"); 0 }
        result.'err(e) -> { io.print_line("failed"); 0 }
    }
}
`
	}
	for _, target := range targetsFor(t, src("use os", `os.ReadAt("`+isDir+`", 0, out set { t ∈ Array(0..255) : len(t) <= 8 })`)) {
		got, err := runOn(t, src("use os", `os.ReadAt("`+isDir+`", 0, out set { t ∈ Array(0..255) : len(t) <= 8 })`), target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if got != "failed" {
			t.Errorf("%s: os.ReadAt of a directory says %q", target, got)
		}
	}
	// the template as it was
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "old"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("old/go.oro", `provides go old/host {
    use result
    pub fn ReadAt(path ∈ String, off ∈ 0..2^63-1, b ∈ Array(0..255) inout) (n ∈ 0..2^62, r ∈ result.Result((), error))
        ensure n <= len(b') && len(b') == len(b) {
        host expr "func() (int, error) { f, err := os.Open(${path}); if err != nil { return 0, err }; defer f.Close(); fi, err := f.Stat(); if err != nil { return 0, err }; m := int64(len(${b})); if rest := fi.Size() - int64(${off}); rest < m { m = max(rest, 0) }; return f.ReadAt(${b}[:m], int64(${off})) }()" import "os"
    }
}
`)
	write("p.oro", src("use old/host as old", `old.ReadAt("`+isDir+`", 0, out set { t ∈ Array(0..255) : len(t) <= 8 })`))
	exe := filepath.Join(root, "p.exe")
	if err := run("../../targets", filepath.Join(root, "p.oro"), "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	out, err := program(exe).Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(out)); got != "read" {
		t.Errorf("the template that asked Stat should say a directory was read, so the test can fail; it says %q", got)
	}
}
