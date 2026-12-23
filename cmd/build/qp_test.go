package build

import (
	"bytes"
	"math/rand"
	"mime/quotedprintable"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// qp (examples/codec/qp.oro) IS GO'S QUOTED-PRINTABLE AS A STREAM, and its laws hold of random inputs of a fresh seed, among them every
// byte, line ends and lines past 76: binary mode encodes as Go's Writer with Binary set and D ∘ E = id; text mode encodes as Go's Writer,
// and D ∘ E is n, LF written CRLF, a retraction, n ∘ n = n and E ∘ D ∘ E = E; and D is total, an escape that is none standing for itself.
func TestQpIsGosQuotedPrintableAsAStream(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "qp.exe")
	if err := run("../../targets", "../../examples/codec/qp.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	do := func(in []byte, args ...string) []byte {
		c := exec.Command(exe, args...)
		c.Stdin = bytes.NewReader(in)
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		if err := c.Run(); err != nil {
			t.Fatalf("qp %v: %v, %q", args, err, said.String())
		}
		return out.Bytes()
	}
	golang := func(x []byte, binary bool) []byte {
		var b bytes.Buffer
		w := quotedprintable.NewWriter(&b)
		w.Binary = binary
		w.Write(x)
		w.Close()
		return b.Bytes()
	}
	n := quotedprintableText
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	alphabet := []byte("ab =\t\n\r.\xc3\xa9\x00\xff")
	for round := 0; round < 12; round++ {
		x := make([]byte, round*17+r.Intn(200))
		for i := range x {
			if round%2 == 0 {
				x[i] = byte(r.Intn(256))
			} else {
				x[i] = alphabet[r.Intn(len(alphabet))]
			}
		}
		eb := do(x, "-b")
		if want := golang(x, true); !bytes.Equal(eb, want) {
			t.Fatalf("seed %d: binary E(%q) = %q; Go writes %q", seed, x, eb, want)
		}
		if back := do(eb, "-d"); !bytes.Equal(back, x) {
			t.Fatalf("seed %d: binary D(E(%q)) = %q", seed, x, back)
		}
		et := do(x)
		if want := golang(x, false); !bytes.Equal(et, want) {
			t.Fatalf("seed %d: text E(%q) = %q; Go writes %q", seed, x, et, want)
		}
		nx := do(et, "-d")
		if want := n(x); !lfLost(x) && !bytes.Equal(nx, want) {
			t.Fatalf("seed %d: text D(E(%q)) = %q; n gives %q", seed, x, nx, want)
		}
		if want := goText(x); !bytes.Equal(nx, want) {
			t.Fatalf("seed %d: text D(E(%q)) = %q; Go's Writer, read from writer.go, gives %q", seed, x, nx, want)
		}
		if nn := do(do(nx), "-d"); !bytes.Equal(nn, nx) {
			t.Fatalf("seed %d: n(n(%q)) = %q, not n", seed, x, nn)
		}
		if ede := do(nx); !bytes.Equal(ede, et) {
			t.Fatalf("seed %d: E(D(E(%q))) = %q, not E's %q", seed, x, ede, et)
		}
	}
	// GO'S WRITER LOSES A LINE END (go1.27.4, mime/quotedprintable/writer.go): in text mode `write` sets cr at a CR and only a byte written
	// as itself clears it, so after a CR and an escaped byte an LF is taken for the CR's and dropped. Pinned: when Go is fixed this fails,
	// and the law holds without its exception.
	if got, want := do([]byte("\r=\n")), []byte("\r\n=3D"); !bytes.Equal(got, want) {
		t.Errorf("text E(\"\\r=\\n\") = %q, where Go's Writer wrote %q: is Go's defect fixed? Then drop lfLost and goText", got, want)
	}
	// total: =ZZ and a final =4 stand for themselves, a lower-case escape is read, a soft break's trailing spaces dropped
	if got, want := do([]byte("caf=c3=a9 =ZZ x=4"), "-d"), []byte("café =ZZ x=4"); !bytes.Equal(got, want) {
		t.Errorf("D of what is no escape: %q; want %q", got, want)
	}
}

// quotedprintableText is n, the text mode's normalization: a line ends at CRLF, LF or a CR alone, and each is written CRLF.
func quotedprintableText(x []byte) []byte {
	x = bytes.ReplaceAll(x, []byte("\r\n"), []byte("\n"))
	x = bytes.ReplaceAll(x, []byte("\r"), []byte("\n"))
	return bytes.ReplaceAll(x, []byte("\n"), []byte("\r\n"))
}

// lfLost is whether x has the pattern Go's Writer loses a line end on in text mode: a CR, one or more bytes it escapes, then an LF.
func lfLost(x []byte) bool {
	for i := 0; i < len(x); i++ {
		if x[i] != '\r' {
			continue
		}
		j := i + 1
		for j < len(x) && escaped(x[j]) {
			j++
		}
		if j > i+1 && j < len(x) && x[j] == '\n' {
			return true
		}
	}
	return false
}

// escaped is whether the text mode's Writer writes b as =XX: neither printable ASCII other than =, nor a space or HT, nor CR or LF.
func escaped(b byte) bool {
	return !(b >= '!' && b <= '~' && b != '=') && b != ' ' && b != '\t' && b != '\r' && b != '\n'
}

// goText is D ∘ E in text mode as Go's Writer computes it, read from writer.go: n, with cr left set by an escaped byte.
func goText(x []byte) []byte {
	var out []byte
	cr := false
	for _, b := range x {
		switch {
		case b == '\n' && cr:
			cr = false
		case b == '\r' || b == '\n':
			out, cr = append(out, '\r', '\n'), b == '\r'
		case escaped(b):
			out = append(out, b)
		default:
			out, cr = append(out, b), false
		}
	}
	return out
}
