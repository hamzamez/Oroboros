package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A HOST'S OPERATION NAMED AS A WORD of the language is reached by its module, whatever encodes it: Cache.keys answers a promise and AudioBufferSourceOptions.loop an Option, so the loader makes each a definition, which was read as the program redefining
// `keys` and `loop` and shut the module whole. Inside the module the bare name stays the language's, and a program's own definition of one is refused.
func TestAHostsOperationNamedAsAWord(t *testing.T) {
	planted.Beside(t)
	src := map[string]string{"p.oro": "use browser\nuse browser/Cache\nuse browser/AudioBufferSourceOptions as o\nexport fn f(c ∈ browser.Cache, x ∈ browser.AudioBufferSourceOptions) () { ignore(Cache.keys(c)); ignore(o.loop(x)) }\n"}
	out, err := surfaceGen(t, "browser", src)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"v0.keys()", "v1.loop"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %s in:\n%s", want, out)
		}
	}
	if _, err := surfaceGen(t, "browser", map[string]string{"p.oro": "fn keys(x ∈ Int) (Int) { x }\nexport fn f(a ∈ 0..9) (Int) { keys(a) }\n"}); err == nil {
		t.Error("a program defined keys, which is the language's")
	}
	if !planted.Due(t) {
		return
	}
	core.PlantMadeRedefines = true
	defer func() { core.PlantMadeRedefines = false }()
	if _, err := surfaceGen(t, "browser", src); err == nil || !strings.Contains(err.Error(), "which is the language's own") {
		t.Errorf("planted: %v", err)
	}
}
