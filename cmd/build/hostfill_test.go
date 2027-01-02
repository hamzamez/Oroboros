package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// fills is a function that lends a host what it was lent, as HOW says, and answers what it then reads.
const fills = `use io
use go/io as gio
use go/strings
fn zero(b ∈ Array(0..9) inout) () where len(b) == 4 { loop i = 0 { i >= 4 -> (); else -> { b[i] := 0; again(i + 1) } } }
fn rd(b ∈ Array(0..9) inout) (0..9) where len(b) == 4 {
    HOW
    ignore(r)
    b[0]
}
export fn main() () { var b := array { 0 : _ ∈ 0..3 }; c = array { 7 : k ∈ 0..9 }; io.print_int(c[rd(b)]) }
`

// A TABLE IS OF WHAT A HOST WRITES IN IT, WHEREVER THE TABLE BEGINS: made here, lent by a caller, or handed back by a function it was lent to (filledparam-2027-01-02). Of one that was lent alone the header's set was believed after the host's write, and an index proven by it read outside its table.
func TestAHostFillsWhatItIsLent(t *testing.T) {
	const left = "[0, 255]"
	whole := strings.Replace(fills, "HOW", `(g, r) = gio.ReadFull(strings.NewReader("wxyz"), b)`, 1)
	for _, how := range []string{
		`(g, r) = gio.ReadFull(strings.NewReader("wxyz"), b)`,
		`(g, r) = gio.ReadFull(strings.NewReader("wxyz"), b[0:2])`,
		`zero(b); (g, r) = gio.ReadFull(strings.NewReader("wxyz"), b)`,
	} {
		answersOn(t, strings.Replace(fills, "HOW", how, 1), "!"+left, "go")
	}
	const who = "!its elements are [0, 255], which `go/io`.ReadFull may write in it"
	writes := strings.Replace(whole, "(0..9) where len(b) == 4 {", "() {", 1)
	writes = strings.Replace(strings.Replace(writes, "    b[0]\n}", "}", 1), "io.print_int(c[rd(b)])", "rd(b); io.print_int(c[0])", 1)
	answersOn(t, writes, who, "go")
	// one that says it leaves a table's elements where others were writes none that was not there
	const moves = "use go/sort\nuse go/slices\nuse io\nfn f(b ∈ Array(0..9) inout) () { HOW }\nexport fn main() () { var b := array { 3, 1, 2 }; b[1] := 1; f(b); io.print_int(b[0]) }\n"
	answersOn(t, strings.Replace(moves, "HOW", "sort.Ints(b)", 1), "1", "go")
	answersOn(t, strings.Replace(moves, "HOW", "slices.Reverse(b); loop i = 0 { i < 2 -> { slices.Reverse(b); again(i + 1) }; else -> () }", 1), "2", "go")
	answersOn(t, strings.ReplaceAll(strings.Replace(whole, "c[rd(b)]", "rd(b)", 1), "0..9)", "0..255)"), "119", "go")
	// and one compiled once says so of what its caller is handed back: a file's bytes, read into what the library's `readall` lends `readinto`
	closing(t)
	given := func() string {
		dir := filepath.ToSlash(t.TempDir())
		src, text := dir+"/p.oro", dir+"/p.ir"
		if err := os.WriteFile(src, []byte(lentRead), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: src, Target: "windows", Name: "p", Package: "main", Out: dir + "/p.ll", IR: text}); err != nil {
			t.Fatal(err)
		}
		said, err := os.ReadFile(text)
		if err != nil {
			t.Fatal(err)
		}
		_, body, found := strings.Cut(string(said), "(func p-os-host-readinto ")
		if !found {
			t.Fatal("`readinto` is not compiled once")
		}
		head, _, _ := strings.Cut(body, "\n")
		return head
	}
	if said := given(); !strings.Contains(said, "buffer (int 0 255)") || strings.Contains(said, "buffer (int 0 0)") {
		t.Errorf("a file's bytes are not said to be bytes:\n%s", said)
	}
	if !planted.Due(t) {
		return
	}
	withFault(t, &ir.PlantWriterUnsaid, writes, who, "go")
	withFault(t, &ir.PlantKeptElementsAreWritten, strings.Replace(moves, "HOW", "sort.Ints(b)", 1), "1", "go")
	ir.PlantParameterUnfilled = true
	answersOn(t, strings.Replace(whole, "c[rd(b)]", "rd(b)", 1), "119", "go")
	ir.PlantParameterUnfilled = false
	ir.PlantWriteOfABufferAlone = true
	said := given()
	ir.PlantWriteOfABufferAlone = false
	if !strings.Contains(said, "buffer (int 0 0)") {
		t.Errorf("with the write unrecorded a file is not of zeros:\n%s", said)
	}
}
