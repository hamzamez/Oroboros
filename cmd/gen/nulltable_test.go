package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE A HOST MAY ANSWER ABSENT IS TAKEN APART, `Option(Array(0..255))`: its absence is tested as the table it may be. JavaScript's null is one test for every set, and it was asked at Any, whose kind a table is not.
func TestATableThatMayBeAbsentIsTakenApart(t *testing.T) {
	planted.Beside(t)
	const src = "use browser\nuse browser/ImageData as id\nexport fn f(p ∈ browser.ImageData) (Int) {\n    case browser.bytes(id.data(p)) { 'some(b) -> if len(b) > 3 { b[3] } else { 0 }; 'none -> 0 - 1 }\n}\n"
	out, err := surfaceGen(t, "browser", map[string]string{"p.oro": src})
	if err != nil || !strings.Contains(out, "=== null") {
		t.Fatalf("%v\n%s", err, out)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantNullTableUnread = true
	defer func() { emit.PlantNullTableUnread = false }()
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "is a table, but Any is required here") {
		t.Errorf("planted: %v", err)
	}
}
