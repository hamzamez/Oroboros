package build

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A JOIN OF TWO HOST TYPES IS OF A TYPE ABOVE BOTH that its uses take (types.md §3.2, ADR 0266), whichever comes first: the arms of a choice, a loop's variable and what its rounds bring, a table's
// entries, a map's values, a definition's result. Each was the first's type: the verifier's words for a choice or a loop, and for a table `[]*strings.Reader{v1, v2}`, which Go refused. Planted: PlantHostJoinFirst, and PlantHostEntryUnchecked beside it for the table.
func TestAJoinOfTwoHostTypesIsAboveBoth(t *testing.T) {
	planted.Beside(t)
	const uses = `use go/bytes
use go/strings
use go/strings/Reader as Text
use go/io
use go/io/Closer
use go/os as gos
use go/fmt
fn all(r) { (b, e) = io.ReadAll(r); ignore(e); fmt.Println(len(b)) }
`
	const choice = uses + `export fn main() {
    r = if gos.Getpid() > 0 { strings.NewReader("abc") } else { bytes.NewReader(array { 1, 2 }) }
    all(r)
}
`
	const other = uses + `export fn main() {
    r = if gos.Getpid() > 0 { bytes.NewReader(array { 1, 2 }) } else { gos.Stdin() }
    all(r)
}
`
	const rounds = uses + `export fn main() {
    r = loop r = strings.NewReader("abcdefgh"), i = 5 { i > gos.Getpid() mod 1 + 2 -> again(io.LimitReader(r, i), i - 1); else -> r }
    all(r)
}
`
	const entries = uses + `export fn main() {
    t = array { strings.NewReader("abcd"), bytes.NewReader(array { 1, 2 }), gos.Stdin() }
    all(t[gos.Getpid() mod 1])
    all(t[gos.Getpid() mod 1 + 1])
}
`
	const held = uses + `export fn main() {
    var m := map(4)
    m[1] := strings.NewReader("abcd")
    m[2] := bytes.NewReader(array { 1, 2 })
    case m[gos.Getpid() mod 1 + 2] { 'some(r) -> all(r); 'none -> () }
}
`
	const answered = uses + `fn pick(b ∈ Bool) (io.Reader) { if b { strings.NewReader("abc") } else { bytes.NewReader(array { 1, 2 }) } }
export fn main() { all(pick(gos.Getpid() < 0)) }
`
	// one source's own operation, where another of the same is joined: a value of one type alone keeps it
	const own = uses + `export fn main() {
    s = if gos.Getpid() > 0 { strings.NewReader("abcde") } else { strings.NewReader("x") }
    r = if gos.Getpid() > 0 { s } else { bytes.NewReader(array { 1, 2 }) }
    fmt.Println(Text.Len(s))
    all(r)
}
`
	const closed = uses + `export fn main() {
    r = if gos.Getpid() > 0 { gos.Stdin() } else { strings.NewReader("abc") }
    ignore(Closer.Close(r))
}
`
	// nothing declared is above a *time.Location and a *os.File but the empty interface, which Println takes
	const boxed = uses + `use go/time
export fn main() {
    r = if gos.Getpid() > 0 { time.UTC() } else { gos.Stdin() }
    fmt.Println(r)
}
`
	for _, c := range []struct{ name, src, want string }{
		{"choice", choice, "3"}, {"other", other, "2"}, {"rounds", rounds, "3"}, {"entries", entries, "4 2"}, {"held", held, "2"}, {"answered", answered, "2"}, {"own", own, "5 5"}, {"boxed", boxed, "UTC"},
	} {
		if out, err := runWith(t, "", c.src); err != nil || out != c.want {
			t.Errorf("%s: %s, %v; want %s", c.name, out, err, c.want)
		}
	}
	if _, err := runWith(t, "", closed); err == nil || !strings.Contains(err.Error(), "takes `go/io`.Closer, which does not hold `go/strings`.Reader") {
		t.Errorf("closed: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHostJoinFirst = true
	defer func() { ir.PlantHostJoinFirst, ir.PlantHostEntryUnchecked = false, false }()
	for _, src := range []string{choice, rounds, entries, held} {
		if _, err := runWith(t, "", src); err == nil || !strings.Contains(err.Error(), "W5") {
			t.Errorf("PlantHostJoinFirst: %v, so this test cannot fail", err)
		}
	}
	ir.PlantHostEntryUnchecked = true
	if _, err := runWith(t, "", entries); err == nil || strings.Contains(err.Error(), "W5") {
		t.Errorf("PlantHostEntryUnchecked: %v: Go is what refuses the table", err)
	}
}
