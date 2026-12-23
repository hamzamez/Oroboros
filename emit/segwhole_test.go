package emit

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// NO CLAIM OF A CALL ON A SEGMENT SPEAKS OF THE WHOLE BUFFER, but by its length: of every variant derived on three targets. THE PLANTED FAULT leaves the claims as they were.
func TestAClaimOfAWholeTableIsNotItsSegments(t *testing.T) {
	planted.Beside(t)
	whole := func() (out []string, seen int) {
		for _, name := range []string{"go", "browser", "windows"} {
			tg, err := LoadTargetLayers(name, []string{"../targets"}, []string{"../lib"})
			if err != nil {
				t.Fatal(err)
			}
			for n, p := range tg.Prims.All() {
				for _, a := range p.Names {
					s, ok := strings.CutSuffix(a, "#lo")
					if !ok {
						continue
					}
					seen++
					if givesWhole(p.Where, s) || givesWhole(p.Ensures, s) {
						out = append(out, name+" "+n)
					}
				}
			}
		}
		return out, seen
	}
	if got, seen := whole(); len(got) > 0 || seen < 100 {
		t.Errorf("of %d segments: %v", seen, got)
	}
	if !planted.Due(t) {
		return
	}
	PlantSegmentClaimWhole = true
	got, _ := whole()
	PlantSegmentClaimWhole = false
	if len(got) < 2 {
		t.Errorf("with the claims left as they were, utf8_decode's and string_of_bytes's speak of the whole: %v", got)
	}
}
