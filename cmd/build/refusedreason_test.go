package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A BUILD IS REFUSED FOR ITS REASON (the book's finding 349). A refused windows program is compiled again on the tables of the first time, where the entry is a definition, `#run`; and the question whether a table's
// element is a value opened its λ at that name. So every program with a constant table of pairs was refused for that table, whatever was wrong with it. Beside it the same program with nothing wrong.
func TestABuildIsRefusedForItsReason(t *testing.T) {
	planted.Beside(t)
	src := func(step string) string {
		return "use io\nmenu = array { (1, \"One\"), (2, \"Two\") }\nexport fn main() {\n    n = loop i = 0 { i >= len(menu) -> i; else -> { (id, s) = menu[i]; io.print(s); io.print_int(id); again(i + 1) } }\n    io.print_int(" + step + ")\n}\n"
	}
	if out, err := runOnMayFail(t, src("n + 1"), "windows"); err != nil {
		t.Fatalf("nothing is wrong with it: %q, %v", out, err)
	}
	const wrong = "is a computation, not a value"
	refused := func() string {
		_, err := runOnMayFail(t, src("n / (n - 2)"), "windows")
		if err == nil {
			t.Fatal("a division by zero: want it refused")
		}
		return err.Error()
	}
	if msg := refused(); strings.Contains(msg, wrong) || !strings.Contains(msg, "line 5") {
		t.Errorf("want the division's refusal, got %s", msg)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantOpenedIsTheEntry = true
	defer func() { core.PlantOpenedIsTheEntry = false }()
	if msg := refused(); !strings.Contains(msg, wrong) {
		t.Errorf("core.PlantOpenedIsTheEntry: %s, so this test cannot see it", msg)
	}
}
