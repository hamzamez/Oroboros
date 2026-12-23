package build

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// examples/net/vhost.oro: each name its own certificate, read when a client asks for the name, and its own files; a name there is no site of ends the handshake, and a request for
// another host than the handshake's is 421. A certificate renewed is served to the next client.
func TestVhostServesEachNameItsOwn(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	put := func(name string, text []byte) {
		p := filepath.Join(dir, "sites", name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, text, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	roots := x509.NewCertPool()
	issue := func(name string, serial int64) {
		k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		c := &x509.Certificate{SerialNumber: big.NewInt(serial), DNSNames: []string{name}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
			IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign}
		der, err := x509.CreateCertificate(rand.Reader, c, c, &k.PublicKey, k)
		if err != nil {
			t.Fatal(err)
		}
		key, _ := x509.MarshalPKCS8PrivateKey(k)
		leaf, _ := x509.ParseCertificate(der)
		roots.AddCert(leaf)
		put(name+"/site.crt", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
		put(name+"/site.key", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key}))
	}
	issue("a.test", 1)
	issue("b.test", 2)
	put("a.test/www/x.txt", []byte("of a"))
	put("b.test/www/x.txt", []byte("of b"))

	exe := filepath.Join(dir, "p.exe")
	if err := run("../../targets", "../../examples/net/vhost.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	c := exec.Command(exe, "-a", "127.0.0.1:0", filepath.Join(dir, "sites"))
	said, _ := c.StderrPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { c.Process.Kill(); c.Wait() }()
	r := bufio.NewReader(said)
	addr, err := r.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	addr = strings.TrimSpace(addr)
	go io.Copy(io.Discard, r) // the handshakes it refuses, logged

	// ask gives the answer to one connection of the name sni, asked for host, and the serial of the certificate it was given
	ask := func(sni, host string) (string, int, int64, error) {
		tr := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, ServerName: sni}, DisableKeepAlives: true,
			DialContext: func(ctx context.Context, n, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "tcp", addr)
			}}
		q, _ := http.NewRequest("GET", "https://"+sni+"/x.txt", nil)
		q.Host = host
		a, err := (&http.Client{Transport: tr, Timeout: 10 * time.Second}).Do(q)
		if err != nil {
			return "", 0, 0, err
		}
		defer a.Body.Close()
		b, _ := io.ReadAll(a.Body)
		return string(b), a.StatusCode, a.TLS.PeerCertificates[0].SerialNumber.Int64(), nil
	}
	is := func(sni, host, text string, status int, serial int64) {
		t.Helper()
		got, st, n, err := ask(sni, host)
		if err != nil || !strings.Contains(got, text) || st != status || n != serial {
			t.Errorf("%s asked for %s: %q, %d, certificate %d, %v; want %q, %d, certificate %d", sni, host, got, st, n, err, text, status, serial)
		}
	}
	is("a.test", "a.test", "of a", 200, 1)
	is("b.test", "B.test:8443", "of b", 200, 2)
	is("a.test", "b.test", "another site's", 421, 1)
	if _, _, _, err := ask("c.test", "c.test"); err == nil || !strings.Contains(err.Error(), "tls: ") {
		t.Errorf("a name there is no site of was answered: %v", err)
	}
	issue("a.test", 3)
	is("a.test", "a.test", "of a", 200, 3)
	// a client that speaks no TLS is told so by Go's server, before the program
	if n, err := net.Dial("tcp", addr); err == nil {
		io.WriteString(n, "GET / HTTP/1.0\r\n\r\n")
		b, _ := io.ReadAll(n)
		if !strings.HasPrefix(string(b), "HTTP/1.0 400") {
			t.Errorf("without TLS: %q", b)
		}
		n.Close()
	}
}
