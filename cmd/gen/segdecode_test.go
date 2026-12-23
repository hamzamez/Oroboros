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
