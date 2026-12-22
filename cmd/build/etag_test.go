package build

import (
	"bytes"
	"crypto/md5"
	"fmt"
	"os/exec"
	"path/filepath"
	"testing"
)

// examples/crypto/etag.oro NAMES A FILE AS AN OBJECT STORE DOES, on a machine that refuses MD5 as on one that does not (targets/go/crypto/fips140.oro): under
// GODEBUG=fips140=only Go's crypto/md5 ends a program, and the answer here is the same as without it, so the digests are taken in
// WithoutEnforcement and nothing else is.
func TestEtagIsTheStoresName(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	exe := filepath.Join(t.TempDir(), "etag.exe")
	if err := run("../../targets", "../../examples/crypto/etag.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	name := func(p []byte, part int) string {
		if len(p) <= part {
			return fmt.Sprintf("%x\n", md5.Sum(p))
		}
		all, n := md5.New(), 0
		for ; len(p) > 0; n++ {
			d := md5.Sum(p[:min(part, len(p))])
			all.Write(d[:])
			p = p[min(part, len(p)):]
		}
		return fmt.Sprintf("%x-%d\n", all.Sum(nil), n)
	}
	text := bytes.Repeat([]byte("0123456789"), 30000)
	for _, mode := range []string{"off", "on", "only"} {
		t.Setenv("GODEBUG", "fips140="+mode)
		for _, c := range []struct{ n, part int }{{0, 7}, {7, 7}, {8, 7}, {21, 7}, {300000, 65536}} {
			if st, out, why := cryptoRun(t, exe, text[:c.n], fmt.Sprint(c.part)); st != 0 || string(out) != name(text[:c.n], c.part) {
				t.Errorf("fips140=%s, %d bytes in parts of %d: status %d, %q, want %q; %.200s", mode, c.n, c.part, st, out, name(text[:c.n], c.part), why)
			}
		}
	}
	if st, _, _ := cryptoRun(t, exe, text[:10001], "1"); st != 1 {
		t.Errorf("10,001 parts: status %d, want 1", st)
	}
	if st, _, _ := cryptoRun(t, exe, nil, "0"); st != 2 {
		t.Errorf("parts of 0 bytes: status %d, want 2", st)
	}
}
