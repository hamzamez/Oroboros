//go:build windows

package build

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"crypto/x509/pkix"
	"debug/pe"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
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

// THE THIRTEENTH STAGE (winthirteen-2026-12-27): three programs over a record that holds a table's address, given: who signed a program, a signature beside a file, and what a client would say of a server's certificate. Each is held to Go's own reading of the same bytes.

// ranThirteen runs a program with one more variable in its environment, a minute at most: its output and its status.
func ranThirteen(t *testing.T, env, exe string, args ...string) (string, int) {
	t.Helper()
	c := exec.Command(exe, args...)
	c.Env = append(os.Environ(), env)
	var out bytes.Buffer
	c.Stdout, c.Stderr = &out, &out
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	late := time.AfterFunc(time.Minute, func() { c.Process.Kill() })
	defer late.Stop()
	if err := c.Wait(); err != nil {
		if _, exit := err.(*exec.ExitError); !exit {
			t.Fatal(err)
		}
	}
	return out.String(), c.ProcessState.ExitCode()
}

// signedMessage is PKCS #7's SignedData as RFC 2315 has it, by Go's reader of ASN.1 and none of Windows': the certificates in it and its first signer.
type signedMessage struct {
	certs  []*x509.Certificate
	serial *big.Int
	attrs  int // bytes of attributes signed beside the digest
	sig    []byte
}

func readMessage(t *testing.T, der []byte) (m signedMessage) {
	t.Helper()
	var outer struct {
		Type    asn1.ObjectIdentifier
		Content asn1.RawValue
	}
	if _, err := asn1.Unmarshal(der, &outer); err != nil {
		t.Fatal(err)
	}
	var signed struct {
		Version int
		Digests asn1.RawValue
		Content asn1.RawValue
		Certs   asn1.RawValue `asn1:"optional,tag:0"`
		Lists   asn1.RawValue `asn1:"optional,tag:1"`
		Signers []struct {
			Version int
			Who     struct {
				Issuer asn1.RawValue
				Serial *big.Int
			}
			Digest pkix.AlgorithmIdentifier
			Attrs  asn1.RawValue `asn1:"optional,tag:0"`
			Cipher pkix.AlgorithmIdentifier
			Sig    []byte
			Beside asn1.RawValue `asn1:"optional,tag:1"`
		} `asn1:"set"`
	}
	if _, err := asn1.Unmarshal(outer.Content.Bytes, &signed); err != nil {
		t.Fatal(err)
	}
	var err error
	if m.certs, err = x509.ParseCertificates(signed.Certs.Bytes); err != nil || len(signed.Signers) == 0 {
		t.Fatal(len(signed.Signers), " signers, ", err)
	}
	s := signed.Signers[0]
	m.serial, m.attrs, m.sig = s.Who.Serial, len(s.Attrs.Bytes), s.Sig
	return m
}

