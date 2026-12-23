package build

import (
	"bytes"
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// uuids (examples/lines/uuids.oro) WRITES ONE SPELLING OF EACH: random sixteen bytes of a fresh seed in the four spellings and either case, their digits written here; its own output is a
// fixed point; and a line that is none is said by its number and the lines after it are still read.
func TestUuidsWritesOneSpelling(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "uuids.exe")
	if err := run("../../targets", "../../examples/lines/uuids.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	ask := func(in string) (string, string, int) {
		c := program(exe)
		var out, said bytes.Buffer
		c.Stdin, c.Stdout, c.Stderr = strings.NewReader(in), &out, &said
		_ = c.Run()
		return out.String(), said.String(), c.ProcessState.ExitCode()
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	var in, want strings.Builder
	for i := 0; i < 400; i++ {
		b := make([]byte, 16)
		r.Read(b)
		s := fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
		want.WriteString(s + "\n")
		if r.Intn(2) == 0 {
			s = strings.ToUpper(s)
		}
		s = []string{s, "{" + s + "}", "urn:uuid:" + s, strings.ReplaceAll(s, "-", "")}[i%4]
		in.WriteString(s + []string{"\n", "\r\n", "  \n"}[r.Intn(3)])
	}
	if out, said, code := ask(in.String()); out != want.String() || said != "" || code != 0 {
		t.Fatalf("seed %d: %d %q\n%swant\n%s", seed, code, said, out, want.String())
	}
	if out, said, code := ask(want.String()); out != want.String() || said != "" || code != 0 {
		t.Errorf("seed %d: the normal spelling is no fixed point: %d %q", seed, code, said)
	}
	one := "01234567-89ab-cdef-0123-456789abcdef\n"
	if out, said, code := ask(one + "g1234567-89ab-cdef-0123-456789abcdef\n\n" + one); out != one+one || said != "uuids: line 2: invalid uuid\nuuids: line 3: invalid uuid\n" || code != 1 {
		t.Errorf("lines that are none: %d %q %q", code, out, said)
	}
}
