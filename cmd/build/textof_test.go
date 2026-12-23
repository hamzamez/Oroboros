package build

import "testing"

// A TEXT OF A PART OF A BUFFER IS THAT PART'S BYTES AS THEY WERE (byhour-2026-12-20): Go's string is a value, so `string(b[lo:hi])` is a copy of them and the buffer is the program's still. A text printed after its buffer was written again says what it was made of. What is written
// and claimed of one is cmd/gen's TestATextOfAPartIsOfThePart.
func TestATextIsOfWhatItsBufferHeld(t *testing.T) {
	t.Parallel()
	const src = `use go
use go/fmt
use go/encoding/hex
use go/os as gos
export fn main() {
    var b := array { 97 : _ ∈ 0..9 }
    n = if len(gos.Args()) == 1 { 1 } else { 2 }
    s = go.string_of_bytes(b)
    p = go.string_of_bytes(b[2:n + 3])
    h = hex.EncodeToString(b[0:n])
    b[1] := 98
    b[0] := 99
    q = go.string_of_bytes(b[0:3])
    loop i = 0 { i >= 3 -> (); else -> { w = go.string_of_bytes(b[i:i + 2]); b[i + 1] := 120; fmt.Println(w); again(i + 1) } }
    fmt.Println(s, p, h, q, go.string_of_bytes(b))
}
`
	if got, err := runOnMayFail(t, src, "go"); err != nil || got != "cb xa xa aaaaaaaaaa aa 61 cba cxxxaaaaaa" {
		t.Errorf("%q, %v", got, err)
	}
}
