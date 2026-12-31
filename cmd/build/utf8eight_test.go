package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// WHETHER BYTES ARE A TEXT IS ASKED EIGHT AT A TIME WHILE THEY ARE ASCII (textcheck-2026-12-31): Table 3-7's automaton takes its first state to itself on a byte below 128, so on eight of them, and the beginning of a table is passed over so. Windows' answers are Go's utf8.Valid, on tables of every length to 40
// whose bytes are ASCII but at one or two places. THE PLANTED FAULTS, in the target's file: the eighth byte's bit not asked, which takes wrong bytes for a text, and the length not asked first, which is refused where it is written.
func TestATextIsAskedEightBytesAtATime(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use time

export fn main() {
    k = time.unix() mod 1
    (s, valid) = loop i = 0, x = 7, s = 0, valid = 0 {
        i < 200000 -> {
            x = (x * 48271 + 11) mod 2147483647
            y = (x * 48271 + 11) mod 2147483647
            n = x mod 41
            p = y mod 41
            q = y / 41 mod 41
            v = 128 + y / 1681 mod 128
            w = 128 + y / 215168 mod 128
            b = array { if j == p { v } else if j == q && x mod 3 > 0 { w } else if j == p + 1 && x mod 3 == 0 { 128 + w mod 64 } else { 32 + (j + k) mod 90 } : j ∈ 0..n - 1 }
            r = if utf8_valid(b) { 1 } else { 0 }
            again(i + 1, y, (s * 3 + r) mod 1000003, valid + r)
        }
        else -> (s, valid)
    }
    io.print_int(valid)
    io.print(" ")
    io.print_int(s)
}
`
	go_, err := runOn(t, src, "go")
	if err != nil || go_ == "" {
		t.Fatalf("go: %v %s", err, go_)
	}
	for _, target := range []string{"windows", "windows32"} {
		if out, err := runOn(t, src, target); err != nil || out != go_ {
			t.Errorf("%s: %v %q, and Go %q", target, err, out, go_)
		}
	}
	if !planted.Due(t) {
		return
	}
	if out := ranWith(t, changedTargets(t, "../llvm/lang", "-9187201950435737472", "36170086419038336"), src); out == go_ {
		t.Errorf("with the eighth byte's bit not asked: %q, which is right", out)
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(changedTargets(t, "../llvm/lang", "i + 8 <= len(b) && eight_below", "eight_below"), p, "windows", filepath.Join(dir, "p.exe"), "../../lib", false, false, ""); err == nil || !strings.Contains(err.Error(), "eight_below") {
		t.Errorf("with the length not asked first: %v", err)
	}
}
