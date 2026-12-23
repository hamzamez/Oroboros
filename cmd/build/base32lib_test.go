package build

import (
	"encoding/base32"
	"fmt"
	"strings"
	"testing"
)

// lib/base32 IS GO'S ENCODING ON EVERY TARGET (storechain-2026-12-21): the language's maps of groups, their claims proven, encode
// thirteen tables of lengths 0 to 12, every class mod 5 twice, as Go's encoding/base32 does by both alphabets, and decode each back.
func TestBase32IsGosOnEveryTarget(t *testing.T) {
	t.Parallel()
	const src = `use io
use base32

fn text(t ∈ Array(0..255)) (String) { loop i = 0, s = "" { i >= len(t) -> s; else -> again(i + 1, s ++ string_of(t[i])) } }
fn same(a ∈ Array(0..255), b ∈ Array(0..255)) (Bool) { len(a) == len(b) && loop i = 0 { i >= len(a) -> true; a[i] != b[i] -> false; else -> again(i + 1) } }

export fn main() () {
    loop n = 0 {
        n > 12 -> ()
        else -> {
            x = alloc(array { (37 * i + 11 * n + 5) % 256 : i ∈ 0..n - 1 })
            y = base32.encode(x)
            h = base32.encode_hex(x)
            back = case base32.decode(y) { 'some(b) -> same(b, x); 'none -> false }
            backh = case base32.decode_hex(h) { 'some(b) -> same(b, x); 'none -> false }
            ignore(io.print_line(text(y) ++ " " ++ text(h) ++ " " ++ (if back && backh { "back" } else { "WRONG" })))
            again(n + 1)
        }
    }
}
`
	var want strings.Builder
	for n := 0; n <= 12; n++ {
		x := make([]byte, n)
		for i := range x {
			x[i] = byte((37*i + 11*n + 5) % 256)
		}
		fmt.Fprintf(&want, "%s %s back ", base32.StdEncoding.EncodeToString(x), base32.HexEncoding.EncodeToString(x))
	}
	for _, target := range []string{"go", "windows", "browser"} {
		got, err := runOnMayFail(t, src, target)
		if err != nil || got != strings.TrimSpace(want.String()) {
			t.Errorf("%s: %q, %v; want %q", target, got, err, strings.TrimSpace(want.String()))
		}
	}
}
