package build

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// examples/crypto/exts.oro: each extension by its identifier, and status 1 where one Go did not read is critical.
func TestExtsNamesEachExtension(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "p.exe")
	if err := run("../../targets", "../../examples/crypto/exts.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	// its names are critical too, as of a certificate with no subject they must be (RFC 5280 §4.2.1.6)
	for _, must := range []bool{false, true} {
		c := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{"a.test"}, NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature,
			ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 32473, 7}, Critical: must, Value: []byte{4, 1, 9}}}}
		der, err := x509.CreateCertificate(rand.Reader, c, c, &k.PublicKey, k)
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, "c.pem")
		os.WriteFile(file, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600)
		var out, said bytes.Buffer
		p := exec.Command(exe, file)
		p.Stdout, p.Stderr = &out, &said
		p.Run()
		want, wrong, status := "2.5.29.15 critical 4 what the key is for\n2.5.29.17 critical 10 other names\n1.3.6.1.4.1.32473.7 3 \n", "", 0
		if must {
			want = "2.5.29.15 critical 4 what the key is for\n2.5.29.17 critical 10 other names\n1.3.6.1.4.1.32473.7 critical 3 \n"
			wrong, status = "exts: not read, and critical: 1.3.6.1.4.1.32473.7\n", 1
		}
		if out.String() != want || said.String() != wrong || p.ProcessState.ExitCode() != status {
			t.Errorf("critical %v: %q, %q, %d; want %q, %q, %d", must, out.String(), said.String(), p.ProcessState.ExitCode(), want, wrong, status)
		}
	}
}

// What pkix and x509 say in encoding/asn1's identifiers, made by a program and read back.
func TestPkixValuesAreMadeAndRead(t *testing.T) {
	const src = `use go
use go/fmt
use go/encoding/asn1
use go/crypto/x509
use go/crypto/x509/OID
use go/crypto/x509/pkix
use go/crypto/x509/pkix/AttributeTypeAndValue as Attribute
use go/crypto/x509/pkix/AlgorithmIdentifier as Algorithm
use go/crypto/x509/pkix/Extension
use result
export fn main() {
    id = asn1.ObjectIdentifierOf(array { 2, 5, 4, 3 })
    a = Attribute.of(id, "me")
    ignore(fmt.Println(Attribute.Type(a), Attribute.Value(a)))
    x = Extension.of(id, true, array { 5, 0 })
    ignore(fmt.Println(Extension.Id(x), Extension.Critical(x), len(Extension.Value(x))))
    ignore(fmt.Println(Algorithm.Algorithm(Algorithm.of(id, asn1.NullRawValue()))))
    case x509.OIDFromASN1OID(id) {
        result.'ok(o) -> ignore(fmt.Println(OID.String(o), OID.EqualASN1OID(o, id), OID.EqualASN1OID(o, asn1.ObjectIdentifierOf(array { 2, 5, 4, 4 }))))
        result.'err(e) -> ignore(fmt.Println(e))
    }
    case x509.OIDFromASN1OID(asn1.ObjectIdentifierOf(array { 9, 9 })) { result.'ok(_) -> ignore(fmt.Println("taken")); result.'err(_) -> ignore(fmt.Println("no such")) }
}
`
	want := "2.5.4.3 me 2.5.4.3 true 2 2.5.4.3 2.5.4.3 true false no such"
	if out, err := runOn(t, src, "go"); err != nil || out != want {
		t.Errorf("want %q, got %q, %v", want, out, err)
	}
}
