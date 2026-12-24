package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// AN OBJECT'S FIELDS ARE THE VALUES AS THEY ARE HELD WHERE IT IS WRITTEN: tables a loop had filled were fields by the names they had before the loop's variables were theirs, and the methods read names no
// field had, which Go refuses (examples/lines/merge.oro's heap, entrykind-2026-12-24).
func TestAnObjectOverALoopsResult(t *testing.T) {
	planted.Beside(t)
	src, err := os.ReadFile("../../examples/lines/merge.oro")
	if err != nil {
		t.Fatal(err)
	}
	less := func() string {
		text, err := surfaceGen(t, "go", map[string]string{"p.oro": string(src)})
		if err != nil {
			t.Fatal(err)
		}
		_, rest, _ := strings.Cut(text, ") Less(")
		body, _, _ := strings.Cut(rest, "\n}")
		return body
	}
	if got := less(); !strings.Contains(got, "Compare(o.") {
		t.Errorf("Less does not read its object's fields:\n%s", got)
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantFieldsAsFound = true
	got := less()
	golang.PlantFieldsAsFound = false
	if !strings.Contains(got, "Compare(v") {
		t.Errorf("planted, the fields as they were found: Less reads fields all the same:\n%s", got)
	}
}
