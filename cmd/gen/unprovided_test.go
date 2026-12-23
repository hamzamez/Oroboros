package gen

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A HOST THE TARGET HAS NOT (the book's finding 163): the browser's counter on Go is refused for what Go has not, and
// not for its cell. And a named claim at a definition's parameter (162) is refused with the arrow to write.
func TestAHostTheTargetHasNot(t *testing.T) {
	t.Parallel()
	text, err := os.ReadFile("../../examples/page/counter.oro")
	if err != nil {
		t.Fatal(err)
	}
	counter := string(text)
	const reason = "this target provides no module browser/document"
	for _, target := range []string{"go", "windows"} {
		if _, err := surfaceGen(t, target, map[string]string{"p.oro": counter}); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("%s: want it refused as %q, got %v", target, reason, err)
		}
	}
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": counter}); err != nil {
		t.Errorf("browser: %v", err)
	}
	named := strings.Replace(counter, "f ∈ fn(e ∈ browser.Event) ()", "f ∈ browser.EventListener", 1)
	// a set's name denotes its set (ADR 0073): browser.EventListener is read as the arrow it names, and the program is the
	// one with the arrow written (finding 162's refusal was the old compiler's)
	a, err1 := surfaceGen(t, "browser", map[string]string{"p.oro": counter})
	b, err2 := surfaceGen(t, "browser", map[string]string{"p.oro": named})
	if err1 != nil || err2 != nil || a != b {
		t.Errorf("a named claim: want the arrow's program, got %v, %v, the same: %v", err1, err2, a == b)
	}
}

// A MODULE OF DEFINITIONS IS PROVIDED (ADR 0221): the browser's io provides print_line by a definition over js/console,
// no primitive, so a member it lacks, io.print, is refused for that member alone, and never with "this target provides no
// module io". PlantHintPrimsOnly is the hint looking at primitives only.
func TestAModuleOfDefinitionsIsProvided(t *testing.T) {
	src := "use io\nexport fn main() {\n    io.print(\"a\")\n    io.print_line(\"b\")\n}\n"
	const wrong = "provides no module io"
	_, err := surfaceGen(t, "browser", map[string]string{"p.oro": src})
	if err == nil || !strings.Contains(err.Error(), "io.print is not bound") || strings.Contains(err.Error(), wrong) {
		t.Errorf("io.print on the browser: want its member refused, and io provided, got %v", err)
	}
	core.PlantHintPrimsOnly = true
	_, err = surfaceGen(t, "browser", map[string]string{"p.oro": src})
	core.PlantHintPrimsOnly = false
	if err == nil || !strings.Contains(err.Error(), wrong) {
		t.Errorf("with the hint reading primitives alone, the module is said to be none: %v", err)
	}
}
