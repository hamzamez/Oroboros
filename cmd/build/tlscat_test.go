package build

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// examples/net/tlscat.oro IS A CLIENT OVER TLS (targets/go/crypto/tls.oro), against Go's own server on 127.0.0.1 under an authority made here. The answer is
// the server's to the byte, the request it had is the whole input and ends; what -show says is what the server's side of the same connection
// says, the binding included, which only the two of them can derive; a server of another authority or for another name is refused with status 3 and is
// sent nothing.
func TestTlscatIsAClientOverTLS(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "tlscat.exe")
	if err := run("../../targets", "../../examples/net/tlscat.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	key := func() *ecdsa.PrivateKey {
		k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	// an authority's file of roots, and its certificate for a server at an address or of a name
	authority := func(name string) (string, func(ip net.IP, host ...string) tls.Certificate) {
		k := key()
		root := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: name}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(48 * time.Hour),
			IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
		sign := func(c *x509.Certificate, pub crypto.PublicKey) []byte {
			der, err := x509.CreateCertificate(rand.Reader, c, root, pub, k)
			if err != nil {
				t.Fatal(err)
			}
			return der
		}
		der := sign(root, k.Public())
		file := filepath.Join(dir, name+".pem")
		if err := os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
			t.Fatal(err)
		}
		return file, func(ip net.IP, host ...string) tls.Certificate {
			s := key()
			c := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "server"}, NotBefore: root.NotBefore, NotAfter: root.NotAfter.Add(-time.Hour), DNSNames: host}
			if ip != nil {
				c.IPAddresses = []net.IP{ip}
			}
			return tls.Certificate{Certificate: [][]byte{sign(c, s.Public()), der}, PrivateKey: s}
		}
	}
	roots, issue := authority("ours")
	others, _ := authority("theirs")
	home := net.IPv4(127, 0, 0, 1)

	type seen struct {
		request []byte
		err     error
		show    string
	}
	// one connection served: the request read to its end, the answer
	serve := func(cert tls.Certificate, most uint16, answer []byte) (string, chan seen) {
		inner, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { inner.Close() })
		got := make(chan seen, 1)
		go func() {
			var s seen
			defer func() { got <- s }()
			raw, err := inner.Accept()
			if err != nil {
				s.err = err
				return
			}
			defer raw.Close()
			raw.SetDeadline(time.Now().Add(20 * time.Second))
			c := tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{cert}, MaxVersion: most})
			if s.err = c.Handshake(); s.err != nil {
				return
			}
			st := c.ConnectionState()
			binding, err := st.ExportKeyingMaterial("EXPORTER-Channel-Binding", []byte{}, 32)
			if err != nil {
				s.err = err
				return
			}
			s.show = fmt.Sprintf("%s, %s, %s\n", tls.VersionName(st.Version), tls.CipherSuiteName(st.CipherSuite), st.CurveID)
			for i, d := range cert.Certificate {
				x, _ := x509.ParseCertificate(d)
				s.show += fmt.Sprintf("%d %s, by %s, until %s\n", i, x.Subject, x.Issuer, x.NotAfter.UTC().Format(time.DateOnly))
			}
			s.show += fmt.Sprintf("binding %x\n", binding)
			if s.request, s.err = io.ReadAll(c); s.err != nil {
				return
			}
			c.Write(answer)
			c.Close()
		}()
		return inner.Addr().String(), got
	}
	request, answer := bytes.Repeat([]byte("ask "), 20000), bytes.Repeat([]byte("the answer\n"), 30000)
	for _, most := range []uint16{tls.VersionTLS12, tls.VersionTLS13} {
		addr, got := serve(issue(home), most, answer)
		if st, out, why := cryptoRun(t, exe, request, addr, roots); st != 0 || !bytes.Equal(out, answer) {
			t.Errorf("%s: status %d, %d bytes of %d; %s", tls.VersionName(most), st, len(out), len(answer), why)
		}
		if s := <-got; s.err != nil || !bytes.Equal(s.request, request) {
			t.Errorf("%s: the server had %d bytes of %d, %v", tls.VersionName(most), len(s.request), len(request), s.err)
		}
		addr, got = serve(issue(home), most, nil)
		st, out, why := cryptoRun(t, exe, nil, "-show", addr, roots)
		if s := <-got; st != 0 || string(out) != s.show {
			t.Errorf("%s: status %d, -show says\n%sand the server\n%s%v; %s", tls.VersionName(most), st, out, s.show, s.err, why)
		}
	}
	for _, c := range []struct {
		what, roots string
		cert        tls.Certificate
	}{{"another authority", others, issue(home)}, {"another name", roots, issue(nil, "server.test")}} {
		addr, got := serve(c.cert, 0, answer)
		if st, out, why := cryptoRun(t, exe, request, addr, c.roots); st != 3 || len(out) != 0 || why == "" {
			t.Errorf("%s: status %d, %d bytes, %q", c.what, st, len(out), why)
		}
		if s := <-got; s.err == nil || len(s.request) != 0 {
			t.Errorf("%s: the server had %d bytes of the request, %v", c.what, len(s.request), s.err)
		}
	}
}
