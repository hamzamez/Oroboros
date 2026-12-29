package build

import (
	"encoding/hex"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// hexPlaces says of each of its arguments what lib/next/hex.oro's read and decode answer.
const hexPlaces = `use io
use os
use result
use next/hex
fn said(b ∈ Array(0..255)) (String) { if len(b) > 1000 { "?" } else { hex.text(b) } }
export fn main() {
    a = os.Args()
    loop i = 1 {
        i >= len(a) -> ()
        else -> {
            y = utf8_encode(a[i])
            io.print_line((case hex.read(y) { result.'ok(b) -> "ok " ++ said(b); result.'err(p) -> "err " ++ decimal(p) }) ++ (case hex.decode(y) { 'some(b) -> " " ++ said(b); 'none -> " none" }))
            again(i + 1)
        }
    }
}
`

// WHERE A TEXT STOPS BEING HEXADECIMAL: its first letter that is no digit, or its end after an odd number of them. The judge is Go's encoding/hex, which names the letter, and the place is that letter's first one.
func TestHexSaysWhereItStops(t *testing.T) {
	planted.Beside(t)
	r := rand.New(rand.NewSource(planted.Seed(t)))
	args := []string{"", "a", "ab", "abc", "g", "ag", "abg", "abcg", "CaFe", "00FFé", "/0", "0:", "@a", "aG", "a`"}
	for len(args) < 200 {
		b := make([]byte, r.Intn(9))
		for i := range b {
			b[i] = "0123456789abcdefABCDEF"[r.Intn(22)]
		}
		if len(b) > 0 && r.Intn(2) == 0 {
			b[r.Intn(len(b))] = "/:@G`g~ z"[r.Intn(9)]
		}
		args = append(args, string(b))
	}
	var want strings.Builder
	for _, y := range args {
		b, err := hex.DecodeString(y)
		bad, odd := err.(hex.InvalidByteError)
		switch {
		case err == nil:
			fmt.Fprintf(&want, "ok %x %x\n", b, b)
		case odd:
			fmt.Fprintf(&want, "err %d none\n", strings.IndexByte(y, byte(bad)))
		default:
			fmt.Fprintf(&want, "err %d none\n", len(y))
		}
	}
	for _, target := range []string{"go", "windows"} {
		p, err := nextProgram(t, "../../lib", hexPlaces, target)
		if err != nil {
			t.Errorf("%s: %v", target, err)
		} else if got := p(args...); got != want.String() {
			t.Errorf("%s: of %q\n%s\nand it is\n%s", target, args, got, want.String())
		}
	}
	if !planted.Due(t) {
		return
	}
	// what the claims do not say: an odd text of digits taken for one
	p, err := nextProgram(t, changedLibrary(t, "hex.oro", "p == len(y) && p % 2 == 0", "p == len(y)"), hexPlaces, "go")
	if err != nil {
		t.Errorf("an odd text taken is refused, and is to be seen here: %v", err)
	} else if p(args...) == want.String() {
		t.Error("an odd text of digits is taken, and nothing is seen")
	}
}

// AND A WRONG PLACE IS REFUSED, by the claims: what does not name the first letter that is none, or gives a byte that is not its two digits', does not compile.
func TestAWrongPlaceOfHexIsRefused(t *testing.T) {
	t.Parallel()
	for _, f := range [][3]string{
		{"if e >= 16 { 2 * h + 1 }", "if e >= 16 { 2 * h }", "the body does not establish its `ensure`"},
		{"d >= 16 -> 2 * h\n", "d >= 16 -> 2 * h + 1\n", "the body does not establish its `ensure`"},
		{"16 * d + e", "16 * e + d", "invariant does not hold at every iteration"},
	} {
		if _, err := nextProgram(t, changedLibrary(t, "hex.oro", f[0], f[1]), hexPlaces, "go"); err == nil || !strings.Contains(err.Error(), f[2]) {
			t.Errorf("%q in place of %q: %v", f[1], f[0], err)
		}
	}
}
