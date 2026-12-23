package build

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/rand"
	"crypto/rc4"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// cryptoRun runs a built program over an input and answers its status and what it wrote.
func cryptoRun(t *testing.T, exe string, in []byte, args ...string) (int, []byte, string) {
	t.Helper()
	cmd := program(exe, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(in), &stdout, &stderr
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode(), stdout.Bytes(), stderr.String()
	} else if err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return 0, stdout.Bytes(), stderr.String()
}

// examples/crypto/seal.oro KEEPS A FILE SECRET AND WHOLE (targets/go/crypto/cipher.oro's NewGCMWithRandomNonce). What it seals Go opens and what Go
// seals it opens; two sealings of one file differ, their nonces drawn; a byte changed, another key and another format's data are each
// refused with nothing written.
func TestSealKeepsAFileSecretAndWhole(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "seal.exe")
	if err := run("../../targets", "../../examples/crypto/seal.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	keyfile := func(name string) (string, cipher.AEAD) {
		st, out, why := cryptoRun(t, exe, nil, "key")
		k, err := hex.DecodeString(string(bytes.TrimSpace(out)))
		if st != 0 || err != nil || len(k) != 32 {
			t.Fatalf("key: status %d, %q, %s", st, out, why)
		}
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, out, 0o600); err != nil {
			t.Fatal(err)
		}
		b, _ := aes.NewCipher(k)
		a, err := cipher.NewGCMWithRandomNonce(b)
		if err != nil {
			t.Fatal(err)
		}
		return f, a
	}
	mine, a := keyfile("mine")
	other, _ := keyfile("other")
	text := bytes.Repeat([]byte("a line of the file\n"), 5000)
	format := []byte("oroboros seal 1")
	var last []byte
	for _, p := range [][]byte{nil, []byte("x"), text, text} {
		st, c, why := cryptoRun(t, exe, p, "shut", mine)
		if st != 0 || len(c) != len(p)+28 {
			t.Fatalf("shut of %d bytes: status %d, %d bytes, %s", len(p), st, len(c), why)
		}
		if got, err := a.Open(nil, nil, c, format); err != nil || !bytes.Equal(got, p) {
			t.Errorf("Go does not open what seal sealed: %v", err)
		}
		if bytes.Equal(c, last) {
			t.Error("two sealings of one file are the same bytes")
		}
		last = c
		if st, got, why := cryptoRun(t, exe, a.Seal(nil, nil, p, format), "open", mine); st != 0 || !bytes.Equal(got, p) {
			t.Errorf("seal does not open what Go sealed: status %d, %s", st, why)
		}
	}
	changed := bytes.Clone(last)
	changed[len(changed)/2] ^= 1
	for _, c := range []struct {
		what, key string
		in        []byte
	}{{"a byte changed", mine, changed}, {"another key", other, last}, {"another format", mine, a.Seal(nil, nil, text, nil)}, {"too short", mine, last[:20]}} {
		if st, out, why := cryptoRun(t, exe, c.in, "open", c.key); st != 1 || len(out) != 0 || why == "" {
			t.Errorf("%s: status %d, %d bytes written, %q", c.what, st, len(out), why)
		}
	}
	short := filepath.Join(dir, "short")
	if err := os.WriteFile(short, []byte("00112233445566778899aabbccddeeff\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if st, _, _ := cryptoRun(t, exe, nil, "shut", short); st != 2 {
		t.Errorf("a key of 16 bytes: status %d, want 2", st)
	}
}

