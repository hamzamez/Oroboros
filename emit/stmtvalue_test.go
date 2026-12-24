package emit

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A STATEMENT'S VALUE IS WHAT IT WAS GIVEN, so a `host stmt` whose header promises another is refused where it is declared: Set.delete as one, answering a Bool, printed the set.
// THE PLANTED FAULT: PlantStatementAnswersAnything.
func TestAStatementAnswersWhatItWasGiven(t *testing.T) {
	planted.Beside(t)
	const set = "set Set = host \"Set\"\n"
	wrong := set + "fn drop(s ∈ Set, v ∈ Int) (Bool) { host stmt \"${s}.delete(${v})\" }\n"
	for _, c := range []struct{ what, src, want string }{
		{"another than its argument", wrong, "drop is a `host stmt` and answers Bool"},
		{"with no argument", "fn quit() (Bool) { host stmt \"quit()\" }\n", "quit is a `host stmt` and answers Bool"},
		{"the argument", set + "fn drop(s ∈ Set, v ∈ Int) (Set) { host stmt \"${s}.delete(${v})\" }\n", ""},
		{"nothing", set + "fn drop(s ∈ Set, v ∈ Int) () { host stmt \"${s}.delete(${v})\" }\n", ""},
		{"nothing said of it", set + "fn drop(s ∈ Set, v ∈ Int) (Any) { host stmt \"${s}.delete(${v})\" }\n", ""},
		{"it never returns", "fn quit() (∅) { host stmt \"quit()\" }\n", ""},
		{"a call that answers it", set + "fn drop(s ∈ Set, v ∈ Int) (Bool) { host expr \"${s}.delete(${v})\" }\n", ""},
	} {
		_, err := loadOne(t, c.src)
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: want %q, got %v", c.what, c.want, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantStatementAnswersAnything = true
	defer func() { PlantStatementAnswersAnything = false }()
	if _, err := loadOne(t, wrong); err != nil {
		t.Errorf("planted, it was still refused: %v", err)
	}
}
