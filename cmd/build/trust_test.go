package build

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"strings"
	"testing"
	"time"
)

// examples/net/trust.oro BELIEVES A SUBSET OF WHAT GO DOES (golib-hosted-2026-12-23): its clock, its constraint on a root and its word on a connection are functions crypto/tls
// and crypto/x509 keep and call in the handshake. The server is Go's own on 127.0.0.1 under an authority made here, and each refusal is the one its function made.
func TestTrustBelievesASubset(t *testing.T) {
	t.Parallel()
	exe := builtExample(t, "net/trust.oro")
	key := func() *ecdsa.PrivateKey {
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	k, now := key(), time.Now()
	root := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "ours"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(1000 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	sign := func(c *x509.Certificate, pub crypto.PublicKey) []byte {
		der, err := x509.CreateCertificate(rand.Reader, c, root, pub, k)
		if err != nil {
			t.Fatal(err)
		}
		return der
	}
	der := sign(root, k.Public())
	other := *root
	other.Subject.CommonName = "another"
	ok := key()
	odd, err := x509.CreateCertificate(rand.Reader, &other, &other, ok.Public(), ok)
	if err != nil {
		t.Fatal(err)
	}
	block := func(b []byte) string { return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: b})) }
	roots := fileOf(t, "roots.pem", block(odd)+block(der))
	served := func(days int, names ...string) (addr, leaf string) {
		s := key()
		c := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "server"}, NotBefore: root.NotBefore, NotAfter: now.Add(time.Duration(days) * 24 * time.Hour),
			DNSNames: names, IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}}
		l, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{sign(c, s.Public())}, PrivateKey: s}}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { l.Close() })
		go func() {
			for {
				c, err := l.Accept()
				if err != nil {
					return
				}
				go func() { c.(*tls.Conn).Handshake(); c.Read(make([]byte, 1)); c.Close() }()
			}
		}()
		spki, err := x509.MarshalPKIXPublicKey(s.Public())
		if err != nil {
			t.Fatal(err)
		}
		return l.Addr().String(), fmt.Sprintf("%x", sha256.Sum256(spki))
	}
	addr, leaf := served(10, "git.corp.test", "corp.TEST")
	mixed, _ := served(10, "git.corp.test", "www.example.com")
	bare, _ := served(10)
	good := fmt.Sprintf("%s CN=server until %s key %s\n", addr, now.Add(240*time.Hour).UTC().Format(time.DateOnly), leaf)
	for _, c := range []struct {
		args   string
		out    string
		why    string
		status int
	}{
		{addr + " " + roots, good, "", 0},
		{"-in 48h -only corp.test -key " + strings.ToUpper(leaf) + " " + addr + " " + roots, good, "", 0},
		{"-in 480h " + addr + " " + roots, "", "certificate has expired or is not yet valid", 3},
		{"-in -48h " + addr + " " + roots, "", "certificate has expired or is not yet valid", 3},
		{"-key " + strings.Repeat("0", 64) + " " + addr + " " + roots, "", "the key is " + leaf + ", and not the one wanted", 3},
		{"-only orp.test " + addr + " " + roots, "", "x509: certificate signed by unknown authority", 3},
		{"-only corp.test " + mixed + " " + roots, "", "x509: certificate signed by unknown authority", 3},
		{"-only corp.test " + bare + " " + roots, "", "x509: certificate signed by unknown authority", 3},
		{addr + " " + fileOf(t, "none.pem", "nothing"), "", "no certificate", 1},
		{addr, "", "usage: trust", 2},
	} {
		out, errs, status := ranFor(t, exe, "", strings.Fields(c.args)...)
		if out != c.out || !strings.Contains(errs, c.why) || (c.why == "") != (errs == "") || status != c.status {
			t.Errorf("%s: status %d, %q and %q; want %d, %q and %q", c.args, status, out, errs, c.status, c.out, c.why)
		}
	}
}
