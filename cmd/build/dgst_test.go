//go:build go1.27

package build

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// examples/crypto/dgst.oro SIGNS WITH A KEY OF ANY SCHEME, through crypto.Signer and x509's files (targets/go/crypto.oro and its children).
// For each of the four schemes: the pair the program makes is one Go reads, the public half the private one's; what the program signs Go
// verifies, by the scheme's own function; what Go signs the program accepts, and another message it refuses.
func TestDgstSignsWithAKeyOfAnyScheme(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "dgst.exe")
	if err := run("../../targets", "../../examples/crypto/dgst.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	dgst := func(in []byte, args ...string) (string, int) {
		cmd := program(exe, args...)
		cmd.Stdin = bytes.NewReader(in)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		if ee, ok := err.(*exec.ExitError); ok {
			t.Logf("dgst %v: %s", args, stderr.String())
			return stdout.String(), ee.ExitCode()
		} else if err != nil {
			t.Fatalf("dgst %v: %v", args, err)
		}
		return stdout.String(), 0
	}
	der := func(name string) []byte {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := pem.Decode(text)
		if b == nil {
			t.Fatalf("%s holds no PEM", name)
		}
		return b.Bytes
	}
	msg, other := []byte("the message\n"), []byte("another message\n")
	sum := sha256.Sum256(msg)
	for _, alg := range []string{"rsa", "ec", "ed25519", "mldsa"} {
		priv, pub, sig := filepath.Join(dir, alg+".key"), filepath.Join(dir, alg+".pub"), filepath.Join(dir, alg+".sig")
		if _, status := dgst(nil, "keygen", alg, priv, pub); status != 0 {
			t.Errorf("%s: keygen's status is %d", alg, status)
			continue
		}
		k, err := x509.ParsePKCS8PrivateKey(der(priv))
		if err != nil {
			t.Fatalf("%s: Go does not read the private key: %v", alg, err)
		}
		p, err := x509.ParsePKIXPublicKey(der(pub))
		if err != nil {
			t.Fatalf("%s: Go does not read the public key: %v", alg, err)
		}
		signer := k.(crypto.Signer)
		if !signer.Public().(interface{ Equal(crypto.PublicKey) bool }).Equal(p) {
			t.Errorf("%s: the public file is not the private key's", alg)
		}
		s, status := dgst(msg, "sign", priv)
		if status != 0 {
			t.Errorf("%s: sign's status is %d", alg, status)
			continue
		}
		good := false
		var opts crypto.SignerOpts = crypto.SHA256
		switch p := p.(type) {
		case *rsa.PublicKey:
			good = rsa.VerifyPKCS1v15(p, crypto.SHA256, sum[:], []byte(s)) == nil
		case *ecdsa.PublicKey:
			good = ecdsa.VerifyASN1(p, sum[:], []byte(s))
		case ed25519.PublicKey:
			good, opts = ed25519.Verify(p, msg, []byte(s)), crypto.Hash(0)
		case *mldsa.PublicKey:
			good, opts = mldsa.Verify(p, msg, []byte(s), nil) == nil, crypto.Hash(0)
		}
		if !good {
			t.Errorf("%s: Go refuses the program's signature", alg)
		}
		g, err := crypto.SignMessage(signer, rand.Reader, msg, opts)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(sig, g, 0o600); err != nil {
			t.Fatal(err)
		}
		if out, status := dgst(msg, "verify", pub, sig); status != 0 || out != "ok\n" {
			t.Errorf("%s: the program answers %q, status %d, of Go's signature", alg, out, status)
		}
		if out, status := dgst(other, "verify", pub, sig); status != 1 || out != "bad\n" {
			t.Errorf("%s: the program answers %q, status %d, of another message's signature", alg, out, status)
		}
	}
	if _, status := dgst(nil, "keygen", "dsa", filepath.Join(dir, "x"), filepath.Join(dir, "y")); status != 2 {
		t.Errorf("a scheme it does not know: status %d, want 2", status)
	}
}
