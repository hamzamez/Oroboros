package build

import (
	"bytes"
	"crypto/hpke"
	"crypto/sha3"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The form of examples/crypto/letter.oro as Go's crypto/hpke makes and reads it: the encapsulation, then the pieces of 64 KiB, the last short.
const letterPiece = 65536

var letterInfo = []byte("oroboros letter 1")

func letterSeal(t *testing.T, pub hpke.PublicKey, p []byte) []byte {
	enc, s, err := hpke.NewSender(pub, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), letterInfo)
	if err != nil {
		t.Fatal(err)
	}
	for {
		n, mark := letterPiece, "more"
		if len(p) < n {
			n, mark = len(p), "last"
		}
		c, err := s.Seal([]byte(mark), p[:n])
		if err != nil {
			t.Fatal(err)
		}
		enc, p = append(enc, c...), p[n:]
		if mark == "last" {
			return enc
		}
	}
}

func letterOpen(k hpke.PrivateKey, c []byte) ([]byte, error) {
	r, err := hpke.NewRecipient(c[:1120], k, hpke.HKDFSHA256(), hpke.ChaCha20Poly1305(), letterInfo)
	if err != nil {
		return nil, err
	}
	var out []byte
	for c = c[1120:]; ; {
		n, mark := letterPiece+16, "more"
		if len(c) < n {
			n, mark = len(c), "last"
		}
		p, err := r.Open([]byte(mark), c[:n])
		if err != nil {
			return nil, err
		}
		out, c = append(out, p...), c[n:]
		if mark == "last" {
			return out, nil
		}
	}
}

// examples/crypto/letter.oro IS A FILE FOR ONE PERSON (targets/go/crypto/hpke.oro): what it seals Go's hpke opens and the other way, at lengths about a
// piece's; a file cut at a piece's end, two pieces changed about, a changed byte and another's key are each refused.
func TestLetterIsForOnePerson(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "letter.exe")
	if err := run("../../targets", "../../examples/crypto/letter.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	pair := func(name string) (string, hpke.PrivateKey) {
		f := filepath.Join(dir, name)
		if st, _, why := cryptoRun(t, exe, nil, "keygen", f); st != 0 {
			t.Fatalf("keygen: status %d, %s", st, why)
		}
		read := func(ext string) []byte {
			text, err := os.ReadFile(f + ext)
			if err != nil {
				t.Fatal(err)
			}
			b, err := hex.DecodeString(string(bytes.TrimSpace(text)))
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		k, err := hpke.MLKEM768X25519().NewPrivateKey(read(".key"))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(k.PublicKey().Bytes(), read(".pub")) {
			t.Error("the public key is not the private one's")
		}
		return f, k
	}
	me, k := pair("me")
	other, _ := pair("other")
	src := rand.New(rand.NewPCG(1, 2))
	var last []byte
	for _, n := range []int{0, 1, letterPiece - 1, letterPiece, 2*letterPiece + 100} {
		p := make([]byte, n)
		for i := range p {
			p[i] = byte(src.Uint32())
		}
		st, c, why := cryptoRun(t, exe, p, "seal", me+".pub")
		if st != 0 {
			t.Fatalf("seal of %d bytes: status %d, %s", n, st, why)
		}
		if got, err := letterOpen(k, c); err != nil || !bytes.Equal(got, p) {
			t.Errorf("Go does not open a letter of %d bytes: %v", n, err)
		}
		if st, got, why := cryptoRun(t, exe, letterSeal(t, k.PublicKey(), p), "open", me+".key"); st != 0 || !bytes.Equal(got, p) {
			t.Errorf("open of Go's %d bytes: status %d, %d bytes, %s", n, st, len(got), why)
		}
		last = c
	}
	const sealed = letterPiece + 16
	swapped := append(append(append(bytes.Clone(last[:1120]), last[1120+sealed:1120+2*sealed]...), last[1120:1120+sealed]...), last[1120+2*sealed:]...)
	changed := bytes.Clone(last)
	changed[len(changed)-1] ^= 1
	for _, c := range []struct {
		what, key string
		in        []byte
		out       int // the pieces found whole before it
	}{{"cut at a piece's end", me, last[:1120+2*sealed], 2}, {"two pieces changed about", me, swapped, 0}, {"a byte changed", me, changed, 2},
		{"another's key", other, last, 0}, {"half an encapsulation", me, last[:500], 0}} {
		if st, out, why := cryptoRun(t, exe, c.in, "open", c.key+".key"); st != 1 || len(out) != c.out*letterPiece || why == "" {
			t.Errorf("%s: status %d, %d bytes written, %q", c.what, st, len(out), why)
		}
	}
	if st, _, _ := cryptoRun(t, exe, nil, "seal", me+".key"); st != 2 {
		t.Errorf("a private key where a public one is: status %d, want 2", st)
	}
}

// examples/crypto/sha3log.oro TAKES A DIGEST UP AGAIN (targets/go/crypto/sha3.oro's MarshalBinary and UnmarshalBinary): after each growth of the log the
// digest is Go's of the whole, and only the new bytes were read, as a change to the old ones, which it does not see, shows. A log cut
// short and a state that is none are refused.
func TestSha3logTakesADigestUpAgain(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe, log, state := filepath.Join(dir, "sha3log.exe"), filepath.Join(dir, "log"), filepath.Join(dir, "state")
	if err := run("../../targets", "../../examples/crypto/sha3log.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	write := func(name string, b []byte) {
		if err := os.WriteFile(name, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var text []byte
	for i, n := range []int{0, 5, 136, 300000, 0, 1} {
		text = append(text, bytes.Repeat([]byte{byte('a' + i)}, n)...)
		write(log, text)
		st, out, why := cryptoRun(t, exe, nil, log, state)
		if want := fmt.Sprintf("%x %d\n", sha3.Sum256(text), len(text)); st != 0 || string(out) != want {
			t.Errorf("after %d bytes: status %d, %q, want %q; %s", len(text), st, out, want, why)
		}
	}
	other := append(bytes.Repeat([]byte{'?'}, len(text)), "more"...)
	write(log, other)
	whole := append(bytes.Clone(text), "more"...)
	if st, out, _ := cryptoRun(t, exe, nil, log, state); st != 0 || string(out) != fmt.Sprintf("%x %d\n", sha3.Sum256(whole), len(whole)) {
		t.Errorf("the old bytes were read again: status %d, %q", st, out)
	}
	write(log, text[:9])
	if st, out, why := cryptoRun(t, exe, nil, log, state); st != 1 || len(out) != 0 || why == "" {
		t.Errorf("a log cut short: status %d, %q, %q", st, out, why)
	}
	for _, s := range []string{"", "short", "12345678", "\x00\x00\x00\x00\x00\x00\x00\x01" + string(bytes.Repeat([]byte{1}, 207))} {
		write(state, []byte(s))
		if st, out, why := cryptoRun(t, exe, nil, log, state); st != 1 || len(out) != 0 || why == "" {
			t.Errorf("a state %q: status %d, %q, %q", s, st, out, why)
		}
	}
}
