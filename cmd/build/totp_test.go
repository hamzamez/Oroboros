package build

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// totp (examples/crypto/totp.oro) IS RFC 6238's CODE: the RFC's six vectors of SHA-1 (Appendix B), 8 digits; random secrets and times
// of a fresh seed against the same computation by Go's crypto/hmac and crypto/sha1, of 6, 7 and 8 digits, the secret in lower case
// and unpadded as authenticators write it; a secret that is no base32 said, status 1; a wrong usage, status 2.
func TestTotpIsRFC6238sCode(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "totp.exe")
	if err := run("../../targets", "../../examples/crypto/totp.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	do := func(args ...string) (string, string, int) {
		c := exec.Command(exe, args...)
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return strings.TrimSpace(out.String()), said.String(), c.ProcessState.ExitCode()
	}
	const rfc = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ" // "12345678901234567890"
	for _, v := range []struct{ t, code string }{{"59", "94287082"}, {"1111111109", "07081804"}, {"1111111111", "14050471"},
		{"1234567890", "89005924"}, {"2000000000", "69279037"}, {"20000000000", "65353130"}} {
		if got, said, status := do(rfc, v.t, "8"); got != v.code || status != 0 {
			t.Errorf("at %s: %q (status %d, %q), want %s", v.t, got, status, said, v.code)
		}
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	for round := 0; round < 12; round++ {
		key := make([]byte, 10+r.Intn(30))
		r.Read(key)
		at := r.Int63n(1 << 40)
		d := 6 + r.Intn(3)
		mac := hmac.New(sha1.New, key)
		mac.Write(binary.BigEndian.AppendUint64(nil, uint64(at/30)))
		h := mac.Sum(nil)
		o := h[19] & 15
		n := (uint32(h[o])&127)<<24 | uint32(h[o+1])<<16 | uint32(h[o+2])<<8 | uint32(h[o+3])
		want := fmt.Sprintf("%0*d", d, int(n)%[]int{1000000, 10000000, 100000000}[d-6])
		secret := strings.ToLower(strings.TrimRight(base32.StdEncoding.EncodeToString(key), "="))
		if got, said, status := do(secret, fmt.Sprint(at), fmt.Sprint(d)); got != want || status != 0 {
			t.Fatalf("seed %d: %x at %d, %d digits: %q (status %d, %q), want %s", seed, key, at, d, got, status, said, want)
		}
	}
	if _, said, status := do("not base32!"); status != 1 || !strings.Contains(said, "no base32") {
		t.Errorf("a secret that is no base32: status %d, %q", status, said)
	}
	if _, said, status := do(rfc, "59", "9"); status != 2 || !strings.Contains(said, "usage") {
		t.Errorf("nine digits: status %d, %q", status, said)
	}
}
