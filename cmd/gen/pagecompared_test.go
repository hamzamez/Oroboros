package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A PAGE'S TEXTS ARE COMPARED WITH OURS (ADR 0283): a key, and a state the page names; and two of its sets with nothing in common are refused.
func TestAPagesTextIsComparedWithOurs(t *testing.T) {
	planted.Beside(t)
	const page = "use browser/KeyboardEvent\nuse browser/document\nuse browser/DocumentReadyState\nuse browser/window\nexport fn main() {\n    window.set_onkeydown(fn(e) {\n" +
		"        if KeyboardEvent.key(e) == \"Enter\" || document.readyState() == \"loading\" || document.readyState() == DocumentReadyState.complete() { window.alert(\"yes\") } else { () }\n    })\n}\n"
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": page}); err != nil {
		t.Errorf("a page's key: %v", err)
	}
	const apart = "use browser/document\nuse browser/ShadowRootMode\nuse browser/window\nexport fn main() { if document.readyState() == ShadowRootMode.open() { window.alert(\"yes\") } else { () } }\n"
	const why = "the host's browser.DocumentReadyState and browser.ShadowRootMode, which no value is known to be both of"
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": apart}); err == nil || !strings.Contains(err.Error(), why) {
		t.Errorf("two sets with nothing in common: %v, want %q", err, why)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantTwoHostSetsUnsaid = true
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": apart}); err == nil || !strings.Contains(err.Error(), "does not verify") {
		t.Errorf("planted, two sets with nothing in common: %v, want the verifier's words", err)
	}
	emit.PlantAnyTwoCompared = true
	_, err := surfaceGen(t, "browser", map[string]string{"p.oro": apart})
	eval.PlantTwoHostSetsUnsaid, emit.PlantAnyTwoCompared = false, false
	if err != nil {
		t.Errorf("planted, any two are compared: %v", err)
	}
}
