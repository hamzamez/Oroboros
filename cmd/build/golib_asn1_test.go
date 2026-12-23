package build

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding"
	"encoding/asn1"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// THE DECLARATIONS OF encoding/asn1 AND encoding that the two programs below do not call, each called and its answer Go's.
func TestAsn1IsGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-data/asn1.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	whatis := func(e error) {
		p(e)
		if s := (asn1.StructuralError{}); errors.As(e, &s) {
			p("structure", s.Msg, s.Error())
		}
		if s := (asn1.SyntaxError{}); errors.As(e, &s) {
			p("syntax", s.Msg, s.Error())
		}
	}
	show := func(b []byte, e error) {
		if e != nil {
			whatis(e)
		} else {
			p(hex.EncodeToString(b))
		}
	}
	bytesof := func(s string) []byte { b, _ := hex.DecodeString(s); return b }
	for _, v := range []any{300, -1, true, "plain", "é", []int{1, 2, 300}, []byte{1, 2, 3}, asn1.ObjectIdentifier{1, 2, 840, 113549}, asn1.Enumerated(7), asn1.BitString{BitLength: 12, Bytes: []byte{171, 192}},
		time.Unix(0, 0), 1.5, asn1.ObjectIdentifier{9}, asn1.NullRawValue} {
		show(asn1.Marshal(v))
	}
	show(asn1.NullBytes, nil)
	show(asn1.MarshalWithParams("a@b", "ia5"))
	show(asn1.MarshalWithParams(5, "explicit,tag:0"))
	show(asn1.MarshalWithParams(5, "tag:x"))
	show(asn1.Marshal(struct {
		N int
		S string
	}{5, "five"}))
	var n int
	r, _ := asn1.Unmarshal(bytesof("02012a0500"), &n)
	p(n)
	show(r, nil)
	r, _ = asn1.UnmarshalWithParams(bytesof("a003020105"), &n, "explicit,tag:0")
	p(n)
	show(r, nil)
	var l []int
	r, _ = asn1.Unmarshal(bytesof("3006020101020102"), &l)
	p(len(l), l[1])
	show(r, nil)
	var f asn1.Flag
	r, _ = asn1.Unmarshal(bytesof("0101ff"), &f)
	p(bool(f))
	show(r, nil)
	var e asn1.Enumerated
	r, _ = asn1.Unmarshal(bytesof("0a0107"), &e)
	p(int(e))
	show(r, nil)
	var d asn1.ObjectIdentifier
	r, _ = asn1.Unmarshal(bytesof("06062a864886f70d"), &d)
	p(len(d), d[3], d.Equal(asn1.ObjectIdentifier{1, 2, 840, 113549}), d.Equal(asn1.ObjectIdentifier{1}), d)
	show(r, nil)
	var b asn1.BitString
	r, _ = asn1.Unmarshal(bytesof("030304abc0"), &b)
	p(b.BitLength, b.At(0), b.At(1), b.At(11), b.At(99), b.At(-1), hex.EncodeToString(b.RightAlign()), hex.EncodeToString(b.Bytes))
	show(r, nil)
	for _, s := range []string{"0280012a", "0101ff", "0209010000000000000000"} {
		show(asn1.Unmarshal(bytesof(s), &n))
	}
	var h *big.Int
	r, err := asn1.Unmarshal(bytesof("0209010000000000000000"), &h)
	p(h)
	show(asn1.Marshal(h))
	show(r, err)
	whatis(asn1.StructuralError{Msg: "mine"})
	whatis(asn1.SyntaxError{Msg: "mine"})
	for _, m := range []encoding.TextMarshaler{time.Unix(0, 5), netip.IPv6Loopback(), regexp.MustCompile("a+b")} {
		x, err := m.MarshalText()
		p(string(x))
		if err != nil {
			t.Fatal(err)
		}
	}
	show(encoding.TextAppender(netip.IPv6Loopback()).AppendText([]byte(":")))
	show(encoding.BinaryMarshaler(netip.IPv6Loopback()).MarshalBinary())
	sameLines(t, got, o.String())
}