// A program's signer, its certificate's names, days, key and thumbprint, are what the message at the end of the file says; one byte of the signature changed, and it is not right.
func TestWhoSignedAProgramIsSaid(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	file := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	f, err := pe.NewFile(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	where := f.OptionalHeader.(*pe.OptionalHeader64).DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_SECURITY]
	table := b[where.VirtualAddress:]
	m := readMessage(t, table[8:binary.LittleEndian.Uint32(table)])
	var c *x509.Certificate
	for _, x := range m.certs {
		if x.SerialNumber.Cmp(m.serial) == 0 {
			c = x
		}
	}
	if c == nil {
		t.Fatal("the message has not its signer's certificate")
	}
	key, ok := c.PublicKey.(*rsa.PublicKey)
	if !ok {
		t.Skipf("this Windows is signed by a %T", c.PublicKey)
	}
	want := []string{
		file,
		"  by CN=" + c.Subject.CommonName + ", O=" + c.Subject.Organization[0] + ", ",
		"  vouched for by CN=" + c.Issuer.CommonName + ", O=" + c.Issuer.Organization[0] + ", ",
		"  from " + c.NotBefore.UTC().Format(time.DateOnly) + " to " + c.NotAfter.UTC().Format(time.DateOnly) + fmt.Sprintf(", a key of %d bits", key.N.BitLen()),
		"  good today, its key " + map[bool]string{true: "for signatures", false: "not for signatures"}[c.KeyUsage&x509.KeyUsageDigitalSignature != 0] + fmt.Sprintf(", known by %x", c.SubjectKeyId),
		fmt.Sprintf("  %x", sha1.Sum(c.Raw)),
	}
	if c.KeyUsage == 0 { // the certificate has no such extension, and is good for any use
		want[4] = strings.Replace(want[4], "not for signatures", "for any use", 1)
	}
	if now := time.Now(); now.After(c.NotAfter) {
		want[4] = strings.Replace(want[4], "good today", "no longer good", 1)
	}
	at := bytes.Index(b, m.sig)
	if at < 0 {
		t.Fatal("the signature is not in the file")
	}
	b[at] ^= 1
	broken := filepath.Join(t.TempDir(), "broken.exe")
	if err := os.WriteFile(broken, b, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range bothWindows {
		exe := sysExe(t, "signer", target)
		out, status := ranThirteen(t, "", exe, file)
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		if status != 0 || len(lines) != len(want) {
			t.Fatalf("%s: status %d\n%s", target, status, out)
		}
		for i, w := range want {
			if !strings.HasPrefix(lines[i], w) {
				t.Errorf("%s: %q, and it is %q", target, lines[i], w)
			}
		}
		if out, status := ranThirteen(t, "", exe, broken, os.Args[0], "no-such-file"); status != 3 || out != broken+": a signature that is not right\n"+os.Args[0]+": no signature\nno-such-file: no such file\n" {
			t.Errorf("%s: status %d\n%s", target, status, out)
		}
	}
}

// signerPacket is a key and its certificate, "Oroboros Test Signer", made for this test and nothing else by openssl 3's `pkcs12 -export` of P-256, good to 2126; its password is signerPassword.
const signerPassword = "test-only"
const signerPacket = "MIIERAIBAzCCA/IGCSqGSIb3DQEHAaCCA+MEggPfMIID2zCCAooGCSqGSIb3DQEHBqCCAnswggJ3AgEAMIICcAYJKoZIhvcNAQcBMF8GCSqGSIb3DQEFDTBSMDEGCSqGSIb3DQEFDDAkBBDE1burDvog8k5yEE4J" +
	"WS+VAgIIADAMBggqhkiG9w0CCQUAMB0GCWCGSAFlAwQBKgQQQx+i88S64hzfgY+pKRijfYCCAgBiYVdcKEoB3LgMtw1rCynTgl/n5C7UkHpMBZz9XwCJzgHns/t3NvGnAwi6A1G6r2oo2bkhuT7QZNy9P3sa5Iqk" +
	"US7P1FFgAxpbwWiVgZR0tmpLulexX9oU9L4xdjji07ZgyCQfPYG7m1eBa7h18XeYZ/FY0AP8aZupTjMPCRPMfz2JNmaIxJGjSrsj1tDfo1Xq57ZFIVjLAewou66lhSOd7psj5XmCO501NSNLMU4DkBYXoYIMlc7Y" +
	"tKa/AawB576WpGREVr4oS8BR6xm0iz/BAWFanFlNGinKQhY2J7mk/aUYYsY9s4iiwBC/3KPb/qZLKr0Tp46w/9Mf4vvvVGAsyPGzoDK5IOEu3D4wK7akXcjTIItm9qLxcNeuCMO38iO+KU2xWUamZc59nPseLlhO" +
	"YKtDA8P2gcbqxKdshE0w6eNW62zzT1n83UeMEZ782Pb/OV0GYFZKgb6Ia18JMwYJjNOLZNl5UnWjuKqSi34KbFg4YlDQIDCfGBxIvolpEOlkm5hH8QmtUideb8i/SIdL/qon5XO2QqC8Ed/WXn+NxAOxNWe/ywAr" +
	"a54RUAVmHPBfqyjc+iuv/BUqVZJDUVqajz9LKQDO7yuO3brjH3H1KEW0btqEQrDkDL4q9sE7HbrFIXN39j4DmKGJTz+D9GthewxJQBVHkAqeYdsLI1usXjCCAUkGCSqGSIb3DQEHAaCCAToEggE2MIIBMjCCAS4G" +
	"CyqGSIb3DQEMCgECoIH3MIH0MF8GCSqGSIb3DQEFDTBSMDEGCSqGSIb3DQEFDDAkBBAFFpu8vB5xEFkDs23GIhJaAgIIADAMBggqhkiG9w0CCQUAMB0GCWCGSAFlAwQBKgQQoNe5DmokhGZQ+q/BradZ3wSBkPhl" +
	"99PRcRRyUZsdKU4b63OUqgkxMRRnB5I5pFL1xnstD8rqPXU8tsHJqqcMReZb5/QwZyDeEdqoc0okY0uGzYq6LdKre9DGhCDMRf5JDRbg6TNis5qgoyi3YSG5Rp7zQa818anjZSfpLSUkE++TKGDiPvwwOcCxkWWC" +
	"O4cKl+nS7qXaWYT9XOOd6XRiFTYrKzElMCMGCSqGSIb3DQEJFTEWBBQ6v1TC+6CjL06sNGyNUVcOTsScoDBJMDEwDQYJYIZIAWUDBAIBBQAEIHBnMIMHksaGh3kiMaDsU1U1/l624YNah4ZTpo+4BgYPBBCX4q9c" +
	"MWPTWYha6ERBT+o7AgIIAA=="

// A signature beside a file is one Go finds right, of these bytes, by the packet's certificate; the file changed, it is not; and the key is in no key container after.
func TestAFileIsSignedBesideIt(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	packet, err := base64.StdEncoding.DecodeString(signerPacket)
	if err != nil {
		t.Fatal(err)
	}
	kept := func() (n int) {
		for _, at := range []string{"Keys", "RSA"} {
			filepath.WalkDir(filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Crypto", at), func(_ string, d os.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					n++
				}
				return nil
			})
		}
		return n
	}
	for _, target := range bothWindows {
		exe := sysExe(t, "sealed", target)
		dir := t.TempDir()
		key := filepath.Join(dir, "me.pfx")
		if err := os.WriteFile(key, packet, 0o644); err != nil {
			t.Fatal(err)
		}
		before := kept()
		for _, what := range []string{"", "x", strings.Repeat("a contract\r\n", 100000)} {
			file := filepath.Join(dir, fmt.Sprint("file", len(what)))
			if err := os.WriteFile(file, []byte(what), 0o644); err != nil {
				t.Fatal(err)
			}
			if out, status := ranThirteen(t, "SEALED_PASSWORD="+signerPassword, exe, file, key); status != 0 || out != file+".p7s, signed by Oroboros Test Signer\n" {
				t.Fatalf("%s: status %d, %s", target, status, out)
			}
			der, err := os.ReadFile(file + ".p7s")
			if err != nil {
				t.Fatal(err)
			}
			m := readMessage(t, der)
			if len(m.certs) != 1 || m.attrs != 0 {
				t.Fatalf("%s: %d certificates and %d bytes of attributes", target, len(m.certs), m.attrs)
			}
			if err := m.certs[0].CheckSignature(x509.ECDSAWithSHA256, []byte(what), m.sig); err != nil {
				t.Errorf("%s, %d bytes: %v", target, len(what), err)
			}
			if out, status := ranThirteen(t, "", exe, file); status != 0 || out != file+": signed by Oroboros Test Signer\n" {
				t.Errorf("%s: status %d, %s", target, status, out)
			}
			if err := os.WriteFile(file, []byte(what+"y"), 0o644); err != nil {
				t.Fatal(err)
			}
			if out, status := ranThirteen(t, "", exe, file); status != 1 || out != file+": changed since it was signed, or the signature beside it is of something else\n" {
				t.Errorf("%s: a file changed since: status %d, %s", target, status, out)
			}
		}
		if after := kept(); after != before {
			t.Errorf("%s: %d keys are kept and %d were", target, after, before)
		}
		file := filepath.Join(dir, "file1")
		if out, status := ranThirteen(t, "SEALED_PASSWORD=another", exe, file, key); status != 2 || out != "sealed: the packet is not opened, error 86\n" { // ERROR_INVALID_PASSWORD
			t.Errorf("%s: another password: status %d, %s", target, status, out)
		}
		if out, status := ranThirteen(t, "", exe, key); status != 2 || out != "sealed: "+key+".p7s cannot be read\n" {
			t.Errorf("%s: nothing beside it: status %d, %s", target, status, out)
		}
	}
}

