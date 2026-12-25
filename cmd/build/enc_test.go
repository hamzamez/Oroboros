package build

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/hex"
	"io"
	"math/rand"
	"mime/quotedprintable"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// examples/io/enc.oro WRITES WHAT EACH OF GO'S ENCODERS DOES: random inputs of a fresh seed, each length about a line's and a group's, and none, against the same encoder in Go; gzip's, whose bytes are its level's, expanded.
func TestEncIsEachForm(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "enc.exe")
	if err := run("../../targets", "../../examples/io/enc.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	enc := func(form string, in []byte) []byte {
		c := exec.Command(exe, form)
		c.Stdin = bytes.NewReader(in)
		out, err := c.Output()
		if err != nil {
			t.Fatalf("enc %s: %v", form, err)
		}
		return out
	}
	forms := map[string]func(io.Writer) io.WriteCloser{
		"hex":    hex.Dumper,
		"base64": func(w io.Writer) io.WriteCloser { return base64.NewEncoder(base64.StdEncoding, w) },
		"qp":     func(w io.Writer) io.WriteCloser { return quotedprintable.NewWriter(w) },
	}
	draw := rand.New(rand.NewSource(planted.Seed(t)))
	for _, n := range []int{0, 1, 2, 3, 15, 16, 17, 76, 5000} {
		in := make([]byte, n)
		for i := range in {
			in[i] = byte(draw.Intn(256))
			if draw.Intn(4) > 0 {
				in[i] = " =a\r\nz."[draw.Intn(7)]
			}
		}
		for form, make := range forms {
			var b bytes.Buffer
			w := make(&b)
			w.Write(in)
			w.Close()
			if got := enc(form, in); !bytes.Equal(got, b.Bytes()) {
				t.Errorf("enc %s of %q: %q, want %q", form, in, got, b.Bytes())
			}
		}
		z, err := gzip.NewReader(bytes.NewReader(enc("gzip", in)))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := io.ReadAll(z); err != nil || !bytes.Equal(got, in) {
			t.Errorf("enc gzip of %q: expands to %q, %v", in, got, err)
		}
	}
	if err := exec.Command(exe, "rot13").Run(); err == nil || err.(*exec.ExitError).ExitCode() != 2 {
		t.Errorf("enc rot13: %v, want status 2", err)
	}
}
