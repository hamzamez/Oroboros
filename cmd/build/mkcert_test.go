package build

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// examples/crypto/mkcert.oro IS AN AUTHORITY OF ONE'S OWN (targets/go/crypto/x509.oro). What it makes is read and judged by Go's crypto/x509: the root
// signs itself and is an authority with no room below it, a server's certificate leads to the root for its name and no other, each key
// is its certificate's, and the revocation list is the root's, one number and one entry longer each time. What it says of a certificate
// is what Go's fields say, and it refuses another name, another root's certificate, and a revoked one.
func TestMkcertIsAnAuthorityOfOnesOwn(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir, away := t.TempDir(), t.TempDir()
	exe := filepath.Join(dir, "mkcert.exe")
	if err := run("../../targets", "../../examples/crypto/mkcert.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	mkcert := func(want int, args ...string) (string, string) {
		cmd := program(exe, args...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err, got := cmd.Run(), 0
		if ee, ok := err.(*exec.ExitError); ok {
			got = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("mkcert %v: %v", args, err)
		}
		if got != want {
			t.Fatalf("mkcert %v: status %d, want %d: %s", args, got, want, stderr.String())
		}
		return stdout.String(), stderr.String()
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
	certificate := func(name string) *x509.Certificate {
		c, err := x509.ParseCertificate(der(name + ".pem"))
		if err != nil {
			t.Fatal(err)
		}
		k, err := x509.ParsePKCS8PrivateKey(der(name + ".key"))
		if err != nil {
			t.Fatal(err)
		}
		if !k.(*ecdsa.PrivateKey).PublicKey.Equal(c.PublicKey) {
			t.Errorf("%s: the key is not the certificate's", name)
		}
		return c
	}
	mkcert(0, "ca", dir, "the workshop")
	mkcert(0, "ca", away, "another")
	for _, h := range []string{"a.test", "b.test"} {
		mkcert(0, "server", dir, h)
	}
	mkcert(0, "server", away, "a.test")
	root := certificate(filepath.Join(dir, "ca"))
	if !root.IsCA || root.MaxPathLen != 0 || !root.MaxPathLenZero || root.Subject.CommonName != "the workshop" || root.CheckSignatureFrom(root) != nil {
		t.Errorf("the root: %+v", root.Subject)
	}
	leaf := certificate(filepath.Join(dir, "a.test"))
	pool := x509.NewCertPool()
	pool.AddCert(root)
	if _, err := leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: "a.test"}); err != nil {
		t.Errorf("Go does not verify the server's certificate: %v", err)
	}
	if leaf.IsCA || !leaf.NotAfter.Before(root.NotAfter) || leaf.NotAfter.Sub(time.Now()) < 89*24*time.Hour {
		t.Errorf("the server's certificate: authority %t, until %v", leaf.IsCA, leaf.NotAfter)
	}
	pem1 := filepath.Join(dir, "a.test.pem")
	out, _ := mkcert(0, "show", pem1)
	if want := fmt.Sprintf("subject %s\nissuer  %s\nserial  %x\nfrom    %s to %s\nnames   %v\nauthority %t\nsigned by %s\n", leaf.Subject, leaf.Issuer, leaf.SerialNumber,
		leaf.NotBefore.UTC().Format(time.DateOnly), leaf.NotAfter.UTC().Format(time.DateOnly), leaf.DNSNames, leaf.IsCA, leaf.SignatureAlgorithm); out != want {
		t.Errorf("show says\n%s\nand Go\n%s", out, want)
	}
	if out, _ := mkcert(0, "verify", dir, pem1, "a.test"); out != "ok\n" {
		t.Errorf("verify answers %q", out)
	}
	if _, why := mkcert(1, "verify", dir, pem1, "c.test"); !strings.Contains(why, "not c.test") {
		t.Errorf("another name: %q", why)
	}
	if _, why := mkcert(1, "verify", dir, filepath.Join(away, "a.test.pem"), "a.test"); !strings.Contains(why, "unknown authority") {
		t.Errorf("another root's: %q", why)
	}
	for i, h := range []string{"b.test", "a.test"} {
		mkcert(0, "revoke", dir, filepath.Join(dir, h+".pem"))
		l, err := x509.ParseRevocationList(der(filepath.Join(dir, "ca.crl")))
		if err != nil {
			t.Fatal(err)
		}
		c := certificate(filepath.Join(dir, h))
		if err := l.CheckSignatureFrom(root); err != nil || l.Number.Cmp(big.NewInt(int64(i+1))) != 0 || len(l.RevokedCertificateEntries) != i+1 ||
			l.RevokedCertificateEntries[i].SerialNumber.Cmp(c.SerialNumber) != 0 {
			t.Errorf("the list after %d: number %v, %d entries, %v", i+1, l.Number, len(l.RevokedCertificateEntries), err)
		}
		if i == 0 {
			mkcert(0, "verify", dir, pem1, "a.test")
		}
	}
	if _, why := mkcert(1, "verify", dir, pem1, "a.test"); !strings.Contains(why, "revoked") {
		t.Errorf("a revoked certificate: %q", why)
	}
}
