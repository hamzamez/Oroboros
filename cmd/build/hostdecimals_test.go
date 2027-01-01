package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A HOST'S PARAMETER IN A SET OF DECIMALS IS A CLAIM OF EACH CALL (raylib's wall 63), as the same set is at a function of the program's own and as `where 0 <= x` is at the host's. Nobody asked it: a root was taken of −6, and what came was no number, in a
// value said to be one.
func TestAHostsSetOfDecimalsIsAsked(t *testing.T) {
	ask := func(set, x string) error {
		return genWith(t, "provides go hx {\n    pub set Root = set { x ∈ F64 : 0 <= x }\n    pub fn root(x ∈ "+set+") (r ∈ F64) pure { host expr \"math.Sqrt(${x})\" import \"math\" }\n}\n",
			"use hx\nuse io\nuse os\nexport fn main() { n = len(os.Args()) % 51; io.print_int(if hx.root("+x+") >= 0 { 1 } else { 2 }) }\n")
	}
	const open, closed = "set { x ∈ F64 : 0 <= x }", "set { x ∈ F64 : 0 <= x && x <= 50 }"
	right := []struct{ set, x string }{{open, "round(F64, n)"}, {open, "n"}, {open, "2.5"}, {"Root", "round(F64, n ÷ 7)"}, {closed, "round(F64, n)"}, {"F64", "round(F64, 0 - 5 - n)"}}
	wrong := []struct{ set, x, why string }{
		{open, "round(F64, 0 - 5 - n)", "not proven"}, {"Root", "round(F64, 0 - 5 - n)", "not proven"}, {open, "0 - n - 1", ""},
		{open, "0 - 2", "is declared in set { x ∈ F64 : 0.0 <= x }, and"}, {open, "0 - 0.5", "is not in it"}, {closed, "round(F64, n + 1)", "not proven"},
	}
	for _, c := range right {
		if err := ask(c.set, c.x); err != nil {
			t.Errorf("%s given to a host's %s: %v", c.x, c.set, err)
		}
	}
	for _, c := range wrong {
		err := ask(c.set, c.x)
		if err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s given to a host's %s is to be refused with %q, got %v", c.x, c.set, c.why, err)
		} else if strings.Contains(err.Error(), "17976931348623157") {
			t.Errorf("an end nobody wrote is said: %v", err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantHostsNumbersUnasked = true
	err := ask(open, "round(F64, 0 - 5 - n)")
	eval.PlantHostsNumbersUnasked = false
	if err != nil {
		t.Errorf("with the set unasked a root of a number below 0 is to be taken, got %v", err)
	}
	core.PlantFormatsEndsSaid = true
	err = ask(open, "0 - 2")
	core.PlantFormatsEndsSaid = false
	if err == nil || !strings.Contains(err.Error(), "17976931348623157") {
		t.Errorf("with each end said the format's own is to be, got %v", err)
	}
}
