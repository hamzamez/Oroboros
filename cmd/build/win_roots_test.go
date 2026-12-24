package build

import (
	"crypto/sha256"
	"crypto/x509"
	"fmt"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// THE MACHINE'S ROOT CERTIFICATES (examples/win/roots.oro), each once and in the store's order: the SHA-256 of the certificate's bytes by Go, and its subject's common name where Go reads one.
func TestTheRootStoresCertificatesAreGos(t *testing.T) {
	name, err := syscall.UTF16PtrFromString("ROOT")
	if err != nil {
		t.Fatal(err)
	}
	store, err := syscall.CertOpenSystemStore(0, name)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CertCloseStore(store, 0)
	var want, names []string
	for c, _ := syscall.CertEnumCertificatesInStore(store, nil); c != nil; c, _ = syscall.CertEnumCertificatesInStore(store, c) {
		b := unsafe.Slice(c.EncodedCert, c.Length)
		want = append(want, fmt.Sprintf("%x", sha256.Sum256(b)))
		cn := ""
		if x, err := x509.ParseCertificate(b); err == nil {
			cn = x.Subject.CommonName
		}
		names = append(names, cn)
	}
	for _, target := range []string{"windows", "windows32"} {
		lines := strings.Split(strings.TrimSuffix(winRun(t, "roots", target, "."), "\n"), "\n")
		if last := lines[len(lines)-1]; last != fmt.Sprintf("%d certificates", len(want)) || len(lines) != len(want)+1 {
			t.Fatalf("%s: %s, in %d lines, and Go finds %d", target, last, len(lines), len(want))
		}
		named := 0
		for i, w := range want {
			h, n, _ := strings.Cut(lines[i], " ")
			if h != w || n == "" || n == "?" || names[i] != "" && n != names[i] {
				t.Errorf("%s: certificate %d is %s %q, and by Go %s %q", target, i, h, n, w, names[i])
			}
			if names[i] != "" {
				named++
			}
		}
		if named == 0 {
			t.Errorf("%s: no name was compared", target)
		}
	}
}