// examples/crypto/oldenc.oro UNDOES EACH OLD CIPHER (targets/go/crypto/cipher.oro, des.oro, rc4.oro): what Go's packages encipher under each it answers, at
// lengths about a block's; a wrong padding, half a block, and a key or iv of a length no cipher takes are refused in Go's words.
func TestOldencUndoesEachOldCipher(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "oldenc.exe")
	if err := run("../../targets", "../../examples/crypto/oldenc.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	draw := func(n int) []byte { b := make([]byte, n); rand.Read(b); return b }
	keyfile := func(words ...[]byte) string {
		f := filepath.Join(dir, "key")
		var text string
		for _, w := range words {
			text += hex.EncodeToString(w) + "\n"
		}
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return f
	}
	blocks := map[string]struct {
		key int
		new func([]byte) (cipher.Block, error)
	}{"des-ede3": {24, des.NewTripleDESCipher}, "des": {8, des.NewCipher}, "aes": {24, aes.NewCipher}}
	modes := map[string]func(cipher.Block, []byte, []byte) []byte{
		"cbc": func(b cipher.Block, iv, p []byte) []byte {
			n := b.BlockSize() - len(p)%b.BlockSize()
			c := append(bytes.Clone(p), bytes.Repeat([]byte{byte(n)}, n)...)
			cipher.NewCBCEncrypter(b, iv).CryptBlocks(c, c)
			return c
		},
		"cfb": func(b cipher.Block, iv, p []byte) []byte { return cryptoStreamed(cipher.NewCFBEncrypter(b, iv), p) },
		"ofb": func(b cipher.Block, iv, p []byte) []byte { return cryptoStreamed(cipher.NewOFB(b, iv), p) },
		"ctr": func(b cipher.Block, iv, p []byte) []byte { return cryptoStreamed(cipher.NewCTR(b, iv), p) },
	}
	for _, name := range []string{"des-ede3-cbc", "des-cbc", "aes-cbc", "des-cfb", "aes-cfb", "des-ofb", "aes-ofb", "aes-ctr"} {
		kind, mode := name[:len(name)-4], name[len(name)-3:]
		k := draw(blocks[kind].key)
		b, err := blocks[kind].new(k)
		if err != nil {
			t.Fatal(err)
		}
		iv := draw(b.BlockSize())
		for _, n := range []int{0, 15, 16, 70000} {
			p := draw(n)
			if st, got, why := cryptoRun(t, exe, modes[mode](b, iv, p), "-d", name, keyfile(k, iv)); st != 0 || !bytes.Equal(got, p) {
				t.Errorf("%s of %d bytes: status %d, %d bytes, %s", name, n, st, len(got), why)
			}
		}
	}
	k, p := draw(16), draw(70000)
	c, _ := rc4.NewCipher(k)
	if st, got, why := cryptoRun(t, exe, cryptoStreamed(c, p), "-d", "rc4", keyfile(k)); st != 0 || !bytes.Equal(got, p) {
		t.Errorf("rc4: status %d, %s", st, why)
	}
	// the last block's padding undone by hand: a block whose last byte deciphers to 0, which is no padding
	k = draw(16)
	b, _ := aes.NewCipher(k)
	iv, zeros := draw(16), make([]byte, 16)
	bad := make([]byte, 16)
	cipher.NewCBCEncrypter(b, iv).CryptBlocks(bad, zeros)
	for _, c := range []struct {
		want int
		name string
		key  [][]byte
		in   []byte
		why  string
	}{
		{1, "aes-cbc", [][]byte{k, iv}, bad, "oldenc: the padding is wrong: another key, or the file was changed\n"},
		{1, "aes-cbc", [][]byte{k, iv}, bad[:9], "oldenc: the input is not whole blocks\n"},
		{2, "des-cbc", [][]byte{k[:7], iv}, nil, "oldenc: " + des.KeySizeError(7).Error() + "\n"},
		{2, "aes-cbc", [][]byte{k[:7], iv}, nil, "oldenc: " + aes.KeySizeError(7).Error() + "\n"},
		{2, "rc4", [][]byte{nil}, nil, "oldenc: the key's file is empty\n"},
		{2, "aes-ctr", [][]byte{k, iv[:3]}, nil, "oldenc: an iv of 3 bytes and not 16\n"},
		{2, "aes-xts", [][]byte{k, iv}, nil, "oldenc: aes-xts: no such cipher\n"},
		{2, "idea-cbc", [][]byte{k, iv}, nil, "oldenc: idea-cbc: no such cipher\n"},
	} {
		if st, out, why := cryptoRun(t, exe, c.in, "-d", c.name, keyfile(c.key...)); st != c.want || len(out) != 0 || why != c.why {
			t.Errorf("%s: status %d, want %d; %d bytes; %q, want %q", c.name, st, c.want, len(out), why, c.why)
		}
	}
}

func cryptoStreamed(s cipher.Stream, p []byte) []byte {
	c, err := io.ReadAll(cipher.StreamReader{S: s, R: bytes.NewReader(p)})
	if err != nil {
		panic(err)
	}
	return c
}
