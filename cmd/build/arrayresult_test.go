package main

import (
	"strings"
	"testing"

	"oroboros/ir/golang"
)

// AN ARRAY RESULT IS SLICED WHERE BOUND (fixedtable-research.md; hamza, 2026-12-09: "research note then build"): a Go
// function returning `[32]byte` is a table of a fixed length, its template the slice of the call, `sha256.Sum256(${data})[:]`,
// and the printer receives the call into a variable before slicing, since Go slices only an addressable array; no closure. The
// digest of "abc" is 32 bytes, the first 0xba. An array parameter is the template's conversion, `[32]uint8(t)`, its length a
// `where` the call owes: ChaCha8 from the seed 0..31 prints what Go's own program prints, and a seed of 31 bytes is refused.
// THE PLANTED FAULT prints the slice of the call as written, which Go refuses.
func TestAnArrayResultIsSlicedWhereBound(t *testing.T) {
	const src = "use go/crypto/sha256\nuse go/fmt\n\nexport fn main() {\n    d = sha256.Sum256(utf8_encode(\"abc\"))\n    fmt.Println(len(d), d[0])\n}\n"
	gen, err := genGo(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(gen, "func(a [") || !strings.Contains(gen, "h := sha256.Sum256(") {
		t.Errorf("want the call bound and sliced, no closure:\n%s", gen)
	}
	if out, err := runOn(t, src, "go"); err != nil || strings.TrimSpace(out) != "32 186" {
		t.Errorf("want 32 186, got %q, %v", out, err)
	}
	const seeded = "use go/math/rand/v2 as rand\nuse go/math/rand/v2/ChaCha8 as cc\nuse go/math/rand/v2/Rand as rr\nuse go/fmt\n\n" +
		"export fn main() {\n    seed = array { k : k ∈ 0..31 }\n    c = rand.NewChaCha8(seed)\n    r = rand.New(c)\n" +
		"    fmt.Println(cc.Uint64(c), rr.IntN(r, 100))\n}\n"
	if out, err := runOn(t, seeded, "go"); err != nil || strings.TrimSpace(out) != "12537355132343524571 60" {
		t.Errorf("ChaCha8 from the seed 0..31: want Go's 12537355132343524571 60, got %q, %v", out, err)
	}
	short := strings.Replace(seeded, "0..31", "0..30", 1)
	if _, err := genGo(t, short); err == nil || !strings.Contains(err.Error(), "len(seed) == 32") {
		t.Errorf("a seed of 31 bytes should be refused for its length, got %v", err)
	}
	golang.PlantArraySliceUnbound = true
	defer func() { golang.PlantArraySliceUnbound = false }()
	if out, err := runOn(t, src, "go"); err == nil {
		t.Errorf("with the slice of the call unbound Go should refuse the program, and it printed %q", out)
	}
}
