package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// growSrc fills two maps of capacity 2^20 far past the 16 slots a map starts with: 3,001 integer keys, and the distinct
// four-letter words of a text, keyed by strings, then reads every key back.
const growSrc = "use io\n" +
	"\n" +
	"fn ints(n ∈ 0..5000) (0..2^40) {\n" +
	"    var m := map(2^20)\n" +
	"    loop i = 0 {\n" +
	"        i >= n || len(m) >= 2^20 -> ()\n" +
	"        else -> { m[(i * 7919) % 3001] := (case m[(i * 7919) % 3001] { 'some(k) -> k; 'none -> 0 }) + i; again(i + 1) }\n" +
	"    }\n" +
	"    loop k = 0, s = 0 {\n" +
	"        k >= 3001 -> s * 4096 + len(m)\n" +
	"        else -> again(k + 1, (s + (case m[k] { 'some(v) -> v; 'none -> 0 }) * (k + 1)) mod 1000003)\n" +
	"    }\n" +
	"}\n" +
	"\n" +
	"fn words(src ∈ Array(0..127)) (0..2^40) where len(src) <= 2^20 {\n" +
	"    n = len(src)\n" +
	"    var m := map(2^20)\n" +
	"    loop i = 0 {\n" +
	"        i < 0 || i >= n || len(m) >= 2^20 -> ()\n" +
	"        src[i] == 32 -> again(i + 1)\n" +
	"        else -> {\n" +
	"            e = loop j = i + 1 { j >= n || src[j] == 32 -> j; else -> again(j + 1) }\n" +
	"            w = ascii(src, i, e - i)\n" +
	"            m[w] := (case m[w] { 'some(k) -> k; 'none -> 0 }) + 1\n" +
	"            again(e)\n" +
	"        }\n" +
	"    }\n" +
	"    ks = keys(m)\n" +
	"    loop k = 0, s = 0 {\n" +
	"        k >= len(ks) -> s * 4096 + len(m)\n" +
	"        else -> again(k + 1, (s + (case m[ks[k]] { 'some(c) -> c * c; 'none -> 0 })) mod 1000003)\n" +
	"    }\n" +
	"}\n" +
	"\n" +
	"export fn main() {\n" +
	"    src = alloc(array { (if k % 5 == 4 { 32 } else { 97 + (k / 5 * 7 + k % 5 * 3) % 26 }) : k ∈ 0..19999 })\n" +
	"    io.print_int(ints(5000))\n" +
	"    io.print_int(words(src))\n" +
	"    0\n" +
	"}\n"

// A MAP'S TABLE GROWS WITH ITS CONTENTS (ADR 0215): windows answers as Go does, each map grown from 16 slots by doubling.
// THE PLANTED FAULTS: an insert with no growth, the table keeping its 16 slots, a full table keeping the map (ADR 0121's
// arm the capacity's claim had made unreachable), and the answers change; and the block yielding the grown table outlined
// as a function, whose frozen result the claim then stores into, refused by W7.
func TestAMapsTableGrowsWithItsContents(t *testing.T) {
	want, err := runOn(t, growSrc, "go")
	if err != nil {
		t.Fatal(err)
	}
	got, err := runOn(t, growSrc, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("windows printed %q, Go %q", got, want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantMapGrowNone = true
	got, err = runOn(t, growSrc, "windows")
	ir.PlantMapGrowNone = false
	if err == nil && got == want {
		t.Errorf("with no growth: windows still printed %q", got)
	}
	// a block yielding the grown table outlined: its caller then stores into a frozen table, which W7 refuses. The growth is
	// a block only where its term is inlined, which storagecall-2026-12-07 does no longer, so the rule is witnessed there
	ir.PlantBufferOutlined, ir.PlantStorageInlined = true, true
	_, err = runOn(t, growSrc, "windows")
	ir.PlantBufferOutlined, ir.PlantStorageInlined = false, false
	if err == nil || !strings.Contains(err.Error(), "W7") {
		t.Errorf("a live buffer outlined: want W7's refusal, got %v", err)
	}
}
