package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT COMES LATER IS A MESSAGE (ADR 0270): a function that gives itself to the host, to be called again, is refused as any that names itself is, and the refusal shows the loop that does it.
func TestAFrameLoopIsShown(t *testing.T) {
	planted.Beside(t)
	const shown = "If %s is to call it later, what comes later is a message"
	ask := func(src string) string {
		_, err := surfaceGen(t, "browser", map[string]string{"p.oro": "use browser/window\n" + src})
		return errText(err)
	}
	top := "fn tick(t ∈ F64) () { ignore(window.requestAnimationFrame(tick)) }\nexport fn main() () { ignore(window.requestAnimationFrame(tick)) }\n"
	for _, c := range []struct{ what, src, by string }{
		{"a definition", top, "`browser/window`.requestAnimationFrame"},
		{"a block's", "export fn main() () {\n    fn tick(t) { ignore(window.requestAnimationFrame(tick)) }\n    ignore(window.requestAnimationFrame(tick))\n}\n", "window.requestAnimationFrame"},
		{"one that calls itself from what is given", "fn tick(n ∈ 0..100) () { if n > 0 { ignore(window.setTimeout(fn() { tick(n - 1) }, 16)) } else { () } }\nexport fn main() () { tick(100) }\n", "`browser/window`.setTimeout"},
		{"and no other", "fn tick(n) { if n > 0 { tick(n - 1) } else { 0 } }\nexport fn main() () { ignore(tick(3)) }\n", ""},
	} {
		got := ask(c.src)
		if !strings.Contains(got, "is recursive") {
			t.Errorf("%s: %s", c.what, got)
		}
		if c.by == "" && strings.Contains(got, "call it later") || c.by != "" && !strings.Contains(got, strings.Replace(shown, "%s", c.by, 1)) {
			t.Errorf("%s: want the loop by %q, and it says %s", c.what, c.by, got)
		}
	}
	// what it shows compiles
	if got := ask("export fn main() () receive F64 {\n    here = self\n    loop { ignore(window.requestAnimationFrame(fn(t) { send(here, t) })); receive { t -> if t < 5000 { again() } else { () } } }\n}\n"); got != "no refusal" {
		t.Errorf("the loop that is shown: %s", got)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantLaterUnsaid = true
	defer func() { core.PlantLaterUnsaid = false }()
	if strings.Contains(ask(top), "call it later") {
		t.Error("PlantLaterUnsaid: it is shown all the same")
	}
}
