package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// GO'S STRING COMES INTO OURS BY ONE FUNCTION OF THE PROGRAM'S, written once whoever calls it, in this library and another; and its length is Go's, the bytes, asked of the string itself. Until 2026-12-24 the function was
// written at each call, 900 characters, and `go.len` of a text was refused as the language's length.
func TestGosLengthOfAText(t *testing.T) {
	planted.Beside(t)
	const src = `use go
use go/strconv
use go/strings
use io
fn both(s ∈ go.bytestring) (String) { go.text(s) ++ go.text(strings.Repeat(s, 2)) }
export fn main() {
    s = go.string_of_bytes(array { 104, 255, 230, 151, 97, 105 })
    io.print_line(both(s) ++ strconv.Itoa(go.len(s)) ++ strconv.Itoa(go.len(go.text(s))) ++ strconv.Itoa(go.len("\u{E9}")))
}
`
	const want = "h��aih��aih��ai692"
	if got, err := runOn(t, src, "go"); err != nil || got != want {
		t.Errorf("want %q, got %q, %v", want, got, err)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantHostLengthOfATable = true
	defer func() { eval.PlantHostLengthOfATable = false }()
	if _, err := runOnMayFail(t, src, "go"); err == nil {
		t.Error("planted, a text has the language's length, and the witness cannot fail")
	}
}