// What a client that trusts one root and no other says of a server's certificate: of its name, a `*` one label; past its days; a client's; without who vouches for it; and by another root. No root of the test's is one of this machine's.
func TestAServersCertificateIsJudgedForAName(t *testing.T) {
	if testing.Short() {
		t.Skip("a program is built and run; -short skips it")
	}
	type made struct {
		cert *x509.Certificate
		key  *ecdsa.PrivateKey
	}
	now, serial := time.Now(), int64(0)
	year := 365 * 24 * time.Hour
	make_ := func(name string, for_ []x509.ExtKeyUsage, until time.Time, by *made, dns ...string) *made {
		t.Helper()
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		serial++
		c := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: name}, NotBefore: now.Add(-year), NotAfter: until, BasicConstraintsValid: true, IsCA: for_ == nil, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: for_, DNSNames: dns}
		if for_ == nil {
			c.KeyUsage = x509.KeyUsageCertSign
		}
		m := &made{c, key}
		if by == nil {
			by = m
		}
		der, err := x509.CreateCertificate(rand.Reader, c, by.cert, &key.PublicKey, by.key)
		if err != nil {
			t.Fatal(err)
		}
		if m.cert, err = x509.ParseCertificate(der); err != nil {
			t.Fatal(err)
		}
		return m
	}
	server, client := []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	root, another := make_("Oroboros root", nil, now.Add(year), nil), make_("Oroboros other root", nil, now.Add(year), nil)
	middle := make_("Oroboros between", nil, now.Add(year), root)
	names := []string{"mail.internal", "*.wild.internal"}
	good, old, theirs := make_("good", server, now.Add(year), middle, names...), make_("old", server, now.Add(-24*time.Hour), middle, names...), make_("theirs", client, now.Add(year), middle, names...)
	dir := t.TempDir()
	put := func(name string, ms ...*made) string {
		var b bytes.Buffer
		for _, m := range ms {
			pem.Encode(&b, &pem.Block{Type: "CERTIFICATE", Bytes: m.cert.Raw})
		}
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		return f
	}
	roots, others, sent := put("root.pem", root), put("other.pem", another), put("good.pem", good, middle)
	const strange = "no, it ends in a root the client does not trust"
	for _, target := range bothWindows {
		exe := sysExe(t, "serves", target)
		for _, c := range []struct {
			name, want string
			status     int
			files      []string
		}{
			{"mail.internal", "yes", 0, []string{sent, roots}},
			{"MAIL.Internal", "yes", 0, []string{sent, roots}},
			{"a.wild.internal", "yes", 0, []string{sent, roots}},
			{"a.b.wild.internal", "no, it is not of that name", 1, []string{sent, roots}},
			{"wild.internal", "no, it is not of that name", 1, []string{sent, roots}},
			{"mail.internal", strange, 1, []string{sent, others}},
			{"mail.internal", strange, 1, []string{sent}},
			{"mail.internal", strange, 1, []string{put("alone.pem", good), roots}},
			{"mail.internal", "no, it is not good today", 1, []string{put("old.pem", old, middle), roots}},
			{"mail.internal", "no, it is not for a server", 1, []string{put("theirs.pem", theirs, middle), roots}},
		} {
			if out, status := ranThirteen(t, "", exe, append([]string{c.name}, c.files...)...); status != c.status || out != c.name+": "+c.want+"\n" {
				t.Errorf("%s, %s: status %d, %sand it is %d, %s", target, c.name, status, out, c.status, c.want)
			}
		}
		if out, status := ranThirteen(t, "", exe, "mail.internal", exe, roots); status != 2 || !strings.Contains(out, "has no certificate") {
			t.Errorf("%s: a file that is no certificate: status %d, %s", target, status, out)
		}
	}
}

