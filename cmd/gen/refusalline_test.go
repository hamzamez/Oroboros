package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
	"github.com/hamzamez/oroboros/eval"
)

// A REFUSAL SAYS ITS LINE (set-aside-2026-12-10 §2, hamza 2026-12-11: "I will let the algebra decide"): the line is an
// attribute of the annotated algebra, set on each tree node by the reader, carried by D onto the node's term, copied by
// resolution, read by syn into the evaluator's node, and said by a refusal raised there. `winuser.code`, a spec, computed on
// line 5 is refused at line 5, not at main's line 3. Planted: each link of the chain dropped in turn, and the line is lost.
func TestARefusalSaysItsLine(t *testing.T) {
	const src = "use windows/winuser\nuse win/print\n\nexport fn main() {\n    print.print_int(winuser.code(1, 2, 3))\n}\n"
	refused := func() string {
		_, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
		if err == nil {
			t.Fatal("a spec computed: want it refused")
		}
		return err.Error()
	}
	if msg := refused(); !strings.Contains(msg, "main, line 5: ") || !strings.Contains(msg, "is the logic's") {
		t.Fatalf("a refusal of the evaluator: want main, line 5, got %s", msg)
	}
	// and the scope check's, a name the target does not bind, at the name's line (its definition named as before)
	const unbound = "use io\n\nexport fn main() {\n    x = 1\n    io.print_int(nowhere(x))\n}\n"
	if _, err := surfaceGen(t, "go", map[string]string{"p.oro": unbound}); err == nil || !strings.Contains(err.Error(), "in main, line 5: nowhere is not bound") {
		t.Errorf("a name not bound: want it refused in main, line 5, got %v", err)
	}
	for name, plant := range map[string]*bool{
		"core.PlantLineUncarried":      &core.PlantLineUncarried,
		"eval.PlantLineUnread":         &eval.PlantLineUnread,
		"eval.PlantRefusalLineDropped": &eval.PlantRefusalLineDropped,
	} {
		*plant = true
		msg := refused()
		*plant = false
		if strings.Contains(msg, "line 5") {
			t.Errorf("%s: the refusal still says line 5, so this test cannot see the link: %s", name, msg)
		}
	}
}

// A LINE NAMES ITS MODULE where that is not the refusal's own: staging inlines `m.second` into main, so the line refused is m's,
// and the number alone read as main's. Planted: the lines left unmarked, and the message is the ambiguous one.
func TestAnInlinedRefusalNamesItsModule(t *testing.T) {
	src := map[string]string{
		"p.oro": "use io\nuse m\n\nexport fn main() {\n    io.print_int(m.second(array { 7 }))\n}\n",
		"m.oro": "\n\n\n\n\n\n\npub fn second(t) { t[1] }\n",
	}
	refused := func() string {
		_, err := surfaceGen(t, "go", src)
		if err == nil {
			t.Fatal("an index past the end: want it refused")
		}
		return err.Error()
	}
	if msg := refused(); !strings.Contains(msg, "main, line 8 of module m: ") {
		t.Fatalf("a refusal inlined from m: want line 8 of module m, got %s", msg)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantLineModuleUnmarked = true
	defer func() { core.PlantLineModuleUnmarked = false }()
	if msg := refused(); strings.Contains(msg, "module m") {
		t.Errorf("core.PlantLineModuleUnmarked: the refusal still names m, so this test cannot see the mark: %s", msg)
	}
}
