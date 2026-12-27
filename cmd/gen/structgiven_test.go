package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A STRUCT IS NOT GIVEN: `ensure image ↦ _` of a C struct answered by value was taken and kept by nobody, so a program that never gives its image back was accepted, and the one that does refused (the raylib binding's wall 19).
// The claim is refused where it is made, and of a number too.
func TestAStructIsNotGiven(t *testing.T) {
	held := func(result, claim string) map[string]string {
		return map[string]string{"pic/windows.oro": `provides windows pic {
    pub set Word = -2^31..2^31-1
    pub set Image = record { data ∈ Word, width ∈ Word, height ∈ Word }
    repr Image c(data, width, height)
    pub fn make(w ∈ Word) (image ∈ ` + result + `) ` + claim + ` { host expr call MakeImage(w) lib "pic" }
}
`, "p.oro": "use pic\nexport fn main() () { ignore(pic.make(3)) }\n"}
	}
	refused := func(result, claim, want string) {
		t.Helper()
		if _, err := surfaceGen(t, "windows", held(result, claim)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s %s: want it refused, %q, got %v", result, claim, want, err)
		}
	}
	refused("Image", "ensure image ↦ _", "say it of the part that names the thing, `ensure r.id ↦ _`")
	refused("Word", "ensure image ↦ _", "a value and no memory")
	if _, err := surfaceGen(t, "windows", held("Image", "")); err != nil {
		t.Errorf("with nothing claimed: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	planting(t, []*bool{&emit.PlantGivenOfAStruct}, func() {
		if _, err := surfaceGen(t, "windows", held("Image", "ensure image ↦ _")); err != nil {
			t.Errorf("with the claim taken and kept by nobody the program is accepted, as it was; got %v: the case cannot fail", err)
		}
	})
}
