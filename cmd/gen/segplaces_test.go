package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A HANDLE GIVEN BY A CALL AT A SEGMENT IS OWED ITS END, as it is of the call at the table: `ensure (r == 0 ⇒ q ↦ _)` is of the cell the queue is left in, which is two places further on where the name is b[2:8] (emit/places.go).
func TestWhatASegmentsCallGivesIsOwed(t *testing.T) {
	planted.Beside(t)
	program := func(name, end string) string {
		return `use windows/http
use windows/winnt
fn queue(b ∈ Array(0..255)) where len(b) == 8 && b[7] == 0 && b[6] == 0 {
    (q, r) = http.HttpCreateRequestQueue(record { HttpApiMajorVersion : 2, HttpApiMinorVersion : 0 }, ` + name + `, 'none, 0)
    ` + end + `
}
export fn main() { queue(array { 0 : _ ∈ 0..7 }) }
`
	}
	const closed = "case q { 'some(h) -> ignore(http.HttpCloseRequestQueue(h)); 'none -> () }"
	owed := func(name string) {
		t.Helper()
		if _, err := genWin(t, program(name, "()")); err == nil || !strings.Contains(err.Error(), "HttpCloseRequestQueue") {
			t.Errorf("a queue named %s that nothing closes: want it refused, naming what closes it; got %v", name, err)
		}
	}
	owed("b")
	owed("b[2:8]")
	if _, err := genWin(t, program("b[2:8]", closed)); err != nil {
		t.Errorf("a queue at a segment, closed: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantPlacesUnmoved = true
	defer func() { emit.PlantPlacesUnmoved = false }()
	if _, err := genWin(t, program("b[2:8]", "()")); err != nil {
		t.Errorf("PlantPlacesUnmoved: the queue that nothing closes is refused all the same, so this test cannot see it: %v", err)
	}
}
