package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A SEGMENT OF UTF-8 IS NOT UTF-8: b[0:2] of aé ends in the first byte of an é, and was decoded, b being valid (segwhole-2026-12-22).
func TestASegmentOfTextIsNotText(t *testing.T) {
	planted.Beside(t)
	const src = "use go\nexport fn f(s ∈ String) (String) {\n    b = go.utf8_encode(s)\n    if len(b) >= 2 { go.utf8_decode(b[0:2]) } else { go.utf8_decode(b) }\n}\n"
	if _, err := genGo(t, src); err == nil || !strings.Contains(err.Error(), "utf8_decode requires utf8_valid(b), which does not follow here") {
		t.Errorf("a segment decoded: %v", err)
	}
	if _, err := genGo(t, strings.Replace(src, "b[0:2]", "b", 1)); err != nil {
		t.Errorf("all of it: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantSegmentClaimWhole = true
	_, err := genGo(t, src)
	emit.PlantSegmentClaimWhole = false
	if err != nil {
		t.Errorf("with the claim left the whole buffer's, a segment is decoded, as it was: %v", err)
	}
}

// A LIVE BUFFER ASKED WHETHER IT IS UTF-8 IS THE PROGRAM'S STILL, on every target (winthree-2026-12-24): windows decides it by a term of its own, and the buffer was handed on to it.
func TestABufferAskedIfItIsTextIsKept(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nexport fn main() {\n    var line := array { 63 : _ ∈ 0..7 }\n    line[0] := 64\n    if utf8_valid(line) { io.print_int(line[0]) } else { io.print_int(0) }\n}\n"
	for _, target := range []string{"windows", "go", "browser"} {
		if _, err := surfaceGen(t, target, map[string]string{"p.oro": src}); err != nil {
			t.Errorf("%s: %v", target, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantObserverFault = true
	_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
	emit.PlantObserverFault = false
	if err == nil || !strings.Contains(err.Error(), "handed on, to utf8_valid") {
		t.Errorf("planted, the observer taken away: %v", err)
	}
}
