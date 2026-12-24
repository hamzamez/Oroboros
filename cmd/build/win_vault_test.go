package build

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// winBuild builds a program of examples/win for each member of the windows family, and is how it is run in dir: its output, and whether it ended well.
func winBuild(t *testing.T, name string) map[string]func(dir string, args ...string) (string, bool) {
	t.Helper()
	runs := map[string]func(string, ...string) (string, bool){}
	for _, target := range []string{"windows", "windows32"} {
		exe := filepath.Join(t.TempDir(), name+".exe")
		if err := run("../../targets", "../../examples/win/"+name+".oro", target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		runs[target] = func(dir string, args ...string) (string, bool) {
			c := exec.Command(exe, args...)
			c.Dir = dir
			b, err := c.CombinedOutput()
			return string(b), err == nil
		}
	}
	return runs
}

// sealed is the vault's format, by Go's cryptography.
func sealed(t *testing.T, password string, salt, iv, text []byte) []byte {
	t.Helper()
	k, err := pbkdf2.Key(sha256.New, password, salt, 200000, 64)
	if err != nil {
		t.Fatal(err)
	}
	pad := 16 - len(text)%16
	c := append(append([]byte(nil), text...), bytes.Repeat([]byte{byte(pad)}, pad)...)
	b, err := aes.NewCipher(k[:32])
	if err != nil {
		t.Fatal(err)
	}
	cipher.NewCBCEncrypter(b, iv).CryptBlocks(c, c)
	out := append(append(append([]byte(nil), salt...), iv...), c...)
	h := hmac.New(sha256.New, k[32:])
	h.Write(out)
	return h.Sum(out)
}

// THE VAULT (examples/win/vault.oro) seals what Go's crypto would: what it writes is Go's sealing under the salt and the IV it chose, two sealings choose two, it opens what Go sealed, and it
// opens nothing under another password or with one byte changed.
func TestTheVaultIsGosCryptography(t *testing.T) {
	for target, do := range winBuild(t, "vault") {
		dir := t.TempDir()
		put := func(name string, b []byte) {
			if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		put("password", []byte("correct horse battery staple\r\nnot this"))
		put("other", []byte("correct horse battery stable\n"))
		for _, n := range []int{0, 1, 15, 16, 17, 70001} {
			text := make([]byte, n)
			for i := range text {
				text[i] = byte(i * i >> 3)
			}
			put("text", text)
			var before []byte
			for range 2 {
				if out, ok := do(dir, "seal", "password", "text", "box"); !ok || out != "box\n" {
					t.Fatalf("%s: sealing %d bytes: %q", target, n, out)
				}
				box, err := os.ReadFile(filepath.Join(dir, "box"))
				if err != nil {
					t.Fatal(err)
				}
				if len(box) < 32 || !bytes.Equal(box, sealed(t, "correct horse battery staple", box[:16], box[16:32], text)) {
					t.Fatalf("%s: %d bytes sealed as %d, and not as Go seals them", target, n, len(box))
				}
				if before != nil && (bytes.Equal(before[:16], box[:16]) || bytes.Equal(before[16:32], box[16:32])) {
					t.Errorf("%s: two sealings chose the same salt or IV", target)
				}
				before = box
			}
			put("gos", sealed(t, "correct horse battery staple", []byte("0123456789abcdef"), []byte("fedcba9876543210"), text))
			if out, ok := do(dir, "open", "password", "gos", "back"); !ok || out != "back\n" {
				t.Fatalf("%s: opening %d bytes: %q", target, n, out)
			}
			if got, err := os.ReadFile(filepath.Join(dir, "back")); err != nil || !bytes.Equal(got, text) {
				t.Errorf("%s: %d bytes came back as %d: %v", target, n, len(got), err)
			}
			before[len(before)-33] ^= 1
			put("changed", before)
			for _, bad := range [][2]string{{"other", "box"}, {"password", "changed"}, {"password", "other"}} {
				if out, ok := do(dir, "open", bad[0], bad[1], "nothing"); ok {
					t.Errorf("%s: %v opened: %q", target, bad, out)
				}
			}
			if _, err := os.Stat(filepath.Join(dir, "nothing")); err == nil {
				t.Errorf("%s: a file was written of what was not opened", target)
			}
		}
	}
}
