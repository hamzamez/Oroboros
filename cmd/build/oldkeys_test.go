package build

import (
	"crypto/dsa"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// examples/crypto/dsaverify.oro CHECKS AN OLD RELEASE'S SIGNATURE (targets/go/crypto/dsa.oro): what Go signs under a key made here holds, by SHA-1 and by
// SHA-256 cut to q's 20 bytes, and of another file, another key, a changed pair and what is no pair's DER it does not.
func TestDsaverifyChecksAnOldSignature(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "dsaverify.exe")
	if err := run("../../targets", "../../examples/crypto/dsaverify.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	write := func(name string, b []byte) string {
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return f
	}
	var params dsa.Parameters
	if err := dsa.GenerateParameters(&params, rand.Reader, dsa.L1024N160); err != nil {
		t.Fatal(err)
	}
	pair := func(name string) (*dsa.PrivateKey, string) {
		k := &dsa.PrivateKey{PublicKey: dsa.PublicKey{Parameters: params}}
		if err := dsa.GenerateKey(k, rand.Reader); err != nil {
			t.Fatal(err)
		}
		raw := func(v any) []byte {
			b, err := asn1.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		der := raw(struct {
			Algo pkix.AlgorithmIdentifier
			Key  asn1.BitString
		}{pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 2, 840, 10040, 4, 1}, Parameters: asn1.RawValue{FullBytes: raw(struct{ P, Q, G *big.Int }{params.P, params.Q, params.G})}},
			asn1.BitString{Bytes: raw(k.Y), BitLength: 8 * len(raw(k.Y))}})
		return k, write(name, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	}
	k, pub := pair("pub")
	_, other := pair("other")
	text := []byte("the release\n")
	h1, h2 := sha1.Sum(text), sha256.Sum256(text)
	sign := func(z []byte) []byte {
		r, s, err := dsa.Sign(rand.Reader, k, z)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := asn1.Marshal(struct{ R, S *big.Int }{r, s})
		return b
	}
	bad := sign(h1[:])
	bad[len(bad)-1] ^= 1
	good := sign(h1[:])
	for _, c := range []struct {
		what, alg, pub string
		sig, in        []byte
		want           string
	}{
		{"sha1", "sha1", pub, good, text, "ok\n"},
		{"sha256, cut", "sha256", pub, sign(h2[:20]), text, "ok\n"},
		{"another file", "sha1", pub, good, []byte("another\n"), "bad\n"},
		{"another digest", "sha256", pub, good, text, "bad\n"},
		{"another key", "sha1", other, good, text, "bad\n"},
		{"a changed pair", "sha1", pub, bad, text, "bad\n"},
		{"a byte after the pair", "sha1", pub, append(append([]byte{}, good...), 0), text, "bad\n"},
		{"half a pair", "sha1", pub, good[:20], text, "bad\n"},
		{"nothing", "sha1", pub, nil, text, "bad\n"},
	} {
		want := 0
		if c.want == "bad\n" {
			want = 1
		}
		if st, out, why := cryptoRun(t, exe, c.in, c.alg, c.pub, write("sig", c.sig)); st != want || string(out) != c.want {
			t.Errorf("%s: status %d, %q, want %q; %s", c.what, st, out, c.want, why)
		}
	}
	if st, _, _ := cryptoRun(t, exe, text, "md5", pub, write("sig", good)); st != 2 {
		t.Errorf("a digest it does not know: status %d, want 2", st)
	}
}

// examples/crypto/ecpub.oro MAKES A CURVE'S POINT A KEY and the other way (targets/go/crypto/elliptic.oro): on each curve, in both encodings, the PEM is Go's of
// the key, and the key's encodings are Go's; an x with no point over it, a point off the curve and the one at infinity are refused.
func TestEcpubMakesAPointAKey(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "ecpub.exe")
	if err := run("../../targets", "../../examples/crypto/ecpub.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	for _, c := range []struct {
		name  string
		curve elliptic.Curve
	}{{"p224", elliptic.P224()}, {"p256", elliptic.P256()}, {"p384", elliptic.P384()}, {"p521", elliptic.P521()}} {
		k, err := ecdsa.GenerateKey(c.curve, rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		der, err := x509.MarshalPKIXPublicKey(&k.PublicKey)
		if err != nil {
			t.Fatal(err)
		}
		text := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
		whole, half := elliptic.Marshal(c.curve, k.X, k.Y), elliptic.MarshalCompressed(c.curve, k.X, k.Y)
		for _, b := range [][]byte{whole, half} {
			if st, out, why := cryptoRun(t, exe, nil, c.name, fmt.Sprintf("%x", b)); st != 0 || string(out) != text {
				t.Errorf("%s %x: status %d, %q, want %q; %s", c.name, b, st, out, text, why)
			}
		}
		file := filepath.Join(dir, c.name)
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if st, out, why := cryptoRun(t, exe, nil, file); st != 0 || string(out) != fmt.Sprintf("%s\n%x\n%x\n", c.curve.Params().Name, whole, half) {
			t.Errorf("%s: status %d, %q; %s", c.name, st, out, why)
		}
		off := append([]byte{}, whole...)
		off[len(off)-1] ^= 1
		if x, _ := elliptic.Unmarshal(c.curve, off); x != nil {
			t.Fatal("the premise: the point is on the curve")
		}
		for _, b := range [][]byte{off, whole[:len(whole)-1], {0}, nil} {
			if st, out, _ := cryptoRun(t, exe, nil, c.name, fmt.Sprintf("%x", b)); st != 1 || len(out) != 0 {
				t.Errorf("%s %x: status %d, %q, want 1", c.name, b, st, out)
			}
		}
	}
	if st, _, _ := cryptoRun(t, exe, nil, "p192", "00"); st != 2 {
		t.Errorf("a curve it does not know: status %d, want 2", st)
	}
}
