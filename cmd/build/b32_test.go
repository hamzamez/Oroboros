package build

import (
	"bytes"
	"encoding/base32"
	"math/rand"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// b32 (examples/codec/b32.oro) IS GO'S BASE32 AS A STREAM: random inputs of a fresh seed, of every length's class mod 5, encoded by
// both alphabets as Go's encoding/base32 encodes them, and decoded back, D ∘ E = id; the hex alphabet's encodings of two inputs of
// one length ordered as the inputs are, E_hex monotone (RFC 4648 §7), which the standard alphabet is not; and letters that are none
// said, what came before written, the status 1.
func TestB32IsGosBase32AsAStream(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "b32.exe")
	if err := run("../../targets", "../../examples/codec/b32.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	do := func(in []byte, args ...string) ([]byte, string, int) {
		c := exec.Command(exe, args...)
		c.Stdin = bytes.NewReader(in)
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return out.Bytes(), said.String(), c.ProcessState.ExitCode()
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	enc := func(hex bool, x []byte) string {
		e, args := base32.StdEncoding, []string{}
		if hex {
			e, args = base32.HexEncoding, []string{"-x"}
		}
		y, said, status := do(x, args...)
		if want := e.EncodeToString(x) + "\n"; string(y) != want || status != 0 {
			t.Fatalf("seed %d: %x as %q (status %d, %q); want %q", seed, x, y, status, said, want)
		}
		back, said, status := do(y, append(args, "-d")...)
		if !bytes.Equal(back, x) || status != 0 {
			t.Fatalf("seed %d: %q read back as %x (status %d, %q); want %x", seed, y, back, status, said, x)
		}
		return strings.TrimSpace(string(y))
	}
	for round := 0; round < 10; round++ {
		n := round + r.Intn(40)
		x, z := make([]byte, n), make([]byte, n)
		r.Read(x)
		r.Read(z)
		enc(false, x)
		ex, ez := enc(true, x), enc(true, z)
		if (ex < ez) != (bytes.Compare(x, z) < 0) {
			t.Fatalf("seed %d: the hex alphabet's order is not the bytes': %x %x, %s %s", seed, x, z, ex, ez)
		}
	}
	// the standard alphabet breaks it: 0xb0 < 0xd0, and their letters are "WA" and "2A", '2' before 'W'
	if a, b := base32.StdEncoding.EncodeToString([]byte{0xb0}), base32.StdEncoding.EncodeToString([]byte{0xd0}); !(a > b) {
		t.Errorf("the standard alphabet orders %s before %s, as the bytes: the test's example is wrong", a, b)
	}
	if out, said, status := do([]byte("MZXW6YTB!!!!!!!!"), "-d"); status != 1 || !strings.Contains(said, "illegal base32") || len(out) == 0 {
		t.Errorf("letters that are none: %q, %q, status %d", out, said, status)
	}
}