// derTree is what examples/crypto/derdump.oro says of the values of b, by a recursion, each header read here digit by digit and not by the package the program
// calls.
func derTree(t *testing.T, b []byte, at, depth int, o *strings.Builder) {
	names := map[byte]string{1: "BOOLEAN", 2: "INTEGER", 3: "BIT STRING", 4: "OCTET STRING", 5: "NULL", 6: "OBJECT", 12: "UTF8STRING", 16: "SEQUENCE", 17: "SET", 19: "PRINTABLESTRING", 23: "UTCTIME", 24: "GENERALIZEDTIME"}
	for len(b) > 0 {
		size, head := int(b[1]), 2
		if size >= 128 {
			n := size - 128
			size, head = 0, 2+n
			for _, d := range b[2 : 2+n] {
				size = size<<8 + int(d)
			}
		}
		in, name := b[head:head+size], names[b[0]&31]
		if b[0]>>6 == 2 {
			name = fmt.Sprintf("[%d]", b[0]&31)
		}
		fmt.Fprintf(o, "%5d %d+%d %s%s", at, head, size, strings.Repeat("  ", depth), name)
		if b[0]&32 != 0 {
			o.WriteString("\n")
			derTree(t, in, at+head, depth+1, o)
		} else {
			said := hex.EncodeToString(in)
			switch name {
			case "BOOLEAN":
				said = fmt.Sprint(in[0] == 255)
			case "INTEGER":
				said = new(big.Int).SetBytes(in).String() // none here is below 0
			case "BIT STRING":
				said = fmt.Sprintf("%d bits %x", 8*len(in)-8-int(in[0]), in[1:])
			case "OBJECT":
				id, v := []uint64{}, uint64(0)
				for _, d := range in {
					if v = v<<7 | uint64(d&127); d < 128 {
						if id, v = append(id, v), 0; len(id) == 1 {
							a := min(id[0]/40, 2)
							id = []uint64{a, id[0] - 40*a}
						}
					}
				}
				said = strings.Trim(strings.ReplaceAll(fmt.Sprint(id), " ", "."), "[]")
			case "UTF8STRING", "PRINTABLESTRING":
				said = fmt.Sprintf("%q", in)
			case "UTCTIME", "GENERALIZEDTIME":
				layout := "20060102150405Z"
				if name == "UTCTIME" {
					layout = "060102150405Z"
				}
				x, err := time.Parse(layout, string(in))
				if err != nil {
					t.Fatal(err)
				}
				said = x.Format(time.RFC3339)
			}
			o.WriteString(" " + said + "\n")
		}
		b, at = b[head+size:], at+head+size
	}
}

func TestDerdumpWalksACertificate(t *testing.T) {
	t.Parallel()
	prog := golibEncoding(t, "../../examples/crypto/derdump.oro")
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	c := &x509.Certificate{SerialNumber: new(big.Int).Lsh(big.NewInt(12345), 100), Subject: pkix.Name{CommonName: "é ça", Organization: []string{"Acme"}},
		NotBefore: time.Unix(0, 0), NotAfter: time.Unix(3e9, 0), DNSNames: []string{"a.example"}, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	cert, err := x509.CreateCertificate(rand.Reader, c, c, &k.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	key, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	put := func(name string, b []byte) string {
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return f
	}
	var one, two strings.Builder
	derTree(t, cert, 0, 0, &one)
	if strings.Count(one.String(), "\n") < 40 {
		t.Fatalf("a certificate of few values:\n%s", one.String())
	}
	sameLines(t, prog("", put("c.der", cert)), one.String())
	two.WriteString("CERTIFICATE\n" + one.String() + "PRIVATE KEY\n")
	derTree(t, key, 0, 0, &two)
	sameLines(t, prog("", put("c.pem", append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert}), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})...))), two.String())
	// what is no DER: cut short, and a value whose length passes the end of the one it is in
	sameLines(t, prog("", put("cut.der", cert[:len(cert)-1])), "derdump: at 0 : asn1: syntax error: data truncated\nexit status 1\n")
	sameLines(t, prog("", put("over.der", []byte{0x30, 3, 2, 2, 1, 5, 0})), "    0 2+3 SEQUENCE\nderdump: at 2 : asn1: syntax error: data truncated\nexit status 1\n")
	sameLines(t, prog("", put("deep.der", []byte{0x30, 6, 0x30, 2, 5, 0, 5, 0, 5, 0})), "    0 2+6 SEQUENCE\n    2 2+2   SEQUENCE\n    4 2+0     NULL \n    6 2+0   NULL \n    8 2+0 NULL \n")
}

// examples/crypto/growsum.oro READS EACH BYTE ONCE: a file grown six times, its digest each time the whole file's, and how many bytes were read what was added.
func TestGrowsumReadsWhatWasAdded(t *testing.T) {
	t.Parallel()
	prog := golibEncoding(t, "../../examples/crypto/growsum.oro")
	dir := t.TempDir()
	file, state := filepath.Join(dir, "log"), filepath.Join(dir, "state")
	var all []byte
	for i, n := range []int{0, 5, 64, 0, 1000, 63, 1 << 16} {
		for j := range n {
			all = append(all, byte(i*j))
		}
		if err := os.WriteFile(file, all, 0o644); err != nil {
			t.Fatal(err)
		}
		if got, want := prog("", file, state), fmt.Sprintf("%x %d\n", sha256.Sum256(all), n); got != want {
			t.Fatalf("grown by %d bytes: %q, want %q", n, got, want)
		}
	}
	kept, err := os.ReadFile(state)
	if err != nil || binary.BigEndian.Uint64(kept) != uint64(len(all)) {
		t.Errorf("the state begins with %x after %d bytes, %v", kept[:min(8, len(kept))], len(all), err)
	}
	for _, c := range []struct {
		file, state []byte
		says        string
	}{
		{all[:7], kept, "growsum: the file: shorter than it was\nexit status 1\n"},
		{all, kept[:7], "growsum: the state: too short\nexit status 1\n"},
		{all, append([]byte{255}, kept[1:]...), "growsum: the state: of no file\nexit status 1\n"},
		{all, append(kept[:8:8], 'x'), "growsum: the state: crypto/sha256: invalid hash state identifier\nexit status 1\n"},
	} {
		if err := errors.Join(os.WriteFile(file, c.file, 0o644), os.WriteFile(state, c.state, 0o644)); err != nil {
			t.Fatal(err)
		}
		if got := prog("", file, state); got != c.says {
			t.Errorf("%q, want %q", got, c.says)
		}
	}
}
