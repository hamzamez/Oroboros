package build

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// upsertSrc counts a text's words three ways on maps the windows target realizes as tables of slots (ADR 0120): a read
// and the insert after it of one word (each pair one probe, ir/maps.go); a read of the word between another read and
// the insert (the first read not paired, the second is); and a map of integer keys whose value is a pair, its slots
// mapw's, each key's pair read and replaced.
const upsertSrc = "use io\n" +
	"\n" +
	"fn count(src ∈ Array(0..127)) (0..2^40) where len(src) <= 2^20 {\n" +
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
	"fn across(src ∈ Array(0..127)) (0..2^40) where len(src) <= 2^20 {\n" +
	"    n = len(src)\n" +
	"    var m := map(2^20)\n" +
	"    loop i = 0 {\n" +
	"        i < 0 || i >= n || len(m) >= 2^20 -> ()\n" +
	"        src[i] == 32 -> again(i + 1)\n" +
	"        else -> {\n" +
	"            e = loop j = i + 1 { j >= n || src[j] == 32 -> j; else -> again(j + 1) }\n" +
	"            w = ascii(src, i, e - i)\n" +
	"            a = case m[w] { 'some(k) -> k; 'none -> 0 }\n" +
	"            b = case m[w] { 'some(k) -> k % 1000; 'none -> 50 }\n" +
	"            m[w] := (a + b + 1) % 1000003\n" +
	"            again(e)\n" +
	"        }\n" +
	"    }\n" +
	"    ks = keys(m)\n" +
	"    loop k = 0, s = 0 {\n" +
	"        k >= len(ks) -> s * 4096 + len(m)\n" +
	"        else -> again(k + 1, (s + (case m[ks[k]] { 'some(c) -> c; 'none -> 0 })) mod 1000003)\n" +
	"    }\n" +
	"}\n" +
	"\n" +
	"fn pairs(n ∈ 0..5000) (0..2^40) {\n" +
	"    var m := map(2^20)\n" +
	"    loop i = 0 {\n" +
	"        i >= n || len(m) >= 2^20 -> ()\n" +
	"        else -> {\n" +
	"            k = (i * 7919) % 1009\n" +
	"            m[k] := case m[k] { 'some(p) -> { (a, b) = p; (a + 1, (b + i) % 1000) }; 'none -> (1, i % 1000) }\n" +
	"            again(i + 1)\n" +
	"        }\n" +
	"    }\n" +
	"    loop k = 0, s = 0 {\n" +
	"        k >= 1009 -> s * 4096 + len(m)\n" +
	"        else -> again(k + 1, (s + (case m[k] { 'some(p) -> { (a, b) = p; a * 1000 + b }; 'none -> 0 }) * (k + 1)) mod 1000003)\n" +
	"    }\n" +
	"}\n" +
	"\n" +
	"export fn main() {\n" +
	"    src = alloc(array { (if k % 5 == 4 { 32 } else { 97 + (k / 5 * 7 + k % 5 * 3) % 26 }) : k ∈ 0..19999 })\n" +
	"    io.print_int(count(src))\n" +
	"    io.print_int(across(src))\n" +
	"    io.print_int(pairs(5000))\n" +
	"    0\n" +
	"}\n"

// A READ AND THE INSERT AFTER IT OF ONE KEY ARE ONE PROBE (ir/maps.go's upsert): windows answers as Go does, for words
// and for a pair's slots. THE PLANTED FAULTS: a read paired with the insert across a read of the same key between, which
// would see the key the upsert claimed, present with a zero payload: the read between reads the table the upsert
// consumed, which the verifier's W7 refuses (the pairing's condition and linearity say one thing); and no pairing at all, two
// probes again, the answer the same (the fusion is a factoring: it changes no answer).
func TestAReadAndItsInsertAreOneProbe(t *testing.T) {
	planted.Beside(t)
	want, err := runOn(t, upsertSrc, "go")
	if err != nil {
		t.Fatal(err)
	}
	got, err := runOn(t, upsertSrc, "windows")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("windows printed %q, Go %q", got, want)
	}
	if planted.Due(t) {
		ir.PlantUpsertAcross = true
		got, err = runOnMayFail(t, upsertSrc, "windows")
		ir.PlantUpsertAcross = false
		if err == nil || !strings.Contains(err.Error(), "W7") {
			t.Errorf("a read paired across a read of its key: want W7's refusal, got %q, %v", got, err)
		}
		// and W7's is the refusal: with growth, now its term's function (storagecall-2026-12-07), not consuming its table, the
		// same program compiles and answers wrongly
		ir.PlantUpsertAcross, ir.PlantGrowNotConsumed = true, true
		got, err = runOnMayFail(t, upsertSrc, "windows")
		ir.PlantUpsertAcross, ir.PlantGrowNotConsumed = false, false
		if err != nil || got == want {
			t.Errorf("paired across a read, growth not consuming: want a wrong answer W7 no longer refuses, got %q, %v", got, err)
		}
		ir.PlantUpsertNone = true
		got, err = runOn(t, upsertSrc, "windows")
		ir.PlantUpsertNone = false
		if err != nil || got != want {
			t.Errorf("with no pairing: windows printed %q, %v; want %q", got, err, want)
		}
	}
}
