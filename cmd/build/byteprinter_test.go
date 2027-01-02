package build

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
)

const byteTarget = `printer "../paper.oro"
artifact "code.bin"
set Int = host "number"
set Bool = host "truth"
repr -2^31..2^31-1 word
fn plus(a ∈ Int, b ∈ Int) (Int) pure { host expr "${a} + ${b}" }
realize ` + "`+`" + ` = plus
`

// A PRINTER MAY ANSWER BYTES (ADR 0330 item 3): what it writes is then no text, and every byte comes out as it is, those no text begins with and a line's end among them. A number past a byte is no byte, and is refused.
func TestAPrinterAnswersBytes(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	put := func(name, src string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("paper/paper.oro", byteTarget)
	put("p.oro", "export fn sum(x ∈ 0..100, y ∈ 0..100) (Int) { x + y }\n")
	written := func(printer string) ([]byte, error) {
		put("paper.oro", printer)
		out := filepath.Join(dir, "p.out")
		err := gen.Run(gen.Options{Printed: Printed, Targets: "../../targets", Path: "../../lib", Src: filepath.Join(dir, "p.oro"), Target: "paper", Out: out, Name: "p", Package: "p"})
		if err != nil {
			return nil, err
		}
		return os.ReadFile(out)
	}

	got, err := written("use result\npub fn print(ir ∈ String) (result.Result(Array(0..255), String)) { b = utf8_encode(ir); if len(b) < 10 { result.'err(\"short\") } else { result.'ok(array { 0xCA, 0xFE, 0, 255, 128, 13, 10, b[1] }) } }\n")
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{0xCA, 0xFE, 0, 255, 128, 13, 10, 'i'}; !bytes.Equal(got, want) {
		t.Errorf("the code is %v, and the printer answered %v", got, want)
	}
	if _, err := written("use result\npub fn print(ir ∈ String) (result.Result(Array(0..255), String)) { b = utf8_encode(ir); if len(b) > 10 { result.'err(\"no class: \" ++ decimal(7)) } else { result.'ok(b) } }\n"); err == nil || !strings.Contains(err.Error(), "no class: 7") {
		t.Errorf("a printer of bytes refuses in words: %v", err)
	}
	if _, err := written("use result\npub fn print(ir ∈ String) (result.Result(Array(0..300), String)) { b = utf8_encode(ir); if len(b) < 10 { result.'err(\"short\") } else { result.'ok(array { 1, 300 }) } }\n"); err == nil || !strings.Contains(err.Error(), "is in Array(0..255), which is not proven here") {
		t.Errorf("300 is no byte: %v", err)
	}
}