// WHAT IS GIVEN IS GIVEN UP, ONCE (prose_thirteen.tsv): each program without one of its ends, or with one too many, is refused, and names what was given or taken.
func TestAMessageAPacketAndAnEngineAreGivenUp(t *testing.T) {
	for _, c := range []struct{ what, name, old, new, want string }{
		{"a message never closed", "signer", "        ignore(wincrypt.CryptMsgClose(message))\n", "", "CryptQueryObject_file"},
		{"its store never closed", "signer", "        ignore(wincrypt.CertCloseStore(store, 0))\n", "", "CryptQueryObject_file"},
		{"its signer never freed", "signer", "                    ignore(wincrypt.CertFreeCertificateContext(c))\n", "", "CryptMsgGetAndVerifySigner"},
		{"a message closed twice", "signer", "        ignore(wincrypt.CryptMsgClose(message))\n", "        ignore(wincrypt.CryptMsgClose(message))\n        ignore(wincrypt.CryptMsgClose(message))\n", "CryptMsgClose"},
		{"a packet's store never closed", "sealed", "                ignore(wincrypt.CertCloseStore('some(store), 0))\n", "", "PFXImportCertStore"},
		{"a packet's certificate never freed", "sealed", "r = f(c); ignore(wincrypt.CertFreeCertificateContext('some(c))); r", "f(c)", "CertFindCertificateInStore"},
		{"whose signature it is never freed", "sealed", "says(path ++ \": signed by \" ++ name(c)); ignore(wincrypt.CertFreeCertificateContext('some(c))); 0", "says(path ++ \": signed by \" ++ name(c)); 0", "CryptVerifyDetachedMessageSignature"},
		{"a store in memory never closed", "serves", "r = f(s); ignore(wincrypt.CertCloseStore('some(s), 0)); r", "f(s)", "CertOpenStore"},
		{"a chain never freed", "serves", "r = verdict(it, host); wincrypt.CertFreeCertificateChain(it); r", "verdict(it, host)", "chain_by"},
		{"a server's certificate never freed", "serves", "ignore(wincrypt.CertFreeCertificateContext('some(c))); r }", "r }", "CertCreateCertificateContext"},
		{"the engine's chain freed by who is lent it", "serves", "unbuilt, fn(it) { verdict(it, host) }", "unbuilt, fn(it) { r = verdict(it, host); wincrypt.CertFreeCertificateChain(it); r }", "CertFreeCertificateChain"},
	} {
		src, err := os.ReadFile(filepath.Join("..", "..", "examples", "win", c.name+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(src), c.old); n != 1 {
			t.Fatalf("%s: the line is there %d times", c.what, n)
		}
		at := filepath.Join(t.TempDir(), c.name+".oro")
		if err := os.WriteFile(at, []byte(strings.Replace(string(src), c.old, c.new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		err = run(filepath.Join("..", "..", "targets"), at, "windows", filepath.Join(t.TempDir(), c.name+".exe"), filepath.Join("..", "..", "lib"), false, false, "")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, and it is refused by %s", c.what, err, c.want)
		} else {
			t.Logf("%s: %v", c.what, err)
		}
	}
}
