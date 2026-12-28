package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A STRUCT'S SIZE IS ITS LAYOUT'S ON THE TRIPLE (ADR 0200): NMHDR is 24 bytes on x86_64 and 12 on i686, by one
// declaration, `size(n)`. Planted, a byte more.
func TestAStructsSizeIsItsLayouts(t *testing.T) {
	text := func(tg string) string {
		t.Helper()
		p := filepath.Join(t.TempDir(), "p.ll")
		if err := run("../../targets", "../../examples/native/listview-win.oro", tg, p, "", "../../lib", false, ""); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for tg, n := range map[string]string{"windows": "i64 24)", "windows32": "i32 12)"} {
		has := func(s string) bool {
			for _, l := range strings.Split(s, "\n") {
				if strings.Contains(l, "@RtlMoveMemory(") && strings.HasSuffix(strings.TrimSpace(l), n) {
					return true
				}
			}
			return false
		}
		if !has(text(tg)) {
			t.Errorf("%s: no RtlMoveMemory of %s", tg, n)
		}
		if !planted.Due(t) {
			continue
		}
		emit.PlantSizeWrong = true
		s := text(tg)
		emit.PlantSizeWrong = false
		if has(s) {
			t.Errorf("%s: with a size a byte long, %s is still there, so the witness cannot fail", tg, n)
		}
	}
}
