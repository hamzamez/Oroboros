package build

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// SHA256SUM AGREES WITH GO'S DIGEST (examples/hash/sha256sum.oro, golibsha-2026-12-18): the program, built for Go, prints for each
// file named its SHA-256 in hexadecimal, two spaces and the name, the digest Go's crypto/sha256 computes here of the same bytes: an
// empty file, three bytes, and a megabyte of random bytes, sixteen thousand blocks streamed through the hash. A file that cannot be
// read is said on standard error, the others still printed, and the status is 1.
func TestSha256sumAgreesWithGo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "sha256sum.exe")
	if err := run("../../targets", "../../examples/hash/sha256sum.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	big := make([]byte, 1<<20)
	rand.Read(big)
	files := map[string][]byte{"empty": nil, "abc": []byte("abc"), "big": big}
	var args, want []string
	for _, n := range []string{"empty", "abc", "big"} {
		p := filepath.Join(dir, n)
		if err := os.WriteFile(p, files[n], 0o644); err != nil {
			t.Fatal(err)
		}
		d := sha256.Sum256(files[n])
		args = append(args, p)
		want = append(want, hex.EncodeToString(d[:])+"  "+p)
	}
	missing := filepath.Join(dir, "missing")
	cmd := program(exe, append(args[:1:1], append([]string{missing}, args[1:]...)...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	got := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")), "\n")
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("printed\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if code := cmd.ProcessState.ExitCode(); code != 1 || !strings.Contains(stderr.String(), "missing: cannot be read") {
		t.Errorf("a file that cannot be read: status %d (%v), standard error %q; want 1 and the file named", code, err, stderr.String())
	}
}
