package build

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// EVERY FIELD OF A CERTIFICATE, AS GO'S OWN WALK OF ITS VALUE FINDS THEM: examples/crypto/certfields.oro against the same walk, recursive, over a certificate made here.
func TestCertfieldsPrintsWhatACertificateHas(t *testing.T) {
	t.Parallel()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tm := &x509.Certificate{SerialNumber: big.NewInt(77), Subject: pkix.Name{CommonName: "example.org", Organization: []string{`A "q"`, "B"}}, NotBefore: time.Unix(1e9, 0), NotAfter: time.Unix(2e9, 0),
		KeyUsage: x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true, DNSNames: []string{"a.org", "b.org"}, IPAddresses: []net.IP{{127, 0, 0, 1}}}
	der, err := x509.CreateCertificate(rand.Reader, tm, tm, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	good, bad := filepath.Join(dir, "c.pem"), filepath.Join(dir, "none.pem")
	if err := os.WriteFile(good, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("no certificate\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	var o strings.Builder
	var walk func(at string, v reflect.Value)
	walk = func(at string, v reflect.Value) {
		if !v.CanInterface() {
			return
		}
		leaf := func(s string) { fmt.Fprintln(&o, at, "=", s) }
		switch v.Kind() {
		case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
			if v.IsNil() {
				leaf("nil")
				return
			}
		}
		if s, ok := v.Interface().(fmt.Stringer); ok {
			leaf(s.String())
			return
		}
		switch {
		case v.Kind() == reflect.String:
			leaf(strconv.Quote(v.String()))
		case v.Kind() == reflect.Struct:
			for f, x := range v.Fields() {
				walk(at+"."+f.Name, x)
			}
		case v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8:
			leaf(hex.EncodeToString(v.Bytes()))
		case v.Kind() == reflect.Slice && v.Len() == 0:
			leaf("[]")
		case v.Kind() == reflect.Slice || v.Kind() == reflect.Array:
			for i := range v.Len() {
				walk(fmt.Sprintf("%s[%d]", at, i), v.Index(i))
			}
		case v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface:
			walk(at, v.Elem())
		default:
			leaf(fmt.Sprint(v))
		}
	}
	walk("Certificate", reflect.ValueOf(cert))
	run := golibEncoding(t, "../../examples/crypto/certfields.oro")
	got := run("", good)
	sameLines(t, got, o.String())
	for _, w := range []string{"Certificate.DNSNames[1] = \"b.org\"\n", "Certificate.SerialNumber = 77\n", "Certificate.NotAfter = 2033-05-18 03:33:20 +0000 UTC\n", "Certificate.PublicKey.X = "} {
		if !strings.Contains(got, w) {
			t.Errorf("no %q in\n%s", w, got)
		}
	}
	if got := run("", bad); got != "certfields: no PEM in "+bad+"\nexit status 1\n" {
		t.Errorf("a file with no PEM: %q", got)
	}
}
