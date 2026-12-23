package build

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"math/rand"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// sig (examples/crypto/sig.oro) IS Ed25519 WITH ITS LAW: RFC 8032's first vector; random seeds and messages of a fresh seed, each
// key and signature Go's crypto/ed25519's, and the law, verify(pub(k), m, sign(k, m)), "ok"; a bit of the message or of the signature
// flipped, "bad", status 1; a seed that is not 32 bytes in hex, status 2.
func TestSigIsEd25519WithItsLaw(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "sig.exe")
	if err := run("../../targets", "../../examples/crypto/sig.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	do := func(in []byte, args ...string) (string, int) {
		c := exec.Command(exe, args...)
		c.Stdin = bytes.NewReader(in)
		var out bytes.Buffer
		c.Stdout = &out
		_ = c.Run()
		return strings.TrimSpace(out.String()), c.ProcessState.ExitCode()
	}
	const sk = "9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60"
	if got, _ := do(nil, "pub", sk); got != "d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a" {
		t.Errorf("RFC 8032's public key: %s", got)
	}
	if got, _ := do(nil, "sign", sk); got != "e5564300c360ac729086e2cc806e828a84877f1eb8e5d974d873e065224901555fb8821590a33bacc61e39701cf9b46bd25bf5f0595bbe24655141438e7a100b" {
		t.Errorf("RFC 8032's signature of the empty message: %s", got)
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	for round := 0; round < 8; round++ {
		s := make([]byte, 32)
		r.Read(s)
		m := make([]byte, r.Intn(300))
		r.Read(m)
		k := ed25519.NewKeyFromSeed(s)
		pub, want := hex.EncodeToString(k[32:]), hex.EncodeToString(ed25519.Sign(k, m))
		if got, _ := do(nil, "pub", hex.EncodeToString(s)); got != pub {
			t.Fatalf("seed %d: public key %s, want %s", seed, got, pub)
		}
		sig, _ := do(m, "sign", hex.EncodeToString(s))
		if sig != want {
			t.Fatalf("seed %d: signature %s, want %s", seed, sig, want)
		}
		if got, status := do(m, "verify", pub, sig); got != "ok" || status != 0 {
			t.Fatalf("seed %d: the law fails: %s, status %d", seed, got, status)
		}
		flipped := append([]byte(nil), m...)
		if len(flipped) > 0 {
			flipped[r.Intn(len(flipped))] ^= 1 << r.Intn(8)
		} else {
			flipped = []byte{0}
		}
		if got, status := do(flipped, "verify", pub, sig); got != "bad" || status != 1 {
			t.Fatalf("seed %d: a message changed: %s, status %d", seed, got, status)
		}
		b, _ := hex.DecodeString(sig)
		b[r.Intn(64)] ^= 1 << r.Intn(8)
		if got, status := do(m, "verify", pub, hex.EncodeToString(b)); got != "bad" || status != 1 {
			t.Fatalf("seed %d: a signature changed: %s, status %d", seed, got, status)
		}
	}
	if _, status := do(nil, "pub", "abc"); status != 2 {
		t.Errorf("a seed that is not 32 bytes: status %d", status)
	}
}
