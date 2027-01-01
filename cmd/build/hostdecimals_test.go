package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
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

// AND WHAT A HOST ANSWERS IN ONE IS A DOUBLE OF THAT SET (raylib's wall 64), whether the set has a name or is written where it stands. Written there it was refused by a name nobody wrote, and named it was compared as no double: with 0 the compiler's own
// text did not verify, and with 0.5 a product past the word was asked.
func TestAHostsAnswerIsInItsSetOfDecimals(t *testing.T) {
	ask := func(x string) error {
		const share = "set { a ∈ F64 : 0 <= a && a <= 1 }"
		return genWith(t, "provides go hx {\n    pub set Share = "+share+"\n    pub fn here() (a ∈ "+share+") pure { host expr \"math.Abs(0.25)\" import \"math\" }\n"+
			"    pub fn named() (a ∈ Share) pure { host expr \"math.Abs(0.25)\" import \"math\" }\n    pub fn any() (a ∈ F64) pure { host expr \"math.Abs(0.25)\" import \"math\" }\n}\n",
			"use hx\nuse io\nfn takes(x ∈ hx.Share) (Int) { if x > 0.5 { 1 } else { 2 } }\nexport fn main() { io.print_int("+x+") }\n")
	}
	for _, x := range []string{"if hx.here() > 0.5 { 1 } else { 2 }", "if hx.named() > 0 { 1 } else { 2 }", "if hx.named() > 0.5 { 1 } else { 2 }", "takes(hx.named())", "takes(hx.here())"} {
		if err := ask(x); err != nil {
			t.Errorf("%s: %v", x, err)
		}
	}
	if err := ask("takes(hx.any())"); err == nil || !strings.Contains(err.Error(), "not proven") {
		t.Errorf("an F64 given where a share is taken is to be refused, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantResultsSetUnread = true
	err := ask("takes(hx.here())")
	emit.PlantResultsSetUnread = false
	if err == nil || !strings.Contains(err.Error(), "neither declares") {
		t.Errorf("with a result's own set unread it is to be refused as a name, got %v", err)
	}
	ir.PlantHostsNumbersPlain = true
	err = ask("if hx.named() > 0 { 1 } else { 2 }")
	ir.PlantHostsNumbersPlain = false
	if err == nil {
		t.Error("with a host's answer taken for no double of its set nothing is refused")
	}
}

// A HOST THAT IS NEARLY RIGHT SAYS HOW NEARLY (raylib's wall 23): a quotient within a share of the true one is a function of the host's with two ends, and what is known of it where it is used is those. It needs no word of its own, and `round(F, a ÷ b)` stays the one number.
func TestAHostMaySayHowNearItIs(t *testing.T) {
	ask := func(most, part string) error {
		return genWith(t, "provides go hx {\n    pub fn over(a ∈ F64, b ∈ F64) (r ∈ F64) pure where 0 <= a && 1 <= b ensure (a ÷ b) * (1 - "+part+") <= r && r <= (a ÷ b) * (1 + "+part+") { host expr \"${a} / ${b}\" }\n}\n",
			"use hx\nuse io\nuse os\nset Few = set { x ∈ F64 : 0 <= x && x <= "+most+" }\nfn part(n ∈ 0..100, d ∈ 1..9) (Few) { hx.over(round(F64, n), round(F64, d)) }\n"+
				"export fn main() { n = len(os.Args()) % 9; io.print_int(if part(n, n + 1) >= 0 { 1 } else { 2 }) }\n")
	}
	for _, part := range []string{"1 ÷ 2^21", "2^-21"} { // one number, two ways to write it (ADR 0332)
		if err := ask("100.0001", part); err != nil {
			t.Errorf("a quotient within %s of one of 100 or less: %v", part, err)
		}
		if err := ask("100", part); err == nil || !strings.Contains(err.Error(), "not proven") {
			t.Errorf("it may be past 100 by a last digit, and is to be refused: %v", err)
		}
	}
	if !planted.Due(t) {
		return
	}
	defer func() { core.PlantNegativePowerUnread = false }()
	core.PlantNegativePowerUnread = true
	if ask("100.0001", "2^-21") == nil {
		t.Error("PlantNegativePowerUnread: the promise is read all the same")
	}
}
